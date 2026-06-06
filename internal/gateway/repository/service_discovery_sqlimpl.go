package repository

import (
	"context"
	"database/sql"
)

// ServiceDiscoverySQL is the production *sql.DB-backed
// ServiceDiscoveryRepository.
type ServiceDiscoverySQL struct {
	db *sql.DB
}

// NewServiceDiscoverySQL returns a ServiceDiscoverySQL bound to the given
// *sql.DB.
func NewServiceDiscoverySQL(db *sql.DB) *ServiceDiscoverySQL {
	return &ServiceDiscoverySQL{db: db}
}

// GetSystemAgentDNSIPv4Row -- detectGatewayIP strategy 2. SQL preserved
// verbatim.
func (r *ServiceDiscoverySQL) GetSystemAgentDNSIPv4Row(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT dns_ipv4_primary FROM agent_configurations
		WHERE dns_ipv4_primary IS NOT NULL AND dns_ipv4_primary != ''
		ORDER BY agent_id ASC LIMIT 1
	`)
}

// GetSystemAgentPublicFQDNRow -- WebAccessProxyHandler.buildLoginURL. SQL
// preserved verbatim.
func (r *ServiceDiscoverySQL) GetSystemAgentPublicFQDNRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT public_fqdn FROM agent_configurations
			WHERE public_fqdn IS NOT NULL AND public_fqdn != ''
			ORDER BY agent_id ASC LIMIT 1`)
}

// GetSystemAgentPublicIPsRow -- CloudflareDNSManager.detectServerIPs. SQL
// preserved verbatim.
func (r *ServiceDiscoverySQL) GetSystemAgentPublicIPsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(public_ipv4, ''), COALESCE(public_ipv6, '')
		FROM agent_configurations
		WHERE public_ipv4 IS NOT NULL AND public_ipv4 != ''
		ORDER BY agent_id ASC LIMIT 1
	`)
}
