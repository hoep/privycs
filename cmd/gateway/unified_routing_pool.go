package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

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
	rows, err := repository.NewOverlayRoutingSQL(db).UnifiedInterfacePoolExitsRows(ctx, clientInterfaceID, clientVPNType)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query interface exit pool: %w", err)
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
	switch protocolPref {
	case PreferWireGuard:
		for _, exit := range poolExits {
			if exit.ExitVPNType == ExitProtocolWireGuard {
				filtered = append(filtered, exit)
			}
		}
	case PreferOpenVPN:
		for _, exit := range poolExits {
			if exit.ExitVPNType == ExitProtocolOpenVPN {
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

	lastSeenIP, storedCountry, err := repository.NewWireGuardSQL(db).GetPeerLastSeenAndCountry(ctx, clientPeerID)
	if err != nil {
		// Try OpenVPN clients
		lastSeenIP, storedCountry, _ = repository.NewOpenVPNSQL(db).GetClientLastSeenAndCountry(ctx, clientPeerID)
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

	rows, err := repository.NewWireGuardSQL(db).HealthyOverlayProviderPeersInRegionRows(ctx, agentID, regionCode)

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
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exits, nil
}

func (e *UnifiedRoutingEngine) getOpenVPNExitsInRegion(ctx context.Context, agentID, regionCode string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	rows, err := repository.NewOpenVPNSQL(db).HealthyOverlayExitsInRegionRows(ctx, agentID, regionCode)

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
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exits, nil
}
