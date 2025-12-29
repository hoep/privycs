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
		checkInterval:  30 * time.Second, // Check every 30 seconds
	}
}

// Start begins the health monitoring loop
func (r *OverlayExitHealthRerouter) Start() {
	log.Printf("[EXIT-HEALTH-REROUTER] Started - checking every %v", r.checkInterval)

	// Initial check after short delay
	time.Sleep(10 * time.Second)
	r.checkAndReroute()

	ticker := time.NewTicker(r.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.checkAndReroute()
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

		log.Printf("[EXIT-HEALTH-REROUTER] Rerouting client %s from unhealthy %s to healthy %s",
			client.ClientPeerName, client.CurrentExitName, newExit.PeerName)

		// Update database
		err = r.updateRoutingAssignment(ctx, client.ClientPeerID, newExit.PeerID, client.ServerInterfaceID)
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

// findClientsOnUnhealthyExits finds all clients routed to unhealthy exits
func (r *OverlayExitHealthRerouter) findClientsOnUnhealthyExits(ctx context.Context) ([]AffectedClient, error) {
	query := `
		SELECT
			prr.peer_id as client_peer_id,
			cp.peer_name as client_peer_name,
			prr.server_interface_id,
			prr.routing_provider_peer_id as current_exit_id,
			ep.peer_name as current_exit_name,
			COALESCE(prr.routing_policy, 'manual') as routing_policy,
			ep.interface_id as provider_interface_id
		FROM peer_routing_rules prr
		JOIN wireguard_peers cp ON prr.peer_id = cp.id
		JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
		WHERE prr.enabled = true
		  AND prr.routing_provider_peer_id IS NOT NULL
		  AND (
			  -- Unhealthy exit condition
			  ep.health_status = 'unhealthy'
			  OR (ep.health_status != 'healthy' AND COALESCE(ep.latency_ms, 0) = 0)
			  -- Geo mismatch condition: client has geo policy but exit is in wrong country
			  OR (
			      prr.routing_policy = 'geo'
			      AND COALESCE(cp.client_country_code, '') != ''
			      AND UPPER(COALESCE(cp.client_country_code, '')) != UPPER(COALESCE(ep.provider_country_code, ep.country_code, ''))
			      -- Only reroute if a healthy exit in client's country exists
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
		)
		if err != nil {
			log.Printf("[EXIT-HEALTH-REROUTER] Scan error: %v", err)
			continue
		}
		clients = append(clients, c)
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
}

// findHealthyExit finds a healthy exit for the client based on their routing policy
func (r *OverlayExitHealthRerouter) findHealthyExit(ctx context.Context, client AffectedClient) (*HealthyExit, error) {
	// For geo policy: prioritize exits in same country, then by latency
	if client.RoutingPolicy == "geo" {
		// Get client's country code
		var clientCountry string
		_ = r.db.QueryRowContext(ctx, `
			SELECT COALESCE(client_country_code, '')
			FROM wireguard_peers
			WHERE id = $1
		`, client.ClientPeerID).Scan(&clientCountry)

		if clientCountry != "" {
			// Find healthy exit: same country first, then by latency
			// ORDER BY: 1) country match (0=match, 1=no match), 2) latency
			query := `
				SELECT p.id, p.peer_name, COALESCE(p.latency_ms, 999) as latency_ms,
				       COALESCE(p.provider_country_code, p.country_code) as exit_country,
				       COALESCE(p.endpoint, '') as endpoint
				FROM wireguard_peers p
				JOIN wireguard_interfaces i ON p.interface_id = i.id
				WHERE i.id = $1
				  AND p.is_connected = true
				  AND p.health_status = 'healthy'
				  AND p.latency_ms > 0
				  AND p.id != $2
				ORDER BY
				  CASE WHEN COALESCE(p.provider_country_code, p.country_code) = $3 THEN 0 ELSE 1 END,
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
			)
			if err == nil {
				if exit.CountryCode == clientCountry {
					log.Printf("[EXIT-HEALTH-REROUTER] Found geo-matching exit %s in %s for client %s",
						exit.PeerName, clientCountry, client.ClientPeerName)
				} else {
					log.Printf("[EXIT-HEALTH-REROUTER] No exit in %s, using %s (%s) for client %s",
						clientCountry, exit.PeerName, exit.CountryCode, client.ClientPeerName)
				}
				return &exit, nil
			}
		}
	}

	// Default/fallback: find healthy exit from same provider interface, ordered by latency
	query := `
		SELECT p.id, p.peer_name, COALESCE(p.latency_ms, 999) as latency_ms,
		       COALESCE(p.provider_country_code, p.country_code, '') as exit_country,
		       COALESCE(p.endpoint, '') as endpoint
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = (
			SELECT i2.id
			FROM wireguard_peers p2
			JOIN wireguard_interfaces i2 ON p2.interface_id = i2.id
			WHERE p2.id = $1
		)
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms > 0
		  AND p.id != $1
		ORDER BY p.latency_ms ASC
		LIMIT 1
	`

	var exit HealthyExit
	err := r.db.QueryRowContext(ctx, query, client.CurrentExitID).Scan(
		&exit.PeerID,
		&exit.PeerName,
		&exit.LatencyMs,
		&exit.CountryCode,
		&exit.Endpoint,
	)
	if err != nil {
		return nil, err
	}

	return &exit, nil
}

// updateRoutingAssignment updates the routing assignment in the database
func (r *OverlayExitHealthRerouter) updateRoutingAssignment(ctx context.Context, clientPeerID, newExitPeerID, serverInterfaceID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1, updated_at = NOW()
		WHERE peer_id = $2 AND server_interface_id = $3
	`, newExitPeerID, clientPeerID, serverInterfaceID)
	return err
}
