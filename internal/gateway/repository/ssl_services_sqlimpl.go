package repository

import (
	"context"
	"database/sql"
)

// SSLServicesSQL is the production *sql.DB-backed SSLServicesRepository.
type SSLServicesSQL struct {
	db *sql.DB
}

// NewSSLServicesSQL returns an SSLServicesSQL bound to the given *sql.DB.
func NewSSLServicesSQL(db *sql.DB) *SSLServicesSQL {
	return &SSLServicesSQL{db: db}
}

// ListServiceDeploymentsByDomainRows -- HandleGetServiceStatus. SQL preserved
// verbatim.
func (r *SSLServicesSQL) ListServiceDeploymentsByDomainRows(ctx context.Context, domain string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT service_name, service_type, deployment_status, health_status,
		       last_deployed, last_reloaded, health_checked_at
		FROM ssl_service_deployments sd
		JOIN ssl_certificates c ON c.id = sd.certificate_id
		WHERE c.domain = $1
		ORDER BY service_name
	`, domain)
}
