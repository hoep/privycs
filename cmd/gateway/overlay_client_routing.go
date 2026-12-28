package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayClientRoutingManager handles routing decisions for overlay clients
type OverlayClientRoutingManager struct {
	getDB            func() *sql.DB
	gateway          *Gateway
	geoIP            *GeoIPLookup
	roundRobinTimers map[int]*time.Timer // peerID -> rotation timer
}

// RoutingPolicy represents the available routing policies
type RoutingPolicy string

const (
	RoutingPolicyManual        RoutingPolicy = "manual"
	RoutingPolicyGeo           RoutingPolicy = "geo_nearest"
	RoutingPolicyLowestLatency RoutingPolicy = "lowest_latency"
	RoutingPolicyRoundRobin    RoutingPolicy = "round_robin"
)

// ExitSelection represents a selected VPN exit for a client
type ExitSelection struct {
	ExitPeerID      int     `json:"exit_peer_id"`
	ExitPeerName    string  `json:"exit_peer_name"`
	ExitCountryCode string  `json:"exit_country_code"`
	ExitCity        string  `json:"exit_city"`
	ExitLatencyMs   float64 `json:"exit_latency_ms"`
	TotalLatencyMs  float64 `json:"total_latency_ms"`
	SelectionReason string  `json:"selection_reason"`
	Region          string  `json:"region,omitempty"`
	ExitProtocol    string  `json:"exit_protocol,omitempty"` // wireguard or openvpn
}

// NewOverlayClientRoutingManager creates a new routing manager
func NewOverlayClientRoutingManager(gateway *Gateway) *OverlayClientRoutingManager {
	return &OverlayClientRoutingManager{
		getDB:            func() *sql.DB { return gateway.dbManager.GetDB() },
		gateway:          gateway,
		geoIP:            NewGeoIPLookup(),
		roundRobinTimers: make(map[int]*time.Timer),
	}
}

// SelectExitForPeer selects the best VPN exit based on the routing policy
// Now supports exit pool from overlay_provider_interface_exits junction table
func (m *OverlayClientRoutingManager) SelectExitForPeer(
	ctx context.Context,
	clientPeerID int,
	policy RoutingPolicy,
	providerInterfaceID int,
) (*ExitSelection, error) {
	return m.SelectExitForPeerWithPool(ctx, clientPeerID, policy, providerInterfaceID, 0, "")
}

// SelectExitForPeerWithPool selects the best VPN exit based on the routing policy
// Includes support for client interface exit pools (cross-protocol exits)
func (m *OverlayClientRoutingManager) SelectExitForPeerWithPool(
	ctx context.Context,
	clientPeerID int,
	policy RoutingPolicy,
	providerInterfaceID int,
	clientInterfaceID int,
	clientVPNType string,
) (*ExitSelection, error) {
	logger.Debug("[RoutingManager] SelectExitForPeerWithPool called: peer=%d, policy=%s, provider=%d, client_iface=%d, vpn_type=%s",
		clientPeerID, policy, providerInterfaceID, clientInterfaceID, clientVPNType)

	// If client interface ID provided, check exit pool first
	if clientInterfaceID > 0 && clientVPNType != "" {
		logger.Debug("[RoutingManager] Checking exit pool for interface %d (%s)", clientInterfaceID, clientVPNType)
		poolExits, err := m.getExitsFromInterfacePool(ctx, clientInterfaceID, clientVPNType)
		switch {
		case err != nil:
			logger.Error("[RoutingManager] Exit pool query failed: %v", err)
		case len(poolExits) > 0:
			logger.Info("[RoutingManager] Using exit pool for interface %d (%s), %d exits available",
				clientInterfaceID, clientVPNType, len(poolExits))

			// WireGuard preference (owner policy: cross-protocol exits are
			// allowed, but WireGuard is preferred because it is faster). An
			// interface's pool may hold only OpenVPN exits (wgShield1: 25
			// OpenVPN, no WireGuard) while its provider interface offers
			// WireGuard exits; selectExitFromPool can only prefer WireGuard
			// within the pool, so try the provider's WireGuard exits first.
			if !poolHasWireGuard(poolExits) && providerInterfaceID > 0 && policy != RoutingPolicyManual {
				if wgExit, wgErr := m.selectProviderExit(ctx, clientPeerID, policy, providerInterfaceID, clientVPNType); wgErr == nil && wgExit != nil && wgExit.ExitPeerID > 0 {
					logger.Info("[RoutingManager] WireGuard preference: provider exit %s chosen over the interface's non-WireGuard pool exits",
						wgExit.ExitPeerName)
					return wgExit, nil
				}
			}

			// Select from pool based on policy
			return m.selectExitFromPool(ctx, clientPeerID, policy, poolExits, clientVPNType)
		default:
			logger.Debug("[RoutingManager] No exits found in pool for interface %d", clientInterfaceID)
		}
	} else {
		logger.Debug("[RoutingManager] Skipping pool lookup: clientInterfaceID=%d, clientVPNType=%s", clientInterfaceID, clientVPNType)
	}

	// Fall back to standard provider interface selection
	return m.selectProviderExit(ctx, clientPeerID, policy, providerInterfaceID, clientVPNType)
}

// poolHasWireGuard reports whether a pool offers at least one WireGuard exit.
func poolHasWireGuard(poolExits []*PoolExitSelection) bool {
	for _, e := range poolExits {
		if e.ExitVPNType == "wireguard" {
			return true
		}
	}
	return false
}

// selectProviderExit selects a WireGuard exit of the provider interface by
// policy (the non-pool path).
func (m *OverlayClientRoutingManager) selectProviderExit(ctx context.Context, clientPeerID int, policy RoutingPolicy, providerInterfaceID int, clientVPNType string) (*ExitSelection, error) {
	switch policy {
	case RoutingPolicyManual:
		return m.selectManualExit(ctx, clientPeerID)

	case RoutingPolicyGeo:
		return m.selectGeoExit(ctx, clientPeerID, providerInterfaceID, clientVPNType)

	case RoutingPolicyLowestLatency:
		return m.selectLowestLatencyExit(ctx, clientPeerID, providerInterfaceID)

	case RoutingPolicyRoundRobin:
		return m.selectRoundRobinExit(ctx, clientPeerID, providerInterfaceID)

	default:
		// Defensive fallback: an unknown policy string should NEVER take
		// the routing offline. Log a warning so the drift is visible in
		// ops logs and fall back to lowest-latency selection so the peer
		// still gets a working exit.
		logger.Warning("[RoutingManager] Unknown routing policy %q for peer %d — falling back to lowest_latency", policy, clientPeerID)
		return m.selectLowestLatencyExit(ctx, clientPeerID, providerInterfaceID)
	}
}

// selectExitFromPool selects the best exit from a pool based on the routing policy
func (m *OverlayClientRoutingManager) selectExitFromPool(
	ctx context.Context,
	clientPeerID int,
	policy RoutingPolicy,
	poolExits []*PoolExitSelection,
	clientVPNType string,
) (*ExitSelection, error) {
	if len(poolExits) == 0 {
		return nil, fmt.Errorf("no exits available in pool")
	}

	// WireGuard preference (owner policy: always prefer WireGuard over
	// OpenVPN/IPSec). Restrict the candidate set to WireGuard exits and only
	// fall back to the full mixed-protocol pool when no WireGuard exit exists.
	// This keeps WireGuard clients on the same-protocol path (simpler, more
	// robust) and avoids the fragile cross-protocol WG-client→OpenVPN-exit route
	// whenever a WG exit is available. The geo/latency/round-robin selection
	// below then runs over the WG-only subset.
	wgExits := make([]*PoolExitSelection, 0, len(poolExits))
	for _, e := range poolExits {
		if e.ExitVPNType == "wireguard" {
			wgExits = append(wgExits, e)
		}
	}
	if len(wgExits) > 0 && len(wgExits) < len(poolExits) {
		logger.Info("[RoutingManager] WireGuard preference: %d/%d pool exits are WireGuard — selecting among those (OpenVPN/IPSec used only if no WG exit)",
			len(wgExits), len(poolExits))
	}
	if len(wgExits) > 0 {
		poolExits = wgExits
	}

	var selected *PoolExitSelection

	switch policy {
	case RoutingPolicyLowestLatency:
		// Pool is already sorted by priority and latency
		selected = poolExits[0]
		selected.HealthStatus = "pool: lowest latency"

	case RoutingPolicyGeo:
		// Get client's country and find matching exit
		clientCountry := m.getClientCountry(ctx, clientPeerID, clientVPNType)
		if clientCountry != "" {
			for _, exit := range poolExits {
				if strings.EqualFold(exit.CountryCode, clientCountry) {
					selected = exit
					break
				}
			}
		}
		if selected == nil {
			// Fallback to lowest latency
			selected = poolExits[0]
			selected.HealthStatus = fmt.Sprintf("pool: geo fallback (client in %s)", clientCountry)
		} else {
			selected.HealthStatus = fmt.Sprintf("pool: geo match (%s)", clientCountry)
		}

	case RoutingPolicyRoundRobin:
		// Simple round robin: use modulo based on current time
		index := int(time.Now().UnixNano()/int64(time.Minute)) % len(poolExits)
		selected = poolExits[index]
		selected.HealthStatus = fmt.Sprintf("pool: round robin (index %d/%d)", index+1, len(poolExits))

	case RoutingPolicyManual:
		// For manual, just return first exit (manual assignment should be set differently)
		selected = poolExits[0]
		selected.HealthStatus = "pool: manual selection"

	default:
		selected = poolExits[0]
		selected.HealthStatus = "pool: default selection"
	}

	// Convert PoolExitSelection to ExitSelection
	exitID, _ := strconv.Atoi(selected.ExitID)

	return &ExitSelection{
		ExitPeerID:      exitID,
		ExitPeerName:    selected.ExitName,
		ExitCountryCode: selected.CountryCode,
		ExitCity:        selected.City,
		ExitLatencyMs:   selected.LatencyMs,
		SelectionReason: fmt.Sprintf("%s (%s exit, priority %d)",
			selected.HealthStatus, selected.ExitVPNType, selected.Priority),
		ExitProtocol: selected.ExitVPNType, // Track which protocol the exit uses
	}, nil
}

// clientLastSeen returns the client's last public address and stored country
// from the table of its own protocol; ids repeat across protocols. An empty
// clientVPNType (callers that only know the id) searches all three.
func (m *OverlayClientRoutingManager) clientLastSeen(ctx context.Context, clientID int, clientVPNType string) (lastSeenIP, storedCountry sql.NullString, err error) {
	db := m.getDB()
	switch ClientType(clientVPNType) {
	case ClientTypeWireGuard:
		return repository.NewWireGuardSQL(db).GetPeerLastSeenAndCountry(ctx, clientID)
	case ClientTypeOpenVPN:
		return repository.NewOpenVPNSQL(db).GetClientLastSeenAndCountry(ctx, clientID)
	case ClientTypeIPSec:
		return repository.NewIPSecSQL(db).GetConnectionLastSeenAndCountry(ctx, clientID)
	}
	for _, t := range []ClientType{ClientTypeWireGuard, ClientTypeOpenVPN, ClientTypeIPSec} {
		lastSeenIP, storedCountry, err = m.clientLastSeen(ctx, clientID, string(t))
		if !errors.Is(err, sql.ErrNoRows) {
			break
		}
	}
	return lastSeenIP, storedCountry, err
}

// getClientCountry retrieves the client's country code from geolocation
func (m *OverlayClientRoutingManager) getClientCountry(ctx context.Context, clientPeerID int, clientVPNType string) string {
	lastSeenIP, storedCountry, err := m.clientLastSeen(ctx, clientPeerID, clientVPNType)
	if err != nil {
		logger.Warning("[RoutingManager] location of %s client %d unknown: %v", clientVPNType, clientPeerID, err)
		return ""
	}

	// Try fresh GeoIP lookup
	if lastSeenIP.Valid && lastSeenIP.String != "" {
		if geoInfo := m.geoIP.Lookup(lastSeenIP.String); geoInfo != nil {
			return geoInfo.CountryCode
		}
	}

	return storedCountry.String
}

// selectManualExit returns the manually assigned exit for a peer
func (m *OverlayClientRoutingManager) selectManualExit(ctx context.Context, clientPeerID int) (*ExitSelection, error) {
	db := m.getDB()

	var exitPeerID int
	var exitPeerName, exitCountryCode, exitCity sql.NullString
	var exitLatencyMs sql.NullFloat64

	err := repository.NewWireGuardSQL(db).ManualExitForPeerRow(ctx, clientPeerID).Scan(
		&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no manual exit assigned for peer %d", clientPeerID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get manual exit: %w", err)
	}

	return &ExitSelection{
		ExitPeerID:      exitPeerID,
		ExitPeerName:    exitPeerName.String,
		ExitCountryCode: exitCountryCode.String,
		ExitCity:        exitCity.String,
		ExitLatencyMs:   exitLatencyMs.Float64,
		SelectionReason: "manual assignment",
	}, nil
}

// selectGeoExit selects exit based on client's geographic location
// Supports both WireGuard peers and OpenVPN clients
func (m *OverlayClientRoutingManager) selectGeoExit(
	ctx context.Context,
	clientPeerID int,
	providerInterfaceID int,
	clientVPNType string,
) (*ExitSelection, error) {
	db := m.getDB()

	// Get client's last seen IP and stored country
	lastSeenIP, storedCountry, err := m.clientLastSeen(ctx, clientPeerID, clientVPNType)
	if err != nil {
		return nil, fmt.Errorf("failed to get client info: %w", err)
	}

	// ALWAYS perform fresh GeoIP lookup based on current IP
	// This ensures correct routing when client reconnects from different country
	var country string
	if lastSeenIP.Valid && lastSeenIP.String != "" {
		geoInfo := m.geoIP.Lookup(lastSeenIP.String)
		if geoInfo != nil {
			country = geoInfo.CountryCode
			// Update geo info if country changed or was empty
			// (stored for WireGuard peers only)
			if country != storedCountry.String && (clientVPNType == "" || clientVPNType == string(ClientTypeWireGuard)) {
				_ = repository.NewWireGuardSQL(db).SetPeerGeoInfoWithoutIP(
					ctx, clientPeerID, geoInfo.CountryCode, geoInfo.City, geoInfo.Latitude, geoInfo.Longitude,
				)
			}
		}
	}

	// Fallback to stored country only if GeoIP lookup failed
	if country == "" {
		country = storedCountry.String
	}

	// Try to find exit in same country
	if country != "" {
		exit, err := m.findExitByCountry(ctx, providerInterfaceID, country)
		if err == nil && exit != nil {
			exit.SelectionReason = fmt.Sprintf("geo match: client in %s", country)
			return exit, nil
		}
	}

	// Fallback: find best exit in the same REGION as the client
	// (e.g., client in CN → asia region → select HK/JP/SG exit with lowest latency)
	if country != "" {
		region, err := m.getRegionForCountry(ctx, country)
		if err == nil && region != "" {
			exits, err := m.getExitsInRegion(ctx, providerInterfaceID, region)
			if err == nil && len(exits) > 0 {
				// getExitsInRegion returns sorted by latency ASC, pick first
				best := exits[0]
				best.SelectionReason = fmt.Sprintf("geo region fallback: client in %s (%s region), nearest regional exit", country, region)
				return best, nil
			}
		}
	}

	// Final fallback to lowest latency (no region match found)
	exit, err := m.findLowestLatencyExitFromDB(ctx, providerInterfaceID)
	if err != nil {
		return nil, err
	}
	exit.SelectionReason = fmt.Sprintf("geo fallback: no exit in %s or region, using lowest latency", country)
	return exit, nil
}

// selectLowestLatencyExit selects exit with lowest total latency (client RTT + exit latency)
func (m *OverlayClientRoutingManager) selectLowestLatencyExit(
	ctx context.Context,
	clientPeerID int,
	providerInterfaceID int,
) (*ExitSelection, error) {
	db := m.getDB()

	// Get client RTT
	clientRTT, _ := repository.NewWireGuardSQL(db).GetPeerRTT(ctx, clientPeerID)
	clientLatency := clientRTT.Float64 // 0 if not measured

	// Find exit with lowest total latency
	var exitPeerID int
	var exitPeerName, exitCountryCode, exitCity sql.NullString
	var exitLatencyMs sql.NullFloat64

	err := repository.NewWireGuardSQL(db).LowestLatencyExitForInterfaceRow(ctx, providerInterfaceID).Scan(
		&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no healthy connected exits available")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find lowest latency exit: %w", err)
	}

	totalLatency := clientLatency + exitLatencyMs.Float64

	return &ExitSelection{
		ExitPeerID:      exitPeerID,
		ExitPeerName:    exitPeerName.String,
		ExitCountryCode: exitCountryCode.String,
		ExitCity:        exitCity.String,
		ExitLatencyMs:   exitLatencyMs.Float64,
		TotalLatencyMs:  totalLatency,
		SelectionReason: fmt.Sprintf("lowest latency: %.1fms (client: %.1fms + exit: %.1fms)",
			totalLatency, clientLatency, exitLatencyMs.Float64),
	}, nil
}

// exitRegion returns the region to choose exits from, "" for all of them: rules
// without a region and those with "All Regions".
func exitRegion(stored string) string {
	if stored == "all" {
		return ""
	}
	return stored
}

// selectRoundRobinExit selects the next exit in the rotation for the region
func (m *OverlayClientRoutingManager) selectRoundRobinExit(
	ctx context.Context,
	clientPeerID int,
	providerInterfaceID int,
) (*ExitSelection, error) {
	db := m.getDB()

	// Get round robin config for this peer
	var region sql.NullString
	var intervalSeconds sql.NullInt64
	var currentIndex sql.NullInt64
	var lastRotation sql.NullTime
	var routingRuleID int

	err := repository.NewWireGuardSQL(db).GetRoundRobinConfigByPeerRow(ctx, clientPeerID).Scan(
		&routingRuleID, &region, &intervalSeconds, &currentIndex, &lastRotation,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no round robin config for peer %d", clientPeerID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get round robin config: %w", err)
	}

	regionCode := exitRegion(region.String)

	interval := time.Duration(intervalSeconds.Int64) * time.Second
	if interval == 0 {
		interval = 5 * time.Minute // Default 5 minutes
	}

	// Check if rotation is needed
	needsRotation := !lastRotation.Valid || time.Since(lastRotation.Time) >= interval
	index := int(currentIndex.Int64)

	// Get exits in this region
	exits, err := m.getExitsInRegion(ctx, providerInterfaceID, regionCode)
	if err != nil {
		return nil, fmt.Errorf("exits in region %s: %w", regionCode, err)
	}
	if len(exits) == 0 {
		return nil, fmt.Errorf("no exits in region %s", regionCode)
	}

	if needsRotation {
		index = (index + 1) % len(exits)
		// Update rotation state
		_ = repository.NewWireGuardSQL(db).AdvanceRoundRobinRotation(ctx, routingRuleID, index)
	}
	index %= len(exits) // there may be fewer exits than last time

	selectedExit := exits[index]
	selectedExit.SelectionReason = fmt.Sprintf("round robin: %s region, index %d/%d", regionCode, index+1, len(exits))
	selectedExit.Region = regionCode

	return selectedExit, nil
}

// findExitByCountry finds a healthy exit in the specified country
func (m *OverlayClientRoutingManager) findExitByCountry(
	ctx context.Context,
	providerInterfaceID int,
	countryCode string,
) (*ExitSelection, error) {
	db := m.getDB()

	var exitPeerID int
	var exitPeerName, exitCity sql.NullString
	var exitLatencyMs sql.NullFloat64

	// Use UPPER for case-insensitive matching of country codes
	upperCountryCode := strings.ToUpper(strings.TrimSpace(countryCode))

	err := repository.NewWireGuardSQL(db).ExitByCountryForInterfaceRow(ctx, providerInterfaceID, upperCountryCode).Scan(
		&exitPeerID, &exitPeerName, &exitCity, &exitLatencyMs,
	)

	if err == sql.ErrNoRows {
		// Debug: Log available exits for this interface to help troubleshoot
		logger.Debug("[GeoRouting] No exit found in country %s for interface %d", upperCountryCode, providerInterfaceID)

		// Log what exits ARE available
		rows, debugErr := repository.NewWireGuardSQL(db).AvailableExitsForInterfaceRows(ctx, providerInterfaceID)
		if debugErr == nil {
			defer rows.Close()
			for rows.Next() {
				var name, country sql.NullString
				var connected bool
				var health sql.NullString
				var latency sql.NullFloat64
				if rows.Scan(&name, &country, &connected, &health, &latency) == nil {
					logger.Debug("[GeoRouting] Available exit: name=%s, country=%s, connected=%v, health=%s, latency=%.1f",
						name.String, country.String, connected, health.String, latency.Float64)
				}
			}
		}
		logIncompleteRead("the available exits", rows, debugErr)

		return nil, nil // No exit in this country
	}
	if err != nil {
		logger.Error("[GeoRouting] Error finding exit by country: %v", err)
		return nil, err
	}

	logger.Debug("[GeoRouting] Found exit in country %s: peer=%s, latency=%.1fms",
		upperCountryCode, exitPeerName.String, exitLatencyMs.Float64)

	return &ExitSelection{
		ExitPeerID:      exitPeerID,
		ExitPeerName:    exitPeerName.String,
		ExitCountryCode: countryCode,
		ExitCity:        exitCity.String,
		ExitLatencyMs:   exitLatencyMs.Float64,
	}, nil
}

// findLowestLatencyExitFromDB finds the exit with lowest latency
func (m *OverlayClientRoutingManager) findLowestLatencyExitFromDB(
	ctx context.Context,
	providerInterfaceID int,
) (*ExitSelection, error) {
	db := m.getDB()

	var exitPeerID int
	var exitPeerName, exitCountryCode, exitCity sql.NullString
	var exitLatencyMs sql.NullFloat64

	err := repository.NewWireGuardSQL(db).LowestLatencyHealthyExitForInterfaceRow(ctx, providerInterfaceID).Scan(
		&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs,
	)

	if err != nil {
		return nil, err
	}

	return &ExitSelection{
		ExitPeerID:      exitPeerID,
		ExitPeerName:    exitPeerName.String,
		ExitCountryCode: exitCountryCode.String,
		ExitCity:        exitCity.String,
		ExitLatencyMs:   exitLatencyMs.Float64,
	}, nil
}

// getExitsInRegion returns all healthy exits in a region
func (m *OverlayClientRoutingManager) getExitsInRegion(
	ctx context.Context,
	providerInterfaceID int,
	regionCode string,
) ([]*ExitSelection, error) {
	db := m.getDB()

	rows, err := repository.NewOverlayRoutingSQL(db).ExitsInRegionRows(ctx, providerInterfaceID, regionCode)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []*ExitSelection
	for rows.Next() {
		var exitPeerID int
		var exitPeerName, exitCountryCode, exitCity sql.NullString
		var exitLatencyMs sql.NullFloat64

		if err := rows.Scan(&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs); err != nil {
			continue
		}

		exits = append(exits, &ExitSelection{
			ExitPeerID:      exitPeerID,
			ExitPeerName:    exitPeerName.String,
			ExitCountryCode: exitCountryCode.String,
			ExitCity:        exitCity.String,
			ExitLatencyMs:   exitLatencyMs.Float64,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exits, nil
}

// getRegionForCountry looks up which region a country belongs to
func (m *OverlayClientRoutingManager) getRegionForCountry(ctx context.Context, countryCode string) (string, error) {
	return repository.NewOverlayRoutingSQL(m.getDB()).GetRegionForCountry(ctx, countryCode)
}

// PoolExitSelection represents an exit from the interface exit pool (supports both WG and OVPN)
type PoolExitSelection struct {
	ExitID        string  `json:"exit_id"`
	ExitName      string  `json:"exit_name"`
	ExitVPNType   string  `json:"exit_vpn_type"` // wireguard or openvpn
	CountryCode   string  `json:"country_code"`
	City          string  `json:"city"`
	LatencyMs     float64 `json:"latency_ms"`
	HealthStatus  string  `json:"health_status"`
	Priority      int     `json:"priority"`
	Weight        int     `json:"weight"`
	Namespace     string  `json:"namespace,omitempty"`
	VethHost      string  `json:"veth_host,omitempty"`
	VethNamespace string  `json:"veth_namespace,omitempty"`
	VethSubnet    string  `json:"veth_subnet,omitempty"`
	TunnelIP      string  `json:"tunnel_ip,omitempty"`
}

// getExitsFromInterfacePool retrieves all exits assigned to a client interface via the exit pool
// This queries the overlay_provider_interface_exits junction table and supports cross-protocol exits
func (m *OverlayClientRoutingManager) getExitsFromInterfacePool(
	ctx context.Context,
	clientInterfaceID int,
	clientVPNType string,
) ([]*PoolExitSelection, error) {
	db := m.getDB()

	// Query the exit pool junction table, joining with both WireGuard peers and OpenVPN exits
	rows, err := repository.NewOverlayRoutingSQL(db).ExitsFromInterfacePoolRows(ctx, clientInterfaceID, clientVPNType)

	if err != nil {
		return nil, fmt.Errorf("failed to query interface exit pool: %w", err)
	}
	defer rows.Close()

	var exits []*PoolExitSelection
	for rows.Next() {
		var exit PoolExitSelection
		var exitName, country, city, healthStatus sql.NullString
		var latencyMs sql.NullFloat64
		var namespace, vethHost, vethNs, vethSubnet, tunnelIP sql.NullString

		if err := rows.Scan(
			&exit.ExitID, &exit.ExitVPNType, &exitName, &country, &city,
			&latencyMs, &healthStatus, &exit.Priority, &exit.Weight,
			&namespace, &vethHost, &vethNs, &vethSubnet, &tunnelIP,
		); err != nil {
			logger.Error("[ExitPool] Failed to scan pool exit: %v", err)
			continue
		}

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

		exits = append(exits, &exit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query interface exit pool: %w", err)
	}

	logger.Debug("[ExitPool] Found %d exits in pool for interface %d (%s)", len(exits), clientInterfaceID, clientVPNType)

	return exits, nil
}

// SetManualExit manually assigns an exit to a peer.
// First tries to update any existing rule for this peer, then inserts if none exists.
func (m *OverlayClientRoutingManager) SetManualExit(
	ctx context.Context,
	clientPeerID int,
	exitPeerID int,
	serverInterfaceID int,
) error {
	wgRepo := repository.NewWireGuardSQL(m.getDB())

	// Update existing rule for this peer (regardless of server_interface_id)
	res, err := wgRepo.SetPeerRoutingProviderManual(ctx, clientPeerID, exitPeerID)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected > 0 {
		return nil
	}

	// No existing rule - insert new one
	return wgRepo.InsertManualPeerRoutingRule(ctx, serverInterfaceID, clientPeerID, exitPeerID)
}

// SetRoundRobinConfig configures round robin routing for a peer
func (m *OverlayClientRoutingManager) SetRoundRobinConfig(
	ctx context.Context,
	clientPeerID int,
	serverInterfaceID int,
	region string,
	intervalSeconds int,
) error {
	return repository.NewWireGuardSQL(m.getDB()).UpsertRoundRobinRoutingRule(
		ctx, serverInterfaceID, clientPeerID, region, intervalSeconds,
	)
}

// GetAvailableExits returns all available VPN exits for selection
func (m *OverlayClientRoutingManager) GetAvailableExits(
	ctx context.Context,
	providerInterfaceID int,
) ([]*ExitSelection, error) {
	db := m.getDB()

	rows, err := repository.NewOverlayRoutingSQL(db).AvailableExitsForInterfaceWithRegionRows(ctx, providerInterfaceID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []*ExitSelection
	for rows.Next() {
		var exitPeerID int
		var exitPeerName, exitCountryCode, exitCity, region sql.NullString
		var exitLatencyMs sql.NullFloat64

		if err := rows.Scan(&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs, &region); err != nil {
			continue
		}

		exits = append(exits, &ExitSelection{
			ExitPeerID:      exitPeerID,
			ExitPeerName:    exitPeerName.String,
			ExitCountryCode: exitCountryCode.String,
			ExitCity:        exitCity.String,
			ExitLatencyMs:   exitLatencyMs.Float64,
			Region:          region.String,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exits, nil
}

// GetAvailableRegions returns all available regions with exit counts
func (m *OverlayClientRoutingManager) GetAvailableRegions(
	ctx context.Context,
	providerInterfaceID int,
) ([]map[string]interface{}, error) {
	db := m.getDB()

	rows, err := repository.NewOverlayRoutingSQL(db).AvailableRegionsWithExitCountRows(ctx, providerInterfaceID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var regions []map[string]interface{}
	for rows.Next() {
		var regionCode, regionName string
		var exitCount int

		if err := rows.Scan(&regionCode, &regionName, &exitCount); err != nil {
			continue
		}

		regions = append(regions, map[string]interface{}{
			"region_code": regionCode,
			"region_name": regionName,
			"exit_count":  exitCount,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return regions, nil
}
