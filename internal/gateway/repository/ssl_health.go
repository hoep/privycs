package repository

import (
	"context"
	"database/sql"
)

// SSLHealthRepository abstracts SQL access for the SSL health dashboard
// (cmd/gateway/ssl_health.go): the ssl_dashboard overview read, the
// time-windowed ssl_health_metrics read, and the metric insert.
//
// Scope (Phase 2.97): the 3 inline-SQL sites in ssl_health.go.
type SSLHealthRepository interface {
	// ListSSLDashboardRows returns the ssl_dashboard view rows (Pattern-D).
	ListSSLDashboardRows(ctx context.Context) (*sql.Rows, error)
	// ListSSLHealthMetricsRows returns a domain's health metrics within an
	// INTERVAL window (Pattern-D). interval MUST come from the handler's
	// fixed switch ('7 days' / '30 days' / '24 hours'), never user input.
	ListSSLHealthMetricsRows(ctx context.Context, domain, interval string) (*sql.Rows, error)
	// InsertSSLHealthMetric appends an ssl_health_metrics row (5 values
	// variadic).
	InsertSSLHealthMetric(ctx context.Context, args ...interface{}) error

	// ListActiveCertsRows returns (domain, updated_at) for active
	// ssl_configurations rows that have a certificate_path -- the
	// notification-monitor cert-expiry sweep source. Pattern-D row-handoff.
	ListActiveCertsRows(ctx context.Context) (*sql.Rows, error)
}
