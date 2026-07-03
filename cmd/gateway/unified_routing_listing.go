package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/internal/gateway/repository"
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
	case ExitProtocolIPSec:
		return e.getHealthyIPSecExits(ctx, agentID)
	default:
		return e.getHealthyOpenVPNExits(ctx, agentID)
	}
}

// getHealthyIPSecExits returns healthy IPSec overlay exits for an agent
func (e *UnifiedRoutingEngine) getHealthyIPSecExits(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	rows, err := repository.NewIPSecSQL(db).HealthyOverlayExitsRows(ctx, agentID)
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

	rows, err := repository.NewIPSecSQL(db).AllOverlayExitsForUIRows(ctx, agentID)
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
