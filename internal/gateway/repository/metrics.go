package repository

import (
	"context"
	"database/sql"
	"time"
)

// MetricsRepository covers Postgres function-call SQL used by the
// metrics-aggregation pipeline. The aggregations themselves live as
// SQL functions inside the database (network_metrics_*, aggregate_*);
// this seam exists so handler code stops embedding the bare
// SELECT-function-name text and gets a typed boundary instead.
//
// Scope (Phase 2.3): one method covering three duplicate call sites
// for the daily-aggregation function. The other aggregation tiers
// (1min, 5min, hourly, plus the protocol-specific OpenVPN/IPSec daily
// rollups) appear once each and will be added when a second site
// makes them worth consolidating.
type MetricsRepository interface {
	// RunDailyMetricsAggregation invokes the Postgres
	// aggregate_all_metrics_to_daily() function. Used by the
	// AggregationWorker periodic tick and by the manual maintenance
	// backfill endpoint. The function call is intentionally
	// fire-and-discard at the SQL layer (no return value); errors
	// from the database surface as the method's return value.
	RunDailyMetricsAggregation(ctx context.Context) error

	// GetAggregationConfigRow returns *sql.Row with the 4-col
	// projection (enabled, timeseries_1min_interval_minutes,
	// one_min_5min_interval_minutes, five_min_hourly_interval_minutes)
	// from the newest data_retention_aggregation_config row
	// (ORDER BY created_at DESC LIMIT 1). Used by
	// HandleGetWorkerStatus. Pattern-D row-handoff -- the
	// WorkerConfiguration scan target lives in package main.
	GetAggregationConfigRow(ctx context.Context) *sql.Row

	// CountDailyMetricsLast7Days returns COUNT(*) of
	// network_metrics_daily rows in the trailing 7-day window. Used
	// by HandleBackfillAggregations to report how many daily rows
	// the backfill touched.
	CountDailyMetricsLast7Days(ctx context.Context) (int64, error)

	// RunAggregationFunctionRow invokes a named Postgres
	// aggregation function via SELECT * FROM <funcName>() and
	// returns *sql.Row scanning into (rows, window_start,
	// window_end, exec_time_ms). The funcName is interpolated into
	// the SQL text, so the caller MUST pass a trusted / whitelisted
	// function name -- HandleBackfillAggregations only ever passes
	// values from its own hard-coded aggregation-function slices.
	// Pattern-D row-handoff.
	RunAggregationFunctionRow(ctx context.Context, funcName string) *sql.Row

	// RunAggregateAllToOneMin invokes the Postgres
	// aggregate_all_to_1min() function (no return scan). Distinct
	// verbatim-literal method rather than a parameterized
	// funcName variant: the source had three separate literal SQL
	// strings for the full-chain backfill, and keeping them as
	// literals avoids turning static SQL into a dynamic
	// string-formatted construct.
	RunAggregateAllToOneMin(ctx context.Context) error

	// RunAggregateAllOneMinToFiveMin invokes the Postgres
	// aggregate_all_1min_to_5min() function (no return scan).
	RunAggregateAllOneMinToFiveMin(ctx context.Context) error

	// RunAggregateAllFiveMinToHourly invokes the Postgres
	// aggregate_all_5min_to_hourly() function (no return scan).
	RunAggregateAllFiveMinToHourly(ctx context.Context) error

	// RunGapBackfillFunctionRow invokes a named Postgres gap-
	// backfill function via SELECT * FROM <funcName>($1, $2) with
	// the time-window bounds, returning *sql.Row scanning into
	// (rows, exec_time_ms). As with RunAggregationFunctionRow the
	// funcName is interpolated, so the caller owns the trust
	// boundary on funcName -- see HandleBackfillGap. Pattern-D
	// row-handoff.
	RunGapBackfillFunctionRow(ctx context.Context, funcName string, startTime, endTime time.Time) *sql.Row
}
