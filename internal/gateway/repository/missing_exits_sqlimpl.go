package repository

import (
	"context"
	"database/sql"
)

// DeviceWithoutExit is a connected device of a shield that has no exit.
type DeviceWithoutExit struct {
	ID          int
	Name        string
	InterfaceID int
	AgentID     string
	Endpoint    string // WireGuard: where the device connects from
	VirtualIP   string // IPSec
	VirtualIPv6 string // IPSec
}

// ruleCounts tells whether a routing rule r leaves nothing to assign: it has an
// exit, or somebody decided (switched off, or an exit chosen by hand). The rule
// of a deleted exit stays behind without one.
const ruleCounts = `(r.enabled IS NOT TRUE OR r.routing_policy = 'manual'
			OR r.routing_provider_peer_id IS NOT NULL OR r.openvpn_exit_id IS NOT NULL)`

// ruleOnDeadExit tells whether a routing rule r sends its device to an exit that
// is offline. An exit chosen by hand stays.
const ruleOnDeadExit = `(r.enabled = true AND COALESCE(r.routing_policy, '') <> 'manual' AND (
			EXISTS (SELECT 1 FROM wireguard_peers e WHERE e.id = r.routing_provider_peer_id
				AND e.health_status IN ('offline', 'unhealthy'))
			OR EXISTS (SELECT 1 FROM openvpn_overlay_exits e WHERE e.id = r.openvpn_exit_id
				AND (e.health_status IN ('offline', 'unhealthy') OR e.is_active = false))))`

// ListWireGuardDevicesWithoutExit returns the connected WireGuard devices of
// shields that have no exit. Shields with manual selection are left out.
func ListWireGuardDevicesWithoutExit(ctx context.Context, db *sql.DB) ([]DeviceWithoutExit, error) {
	return listDevicesWithoutExit(ctx, db, `
		SELECT p.id, COALESCE(p.peer_name, ''), i.id, i.agent_id, COALESCE(p.last_seen_ip::text, ''), '', ''
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND COALESCE(i.overlay_routing_policy, '') <> 'manual'
		  AND p.is_connected = true
		  AND NOT EXISTS (SELECT 1 FROM peer_routing_rules r WHERE r.peer_id = p.id AND `+ruleCounts+`)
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
		  AND NOT EXISTS (SELECT 1 FROM peer_routing_rules r WHERE r.ipsec_connection_id = c.id AND `+ruleCounts+`)
		ORDER BY c.id`)
}

// ListIPSecDevicesOnDeadExit returns the connected IPSec connections of shields
// whose exit is offline.
func ListIPSecDevicesOnDeadExit(ctx context.Context, db *sql.DB) ([]DeviceWithoutExit, error) {
	return listDevicesWithoutExit(ctx, db, `
		SELECT c.id, c.connection_name, i.id, i.agent_id, '', c.virtual_ip::text, COALESCE(c.virtual_ip_ipv6::text, '')
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON i.id = c.interface_id
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND c.is_connected = true
		  AND c.virtual_ip IS NOT NULL
		  AND EXISTS (SELECT 1 FROM peer_routing_rules r WHERE r.ipsec_connection_id = c.id AND `+ruleOnDeadExit+`)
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
