package main

import (
	"testing"
	"time"
)

func TestCleanupInitialDelay(t *testing.T) {
	now := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	interval := 6 * time.Hour

	// Never cleaned up: a few minutes, not a full interval (every restart
	// used to restart that wait).
	if d, overdue := cleanupInitialDelay(time.Time{}, now, interval); overdue || d != cleanupFirstRunDelay {
		t.Errorf("never run: got %v overdue=%v, want %v", d, overdue, cleanupFirstRunDelay)
	}
	// Overdue: run now, then a full interval.
	if d, overdue := cleanupInitialDelay(now.Add(-7*time.Hour), now, interval); !overdue || d != interval {
		t.Errorf("overdue: got %v overdue=%v", d, overdue)
	}
	// Ran 2 h ago: next run in 4 h.
	if d, overdue := cleanupInitialDelay(now.Add(-2*time.Hour), now, interval); overdue || d != 4*time.Hour {
		t.Errorf("scheduled: got %v overdue=%v", d, overdue)
	}
	if cleanupFirstRunDelay <= 0 || cleanupFirstRunDelay > 15*time.Minute {
		t.Errorf("cleanupFirstRunDelay = %v, want a few minutes", cleanupFirstRunDelay)
	}
}
