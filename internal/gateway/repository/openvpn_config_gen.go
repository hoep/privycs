package repository

import (
	"context"
	"database/sql"
)

// OpenVPNConfigGenRepository abstracts SQL access for the OpenVPN client
// config generator (cmd/gateway/openvpn_client_config_generator.go): the
// agent public-address + DNS-server reads, the generated config_file write,
// and the per-interface client enumeration for bulk regeneration.
//
// Scope (Phase 2.88): the 4 inline-SQL sites in
// openvpn_client_config_generator.go.
type OpenVPNConfigGenRepository interface {
	// GetAgentPublicAddressRow returns (public_ipv4, public_ipv6,
	// public_fqdn, endpoint_preference) for server-address resolution
	// (Pattern-D).
	GetAgentPublicAddressRow(ctx context.Context, agentID string) *sql.Row
	// GetAgentDNSServersAllRow returns all four DNS-server columns
	// (v4 primary/secondary, v6 primary/secondary) (Pattern-D).
	GetAgentDNSServersAllRow(ctx context.Context, agentID string) *sql.Row
	// SetOpenVPNClientConfigFile stores the generated .ovpn config_file on a
	// client.
	SetOpenVPNClientConfigFile(ctx context.Context, config string, clientID int) error
	// ListOpenVPNClientIDsForRegenRows returns the ids of an interface's
	// non-revoked clients for bulk config regeneration (Pattern-D).
	ListOpenVPNClientIDsForRegenRows(ctx context.Context, interfaceID int) (*sql.Rows, error)
}
