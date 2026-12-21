package main

import (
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
