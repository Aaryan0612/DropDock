package auth

import (
	"os"
	"path/filepath"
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
