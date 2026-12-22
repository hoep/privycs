package main

import (
	"context"

	"github.com/hoep/privycs/pkg/logger"
)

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
	default:
		return e.getHealthyOpenVPNExits(ctx, agentID)
	}
}

// GetAllExitsForUI returns every overlay exit configured on the agent
// across WireGuard and OpenVPN — regardless of connection state,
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

	return exits, nil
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
