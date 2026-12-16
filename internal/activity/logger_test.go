package activity

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLogger_AppendRecoverAndRotate(t *testing.T) {
	dir := t.TempDir()
	// Small maxFileBytes to trigger rotation.
	l, err := NewLogger(dir, 200, 3)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}

	for i := 0; i < 6; i++ {
		if err := l.Log("test_event", "ok", "redacted detail"); err != nil {
			t.Fatalf("Log %d: %v", i, err)
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "activity.jsonl.1")); err != nil {
		t.Errorf("expected rotated file activity.jsonl.1: %v", err)
	}

	// Re-open logger and verify monotonic sequence continues.
	l2, err := NewLogger(dir, 200, 3)
	if err != nil {
		t.Fatalf("re-open NewLogger: %v", err)
	}
	if err := l2.Log("after_restart", "ok", "detail"); err != nil {
		t.Fatalf("Log after restart: %v", err)
	}

	events, err := l2.Recent(10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(events) == 0 || events[0].Sequence != 7 || events[0].EventName != "after_restart" {
		t.Fatalf("unexpected newest event: %+v", events)
	}

	// Remove active file so only rotated activity.jsonl.1 remains, then verify sequence recovers from rotated file.
	if err := os.Remove(filepath.Join(dir, "activity.jsonl")); err != nil {
		t.Fatalf("remove active log: %v", err)
	}
	l3, err := NewLogger(dir, 200, 3)
	if err != nil {
		t.Fatalf("NewLogger from rotated only: %v", err)
	}
	if err := l3.Log("after_rotation_gap", "ok", "detail"); err != nil {
		t.Fatalf("Log after rotation gap: %v", err)
	}
	events3, err := l3.Recent(5)
	if err != nil {
		t.Fatalf("Recent after rotation gap: %v", err)
	}
	if len(events3) == 0 || events3[0].Sequence <= 5 {
		t.Fatalf("expected sequence recovered from rotated log (>5), got %+v", events3)
	}

	// Append an incomplete trailing JSONL record (simulating a mid-write crash) and verify recovery.
	f, err := os.OpenFile(filepath.Join(dir, "activity.jsonl"), os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatalf("open for partial write: %v", err)
	}
	if _, err := f.WriteString(`{"sequence":999,"event_name":"partial`); err != nil {
		t.Fatalf("write partial line: %v", err)
	}
	_ = f.Close()

	l4, err := NewLogger(dir, 200, 3)
	if err != nil {
		t.Fatalf("NewLogger should tolerate incomplete trailing JSONL record, got: %v", err)
	}
	events4, err := l4.Recent(5)
	if err != nil {
		t.Fatalf("Recent should tolerate incomplete trailing JSONL record, got: %v", err)
	}
	if len(events4) == 0 || events4[0].EventName != "after_rotation_gap" {
		t.Fatalf("expected last valid event after_rotation_gap, got %+v", events4)
	}
}

func TestLogger_RepairIncompleteTailAndMonotonicRestart(t *testing.T) {
	dir := t.TempDir()
	l1, err := NewLogger(dir, 4096, 3)
	if err != nil {
		t.Fatalf("NewLogger 1: %v", err)
	}
	if err := l1.Log("first_valid", "ok", "detail1"); err != nil {
		t.Fatalf("Log 1: %v", err)
	}

	// 2. Append an incomplete event without newline.
	f, err := os.OpenFile(filepath.Join(dir, "activity.jsonl"), os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := f.WriteString(`{"sequence":99,"event_name":"partial`); err != nil {
		t.Fatalf("write partial: %v", err)
	}
	_ = f.Close()

	// 3. Restart the logger (must repair/truncate incomplete tail).
	l2, err := NewLogger(dir, 4096, 3)
	if err != nil {
		t.Fatalf("NewLogger 2: %v", err)
	}
	// 4. Append another valid event.
	if err := l2.Log("second_valid", "ok", "detail2"); err != nil {
		t.Fatalf("Log 2: %v", err)
	}

	// 5. Restart the logger again.
	l3, err := NewLogger(dir, 4096, 3)
	if err != nil {
		t.Fatalf("NewLogger 3: %v", err)
	}
	// 6. Verify valid records remain readable and sequences are monotonic (2 then 1).
	events, err := l3.Recent(10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 valid events, got %d: %+v", len(events), events)
	}
	if events[0].Sequence != 2 || events[0].EventName != "second_valid" || events[1].Sequence != 1 || events[1].EventName != "first_valid" {
		t.Fatalf("unexpected sequence/order after repair: %+v", events)
	}
}

func TestLogger_MaxFilesValidationAndBoundedRotation(t *testing.T) {
	dir := t.TempDir()
	if _, err := NewLogger(dir, 200, 1); err == nil {
		t.Fatal("expected maxFiles=1 to be rejected")
	}

	l, err := NewLogger(dir, 200, 2)
	if err != nil {
		t.Fatalf("NewLogger(maxFiles=2): %v", err)
	}
	for i := 0; i < 20; i++ {
		if err := l.Log("bounded_ev", "ok", "payload"); err != nil {
			t.Fatalf("Log %d: %v", i, err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) > 2 {
		t.Fatalf("expected at most 2 log files with maxFiles=2, got %d", len(entries))
	}
	info, err := os.Stat(filepath.Join(dir, "activity.jsonl"))
	if err != nil {
		t.Fatalf("Stat active log: %v", err)
	}
	if info.Size() >= 400 {
		t.Fatalf("active log grew unexpectedly large: %d bytes", info.Size())
	}
}

func TestLogger_PartialWriteRollback(t *testing.T) {
	dir := t.TempDir()
	l, err := NewLogger(dir, 4096, 3)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	if err := l.Log("valid_before", "ok", "first"); err != nil {
		t.Fatalf("Log 1: %v", err)
	}
	preInfo, err := os.Stat(filepath.Join(dir, "activity.jsonl"))
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	// Inject partial write (writes 10 bytes then returns io.ErrShortWrite).
	l.writeFn = func(f *os.File, p []byte) (int, error) {
		n, _ := f.Write(p[:10])
		return n, io.ErrShortWrite
	}
	if err := l.Log("partial_fail", "err", "boom"); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("expected io.ErrShortWrite, got: %v", err)
	}

	// File size must be rolled back to pre-append size.
	postInfo, err := os.Stat(filepath.Join(dir, "activity.jsonl"))
	if err != nil {
		t.Fatalf("Stat post rollback: %v", err)
	}
	if postInfo.Size() != preInfo.Size() {
		t.Fatalf("expected rollback to size %d, got %d", preInfo.Size(), postInfo.Size())
	}

	// Restore real writeFn and verify subsequent append succeeds cleanly with monotonic seq=2.
	l.writeFn = func(f *os.File, b []byte) (int, error) { return f.Write(b) }
	if err := l.Log("valid_after", "ok", "second"); err != nil {
		t.Fatalf("Log after rollback: %v", err)
	}
	events, err := l.Recent(10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(events) != 2 || events[0].Sequence != 2 || events[0].EventName != "valid_after" {
		t.Fatalf("unexpected events after rollback: %+v", events)
	}
}

func TestLogger_PartialWriteFailedRollbackMarksUnhealthy(t *testing.T) {
	dir := t.TempDir()
	l, err := NewLogger(dir, 4096, 3)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	if err := l.Log("valid_before", "ok", "first"); err != nil {
		t.Fatalf("Log 1: %v", err)
	}

	rbErr := errors.New("simulated truncate failure")
	l.writeFn = func(f *os.File, p []byte) (int, error) {
		n, _ := f.Write(p[:8])
		return n, io.ErrShortWrite
	}
	l.rollbackFn = func(_ string, _ int64) error {
		return rbErr
	}

	err = l.Log("partial_and_rb_fail", "err", "boom")
	if !errors.Is(err, io.ErrShortWrite) || !errors.Is(err, rbErr) {
		t.Fatalf("expected joined write+rollback error, got: %v", err)
	}

	// Restore hooks; logger must remain unhealthy and reject subsequent appends.
	l.writeFn = func(f *os.File, b []byte) (int, error) { return f.Write(b) }
	l.rollbackFn = truncateAndSync
	if err := l.Log("should_be_rejected", "ok", "blocked"); err == nil {
		t.Fatal("expected unhealthy logger to reject subsequent Log()")
	}
}
