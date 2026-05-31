package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// RoundRobinRotationWorker manages automatic rotation for round-robin and lowest-latency routing policies
type RoundRobinRotationWorker struct {
	gateway *Gateway
	ticker  *time.Ticker
	stopCh  chan struct{}
}

// loadInterfacePushDNS returns the comma-or-space-separated DNS list from
// wireguard_interfaces.dns for the given client interface ID. The rotation
// command must carry this so the agent can re-pin /32 routes for the pushed
// DNS servers when it flushes-and-rebuilds the per-client overlay_client_<id>
// table — without it, a rotation would drop the DNS pin and break name
// resolution until the next full setup. Empty list (nil) is fine; the agent
// silently skips pinning.
func (w *RoundRobinRotationWorker) loadInterfacePushDNS(ctx context.Context, interfaceID int) []string {
	var dns sql.NullString
	err := w.gateway.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT dns FROM wireguard_interfaces WHERE id = $1`, interfaceID,
	).Scan(&dns)
	if err != nil {
		logger.Debug("loadInterfacePushDNS: lookup for interface %d failed: %v", interfaceID, err)
		return nil
	}
	return splitCommaSpace(dns.String)
}

// NewRoundRobinRotationWorker creates a new rotation worker
func NewRoundRobinRotationWorker(gateway *Gateway) *RoundRobinRotationWorker {
	return &RoundRobinRotationWorker{
		gateway: gateway,
		ticker:  time.NewTicker(30 * time.Second), // Check every 30 seconds
		stopCh:  make(chan struct{}),
	}
}

// Start begins the rotation worker
func (w *RoundRobinRotationWorker) Start() {
	logger.Info("[ROUTING-POLICY-WORKER] Starting Rotation Worker (check interval: 30s)")

	go func() {
		for {
			select {
			case <-w.ticker.C:
				w.processRotations()
			case <-w.stopCh:
				logger.Info("[ROUTING-POLICY-WORKER] Rotation Worker stopped")
				return
			}
		}
	}()
}

// Stop stops the rotation worker
func (w *RoundRobinRotationWorker) Stop() {
	w.ticker.Stop()
	close(w.stopCh)
}

// PeerRotationInfo contains info for a peer that needs rotation
type PeerRotationInfo struct {
	RuleID              int
	PeerID              int
	PeerName            string
	AgentID             string
	ClientInterfaceID   int
	ClientInterfaceName string
	ClientAllowedIP     string
	ServerInterfaceID   int
	ProviderInterfaceID int
	Region              string
	IntervalSeconds     int
	CurrentIndex        int
	CurrentExitPeerID   int
	CurrentExitName     string
	CurrentExitLatency  float64
	RoutingPolicy       string
	ServerNetworks      string // Bypass networks for this peer
	ClientCountryCode   string // Client's country code for geo-matching
}

// processRotations finds and processes all peers that need rotation (round-robin + lowest-latency + geo)
func (w *RoundRobinRotationWorker) processRotations() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	// Process WireGuard round-robin rotations
	w.processRoundRobinRotations(ctx)

	// Process WireGuard lowest-latency optimizations
	w.processLowestLatencyOptimizations(ctx)

	// Process WireGuard geo-based optimizations (best server in region)
	w.processGeoOptimizations(ctx)

	// Process OpenVPN client rotations (cross-protocol support - Phase 7.2)
	w.processOpenVPNClientRotations(ctx)
}

// processRoundRobinRotations handles time-based round-robin rotations
func (w *RoundRobinRotationWorker) processRoundRobinRotations(ctx context.Context) {
	db := w.gateway.dbManager.GetDB()

	// Find peers that need rotation
	query := `
		SELECT
			prr.id as rule_id,
			prr.peer_id,
			p.peer_name,
			i_client.agent_id,
			p.interface_id as client_interface_id,
			i_client.interface_name as client_interface_name,
			p.allowed_ips as client_allowed_ip,
			prr.server_interface_id,
			i_server.overlay_provider_interface_id,
			prr.round_robin_region,
			prr.round_robin_interval_seconds,
			prr.round_robin_current_index,
			COALESCE(prr.routing_provider_peer_id, 0) as current_exit_peer_id,
			COALESCE(p_exit.peer_name, 'none') as current_exit_name,
			COALESCE(p.server_networks, '') as server_networks
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.peer_id = p.id
		JOIN wireguard_interfaces i_client ON p.interface_id = i_client.id
		JOIN wireguard_interfaces i_server ON prr.server_interface_id = i_server.id
		LEFT JOIN wireguard_peers p_exit ON prr.routing_provider_peer_id = p_exit.id
		WHERE prr.routing_policy = 'round_robin'
		  AND prr.enabled = true
		  AND p.is_connected = true
		  AND (
		      prr.round_robin_last_rotation IS NULL
		      OR NOW() - prr.round_robin_last_rotation >=
		         INTERVAL '1 second' * prr.round_robin_interval_seconds
		  )
		ORDER BY prr.round_robin_last_rotation ASC NULLS FIRST
		LIMIT 10
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Error("[ROUND-ROBIN] Failed to query peers needing rotation: %v", err)
		return
	}
	defer rows.Close()

	var peers []PeerRotationInfo
	for rows.Next() {
		var peer PeerRotationInfo
		peer.RoutingPolicy = "round_robin"
		var serverNetworksCSV string
		var providerInterfaceIDNull sql.NullInt64
		err := rows.Scan(
			&peer.RuleID, &peer.PeerID, &peer.PeerName, &peer.AgentID,
			&peer.ClientInterfaceID, &peer.ClientInterfaceName, &peer.ClientAllowedIP,
			&peer.ServerInterfaceID, &providerInterfaceIDNull,
			&peer.Region, &peer.IntervalSeconds, &peer.CurrentIndex,
			&peer.CurrentExitPeerID, &peer.CurrentExitName, &serverNetworksCSV,
		)
		if err != nil {
			logger.Error("[ROUND-ROBIN] Failed to scan peer info: %v", err)
			continue
		}
		// Handle NULL provider interface ID
		if providerInterfaceIDNull.Valid {
			peer.ProviderInterfaceID = int(providerInterfaceIDNull.Int64)
		}

		// MIGRATION: Read bypass networks from table with CSV fallback
		peer.ServerNetworks = GetPeerBypassNetworksCSVWithFallback(ctx, db, peer.PeerID, serverNetworksCSV)

		peers = append(peers, peer)
	}

	if len(peers) == 0 {
		return // No rotations needed
	}

	logger.Info("[ROUND-ROBIN] Found %d peer(s) needing rotation", len(peers))

	// Process each peer
	for _, peer := range peers {
		if err := w.rotateRoundRobinPeer(ctx, &peer); err != nil {
			logger.Error("[ROUND-ROBIN] Failed to rotate peer %d (%s): %v",
				peer.PeerID, peer.PeerName, err)
		}
	}
}

// processLowestLatencyOptimizations checks if better exits are available for lowest-latency peers
func (w *RoundRobinRotationWorker) processLowestLatencyOptimizations(ctx context.Context) {
	db := w.gateway.dbManager.GetDB()

	// Find peers with lowest_latency policy
	query := `
		SELECT
			prr.id as rule_id,
			prr.peer_id,
			p.peer_name,
			i_client.agent_id,
			p.interface_id as client_interface_id,
			i_client.interface_name as client_interface_name,
			p.allowed_ips as client_allowed_ip,
			prr.server_interface_id,
			i_server.overlay_provider_interface_id,
			COALESCE(prr.routing_provider_peer_id, 0) as current_exit_peer_id,
			COALESCE(p_exit.peer_name, 'none') as current_exit_name,
			COALESCE(p_exit.latency_ms, 999999) as current_exit_latency
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.peer_id = p.id
		JOIN wireguard_interfaces i_client ON p.interface_id = i_client.id
		JOIN wireguard_interfaces i_server ON prr.server_interface_id = i_server.id
		LEFT JOIN wireguard_peers p_exit ON prr.routing_provider_peer_id = p_exit.id
		WHERE prr.routing_policy = 'lowest_latency'
		  AND prr.enabled = true
		  AND p.is_connected = true
		ORDER BY prr.updated_at ASC
		LIMIT 20
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Error("[LOWEST-LATENCY] Failed to query peers: %v", err)
		return
	}
	defer rows.Close()

	var peers []PeerRotationInfo
	for rows.Next() {
		var peer PeerRotationInfo
		peer.RoutingPolicy = "lowest_latency"
		var providerInterfaceIDNull sql.NullInt64
		err := rows.Scan(
			&peer.RuleID, &peer.PeerID, &peer.PeerName, &peer.AgentID,
			&peer.ClientInterfaceID, &peer.ClientInterfaceName, &peer.ClientAllowedIP,
			&peer.ServerInterfaceID, &providerInterfaceIDNull,
			&peer.CurrentExitPeerID, &peer.CurrentExitName, &peer.CurrentExitLatency,
		)
		if err != nil {
			logger.Error("[LOWEST-LATENCY] Failed to scan peer info: %v", err)
			continue
		}
		// Handle NULL provider interface ID
		if providerInterfaceIDNull.Valid {
			peer.ProviderInterfaceID = int(providerInterfaceIDNull.Int64)
		}
		peers = append(peers, peer)
	}

	if len(peers) == 0 {
		return // No peers to optimize
	}

	optimized := 0
	for _, peer := range peers {
		if err := w.optimizeLowestLatencyPeer(ctx, &peer); err != nil {
			// Only log if it's not a "no better exit" error
			if !strings.Contains(err.Error(), "no better exit") {
				logger.Error("[LOWEST-LATENCY] Failed to optimize peer %d (%s): %v",
					peer.PeerID, peer.PeerName, err)
			}
		} else {
			optimized++
		}
	}

	if optimized > 0 {
		logger.Info("[LOWEST-LATENCY] Optimized %d peer(s) to better exits", optimized)
	}
}

// rotateRoundRobinPeer performs round-robin rotation for a single peer
func (w *RoundRobinRotationWorker) rotateRoundRobinPeer(ctx context.Context, peer *PeerRotationInfo) error {
	db := w.gateway.dbManager.GetDB()

	// Step 1: Get ONLY healthy exits in region (round-robin must use only healthy exits)
	exits, err := w.getHealthyExitsInRegion(ctx, peer.ProviderInterfaceID, peer.Region)
	if err != nil || len(exits) == 0 {
		return fmt.Errorf("no healthy exits in region %s: %w", peer.Region, err)
	}

	// Step 2: Calculate next index
	nextIndex := (peer.CurrentIndex + 1) % len(exits)
	newExit := exits[nextIndex]

	logger.Info("[ROUND-ROBIN] Rotating peer %d (%s): %s → %s (index: %d→%d, region: %s)",
		peer.PeerID, peer.PeerName,
		peer.CurrentExitName, newExit.ExitPeerName,
		peer.CurrentIndex, nextIndex, peer.Region)

	// Step 3: Get agent connection
	agent := w.gateway.GetAgentByID(peer.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", peer.AgentID)
	}

	// Step 4: Get new exit namespace
	var exitNamespace string
	err = db.QueryRowContext(ctx, `
		SELECT 'ns-' || peer_name FROM wireguard_peers WHERE id = $1
	`, newExit.ExitPeerID).Scan(&exitNamespace)
	if err != nil {
		return fmt.Errorf("failed to get exit namespace: %w", err)
	}

	// Step 5: Send WebSocket command to Agent
	commandArgs := map[string]interface{}{
		"client_peer_id":    float64(peer.PeerID),
		"old_exit_peer_id":  float64(peer.CurrentExitPeerID),
		"exit_peer_id":      float64(newExit.ExitPeerID),
		"exit_namespace":    exitNamespace,
		"client_interface":  peer.ClientInterfaceName,
		"client_allowed_ip": extractFirstIP(peer.ClientAllowedIP),
		"region":            peer.Region,
		"next_index":        float64(nextIndex),
		"server_networks":   peer.ServerNetworks, // Bypass networks to apply during rotation
		"pushed_dns":        w.loadInterfacePushDNS(ctx, peer.ClientInterfaceID),
	}

	logger.Debug("[ROUND-ROBIN] Sending rotate command to agent %s: %+v", peer.AgentID, commandArgs)

	result, err := w.gateway.SendCommandAndWait(peer.AgentID, "rotate_round_robin_exit", commandArgs, 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to send rotate command to agent: %w", err)
	}

	// Check if command was successful
	success, ok := result["success"].(bool)
	if !ok || !success {
		errorMsg := "unknown error"
		if errStr, ok := result["error"].(string); ok {
			errorMsg = errStr
		}
		return fmt.Errorf("agent rotation failed: %s", errorMsg)
	}

	logger.Info("[ROUND-ROBIN] Agent confirmed rotation for peer %d (%s): %s → %s",
		peer.PeerID, peer.PeerName, peer.CurrentExitName, newExit.ExitPeerName)

	// Step 6: ONLY NOW update database (after Agent confirmation)
	_, err = db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET round_robin_current_index = $1,
		    round_robin_last_rotation = NOW(),
		    routing_provider_peer_id = $2,
		    updated_at = NOW()
		WHERE id = $3
	`, nextIndex, newExit.ExitPeerID, peer.RuleID)

	if err != nil {
		// Log error but rotation was successful on agent side
		logger.Error("[ROUND-ROBIN] Failed to update database after successful rotation: %v", err)
		return fmt.Errorf("rotation succeeded on agent but DB update failed: %w", err)
	}

	// Step 7: Log rotation event
	w.logRotationEvent(ctx, peer.AgentID, peer.PeerID, newExit.ExitPeerID, peer.Region, nextIndex)

	logger.Info("[ROUND-ROBIN] ✅ Successfully rotated peer %d (%s) to %s (index: %d)",
		peer.PeerID, peer.PeerName, newExit.ExitPeerName, nextIndex)

	return nil
}

// optimizeLowestLatencyPeer checks if a better exit is available and switches to it
func (w *RoundRobinRotationWorker) optimizeLowestLatencyPeer(ctx context.Context, peer *PeerRotationInfo) error {
	db := w.gateway.dbManager.GetDB()

	// Step 1: Find the current best exit (lowest latency)
	var bestExitPeerID int
	var bestExitPeerName string
	var bestExitLatency float64

	err := db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.peer_name,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND p.is_connected = true
		  AND p.health_status = 'healthy'
		  AND p.latency_ms > 0
		  AND COALESCE(p.dns_only, false) = false
		ORDER BY p.latency_ms ASC NULLS LAST
		LIMIT 1
	`, peer.ProviderInterfaceID).Scan(&bestExitPeerID, &bestExitPeerName, &bestExitLatency)

	if err != nil {
		return fmt.Errorf("failed to find best exit: %w", err)
	}

	// Step 2: Check if we're already using the best exit
	if bestExitPeerID == peer.CurrentExitPeerID {
		return fmt.Errorf("no better exit available (current: %s @ %.1fms)",
			peer.CurrentExitName, peer.CurrentExitLatency)
	}

	// Step 3: Check if the improvement is significant (>5ms difference)
	latencyImprovement := peer.CurrentExitLatency - bestExitLatency
	if latencyImprovement < 5.0 {
		return fmt.Errorf("no better exit available (improvement %.1fms < 5ms threshold)",
			latencyImprovement)
	}

	logger.Info("[LOWEST-LATENCY] Optimizing peer %d (%s): %s (%.1fms) → %s (%.1fms) [improvement: %.1fms]",
		peer.PeerID, peer.PeerName,
		peer.CurrentExitName, peer.CurrentExitLatency,
		bestExitPeerName, bestExitLatency,
		latencyImprovement)

	// Step 4: Get agent connection
	agent := w.gateway.GetAgentByID(peer.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", peer.AgentID)
	}

	// Step 5: Get new exit namespace
	var exitNamespace string
	err = db.QueryRowContext(ctx, `
		SELECT 'ns-' || peer_name FROM wireguard_peers WHERE id = $1
	`, bestExitPeerID).Scan(&exitNamespace)
	if err != nil {
		return fmt.Errorf("failed to get exit namespace: %w", err)
	}

	// Step 6: Send WebSocket command to Agent
	commandArgs := map[string]interface{}{
		"client_peer_id":      float64(peer.PeerID),
		"old_exit_peer_id":    float64(peer.CurrentExitPeerID),
		"exit_peer_id":        float64(bestExitPeerID),
		"exit_namespace":      exitNamespace,
		"exit_peer_name":      bestExitPeerName,
		"routing_policy":      "lowest_latency",
		"latency_ms":          bestExitLatency,
		"latency_improvement": latencyImprovement,
		"pushed_dns":          w.loadInterfacePushDNS(ctx, peer.ClientInterfaceID),
	}

	logger.Debug("[LOWEST-LATENCY] Sending rotate command to agent %s: %+v", peer.AgentID, commandArgs)

	result, err := w.gateway.SendCommandAndWait(peer.AgentID, "rotate_round_robin_exit", commandArgs, 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to send rotate command to agent: %w", err)
	}

	// Check if command was successful
	success, ok := result["success"].(bool)
	if !ok || !success {
		errorMsg := "unknown error"
		if errStr, ok := result["error"].(string); ok {
			errorMsg = errStr
		}
		return fmt.Errorf("agent rotation failed: %s", errorMsg)
	}

	logger.Info("[LOWEST-LATENCY] Agent confirmed rotation for peer %d (%s): %s → %s",
		peer.PeerID, peer.PeerName, peer.CurrentExitName, bestExitPeerName)

	// Step 7: ONLY NOW update database (after Agent confirmation)
	_, err = db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1,
		    updated_at = NOW()
		WHERE id = $2
	`, bestExitPeerID, peer.RuleID)

	if err != nil {
		// Log error but rotation was successful on agent side
		logger.Error("[LOWEST-LATENCY] Failed to update database after successful rotation: %v", err)
		return fmt.Errorf("rotation succeeded on agent but DB update failed: %w", err)
	}

	// Step 8: Log rotation event
	w.logLatencyOptimizationEvent(ctx, peer.AgentID, peer.PeerID, bestExitPeerID,
		peer.CurrentExitLatency, bestExitLatency, latencyImprovement)

	logger.Info("[LOWEST-LATENCY] ✅ Successfully optimized peer %d (%s) to %s (latency: %.1fms → %.1fms)",
		peer.PeerID, peer.PeerName, bestExitPeerName, peer.CurrentExitLatency, bestExitLatency)

	return nil
}

// logRotationEvent logs rotation to database
func (w *RoundRobinRotationWorker) logRotationEvent(
	ctx context.Context,
	agentID string,
	peerID int,
	exitPeerID int,
	region string,
	index int,
) {
	db := w.gateway.dbManager.GetDB()

	metadata := fmt.Sprintf(`{"region":"%s","index":%d}`, region, index)

	_, err := db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			peer_id,
			exit_peer_id,
			routing_policy,
			trigger_type,
			event_type,
			metadata,
			success,
			created_at
		) VALUES ($1, $2, $3, 'round_robin', 'timer_rotation', 'rotation', $4::jsonb, true, NOW())
	`, agentID, peerID, exitPeerID, metadata)

	if err != nil {
		logger.Error("[ROUND-ROBIN] Failed to log rotation event: %v", err)
	}

	// Also log to overlay_endpoint_history for unified client exit tracking
	var exitPeerName, exitEndpoint, exitCountry string
	var exitLatency sql.NullFloat64
	peerName, _ := repository.NewWireGuardSQL(db).GetPeerName(ctx, peerID)
	_ = db.QueryRowContext(ctx, `
		SELECT peer_name, COALESCE(endpoint, ''), COALESCE(provider_country_code, country_code, ''), latency_ms
		FROM wireguard_peers WHERE id = $1
	`, exitPeerID).Scan(&exitPeerName, &exitEndpoint, &exitCountry, &exitLatency)

	var latencyVal interface{} = nil
	if exitLatency.Valid {
		latencyVal = exitLatency.Float64
	}
	_, _ = db.ExecContext(ctx, `
		INSERT INTO overlay_endpoint_history
		(event_type, peer_id, peer_name, exit_peer_id, exit_peer_name, exit_endpoint, exit_country, routing_policy, latency_ms, trigger_reason, agent_id)
		VALUES ('client_reroute', $1, $2, $3, $4, $5, $6, 'round_robin', $7, 'round_robin_rotation', $8)
	`, peerID, peerName, exitPeerID, exitPeerName, exitEndpoint, exitCountry, latencyVal, agentID)
}

// getHealthyExitsInRegion returns ONLY healthy exits for round-robin rotation
func (w *RoundRobinRotationWorker) getHealthyExitsInRegion(
	ctx context.Context,
	providerInterfaceID int,
	regionCode string,
) ([]*ExitSelection, error) {
	db := w.gateway.dbManager.GetDB()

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
		ORDER BY p.id ASC
	`, providerInterfaceID, regionCode)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []*ExitSelection
	for rows.Next() {
		var exitPeerID int
		var exitPeerName, exitCountryCode, exitCity string
		var exitLatencyMs float64

		if err := rows.Scan(&exitPeerID, &exitPeerName, &exitCountryCode, &exitCity, &exitLatencyMs); err != nil {
			logger.Error("[ROUND-ROBIN] Failed to scan exit: %v", err)
			continue
		}

		exits = append(exits, &ExitSelection{
			ExitPeerID:      exitPeerID,
			ExitPeerName:    exitPeerName,
			ExitCountryCode: exitCountryCode,
			ExitCity:        exitCity,
			ExitLatencyMs:   exitLatencyMs,
		})
	}

	return exits, nil
}

// logLatencyOptimizationEvent logs latency optimization to database
func (w *RoundRobinRotationWorker) logLatencyOptimizationEvent(
	ctx context.Context,
	agentID string,
	peerID int,
	exitPeerID int,
	oldLatency float64,
	newLatency float64,
	improvement float64,
) {
	db := w.gateway.dbManager.GetDB()

	metadata := fmt.Sprintf(`{"old_latency_ms":%.1f,"new_latency_ms":%.1f,"improvement_ms":%.1f}`,
		oldLatency, newLatency, improvement)

	_, err := db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			peer_id,
			exit_peer_id,
			routing_policy,
			trigger_type,
			event_type,
			metadata,
			success,
			created_at
		) VALUES ($1, $2, $3, 'lowest_latency', 'latency_optimization', 'rotation', $4::jsonb, true, NOW())
	`, agentID, peerID, exitPeerID, metadata)

	if err != nil {
		logger.Error("[LOWEST-LATENCY] Failed to log optimization event: %v", err)
	}
}

// processGeoOptimizations checks geo-based peers and selects best exit in their region
func (w *RoundRobinRotationWorker) processGeoOptimizations(ctx context.Context) {
	db := w.gateway.dbManager.GetDB()

	// Find peers with geo policy that need rotation check
	query := `
		SELECT
			prr.id as rule_id,
			prr.peer_id,
			p.peer_name,
			i_client.agent_id,
			p.interface_id as client_interface_id,
			i_client.interface_name as client_interface_name,
			p.allowed_ips as client_allowed_ip,
			prr.server_interface_id,
			i_server.overlay_provider_interface_id,
			prr.round_robin_region,
			prr.round_robin_interval_seconds,
			COALESCE(prr.routing_provider_peer_id, 0) as current_exit_peer_id,
			COALESCE(p_exit.peer_name, 'none') as current_exit_name,
			COALESCE(p_exit.latency_ms, 999999) as current_exit_latency,
			COALESCE(p.server_networks, '') as server_networks,
			COALESCE(p.client_country_code, '') as client_country_code
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.peer_id = p.id
		JOIN wireguard_interfaces i_client ON p.interface_id = i_client.id
		JOIN wireguard_interfaces i_server ON prr.server_interface_id = i_server.id
		LEFT JOIN wireguard_peers p_exit ON prr.routing_provider_peer_id = p_exit.id
		WHERE prr.routing_policy = 'geo_nearest'
		  AND prr.enabled = true
		  AND p.is_connected = true
		  AND (
		      prr.round_robin_last_rotation IS NULL
		      OR NOW() - prr.round_robin_last_rotation >=
		         INTERVAL '1 second' * COALESCE(prr.round_robin_interval_seconds, 300)
		  )
		ORDER BY prr.round_robin_last_rotation ASC NULLS FIRST
		LIMIT 10
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Error("[GEO] Failed to query peers needing optimization: %v", err)
		return
	}
	defer rows.Close()

	var peers []PeerRotationInfo
	for rows.Next() {
		var peer PeerRotationInfo
		peer.RoutingPolicy = "geo_nearest"
		var regionNull, serverNetworksNull, clientCountryNull sql.NullString
		var intervalNull sql.NullInt32
		var providerInterfaceIDNull sql.NullInt64
		err := rows.Scan(
			&peer.RuleID, &peer.PeerID, &peer.PeerName, &peer.AgentID,
			&peer.ClientInterfaceID, &peer.ClientInterfaceName, &peer.ClientAllowedIP,
			&peer.ServerInterfaceID, &providerInterfaceIDNull,
			&regionNull, &intervalNull,
			&peer.CurrentExitPeerID, &peer.CurrentExitName, &peer.CurrentExitLatency,
			&serverNetworksNull, &clientCountryNull,
		)
		if err != nil {
			logger.Error("[GEO] Failed to scan peer info: %v", err)
			continue
		}
		// Handle NULLs
		if providerInterfaceIDNull.Valid {
			peer.ProviderInterfaceID = int(providerInterfaceIDNull.Int64)
		}
		if regionNull.Valid {
			peer.Region = regionNull.String
		}
		if intervalNull.Valid {
			peer.IntervalSeconds = int(intervalNull.Int32)
		} else {
			peer.IntervalSeconds = 300 // Default 5 minutes
		}
		if clientCountryNull.Valid {
			peer.ClientCountryCode = strings.ToUpper(clientCountryNull.String)
		}

		// MIGRATION: Read bypass networks from table with CSV fallback
		var serverNetworksCSV string
		if serverNetworksNull.Valid {
			serverNetworksCSV = serverNetworksNull.String
		}
		peer.ServerNetworks = GetPeerBypassNetworksCSVWithFallback(ctx, db, peer.PeerID, serverNetworksCSV)

		// Skip peers without region configured
		if peer.Region == "" {
			continue
		}

		peers = append(peers, peer)
	}

	if len(peers) == 0 {
		return // No geo optimizations needed
	}

	optimized := 0
	for _, peer := range peers {
		if err := w.optimizeGeoPeer(ctx, &peer); err != nil {
			// Only log if it's not a "no better exit" error
			if !strings.Contains(err.Error(), "no better exit") {
				logger.Error("[GEO] Failed to optimize peer %d (%s): %v",
					peer.PeerID, peer.PeerName, err)
			}
		} else {
			optimized++
		}
	}

	if optimized > 0 {
		logger.Info("[GEO] Optimized %d peer(s) to best exits in their regions", optimized)
	}
}

// optimizeGeoPeer selects the best (lowest latency) exit in the peer's geo region
func (w *RoundRobinRotationWorker) optimizeGeoPeer(ctx context.Context, peer *PeerRotationInfo) error {
	db := w.gateway.dbManager.GetDB()

	// Step 1: Find the best exit - prefer same country as client, fall back to region
	// This prevents ping-pong with the exit health rerouter which enforces country matching
	var bestExitPeerID int
	var bestExitPeerName string
	var bestExitLatency float64

	// First try: best exit in client's own country (matches exit health rerouter's geo logic)
	if peer.ClientCountryCode != "" {
		_ = db.QueryRowContext(ctx, `
			SELECT
				p.id,
				p.peer_name,
				p.latency_ms
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE i.id = $1
			  AND UPPER(COALESCE(p.provider_country_code, p.country_code, '')) = $2
			  AND p.is_connected = true
			  AND p.health_status = 'healthy'
			  AND p.latency_ms > 0
			  AND COALESCE(p.dns_only, false) = false
			ORDER BY p.latency_ms ASC NULLS LAST
			LIMIT 1
		`, peer.ProviderInterfaceID, peer.ClientCountryCode).Scan(&bestExitPeerID, &bestExitPeerName, &bestExitLatency)
	}

	// Fallback: best exit in the entire region (only if no same-country exit found)
	if bestExitPeerID == 0 {
		err := db.QueryRowContext(ctx, `
			SELECT
				p.id,
				p.peer_name,
				p.latency_ms
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			JOIN overlay_exit_regions r ON COALESCE(p.provider_country_code, p.country_code) = ANY(r.country_codes)
			WHERE i.id = $1
			  AND r.region_code = $2
			  AND p.is_connected = true
			  AND p.health_status = 'healthy'
			  AND p.latency_ms > 0
			  AND COALESCE(p.dns_only, false) = false
			ORDER BY p.latency_ms ASC NULLS LAST
			LIMIT 1
		`, peer.ProviderInterfaceID, peer.Region).Scan(&bestExitPeerID, &bestExitPeerName, &bestExitLatency)

		if err != nil {
			return fmt.Errorf("failed to find best exit in region %s: %w", peer.Region, err)
		}
	}

	// Step 2: Check if we're already using the best exit
	if bestExitPeerID == peer.CurrentExitPeerID {
		// Update last_rotation timestamp even if no change (to prevent constant checking)
		_, _ = db.ExecContext(ctx, `
			UPDATE peer_routing_rules
			SET round_robin_last_rotation = NOW()
			WHERE id = $1
		`, peer.RuleID)
		return fmt.Errorf("no better exit available (current: %s @ %.1fms is best in %s)",
			peer.CurrentExitName, peer.CurrentExitLatency, peer.Region)
	}

	// Step 3: Check if the improvement is significant (>5ms difference)
	latencyImprovement := peer.CurrentExitLatency - bestExitLatency
	if latencyImprovement < 5.0 {
		// Update last_rotation timestamp even if no change
		_, _ = db.ExecContext(ctx, `
			UPDATE peer_routing_rules
			SET round_robin_last_rotation = NOW()
			WHERE id = $1
		`, peer.RuleID)
		return fmt.Errorf("no better exit available (improvement %.1fms < 5ms threshold)",
			latencyImprovement)
	}

	logger.Info("[GEO] Optimizing peer %d (%s) in region %s: %s (%.1fms) → %s (%.1fms) [improvement: %.1fms]",
		peer.PeerID, peer.PeerName, peer.Region,
		peer.CurrentExitName, peer.CurrentExitLatency,
		bestExitPeerName, bestExitLatency,
		latencyImprovement)

	// Step 4: Get agent connection
	agent := w.gateway.GetAgentByID(peer.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", peer.AgentID)
	}

	// Step 5: Get new exit namespace
	var exitNamespace string
	if nsErr := db.QueryRowContext(ctx, `
		SELECT 'ns-' || peer_name FROM wireguard_peers WHERE id = $1
	`, bestExitPeerID).Scan(&exitNamespace); nsErr != nil {
		return fmt.Errorf("failed to get exit namespace: %w", nsErr)
	}

	// Step 6: Send WebSocket command to Agent
	commandArgs := map[string]interface{}{
		"client_peer_id":      float64(peer.PeerID),
		"old_exit_peer_id":    float64(peer.CurrentExitPeerID),
		"exit_peer_id":        float64(bestExitPeerID),
		"exit_namespace":      exitNamespace,
		"client_interface":    peer.ClientInterfaceName,
		"client_allowed_ip":   extractFirstIP(peer.ClientAllowedIP),
		"region":              peer.Region,
		"server_networks":     peer.ServerNetworks,
		"routing_policy":      "geo_nearest",
		"latency_ms":          bestExitLatency,
		"latency_improvement": latencyImprovement,
		"pushed_dns":          w.loadInterfacePushDNS(ctx, peer.ClientInterfaceID),
	}

	logger.Debug("[GEO] Sending rotate command to agent %s: %+v", peer.AgentID, commandArgs)

	result, err := w.gateway.SendCommandAndWait(peer.AgentID, "rotate_round_robin_exit", commandArgs, 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to send rotate command to agent: %w", err)
	}

	// Check if command was successful
	success, ok := result["success"].(bool)
	if !ok || !success {
		errorMsg := "unknown error"
		if errStr, ok := result["error"].(string); ok {
			errorMsg = errStr
		}
		return fmt.Errorf("agent rotation failed: %s", errorMsg)
	}

	logger.Info("[GEO] Agent confirmed rotation for peer %d (%s): %s → %s",
		peer.PeerID, peer.PeerName, peer.CurrentExitName, bestExitPeerName)

	// Step 7: Update database (after Agent confirmation)
	_, err = db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1,
		    round_robin_last_rotation = NOW(),
		    updated_at = NOW()
		WHERE id = $2
	`, bestExitPeerID, peer.RuleID)

	if err != nil {
		logger.Error("[GEO] Failed to update database after successful rotation: %v", err)
		return fmt.Errorf("rotation succeeded on agent but DB update failed: %w", err)
	}

	// Step 8: Log rotation event
	w.logGeoOptimizationEvent(ctx, peer.AgentID, peer.PeerID, bestExitPeerID,
		peer.Region, peer.CurrentExitLatency, bestExitLatency, latencyImprovement)

	logger.Info("[GEO] ✅ Successfully optimized peer %d (%s) to %s in region %s (latency: %.1fms → %.1fms)",
		peer.PeerID, peer.PeerName, bestExitPeerName, peer.Region, peer.CurrentExitLatency, bestExitLatency)

	return nil
}

// logGeoOptimizationEvent logs geo optimization to database
func (w *RoundRobinRotationWorker) logGeoOptimizationEvent(
	ctx context.Context,
	agentID string,
	peerID int,
	exitPeerID int,
	region string,
	oldLatency float64,
	newLatency float64,
	improvement float64,
) {
	db := w.gateway.dbManager.GetDB()

	metadata := fmt.Sprintf(`{"region":"%s","old_latency_ms":%.1f,"new_latency_ms":%.1f,"improvement_ms":%.1f}`,
		region, oldLatency, newLatency, improvement)

	_, err := db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			peer_id,
			exit_peer_id,
			routing_policy,
			trigger_type,
			event_type,
			metadata,
			success,
			created_at
		) VALUES ($1, $2, $3, 'geo', 'geo_optimization', 'rotation', $4::jsonb, true, NOW())
	`, agentID, peerID, exitPeerID, metadata)

	if err != nil {
		logger.Error("[GEO] Failed to log optimization event: %v", err)
	}
}

// ============================================================================
// OPENVPN CLIENT ROTATIONS (Cross-Protocol Support - Phase 7.2)
// ============================================================================

// OpenVPNClientRotationInfo contains info for an OpenVPN client that needs rotation
type OpenVPNClientRotationInfo struct {
	ClientID            int
	CommonName          string
	AgentID             string
	InterfaceID         int
	InterfaceName       string
	VirtualAddress      string
	RoutingPolicy       string
	ProtocolPreference  string
	CurrentExitID       sql.NullInt64
	CurrentExitProtocol sql.NullString
}

// processOpenVPNClientRotations handles routing rotations for OpenVPN overlay clients
func (w *RoundRobinRotationWorker) processOpenVPNClientRotations(ctx context.Context) {
	db := w.gateway.dbManager.GetDB()

	// Find OpenVPN clients on overlay_clients interfaces that need routing updates
	query := `
		SELECT
			c.id as client_id,
			c.certificate_cn as common_name,
			i.agent_id,
			i.id as interface_id,
			i.interface_name,
			c.virtual_address,
			COALESCE(i.overlay_routing_policy, 'lowest_latency') as routing_policy,
			COALESCE(i.overlay_provider_vpn_type, 'any') as protocol_preference,
			prr.routing_provider_peer_id as current_exit_id,
			prr.exit_protocol as current_exit_protocol
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		LEFT JOIN peer_routing_rules prr ON prr.openvpn_client_id = c.id
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND c.is_connected = true
		  AND COALESCE(i.overlay_routing_policy, 'lowest_latency') IN ('round_robin', 'lowest_latency', 'geo_nearest')
		  AND (
		      prr.id IS NULL  -- No routing rule yet
		      OR (
		          prr.routing_policy = 'round_robin'
		          AND (
		              prr.round_robin_last_rotation IS NULL
		              OR NOW() - prr.round_robin_last_rotation >= INTERVAL '5 minutes'
		          )
		      )
		  )
		ORDER BY prr.round_robin_last_rotation ASC NULLS FIRST
		LIMIT 10
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Error("[OVPN-ROTATION] Failed to query OpenVPN clients needing rotation: %v", err)
		return
	}
	defer rows.Close()

	var clients []OpenVPNClientRotationInfo
	for rows.Next() {
		var client OpenVPNClientRotationInfo
		err := rows.Scan(
			&client.ClientID, &client.CommonName, &client.AgentID,
			&client.InterfaceID, &client.InterfaceName, &client.VirtualAddress,
			&client.RoutingPolicy, &client.ProtocolPreference,
			&client.CurrentExitID, &client.CurrentExitProtocol,
		)
		if err != nil {
			logger.Error("[OVPN-ROTATION] Failed to scan client info: %v", err)
			continue
		}
		clients = append(clients, client)
	}

	if len(clients) == 0 {
		return // No OpenVPN clients need rotation
	}

	logger.Info("[OVPN-ROTATION] Found %d OpenVPN client(s) needing rotation", len(clients))

	// Get UnifiedRoutingEngine
	routingEngine := w.gateway.getUnifiedRoutingEngine()
	if routingEngine == nil {
		logger.Error("[OVPN-ROTATION] UnifiedRoutingEngine not available")
		return
	}

	rotated := 0
	for _, client := range clients {
		if err := w.rotateOpenVPNClient(ctx, routingEngine, &client); err != nil {
			if !strings.Contains(err.Error(), "no better exit") {
				logger.Error("[OVPN-ROTATION] Failed to rotate client %d (%s): %v",
					client.ClientID, client.CommonName, err)
			}
		} else {
			rotated++
		}
	}

	if rotated > 0 {
		logger.Info("[OVPN-ROTATION] Rotated %d OpenVPN client(s) to new exits", rotated)
	}
}

// rotateOpenVPNClient performs routing rotation for a single OpenVPN client using UnifiedRoutingEngine
func (w *RoundRobinRotationWorker) rotateOpenVPNClient(
	ctx context.Context,
	routingEngine *UnifiedRoutingEngine,
	client *OpenVPNClientRotationInfo,
) error {
	// Determine protocol preference
	protocolPref := PreferAny
	switch client.ProtocolPreference {
	case "wireguard":
		protocolPref = PreferWireGuard
	case "openvpn":
		protocolPref = PreferOpenVPN
	}

	// Use UnifiedRoutingEngine to select best exit
	exit, err := routingEngine.SelectExitForClient(
		ctx,
		client.ClientID,
		ClientProtocolOpenVPN,
		client.AgentID,
		UnifiedRoutingPolicy(client.RoutingPolicy),
		protocolPref,
	)
	if err != nil {
		return fmt.Errorf("failed to select exit: %w", err)
	}

	// Check if this is actually a new exit
	if client.CurrentExitID.Valid &&
		int(client.CurrentExitID.Int64) == exit.ExitID &&
		client.CurrentExitProtocol.Valid &&
		ExitProtocol(client.CurrentExitProtocol.String) == exit.Protocol {
		return fmt.Errorf("no better exit available (current exit is optimal)")
	}

	logger.Info("[OVPN-ROTATION] Rotating OpenVPN client %d (%s): → %s (%s, policy=%s)",
		client.ClientID, client.CommonName, exit.ExitName, exit.Protocol, client.RoutingPolicy)

	// Update routing rule in database
	err = routingEngine.UpdateRoutingRule(
		ctx,
		client.ClientID,
		ClientProtocolOpenVPN,
		exit.ExitID,
		exit.Protocol,
		UnifiedRoutingPolicy(client.RoutingPolicy),
		protocolPref,
	)
	if err != nil {
		return fmt.Errorf("failed to update routing rule: %w", err)
	}

	// Build and send routing command to agent
	cmd := routingEngine.BuildRoutingCommand(
		client.ClientID,
		ClientProtocolOpenVPN,
		client.VirtualAddress,
		exit,
	)

	result, err := w.gateway.SendCommandAndWait(client.AgentID, cmd.Command, map[string]interface{}{
		"client_id":       cmd.ClientID,
		"client_protocol": cmd.ClientProtocol,
		"client_network":  cmd.ClientNetwork,
		"exit_id":         cmd.ExitID,
		"exit_protocol":   cmd.ExitProtocol,
		"namespace":       cmd.Namespace,
		"veth_host":       cmd.VethHost,
		"veth_ns":         cmd.VethNs,
		"veth_subnet":     cmd.VethSubnet,
		"tunnel_ip":       cmd.TunnelIP,
		"overlay_mtu":     cmd.OverlayMTU,
		"request_id":      cmd.RequestID,
	}, 15*time.Second)

	if err != nil {
		return fmt.Errorf("agent command failed: %w", err)
	}

	// Check command result
	success, ok := result["success"].(bool)
	if !ok || !success {
		errorMsg := "unknown error"
		if errStr, ok := result["error"].(string); ok {
			errorMsg = errStr
		}
		return fmt.Errorf("agent rotation failed: %s", errorMsg)
	}

	logger.Info("[OVPN-ROTATION] Successfully rotated OpenVPN client %d (%s) to %s (%s)",
		client.ClientID, client.CommonName, exit.ExitName, exit.Protocol)

	return nil
}

// extractFirstIP extracts first IP from allowed_ips string
func extractFirstIP(allowedIPs string) string {
	if allowedIPs == "" {
		return ""
	}
	// Format can be: "10.100.113.2/32" or "10.100.113.2/32,fd00::2/128"
	parts := strings.Split(allowedIPs, ",")
	if len(parts) > 0 {
		ip := strings.TrimSpace(parts[0])
		// Remove CIDR suffix
		if idx := strings.Index(ip, "/"); idx != -1 {
			return ip[:idx]
		}
		return ip
	}
	return ""
}
