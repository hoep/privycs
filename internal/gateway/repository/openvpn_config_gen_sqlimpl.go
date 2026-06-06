package repository

import (
	"context"
	"database/sql"
)

// OpenVPNConfigGenSQL is the production *sql.DB-backed
// OpenVPNConfigGenRepository.
type OpenVPNConfigGenSQL struct {
	db *sql.DB
}

// NewOpenVPNConfigGenSQL returns an OpenVPNConfigGenSQL bound to the given
// *sql.DB.
func NewOpenVPNConfigGenSQL(db *sql.DB) *OpenVPNConfigGenSQL {
	return &OpenVPNConfigGenSQL{db: db}
}

// GetAgentPublicAddressRow -- resolveServerAddress. SQL preserved verbatim.
func (r *OpenVPNConfigGenSQL) GetAgentPublicAddressRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference
		FROM agent_configurations
		WHERE agent_id = $1`, agentID)
}

// GetAgentDNSServersAllRow -- loadDNSServers. SQL preserved verbatim.
func (r *OpenVPNConfigGenSQL) GetAgentDNSServersAllRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ac.dns_ipv4_primary, ac.dns_ipv4_secondary,
		       ac.dns_ipv6_primary, ac.dns_ipv6_secondary
		FROM agent_configurations ac
		WHERE ac.agent_id = $1`, agentID)
}

// SetOpenVPNClientConfigFile -- UpdateClientConfigFile. SQL preserved verbatim.
func (r *OpenVPNConfigGenSQL) SetOpenVPNClientConfigFile(ctx context.Context, config string, clientID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_clients SET config_file = $1, updated_at = NOW() WHERE id = $2`, config, clientID)
	return err
}

// ListOpenVPNClientIDsForRegenRows -- RegenerateAllClientConfigs. SQL
// preserved verbatim.
func (r *OpenVPNConfigGenSQL) ListOpenVPNClientIDsForRegenRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT id FROM openvpn_clients WHERE interface_id = $1 AND certificate_revoked = false`, interfaceID)
}
