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
}
