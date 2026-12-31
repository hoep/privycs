package workers

import (
	"context"
	"database/sql"
	"log"
	"time"
)

// OverlayExitHealthRerouter monitors exit health and reroutes clients from unhealthy exits
type OverlayExitHealthRerouter struct {
	db             *sql.DB
	triggerReroute func(clientPeerID, newExitPeerID, serverInterfaceID int)
	stopChan       chan struct{}
	doneChan       chan struct{}
	checkInterval  time.Duration
	immediateChan  chan string // Channel to trigger immediate check for specific exit
}

// RerouteCallback is the function signature for triggering a reroute
type RerouteCallback func(clientPeerID, newExitPeerID, serverInterfaceID int)

// NewOverlayExitHealthRerouter creates a new exit health rerouter
func NewOverlayExitHealthRerouter(db *sql.DB, triggerReroute RerouteCallback) *OverlayExitHealthRerouter {
	return &OverlayExitHealthRerouter{
		db:             db,
		triggerReroute: triggerReroute,
		stopChan:       make(chan struct{}),
		doneChan:       make(chan struct{}),
		checkInterval:  10 * time.Second,       // CRITICAL: Check every 10 seconds (was 30)
		immediateChan:  make(chan string, 100), // Buffered channel for immediate reroute triggers
	}
}

// TriggerImmediateReroute triggers immediate rerouting for clients on a specific exit
// Call this when an exit becomes unhealthy to avoid waiting for the next check cycle
func (r *OverlayExitHealthRerouter) TriggerImmediateReroute(exitPeerName string) {
	select {
	case r.immediateChan <- exitPeerName:
		log.Printf("[EXIT-HEALTH-REROUTER] Immediate reroute triggered for exit: %s", exitPeerName)
	default:
		// Channel full, will be handled by next regular check
		log.Printf("[EXIT-HEALTH-REROUTER] Immediate reroute queue full, will check on next cycle")
	}
}

// Start begins the health monitoring loop
func (r *OverlayExitHealthRerouter) Start() {
	log.Printf("[EXIT-HEALTH-REROUTER] Started - checking every %v (with immediate reroute support)", r.checkInterval)

	// Initial check after short delay
	time.Sleep(5 * time.Second)
	r.checkAndReroute()

	ticker := time.NewTicker(r.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.checkAndReroute()
		case exitName := <-r.immediateChan:
			// CRITICAL: Immediate reroute triggered - an exit just became unhealthy
			log.Printf("[EXIT-HEALTH-REROUTER] IMMEDIATE reroute check for unhealthy exit: %s", exitName)
			r.checkAndRerouteForExit(exitName)
		case <-r.stopChan:
			log.Printf("[EXIT-HEALTH-REROUTER] Stopping")
			close(r.doneChan)
			return
		}
	}
}

// Stop gracefully stops the rerouter
func (r *OverlayExitHealthRerouter) Stop() {
	log.Printf("[EXIT-HEALTH-REROUTER] Stop requested")
	close(r.stopChan)
	<-r.doneChan
	log.Printf("[EXIT-HEALTH-REROUTER] Stopped")
}

// AffectedClient represents a client that needs rerouting
type AffectedClient struct {
	ClientPeerID        int
	ClientPeerName      string
	ServerInterfaceID   int
	CurrentExitID       int
	CurrentExitName     string
	RoutingPolicy       string
	ProviderInterfaceID int
	ExitProtocol        string // "wireguard" or "openvpn"
}

// checkAndRerouteForExit immediately reroutes clients on a specific unhealthy exit
// This is called when an exit becomes unhealthy to avoid waiting for the next check cycle
func (r *OverlayExitHealthRerouter) checkAndRerouteForExit(exitPeerName string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Find clients specifically on this exit
	affectedClients, err := r.findClientsOnSpecificExit(ctx, exitPeerName)
	if err != nil {
		log.Printf("[EXIT-HEALTH-REROUTER] Error finding clients on exit %s: %v", exitPeerName, err)
		return
	}

	if len(affectedClients) == 0 {
		log.Printf("[EXIT-HEALTH-REROUTER] No clients currently on exit %s", exitPeerName)
		return
	}

	log.Printf("[EXIT-HEALTH-REROUTER] CRITICAL: Found %d clients on unhealthy exit %s - rerouting immediately!",
		len(affectedClients), exitPeerName)

	// Reroute each affected client
	rerouted := 0
	for _, client := range affectedClients {
		newExit, err := r.findHealthyExit(ctx, client)
		if err != nil {
			log.Printf("[EXIT-HEALTH-REROUTER] No healthy exit found for client %s: %v",
				client.ClientPeerName, err)
			continue
		}

		log.Printf("[EXIT-HEALTH-REROUTER] IMMEDIATE reroute: %s from %s to %s (%s)",
			client.ClientPeerName, client.CurrentExitName, newExit.PeerName, newExit.Protocol)

		// Update database with the new exit's protocol
		err = r.updateRoutingAssignment(ctx, client.ClientPeerID, newExit.PeerID, client.ServerInterfaceID, newExit.Protocol)
		if err != nil {
			log.Printf("[EXIT-HEALTH-REROUTER] Failed to update routing for %s: %v",
				client.ClientPeerName, err)
			continue
		}

		// Log reroute to history
		_, _ = r.db.ExecContext(ctx, `
			INSERT INTO overlay_endpoint_history
			(event_type, peer_id, peer_name, exit_peer_id, exit_peer_name, exit_endpoint, exit_country, routing_policy, latency_ms, trigger_reason)
			VALUES ('client_reroute', $1, $2, $3, $4, $5, $6, $7, $8, 'immediate_unhealthy_exit')
		`, client.ClientPeerID, client.ClientPeerName, newExit.PeerID, newExit.PeerName, newExit.Endpoint, newExit.CountryCode, client.RoutingPolicy, newExit.LatencyMs)

		// Trigger actual routing change via WebSocket
		if r.triggerReroute != nil {
			r.triggerReroute(client.ClientPeerID, newExit.PeerID, client.ServerInterfaceID)
		}

		rerouted++
		log.Printf("[EXIT-HEALTH-REROUTER] Successfully rerouted client %s to %s (latency: %.1fms)",
			client.ClientPeerName, newExit.PeerName, newExit.LatencyMs)
	}

	log.Printf("[EXIT-HEALTH-REROUTER] Immediate reroute complete: %d/%d clients rerouted from %s",
		rerouted, len(affectedClients), exitPeerName)
}

// findClientsOnSpecificExit finds clients currently routed to a specific failed
// exit (WireGuard or OpenVPN). The name alone is not enough: another site may
// have a healthy exit of the same name.
func (r *OverlayExitHealthRerouter) findClientsOnSpecificExit(ctx context.Context, exitPeerName string) ([]AffectedClient, error) {
	// CROSS-PROTOCOL: Search both WireGuard and OpenVPN exits
	query := `
		-- WireGuard clients on WireGuard exit
		SELECT
			prr.peer_id as client_peer_id,
			cp.peer_name as client_peer_name,
			prr.server_interface_id,
			prr.routing_provider_peer_id as current_exit_id,
			ep.peer_name as current_exit_name,
			COALESCE(prr.routing_policy, 'manual') as routing_policy,
			ep.interface_id as provider_interface_id,
			'wireguard'::VARCHAR(20) as exit_protocol
		FROM peer_routing_rules prr
		JOIN wireguard_peers cp ON prr.peer_id = cp.id
		JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
		WHERE prr.enabled = true
		  AND prr.routing_provider_peer_id IS NOT NULL
		  AND ep.peer_name = $1
		  AND ep.health_status IN ('offline', 'unhealthy')
		  AND cp.is_connected = true

		UNION ALL

		-- WireGuard clients on OpenVPN exit
		SELECT
			prr.peer_id as client_peer_id,
			cp.peer_name as client_peer_name,
			prr.server_interface_id,
			prr.openvpn_exit_id as current_exit_id,
			oe.exit_name as current_exit_name,
			COALESCE(prr.routing_policy, 'manual') as routing_policy,
			oe.interface_id as provider_interface_id,
			'openvpn'::VARCHAR(20) as exit_protocol
		FROM peer_routing_rules prr
		JOIN wireguard_peers cp ON prr.peer_id = cp.id
		JOIN openvpn_overlay_exits oe ON prr.openvpn_exit_id = oe.id
		WHERE prr.enabled = true
		  AND prr.openvpn_exit_id IS NOT NULL
		  AND oe.exit_name = $1
		  AND oe.health_status IN ('offline', 'unhealthy')
		  AND cp.is_connected = true
	`

	rows, err := r.db.QueryContext(ctx, query, exitPeerName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clients []AffectedClient
	for rows.Next() {
		var c AffectedClient
		err := rows.Scan(
			&c.ClientPeerID,
			&c.ClientPeerName,
			&c.ServerInterfaceID,
			&c.CurrentExitID,
			&c.CurrentExitName,
			&c.RoutingPolicy,
			&c.ProviderInterfaceID,
			&c.ExitProtocol,
		)
		if err != nil {
			log.Printf("[EXIT-HEALTH-REROUTER] Scan error: %v", err)
			continue
		}
		clients = append(clients, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return clients, nil
}

// checkAndReroute finds clients on unhealthy exits and reroutes them
func (r *OverlayExitHealthRerouter) checkAndReroute() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Find all clients currently routed to unhealthy exits
	affectedClients, err := r.findClientsOnUnhealthyExits(ctx)
	if err != nil {
		log.Printf("[EXIT-HEALTH-REROUTER] Error finding affected clients: %v", err)
		return
	}

	if len(affectedClients) == 0 {
		return
	}

	log.Printf("[EXIT-HEALTH-REROUTER] Found %d clients on unhealthy exits", len(affectedClients))

	// Reroute each affected client
	for _, client := range affectedClients {
		newExit, err := r.findHealthyExit(ctx, client)
		if err != nil {
			log.Printf("[EXIT-HEALTH-REROUTER] No healthy exit found for client %s: %v",
				client.ClientPeerName, err)
			continue
		}

		log.Printf("[EXIT-HEALTH-REROUTER] Rerouting client %s from unhealthy %s to healthy %s (%s)",
			client.ClientPeerName, client.CurrentExitName, newExit.PeerName, newExit.Protocol)

		// Update database with the new exit's protocol
		err = r.updateRoutingAssignment(ctx, client.ClientPeerID, newExit.PeerID, client.ServerInterfaceID, newExit.Protocol)
		if err != nil {
			log.Printf("[EXIT-HEALTH-REROUTER] Failed to update routing for %s: %v",
				client.ClientPeerName, err)
			continue
		}

		// Log reroute to history
		_, _ = r.db.ExecContext(ctx, `
			INSERT INTO overlay_endpoint_history
			(event_type, peer_id, peer_name, exit_peer_id, exit_peer_name, exit_endpoint, exit_country, routing_policy, latency_ms, trigger_reason)
			VALUES ('client_reroute', $1, $2, $3, $4, $5, $6, $7, $8, 'unhealthy_exit')
		`, client.ClientPeerID, client.ClientPeerName, newExit.PeerID, newExit.PeerName, newExit.Endpoint, newExit.CountryCode, client.RoutingPolicy, newExit.LatencyMs)

		// Trigger actual routing change via WebSocket
		if r.triggerReroute != nil {
			r.triggerReroute(client.ClientPeerID, newExit.PeerID, client.ServerInterfaceID)
		}

		log.Printf("[EXIT-HEALTH-REROUTER] Successfully rerouted client %s to %s (latency: %.1fms)",
			client.ClientPeerName, newExit.PeerName, newExit.LatencyMs)
	}
}

// findClientsOnUnhealthyExits finds all clients routed to unhealthy exits (WireGuard or OpenVPN)
func (r *OverlayExitHealthRerouter) findClientsOnUnhealthyExits(ctx context.Context) ([]AffectedClient, error) {
	// CROSS-PROTOCOL: Check both WireGuard and OpenVPN exits for unhealthy status
	query := `
		-- WireGuard clients on unhealthy WireGuard exits
		SELECT
			prr.peer_id as client_peer_id,
			cp.peer_name as client_peer_name,
			prr.server_interface_id,
			prr.routing_provider_peer_id as current_exit_id,
			ep.peer_name as current_exit_name,
			COALESCE(prr.routing_policy, 'manual') as routing_policy,
			ep.interface_id as provider_interface_id,
			'wireguard'::VARCHAR(20) as exit_protocol
		FROM peer_routing_rules prr
		JOIN wireguard_peers cp ON prr.peer_id = cp.id
		JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
		WHERE prr.enabled = true
		  AND prr.routing_provider_peer_id IS NOT NULL
		  AND (
			  -- Unhealthy exit condition
			  ep.health_status = 'unhealthy'
			  OR ep.health_status = 'offline'
			  OR (ep.health_status != 'healthy' AND COALESCE(ep.latency_ms, 0) = 0)
			  -- Geo mismatch condition: client has geo policy but exit is in wrong country
			  OR (
			      prr.routing_policy = 'geo'
			      AND COALESCE(cp.client_country_code, '') != ''
			      AND UPPER(COALESCE(cp.client_country_code, '')) != UPPER(COALESCE(ep.provider_country_code, ep.country_code, ''))
			      AND EXISTS (
			          SELECT 1 FROM wireguard_peers hp
			          WHERE hp.interface_id = ep.interface_id
			            AND hp.is_connected = true
			            AND hp.health_status = 'healthy'
			            AND UPPER(COALESCE(hp.provider_country_code, hp.country_code, '')) = UPPER(COALESCE(cp.client_country_code, ''))
			            AND hp.latency_ms > 0
			      )
			  )
		  )
		  AND cp.is_connected = true

		UNION ALL

		-- WireGuard clients on unhealthy OpenVPN exits
		SELECT
			prr.peer_id as client_peer_id,
			cp.peer_name as client_peer_name,
			prr.server_interface_id,
			prr.openvpn_exit_id as current_exit_id,
			oe.exit_name as current_exit_name,
			COALESCE(prr.routing_policy, 'manual') as routing_policy,
			oe.interface_id as provider_interface_id,
			'openvpn'::VARCHAR(20) as exit_protocol
		FROM peer_routing_rules prr
		JOIN wireguard_peers cp ON prr.peer_id = cp.id
		JOIN openvpn_overlay_exits oe ON prr.openvpn_exit_id = oe.id
		WHERE prr.enabled = true
		  AND prr.openvpn_exit_id IS NOT NULL
		  AND (
			  -- Unhealthy exit condition
			  oe.health_status = 'unhealthy'
			  OR oe.health_status = 'offline'
			  OR oe.is_active = false
			  OR (oe.health_status != 'healthy' AND COALESCE(oe.latency_ms, 0) = 0)
			  -- Geo mismatch for OpenVPN exits
			  OR (
			      prr.routing_policy = 'geo'
			      AND COALESCE(cp.client_country_code, '') != ''
			      AND UPPER(COALESCE(cp.client_country_code, '')) != UPPER(COALESCE(NULLIF(TRIM(oe.geo_country_code), ''), oe.country_code))
			      AND EXISTS (
			          SELECT 1 FROM openvpn_overlay_exits he
			          WHERE he.interface_id = oe.interface_id
			            AND he.is_active = true
			            AND he.health_status = 'healthy'
			            AND UPPER(COALESCE(NULLIF(TRIM(he.geo_country_code), ''), he.country_code)) = UPPER(COALESCE(cp.client_country_code, ''))
			            AND he.latency_ms > 0
			      )
			  )
		  )
		  AND cp.is_connected = true
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clients []AffectedClient
	for rows.Next() {
		var c AffectedClient
		err := rows.Scan(
			&c.ClientPeerID,
			&c.ClientPeerName,
			&c.ServerInterfaceID,
			&c.CurrentExitID,
			&c.CurrentExitName,
			&c.RoutingPolicy,
			&c.ProviderInterfaceID,
			&c.ExitProtocol,
		)
		if err != nil {
			log.Printf("[EXIT-HEALTH-REROUTER] Scan error: %v", err)
			continue
		}
		clients = append(clients, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return clients, nil
}

// HealthyExit represents a healthy exit option
type HealthyExit struct {
	PeerID      int
	PeerName    string
	LatencyMs   float64
	Endpoint    string
	CountryCode string
	Protocol    string // "wireguard" or "openvpn"
}

// findHealthyExit finds a healthy exit for the client based on their routing policy
// CROSS-PROTOCOL: Searches for healthy exits in the same protocol as the current exit
func (r *OverlayExitHealthRerouter) findHealthyExit(ctx context.Context, client AffectedClient) (*HealthyExit, error) {
	// Get client's country code for geo-based routing
	var clientCountry string
	_ = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(client_country_code, '')
		FROM wireguard_peers
		WHERE id = $1
	`, client.ClientPeerID).Scan(&clientCountry)
	return r.FindHealthyExit(ctx, client, clientCountry)
}

// FindHealthyExit is the choice itself, the same for the devices of every protocol.
func (r *OverlayExitHealthRerouter) FindHealthyExit(ctx context.Context, client AffectedClient, clientCountry string) (*HealthyExit, error) {
	// For OpenVPN exits, search in openvpn_overlay_exits
	if client.ExitProtocol == "openvpn" {
		return r.findHealthyOpenVPNExit(ctx, client, clientCountry)
	}

	// For WireGuard exits, search in wireguard_peers
	return r.findHealthyWireGuardExit(ctx, client, clientCountry)
}

// findHealthyWireGuardExit finds a healthy WireGuard exit
func (r *OverlayExitHealthRerouter) findHealthyWireGuardExit(ctx context.Context, client AffectedClient, clientCountry string) (*HealthyExit, error) {
	// For geo policy: prioritize exits in same country, then by latency
	if client.RoutingPolicy == "geo_nearest" && clientCountry != "" {
		query := `
			SELECT p.id, p.peer_name, COALESCE(p.latency_ms, 999) as latency_ms,
			       UPPER(COALESCE(NULLIF(TRIM(p.geo_country_code), ''), p.provider_country_code, p.country_code)) as exit_country,
			       COALESCE(p.endpoint, '') as endpoint,
			       'wireguard'::VARCHAR(20) as protocol
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE i.id = $1
			  AND p.is_connected = true
			  AND p.health_status = 'healthy'
			  AND p.latency_ms > 0
			  AND p.id != $2
			  AND COALESCE(p.dns_only, false) = false
			ORDER BY
			  CASE WHEN UPPER(COALESCE(NULLIF(TRIM(p.geo_country_code), ''), p.provider_country_code, p.country_code)) = UPPER($3) THEN 0 ELSE 1 END,
			  p.latency_ms ASC
			LIMIT 1
		`

		var exit HealthyExit
		err := r.db.QueryRowContext(ctx, query, client.ProviderInterfaceID, client.CurrentExitID, clientCountry).Scan(
			&exit.PeerID,
			&exit.PeerName,
			&exit.LatencyMs,
			&exit.CountryCode,
			&exit.Endpoint,
			&exit.Protocol,
		)
		if err == nil {
			if exit.CountryCode == clientCountry {
				log.Printf("[EXIT-HEALTH-REROUTER] Found geo-matching WG exit %s in %s for client %s",
					exit.PeerName, clientCountry, client.ClientPeerName)
			} else {
				log.Printf("[EXIT-HEALTH-REROUTER] No WG exit in %s, using %s (%s) for client %s",
					clientCountry, exit.PeerName, exit.CountryCode, client.ClientPeerName)
			}
			return &exit, nil
		}
	}

	// Default/fallback: find healthy exit from same provider interface, ordered by latency
	query := `
		SELECT p.id, p.peer_name, COALESCE(p.latency_ms, 999) as latency_ms,
		       COALESCE(p.provider_country_code, p.country_code, '') as exit_country,
		       COALESCE(p.endpoint, '') as endpoint,
		       'wireguard'::VARCHAR(20) as protocol
		FROM wireguard_peers p
		WHERE p.interface_id = $1
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms > 0
		  AND p.id != $2
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC
		LIMIT 1
	`

	var exit HealthyExit
	err := r.db.QueryRowContext(ctx, query, client.ProviderInterfaceID, client.CurrentExitID).Scan(
		&exit.PeerID,
		&exit.PeerName,
		&exit.LatencyMs,
		&exit.CountryCode,
		&exit.Endpoint,
		&exit.Protocol,
	)
	if err != nil {
		return nil, err
	}

	return &exit, nil
}

// findHealthyOpenVPNExit finds a healthy OpenVPN exit
func (r *OverlayExitHealthRerouter) findHealthyOpenVPNExit(ctx context.Context, client AffectedClient, clientCountry string) (*HealthyExit, error) {
	// For geo policy: prioritize exits in same country, then by latency
	if client.RoutingPolicy == "geo_nearest" && clientCountry != "" {
		query := `
			SELECT e.id, e.exit_name, COALESCE(e.latency_ms, 999) as latency_ms,
			       COALESCE(UPPER(COALESCE(NULLIF(TRIM(e.geo_country_code), ''), e.country_code)), '') as exit_country,
			       CONCAT(e.server_hostname, ':', e.port) as endpoint,
			       'openvpn'::VARCHAR(20) as protocol
			FROM openvpn_overlay_exits e
			WHERE e.interface_id = $1
			  AND e.is_active = true
			  AND e.health_status = 'healthy'
			  AND e.latency_ms > 0
			  AND e.id != $2
			  AND COALESCE(e.dns_only, false) = false
			ORDER BY
			  CASE WHEN UPPER(COALESCE(NULLIF(TRIM(e.geo_country_code), ''), e.country_code)) = UPPER($3) THEN 0 ELSE 1 END,
			  e.latency_ms ASC
			LIMIT 1
		`

		var exit HealthyExit
		err := r.db.QueryRowContext(ctx, query, client.ProviderInterfaceID, client.CurrentExitID, clientCountry).Scan(
			&exit.PeerID,
			&exit.PeerName,
			&exit.LatencyMs,
			&exit.CountryCode,
			&exit.Endpoint,
			&exit.Protocol,
		)
		if err == nil {
			if exit.CountryCode == clientCountry {
				log.Printf("[EXIT-HEALTH-REROUTER] Found geo-matching OVPN exit %s in %s for client %s",
					exit.PeerName, clientCountry, client.ClientPeerName)
			} else {
				log.Printf("[EXIT-HEALTH-REROUTER] No OVPN exit in %s, using %s (%s) for client %s",
					clientCountry, exit.PeerName, exit.CountryCode, client.ClientPeerName)
			}
			return &exit, nil
		}
	}

	// Default/fallback: find healthy OpenVPN exit from same interface, ordered by latency
	query := `
		SELECT e.id, e.exit_name, COALESCE(e.latency_ms, 999) as latency_ms,
		       COALESCE(UPPER(COALESCE(NULLIF(TRIM(e.geo_country_code), ''), e.country_code)), '') as exit_country,
		       CONCAT(e.server_hostname, ':', e.port) as endpoint,
		       'openvpn'::VARCHAR(20) as protocol
		FROM openvpn_overlay_exits e
		WHERE e.interface_id = $1
		  AND e.is_active = true
		  AND e.health_status = 'healthy'
		  AND e.latency_ms > 0
		  AND e.id != $2
		  AND COALESCE(e.dns_only, false) = false
		ORDER BY e.latency_ms ASC
		LIMIT 1
	`

	var exit HealthyExit
	err := r.db.QueryRowContext(ctx, query, client.ProviderInterfaceID, client.CurrentExitID).Scan(
		&exit.PeerID,
		&exit.PeerName,
		&exit.LatencyMs,
		&exit.CountryCode,
		&exit.Endpoint,
		&exit.Protocol,
	)
	if err != nil {
		return nil, err
	}

	return &exit, nil
}

// updateRoutingAssignment updates the routing assignment in the database
// CROSS-PROTOCOL: Updates either routing_provider_peer_id (WireGuard) or openvpn_exit_id (OpenVPN)
func (r *OverlayExitHealthRerouter) updateRoutingAssignment(ctx context.Context, clientPeerID, newExitPeerID, serverInterfaceID int, protocol string) error {
	var query string
	if protocol == "openvpn" {
		// OpenVPN: set openvpn_exit_id, clear wireguard exit
		query = `
			UPDATE peer_routing_rules
			SET openvpn_exit_id = $1, routing_provider_peer_id = NULL, updated_at = NOW()
			WHERE peer_id = $2 AND server_interface_id = $3
		`
	} else {
		// WireGuard: set routing_provider_peer_id, clear openvpn exit
		query = `
			UPDATE peer_routing_rules
			SET routing_provider_peer_id = $1, openvpn_exit_id = NULL, updated_at = NOW()
			WHERE peer_id = $2 AND server_interface_id = $3
		`
	}
	_, err := r.db.ExecContext(ctx, query, newExitPeerID, clientPeerID, serverInterfaceID)
	return err
}
