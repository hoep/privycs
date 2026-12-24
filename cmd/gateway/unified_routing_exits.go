package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/internal/gateway/repository"
)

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

	err := repository.NewWireGuardSQL(db).GetWGExitFullDetailsRow(ctx, peerID).Scan(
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

	err := repository.NewOpenVPNSQL(db).GetOverlayExitFullDetailsRow(ctx, exitID).Scan(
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

	rows, err := repository.NewWireGuardSQL(db).HealthyOverlayProviderPeerRows(ctx, agentID)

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
	if err := rows.Err(); err != nil {
		return nil, err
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

	rows, err := repository.NewWireGuardSQL(db).AllOverlayProviderPeersForUIRows(ctx, agentID)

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
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exits, nil
}

// getHealthyOpenVPNExits retrieves all healthy OpenVPN exits for an agent
func (e *UnifiedRoutingEngine) getHealthyOpenVPNExits(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	rows, err := repository.NewOpenVPNSQL(db).HealthyOverlayExitsRows(ctx, agentID)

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
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exits, nil
}

// getAllOpenVPNExitsForUI — UI-facing counterpart to
// getHealthyOpenVPNExits. See comment on getAllWireGuardExitsForUI for
// the scope boundary; the same rule applies: do not call this from any
// auto-selection code path.
func (e *UnifiedRoutingEngine) getAllOpenVPNExitsForUI(ctx context.Context, agentID string) ([]*UnifiedExitSelection, error) {
	db := e.getDB()

	rows, err := repository.NewOpenVPNSQL(db).AllOverlayExitsForUIRows(ctx, agentID)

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
	if err := rows.Err(); err != nil {
		return nil, err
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

	err := repository.NewWireGuardSQL(db).HealthyOverlayProviderPeerByCountryRow(ctx, agentID, countryCode).Scan(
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

	err := repository.NewOpenVPNSQL(db).HealthyOverlayExitByCountryRow(ctx, agentID, countryCode).Scan(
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
