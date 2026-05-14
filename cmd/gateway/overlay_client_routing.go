package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// OverlayClientRoutingManager handles routing decisions for overlay clients
type OverlayClientRoutingManager struct {
	getDB            func() *sql.DB
	gateway          *Gateway
	geoIP            *GeoIPLookup
	roundRobinMutex  sync.Mutex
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

// BypassNetwork represents a network that bypasses VPN routing
type BypassNetwork struct {
	ID          int    `json:"id"`
	Network     string `json:"network"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	Priority    int    `json:"priority"`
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
		if err != nil {
			logger.Error("[RoutingManager] Exit pool query failed: %v", err)
		} else if len(poolExits) > 0 {
			logger.Info("[RoutingManager] Using exit pool for interface %d (%s), %d exits available",
				clientInterfaceID, clientVPNType, len(poolExits))

			// Select from pool based on policy
			return m.selectExitFromPool(ctx, clientPeerID, policy, poolExits)
		} else {
			logger.Debug("[RoutingManager] No exits found in pool for interface %d", clientInterfaceID)
		}
	} else {
		logger.Debug("[RoutingManager] Skipping pool lookup: clientInterfaceID=%d, clientVPNType=%s", clientInterfaceID, clientVPNType)
	}

	// Fall back to standard provider interface selection
	switch policy {
	case RoutingPolicyManual:
		return m.selectManualExit(ctx, clientPeerID)

	case RoutingPolicyGeo:
		return m.selectGeoExit(ctx, clientPeerID, providerInterfaceID)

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
) (*ExitSelection, error) {
	if len(poolExits) == 0 {
		return nil, fmt.Errorf("no exits available in pool")
	}

	var selected *PoolExitSelection

	switch policy {
	case RoutingPolicyLowestLatency:
		// Pool is already sorted by priority and latency
		selected = poolExits[0]
		selected.HealthStatus = "pool: lowest latency"

	case RoutingPolicyGeo:
		// Get client's country and find matching exit
		clientCountry := m.getClientCountry(ctx, clientPeerID)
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

// getClientCountry retrieves the client's country code from geolocation
func (m *OverlayClientRoutingManager) getClientCountry(ctx context.Context, clientPeerID int) string {
	db := m.getDB()

	var lastSeenIP sql.NullString
	var storedCountry sql.NullString

	// Try WireGuard peers first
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

	if err != nil {
		// Try IPSec connections
		_ = db.QueryRowContext(ctx, `
			SELECT COALESCE(remote_address, ''), ''
			FROM ipsec_connections
			WHERE id = $1
		`, clientPeerID).Scan(&lastSeenIP, &storedCountry)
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

	err := db.QueryRowContext(ctx, `
		SELECT
			prr.routing_provider_peer_id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.routing_provider_peer_id = p.id
		WHERE prr.peer_id = $1 AND prr.enabled = true
		LIMIT 1
	`, clientPeerID).Scan(&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs)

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
) (*ExitSelection, error) {
	db := m.getDB()

	// Get client's last seen IP and stored country
	// Try WireGuard peers first, then OpenVPN clients
	var lastSeenIP sql.NullString
	var storedCountry sql.NullString
	var clientProtocol string

	err := db.QueryRowContext(ctx, `
		SELECT last_seen_ip, client_country_code
		FROM wireguard_peers
		WHERE id = $1
	`, clientPeerID).Scan(&lastSeenIP, &storedCountry)

	if err == sql.ErrNoRows {
		// Try OpenVPN clients - use real_address for geolocation
		err = db.QueryRowContext(ctx, `
			SELECT split_part(real_address, '/', 1), ''
			FROM openvpn_clients
			WHERE id = $1
		`, clientPeerID).Scan(&lastSeenIP, &storedCountry)
		if err == nil {
			clientProtocol = "openvpn"
		} else if err == sql.ErrNoRows {
			// Try IPSec connections - use remote_address for geolocation
			err = db.QueryRowContext(ctx, `
				SELECT COALESCE(remote_address, ''), ''
				FROM ipsec_connections
				WHERE id = $1
			`, clientPeerID).Scan(&lastSeenIP, &storedCountry)
			if err == nil {
				clientProtocol = "ipsec"
			}
		}
	} else if err == nil {
		clientProtocol = "wireguard"
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get client info: %w", err)
	}

	_ = clientProtocol // Used for logging if needed

	// ALWAYS perform fresh GeoIP lookup based on current IP
	// This ensures correct routing when client reconnects from different country
	var country string
	if lastSeenIP.Valid && lastSeenIP.String != "" {
		geoInfo := m.geoIP.Lookup(lastSeenIP.String)
		if geoInfo != nil {
			country = geoInfo.CountryCode
			// Update geo info if country changed or was empty
			if country != storedCountry.String {
				_, _ = db.ExecContext(ctx, `
					UPDATE wireguard_peers
					SET client_country_code = $1, client_city = $2,
					    client_latitude = $3, client_longitude = $4
					WHERE id = $5
				`, geoInfo.CountryCode, geoInfo.City, geoInfo.Latitude, geoInfo.Longitude, clientPeerID)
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
	var clientRTT sql.NullFloat64
	_ = db.QueryRowContext(ctx, `
		SELECT client_rtt_ms FROM wireguard_peers WHERE id = $1
	`, clientPeerID).Scan(&clientRTT)

	clientLatency := clientRTT.Float64 // 0 if not measured

	// Find exit with lowest total latency
	var exitPeerID int
	var exitPeerName, exitCountryCode, exitCity sql.NullString
	var exitLatencyMs sql.NullFloat64

	err := db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms IS NOT NULL
		ORDER BY p.latency_ms ASC
		LIMIT 1
	`, providerInterfaceID).Scan(&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs)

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

	err := db.QueryRowContext(ctx, `
		SELECT id, round_robin_region, round_robin_interval_seconds,
		       round_robin_current_index, round_robin_last_rotation
		FROM peer_routing_rules
		WHERE peer_id = $1 AND enabled = true
		LIMIT 1
	`, clientPeerID).Scan(&routingRuleID, &region, &intervalSeconds, &currentIndex, &lastRotation)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no round robin config for peer %d", clientPeerID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get round robin config: %w", err)
	}

	regionCode := region.String
	if regionCode == "" {
		regionCode = "europe" // Default
	}

	interval := time.Duration(intervalSeconds.Int64) * time.Second
	if interval == 0 {
		interval = 5 * time.Minute // Default 5 minutes
	}

	// Check if rotation is needed
	needsRotation := !lastRotation.Valid || time.Since(lastRotation.Time) >= interval
	index := int(currentIndex.Int64)

	// Get exits in this region
	exits, err := m.getExitsInRegion(ctx, providerInterfaceID, regionCode)
	if err != nil || len(exits) == 0 {
		return nil, fmt.Errorf("no exits in region %s: %w", regionCode, err)
	}

	if needsRotation {
		index = (index + 1) % len(exits)
		// Update rotation state
		_, _ = db.ExecContext(ctx, `
			UPDATE peer_routing_rules
			SET round_robin_current_index = $1, round_robin_last_rotation = NOW()
			WHERE id = $2
		`, index, routingRuleID)
	}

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

	err := db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND UPPER(COALESCE(p.provider_country_code, p.country_code)) = $2
		  AND p.is_connected = true
		  AND p.health_status IN ('healthy', 'unknown')
		  AND COALESCE(p.dns_only, false) = false
		  AND (p.latency_ms > 0 OR p.latency_ms IS NULL)
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, providerInterfaceID, upperCountryCode).Scan(&exitPeerID, &exitPeerName, &exitCity, &exitLatencyMs)

	if err == sql.ErrNoRows {
		// Debug: Log available exits for this interface to help troubleshoot
		logger.Debug("[GeoRouting] No exit found in country %s for interface %d", upperCountryCode, providerInterfaceID)

		// Log what exits ARE available
		rows, debugErr := db.QueryContext(ctx, `
			SELECT p.peer_name, COALESCE(p.provider_country_code, p.country_code) as country,
			       p.is_connected, p.health_status, p.latency_ms
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE i.id = $1
			LIMIT 10
		`, providerInterfaceID)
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

	err := db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms > 0
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, providerInterfaceID).Scan(&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs)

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

	rows, err := db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		WHERE i.id = $1
		  AND r.region_code = $2
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC NULLS LAST
	`, providerInterfaceID, regionCode)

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

	return exits, nil
}

// getRegionForCountry looks up which region a country belongs to
func (m *OverlayClientRoutingManager) getRegionForCountry(ctx context.Context, countryCode string) (string, error) {
	var region string
	err := m.getDB().QueryRowContext(ctx, `
		SELECT region_code FROM overlay_exit_regions
		WHERE $1 = ANY(country_codes) LIMIT 1
	`, countryCode).Scan(&region)
	return region, err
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
	rows, err := db.QueryContext(ctx, `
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
				ELSE NULL
			END AS namespace,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_host
				ELSE NULL
			END AS veth_host,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_namespace
				ELSE NULL
			END AS veth_namespace,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.veth_subnet
				ELSE NULL
			END AS veth_subnet,
			CASE
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.tunnel_ip
				ELSE NULL
			END AS tunnel_ip
		FROM overlay_provider_interface_exits a
		LEFT JOIN wireguard_peers wp ON a.exit_vpn_type = 'wireguard' AND a.exit_id = wp.id::VARCHAR(36)
		LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36)
		WHERE a.interface_id = $1
		  AND a.interface_vpn_type = $2
		  AND a.enabled = true
		  AND (
		    (a.exit_vpn_type = 'wireguard' AND wp.is_connected = true AND wp.health_status IN ('healthy', 'unknown'))
		    OR
		    (a.exit_vpn_type = 'openvpn' AND oe.is_active = true AND oe.health_status IN ('healthy', 'degraded'))
		  )
		ORDER BY a.priority ASC, latency_ms ASC NULLS LAST
	`, clientInterfaceID, clientVPNType)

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

	logger.Debug("[ExitPool] Found %d exits in pool for interface %d (%s)", len(exits), clientInterfaceID, clientVPNType)

	return exits, nil
}

// GetBypassNetworks returns all bypass networks for an interface
func (m *OverlayClientRoutingManager) GetBypassNetworks(
	ctx context.Context,
	interfaceID int,
) ([]BypassNetwork, error) {
	db := m.getDB()

	rows, err := db.QueryContext(ctx, `
		SELECT id, network::text, description, enabled, priority
		FROM overlay_bypass_networks
		WHERE interface_id = $1
		ORDER BY priority ASC, network ASC
	`, interfaceID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var networks []BypassNetwork
	for rows.Next() {
		var n BypassNetwork
		var desc sql.NullString
		if err := rows.Scan(&n.ID, &n.Network, &desc, &n.Enabled, &n.Priority); err != nil {
			continue
		}
		n.Description = desc.String
		networks = append(networks, n)
	}

	return networks, nil
}

// AddBypassNetwork adds a new bypass network
func (m *OverlayClientRoutingManager) AddBypassNetwork(
	ctx context.Context,
	interfaceID int,
	network string,
	description string,
	priority int,
) (int, error) {
	// Validate CIDR
	_, _, err := net.ParseCIDR(network)
	if err != nil {
		return 0, fmt.Errorf("invalid CIDR: %w", err)
	}

	db := m.getDB()

	var id int
	err = db.QueryRowContext(ctx, `
		INSERT INTO overlay_bypass_networks (interface_id, network, description, priority)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, interfaceID, network, description, priority).Scan(&id)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return 0, fmt.Errorf("network %s already exists for this interface", network)
		}
		return 0, err
	}

	return id, nil
}

// DeleteBypassNetwork removes a bypass network
func (m *OverlayClientRoutingManager) DeleteBypassNetwork(ctx context.Context, networkID int) error {
	db := m.getDB()
	_, err := db.ExecContext(ctx, `DELETE FROM overlay_bypass_networks WHERE id = $1`, networkID)
	return err
}

// UpdateClientGeoInfo updates the client's geographic information based on their IP
func (m *OverlayClientRoutingManager) UpdateClientGeoInfo(ctx context.Context, peerID int, clientIP string) error {
	geoInfo := m.geoIP.Lookup(clientIP)
	if geoInfo == nil {
		return nil // No geo info available
	}

	db := m.getDB()
	_, err := db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET last_seen_ip = $1,
		    client_country_code = $2,
		    client_city = $3,
		    client_latitude = $4,
		    client_longitude = $5
		WHERE id = $6
	`, clientIP, geoInfo.CountryCode, geoInfo.City, geoInfo.Latitude, geoInfo.Longitude, peerID)

	return err
}

// UpdateClientRTT updates the client's measured round-trip time
func (m *OverlayClientRoutingManager) UpdateClientRTT(ctx context.Context, peerID int, rttMs float64) error {
	db := m.getDB()
	_, err := db.ExecContext(ctx, `
		UPDATE wireguard_peers SET client_rtt_ms = $1 WHERE id = $2
	`, rttMs, peerID)
	return err
}

// SetManualExit manually assigns an exit to a peer.
// First tries to update any existing rule for this peer, then inserts if none exists.
func (m *OverlayClientRoutingManager) SetManualExit(
	ctx context.Context,
	clientPeerID int,
	exitPeerID int,
	serverInterfaceID int,
) error {
	db := m.getDB()

	// Update existing rule for this peer (regardless of server_interface_id)
	res, err := db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1, routing_policy = 'manual', updated_at = NOW()
		WHERE peer_id = $2 AND enabled = true
	`, exitPeerID, clientPeerID)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected > 0 {
		return nil
	}

	// No existing rule - insert new one
	_, err = db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, enabled)
		VALUES ($1, $2, $3, 'manual', true)
	`, serverInterfaceID, clientPeerID, exitPeerID)

	return err
}

// SetRoundRobinConfig configures round robin routing for a peer
func (m *OverlayClientRoutingManager) SetRoundRobinConfig(
	ctx context.Context,
	clientPeerID int,
	serverInterfaceID int,
	region string,
	intervalSeconds int,
) error {
	db := m.getDB()

	_, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (
			server_interface_id, peer_id, routing_policy,
			round_robin_region, round_robin_interval_seconds, enabled
		)
		VALUES ($1, $2, 'round_robin', $3, $4, true)
		ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
		DO UPDATE SET
			routing_policy = 'round_robin',
			round_robin_region = $3,
			round_robin_interval_seconds = $4,
			round_robin_current_index = 0,
			round_robin_last_rotation = NULL,
			updated_at = NOW()
	`, serverInterfaceID, clientPeerID, region, intervalSeconds)

	return err
}

// GetAvailableExits returns all available VPN exits for selection
func (m *OverlayClientRoutingManager) GetAvailableExits(
	ctx context.Context,
	providerInterfaceID int,
) ([]*ExitSelection, error) {
	db := m.getDB()

	rows, err := db.QueryContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			COALESCE(p.provider_country_code, p.country_code),
			p.provider_city,
			p.latency_ms,
			r.region_code
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		WHERE i.id = $1
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		ORDER BY r.region_code, p.latency_ms ASC NULLS LAST
	`, providerInterfaceID)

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

	return exits, nil
}

// GetAvailableRegions returns all available regions with exit counts
func (m *OverlayClientRoutingManager) GetAvailableRegions(
	ctx context.Context,
	providerInterfaceID int,
) ([]map[string]interface{}, error) {
	db := m.getDB()

	rows, err := db.QueryContext(ctx, `
		SELECT
			r.region_code,
			r.region_name,
			COUNT(p.id) as exit_count
		FROM overlay_exit_regions r
		LEFT JOIN wireguard_peers p ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
		LEFT JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE (i.id = $1 OR i.id IS NULL)
		  AND (p.is_connected = true OR p.id IS NULL)
		  AND (p.health_status = 'healthy' OR p.id IS NULL)
		GROUP BY r.region_code, r.region_name
		ORDER BY r.region_name
	`, providerInterfaceID)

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

	return regions, nil
}

// PeerBypassNetworkEntry represents a bypass or excluded network entry
type PeerBypassNetworkEntry struct {
	Network     string `json:"network"`
	NetworkName string `json:"network_name,omitempty"` // Name from networks table if available
	Enabled     bool   `json:"enabled"`
	NetworkType string `json:"network_type"` // "bypass" (server-side ip rule) or "excluded" (client-side net_gateway)
}

// ClientType represents the type of overlay client
type ClientType string

const (
	ClientTypeWireGuard ClientType = "wireguard"
	ClientTypeOpenVPN   ClientType = "openvpn"
	ClientTypeIPSec     ClientType = "ipsec"
)

// DetectClientType determines if an ID belongs to a WireGuard peer, OpenVPN client, or IPSec connection
// Returns the client type and whether the client exists
func (m *OverlayClientRoutingManager) DetectClientType(ctx context.Context, id int) (ClientType, bool) {
	db := m.getDB()

	// First check if it's an OpenVPN client (overlay shield clients have interface_role = 'overlay_clients')
	var count int
	err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1 AND i.interface_role = 'overlay_clients'
	`, id).Scan(&count)

	if err == nil && count > 0 {
		return ClientTypeOpenVPN, true
	}

	// Check if it's a WireGuard peer (overlay shield clients have interface_role = 'overlay_clients')
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1 AND i.interface_role = 'overlay_clients'
	`, id).Scan(&count)

	if err == nil && count > 0 {
		return ClientTypeWireGuard, true
	}

	// Check if it's an IPSec connection (overlay shield clients have interface_role = 'overlay_clients')
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1 AND i.interface_role = 'overlay_clients'
	`, id).Scan(&count)

	if err == nil && count > 0 {
		return ClientTypeIPSec, true
	}

	// Fallback: check any OpenVPN client (for excluded networks on non-overlay clients)
	err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_clients WHERE id = $1`, id).Scan(&count)
	if err == nil && count > 0 {
		return ClientTypeOpenVPN, true
	}

	// Fallback: check any WireGuard peer (for backwards compatibility)
	err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_peers WHERE id = $1`, id).Scan(&count)
	if err == nil && count > 0 {
		return ClientTypeWireGuard, true
	}

	return "", false
}

// GetPeerBypassNetworks returns bypass or excluded networks from peer_bypass_networks or ipsec_bypass_networks table
// Supports WireGuard peers (peer_id), OpenVPN clients (openvpn_client_id), and IPSec connections
// networkType: "bypass" (default), "excluded", or "" (both types)
func (m *OverlayClientRoutingManager) GetPeerBypassNetworks(
	ctx context.Context,
	clientID int,
	networkType ...string,
) ([]PeerBypassNetworkEntry, error) {
	db := m.getDB()

	// Determine network type filter
	ntFilter := "bypass" // default
	if len(networkType) > 0 && networkType[0] != "" {
		ntFilter = networkType[0]
	}

	// Detect client type
	clientType, exists := m.DetectClientType(ctx, clientID)
	if !exists {
		return nil, sql.ErrNoRows
	}

	// Build a map of CIDR -> network name from networks table
	networkNames := make(map[string]string)
	rows, err := db.QueryContext(ctx, `SELECT network_cidr, network_name FROM networks`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var cidr, name string
			if err := rows.Scan(&cidr, &name); err == nil {
				networkNames[cidr] = name
			}
		}
	}

	var networks []PeerBypassNetworkEntry

	// IPSec connections use ipsec_bypass_networks table (separate from peer_bypass_networks)
	if clientType == ClientTypeIPSec {
		// Bug was binding the variadic `networkType` slice to $2 instead of
		// the resolved `ntFilter` string - the placeholder compared against
		// a slice literal never matched a row, so the UI showed an empty
		// list even after the user added bypass networks. ADD still worked
		// (it used a separate local `nt` variable), so networks were saved
		// to ipsec_bypass_networks but invisible in the routing-policy edit
		// modal.
		ipsecRows, err := db.QueryContext(ctx, `
			SELECT network, enabled, COALESCE(network_type, 'bypass')
			FROM ipsec_bypass_networks
			WHERE connection_id = $1 AND COALESCE(network_type, 'bypass') = $2
			ORDER BY priority ASC, created_at ASC
		`, clientID, ntFilter)
		if err == nil {
			defer ipsecRows.Close()
			for ipsecRows.Next() {
				var network string
				var enabled bool
				var ntype string
				if err := ipsecRows.Scan(&network, &enabled, &ntype); err != nil {
					continue
				}
				entry := PeerBypassNetworkEntry{
					Network:     network,
					Enabled:     enabled,
					NetworkType: ntype,
				}
				if name, ok := networkNames[network]; ok {
					entry.NetworkName = name
				}
				networks = append(networks, entry)
			}
		}
		return networks, nil
	}

	// Query based on client type (WireGuard or OpenVPN) with network_type filter
	var query string
	if clientType == ClientTypeOpenVPN {
		query = `
			SELECT network, enabled, COALESCE(network_type, 'bypass')
			FROM peer_bypass_networks
			WHERE openvpn_client_id = $1 AND COALESCE(network_type, 'bypass') = $2
			ORDER BY priority DESC, network ASC
		`
	} else {
		query = `
			SELECT network, enabled, COALESCE(network_type, 'bypass')
			FROM peer_bypass_networks
			WHERE peer_id = $1 AND COALESCE(network_type, 'bypass') = $2
			ORDER BY priority DESC, network ASC
		`
	}

	networkRows, err := db.QueryContext(ctx, query, clientID, ntFilter)

	if err == nil {
		defer networkRows.Close()
		for networkRows.Next() {
			var network string
			var enabled bool
			var nt string

			if err := networkRows.Scan(&network, &enabled, &nt); err != nil {
				continue
			}

			entry := PeerBypassNetworkEntry{
				Network:     network,
				Enabled:     enabled,
				NetworkType: nt,
			}
			// Look up network name
			if name, ok := networkNames[network]; ok {
				entry.NetworkName = name
			}
			networks = append(networks, entry)
		}
	}

	// If no networks found in peer_bypass_networks table, fall back to server_networks field
	// (legacy implementation - only applies to WireGuard peers on non-overlay interfaces with bypass type)
	// NOTE: For overlay_clients, server_networks stores the CLIENT-SIDE AllowedIPs (split-tunnel CIDRs),
	// NOT bypass networks. Only use this fallback for routing/server interfaces where server_networks
	// truly represents bypass networks.
	if len(networks) == 0 && clientType == ClientTypeWireGuard && ntFilter == "bypass" {
		var serverNetworks sql.NullString
		var interfaceRole sql.NullString
		err := db.QueryRowContext(ctx, `
			SELECT wp.server_networks, wi.interface_role
			FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
			WHERE wp.id = $1
		`, clientID).Scan(&serverNetworks, &interfaceRole)

		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}

		// Skip fallback for overlay_clients — server_networks is client AllowedIPs, not bypass networks
		if interfaceRole.Valid && interfaceRole.String == "overlay_clients" {
			// No fallback
		} else if serverNetworks.Valid && serverNetworks.String != "" {
			// Parse comma-separated networks
			for _, network := range strings.Split(serverNetworks.String, ",") {
				network = strings.TrimSpace(network)
				if network != "" {
					entry := PeerBypassNetworkEntry{
						Network:     network,
						Enabled:     true,
						NetworkType: "bypass",
					}
					// Look up network name
					if name, ok := networkNames[network]; ok {
						entry.NetworkName = name
					}
					networks = append(networks, entry)
				}
			}
		}
	}

	return networks, nil
}

// AddPeerBypassNetwork adds a bypass or excluded network for a WireGuard peer or OpenVPN client
// networkType: "bypass" (default) or "excluded"
func (m *OverlayClientRoutingManager) AddPeerBypassNetwork(
	ctx context.Context,
	clientID int,
	network string,
	networkType ...string,
) error {
	// Validate CIDR
	_, _, err := net.ParseCIDR(network)
	if err != nil {
		return fmt.Errorf("invalid CIDR: %w", err)
	}

	// Determine network type
	nt := "bypass"
	if len(networkType) > 0 && networkType[0] != "" {
		nt = networkType[0]
	}
	if nt != "bypass" && nt != "excluded" {
		return fmt.Errorf("invalid network_type: %s (must be 'bypass' or 'excluded')", nt)
	}

	db := m.getDB()

	// Detect client type
	clientType, exists := m.DetectClientType(ctx, clientID)
	if !exists {
		return fmt.Errorf("client not found: %d", clientID)
	}

	// Insert into appropriate bypass networks table
	var query string
	if clientType == ClientTypeIPSec {
		query = `
			INSERT INTO ipsec_bypass_networks (connection_id, network, enabled, priority, network_type)
			VALUES ($1, $2, true, 100, $3)
			ON CONFLICT (connection_id, network, network_type) DO NOTHING
		`
		_, err = db.ExecContext(ctx, query, clientID, network, nt)
	} else if clientType == ClientTypeOpenVPN {
		query = `
			INSERT INTO peer_bypass_networks (openvpn_client_id, network, enabled, priority, network_type)
			VALUES ($1, $2, true, 100, $3)
			ON CONFLICT (openvpn_client_id, network, network_type) WHERE openvpn_client_id IS NOT NULL DO NOTHING
		`
		_, err = db.ExecContext(ctx, query, clientID, network, nt)
	} else {
		query = `
			INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority, network_type)
			VALUES ($1, $2, true, 100, $3)
			ON CONFLICT (peer_id, network, network_type) WHERE peer_id IS NOT NULL DO NOTHING
		`
		_, err = db.ExecContext(ctx, query, clientID, network, nt)
	}

	if err != nil {
		return fmt.Errorf("failed to add %s network: %w", nt, err)
	}

	return nil
}

// DeletePeerBypassNetwork removes a bypass or excluded network for a WireGuard peer or OpenVPN client
// networkType: "bypass" (default) or "excluded"
func (m *OverlayClientRoutingManager) DeletePeerBypassNetwork(
	ctx context.Context,
	clientID int,
	network string,
	networkType ...string,
) error {
	db := m.getDB()

	// Determine network type
	nt := "bypass"
	if len(networkType) > 0 && networkType[0] != "" {
		nt = networkType[0]
	}

	// Detect client type
	clientType, exists := m.DetectClientType(ctx, clientID)
	if !exists {
		return fmt.Errorf("client not found: %d", clientID)
	}

	// Delete from appropriate bypass networks table based on client type
	var query string
	if clientType == ClientTypeIPSec {
		query = `DELETE FROM ipsec_bypass_networks WHERE connection_id = $1 AND network = $2 AND COALESCE(network_type, 'bypass') = $3`
	} else if clientType == ClientTypeOpenVPN {
		query = `DELETE FROM peer_bypass_networks WHERE openvpn_client_id = $1 AND network = $2 AND COALESCE(network_type, 'bypass') = $3`
	} else {
		query = `DELETE FROM peer_bypass_networks WHERE peer_id = $1 AND network = $2 AND COALESCE(network_type, 'bypass') = $3`
	}

	var result sql.Result
	var err error
	result, err = db.ExecContext(ctx, query, clientID, network, nt)

	if err == nil {
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			return nil
		}
	}

	// For WireGuard peers only: fall back to server_networks field (legacy implementation, bypass only)
	if clientType == ClientTypeWireGuard && nt == "bypass" {
		var serverNetworks sql.NullString
		err = db.QueryRowContext(ctx, `
			SELECT server_networks FROM wireguard_peers WHERE id = $1
		`, clientID).Scan(&serverNetworks)

		if err != nil {
			if err == sql.ErrNoRows {
				return nil
			}
			return err
		}

		if !serverNetworks.Valid || serverNetworks.String == "" {
			return nil
		}

		var remainingNetworks []string
		found := false
		for _, n := range strings.Split(serverNetworks.String, ",") {
			n = strings.TrimSpace(n)
			if n != "" {
				if n == network {
					found = true
				} else {
					remainingNetworks = append(remainingNetworks, n)
				}
			}
		}

		if !found {
			return nil
		}

		var newServerNetworks *string
		if len(remainingNetworks) > 0 {
			joined := strings.Join(remainingNetworks, ",")
			newServerNetworks = &joined
		}

		_, err = db.ExecContext(ctx, `
			UPDATE wireguard_peers SET server_networks = $1, updated_at = NOW() WHERE id = $2
		`, newServerNetworks, clientID)

		return err
	}

	return nil
}

// GetAllBypassNetworksForPeer returns combined interface and peer bypass networks
func (m *OverlayClientRoutingManager) GetAllBypassNetworksForPeer(
	ctx context.Context,
	peerID int,
) ([]string, error) {
	db := m.getDB()

	// Get interface ID for this peer
	var interfaceID int
	err := db.QueryRowContext(ctx, `
		SELECT interface_id FROM wireguard_peers WHERE id = $1
	`, peerID).Scan(&interfaceID)

	if err != nil {
		return nil, err
	}

	var networks []string

	// Get interface-level bypass networks
	interfaceNetworks, err := m.GetBypassNetworks(ctx, interfaceID)
	if err == nil {
		for _, n := range interfaceNetworks {
			if n.Enabled {
				networks = append(networks, n.Network)
			}
		}
	}

	// Get peer-level bypass networks from peer_bypass_networks table (new implementation)
	peerNetworks, err := m.GetPeerBypassNetworks(ctx, peerID)
	if err == nil {
		for _, n := range peerNetworks {
			if n.Enabled {
				networks = append(networks, n.Network)
			}
		}
	}

	return networks, nil
}
