package repository

import (
	"context"
	"database/sql"

	"github.com/lib/pq"
)

// TunnelDevice is a connected OpenVPN or IPSec device of a shield and the exit
// its traffic uses.
type TunnelDevice struct {
	RuleID        int
	Protocol      string // openvpn or ipsec
	ID            int
	Name          string
	AgentID       string
	InterfaceName string
	RealAddress   string
	Country       string // stored for OpenVPN only
	VirtualIP     string
	VirtualIPv6   string

	Policy     string
	Preference string
	Region     string
	Due        bool // the rotation interval of the rule has passed
	Index      int  // round robin

	ExitID          int
	ExitProtocol    string // wireguard or openvpn
	ExitName        string
	ExitLatency     float64
	ExitDown        bool
	ExitInterfaceID int

	ProviderID       int
	ProviderProtocol string // the exits ProviderID holds
}

// tunnelDeviceExit is the part of the statement both protocols share: the rule r,
// its exit (w or o), and whether that is down by the rules of the
// OverlayExitHealthRerouter.
const tunnelDeviceExit = `
	COALESCE(r.routing_policy, 'manual'), COALESCE(r.protocol_preference, 'any'), COALESCE(NULLIF(r.round_robin_region, 'all'), ''),
	r.round_robin_last_rotation IS NULL OR NOW() - r.round_robin_last_rotation >=
		INTERVAL '1 second' * COALESCE(r.round_robin_interval_seconds, 300),
	COALESCE(r.round_robin_current_index, 0),
	COALESCE(w.id, o.id), CASE WHEN w.id IS NOT NULL THEN 'wireguard' ELSE 'openvpn' END,
	COALESCE(w.peer_name, o.exit_name, ''), COALESCE(w.latency_ms, o.latency_ms, 999999),
	CASE WHEN w.id IS NOT NULL
		THEN COALESCE(w.health_status, '') IN ('offline', 'unhealthy')
			OR (w.health_status <> 'healthy' AND COALESCE(w.latency_ms, 0) = 0)
		ELSE COALESCE(o.health_status, '') IN ('offline', 'unhealthy') OR o.is_active = false
			OR (o.health_status <> 'healthy' AND COALESCE(o.latency_ms, 0) = 0) END,
	COALESCE(w.interface_id, o.interface_id, 0),
	i.overlay_provider_interface_id, COALESCE(NULLIF(i.overlay_provider_vpn_type, ''), 'wireguard')`

const tunnelDeviceJoins = `
	LEFT JOIN wireguard_peers w ON w.id = r.routing_provider_peer_id
	LEFT JOIN openvpn_overlay_exits o ON o.id = r.openvpn_exit_id AND w.id IS NULL
	WHERE i.interface_role = 'overlay_clients'
	  AND i.overlay_provider_interface_id IS NOT NULL
	  AND c.is_connected = true
	  AND r.enabled = true
	  AND COALESCE(w.id, o.id) IS NOT NULL`

// ListTunnelDevices returns the connected OpenVPN and IPSec devices of all shields
// that have an exit.
func ListTunnelDevices(ctx context.Context, db *sql.DB) ([]TunnelDevice, error) {
	rows, err := db.QueryContext(ctx, `
	SELECT r.id, 'openvpn', c.id, c.client_name, i.agent_id, i.interface_name, COALESCE(split_part(c.real_address, '/', 1), ''), COALESCE(c.client_country_code, ''),
	       host(c.virtual_address), COALESCE(host(c.assigned_ip_ipv6), ''),`+tunnelDeviceExit+`
	FROM openvpn_clients c
	JOIN openvpn_interfaces i ON i.id = c.interface_id
	JOIN peer_routing_rules r ON r.openvpn_client_id = c.id`+tunnelDeviceJoins+`
	  AND c.virtual_address IS NOT NULL
	UNION ALL
	SELECT r.id, 'ipsec', c.id, c.connection_name, i.agent_id, i.interface_name, COALESCE(c.remote_address, ''), '',
	       c.virtual_ip, COALESCE(c.virtual_ip_ipv6, ''),`+tunnelDeviceExit+`
	FROM ipsec_connections c
	JOIN ipsec_interfaces i ON i.id = c.interface_id
	JOIN peer_routing_rules r ON r.ipsec_connection_id = c.id`+tunnelDeviceJoins+`
	  AND c.virtual_ip IS NOT NULL
	ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []TunnelDevice
	for rows.Next() {
		var d TunnelDevice
		if err := rows.Scan(&d.RuleID, &d.Protocol, &d.ID, &d.Name, &d.AgentID, &d.InterfaceName, &d.RealAddress, &d.Country,
			&d.VirtualIP, &d.VirtualIPv6, &d.Policy, &d.Preference, &d.Region, &d.Due, &d.Index,
			&d.ExitID, &d.ExitProtocol, &d.ExitName, &d.ExitLatency, &d.ExitDown, &d.ExitInterfaceID,
			&d.ProviderID, &d.ProviderProtocol); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ProviderExit is a working exit of a provider interface.
type ProviderExit struct {
	ID      int
	Name    string
	Country string
	Latency float64
	Regions []string
}

const (
	workingExitsHead = `
		SELECT e.id, e.name, e.country, COALESCE(e.latency_ms, 0),
		       ARRAY(SELECT g.region_code::text FROM overlay_exit_regions g WHERE e.country = ANY(g.country_codes))
		FROM (`
	workingExitsTail = `) e ORDER BY e.id`

	workingWireGuardExits = workingExitsHead + `
		SELECT id, peer_name AS name, UPPER(COALESCE(provider_country_code, country_code, '')) AS country, latency_ms
		FROM wireguard_peers
		WHERE interface_id = $1 AND is_connected = true AND health_status = 'healthy' AND COALESCE(dns_only, false) = false` + workingExitsTail
	workingOpenVPNExits = workingExitsHead + `
		SELECT id, exit_name AS name, UPPER(COALESCE(NULLIF(TRIM(geo_country_code), ''), country_code, '')) AS country, latency_ms
		FROM openvpn_overlay_exits
		WHERE interface_id = $1 AND is_active = true AND health_status = 'healthy' AND COALESCE(dns_only, false) = false` + workingExitsTail
)

// ListWorkingExits returns the working exits of a provider interface by id.
func ListWorkingExits(ctx context.Context, db *sql.DB, providerID int, protocol string) ([]ProviderExit, error) {
	query := workingWireGuardExits
	if protocol == "openvpn" {
		query = workingOpenVPNExits
	}
	rows, err := db.QueryContext(ctx, query, providerID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []ProviderExit
	for rows.Next() {
		var e ProviderExit
		if err := rows.Scan(&e.ID, &e.Name, &e.Country, &e.Latency, pq.Array(&e.Regions)); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// StampRuleRotation notes that a rule was rotated or checked now.
func StampRuleRotation(ctx context.Context, db *sql.DB, ruleID, index int) error {
	_, err := db.ExecContext(ctx, `
		UPDATE peer_routing_rules SET round_robin_last_rotation = NOW(), round_robin_current_index = $2 WHERE id = $1
	`, ruleID, index)
	return err
}
