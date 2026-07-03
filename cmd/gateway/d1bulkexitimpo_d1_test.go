package main

import (
	"context"
	"testing"
)

func TestD1BulkExitImpo_processBulkRetry_dbErrorEarlyReturn(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	// The job-metadata SELECT errors against the unmatched mock, so
	// processBulkRetry logs and returns immediately without spawning any
	// agent commands. Called synchronously here (not via `go`).
	gw.processBulkRetry(999)
}

func TestD1BulkExitImpo_recomputeBulkJobCounters_noPanic(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	// The UPDATE errors against the unmatched mock and is swallowed; this
	// just verifies no panic occurs.
	gw.recomputeBulkJobCounters(999)
}

func TestD1BulkExitImpo_reactivateIPSecExit_dbErrorEarlyReturn(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	job := bulkJobMeta{ID: 1, Protocol: "ipsec", AgentID: "agent-a"}

	err := gw.reactivateIPSecExit(context.Background(), job, 5)
	if err == nil {
		t.Fatalf("expected error from ipsec_overlay_exits SELECT DB failure")
	}
}
