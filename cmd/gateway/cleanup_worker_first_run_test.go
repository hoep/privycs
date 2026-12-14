package main

import (
	"os"
	"regexp"
	"strings"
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

// Dropping expired partitions must come before the row-deleting functions:
// with a months-long backlog, cleanup_agent_logs otherwise spent over 40
// minutes deleting rows of partitions that were about to be dropped.
func TestCleanupWorker_ExpiredPartitionsFirst(t *testing.T) {
	src, err := os.ReadFile("cleanup_worker.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	start := strings.Index(s, "cleanupFunctions := []string{")
	if start < 0 {
		t.Fatal("cleanup function list not found")
	}
	list := s[start : start+strings.Index(s[start:], "\n\t}\n")]
	first := regexp.MustCompile(`"(cleanup_[a-z0-9_]+)"`).FindStringSubmatch(list)
	if first == nil || first[1] != "cleanup_expired_partitions" {
		t.Fatalf("first cleanup function = %v, want cleanup_expired_partitions", first)
	}
	if strings.Index(list, `"cleanup_empty_partitions"`) < strings.Index(list, `"cleanup_agent_logs"`) {
		t.Error("cleanup_empty_partitions must run after the row-deleting functions")
	}
}
