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
	ExitProtocolIPSec     ExitProtocol = "ipsec"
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

	// Live connection state, used by UI dropdowns to render a
	// connected/disconnected dot next to each exit. Writes from the
	// respective protocol-specific query: wireguard_peers.is_connected
	// for WireGuard, openvpn_overlay_exits.is_active /
	// ipsec_overlay_exits equivalents where available. This is
	// separate from IsActive (an admin toggle / DB flag) and from
	// HealthStatus (periodic health probe). True means the peer
	// currently has an active handshake / tunnel.
	IsConnected bool `json:"is_connected"`

	// DNSOnly indicates the exit is configured for DNS-routing use
	// only, not for payload traffic. Reported in the dropdown so an
	// operator can pick it knowingly for DNS-interception groups.
	DNSOnly bool `json:"dns_only,omitempty"`
}

// UnifiedRoutingPolicy extends the base routing policy
type UnifiedRoutingPolicy string

const (
	UnifiedPolicyManual        UnifiedRoutingPolicy = "manual"
	UnifiedPolicyGeo           UnifiedRoutingPolicy = "geo_nearest"
	UnifiedPolicyLowestLatency UnifiedRoutingPolicy = "lowest_latency"
	UnifiedPolicyRoundRobin    UnifiedRoutingPolicy = "round_robin"
)

// ProtocolPreference defines which protocol to prefer
type ProtocolPreference string

const (
	PreferWireGuard ProtocolPreference = "wireguard"
	PreferOpenVPN   ProtocolPreference = "openvpn"
	PreferIPSec     ProtocolPreference = "ipsec"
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
	return e.SelectExitWithPool(ctx, clientPeerID, agentID, policy, protocolPref, 0, "")
}

// SelectExitWithPool selects the best VPN exit based on unified routing policy
// Includes support for client interface exit pools (cross-protocol exits)
func (e *UnifiedRoutingEngine) SelectExitWithPool(
	ctx context.Context,
	clientPeerID int,
	agentID string,
	policy UnifiedRoutingPolicy,
	protocolPref ProtocolPreference,
	clientInterfaceID int,
	clientVPNType string,
) (*UnifiedExitSelection, error) {
	// If client interface ID provided, check exit pool first
	if clientInterfaceID > 0 && clientVPNType != "" {
		poolExits, err := e.getExitsFromInterfacePool(ctx, clientInterfaceID, clientVPNType)
		if err == nil && len(poolExits) > 0 {
			logger.Info("[UnifiedRouting] Using exit pool for interface %d (%s), %d exits available",
				clientInterfaceID, clientVPNType, len(poolExits))

			// Select from pool based on policy
			return e.selectExitFromUnifiedPool(ctx, clientPeerID, policy, protocolPref, poolExits)
		}
	}

	// Fall back to standard agent-based selection
	switch policy {
	case UnifiedPolicyManual:
		return e.selectManualExit(ctx, clientPeerID)

	case UnifiedPolicyGeo:
		return e.selectGeoExit(ctx, clientPeerID, agentID, protocolPref)

	case UnifiedPolicyLowestLatency:
		return e.selectLowestLatencyExit(ctx, agentID, protocolPref)

	case UnifiedPolicyRoundRobin:
		return e.selectRoundRobinExit(ctx, clientPeerID, agentID, protocolPref)

	default:
		// Defensive fallback — unknown policy strings (string-drift between
		// frontend/backend/DB) must not break routing. Log so drift is
		// visible, then return a working exit via lowest_latency.
		logger.Warning("[UnifiedRouting] Unknown routing policy %q for peer %d — falling back to lowest_latency", policy, clientPeerID)
		return e.selectLowestLatencyExit(ctx, agentID, protocolPref)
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

	// Get IPSec exits if allowed
	if protocolPref == PreferAny || protocolPref == PreferIPSec {
		ipsecExits, err := e.getHealthyIPSecExits(ctx, agentID)
		if err == nil {
			candidates = append(candidates, ipsecExits...)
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

// getHealthyWireGuardExits retrieves all healthy WireGuard exits for an agent.
// Used by the auto-selection code paths (round-robin worker,
// lowest-latency selector) which must never pick a disconnected or
// dns-only peer. For the UI-dropdown use case where disconnected and
// dns-only peers must still be shown with a status indicator, use
// getAllWireGuardExitsForUI instead.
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
		  AND COALESCE(p.dns_only, false) = false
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
		exit.IsConnected = true // this query pre-filters on is_connected=true
		exit.Namespace = fmt.Sprintf("ns-%s", exit.ExitName)
		exit.OverlayMTU = int(mtu.Int64)

		exits = append(exits, &exit)
	}

	return exits, nil
}

// getAllWireGuardExitsForUI retrieves every WireGuard overlay-provider
// peer for an agent, regardless of connection state or dns_only flag.
// Designed for the domain-routing Frontend's exit dropdown, which must
// display every peer an admin might have already selected so the UI can
// resolve the name and render a live connected/disconnected indicator.
//
// Scope boundary: this function is UI-only. Any auto-selection code
// path (round-robin worker, lowest-latency selector, geo policy) must
// keep calling getHealthyWireGuardExits instead so a disconnected or
// dns-only peer is never automatically bound as an exit.
func (e *UnifiedRoutingEngine) getAllWireGuardExitsForUI(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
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
			COALESCE(i.mtu, 1420),
			COALESCE(p.is_connected, false),
			COALESCE(p.dns_only, false)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		ORDER BY p.peer_name ASC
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
			&exit.IsConnected, &exit.DNSOnly,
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
		  AND COALESCE(e.dns_only, false) = false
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
		exit.IsConnected = true // pre-filtered on is_active=true AND health in healthy/degraded
		exit.Namespace = namespace.String
		exit.VethHost = vethHost.String
		exit.VethNs = vethNs.String
		exit.VethSubnet = vethSubnet.String
		exit.TunnelIP = tunnelIP.String

		exits = append(exits, &exit)
	}

	return exits, nil
}

// getAllOpenVPNExitsForUI — UI-facing counterpart to
// getHealthyOpenVPNExits. See comment on getAllWireGuardExitsForUI for
// the scope boundary; the same rule applies: do not call this from any
// auto-selection code path.
func (e *UnifiedRoutingEngine) getAllOpenVPNExitsForUI(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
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
			e.tunnel_ip,
			COALESCE(e.is_active, false),
			COALESCE(e.dns_only, false)
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		ORDER BY e.exit_name ASC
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
		var isActive bool

		if err := rows.Scan(
			&exit.ExitID, &exit.ExitName, &country, &city,
			&latencyMs, &healthStatus, &exit.ProviderID,
			&namespace, &vethHost, &vethNs, &vethSubnet, &tunnelIP,
			&isActive, &exit.DNSOnly,
		); err != nil {
			continue
		}

		exit.Protocol = ExitProtocolOpenVPN
		exit.CountryCode = country.String
		exit.City = city.String
		exit.LatencyMs = float64(latencyMs.Int64)
		exit.HealthStatus = healthStatus.String
		exit.IsActive = isActive
		// OpenVPN overlay exits expose is_active as their live-state
		// indicator (no separate is_connected). Map it to IsConnected
		// for consistent UI rendering across protocols.
		exit.IsConnected = isActive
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

// ============================================================================
// EXIT POOL SUPPORT - Cross-protocol exit selection from interface pools
// ============================================================================

// UnifiedPoolExit represents an exit from the interface exit pool
type UnifiedPoolExit struct {
	ExitID        string       `json:"exit_id"`
	ExitName      string       `json:"exit_name"`
	ExitVPNType   ExitProtocol `json:"exit_vpn_type"`
	CountryCode   string       `json:"country_code"`
	City          string       `json:"city"`
	LatencyMs     float64      `json:"latency_ms"`
	HealthStatus  string       `json:"health_status"`
	Priority      int          `json:"priority"`
	Weight        int          `json:"weight"`
	Namespace     string       `json:"namespace,omitempty"`
	VethHost      string       `json:"veth_host,omitempty"`
	VethNamespace string       `json:"veth_namespace,omitempty"`
	VethSubnet    string       `json:"veth_subnet,omitempty"`
	TunnelIP      string       `json:"tunnel_ip,omitempty"`
	OverlayMTU    int          `json:"overlay_mtu,omitempty"`
}

// getExitsFromInterfacePool retrieves all exits assigned to a client interface via:
// 1. Explicit assignments in overlay_provider_interface_exits table
// 2. Implicit WireGuard exits from the linked overlay_provider_interface_id
func (e *UnifiedRoutingEngine) getExitsFromInterfacePool(
	ctx context.Context,
	clientInterfaceID int,
	clientVPNType string,
) ([]*UnifiedPoolExit, error) {
	db := e.getDB()

	// Combined query: explicit pool exits UNION implicit WireGuard provider exits
	query := `
		-- Part 1: Explicit exits from overlay_provider_interface_exits table
		SELECT
			a.exit_id,
			a.exit_vpn_type,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.peer_name
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
			END AS exit_name,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN COALESCE(wp.provider_country_code, wp.country_code)
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.country_code
			END AS country_code,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.provider_city
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.city
			END AS city,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.latency_ms
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms::FLOAT
			END AS latency_ms,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.health_status
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
			END AS health_status,
			COALESCE(a.priority, 100) as priority,
			COALESCE(a.weight, 100) as weight,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.network_namespace
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.network_namespace
			END AS namespace,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_host
				WHEN a.exit_vpn_type = 'wireguard' THEN NULL
			END AS veth_host,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_namespace
				WHEN a.exit_vpn_type = 'wireguard' THEN NULL
			END AS veth_namespace,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_subnet
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.overlay_veth_subnet::TEXT
			END AS veth_subnet,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.tunnel_ip
				WHEN a.exit_vpn_type = 'wireguard' THEN NULL
			END AS tunnel_ip,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN COALESCE(wi.mtu, 1420)
				ELSE 1400
			END AS overlay_mtu
		FROM overlay_provider_interface_exits a
		LEFT JOIN wireguard_peers wp ON a.exit_vpn_type = 'wireguard' AND a.exit_id = wp.id::VARCHAR(36)
		LEFT JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36)
		WHERE a.interface_id = $1
		  AND a.interface_vpn_type = $2
		  AND a.enabled = true
		  AND (
		    (a.exit_vpn_type = 'wireguard' AND wp.is_connected = true AND wp.health_status IN ('healthy', 'unknown') AND COALESCE(wp.dns_only, false) = false)
		    OR
		    (a.exit_vpn_type = 'openvpn' AND oe.is_active = true AND oe.health_status IN ('healthy', 'degraded') AND COALESCE(oe.dns_only, false) = false)
		  )

		UNION ALL

		-- Part 2: Implicit WireGuard exits from overlay_provider_interface_id (for WireGuard client interfaces)
		SELECT
			wp.id::VARCHAR(36) AS exit_id,
			'wireguard'::VARCHAR(20) AS exit_vpn_type,
			wp.peer_name AS exit_name,
			COALESCE(wp.provider_country_code, wp.country_code) AS country_code,
			wp.provider_city AS city,
			wp.latency_ms,
			wp.health_status,
			50 AS priority,  -- Higher priority (lower number) for native WireGuard exits
			100 AS weight,
			wp.network_namespace AS namespace,
			NULL AS veth_host,
			NULL AS veth_namespace,
			wp.overlay_veth_subnet::TEXT AS veth_subnet,
			NULL AS tunnel_ip,
			COALESCE(provider_if.mtu, 1420) AS overlay_mtu
		FROM wireguard_interfaces client_if
		JOIN wireguard_peers wp ON wp.interface_id = client_if.overlay_provider_interface_id
		JOIN wireguard_interfaces provider_if ON wp.interface_id = provider_if.id
		WHERE client_if.id = $1
		  AND $2 = 'wireguard'
		  AND client_if.overlay_provider_interface_id IS NOT NULL
		  AND wp.is_connected = true
		  AND wp.health_status IN ('healthy', 'unknown')
		  AND wp.latency_ms IS NOT NULL
		  AND wp.latency_ms > 0
		  AND COALESCE(wp.dns_only, false) = false

		UNION ALL

		-- Part 3: Implicit WireGuard exits from overlay_provider_interface_id (for OpenVPN client interfaces)
		SELECT
			wp.id::VARCHAR(36) AS exit_id,
			'wireguard'::VARCHAR(20) AS exit_vpn_type,
			wp.peer_name AS exit_name,
			COALESCE(wp.provider_country_code, wp.country_code) AS country_code,
			wp.provider_city AS city,
			wp.latency_ms,
			wp.health_status,
			50 AS priority,  -- Higher priority for native WireGuard exits
			100 AS weight,
			wp.network_namespace AS namespace,
			NULL AS veth_host,
			NULL AS veth_namespace,
			wp.overlay_veth_subnet::TEXT AS veth_subnet,
			NULL AS tunnel_ip,
			COALESCE(provider_if.mtu, 1420) AS overlay_mtu
		FROM openvpn_interfaces client_if
		JOIN wireguard_peers wp ON wp.interface_id = client_if.overlay_provider_interface_id
		JOIN wireguard_interfaces provider_if ON wp.interface_id = provider_if.id
		WHERE client_if.id = $1
		  AND $2 = 'openvpn'
		  AND client_if.overlay_provider_interface_id IS NOT NULL
		  AND wp.is_connected = true
		  AND wp.health_status IN ('healthy', 'unknown')
		  AND wp.latency_ms IS NOT NULL
		  AND wp.latency_ms > 0
		  AND COALESCE(wp.dns_only, false) = false

		ORDER BY priority ASC, latency_ms ASC NULLS LAST
	`

	rows, err := db.QueryContext(ctx, query, clientInterfaceID, clientVPNType)
	if err != nil {
		return nil, fmt.Errorf("failed to query interface exit pool: %w", err)
	}
	defer rows.Close()

	var exits []*UnifiedPoolExit
	seenExits := make(map[string]bool) // Deduplicate exits

	for rows.Next() {
		var exit UnifiedPoolExit
		var exitVPNType string
		var exitName, country, city, healthStatus sql.NullString
		var latencyMs sql.NullFloat64
		var namespace, vethHost, vethNs, vethSubnet, tunnelIP sql.NullString
		var overlayMTU sql.NullInt64

		if err := rows.Scan(
			&exit.ExitID, &exitVPNType, &exitName, &country, &city,
			&latencyMs, &healthStatus, &exit.Priority, &exit.Weight,
			&namespace, &vethHost, &vethNs, &vethSubnet, &tunnelIP, &overlayMTU,
		); err != nil {
			logger.Error("[ExitPool] Failed to scan pool exit: %v", err)
			continue
		}

		// Deduplicate: skip if we already have this exit
		exitKey := fmt.Sprintf("%s:%s", exitVPNType, exit.ExitID)
		if seenExits[exitKey] {
			continue
		}
		seenExits[exitKey] = true

		exit.ExitVPNType = ExitProtocol(exitVPNType)
		exit.ExitName = exitName.String
		exit.CountryCode = country.String
		exit.City = city.String
		exit.LatencyMs = latencyMs.Float64
		exit.HealthStatus = healthStatus.String
		exit.Namespace = namespace.String
		exit.VethHost = vethHost.String
		exit.VethNamespace = vethNs.String
		exit.VethSubnet = vethSubnet.String
		exit.TunnelIP = tunnelIP.String
		exit.OverlayMTU = int(overlayMTU.Int64)

		exits = append(exits, &exit)
	}

	logger.Debug("[UnifiedRouting] Found %d exits in pool for interface %d (%s) (explicit + implicit)",
		len(exits), clientInterfaceID, clientVPNType)

	return exits, nil
}

// selectExitFromUnifiedPool selects the best exit from the pool based on policy
func (e *UnifiedRoutingEngine) selectExitFromUnifiedPool(
	ctx context.Context,
	clientPeerID int,
	policy UnifiedRoutingPolicy,
	protocolPref ProtocolPreference,
	poolExits []*UnifiedPoolExit,
) (*UnifiedExitSelection, error) {
	if len(poolExits) == 0 {
		return nil, fmt.Errorf("no exits available in pool")
	}

	// Filter by protocol preference if specified
	var filtered []*UnifiedPoolExit
	if protocolPref == PreferWireGuard {
		for _, exit := range poolExits {
			if exit.ExitVPNType == ExitProtocolWireGuard {
				filtered = append(filtered, exit)
			}
		}
	} else if protocolPref == PreferOpenVPN {
		for _, exit := range poolExits {
			if exit.ExitVPNType == ExitProtocolOpenVPN {
				filtered = append(filtered, exit)
			}
		}
	} else if protocolPref == PreferIPSec {
		for _, exit := range poolExits {
			if exit.ExitVPNType == ExitProtocolIPSec {
				filtered = append(filtered, exit)
			}
		}
	}

	// Fall back to all exits if no match for protocol preference
	if len(filtered) == 0 {
		filtered = poolExits
	}

	var selected *UnifiedPoolExit
	var reason string

	switch policy {
	case UnifiedPolicyLowestLatency:
		selected = filtered[0] // Already sorted by priority then latency
		reason = fmt.Sprintf("pool: lowest latency (%.1fms)", selected.LatencyMs)

	case UnifiedPolicyGeo:
		clientCountry := e.getClientCountryCode(ctx, clientPeerID)
		if clientCountry != "" {
			for _, exit := range filtered {
				if exit.CountryCode == clientCountry {
					selected = exit
					reason = fmt.Sprintf("pool: geo match (%s)", clientCountry)
					break
				}
			}
		}
		if selected == nil {
			selected = filtered[0]
			reason = fmt.Sprintf("pool: geo fallback (client in %s)", clientCountry)
		}

	case UnifiedPolicyRoundRobin:
		// Use time-based rotation
		index := int(time.Now().UnixNano()/int64(time.Minute)) % len(filtered)
		selected = filtered[index]
		reason = fmt.Sprintf("pool: round robin (index %d/%d)", index+1, len(filtered))

	case UnifiedPolicyManual:
		selected = filtered[0]
		reason = "pool: manual (first available)"

	default:
		selected = filtered[0]
		reason = "pool: default selection"
	}

	// Convert to UnifiedExitSelection
	exitID := 0
	_, _ = fmt.Sscanf(selected.ExitID, "%d", &exitID)

	return &UnifiedExitSelection{
		ExitID:          exitID,
		ExitName:        selected.ExitName,
		Protocol:        selected.ExitVPNType,
		CountryCode:     selected.CountryCode,
		City:            selected.City,
		LatencyMs:       selected.LatencyMs,
		HealthStatus:    selected.HealthStatus,
		IsActive:        true,
		Namespace:       selected.Namespace,
		VethHost:        selected.VethHost,
		VethNs:          selected.VethNamespace,
		VethSubnet:      selected.VethSubnet,
		TunnelIP:        selected.TunnelIP,
		OverlayMTU:      selected.OverlayMTU,
		SelectionReason: fmt.Sprintf("%s (%s, priority %d)", reason, selected.ExitVPNType, selected.Priority),
	}, nil
}

// getClientCountryCode retrieves the client's country code
func (e *UnifiedRoutingEngine) getClientCountryCode(ctx context.Context, clientPeerID int) string {
	db := e.getDB()

	var lastSeenIP sql.NullString
	var storedCountry sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT last_seen_ip, client_country_code
		FROM wireguard_peers
		WHERE id = $1
	`, clientPeerID).Scan(&lastSeenIP, &storedCountry)

	if err != nil {
		// Try OpenVPN clients
		err = db.QueryRowContext(ctx, `
			SELECT split_part(real_address, '/', 1), ''
			FROM openvpn_clients
			WHERE id = $1
		`, clientPeerID).Scan(&lastSeenIP, &storedCountry)
	}

	// Try fresh GeoIP lookup
	if lastSeenIP.Valid && lastSeenIP.String != "" {
		if geoInfo := e.geoIP.Lookup(lastSeenIP.String); geoInfo != nil {
			return geoInfo.CountryCode
		}
	}

	return storedCountry.String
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
		  AND COALESCE(p.dns_only, false) = false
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
		  AND COALESCE(e.dns_only, false) = false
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
	switch protocol {
	case ExitProtocolWireGuard:
		return e.getHealthyWireGuardExits(ctx, agentID)
	case ExitProtocolOpenVPN:
		return e.getHealthyOpenVPNExits(ctx, agentID)
	case ExitProtocolIPSec:
		return e.getHealthyIPSecExits(ctx, agentID)
	default:
		return e.getHealthyOpenVPNExits(ctx, agentID)
	}
}

// getHealthyIPSecExits returns healthy IPSec overlay exits for an agent
func (e *UnifiedRoutingEngine) getHealthyIPSecExits(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	query := `
		SELECT e.id, e.exit_name, e.provider_id, e.country_code, e.city,
		       e.latency_ms, e.network_namespace, e.veth_host_ip, e.veth_ns_ip,
		       e.is_active, e.health_status
		FROM ipsec_overlay_exits e
		JOIN ipsec_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		  AND e.is_active = true
		  AND e.health_status IN ('healthy', 'degraded')
		ORDER BY COALESCE(e.latency_ms, 999999)
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query IPSec exits: %w", err)
	}
	defer rows.Close()

	var exits []*UnifiedExitSelection
	for rows.Next() {
		var (
			exit      UnifiedExitSelection
			country   sql.NullString
			city      sql.NullString
			latencyMs sql.NullInt64
			namespace sql.NullString
			vethHost  sql.NullString
			vethNs    sql.NullString
		)

		err := rows.Scan(
			&exit.ExitID, &exit.ExitName, &exit.ProviderID, &country, &city,
			&latencyMs, &namespace, &vethHost, &vethNs,
			&exit.IsActive, &exit.HealthStatus,
		)
		if err != nil {
			logger.Warning("[IPSec] Failed to scan exit row: %v", err)
			continue
		}

		exit.Protocol = ExitProtocolIPSec
		exit.CountryCode = country.String
		exit.City = city.String
		exit.LatencyMs = float64(latencyMs.Int64)
		exit.IsConnected = true // pre-filtered on is_active=true AND health in healthy/degraded
		exit.Namespace = namespace.String
		exit.VethHost = vethHost.String
		exit.VethNs = vethNs.String

		exits = append(exits, &exit)
	}

	return exits, nil
}

// getAllIPSecExitsForUI — UI-facing counterpart to getHealthyIPSecExits.
// Same scope boundary as the other getAll*ForUI functions: do not call
// from any auto-selection path. IPSec overlays have no dns_only concept
// today; the DNSOnly field is left at its zero value.
func (e *UnifiedRoutingEngine) getAllIPSecExitsForUI(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	query := `
		SELECT e.id, e.exit_name, e.provider_id, e.country_code, e.city,
		       e.latency_ms, e.network_namespace, e.veth_host_ip, e.veth_ns_ip,
		       COALESCE(e.is_active, false), e.health_status
		FROM ipsec_overlay_exits e
		JOIN ipsec_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		ORDER BY e.exit_name ASC
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query IPSec exits: %w", err)
	}
	defer rows.Close()

	var exits []*UnifiedExitSelection
	for rows.Next() {
		var (
			exit      UnifiedExitSelection
			country   sql.NullString
			city      sql.NullString
			latencyMs sql.NullInt64
			namespace sql.NullString
			vethHost  sql.NullString
			vethNs    sql.NullString
		)

		err := rows.Scan(
			&exit.ExitID, &exit.ExitName, &exit.ProviderID, &country, &city,
			&latencyMs, &namespace, &vethHost, &vethNs,
			&exit.IsActive, &exit.HealthStatus,
		)
		if err != nil {
			logger.Warning("[IPSec] Failed to scan exit row for UI: %v", err)
			continue
		}

		exit.Protocol = ExitProtocolIPSec
		exit.CountryCode = country.String
		exit.City = city.String
		exit.LatencyMs = float64(latencyMs.Int64)
		exit.IsConnected = exit.IsActive
		exit.Namespace = namespace.String
		exit.VethHost = vethHost.String
		exit.VethNs = vethNs.String

		exits = append(exits, &exit)
	}

	return exits, nil
}

// GetAllExitsForUI returns every overlay exit configured on the agent
// across WireGuard, OpenVPN and IPSec — regardless of connection state,
// health, or dns_only flag. Exclusively for UI dropdowns that need to
// render each exit with its own live-status indicator. Auto-selection
// paths must continue to use GetAllAvailableExits which aggregates only
// healthy-and-connected exits.
func (e *UnifiedRoutingEngine) GetAllExitsForUI(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
	var exits []*UnifiedExitSelection

	wgExits, err := e.getAllWireGuardExitsForUI(ctx, agentID)
	if err != nil {
		logger.Warning("GetAllExitsForUI: WireGuard enumeration failed for agent %s: %v", agentID, err)
	} else {
		exits = append(exits, wgExits...)
	}

	ovpnExits, err := e.getAllOpenVPNExitsForUI(ctx, agentID)
	if err != nil {
		logger.Warning("GetAllExitsForUI: OpenVPN enumeration failed for agent %s: %v", agentID, err)
	} else {
		exits = append(exits, ovpnExits...)
	}

	ipsecExits, err := e.getAllIPSecExitsForUI(ctx, agentID)
	if err != nil {
		logger.Warning("GetAllExitsForUI: IPSec enumeration failed for agent %s: %v", agentID, err)
	} else {
		exits = append(exits, ipsecExits...)
	}

	return exits, nil
}

// GetExitSummary returns a summary of available exits by protocol and region
func (e *UnifiedRoutingEngine) GetExitSummary(ctx context.Context, agentID string) (map[string]interface{}, error) {
	wgExits, _ := e.getHealthyWireGuardExits(ctx, agentID)
	ovpnExits, _ := e.getHealthyOpenVPNExits(ctx, agentID)
	ipsecExits, _ := e.getHealthyIPSecExits(ctx, agentID)

	// Count by country
	countryCount := make(map[string]int)
	for _, exit := range wgExits {
		countryCount[exit.CountryCode]++
	}
	for _, exit := range ovpnExits {
		countryCount[exit.CountryCode]++
	}
	for _, exit := range ipsecExits {
		countryCount[exit.CountryCode]++
	}

	return map[string]interface{}{
		"wireguard_count": len(wgExits),
		"openvpn_count":   len(ovpnExits),
		"ipsec_count":     len(ipsecExits),
		"total_count":     len(wgExits) + len(ovpnExits) + len(ipsecExits),
		"countries":       countryCount,
	}, nil
}
