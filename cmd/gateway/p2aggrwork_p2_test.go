package main

// Coverage for cmd/gateway/aggregation_worker.go:
//   runStartupCatchUp, runTimeseries1MinAggregations,
//   run1Min5MinAggregations, run5MinHourlyAggregations.
//
// Each of these issues a long sequence of aggregation-function calls via
// w.runAggregation / w.runSiteLatencyAggregation (and, for the daily tier
// invoked from runStartupCatchUp, repository.NewMetricsSQL). Every call is
// wrapped so a query error just logs and contributes 0 rows -- there is no
// panic path -- so exercising these against a sqlmock-backed *sql.DB with no
// expectations configured (every query errors "call was not expected")
// deterministically exercises the full function body without needing a real
// Postgres instance.

import "testing"

// TestP2AggrWorkRunTimeseries1MinAggregationsNoPanic exercises every
// timeseries->1min aggregation call path; each individual query fails
// against the unconfigured mock DB, which is handled internally (logged,
// contributes 0 rows), so the whole method must complete without panicking.
func TestP2AggrWorkRunTimeseries1MinAggregationsNoPanic(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	w := NewAggregationWorker(g)

	w.runTimeseries1MinAggregations()
}

// TestP2AggrWorkRun1Min5MinAggregationsNoPanic exercises every 1min->5min
// aggregation call path against the mock DB.
func TestP2AggrWorkRun1Min5MinAggregationsNoPanic(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	w := NewAggregationWorker(g)

	w.run1Min5MinAggregations()
}

// TestP2AggrWorkRun5MinHourlyAggregationsNoPanic exercises every
// 5min->hourly aggregation call path against the mock DB.
func TestP2AggrWorkRun5MinHourlyAggregationsNoPanic(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	w := NewAggregationWorker(g)

	w.run5MinHourlyAggregations()
}

// TestP2AggrWorkRunStartupCatchUpNoPanic exercises the full startup
// catch-up sequence (all four tiers run in order, each wrapped in
// runWithPanicRecovery) against the mock DB.
func TestP2AggrWorkRunStartupCatchUpNoPanic(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	w := NewAggregationWorker(g)

	w.runStartupCatchUp()
}
