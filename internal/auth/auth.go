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
	AuthFileName               = "auth.json"
	MinPasswordLength          = 12
	DefaultSessionTTL          = 12 * time.Hour
	DefaultMaxSessions         = 64
	DefaultMaxRateLimitKeys    = 1024
	DefaultGlobalMaxAttempts   = 15
	DefaultMaxConcurrentArgon2 = 2
	SessionCookieName          = "dropdock_session"
	CredentialSchemeV1         = "argon2id-v1"

	minArgon2Time    uint32 = 1
	maxArgon2Time    uint32 = 10
	minArgon2MemKiB  uint32 = 8 * 1024   // 8 MiB
	maxArgon2MemKiB  uint32 = 256 * 1024 // 256 MiB (bounded for 8 GB HP)
	minArgon2Threads uint8  = 1
	maxArgon2Threads uint8  = 8
	minArgon2KeyLen  uint32 = 16
	maxArgon2KeyLen  uint32 = 64
	minSaltBytes            = 16
	maxSaltBytes            = 64
)

var (
	ErrCredentialExists  = errors.New("owner credentials already exist; refusing to overwrite")
	ErrTempCleanupFailed = errors.New("credentials published, but temporary file cleanup failed")
	ErrTooManySessions   = errors.New("maximum active sessions reached")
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

// ValidateArgon2Params enforces safe bounds before calling argon2.IDKey.
func ValidateArgon2Params(p Argon2Params) error {
	if p.Time < minArgon2Time || p.Time > maxArgon2Time {
		return fmt.Errorf("argon2 time %d out of bounds [%d,%d]", p.Time, minArgon2Time, maxArgon2Time)
	}
	if p.Memory < minArgon2MemKiB || p.Memory > maxArgon2MemKiB {
		return fmt.Errorf("argon2 memory_kib %d out of bounds [%d,%d]", p.Memory, minArgon2MemKiB, maxArgon2MemKiB)
	}
	if p.Threads < minArgon2Threads || p.Threads > maxArgon2Threads {
		return fmt.Errorf("argon2 threads %d out of bounds [%d,%d]", p.Threads, minArgon2Threads, maxArgon2Threads)
	}
	if p.KeyLen < minArgon2KeyLen || p.KeyLen > maxArgon2KeyLen {
		return fmt.Errorf("argon2 key_len %d out of bounds [%d,%d]", p.KeyLen, minArgon2KeyLen, maxArgon2KeyLen)
	}
	return nil
}

// CredentialRecord is persisted in the HP NVMe service-state directory (0600).
type CredentialRecord struct {
	Scheme       string       `json:"scheme"`
	SaltB64      string       `json:"salt_b64"`
	HashB64      string       `json:"hash_b64"`
	Params       Argon2Params `json:"params"`
	CreatedAtUTC string       `json:"created_at_utc"`
}

func syncDir(dir string) error {
	df, err := os.Open(dir)
	if err != nil {
		return err
	}
	syncErr := df.Sync()
	closeErr := df.Close()
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}

// InitAuth hashes password with Argon2id, writes and syncs a temporary file in stateDir (0600),
// and publishes it atomically via os.Link without replacing an existing auth.json.
func InitAuth(stateDir string, password []byte, params Argon2Params) error {
	return initAuthWithHooks(stateDir, password, params, os.Link, os.Remove)
}

func initAuthWithHooks(
	stateDir string,
	password []byte,
	params Argon2Params,
	linkFn func(oldname, newname string) error,
	removeFn func(name string) error,
) error {
	if len(password) < MinPasswordLength {
		return fmt.Errorf("password must be at least %d bytes", MinPasswordLength)
	}
	if err := ValidateArgon2Params(params); err != nil {
		return err
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}

	salt := make([]byte, minSaltBytes)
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

	tmpFile, err := os.CreateTemp(stateDir, AuthFileName+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp credential file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpClosed := false
	cleanupTmp := true
	defer func() {
		if !tmpClosed {
			_ = tmpFile.Close()
		}
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmpFile.Chmod(0o600); err != nil {
		return err
	}
	if _, err := tmpFile.Write(data); err != nil {
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	tmpClosed = true

	finalPath := filepath.Join(stateDir, AuthFileName)
	if err := linkFn(tmpPath, finalPath); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ErrCredentialExists
		}
		return fmt.Errorf("publish credentials: %w", err)
	}

	// Sync parent directory immediately after publication so auth.json is durable even if temp cleanup fails.
	if err := syncDir(stateDir); err != nil {
		return fmt.Errorf("sync state dir after publication: %w", err)
	}

	if err := removeFn(tmpPath); err != nil {
		cleanupTmp = false // avoid redundant remove attempt in defer; caller handles ErrTempCleanupFailed
		return fmt.Errorf("%w: %v", ErrTempCleanupFailed, err)
	}
	cleanupTmp = false

	if err := syncDir(stateDir); err != nil {
		return fmt.Errorf("sync state dir after cleanup: %w", err)
	}
	return nil
}

// ValidateCredentialRecord checks scheme, Argon2 bounds, salt length, and digest length.
func ValidateCredentialRecord(rec *CredentialRecord) ([]byte, []byte, error) {
	if rec == nil {
		return nil, nil, errors.New("nil credential record")
	}
	if rec.Scheme != CredentialSchemeV1 {
		return nil, nil, errors.New("unsupported credential scheme")
	}
	if err := ValidateArgon2Params(rec.Params); err != nil {
		return nil, nil, err
	}
	salt, err := base64.RawStdEncoding.DecodeString(rec.SaltB64)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid salt encoding: %w", err)
	}
	if len(salt) < minSaltBytes || len(salt) > maxSaltBytes {
		return nil, nil, fmt.Errorf("invalid salt length %d", len(salt))
	}
	hash, err := base64.RawStdEncoding.DecodeString(rec.HashB64)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid hash encoding: %w", err)
	}
	if len(hash) != int(rec.Params.KeyLen) {
		return nil, nil, fmt.Errorf("digest length %d does not match key_len %d", len(hash), rec.Params.KeyLen)
	}
	return salt, hash, nil
}

// LoadCredential loads and validates auth.json from stateDir.
func LoadCredential(stateDir string) (*CredentialRecord, error) {
	data, err := os.ReadFile(filepath.Join(stateDir, AuthFileName))
	if err != nil {
		return nil, err
	}
	var rec CredentialRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, err
	}
	if _, _, err := ValidateCredentialRecord(&rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

// VerifyPassword checks password against rec in constant time after validating parameters and lengths.
func VerifyPassword(rec *CredentialRecord, password []byte) bool {
	if len(password) == 0 {
		return false
	}
	salt, expected, err := ValidateCredentialRecord(rec)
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

// SessionStore manages bounded in-memory sessions with expired-session cleanup.
type SessionStore struct {
	mu          sync.RWMutex
	sessions    map[string]Session
	ttl         time.Duration
	maxSessions int
}

func NewSessionStore(ttl time.Duration) *SessionStore {
	return NewSessionStoreWithLimit(ttl, DefaultMaxSessions)
}

func NewSessionStoreWithLimit(ttl time.Duration, maxSessions int) *SessionStore {
	if ttl <= 0 {
		ttl = DefaultSessionTTL
	}
	if maxSessions <= 0 {
		maxSessions = DefaultMaxSessions
	}
	return &SessionStore{
		sessions:    make(map[string]Session),
		ttl:         ttl,
		maxSessions: maxSessions,
	}
}

func randomToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Create prunes expired sessions and issues a new session, returning ErrTooManySessions
// if maxSessions active sessions already exist (never silently evicting an active session).
func (s *SessionStore) Create() (Session, error) {
	id, err := randomToken(32)
	if err != nil {
		return Session{}, err
	}
	csrf, err := randomToken(32)
	if err != nil {
		return Session{}, err
	}
	now := time.Now().UTC()
	sess := Session{
		ID:        id,
		CSRFToken: csrf,
		ExpiresAt: now.Add(s.ttl),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for k, v := range s.sessions {
		if now.After(v.ExpiresAt) {
			delete(s.sessions, k)
		}
	}
	if len(s.sessions) >= s.maxSessions {
		return Session{}, ErrTooManySessions
	}
	s.sessions[id] = sess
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

// Count returns the number of currently stored non-expired sessions (pruning expired ones).
func (s *SessionStore) Count() int {
	now := time.Now().UTC()
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.sessions {
		if now.After(v.ExpiresAt) {
			delete(s.sessions, k)
		}
	}
	return len(s.sessions)
}

// RateLimiter implements an atomic sliding-window login limiter with both per-key and global caps.
type RateLimiter struct {
	mu                sync.Mutex
	window            time.Duration
	maxAttempts       int
	globalMaxAttempts int
	maxKeys           int
	attempts          map[string][]time.Time
	globalAttempts    []time.Time
}

func NewRateLimiter(maxAttempts int, window time.Duration) *RateLimiter {
	return NewRateLimiterWithLimits(maxAttempts, maxAttempts*3, window, DefaultMaxRateLimitKeys)
}

func NewRateLimiterWithMaxKeys(maxAttempts int, window time.Duration, maxKeys int) *RateLimiter {
	return NewRateLimiterWithLimits(maxAttempts, maxAttempts*3, window, maxKeys)
}

func NewRateLimiterWithLimits(maxAttempts, globalMaxAttempts int, window time.Duration, maxKeys int) *RateLimiter {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	if globalMaxAttempts < maxAttempts {
		globalMaxAttempts = maxAttempts
	}
	if window <= 0 {
		window = 60 * time.Second
	}
	if maxKeys <= 0 {
		maxKeys = DefaultMaxRateLimitKeys
	}
	return &RateLimiter{
		window:            window,
		maxAttempts:       maxAttempts,
		globalMaxAttempts: globalMaxAttempts,
		maxKeys:           maxKeys,
		attempts:          make(map[string][]time.Time),
	}
}

// ReserveAttempt atomically checks both per-key and global limits and reserves an attempt slot.
// This eliminates TOCTOU races under concurrent login floods.
func (r *RateLimiter) ReserveAttempt(key string) (bool, time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-r.window)

	r.globalAttempts = pruneTimes(r.globalAttempts, cutoff)
	if len(r.globalAttempts) >= r.globalMaxAttempts {
		return false, calcRetryAfter(r.globalAttempts[0], r.window, now)
	}

	times := r.pruneLocked(key, cutoff)
	if len(times) >= r.maxAttempts {
		return false, calcRetryAfter(times[0], r.window, now)
	}

	if len(times) == 0 && len(r.attempts) >= r.maxKeys {
		// Evict expired entries first; if still full, evict only the single oldest key
		// so source-key churn cannot wipe all throttling state (and global limit still holds).
		for k := range r.attempts {
			r.pruneLocked(k, cutoff)
		}
		if len(r.attempts) >= r.maxKeys {
			var oldestKey string
			var oldestTime time.Time
			first := true
			for k, ts := range r.attempts {
				last := ts[len(ts)-1]
				if first || last.Before(oldestTime) {
					oldestKey = k
					oldestTime = last
					first = false
				}
			}
			if oldestKey != "" {
				delete(r.attempts, oldestKey)
			}
		}
	}

	r.attempts[key] = append(times, now)
	r.globalAttempts = append(r.globalAttempts, now)
	return true, 0
}

// Reset clears recorded per-key attempts after a successful login.
func (r *RateLimiter) Reset(key string) {
	r.mu.Lock()
	delete(r.attempts, key)
	r.mu.Unlock()
}

// KeyCount returns the number of tracked keys in the limiter.
func (r *RateLimiter) KeyCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.attempts)
}

func (r *RateLimiter) pruneLocked(key string, cutoff time.Time) []time.Time {
	kept := pruneTimes(r.attempts[key], cutoff)
	if len(kept) == 0 {
		delete(r.attempts, key)
		return nil
	}
	r.attempts[key] = kept
	return kept
}

func pruneTimes(orig []time.Time, cutoff time.Time) []time.Time {
	kept := orig[:0]
	for _, t := range orig {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	return kept
}

func calcRetryAfter(oldest time.Time, window time.Duration, now time.Time) time.Duration {
	d := oldest.Add(window).Sub(now)
	if d < time.Second {
		return time.Second
	}
	return d
}
