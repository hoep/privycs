package repository

import (
	"context"
	"database/sql"
)

// SSLServicesRepository serves the SSL service-deployment status view
// (ssl_service_deployments joined to ssl_certificates by domain).
type SSLServicesRepository interface {
	// ListServiceDeploymentsByDomainRows returns the per-service deployment +
	// health status rows for a certificate domain. Pattern-D row-handoff.
	ListServiceDeploymentsByDomainRows(ctx context.Context, domain string) (*sql.Rows, error)
}
