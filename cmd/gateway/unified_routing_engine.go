package main

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// UNIFIED ROUTING ENGINE
// ============================================================================
//
// The Unified Routing Engine provides protocol-agnostic overlay exit selection.
// It supports both WireGuard and OpenVPN overlay exits with unified policies:
//   - Manual: Administrator-assigned exit
//   - Geo: Geographic proximity to client location
//   - LowestLatency: Exit with lowest measured latency
//   - RoundRobin: Rotate through exits in a region
//
// Cross-protocol routing enables:
//   - Seamless failover between WireGuard and OpenVPN exits
//   - Protocol preference with automatic fallback
//   - Unified policy application across both protocols

// ExitProtocol represents the VPN protocol of an overlay exit
type ExitProtocol string

const (
	ExitProtocolWireGuard ExitProtocol = "wireguard"
	ExitProtocolOpenVPN   ExitProtocol = "openvpn"
)

// UnifiedExitSelection represents a selected VPN exit (protocol-agnostic)
type UnifiedExitSelection struct {
	// Exit identification
	ExitID   int          `json:"exit_id"`
	ExitName string       `json:"exit_name"`
	Protocol ExitProtocol `json:"protocol"`

	// For WireGuard: wireguard_peers.id, For OpenVPN: openvpn_overlay_exits.id
	ProviderID int `json:"provider_id"` // Provider/Interface ID

	// Location information
	CountryCode string `json:"country_code"`
	City        string `json:"city,omitempty"`
	Region      string `json:"region,omitempty"`

	// Performance metrics
	LatencyMs      float64 `json:"latency_ms"`
	TotalLatencyMs float64 `json:"total_latency_ms"` // Client RTT + Exit latency

	// Namespace routing info
	Namespace  string `json:"namespace,omitempty"`
	VethHost   string `json:"veth_host,omitempty"`
	VethNs     string `json:"veth_ns,omitempty"`
	VethSubnet string `json:"veth_subnet,omitempty"`
	TunnelIP   string `json:"tunnel_ip,omitempty"`

	// MTU from overlay provider - used to adjust client interface MTU
	OverlayMTU int `json:"overlay_mtu,omitempty"`

	// Selection metadata
	SelectionReason string `json:"selection_reason"`
	IsActive        bool   `json:"is_active"`
	HealthStatus    string `json:"health_status"`
}

// UnifiedRoutingPolicy extends the base routing policy
type UnifiedRoutingPolicy string

const (
	UnifiedPolicyManual        UnifiedRoutingPolicy = "manual"
	UnifiedPolicyGeo           UnifiedRoutingPolicy = "geo"
	UnifiedPolicyGeoNearest    UnifiedRoutingPolicy = "geo_nearest" // Alias for geo
	UnifiedPolicyLowestLatency UnifiedRoutingPolicy = "lowest_latency"
	UnifiedPolicyRoundRobin    UnifiedRoutingPolicy = "round_robin"
)

// ProtocolPreference defines which protocol to prefer
type ProtocolPreference string

const (
	PreferWireGuard ProtocolPreference = "wireguard"
	PreferOpenVPN   ProtocolPreference = "openvpn"
	PreferAny       ProtocolPreference = "any" // Use whatever has lowest latency
)

// UnifiedRoutingEngine handles cross-protocol overlay exit selection
type UnifiedRoutingEngine struct {
	getDB func() *sql.DB
	geoIP *GeoIPLookup

	// Round-robin state
	roundRobinMutex  sync.Mutex
	roundRobinIndex  map[string]int // key: "region:protocol" -> current index
	roundRobinTimers map[int]*time.Timer
}

// NewUnifiedRoutingEngine creates a new unified routing engine
func NewUnifiedRoutingEngine(getDB func() *sql.DB) *UnifiedRoutingEngine {
	return &UnifiedRoutingEngine{
		getDB:            getDB,
		geoIP:            NewGeoIPLookup(),
		roundRobinIndex:  make(map[string]int),
		roundRobinTimers: make(map[int]*time.Timer),
	}
}

// SelectExit selects the best VPN exit based on unified routing policy
func (e *UnifiedRoutingEngine) SelectExit(
	ctx context.Context,
	clientPeerID int,
	agentID string,
	policy UnifiedRoutingPolicy,
	protocolPref ProtocolPreference,
) (*UnifiedExitSelection, error) {
	switch policy {
	case UnifiedPolicyManual:
		return e.selectManualExit(ctx, clientPeerID)

	case UnifiedPolicyGeo, UnifiedPolicyGeoNearest:
		return e.selectGeoExit(ctx, clientPeerID, agentID, protocolPref)

	case UnifiedPolicyLowestLatency:
		return e.selectLowestLatencyExit(ctx, agentID, protocolPref)

	case UnifiedPolicyRoundRobin:
		return e.selectRoundRobinExit(ctx, clientPeerID, agentID, protocolPref)

	default:
		return nil, fmt.Errorf("unknown routing policy: %s", policy)
	}
}

// selectManualExit returns the manually assigned exit for a peer
func (e *UnifiedRoutingEngine) selectManualExit(ctx context.Context, clientPeerID int) (*UnifiedExitSelection, error) {
	db := e.getDB()

	// Check for manual assignment in peer_routing_rules (unified table)
	var exitID int
	var exitType string // 'wireguard' or 'openvpn'

	err := db.QueryRowContext(ctx, `
		SELECT
			COALESCE(routing_provider_peer_id, openvpn_exit_id) as exit_id,
			CASE
				WHEN routing_provider_peer_id IS NOT NULL THEN 'wireguard'
				WHEN openvpn_exit_id IS NOT NULL THEN 'openvpn'
				ELSE 'unknown'
			END as exit_type
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, clientPeerID).Scan(&exitID, &exitType)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no manual exit assigned for peer %d", clientPeerID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get manual exit: %w", err)
	}

	// Fetch exit details based on type
	if exitType == "wireguard" {
		return e.getWireGuardExitDetails(ctx, exitID, "manual assignment")
	}
	return e.getOpenVPNExitDetails(ctx, exitID, "manual assignment")
}

// selectGeoExit selects exit based on client's geographic location
func (e *UnifiedRoutingEngine) selectGeoExit(
	ctx context.Context,
	clientPeerID int,
	agentID string,
	protocolPref ProtocolPreference,
) (*UnifiedExitSelection, error) {
	db := e.getDB()

	// Get client's location
	var lastSeenIP sql.NullString
	var storedCountry sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT last_seen_ip, client_country_code
		FROM wireguard_peers
		WHERE id = $1
	`, clientPeerID).Scan(&lastSeenIP, &storedCountry)

	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get client info: %w", err)
	}

	// Perform fresh GeoIP lookup
	var country string
	if lastSeenIP.Valid && lastSeenIP.String != "" {
		geoInfo := e.geoIP.Lookup(lastSeenIP.String)
		if geoInfo != nil {
			country = geoInfo.CountryCode
		}
	}
	if country == "" {
		country = storedCountry.String
	}

	// Try to find exit in same country with protocol preference
	if country != "" {
		exit, err := e.findExitByCountry(ctx, agentID, country, protocolPref)
		if err == nil && exit != nil {
			exit.SelectionReason = fmt.Sprintf("geo match: client in %s (%s)", country, exit.Protocol)
			return exit, nil
		}
	}

	// Fallback to lowest latency
	exit, err := e.selectLowestLatencyExit(ctx, agentID, protocolPref)
	if err != nil {
		return nil, err
	}
	exit.SelectionReason = fmt.Sprintf("geo fallback: no exit in %s, using lowest latency (%s)", country, exit.Protocol)
	return exit, nil
}

// selectLowestLatencyExit selects exit with lowest total latency
func (e *UnifiedRoutingEngine) selectLowestLatencyExit(
	ctx context.Context,
	agentID string,
	protocolPref ProtocolPreference,
) (*UnifiedExitSelection, error) {
	// Get exits from both protocols and select best one
	var candidates []*UnifiedExitSelection

	// Get WireGuard exits if allowed
	if protocolPref == PreferAny || protocolPref == PreferWireGuard {
		wgExits, err := e.getHealthyWireGuardExits(ctx, agentID)
		if err == nil {
			candidates = append(candidates, wgExits...)
		}
	}

	// Get OpenVPN exits if allowed
	if protocolPref == PreferAny || protocolPref == PreferOpenVPN {
		ovpnExits, err := e.getHealthyOpenVPNExits(ctx, agentID)
		if err == nil {
			candidates = append(candidates, ovpnExits...)
		}
	}

	if len(candidates) == 0 {
		return nil, fmt.Errorf("no healthy exits available for agent %s", agentID)
	}

	// Find exit with lowest latency
	var best *UnifiedExitSelection
	for _, exit := range candidates {
		if best == nil || exit.LatencyMs < best.LatencyMs {
			best = exit
		}
	}

	if best != nil {
		best.SelectionReason = fmt.Sprintf("lowest latency: %.1fms (%s)", best.LatencyMs, best.Protocol)
	}

	return best, nil
}

// selectRoundRobinExit rotates through exits in a region
func (e *UnifiedRoutingEngine) selectRoundRobinExit(
	ctx context.Context,
	clientPeerID int,
	agentID string,
	protocolPref ProtocolPreference,
) (*UnifiedExitSelection, error) {
	db := e.getDB()

	// Get round robin config for this peer
	var region sql.NullString
	var intervalSeconds sql.NullInt64

	err := db.QueryRowContext(ctx, `
		SELECT round_robin_region, round_robin_interval_seconds
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, clientPeerID).Scan(&region, &intervalSeconds)

	if err == sql.ErrNoRows {
		region.String = "europe" // Default region
		region.Valid = true
	} else if err != nil {
		return nil, fmt.Errorf("failed to get round robin config: %w", err)
	}

	regionCode := region.String
	if regionCode == "" {
		regionCode = "europe"
	}

	// Get exits in this region from both protocols
	exits, err := e.getExitsInRegion(ctx, agentID, regionCode, protocolPref)
	if err != nil || len(exits) == 0 {
		return nil, fmt.Errorf("no exits in region %s: %w", regionCode, err)
	}

	// Calculate rotation index
	e.roundRobinMutex.Lock()
	defer e.roundRobinMutex.Unlock()

	key := fmt.Sprintf("%s:%s", regionCode, protocolPref)
	index := e.roundRobinIndex[key]
	index = (index + 1) % len(exits)
	e.roundRobinIndex[key] = index

	selected := exits[index]
	selected.SelectionReason = fmt.Sprintf("round robin: %s region, index %d/%d (%s)",
		regionCode, index+1, len(exits), selected.Protocol)
	selected.Region = regionCode

	return selected, nil
}

// ============================================================================
// EXIT RETRIEVAL FUNCTIONS
// ============================================================================

// getWireGuardExitDetails retrieves details for a WireGuard exit
func (e *UnifiedRoutingEngine) getWireGuardExitDetails(ctx context.Context, peerID int, reason string) (*UnifiedExitSelection, error) {
	db := e.getDB()

	var exit UnifiedExitSelection
	var country, city sql.NullString
	var latencyMs sql.NullFloat64
	var isConnected bool
	var healthStatus sql.NullString
	var mtu sql.NullInt64

	err := db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			p.is_connected,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID).Scan(
		&exit.ExitID, &exit.ExitName, &country, &city,
		&latencyMs, &isConnected, &healthStatus, &exit.ProviderID,
		&mtu,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get WireGuard exit: %w", err)
	}

	exit.Protocol = ExitProtocolWireGuard
	exit.CountryCode = country.String
	exit.City = city.String
	exit.LatencyMs = latencyMs.Float64
	exit.IsActive = isConnected
	exit.HealthStatus = healthStatus.String
	exit.SelectionReason = reason
	exit.Namespace = fmt.Sprintf("ns-%s", exit.ExitName)
	exit.OverlayMTU = int(mtu.Int64)

	return &exit, nil
}

// getOpenVPNExitDetails retrieves details for an OpenVPN exit
func (e *UnifiedRoutingEngine) getOpenVPNExitDetails(ctx context.Context, exitID int, reason string) (*UnifiedExitSelection, error) {
	db := e.getDB()

	var exit UnifiedExitSelection
	var country, city sql.NullString
	var latencyMs sql.NullInt64
	var healthStatus sql.NullString
	var namespace, vethHost, vethNs, vethSubnet, tunnelIP sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT
			id,
			exit_name,
			country_code,
			city,
			latency_ms,
			is_active,
			health_status,
			provider_id,
			namespace,
			veth_host,
			veth_namespace,
			veth_subnet,
			tunnel_ip
		FROM openvpn_overlay_exits
		WHERE id = $1
	`, exitID).Scan(
		&exit.ExitID, &exit.ExitName, &country, &city,
		&latencyMs, &exit.IsActive, &healthStatus, &exit.ProviderID,
		&namespace, &vethHost, &vethNs, &vethSubnet, &tunnelIP,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get OpenVPN exit: %w", err)
	}

	exit.Protocol = ExitProtocolOpenVPN
	exit.CountryCode = country.String
	exit.City = city.String
	exit.LatencyMs = float64(latencyMs.Int64)
	exit.HealthStatus = healthStatus.String
	exit.SelectionReason = reason
	exit.Namespace = namespace.String
	exit.VethHost = vethHost.String
	exit.VethNs = vethNs.String
	exit.VethSubnet = vethSubnet.String
	exit.TunnelIP = tunnelIP.String

	return &exit, nil
}

// getHealthyWireGuardExits retrieves all healthy WireGuard exits for an agent
func (e *UnifiedRoutingEngine) getHealthyWireGuardExits(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	rows, err := db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms IS NOT NULL
		  AND p.latency_ms > 0
		ORDER BY p.latency_ms ASC
	`, agentID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []*UnifiedExitSelection
	for rows.Next() {
		var exit UnifiedExitSelection
		var country, city sql.NullString
		var latencyMs sql.NullFloat64
		var healthStatus sql.NullString
		var mtu sql.NullInt64

		if err := rows.Scan(
			&exit.ExitID, &exit.ExitName, &country, &city,
			&latencyMs, &healthStatus, &exit.ProviderID, &mtu,
		); err != nil {
			continue
		}

		exit.Protocol = ExitProtocolWireGuard
		exit.CountryCode = country.String
		exit.City = city.String
		exit.LatencyMs = latencyMs.Float64
		exit.HealthStatus = healthStatus.String
		exit.IsActive = true
		exit.Namespace = fmt.Sprintf("ns-%s", exit.ExitName)
		exit.OverlayMTU = int(mtu.Int64)

		exits = append(exits, &exit)
	}

	return exits, nil
}

// getHealthyOpenVPNExits retrieves all healthy OpenVPN exits for an agent
func (e *UnifiedRoutingEngine) getHealthyOpenVPNExits(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	rows, err := db.QueryContext(ctx, `
		SELECT
			e.id,
			e.exit_name,
			e.country_code,
			e.city,
			e.latency_ms,
			e.health_status,
			e.provider_id,
			e.namespace,
			e.veth_host,
			e.veth_namespace,
			e.veth_subnet,
			e.tunnel_ip
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		  AND e.is_active = true
		  AND e.is_enabled = true
		  AND e.health_status IN ('healthy', 'degraded')
		ORDER BY e.latency_ms ASC NULLS LAST
	`, agentID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []*UnifiedExitSelection
	for rows.Next() {
		var exit UnifiedExitSelection
		var country, city sql.NullString
		var latencyMs sql.NullInt64
		var healthStatus sql.NullString
		var namespace, vethHost, vethNs, vethSubnet, tunnelIP sql.NullString

		if err := rows.Scan(
			&exit.ExitID, &exit.ExitName, &country, &city,
			&latencyMs, &healthStatus, &exit.ProviderID,
			&namespace, &vethHost, &vethNs, &vethSubnet, &tunnelIP,
		); err != nil {
			continue
		}

		exit.Protocol = ExitProtocolOpenVPN
		exit.CountryCode = country.String
		exit.City = city.String
		exit.LatencyMs = float64(latencyMs.Int64)
		exit.HealthStatus = healthStatus.String
		exit.IsActive = true
		exit.Namespace = namespace.String
		exit.VethHost = vethHost.String
		exit.VethNs = vethNs.String
		exit.VethSubnet = vethSubnet.String
		exit.TunnelIP = tunnelIP.String

		exits = append(exits, &exit)
	}

	return exits, nil
}

// findExitByCountry finds an exit in the specified country with protocol preference
func (e *UnifiedRoutingEngine) findExitByCountry(
	ctx context.Context,
	agentID string,
	countryCode string,
	protocolPref ProtocolPreference,
) (*UnifiedExitSelection, error) {
	// Try preferred protocol first
	if protocolPref == PreferWireGuard || protocolPref == PreferAny {
		exit, err := e.findWireGuardExitByCountry(ctx, agentID, countryCode)
		if err == nil && exit != nil {
			return exit, nil
		}
	}

	if protocolPref == PreferOpenVPN || protocolPref == PreferAny {
		exit, err := e.findOpenVPNExitByCountry(ctx, agentID, countryCode)
		if err == nil && exit != nil {
			return exit, nil
		}
	}

	return nil, nil
}

func (e *UnifiedRoutingEngine) findWireGuardExitByCountry(ctx context.Context, agentID string, countryCode string) (*UnifiedExitSelection, error) {
	db := e.getDB()

	var exit UnifiedExitSelection
	var country, city sql.NullString
	var latencyMs sql.NullFloat64
	var healthStatus sql.NullString
	var mtu sql.NullInt64

	err := db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND COALESCE(p.provider_country_code, p.country_code) = $2
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, agentID, countryCode).Scan(
		&exit.ExitID, &exit.ExitName, &country, &city,
		&latencyMs, &healthStatus, &exit.ProviderID, &mtu,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	exit.Protocol = ExitProtocolWireGuard
	exit.CountryCode = country.String
	exit.City = city.String
	exit.LatencyMs = latencyMs.Float64
	exit.HealthStatus = healthStatus.String
	exit.IsActive = true
	exit.Namespace = fmt.Sprintf("ns-%s", exit.ExitName)
	exit.OverlayMTU = int(mtu.Int64)

	return &exit, nil
}

func (e *UnifiedRoutingEngine) findOpenVPNExitByCountry(ctx context.Context, agentID string, countryCode string) (*UnifiedExitSelection, error) {
	db := e.getDB()

	var exit UnifiedExitSelection
	var country, city sql.NullString
	var latencyMs sql.NullInt64
	var healthStatus sql.NullString
	var namespace, vethHost, vethNs, vethSubnet, tunnelIP sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT
			e.id,
			e.exit_name,
			e.country_code,
			e.city,
			e.latency_ms,
			e.health_status,
			e.provider_id,
			e.namespace,
			e.veth_host,
			e.veth_namespace,
			e.veth_subnet,
			e.tunnel_ip
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		  AND e.country_code = $2
		  AND e.is_active = true
		  AND e.is_enabled = true
		  AND e.health_status = 'healthy'
		ORDER BY e.latency_ms ASC NULLS LAST
		LIMIT 1
	`, agentID, countryCode).Scan(
		&exit.ExitID, &exit.ExitName, &country, &city,
		&latencyMs, &healthStatus, &exit.ProviderID,
		&namespace, &vethHost, &vethNs, &vethSubnet, &tunnelIP,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	exit.Protocol = ExitProtocolOpenVPN
	exit.CountryCode = country.String
	exit.City = city.String
	exit.LatencyMs = float64(latencyMs.Int64)
	exit.HealthStatus = healthStatus.String
	exit.IsActive = true
	exit.Namespace = namespace.String
	exit.VethHost = vethHost.String
	exit.VethNs = vethNs.String
	exit.VethSubnet = vethSubnet.String
	exit.TunnelIP = tunnelIP.String

	return &exit, nil
}

// getExitsInRegion returns all healthy exits in a region from both protocols
func (e *UnifiedRoutingEngine) getExitsInRegion(
	ctx context.Context,
	agentID string,
	regionCode string,
	protocolPref ProtocolPreference,
) ([]*UnifiedExitSelection, error) {
	var exits []*UnifiedExitSelection

	// Get WireGuard exits in region
	if protocolPref == PreferAny || protocolPref == PreferWireGuard {
		wgExits, err := e.getWireGuardExitsInRegion(ctx, agentID, regionCode)
		if err == nil {
			exits = append(exits, wgExits...)
		}
	}

	// Get OpenVPN exits in region
	if protocolPref == PreferAny || protocolPref == PreferOpenVPN {
		ovpnExits, err := e.getOpenVPNExitsInRegion(ctx, agentID, regionCode)
		if err == nil {
			exits = append(exits, ovpnExits...)
		}
	}

	return exits, nil
}

func (e *UnifiedRoutingEngine) getWireGuardExitsInRegion(ctx context.Context, agentID, regionCode string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	rows, err := db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			p.health_status,
			p.interface_id,
			COALESCE(i.mtu, 1420)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND r.region_code = $2
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		ORDER BY p.latency_ms ASC NULLS LAST
	`, agentID, regionCode)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []*UnifiedExitSelection
	for rows.Next() {
		var exit UnifiedExitSelection
		var country, city sql.NullString
		var latencyMs sql.NullFloat64
		var healthStatus sql.NullString
		var mtu sql.NullInt64

		if err := rows.Scan(
			&exit.ExitID, &exit.ExitName, &country, &city,
			&latencyMs, &healthStatus, &exit.ProviderID, &mtu,
		); err != nil {
			continue
		}

		exit.Protocol = ExitProtocolWireGuard
		exit.CountryCode = country.String
		exit.City = city.String
		exit.LatencyMs = latencyMs.Float64
		exit.HealthStatus = healthStatus.String
		exit.IsActive = true
		exit.Namespace = fmt.Sprintf("ns-%s", exit.ExitName)
		exit.OverlayMTU = int(mtu.Int64)

		exits = append(exits, &exit)
	}

	return exits, nil
}

func (e *UnifiedRoutingEngine) getOpenVPNExitsInRegion(ctx context.Context, agentID, regionCode string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	rows, err := db.QueryContext(ctx, `
		SELECT
			e.id,
			e.exit_name,
			e.country_code,
			e.city,
			e.latency_ms,
			e.health_status,
			e.provider_id,
			e.namespace,
			e.veth_host,
			e.veth_namespace,
			e.veth_subnet,
			e.tunnel_ip
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		JOIN overlay_exit_regions r ON e.country_code = ANY(r.country_codes)
		WHERE p.agent_id = $1
		  AND r.region_code = $2
		  AND e.is_active = true
		  AND e.is_enabled = true
		  AND e.health_status IN ('healthy', 'degraded')
		ORDER BY e.latency_ms ASC NULLS LAST
	`, agentID, regionCode)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []*UnifiedExitSelection
	for rows.Next() {
		var exit UnifiedExitSelection
		var country, city sql.NullString
		var latencyMs sql.NullInt64
		var healthStatus sql.NullString
		var namespace, vethHost, vethNs, vethSubnet, tunnelIP sql.NullString

		if err := rows.Scan(
			&exit.ExitID, &exit.ExitName, &country, &city,
			&latencyMs, &healthStatus, &exit.ProviderID,
			&namespace, &vethHost, &vethNs, &vethSubnet, &tunnelIP,
		); err != nil {
			continue
		}

		exit.Protocol = ExitProtocolOpenVPN
		exit.CountryCode = country.String
		exit.City = city.String
		exit.LatencyMs = float64(latencyMs.Int64)
		exit.HealthStatus = healthStatus.String
		exit.IsActive = true
		exit.Namespace = namespace.String
		exit.VethHost = vethHost.String
		exit.VethNs = vethNs.String
		exit.VethSubnet = vethSubnet.String
		exit.TunnelIP = tunnelIP.String

		exits = append(exits, &exit)
	}

	return exits, nil
}

// ============================================================================
// AVAILABLE EXITS LISTING
// ============================================================================

// GetAllAvailableExits returns all available exits from both protocols
func (e *UnifiedRoutingEngine) GetAllAvailableExits(
	ctx context.Context,
	agentID string,
) ([]*UnifiedExitSelection, error) {
	var exits []*UnifiedExitSelection

	wgExits, err := e.getHealthyWireGuardExits(ctx, agentID)
	if err != nil {
		logger.Warning("Failed to get WireGuard exits for agent %s: %v", agentID, err)
	} else {
		exits = append(exits, wgExits...)
	}

	ovpnExits, err := e.getHealthyOpenVPNExits(ctx, agentID)
	if err != nil {
		logger.Warning("Failed to get OpenVPN exits for agent %s: %v", agentID, err)
	} else {
		exits = append(exits, ovpnExits...)
	}

	return exits, nil
}

// GetExitsByProtocol returns available exits filtered by protocol
func (e *UnifiedRoutingEngine) GetExitsByProtocol(
	ctx context.Context,
	agentID string,
	protocol ExitProtocol,
) ([]*UnifiedExitSelection, error) {
	if protocol == ExitProtocolWireGuard {
		return e.getHealthyWireGuardExits(ctx, agentID)
	}
	return e.getHealthyOpenVPNExits(ctx, agentID)
}

// GetExitSummary returns a summary of available exits by protocol and region
func (e *UnifiedRoutingEngine) GetExitSummary(ctx context.Context, agentID string) (map[string]interface{}, error) {
	wgExits, _ := e.getHealthyWireGuardExits(ctx, agentID)
	ovpnExits, _ := e.getHealthyOpenVPNExits(ctx, agentID)

	// Count by country
	countryCount := make(map[string]int)
	for _, exit := range wgExits {
		countryCount[exit.CountryCode]++
	}
	for _, exit := range ovpnExits {
		countryCount[exit.CountryCode]++
	}

	return map[string]interface{}{
		"wireguard_count": len(wgExits),
		"openvpn_count":   len(ovpnExits),
		"total_count":     len(wgExits) + len(ovpnExits),
		"countries":       countryCount,
	}, nil
}
