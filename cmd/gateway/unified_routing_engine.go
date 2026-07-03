package main

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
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

	err := repository.NewWireGuardSQL(db).GetManualExitFromRoutingRuleRow(ctx, clientPeerID).Scan(
		&exitID, &exitType,
	)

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
	lastSeenIP, storedCountry, err := repository.NewWireGuardSQL(db).GetPeerLastSeenAndCountry(ctx, clientPeerID)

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

	err := repository.NewWireGuardSQL(db).GetPeerRoundRobinConfigRow(ctx, clientPeerID).Scan(&region, &intervalSeconds)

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
