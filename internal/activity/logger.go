package activity

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
// Durability contract:
//   - Creating a new active log or rotating files syncs the parent directory and propagates errors.
//   - Each Log call opens with O_APPEND (0600), writes one JSONL line, calls f.Sync(), and checks f.Close().
//   - Recovery across active and rotated logs tolerates an incomplete trailing JSONL line from a crash.
type Logger struct {
	mu           sync.Mutex
	stateDir     string
	path         string
	maxFileBytes int64
	maxFiles     int
	seq          uint64
}

// NewLogger creates an activity logger inside stateDir and recovers the highest monotonic sequence
// across the active log and any rotated log files.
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
		stateDir:     stateDir,
		path:         p,
		maxFileBytes: maxFileBytes,
		maxFiles:     maxFiles,
	}
	seq, err := l.recoverLastSequence()
	if err != nil {
		return nil, fmt.Errorf("recover activity sequence: %w", err)
	}
	l.seq = seq
	return l, nil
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

func (l *Logger) recoverLastSequence() (uint64, error) {
	var maxSeq uint64
	paths := make([]string, 0, l.maxFiles)
	paths = append(paths, l.path)
	for i := 1; i < l.maxFiles; i++ {
		paths = append(paths, fmt.Sprintf("%s.%d", l.path, i))
	}

	for _, p := range paths {
		seq, err := maxSequenceInFile(p)
		if err != nil {
			return 0, err
		}
		if seq > maxSeq {
			maxSeq = seq
		}
	}
	return maxSeq, nil
}

func maxSequenceInFile(path string) (uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	defer f.Close()

	var maxSeq uint64
	r := bufio.NewReaderSize(f, 64*1024)
	for {
		line, readErr := r.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var ev Event
			if err := json.Unmarshal(trimmed, &ev); err == nil {
				if ev.Sequence > maxSeq {
					maxSeq = ev.Sequence
				}
			} else if !errors.Is(readErr, io.EOF) {
				// Ignore incomplete trailing record at EOF; propagate if a non-trailing record is corrupt.
				return 0, fmt.Errorf("corrupt non-trailing record in %s: %w", filepath.Base(path), err)
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return 0, fmt.Errorf("read %s: %w", filepath.Base(path), readErr)
		}
	}
	return maxSeq, nil
}

// Log appends a single redacted event, rotating if the active file exceeds maxFileBytes,
// and syncs the record (and parent directory on creation/rotation) to disk.
func (l *Logger) Log(eventName, outcome, detail string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	_, statErr := os.Stat(l.path)
	createdNew := os.IsNotExist(statErr)
	if statErr == nil {
		if info, err := os.Stat(l.path); err == nil && info.Size() >= l.maxFileBytes {
			if err := l.rotateLocked(); err != nil {
				return err
			}
			createdNew = true
		}
	} else if !createdNew {
		return statErr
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

	if _, err := f.Write(line); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if createdNew {
		if err := syncDir(l.stateDir); err != nil {
			return fmt.Errorf("sync activity state dir: %w", err)
		}
	}
	return nil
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
	if err := syncDir(l.stateDir); err != nil {
		return fmt.Errorf("sync activity dir after rotation: %w", err)
	}
	return nil
}

// Recent returns up to limit most recent events from the active JSONL file (newest first),
// tolerating an incomplete trailing record at EOF.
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
	r := bufio.NewReaderSize(f, 64*1024)
	for {
		line, readErr := r.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var ev Event
			if err := json.Unmarshal(trimmed, &ev); err == nil {
				all = append(all, ev)
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return nil, readErr
		}
	}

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
