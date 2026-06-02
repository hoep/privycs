package repository

import (
	"context"
	"database/sql"
)

// DNSAgentConfigSQL is the production *sql.DB-backed DNSAgentConfigRepository.
type DNSAgentConfigSQL struct {
	db *sql.DB
}

// NewDNSAgentConfigSQL returns a DNSAgentConfigSQL bound to the given *sql.DB.
func NewDNSAgentConfigSQL(db *sql.DB) *DNSAgentConfigSQL {
	return &DNSAgentConfigSQL{db: db}
}

// GetAgentDNSModeAndServersRow -- HandleGetDNSConfig. SQL preserved verbatim.
func (r *DNSAgentConfigSQL) GetAgentDNSModeAndServersRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT dns_server_mode, dns_ipv4_primary, dns_ipv4_secondary
		 FROM agent_configurations WHERE agent_id = $1`, agentID)
}

// GetAgentPublicIPRow -- HandleUpdateDNSConfig privycs-mode lookup. SQL
// preserved verbatim.
func (r *DNSAgentConfigSQL) GetAgentPublicIPRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT agent_public_ip FROM agent_configurations WHERE agent_id = $1`, agentID)
}

// GetActiveInterfaceAddressRow -- HandleUpdateDNSConfig self-DNS fallback. SQL
// preserved verbatim.
func (r *DNSAgentConfigSQL) GetActiveInterfaceAddressRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT address FROM wireguard_interfaces
		 WHERE agent_id = $1 AND status = 'active'
		 ORDER BY interface_name LIMIT 1`, agentID)
}

// SetAgentDNSMode -- HandleUpdateDNSConfig mode write. SQL preserved verbatim
// (4 values variadic).
func (r *DNSAgentConfigSQL) SetAgentDNSMode(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE agent_configurations
		 SET dns_server_mode = $1, dns_ipv4_primary = $2, dns_ipv4_secondary = $3
		 WHERE agent_id = $4`, args...)
	return err
}

// GetAgentDNSModeRow -- HandleSyncDNSConfig sync gate. SQL preserved verbatim.
func (r *DNSAgentConfigSQL) GetAgentDNSModeRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT COALESCE(dns_server_mode, 'custom') FROM agent_configurations WHERE agent_id = $1`, agentID)
}

// GetDNSEnforcementRow -- handleGetAgentDNSEnforcement. SQL preserved verbatim.
func (r *DNSAgentConfigSQL) GetDNSEnforcementRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(dns_enforcement_mode, 'off'),
			COALESCE(dns_ipv4_primary, ''),
			COALESCE(dns_ipv6_primary, ''),
			COALESCE(dns_ipv4_secondary, ''),
			COALESCE(dns_ipv6_secondary, '')
		FROM agent_configurations
		WHERE agent_id = $1
	`, agentID)
}

// UpdateDNSEnforcement -- handleUpdateAgentDNSEnforcement. SQL preserved
// verbatim (6 values variadic).
func (r *DNSAgentConfigSQL) UpdateDNSEnforcement(ctx context.Context, args ...interface{}) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE agent_configurations
		SET dns_enforcement_mode = $1,
		    dns_ipv4_primary     = NULLIF($2, ''),
		    dns_ipv6_primary     = NULLIF($3, ''),
		    dns_ipv4_secondary   = NULLIF($4, ''),
		    dns_ipv6_secondary   = NULLIF($5, ''),
		    updated_at           = NOW()
		WHERE agent_id = $6
	`, args...)
}
