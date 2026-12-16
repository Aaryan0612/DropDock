package activity

import (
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
