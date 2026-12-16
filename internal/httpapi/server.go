package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"dropdock/internal/activity"
	"dropdock/internal/auth"
	"dropdock/internal/config"
)

const maxLoginBodyBytes = 4096

// Server wires the DropDock HTTP API and embedded static UI.
type Server struct {
	cfg      config.Config
	sessions *auth.SessionStore
	limiter  *auth.RateLimiter
	authSem  chan struct{}
	activity *activity.Logger
	uiFS     fs.FS
	mux      *http.ServeMux
}

// NewServer constructs the DD-024 HTTP server (auth/session/CSRF/activity/embedded UI only).
func NewServer(cfg config.Config, sessions *auth.SessionStore, limiter *auth.RateLimiter, act *activity.Logger, staticFS fs.FS) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if sessions == nil {
		sessions = auth.NewSessionStore(auth.DefaultSessionTTL)
	}
	if limiter == nil {
		limiter = auth.NewRateLimiter(5, 60*time.Second)
	}
	subUI, err := fs.Sub(staticFS, "dist")
	if err != nil {
		subUI = staticFS
	}

	s := &Server{
		cfg:      cfg,
		sessions: sessions,
		limiter:  limiter,
		authSem:  make(chan struct{}, auth.DefaultMaxConcurrentArgon2),
		activity: act,
		uiFS:     subUI,
		mux:      http.NewServeMux(),
	}
	s.routes()
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.setSecurityHeaders(w)
	s.mux.ServeHTTP(w, r)
}

func (s *Server) setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/auth/session", s.handleSession)
	s.mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/v1/auth/logout", s.requireAuth(s.requireCSRF(s.handleLogout)))
	s.mux.HandleFunc("GET /api/v1/activity", s.requireAuth(s.handleActivity))
	s.mux.Handle("GET /", s.handleStatic())
}

func (s *Server) handleStatic() http.Handler {
	fileServer := http.FileServerFS(s.uiFS)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		clean := strings.TrimPrefix(r.URL.Path, "/")
		if clean == "" {
			clean = "index.html"
		}
		if _, err := fs.Stat(s.uiFS, clean); err != nil {
			// SPA fallback to index.html for client-side routes
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func (s *Server) modeLabel() string {
	if s.cfg.DevHTTP {
		return "dev-http"
	}
	return "prod-https"
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	_, err := auth.LoadCredential(s.cfg.StateDir)
	authConfigured := err == nil
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          "ok",
		"auth_configured": authConfigured,
		"mode":            s.modeLabel(),
		"storage_status":  "not_configured_in_dd024",
	})
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.currentSession(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"csrf_token":    sess.CSRFToken,
		"expires_at":    sess.ExpiresAt.Format(time.RFC3339),
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.isAllowedOrigin(r) {
		s.logEvent("csrf_rejected", "blocked", "login origin rejected")
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "origin not allowed"})
		return
	}

	// 1. Validate request payload before consuming any rate-limit reservation or Argon2 slot.
	r.Body = http.MaxBytesReader(w, r.Body, maxLoginBodyBytes)
	var req struct {
		Password string `json:"password"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid login payload"})
		return
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid login payload"})
		return
	}

	// 2. Load credentials before consuming a rate-limit reservation.
	rec, err := auth.LoadCredential(s.cfg.StateDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "owner credentials not initialized"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "credential store error"})
		return
	}

	// 3. Acquire Argon2 semaphore before ReserveAttempt so busy rejections do not consume attempts.
	select {
	case s.authSem <- struct{}{}:
		defer func() { <-s.authSem }()
	default:
		w.Header().Set("Retry-After", "1")
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "authentication busy; retry shortly"})
		return
	}

	// 4. Behind Tailscale Serve on 127.0.0.1:8787, r.RemoteAddr is always 127.0.0.1:<port>.
	// Never trust X-Forwarded-For or X-Real-IP for rate-limit bypass; ReserveAttempt atomically
	// enforces both per-key and global sliding-window caps.
	clientKey := clientIPKey(r.RemoteAddr)
	if allowed, retryAfter := s.limiter.ReserveAttempt(clientKey); !allowed {
		s.logEvent("login_rate_limited", "blocked", "too many login attempts")
		w.Header().Set("Retry-After", fmtInt(int(retryAfter.Seconds())))
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many failed login attempts"})
		return
	}

	if !auth.VerifyPassword(rec, []byte(req.Password)) {
		s.logEvent("login_failed", "denied", "invalid owner credentials")
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	s.limiter.Reset(clientKey)
	sess, err := s.sessions.Create()
	if err != nil {
		if errors.Is(err, auth.ErrTooManySessions) {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "maximum active sessions reached"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session creation failed"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    sess.ID,
		Path:     "/",
		Expires:  sess.ExpiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   !s.cfg.DevHTTP,
	})
	s.logEvent("login_succeeded", "ok", "owner session established")
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"csrf_token":    sess.CSRFToken,
		"expires_at":    sess.ExpiresAt.Format(time.RFC3339),
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	s.sessions.Delete(sess.ID)
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   !s.cfg.DevHTTP,
	})
	s.logEvent("logout", "ok", "owner session ended")
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
}

func (s *Server) handleActivity(w http.ResponseWriter, r *http.Request, _ auth.Session) {
	if s.activity == nil {
		writeJSON(w, http.StatusOK, map[string]any{"events": []any{}})
		return
	}
	events, err := s.activity.Recent(50)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "unable to read activity log"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

type authedHandler func(http.ResponseWriter, *http.Request, auth.Session)

func (s *Server) requireAuth(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.currentSession(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
			return
		}
		next(w, r, sess)
	}
}

func (s *Server) requireCSRF(next authedHandler) authedHandler {
	return func(w http.ResponseWriter, r *http.Request, sess auth.Session) {
		if !s.isAllowedOrigin(r) {
			s.logEvent("csrf_rejected", "blocked", "mutation origin rejected")
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "origin not allowed"})
			return
		}
		token := r.Header.Get("X-CSRF-Token")
		if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(sess.CSRFToken)) != 1 {
			s.logEvent("csrf_rejected", "blocked", "missing or invalid CSRF token")
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid CSRF token"})
			return
		}
		next(w, r, sess)
	}
}

func (s *Server) currentSession(r *http.Request) (auth.Session, bool) {
	c, err := r.Cookie(auth.SessionCookieName)
	if err != nil || c.Value == "" {
		return auth.Session{}, false
	}
	return s.sessions.Get(c.Value)
}

func (s *Server) isAllowedOrigin(r *http.Request) bool {
	// Never trust X-Forwarded-Host or similar forwarded headers for origin validation.
	origin := r.Header.Get("Origin")
	if origin != "" {
		return s.validateOriginURL(origin, r.Host, false)
	}
	ref := r.Header.Get("Referer")
	if ref != "" {
		return s.validateOriginURL(ref, r.Host, true)
	}
	// In production (HTTPS behind Tailscale Serve), mutating requests without Origin or Referer
	// are rejected fail-closed. Only explicit DevHTTP mode permits headerless local CLI requests.
	return s.cfg.DevHTTP
}

func (s *Server) validateOriginURL(rawURL, reqHost string, allowPath bool) bool {
	canonicalOrigin, err := config.ParseCanonicalOrigin(rawURL, s.cfg.DevHTTP)
	if err != nil {
		if !allowPath {
			return false
		}
		u, pErr := url.Parse(rawURL)
		if pErr != nil || u.Opaque != "" || u.User != nil || u.Host == "" {
			return false
		}
		canonicalOrigin, err = config.ParseCanonicalOrigin(u.Scheme+"://"+u.Host, s.cfg.DevHTTP)
		if err != nil {
			return false
		}
	}

	for _, allowed := range s.cfg.AllowedOrigins {
		if canonicalOrigin == strings.ToLower(allowed) {
			return true
		}
	}
	u, _ := url.Parse(canonicalOrigin)
	return u != nil && strings.EqualFold(u.Host, reqHost)
}

func (s *Server) logEvent(name, outcome, detail string) {
	if s.activity != nil {
		_ = s.activity.Log(name, outcome, detail)
	}
}

func clientIPKey(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return host
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func fmtInt(n int) string {
	return strconv.Itoa(n)
}
