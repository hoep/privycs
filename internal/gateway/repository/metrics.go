package repository

import "context"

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
}
