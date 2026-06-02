package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// SSLHealthSQL is the production *sql.DB-backed SSLHealthRepository.
type SSLHealthSQL struct {
	db *sql.DB
}

// NewSSLHealthSQL returns an SSLHealthSQL bound to the given *sql.DB.
func NewSSLHealthSQL(db *sql.DB) *SSLHealthSQL {
	return &SSLHealthSQL{db: db}
}

// ListSSLDashboardRows -- GetHealthDashboard. SQL preserved verbatim.
func (r *SSLHealthSQL) ListSSLDashboardRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT domain, auto_renewal, renewal_threshold, certificate_id,
		       is_valid, days_until_expiry, expires_at, issuer, certificate_status,
		       deployed_services, renewals_last_30_days, last_config_update, last_validated
		FROM ssl_dashboard
	`)
}

// ListSSLHealthMetricsRows -- GetHealthMetrics. SQL preserved verbatim. The
// interval is interpolated into INTERVAL '%s'; it is sourced from the
// handler's fixed switch (allowlist), not user input.
func (r *SSLHealthSQL) ListSSLHealthMetricsRows(ctx context.Context, domain, interval string) (*sql.Rows, error) {
	query := fmt.Sprintf(`
		SELECT metric_name, metric_value, metric_unit, metric_status, check_timestamp
		FROM ssl_health_metrics
		WHERE configuration_id = (SELECT id FROM ssl_configurations WHERE domain = $1)
		  AND check_timestamp > CURRENT_TIMESTAMP - INTERVAL '%s'
		ORDER BY check_timestamp DESC
	`, interval) // #nosec G201 -- interval is from a fixed switch allowlist, not user input
	return r.db.QueryContext(ctx, query, domain)
}

// InsertSSLHealthMetric -- storeHealthMetric. SQL preserved verbatim (5
// values variadic).
func (r *SSLHealthSQL) InsertSSLHealthMetric(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ssl_health_metrics (
			configuration_id, metric_name, metric_value, metric_unit, metric_status
		) VALUES ($1, $2, $3, $4, $5)
	`, args...)
	return err
}

// ListActiveCertsRows -- notification-monitor cert-expiry sweep. SQL preserved
// verbatim.
func (r *SSLHealthSQL) ListActiveCertsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT domain, updated_at
		FROM ssl_configurations
		WHERE is_active = true
		AND certificate_path IS NOT NULL
	`)
}
