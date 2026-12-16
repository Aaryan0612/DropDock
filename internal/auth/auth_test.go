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

func TestSessionStore_BoundedAndCleanup(t *testing.T) {
	store := NewSessionStoreWithLimit(time.Hour, 2)
	s1, _ := store.Create()
	time.Sleep(5 * time.Millisecond)
	s2, _ := store.Create()
	time.Sleep(5 * time.Millisecond)
	s3, _ := store.Create()

	if store.Count() != 2 {
		t.Fatalf("expected bounded session count 2, got %d", store.Count())
	}
	if _, ok := store.Get(s1.ID); ok {
		t.Error("expected oldest session s1 to be evicted")
	}
	if _, ok := store.Get(s2.ID); !ok {
		t.Error("expected s2 to remain")
	}
	if _, ok := store.Get(s3.ID); !ok {
		t.Error("expected s3 to remain")
	}
}

func TestRateLimiter_BoundedKeys(t *testing.T) {
	rl := NewRateLimiterWithMaxKeys(3, time.Minute, 2)
	rl.RecordFailure("10.0.0.1")
	time.Sleep(2 * time.Millisecond)
	rl.RecordFailure("10.0.0.2")
	time.Sleep(2 * time.Millisecond)
	rl.RecordFailure("10.0.0.3")

	if rl.KeyCount() != 2 {
		t.Fatalf("expected bounded KeyCount 2, got %d", rl.KeyCount())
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

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(3, time.Minute)
	key := "127.0.0.1"
	for i := 0; i < 3; i++ {
		if ok, _ := rl.Allow(key); !ok {
			t.Fatalf("attempt %d should be allowed", i)
		}
		rl.RecordFailure(key)
	}
	if ok, retry := rl.Allow(key); ok || retry <= 0 {
		t.Fatalf("expected 4th attempt to be rate-limited, got ok=%v retry=%v", ok, retry)
	}
	rl.Reset(key)
	if ok, _ := rl.Allow(key); !ok {
		t.Fatal("expected reset to allow attempts again")
	}
}
