package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// MetricsSQL is the production *sql.DB-backed MetricsRepository.
type MetricsSQL struct {
	db *sql.DB
}

// NewMetricsSQL returns a MetricsSQL bound to the given *sql.DB.
func NewMetricsSQL(db *sql.DB) *MetricsSQL {
	return &MetricsSQL{db: db}
}

// RunDailyMetricsAggregation migrated from three sites:
//   - cmd/gateway/aggregation_worker.go::runHourlyDailyAggregations
//     (periodic worker tick)
//   - cmd/gateway/maintenance_handlers.go (manual backfill, daily branch)
//   - cmd/gateway/maintenance_handlers.go (manual backfill, full-chain branch)
//
// SQL preserved verbatim.
func (r *MetricsSQL) RunDailyMetricsAggregation(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "SELECT aggregate_all_metrics_to_daily()")
	return err
}

// GetAggregationConfigRow migrated from
// cmd/gateway/maintenance_handlers.go's HandleGetWorkerStatus. SQL
// preserved verbatim including the ORDER BY created_at DESC LIMIT 1
// that selects the newest config row.
func (r *MetricsSQL) GetAggregationConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT enabled, timeseries_1min_interval_minutes,
		       one_min_5min_interval_minutes, five_min_hourly_interval_minutes
		FROM data_retention_aggregation_config
		ORDER BY created_at DESC LIMIT 1
	`)
}

// CountDailyMetricsLast7Days migrated from
// cmd/gateway/maintenance_handlers.go's HandleBackfillAggregations
// daily branch. SQL preserved verbatim including the
// NOW() - INTERVAL '7 days' window.
func (r *MetricsSQL) CountDailyMetricsLast7Days(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM network_metrics_daily WHERE time >= NOW() - INTERVAL '7 days'").Scan(&n)
	return n, err
}

// RunAggregationFunctionRow migrated from four byte-identical sites
// in cmd/gateway/maintenance_handlers.go's HandleBackfillAggregations
// (daily protocol rollups, 5min->hourly, 1min->5min,
// timeseries->1min branches). SQL shape preserved verbatim:
// SELECT * FROM <funcName>() returning (rows, window_start,
// window_end, exec_time_ms).
func (r *MetricsSQL) RunAggregationFunctionRow(ctx context.Context, funcName string) *sql.Row {
	// #nosec G201 -- funcName is supplied only from the handler's
	// hard-coded aggregation-function name slices, never from user
	// input. The trust boundary is documented on the interface.
	return r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT * FROM %s()", funcName))
}

// RunAggregateAllToOneMin migrated from
// cmd/gateway/maintenance_handlers.go's full-chain backfill (step 1).
// SQL preserved verbatim as a literal -- not a parameterized funcName
// variant -- so the static SQL stays static.
func (r *MetricsSQL) RunAggregateAllToOneMin(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "SELECT aggregate_all_to_1min()")
	return err
}

// RunAggregateAllOneMinToFiveMin migrated from
// cmd/gateway/maintenance_handlers.go's full-chain backfill (step 2).
func (r *MetricsSQL) RunAggregateAllOneMinToFiveMin(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "SELECT aggregate_all_1min_to_5min()")
	return err
}

// RunAggregateAllFiveMinToHourly migrated from
// cmd/gateway/maintenance_handlers.go's full-chain backfill (step 3).
func (r *MetricsSQL) RunAggregateAllFiveMinToHourly(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, "SELECT aggregate_all_5min_to_hourly()")
	return err
}

// RunGapBackfillFunctionRow migrated from
// cmd/gateway/maintenance_handlers.go's HandleBackfillGap. SQL shape
// preserved verbatim: SELECT * FROM <funcName>($1, $2) returning
// (rows, exec_time_ms). funcName is interpolated; see the interface
// doc-comment + the caller for the trust boundary.
func (r *MetricsSQL) RunGapBackfillFunctionRow(ctx context.Context, funcName string, startTime, endTime time.Time) *sql.Row {
	// #nosec G201 -- funcName is interpolated, but the sole caller
	// (HandleBackfillGap) validates req.TableName against the fixed
	// validGapBackfillTables allowlist before building
	// "backfill_gap_" + req.TableName, so the value reaching this
	// method is always a known schema function name.
	return r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT * FROM %s($1, $2)", funcName),
		startTime, endTime)
}
