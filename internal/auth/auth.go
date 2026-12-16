package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	AuthFileName       = "auth.json"
	MinPasswordLength  = 12
	DefaultSessionTTL  = 12 * time.Hour
	SessionCookieName  = "dropdock_session"
	CredentialSchemeV1 = "argon2id-v1"
)

// Argon2Params holds Argon2id work factors.
// Defaults are conservative for the HP Ryzen 3 3250U (2C/4T, 8 GB RAM) and must be benchmarked on HP before DD-028.
type Argon2Params struct {
	Time    uint32 `json:"time"`
	Memory  uint32 `json:"memory_kib"`
	Threads uint8  `json:"threads"`
	KeyLen  uint32 `json:"key_len"`
}

func DefaultArgon2Params() Argon2Params {
	return Argon2Params{
		Time:    2,
		Memory:  64 * 1024, // 64 MiB
		Threads: 2,
		KeyLen:  32,
	}
}

// CredentialRecord is persisted in the HP NVMe service-state directory (0600).
type CredentialRecord struct {
	Scheme       string       `json:"scheme"`
	SaltB64      string       `json:"salt_b64"`
	HashB64      string       `json:"hash_b64"`
	Params       Argon2Params `json:"params"`
	CreatedAtUTC string       `json:"created_at_utc"`
}

// InitAuth hashes password with Argon2id and writes auth.json atomically into stateDir.
func InitAuth(stateDir string, password []byte, params Argon2Params) error {
	if len(password) < MinPasswordLength {
		return fmt.Errorf("password must be at least %d bytes", MinPasswordLength)
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("generate salt: %w", err)
	}
	hash := argon2.IDKey(password, salt, params.Time, params.Memory, params.Threads, params.KeyLen)

	rec := CredentialRecord{
		Scheme:       CredentialSchemeV1,
		SaltB64:      base64.RawStdEncoding.EncodeToString(salt),
		HashB64:      base64.RawStdEncoding.EncodeToString(hash),
		Params:       params,
		CreatedAtUTC: time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmpPath := filepath.Join(stateDir, AuthFileName+".tmp")
	finalPath := filepath.Join(stateDir, AuthFileName)
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// LoadCredential loads auth.json from stateDir.
func LoadCredential(stateDir string) (*CredentialRecord, error) {
	data, err := os.ReadFile(filepath.Join(stateDir, AuthFileName))
	if err != nil {
		return nil, err
	}
	var rec CredentialRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, err
	}
	if rec.Scheme != CredentialSchemeV1 {
		return nil, errors.New("unsupported credential scheme")
	}
	return &rec, nil
}

// VerifyPassword checks password against rec in constant time.
func VerifyPassword(rec *CredentialRecord, password []byte) bool {
	if rec == nil || len(password) == 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(rec.SaltB64)
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(rec.HashB64)
	if err != nil {
		return false
	}
	actual := argon2.IDKey(password, salt, rec.Params.Time, rec.Params.Memory, rec.Params.Threads, rec.Params.KeyLen)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

// Session represents an in-memory authenticated browser session.
// Server restart invalidates all sessions.
type Session struct {
	ID        string
	CSRFToken string
	ExpiresAt time.Time
}

// SessionStore manages in-memory sessions.
type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]Session
	ttl      time.Duration
}

func NewSessionStore(ttl time.Duration) *SessionStore {
	if ttl <= 0 {
		ttl = DefaultSessionTTL
	}
	return &SessionStore{
		sessions: make(map[string]Session),
		ttl:      ttl,
	}
}

func randomToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Create issues a new high-entropy session and CSRF token.
func (s *SessionStore) Create() (Session, error) {
	id, err := randomToken(32)
	if err != nil {
		return Session{}, err
	}
	csrf, err := randomToken(32)
	if err != nil {
		return Session{}, err
	}
	sess := Session{
		ID:        id,
		CSRFToken: csrf,
		ExpiresAt: time.Now().UTC().Add(s.ttl),
	}
	s.mu.Lock()
	s.sessions[id] = sess
	s.mu.Unlock()
	return sess, nil
}

// Get returns a valid, non-expired session.
func (s *SessionStore) Get(id string) (Session, bool) {
	if id == "" {
		return Session{}, false
	}
	s.mu.RLock()
	sess, ok := s.sessions[id]
	s.mu.RUnlock()
	if !ok {
		return Session{}, false
	}
	if time.Now().UTC().After(sess.ExpiresAt) {
		s.Delete(id)
		return Session{}, false
	}
	return sess, true
}

// Delete revokes a session.
func (s *SessionStore) Delete(id string) {
	if id == "" {
		return
	}
	s.mu.Lock()
	delete(s.sessions, id)
	s.mu.Unlock()
}

// RateLimiter implements a bounded sliding-window login failure limiter per key.
type RateLimiter struct {
	mu       sync.Mutex
	window   time.Duration
	maxFails int
	attempts map[string][]time.Time
}

func NewRateLimiter(maxFails int, window time.Duration) *RateLimiter {
	if maxFails <= 0 {
		maxFails = 5
	}
	if window <= 0 {
		window = 60 * time.Second
	}
	return &RateLimiter{
		window:   window,
		maxFails: maxFails,
		attempts: make(map[string][]time.Time),
	}
}

// Allow checks whether key is currently rate-limited without recording a failure.
func (r *RateLimiter) Allow(key string) (bool, time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-r.window)
	times := r.pruneLocked(key, cutoff)
	if len(times) >= r.maxFails {
		retryAfter := times[0].Add(r.window).Sub(now)
		if retryAfter < time.Second {
			retryAfter = time.Second
		}
		return false, retryAfter
	}
	return true, 0
}

// RecordFailure records a failed login attempt for key.
func (r *RateLimiter) RecordFailure(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	times := r.pruneLocked(key, now.Add(-r.window))
	r.attempts[key] = append(times, now)
}

// Reset clears recorded failures on successful login.
func (r *RateLimiter) Reset(key string) {
	r.mu.Lock()
	delete(r.attempts, key)
	r.mu.Unlock()
}

func (r *RateLimiter) pruneLocked(key string, cutoff time.Time) []time.Time {
	orig := r.attempts[key]
	kept := orig[:0]
	for _, t := range orig {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(r.attempts, key)
		return nil
	}
	r.attempts[key] = kept
	return kept
}
