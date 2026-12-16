package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"dropdock/internal/activity"
	"dropdock/internal/auth"
	"dropdock/internal/config"
)

func setupTestServer(t *testing.T, devHTTP bool) (*Server, []byte) {
	t.Helper()
	stateDir := t.TempDir()
	pass := []byte("dropdock-owner-test-password-123")
	if err := auth.InitAuth(stateDir, pass, auth.Argon2Params{Time: 1, Memory: 16 * 1024, Threads: 1, KeyLen: 32}); err != nil {
		t.Fatalf("InitAuth: %v", err)
	}
	act, err := activity.NewLogger(stateDir, activity.DefaultMaxFileBytes, activity.DefaultMaxFiles)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	cfg := config.Default(stateDir)
	cfg.DevHTTP = devHTTP

	ui := fstest.MapFS{
		"dist/index.html": {Data: []byte("<!doctype html><html><body>DropDock UI</body></html>")},
	}
	srv, err := NewServer(cfg, auth.NewSessionStore(time.Hour), auth.NewRateLimiter(3, time.Minute), act, ui)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv, pass
}

func TestAuthFlow_CookiesCSRFOriginAndRateLimit(t *testing.T) {
	srv, pass := setupTestServer(t, false) // prod-https mode

	// 1. Unauthenticated protected route must return 401.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/activity", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /api/v1/activity, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") == "*" {
		t.Fatal("wildcard CORS must never be set")
	}

	// 2. Untrusted Origin on login must be rejected with 403.
	badOriginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"password":"x"}`))
	badOriginReq.Host = "127.0.0.1:8787"
	badOriginReq.Header.Set("Origin", "https://evil.example")
	badOriginRec := httptest.NewRecorder()
	srv.ServeHTTP(badOriginRec, badOriginReq)
	if badOriginRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for untrusted Origin, got %d", badOriginRec.Code)
	}

	// 3. Valid login issues HttpOnly, SameSite=Strict, Secure cookie in prod mode.
	loginBody, _ := json.Marshal(map[string]string{"password": string(pass)})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Host = "127.0.0.1:8787"
	loginReq.Header.Set("Origin", "https://127.0.0.1:8787")
	loginRec := httptest.NewRecorder()
	srv.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid login, got %d (%s)", loginRec.Code, loginRec.Body.String())
	}

	cookies := loginRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie")
	}
	sc := cookies[0]
	if !sc.HttpOnly || sc.SameSite != http.SameSiteStrictMode || !sc.Secure {
		t.Fatalf("unexpected prod cookie flags: HttpOnly=%v SameSite=%v Secure=%v", sc.HttpOnly, sc.SameSite, sc.Secure)
	}

	var loginResp struct {
		CSRFToken string `json:"csrf_token"`
	}
	_ = json.Unmarshal(loginRec.Body.Bytes(), &loginResp)
	if loginResp.CSRFToken == "" {
		t.Fatal("expected csrf_token in login response")
	}

	// 4. Logout without CSRF token must fail with 403.
	noCSRFReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	noCSRFReq.Host = "127.0.0.1:8787"
	noCSRFReq.Header.Set("Origin", "https://127.0.0.1:8787")
	noCSRFReq.AddCookie(sc)
	noCSRFRec := httptest.NewRecorder()
	srv.ServeHTTP(noCSRFRec, noCSRFReq)
	if noCSRFRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for missing CSRF token, got %d", noCSRFRec.Code)
	}

	// 5. Logout with valid CSRF token succeeds and invalidates session.
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.Host = "127.0.0.1:8787"
	logoutReq.Header.Set("Origin", "https://127.0.0.1:8787")
	logoutReq.Header.Set("X-CSRF-Token", loginResp.CSRFToken)
	logoutReq.AddCookie(sc)
	logoutRec := httptest.NewRecorder()
	srv.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", logoutRec.Code)
	}

	// Session must now be invalid.
	actReq := httptest.NewRequest(http.MethodGet, "/api/v1/activity", nil)
	actReq.AddCookie(sc)
	actRec := httptest.NewRecorder()
	srv.ServeHTTP(actRec, actReq)
	if actRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", actRec.Code)
	}
}

func TestDevHTTPCookieOmitsSecureAndRateLimits(t *testing.T) {
	srv, pass := setupTestServer(t, true) // dev-http mode

	loginBody, _ := json.Marshal(map[string]string{"password": string(pass)})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Host = "127.0.0.1:8787"
	loginReq.Header.Set("Origin", "http://127.0.0.1:8787")
	loginRec := httptest.NewRecorder()
	srv.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", loginRec.Code)
	}
	sc := loginRec.Result().Cookies()[0]
	if sc.Secure || !sc.HttpOnly || sc.SameSite != http.SameSiteStrictMode {
		t.Fatalf("unexpected dev-http cookie flags: Secure=%v HttpOnly=%v SameSite=%v", sc.Secure, sc.HttpOnly, sc.SameSite)
	}

	// Trigger rate limit with 3 wrong passwords, then 4th must return 429.
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"password":"wrong"}`))
		r.RemoteAddr = "127.0.0.1:54321"
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d expected 401, got %d", i, w.Code)
		}
	}
	r4 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"password":"wrong"}`))
	r4.RemoteAddr = "127.0.0.1:54321"
	w4 := httptest.NewRecorder()
	srv.ServeHTTP(w4, r4)
	if w4.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after 3 failures, got %d", w4.Code)
	}
	if w4.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429")
	}

	// Embedded UI serves index.html on /
	uiReq := httptest.NewRequest(http.MethodGet, "/", nil)
	uiRec := httptest.NewRecorder()
	srv.ServeHTTP(uiRec, uiReq)
	if uiRec.Code != http.StatusOK || !strings.Contains(uiRec.Body.String(), "DropDock UI") {
		t.Fatalf("expected embedded UI, got %d (%s)", uiRec.Code, uiRec.Body.String())
	}
}

func TestSecurityRegressions_OriginCSPTrailingJSON(t *testing.T) {
	stateDir := t.TempDir()
	pass := []byte("dropdock-owner-test-password-123")
	if err := auth.InitAuth(stateDir, pass, auth.Argon2Params{Time: 1, Memory: 16 * 1024, Threads: 1, KeyLen: 32}); err != nil {
		t.Fatalf("InitAuth: %v", err)
	}
	cfg := config.Default(stateDir)
	cfg.DevHTTP = false
	cfg.AllowedOrigins = []string{"https://hp.tailnet.ts.net"}

	ui := fstest.MapFS{"dist/index.html": {Data: []byte("<!doctype html><html></html>")}}
	srv, err := NewServer(cfg, auth.NewSessionStore(time.Hour), auth.NewRateLimiter(5, time.Minute), nil, ui)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	validBody, _ := json.Marshal(map[string]string{"password": string(pass)})

	// 1. CSP header must be restrictive without unsafe-inline or unsafe-eval.
	hReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	hRec := httptest.NewRecorder()
	srv.ServeHTTP(hRec, hReq)
	csp := hRec.Header().Get("Content-Security-Policy")
	if csp == "" || strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") {
		t.Fatalf("unexpected Content-Security-Policy: %q", csp)
	}

	// 2. Production rejects http:// Origin even if host matches.
	httpOriginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(validBody))
	httpOriginReq.Host = "127.0.0.1:8787"
	httpOriginReq.Header.Set("Origin", "http://127.0.0.1:8787")
	httpOriginRec := httptest.NewRecorder()
	srv.ServeHTTP(httpOriginRec, httpOriginReq)
	if httpOriginRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for http:// Origin in prod, got %d", httpOriginRec.Code)
	}

	// 3. Production rejects malformed, userinfo, opaque, path-bearing, and spoofed Origins.
	for _, badOrigin := range []string{
		"://bad-url",
		"ftp://127.0.0.1:8787",
		"https://",
		"https://spoofed.example",
		"https://user@hp.tailnet.ts.net",
		"https:hp.tailnet.ts.net",
		"https://hp.tailnet.ts.net/app",
	} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(validBody))
		r.Host = "127.0.0.1:8787"
		r.Header.Set("Origin", badOrigin)
		r.Header.Set("X-Forwarded-Host", "spoofed.example")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for Origin %q, got %d", badOrigin, w.Code)
		}
	}

	// 4. Production accepts configured canonical HTTPS Origin behind Tailscale Serve.
	tsOriginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(validBody))
	tsOriginReq.Host = "127.0.0.1:8787"
	tsOriginReq.Header.Set("Origin", "https://hp.tailnet.ts.net")
	tsOriginRec := httptest.NewRecorder()
	srv.ServeHTTP(tsOriginRec, tsOriginReq)
	if tsOriginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for canonical HTTPS Origin, got %d", tsOriginRec.Code)
	}

	// 5. Trailing JSON tokens after first object must return 400.
	trailingBody := append(append([]byte{}, validBody...), []byte(`{"extra":1}`)...)
	trReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(trailingBody))
	trReq.Host = "127.0.0.1:8787"
	trReq.Header.Set("Origin", "https://hp.tailnet.ts.net")
	trRec := httptest.NewRecorder()
	srv.ServeHTTP(trRec, trReq)
	if trRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for trailing JSON token, got %d", trRec.Code)
	}

	// 6. Production rejects mutating requests with neither Origin nor Referer.
	noHdrReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(validBody))
	noHdrReq.Host = "127.0.0.1:8787"
	noHdrRec := httptest.NewRecorder()
	srv.ServeHTTP(noHdrRec, noHdrReq)
	if noHdrRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for missing Origin and Referer in prod, got %d", noHdrRec.Code)
	}
}

func TestSessionCapacity_Returns503WithoutEviction(t *testing.T) {
	stateDir := t.TempDir()
	pass := []byte("dropdock-owner-test-password-123")
	if err := auth.InitAuth(stateDir, pass, auth.Argon2Params{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 32}); err != nil {
		t.Fatalf("InitAuth: %v", err)
	}
	cfg := config.Default(stateDir)
	cfg.DevHTTP = true
	ui := fstest.MapFS{"dist/index.html": {Data: []byte("<!doctype html><html></html>")}}
	srv, err := NewServer(cfg, auth.NewSessionStoreWithLimit(time.Hour, 1), auth.NewRateLimiter(10, time.Minute), nil, ui)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	body, _ := json.Marshal(map[string]string{"password": string(pass)})
	r1 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	w1 := httptest.NewRecorder()
	srv.ServeHTTP(w1, r1)
	if w1.Code != http.StatusOK {
		t.Fatalf("first login expected 200, got %d", w1.Code)
	}

	r2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	w2 := httptest.NewRecorder()
	srv.ServeHTTP(w2, r2)
	if w2.Code != http.StatusServiceUnavailable {
		t.Fatalf("second login at session capacity expected 503, got %d", w2.Code)
	}
}

func TestLoginReservationOrdering_MalformedAndSemaphoreBusy(t *testing.T) {
	stateDir := t.TempDir()
	pass := []byte("dropdock-owner-test-password-123")
	if err := auth.InitAuth(stateDir, pass, auth.Argon2Params{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 32}); err != nil {
		t.Fatalf("InitAuth: %v", err)
	}
	cfg := config.Default(stateDir)
	cfg.DevHTTP = true
	ui := fstest.MapFS{"dist/index.html": {Data: []byte("<!doctype html><html></html>")}}
	srv, err := NewServer(cfg, auth.NewSessionStore(time.Hour), auth.NewRateLimiter(2, time.Minute), nil, ui)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// 1. Five malformed requests must return 400 and NOT consume the 2-attempt rate limit.
	for i := 0; i < 5; i++ {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"bad":`))
		r.RemoteAddr = "127.0.0.1:12345"
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("malformed %d expected 400, got %d", i, w.Code)
		}
	}

	// 2. Saturate authSem externally; requests must return 503 and NOT consume rate-limit attempts.
	for i := 0; i < cap(srv.authSem); i++ {
		srv.authSem <- struct{}{}
	}
	body, _ := json.Marshal(map[string]string{"password": string(pass)})
	for i := 0; i < 3; i++ {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
		r.RemoteAddr = "127.0.0.1:12345"
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("busy %d expected 503, got %d", i, w.Code)
		}
	}
	// Release authSem.
	for i := 0; i < cap(srv.authSem); i++ {
		<-srv.authSem
	}

	// 3. Valid login now must still succeed (200), proving neither malformed nor busy consumed attempts.
	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	okReq.RemoteAddr = "127.0.0.1:12345"
	okRec := httptest.NewRecorder()
	srv.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 after malformed+busy requests, got %d (%s)", okRec.Code, okRec.Body.String())
	}
}
