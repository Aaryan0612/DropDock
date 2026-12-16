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
//   - Startup repairs any incomplete trailing fragment in the active log before allowing appends.
type Logger struct {
	mu             sync.Mutex
	stateDir       string
	path           string
	maxFileBytes   int64
	maxFiles       int
	seq            uint64
	unhealthy      bool
	unhealthyErr   error
	pendingDirSync bool

	// Test hooks for deterministic failure injection (default to real OS operations).
	writeFn    func(f *os.File, p []byte) (int, error)
	syncFileFn func(f *os.File) error
	syncDirFn  func(dir string) error
	rollbackFn func(path string, size int64) error
}

// NewLogger creates an activity logger inside stateDir, validates maxFiles >= 2 (0 uses DefaultMaxFiles),
// repairs any incomplete trailing record in the active log, and recovers the highest monotonic sequence
// across the active log and any rotated log files.
func NewLogger(stateDir string, maxFileBytes int64, maxFiles int) (*Logger, error) {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, fmt.Errorf("create state dir: %w", err)
	}
	if maxFileBytes <= 0 {
		maxFileBytes = DefaultMaxFileBytes
	}
	if maxFiles == 0 {
		maxFiles = DefaultMaxFiles
	} else if maxFiles < 2 {
		return nil, fmt.Errorf("maxFiles must be at least 2 (got %d)", maxFiles)
	}

	p := filepath.Join(stateDir, "activity.jsonl")
	l := &Logger{
		stateDir:     stateDir,
		path:         p,
		maxFileBytes: maxFileBytes,
		maxFiles:     maxFiles,
		writeFn:      func(f *os.File, b []byte) (int, error) { return f.Write(b) },
		syncFileFn:   func(f *os.File) error { return f.Sync() },
		syncDirFn:    syncDir,
		rollbackFn:   truncateAndSync,
	}
	if err := l.repairActiveLog(); err != nil {
		return nil, fmt.Errorf("repair active activity log: %w", err)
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

// repairActiveLog ensures the active JSONL file ends cleanly at a valid newline-terminated record.
// An incomplete/invalid trailing fragment is truncated to the last valid complete newline,
// and a valid unterminated trailing record is finished with a newline, then synced.
func (l *Logger) repairActiveLog() error {
	f, err := os.OpenFile(l.path, os.O_RDWR, 0o600)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}

	var offset int64
	var lastValidNewlineEnd int64
	needNewline := false

	r := bufio.NewReaderSize(f, 64*1024)
	for {
		line, readErr := r.ReadBytes('\n')
		n := int64(len(line))
		if n > 0 {
			hasNL := line[n-1] == '\n'
			trimmed := bytes.TrimSpace(line)
			if hasNL {
				if len(trimmed) > 0 {
					var ev Event
					if uErr := json.Unmarshal(trimmed, &ev); uErr != nil {
						_ = f.Close()
						return fmt.Errorf("corrupt non-trailing record in %s: %w", filepath.Base(l.path), uErr)
					}
				}
				offset += n
				lastValidNewlineEnd = offset
			} else {
				// Trailing bytes without newline.
				if len(trimmed) > 0 {
					var ev Event
					if uErr := json.Unmarshal(trimmed, &ev); uErr == nil {
						needNewline = true
					}
				}
				offset += n
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			_ = f.Close()
			return readErr
		}
	}

	if needNewline {
		if _, err := f.Seek(0, io.SeekEnd); err != nil {
			_ = f.Close()
			return err
		}
		if _, err := f.Write([]byte{'\n'}); err != nil {
			_ = f.Close()
			return err
		}
		if err := f.Sync(); err != nil {
			_ = f.Close()
			return err
		}
		return f.Close()
	}

	if info.Size() > lastValidNewlineEnd {
		if err := f.Truncate(lastValidNewlineEnd); err != nil {
			_ = f.Close()
			return err
		}
		if err := f.Sync(); err != nil {
			_ = f.Close()
			return err
		}
	}
	return f.Close()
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

func truncateAndSync(path string, size int64) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := f.Truncate(size); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// Log appends a single redacted event, rotating if the active file exceeds maxFileBytes,
// and syncs the record (and parent directory on creation/rotation) to disk.
// On a partial or failed write, it rolls back to the pre-append size; if rollback fails,
// the logger is marked unhealthy and rejects subsequent appends until recovery.
func (l *Logger) Log(eventName, outcome, detail string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.unhealthy {
		return fmt.Errorf("activity logger unhealthy: %w", l.unhealthyErr)
	}

	info, statErr := os.Stat(l.path)
	createdNew := os.IsNotExist(statErr)
	var preSize int64
	if statErr == nil {
		if info.Size() >= l.maxFileBytes {
			if err := l.rotateLocked(); err != nil {
				return err
			}
			createdNew = true
			preSize = 0
		} else {
			preSize = info.Size()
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
		l.seq--
		return err
	}
	line = append(line, '\n')

	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		l.seq--
		return err
	}

	n, writeErr := l.writeFn(f, line)
	if writeErr != nil || n != len(line) {
		if writeErr == nil {
			writeErr = io.ErrShortWrite
		}
		return l.handleUncertainWrite(f, writeErr, preSize, createdNew)
	}

	if syncErr := l.syncFileFn(f); syncErr != nil {
		return l.handleUncertainWrite(f, syncErr, preSize, createdNew)
	}
	if err := f.Close(); err != nil {
		return err
	}
	if createdNew || l.pendingDirSync {
		if err := l.syncDirFn(l.stateDir); err != nil {
			l.pendingDirSync = true
			return fmt.Errorf("sync activity state dir: %w", err)
		}
		l.pendingDirSync = false
	}
	return nil
}

func (l *Logger) handleUncertainWrite(f *os.File, cause error, preSize int64, createdNew bool) error {
	if closeErr := f.Close(); closeErr != nil {
		cause = errors.Join(cause, closeErr)
	}
	if rbErr := l.rollbackFn(l.path, preSize); rbErr != nil {
		l.unhealthy = true
		l.unhealthyErr = errors.Join(cause, fmt.Errorf("rollback failed: %w", rbErr))
		return l.unhealthyErr
	}
	l.seq--
	if createdNew || l.pendingDirSync {
		if dirErr := l.syncDirFn(l.stateDir); dirErr != nil {
			l.pendingDirSync = true
			return errors.Join(cause, fmt.Errorf("sync activity state dir after rollback: %w", dirErr))
		}
		l.pendingDirSync = false
	}
	return cause
}

func (l *Logger) rotateLocked() error {
	mutated := false
	for i := l.maxFiles - 1; i >= 1; i-- {
		src := l.path
		if i > 1 {
			src = fmt.Sprintf("%s.%d", l.path, i-1)
		}
		dst := fmt.Sprintf("%s.%d", l.path, i)
		if _, err := os.Stat(src); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			if mutated {
				if syncErr := l.syncDirFn(l.stateDir); syncErr != nil {
					return errors.Join(err, fmt.Errorf("sync activity dir after partial rotation: %w", syncErr))
				}
			}
			return err
		}
		if err := os.Rename(src, dst); err != nil {
			if mutated {
				if syncErr := l.syncDirFn(l.stateDir); syncErr != nil {
					return errors.Join(err, fmt.Errorf("sync activity dir after partial rotation: %w", syncErr))
				}
			}
			return err
		}
		mutated = true
	}
	if mutated {
		if err := l.syncDirFn(l.stateDir); err != nil {
			return fmt.Errorf("sync activity dir after rotation: %w", err)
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
