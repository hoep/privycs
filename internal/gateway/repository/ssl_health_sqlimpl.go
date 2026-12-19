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
	// expires_at from ssl_certificates, not ssl_configurations.updated_at.
	//
	// This query used to return (domain, updated_at) and its caller scanned the second
	// column into an expiry date -- the row's last-modified timestamp treated as when
	// the certificate expires. The caller's own comment explained why: "The table has
	// no ssl_expiry_date column". Measured before the fix: updated_at was 2026-08-04
	// while the certificate expired 2026-11-02, so the monitor believed a live
	// certificate had lapsed 52 days earlier and could not see the one lapsing in 38.
	//
	// ssl_certificates now holds what is actually installed, refreshed from disk by
	// recordCertificateInventory. INNER JOIN on purpose: a configuration with no
	// recorded certificate has no expiry to check, and inventing one is what caused
	// the original defect.
	//
	// The previous version also filtered on ssl_configurations.certificate_path IS NOT
	// NULL. That condition is subsumed rather than dropped: a row in ssl_certificates
	// exists only because recordCertificateInventory read an actual certificate from
	// disk, which is a stronger guarantee than a path being recorded in the config.
	return r.db.QueryContext(ctx, `
		SELECT c.domain, cert.expires_at
		FROM ssl_configurations c
		JOIN ssl_certificates cert ON cert.domain = c.domain
		WHERE c.is_active = true
		  AND cert.expires_at IS NOT NULL
		UNION ALL
		-- certbot lineages without a configuration (IPsec IKE, Web Access):
		-- recorded by the inventory since 2026-12-19, unseen before.
		SELECT cert.domain, cert.expires_at
		FROM ssl_certificates cert
		WHERE cert.configuration_id IS NULL
		  AND cert.expires_at IS NOT NULL`)
}
