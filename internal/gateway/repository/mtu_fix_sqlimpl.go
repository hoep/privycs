package repository

import (
	"context"
	"database/sql"
)

// MTUFixSQL is the production *sql.DB-backed MTUFixRepository.
type MTUFixSQL struct {
	db *sql.DB
}

// NewMTUFixSQL returns an MTUFixSQL bound to the given *sql.DB.
func NewMTUFixSQL(db *sql.DB) *MTUFixSQL {
	return &MTUFixSQL{db: db}
}

// ListAgentWGInterfacesForMTURows -- WireGuard enumeration. SQL preserved
// verbatim.
func (r *MTUFixSQL) ListAgentWGInterfacesForMTURows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT interface_name, interface_role, COALESCE(mtu, 1420) FROM wireguard_interfaces WHERE agent_id = $1 ORDER BY interface_name`, agentID)
}

// ListAgentOpenVPNInterfacesForMTURows -- OpenVPN enumeration. SQL preserved
// verbatim.
func (r *MTUFixSQL) ListAgentOpenVPNInterfacesForMTURows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT interface_name, interface_role FROM openvpn_interfaces WHERE agent_id = $1 ORDER BY interface_name`, agentID)
}

// ListAgentIPSecInterfacesForMTURows -- IPSec enumeration. SQL preserved
// verbatim.
func (r *MTUFixSQL) ListAgentIPSecInterfacesForMTURows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT interface_name, interface_role FROM ipsec_interfaces WHERE agent_id = $1 ORDER BY interface_name`, agentID)
}

// InterfaceExists reports whether the site has a WireGuard interface of that name.
func (r *MTUFixSQL) InterfaceExists(ctx context.Context, agentID, interfaceName string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM wireguard_interfaces WHERE agent_id = $1 AND interface_name = $2)`,
		agentID, interfaceName).Scan(&exists)
	return exists, err
}

// UpdateInterfaceMTU -- MTU update. SQL preserved verbatim.
func (r *MTUFixSQL) UpdateInterfaceMTU(ctx context.Context, newMTU int, agentID, interfaceName string) (sql.Result, error) {
	return r.db.ExecContext(ctx, `UPDATE wireguard_interfaces SET mtu = $1, updated_at = NOW()
		WHERE agent_id = $2 AND interface_name = $3`,
		newMTU, agentID, interfaceName)
}
