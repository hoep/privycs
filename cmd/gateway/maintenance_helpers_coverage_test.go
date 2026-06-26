package main

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// Coverage tests for maintenance_helpers.go.
// Prefix "mhlp" (Maintenance HeLPer) keeps test/helper names distinct from the
// existing ScheduledMaintenanceWorker / DBMaintenanceAPIHandler tests.

// ---------------------------------------------------------------------------
// checkValidIdentifier (pure)
// ---------------------------------------------------------------------------

func TestMhlpCheckValidIdentifier(t *testing.T) {
	t.Parallel()
	valid := []string{"network_metrics_1min", "schema.table", "_underscore", "Abc123"}
	for _, name := range valid {
		if err := checkValidIdentifier(name); err != nil {
			t.Errorf("expected %q valid, got %v", name, err)
		}
	}
	invalid := []string{"", "1leading", "has space", "drop;table", "tbl--comment", "a'b"}
	for _, name := range invalid {
		if err := checkValidIdentifier(name); err == nil {
			t.Errorf("expected %q invalid", name)
		}
	}
}

// ---------------------------------------------------------------------------
// calculateOverallHealth (pure)
// ---------------------------------------------------------------------------

func TestMhlpCalculateOverallHealth(t *testing.T) {
	t.Parallel()
	g := &Gateway{}

	if status, action := g.calculateOverallHealth(nil, false); status != "disabled" || action == "" {
		t.Errorf("disabled worker wrong: %q %q", status, action)
	}

	healthy := []TierStatus{{Status: "healthy"}, {Status: "healthy"}}
	if status, action := g.calculateOverallHealth(healthy, true); status != "healthy" || action != "" {
		t.Errorf("all-healthy wrong: %q %q", status, action)
	}

	degraded := []TierStatus{{Status: "healthy"}, {Status: "warning"}}
	if status, _ := g.calculateOverallHealth(degraded, true); status != "degraded" {
		t.Errorf("warning tier should degrade, got %q", status)
	}

	critical := []TierStatus{{Status: "warning"}, {Status: "critical"}}
	if status, _ := g.calculateOverallHealth(critical, true); status != "critical" {
		t.Errorf("critical tier should be critical, got %q", status)
	}
}

// ---------------------------------------------------------------------------
// calculateTableHealth (pure)
// ---------------------------------------------------------------------------

func TestMhlpCalculateTableHealth(t *testing.T) {
	t.Parallel()
	if got := calculateTableHealth(nil); got != "healthy" {
		t.Errorf("empty should be healthy, got %q", got)
	}
	if got := calculateTableHealth([]TableCompletenessInfo{{Status: "healthy"}, {Status: "warning"}}); got != "warning" {
		t.Errorf("warning present should be warning, got %q", got)
	}
	if got := calculateTableHealth([]TableCompletenessInfo{{Status: "warning"}, {Status: "critical"}}); got != "critical" {
		t.Errorf("critical present should be critical, got %q", got)
	}
}

// ---------------------------------------------------------------------------
// initTableInfo (pure)
// ---------------------------------------------------------------------------

func TestMhlpInitTableInfo(t *testing.T) {
	t.Parallel()
	info := initTableInfo("network_metrics_1min", "1 minute")
	if info.TableName != "network_metrics_1min" || info.Granularity != "1 minute" {
		t.Errorf("fields not set: %+v", info)
	}
	if info.Status != "unknown" {
		t.Errorf("initial status should be unknown, got %q", info.Status)
	}
	if info.Gaps == nil {
		t.Errorf("gaps slice should be non-nil (initialized)")
	}
}

// ---------------------------------------------------------------------------
// calculateAnalysisStart (pure)
// ---------------------------------------------------------------------------

func TestMhlpCalculateAnalysisStart_ClampsToFirstTime(t *testing.T) {
	t.Parallel()
	// firstTime in the recent past (within the 24h window) -> start clamps to it.
	first := time.Now().Add(-2 * time.Hour)
	got := calculateAnalysisStart(first, time.Minute)
	if got.Before(first) {
		t.Errorf("analysis start must not precede firstTime: got %v < %v", got, first)
	}
}

func TestMhlpCalculateAnalysisStart_DailyTruncatesToMidnight(t *testing.T) {
	t.Parallel()
	// Very old firstTime so the window edge (not firstTime) drives the result.
	first := time.Now().Add(-365 * 24 * time.Hour)
	got := calculateAnalysisStart(first, 24*time.Hour)
	if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 {
		t.Errorf("daily interval should truncate to start of day, got %v", got)
	}
}

func TestMhlpCalculateAnalysisStart_HourlyTruncatesToHour(t *testing.T) {
	t.Parallel()
	first := time.Now().Add(-365 * 24 * time.Hour)
	got := calculateAnalysisStart(first, time.Hour)
	if got.Minute() != 0 || got.Second() != 0 {
		t.Errorf("hourly interval should truncate to start of hour, got %v", got)
	}
}

// ---------------------------------------------------------------------------
// calculateExpectedPoints (pure)
// ---------------------------------------------------------------------------

func TestMhlpCalculateExpectedPoints(t *testing.T) {
	t.Parallel()
	// End is anchored at NOW()-lag (lag = max(2*interval, 5min)). With a start
	// well in the past, expect a large positive count.
	start := time.Now().Add(-3 * time.Hour)
	if got := calculateExpectedPoints(start, time.Minute); got <= 0 {
		t.Errorf("past start should yield positive expected points, got %d", got)
	}
	// Start in the future -> no complete intervals.
	future := time.Now().Add(2 * time.Hour)
	if got := calculateExpectedPoints(future, time.Minute); got != 0 {
		t.Errorf("future start should yield 0, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// getTableTimeRange (sqlmock)
// ---------------------------------------------------------------------------

func TestMhlpGetTableTimeRange_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	first := time.Now().Add(-48 * time.Hour)
	last := time.Now().Add(-1 * time.Hour)
	mock.ExpectQuery(`SELECT MIN\(time\), MAX\(time\) FROM network_metrics_1min`).
		WillReturnRows(sqlmock.NewRows([]string{"min", "max"}).AddRow(first, last))

	gotFirst, gotLast := getTableTimeRange(context.Background(), db, "network_metrics_1min")
	if gotFirst.IsZero() || gotLast.IsZero() {
		t.Fatalf("expected non-zero range, got %v %v", gotFirst, gotLast)
	}
	if !gotFirst.Equal(first) || !gotLast.Equal(last) {
		t.Errorf("range mismatch: %v %v", gotFirst, gotLast)
	}
}

func TestMhlpGetTableTimeRange_InvalidTableName(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	// No query expected: identifier check fails closed before any DB call.
	f, l := getTableTimeRange(context.Background(), db, "bad name; drop")
	if !f.IsZero() || !l.IsZero() {
		t.Errorf("invalid table should yield zero times, got %v %v", f, l)
	}
}

func TestMhlpGetTableTimeRange_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT MIN\(time\), MAX\(time\) FROM network_metrics_1min`).
		WillReturnError(context.DeadlineExceeded)
	f, l := getTableTimeRange(context.Background(), db, "network_metrics_1min")
	if !f.IsZero() || !l.IsZero() {
		t.Errorf("query error should yield zero times, got %v %v", f, l)
	}
}

// ---------------------------------------------------------------------------
// getActualPoints (sqlmock)
// ---------------------------------------------------------------------------

func TestMhlpGetActualPoints_Counts(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	start := time.Now().Add(-24 * time.Hour)
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT time\)\s+FROM network_metrics_1min`).
		WithArgs(start).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(42))

	if got := getActualPoints(context.Background(), db, "network_metrics_1min", start); got != 42 {
		t.Fatalf("expected 42 points, got %d", got)
	}
}

func TestMhlpGetActualPoints_ErrorReturnsZero(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	start := time.Now()
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT time\)`).
		WithArgs(start).
		WillReturnError(context.DeadlineExceeded)

	if got := getActualPoints(context.Background(), db, "network_metrics_1min", start); got != 0 {
		t.Fatalf("query error should yield 0, got %d", got)
	}
}

func TestMhlpGetActualPoints_ServerMetricsUsesTimestampColumn(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	start := time.Now()
	// server_metrics_* tables resolve to the "timestamp" time column.
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT timestamp\)\s+FROM server_metrics_1min`).
		WithArgs(start).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))

	if got := getActualPoints(context.Background(), db, "server_metrics_1min", start); got != 7 {
		t.Fatalf("expected 7, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// countSourceDataInGap (sqlmock)
// ---------------------------------------------------------------------------

func TestMhlpCountSourceDataInGap_TimeColumn(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}
	start := time.Now().Add(-2 * time.Hour)
	end := time.Now().Add(-1 * time.Hour)
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM network_metrics_1min\s+WHERE time >= \$1 AND time < \$2`).
		WithArgs(start, end).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(15))

	if got := g.countSourceDataInGap(context.Background(), db, "network_metrics_1min", start, end); got != 15 {
		t.Fatalf("expected 15, got %d", got)
	}
}

func TestMhlpCountSourceDataInGap_FallsBackToTimestampColumn(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}
	start := time.Now().Add(-2 * time.Hour)
	end := time.Now().Add(-1 * time.Hour)
	// First query (time column) fails -> falls back to timestamp column.
	mock.ExpectQuery(`WHERE time >= \$1 AND time < \$2`).
		WithArgs(start, end).
		WillReturnError(context.DeadlineExceeded)
	mock.ExpectQuery(`WHERE timestamp >= \$1 AND timestamp < \$2`).
		WithArgs(start, end).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(9))

	if got := g.countSourceDataInGap(context.Background(), db, "server_metrics_1min", start, end); got != 9 {
		t.Fatalf("expected 9 from timestamp fallback, got %d", got)
	}
}

func TestMhlpCountSourceDataInGap_BothFailReturnsZero(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}
	start := time.Now().Add(-2 * time.Hour)
	end := time.Now().Add(-1 * time.Hour)
	mock.ExpectQuery(`WHERE time >= \$1`).WithArgs(start, end).WillReturnError(context.DeadlineExceeded)
	mock.ExpectQuery(`WHERE timestamp >= \$1`).WithArgs(start, end).WillReturnError(context.DeadlineExceeded)

	if got := g.countSourceDataInGap(context.Background(), db, "weird_table", start, end); got != 0 {
		t.Fatalf("both failures should yield 0, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// checkTierStatus (sqlmock)
// ---------------------------------------------------------------------------

func TestMhlpCheckTierStatus_NoData(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}
	mock.ExpectQuery(`SELECT MAX\(time\) FROM network_metrics_5min`).
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(nil))

	tier := g.checkTierStatus(context.Background(), db, "1min->5min", "network_metrics_1min", "network_metrics_5min", 5)
	if tier.Status != "critical" || tier.TimeSinceLastRun != "no data" {
		t.Fatalf("null MAX should be critical/no data, got %q %q", tier.Status, tier.TimeSinceLastRun)
	}
}

func TestMhlpCheckTierStatus_InvalidTargetTable(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	g := &Gateway{}
	// Invalid identifier short-circuits before any query.
	tier := g.checkTierStatus(context.Background(), db, "tier", "src", "bad;table", 5)
	if tier.Status != "critical" || tier.TimeSinceLastRun != "invalid configuration" {
		t.Fatalf("invalid target should be critical/invalid configuration, got %q %q", tier.Status, tier.TimeSinceLastRun)
	}
}

func TestMhlpCheckTierStatus_Healthy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}
	// Recent aggregation -> within warning threshold (4x of 5min = 20min).
	recent := time.Now().Add(-2 * time.Minute)
	mock.ExpectQuery(`SELECT MAX\(time\) FROM network_metrics_5min`).
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(recent))
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT time\)\s+FROM network_metrics_5min`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(100))

	tier := g.checkTierStatus(context.Background(), db, "1min->5min", "network_metrics_1min", "network_metrics_5min", 5)
	if tier.Status != "healthy" {
		t.Fatalf("recent aggregation should be healthy, got %q", tier.Status)
	}
	if tier.LastAggregation.IsZero() {
		t.Errorf("last aggregation should be set")
	}
}

func TestMhlpCheckTierStatus_Critical_TooOld(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}
	// 10h old vs 5min interval: far beyond 8x critical threshold (40min).
	old := time.Now().Add(-10 * time.Hour)
	mock.ExpectQuery(`SELECT MAX\(time\) FROM network_metrics_5min`).
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(old))
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT time\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	tier := g.checkTierStatus(context.Background(), db, "1min->5min", "network_metrics_1min", "network_metrics_5min", 5)
	if tier.Status != "critical" {
		t.Fatalf("stale aggregation should be critical, got %q", tier.Status)
	}
}

// ---------------------------------------------------------------------------
// detectGaps (sqlmock)
// ---------------------------------------------------------------------------

func TestMhlpDetectGaps_SourceAwareFindsGap(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}
	start := time.Now().Add(-24 * time.Hour)
	missing := time.Now().Add(-3 * time.Hour).Truncate(time.Minute)
	// network_metrics_1min has a known source -> source-aware CTE query.
	mock.ExpectQuery(`expected_from_source`).
		WithArgs(start).
		WillReturnRows(sqlmock.NewRows([]string{"expected_time"}).AddRow(missing))

	gaps := g.detectGaps(context.Background(), db, "network_metrics_1min", start, time.Minute)
	if len(gaps) != 1 {
		t.Fatalf("expected 1 gap, got %d", len(gaps))
	}
	if !gaps[0].HasSourceData || !gaps[0].IsBackfillable || gaps[0].GapReason != "pending_aggregation" {
		t.Errorf("source-aware gap metadata wrong: %+v", gaps[0])
	}
	if gaps[0].MissingPoints != 1 {
		t.Errorf("each gap is a single missing point, got %d", gaps[0].MissingPoints)
	}
}

func TestMhlpDetectGaps_QueryErrorReturnsEmpty(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{}
	start := time.Now().Add(-24 * time.Hour)
	mock.ExpectQuery(`expected_from_source`).
		WithArgs(start).
		WillReturnError(context.DeadlineExceeded)

	gaps := g.detectGaps(context.Background(), db, "network_metrics_1min", start, time.Minute)
	if len(gaps) != 0 {
		t.Fatalf("query error should yield no gaps, got %d", len(gaps))
	}
}
