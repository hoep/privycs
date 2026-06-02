package repository

import (
	"context"
	"database/sql"
)

// MTUDiscoverySQL is the production *sql.DB-backed MTUDiscoveryRepository.
type MTUDiscoverySQL struct {
	db *sql.DB
}

// NewMTUDiscoverySQL returns an MTUDiscoverySQL bound to the given *sql.DB.
func NewMTUDiscoverySQL(db *sql.DB) *MTUDiscoverySQL {
	return &MTUDiscoverySQL{db: db}
}

// ListWireGuardInterfacesWithPeersRows -- MTU discovery WireGuard branch. SQL
// preserved verbatim.
func (r *MTUDiscoverySQL) ListWireGuardInterfacesWithPeersRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT wi.id, wi.interface_name, wi.address, wi.mtu, wi.interface_role,
			wp.id as peer_id, wp.peer_name, wp.allowed_ips, wp.is_connected,
			wp.endpoint, wp.last_handshake
		FROM wireguard_interfaces wi
		LEFT JOIN wireguard_peers wp ON wp.interface_id = wi.id
		WHERE wi.agent_id = $1
		ORDER BY wi.interface_name, wp.peer_name`, agentID)
}

// ListOpenVPNInterfacesWithClientsRows -- MTU discovery OpenVPN branch. SQL
// preserved verbatim.
func (r *MTUDiscoverySQL) ListOpenVPNInterfacesWithClientsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT oi.id, oi.interface_name, oi.interface_role, oi.device_type,
			oc.id as client_id, oc.client_name, oc.assigned_ip, oc.is_connected
		FROM openvpn_interfaces oi
		LEFT JOIN openvpn_clients oc ON oc.interface_id = oi.id
		WHERE oi.agent_id = $1
		ORDER BY oi.interface_name, oc.client_name`, agentID)
}

// ListIPSecInterfacesWithConnectionsRows -- MTU discovery IPSec branch. SQL
// preserved verbatim.
func (r *MTUDiscoverySQL) ListIPSecInterfacesWithConnectionsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT ii.id, ii.interface_name, ii.interface_role,
			ic.id as conn_id, ic.connection_name, ic.virtual_ip, ic.is_connected, ic.remote_address
		FROM ipsec_interfaces ii
		LEFT JOIN ipsec_connections ic ON ic.interface_id = ii.id
		WHERE ii.agent_id = $1
		ORDER BY ii.interface_name, ic.connection_name`, agentID)
}
