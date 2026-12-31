package repository

import (
	"context"
	"database/sql"
)

// IPSecIPChangeSQL is the production *sql.DB-backed IPSecIPChangeRepository.
type IPSecIPChangeSQL struct {
	db *sql.DB
}

// NewIPSecIPChangeSQL returns an IPSecIPChangeSQL bound to the given *sql.DB.
func NewIPSecIPChangeSQL(db *sql.DB) *IPSecIPChangeSQL {
	return &IPSecIPChangeSQL{db: db}
}

// FindIPSecConnectionByRemoteIDRow -- strategy 1. SQL preserved verbatim.
func (r *IPSecIPChangeSQL) FindIPSecConnectionByRemoteIDRow(ctx context.Context, interfaceName, agentID, remoteID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.interface_id, ii.interface_role
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND ic.remote_id = $3
		LIMIT 1
	`, interfaceName, agentID, remoteID)
}

// FindIPSecConnectionByNameRow -- strategy 2. SQL preserved verbatim.
func (r *IPSecIPChangeSQL) FindIPSecConnectionByNameRow(ctx context.Context, interfaceName, agentID, remoteUser string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.interface_id, ii.interface_role
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND LOWER(ic.connection_name) = LOWER($3)
		LIMIT 1
	`, interfaceName, agentID, remoteUser)
}

// FindIPSecConnectionByInterfaceRow -- strategy 3 fallback: the
// interface's only connection. With several, any of them would be a guess and
// another client's routing would change.
func (r *IPSecIPChangeSQL) FindIPSecConnectionByInterfaceRow(ctx context.Context, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT ic.id, ic.interface_id, ii.interface_role
		FROM ipsec_connections ic
		JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
		WHERE ii.interface_name = $1 AND ii.agent_id = $2
		  AND (SELECT COUNT(*) FROM ipsec_connections other WHERE other.interface_id = ii.id) = 1
		LIMIT 1
	`, interfaceName, agentID)
}

// GetIPSecConnectionRoutingPolicyRow -- routing-policy gate. SQL preserved
// verbatim.
func (r *IPSecIPChangeSQL) GetIPSecConnectionRoutingPolicyRow(ctx context.Context, connectionID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT routing_policy
		FROM peer_routing_rules
		WHERE ipsec_connection_id = $1 AND client_protocol = 'ipsec' AND enabled = true
		LIMIT 1
	`, connectionID)
}

// UpdateIPSecConnectionRemoteAddress -- remote_address write. SQL preserved
// verbatim.
func (r *IPSecIPChangeSQL) UpdateIPSecConnectionRemoteAddress(ctx context.Context, newIP string, connectionID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections SET remote_address = $1, updated_at = NOW() WHERE id = $2
	`, newIP, connectionID)
	return err
}
