package repository

import (
	"context"
	"database/sql"
)

// NATTraversalSQL is the production *sql.DB-backed NATTraversalRepository.
type NATTraversalSQL struct {
	db *sql.DB
}

// NewNATTraversalSQL returns a NATTraversalSQL bound to the given *sql.DB.
func NewNATTraversalSQL(db *sql.DB) *NATTraversalSQL {
	return &NATTraversalSQL{db: db}
}

// GetTunnelAgentID migrated from two sites in
// cmd/gateway/nat_traversal_api.go (HandlePushTCPTunnel and
// HandleDeleteTCPTunnel). SQL preserved verbatim.
func (r *NATTraversalSQL) GetTunnelAgentID(ctx context.Context, tunnelID int) (string, error) {
	var agentID string
	err := r.db.QueryRowContext(ctx,
		`SELECT agent_id FROM tcp_tunnels WHERE id = $1`,
		tunnelID,
	).Scan(&agentID)
	return agentID, err
}

// GetInterfaceNameAndPort migrated from
// cmd/gateway/nat_traversal_api.go (HandleCreateTCPTunnel interface lookup).
// SQL preserved verbatim.
func (r *NATTraversalSQL) GetInterfaceNameAndPort(ctx context.Context, interfaceID int, agentID string) (string, int, error) {
	var ifName string
	var listenPort int
	err := r.db.QueryRowContext(ctx, `
		SELECT interface_name, COALESCE(listen_port, 51820)
		FROM wireguard_interfaces
		WHERE id = $1 AND agent_id = $2
	`, interfaceID, agentID).Scan(&ifName, &listenPort)
	return ifName, listenPort, err
}
