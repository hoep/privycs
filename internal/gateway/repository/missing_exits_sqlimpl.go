package repository

import (
	"context"
	"database/sql"
)

// DeviceWithoutExit is a connected device of a shield that has no routing rule.
type DeviceWithoutExit struct {
	ID          int
	Name        string
	InterfaceID int
	AgentID     string
	Endpoint    string // WireGuard: where the device connects from
	VirtualIP   string // IPSec
	VirtualIPv6 string // IPSec
}

// ListWireGuardDevicesWithoutExit returns the connected WireGuard devices of
// shields that have no routing rule. A disabled rule counts as one, and a shield
// with manual selection is left out: somebody decides there.
func ListWireGuardDevicesWithoutExit(ctx context.Context, db *sql.DB) ([]DeviceWithoutExit, error) {
	return listDevicesWithoutExit(ctx, db, `
		SELECT p.id, COALESCE(p.peer_name, ''), i.id, i.agent_id, COALESCE(p.last_seen_ip::text, ''), '', ''
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND COALESCE(i.overlay_routing_policy, '') <> 'manual'
		  AND p.is_connected = true
		  AND NOT EXISTS (SELECT 1 FROM peer_routing_rules r WHERE r.peer_id = p.id)
		ORDER BY p.id`)
}

// ListIPSecDevicesWithoutExit is the same for IPSec connections.
func ListIPSecDevicesWithoutExit(ctx context.Context, db *sql.DB) ([]DeviceWithoutExit, error) {
	return listDevicesWithoutExit(ctx, db, `
		SELECT c.id, c.connection_name, i.id, i.agent_id, '', c.virtual_ip::text, COALESCE(c.virtual_ip_ipv6::text, '')
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON i.id = c.interface_id
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND COALESCE(i.overlay_routing_policy, '') <> 'manual'
		  AND c.is_connected = true
		  AND c.virtual_ip IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM peer_routing_rules r WHERE r.ipsec_connection_id = c.id)
		ORDER BY c.id`)
}

func listDevicesWithoutExit(ctx context.Context, db *sql.DB, query string) ([]DeviceWithoutExit, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []DeviceWithoutExit
	for rows.Next() {
		var d DeviceWithoutExit
		if err := rows.Scan(&d.ID, &d.Name, &d.InterfaceID, &d.AgentID, &d.Endpoint, &d.VirtualIP, &d.VirtualIPv6); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
