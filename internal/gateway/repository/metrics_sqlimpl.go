package repository

import (
	"context"
	"database/sql"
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
