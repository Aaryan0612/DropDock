package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestInitAuthAndVerifyPassword(t *testing.T) {
	dir := t.TempDir()
	params := Argon2Params{Time: 1, Memory: 16 * 1024, Threads: 1, KeyLen: 32}

	if err := InitAuth(dir, []byte("short"), params); err == nil {
		t.Fatal("expected short password to be rejected")
	}

	pass := []byte("correct-horse-battery-staple")
	if err := InitAuth(dir, pass, params); err != nil {
		t.Fatalf("InitAuth: %v", err)
	}

	// Second InitAuth must never overwrite existing auth.json.
	if err := InitAuth(dir, []byte("another-password-123"), params); !errors.Is(err, ErrCredentialExists) {
		t.Fatalf("expected ErrCredentialExists on second InitAuth, got: %v", err)
	}

	info, err := os.Stat(filepath.Join(dir, AuthFileName))
	if err != nil {
		t.Fatalf("stat auth.json: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("expected auth.json mode 0600, got %o", info.Mode().Perm())
	}

	rec, err := LoadCredential(dir)
	if err != nil {
		t.Fatalf("LoadCredential: %v", err)
	}
	if !VerifyPassword(rec, pass) {
		t.Error("expected valid password to verify")
	}
	if VerifyPassword(rec, []byte("wrong-password-123")) {
		t.Error("expected wrong password to fail verification")
	}
}

func TestInitAuth_ConcurrentCreateOnly(t *testing.T) {
	dir := t.TempDir()
	params := Argon2Params{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 32}
	pass := []byte("concurrent-owner-password-123")

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- InitAuth(dir, pass, params)
		}()
	}
	wg.Wait()
	close(errs)

	var okCount, existCount int
	for err := range errs {
		if err == nil {
			okCount++
		} else if errors.Is(err, ErrCredentialExists) {
			existCount++
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if okCount != 1 || existCount != 3 {
		t.Fatalf("expected 1 success and 3 ErrCredentialExists, got ok=%d exist=%d", okCount, existCount)
	}
}

func TestInitAuth_FailedPublishCleanup(t *testing.T) {
	dir := t.TempDir()
	params := Argon2Params{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 32}
	pass := []byte("failed-publish-password-123")

	boom := errors.New("simulated link failure")
	err := initAuthWithHooks(dir, pass, params, func(_, _ string) error {
		return boom
	}, os.Remove)
	if !errors.Is(err, boom) {
		t.Fatalf("expected simulated link failure, got: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected temp file cleanup leaving empty dir, found %d entries", len(entries))
	}
}

func TestInitAuth_TempCleanupFailureAfterDurablePublish(t *testing.T) {
	dir := t.TempDir()
	params := Argon2Params{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 32}
	pass := []byte("durable-publish-password-123")

	rmErr := errors.New("simulated remove failure")
	err := initAuthWithHooks(dir, pass, params, os.Link, func(_ string) error {
		return rmErr
	})
	if !errors.Is(err, ErrTempCleanupFailed) {
		t.Fatalf("expected ErrTempCleanupFailed, got: %v", err)
	}

	// Published auth.json must be valid and verifiable.
	rec, loadErr := LoadCredential(dir)
	if loadErr != nil {
		t.Fatalf("LoadCredential after cleanup failure: %v", loadErr)
	}
	if !VerifyPassword(rec, pass) {
		t.Fatal("expected published password to verify")
	}

	// Subsequent InitAuth must NOT overwrite the published credential.
	if err := InitAuth(dir, []byte("attacker-overwrite-password-123"), params); !errors.Is(err, ErrCredentialExists) {
		t.Fatalf("expected ErrCredentialExists on subsequent InitAuth, got: %v", err)
	}
}

func TestArgon2ParamAndDigestValidation(t *testing.T) {
	dir := t.TempDir()
	params := Argon2Params{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 32}
	if err := InitAuth(dir, []byte("valid-owner-password-123"), params); err != nil {
		t.Fatalf("InitAuth: %v", err)
	}
	rec, err := LoadCredential(dir)
	if err != nil {
		t.Fatalf("LoadCredential: %v", err)
	}

	// Tampered huge memory parameter must be rejected before hashing.
	badMem := *rec
	badMem.Params.Memory = 4 * 1024 * 1024
	if _, _, err := ValidateCredentialRecord(&badMem); err == nil {
		t.Error("expected excessive Argon2 memory to be rejected")
	}
	if VerifyPassword(&badMem, []byte("valid-owner-password-123")) {
		t.Error("expected VerifyPassword to reject excessive Argon2 memory")
	}

	// Tampered threads=0 or digest length mismatch must be rejected.
	badThreads := *rec
	badThreads.Params.Threads = 0
	if _, _, err := ValidateCredentialRecord(&badThreads); err == nil {
		t.Error("expected threads=0 to be rejected")
	}
	badHash := *rec
	badHash.HashB64 = "AAAA"
	if _, _, err := ValidateCredentialRecord(&badHash); err == nil {
		t.Error("expected digest length mismatch to be rejected")
	}

	// Tampered auth.json on disk must fail LoadCredential.
	badBytes, _ := json.Marshal(badMem)
	_ = os.WriteFile(filepath.Join(dir, AuthFileName), badBytes, 0o600)
	if _, err := LoadCredential(dir); err == nil {
		t.Error("expected LoadCredential to reject tampered auth.json")
	}
}

func TestArgon2ParamAndSaltBoundaries(t *testing.T) {
	validMin := Argon2Params{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 16}
	validMax := Argon2Params{Time: 10, Memory: 256 * 1024, Threads: 8, KeyLen: 64}
	if err := ValidateArgon2Params(validMin); err != nil {
		t.Errorf("expected validMin to pass: %v", err)
	}
	if err := ValidateArgon2Params(validMax); err != nil {
		t.Errorf("expected validMax to pass: %v", err)
	}

	invalid := []Argon2Params{
		{Time: 0, Memory: 8 * 1024, Threads: 1, KeyLen: 16},
		{Time: 11, Memory: 8 * 1024, Threads: 1, KeyLen: 16},
		{Time: 1, Memory: 8*1024 - 1, Threads: 1, KeyLen: 16},
		{Time: 1, Memory: 256*1024 + 1, Threads: 1, KeyLen: 16},
		{Time: 1, Memory: 8 * 1024, Threads: 0, KeyLen: 16},
		{Time: 1, Memory: 8 * 1024, Threads: 9, KeyLen: 16},
		{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 15},
		{Time: 1, Memory: 8 * 1024, Threads: 1, KeyLen: 65},
	}
	for i, p := range invalid {
		if err := ValidateArgon2Params(p); err == nil {
			t.Errorf("case %d: expected %+v to fail validation", i, p)
		}
	}

	// Salt length boundaries (15 rejected, 16 accepted, 64 accepted, 65 rejected).
	mkRec := func(saltLen int) *CredentialRecord {
		return &CredentialRecord{
			Scheme:  CredentialSchemeV1,
			SaltB64: rawB64(saltLen),
			HashB64: rawB64(16),
			Params:  validMin,
		}
	}
	if _, _, err := ValidateCredentialRecord(mkRec(15)); err == nil {
		t.Error("expected 15-byte salt to fail")
	}
	if _, _, err := ValidateCredentialRecord(mkRec(16)); err != nil {
		t.Errorf("expected 16-byte salt to pass: %v", err)
	}
	if _, _, err := ValidateCredentialRecord(mkRec(64)); err != nil {
		t.Errorf("expected 64-byte salt to pass: %v", err)
	}
	if _, _, err := ValidateCredentialRecord(mkRec(65)); err == nil {
		t.Error("expected 65-byte salt to fail")
	}
}

func rawB64(n int) string {
	b := make([]byte, n)
	const enc = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	_ = enc
	// base64 raw encoding of zero bytes
	out := make([]byte, (n*8+5)/6)
	for i := range out {
		out[i] = 'A'
	}
	_ = b
	return string(out)
}

func TestSessionStore_RejectsAtCapacityWithoutEviction(t *testing.T) {
	store := NewSessionStoreWithLimit(time.Hour, 2)
	s1, err := store.Create()
	if err != nil {
		t.Fatalf("s1 Create: %v", err)
	}
	s2, err := store.Create()
	if err != nil {
		t.Fatalf("s2 Create: %v", err)
	}
	if _, err := store.Create(); !errors.Is(err, ErrTooManySessions) {
		t.Fatalf("expected ErrTooManySessions on 3rd Create, got: %v", err)
	}

	if store.Count() != 2 {
		t.Fatalf("expected count 2, got %d", store.Count())
	}
	if _, ok := store.Get(s1.ID); !ok {
		t.Error("expected active session s1 NOT to be evicted")
	}
	if _, ok := store.Get(s2.ID); !ok {
		t.Error("expected active session s2 NOT to be evicted")
	}
}

func TestRateLimiter_ConcurrentAndKeyChurn(t *testing.T) {
	// 20 concurrent goroutines against maxFails=3 must admit at most 3.
	rl := NewRateLimiterWithLimits(3, 10, time.Minute, 8)
	var wg sync.WaitGroup
	admitted := make(chan bool, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, _ := rl.ReserveAttempt("127.0.0.1")
			admitted <- ok
		}()
	}
	wg.Wait()
	close(admitted)

	var yes int
	for ok := range admitted {
		if ok {
			yes++
		}
	}
	if yes != 3 {
		t.Fatalf("expected exactly 3 concurrent attempts admitted, got %d", yes)
	}

	// Key churn across distinct keys must hit globalMaxFails and bound KeyCount.
	rlChurn := NewRateLimiterWithLimits(2, 5, time.Minute, 3)
	var churnYes int
	for i := 0; i < 12; i++ {
		ok, _ := rlChurn.ReserveAttempt(string(rune('a' + i)))
		if ok {
			churnYes++
		}
	}
	if churnYes != 5 {
		t.Fatalf("expected global cap of 5 under key churn, got %d", churnYes)
	}
	if rlChurn.KeyCount() > 3 {
		t.Fatalf("expected KeyCount <= 3, got %d", rlChurn.KeyCount())
	}
}

func TestRateLimiter_ReserveAndReset(t *testing.T) {
	rl := NewRateLimiterWithLimits(3, 10, time.Minute, 10)
	key := "127.0.0.1"
	for i := 0; i < 3; i++ {
		if ok, _ := rl.ReserveAttempt(key); !ok {
			t.Fatalf("attempt %d should be allowed", i)
		}
	}
	if ok, retry := rl.ReserveAttempt(key); ok || retry <= 0 {
		t.Fatalf("expected 4th attempt to be rate-limited, got ok=%v retry=%v", ok, retry)
	}
	rl.Reset(key)
	if ok, _ := rl.ReserveAttempt(key); !ok {
		t.Fatal("expected reset to allow attempts again")
	}
}

func TestSessionStore_CreateGetExpireDelete(t *testing.T) {
	store := NewSessionStore(50 * time.Millisecond)
	sess, err := store.Create()
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, ok := store.Get(sess.ID); !ok {
		t.Fatal("expected session to be active")
	}

	time.Sleep(70 * time.Millisecond)
	if _, ok := store.Get(sess.ID); ok {
		t.Fatal("expected session to expire")
	}

	sess2, _ := store.Create()
	store.Delete(sess2.ID)
	if _, ok := store.Get(sess2.ID); ok {
		t.Fatal("expected deleted session to be gone")
	}
}
