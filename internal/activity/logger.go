package activity

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	DefaultMaxFileBytes = 5 * 1024 * 1024 // 5 MiB per JSONL file
	DefaultMaxFiles     = 5               // active + 4 rotated files
)

// Event represents a redacted, append-only backend activity record.
type Event struct {
	SchemaVersion int    `json:"schema_version"`
	Sequence      uint64 `json:"sequence"`
	TimestampUTC  string `json:"timestamp_utc"`
	EventName     string `json:"event_name"`
	Outcome       string `json:"outcome"`
	Detail        string `json:"detail"`
}

// Logger writes bounded, rotated JSONL activity records into the NVMe state dir.
type Logger struct {
	mu           sync.Mutex
	path         string
	maxFileBytes int64
	maxFiles     int
	seq          uint64
}

// NewLogger creates an activity logger inside stateDir.
func NewLogger(stateDir string, maxFileBytes int64, maxFiles int) (*Logger, error) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, fmt.Errorf("create state dir: %w", err)
	}
	if maxFileBytes <= 0 {
		maxFileBytes = DefaultMaxFileBytes
	}
	if maxFiles <= 0 {
		maxFiles = DefaultMaxFiles
	}
	p := filepath.Join(stateDir, "activity.jsonl")
	l := &Logger{
		path:         p,
		maxFileBytes: maxFileBytes,
		maxFiles:     maxFiles,
	}
	l.seq = l.recoverLastSequence()
	return l, nil
}

func (l *Logger) recoverLastSequence() uint64 {
	f, err := os.Open(l.path)
	if err != nil {
		return 0
	}
	defer f.Close()

	var last uint64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var ev Event
		if err := json.Unmarshal(scanner.Bytes(), &ev); err == nil && ev.Sequence > last {
			last = ev.Sequence
		}
	}
	return last
}

// Log appends a single redacted event, rotating if the active file exceeds maxFileBytes.
func (l *Logger) Log(eventName, outcome, detail string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if info, err := os.Stat(l.path); err == nil && info.Size() >= l.maxFileBytes {
		if err := l.rotateLocked(); err != nil {
			return err
		}
	}

	l.seq++
	ev := Event{
		SchemaVersion: 1,
		Sequence:      l.seq,
		TimestampUTC:  time.Now().UTC().Format(time.RFC3339Nano),
		EventName:     eventName,
		Outcome:       outcome,
		Detail:        detail,
	}

	line, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	line = append(line, '\n')

	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(line)
	return err
}

func (l *Logger) rotateLocked() error {
	for i := l.maxFiles - 1; i >= 1; i-- {
		src := l.path
		if i > 1 {
			src = fmt.Sprintf("%s.%d", l.path, i-1)
		}
		dst := fmt.Sprintf("%s.%d", l.path, i)
		if _, err := os.Stat(src); err == nil {
			if err := os.Rename(src, dst); err != nil {
				return err
			}
		}
	}
	return nil
}

// Recent returns up to limit most recent events from the active JSONL file (newest first).
func (l *Logger) Recent(limit int) ([]Event, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if limit <= 0 {
		limit = 50
	}
	f, err := os.Open(l.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Event{}, nil
		}
		return nil, err
	}
	defer f.Close()

	var all []Event
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var ev Event
		if err := json.Unmarshal(scanner.Bytes(), &ev); err == nil {
			all = append(all, ev)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Reverse so newest is first, capped at limit.
	n := len(all)
	if n > limit {
		all = all[n-limit:]
	}
	out := make([]Event, len(all))
	for i := range all {
		out[i] = all[len(all)-1-i]
	}
	return out, nil
}
