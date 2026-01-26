package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// DiscoveredNetwork represents a network discovered from agent
type DiscoveredNetwork struct {
	NetworkCIDR  string `json:"network_cidr"`
	NetworkName  string `json:"network_name"`
	NetworkType  string `json:"network_type"`
	Interface    string `json:"interface_name"`
	Gateway      string `json:"gateway"`
	Metric       int    `json:"metric"`
	IsActive     bool   `json:"is_active"`
	DiscoveredAt int64  `json:"discovered_at"`
}

// RouteEntry represents a discovered route from agent
type RouteEntry struct {
	DestinationCIDR string `json:"destination_cidr"`
	Gateway         string `json:"gateway"`
	Metric          int    `json:"metric"`
	Interface       string `json:"interface_name"`
	RoutingTableID  int    `json:"routing_table_id"`
}

// handleRouteDiscovery processes route discovery message from agent
// This extracts networks from agent's kernel routing table and stores them in database
func (g *Gateway) handleRouteDiscovery(agent *AgentConnection, msg GatewayMessage) {
	logger.Info("Processing route discovery from agent %s", agent.ID)

	// Check if message contains routes (new format) or networks (legacy format)
	routesData, hasRoutes := msg.Data["routes"].([]interface{})
	networksData, hasNetworks := msg.Data["networks"].([]interface{})

	if !hasRoutes && !hasNetworks {
		logger.Error("Invalid route discovery message - neither routes nor networks field present")
		g.sendRouteDiscoveryError(agent, "Invalid data format - missing routes or networks")
		return
	}

	// If routes are provided, store them directly in the routing_agent_routes table
	if hasRoutes {
		g.handleRawRouteDiscovery(agent, routesData)
		return
	}

	// Process discovered networks and store in database
	routeCount, _ := msg.Data["route_count"].(float64)
	networkCount, _ := msg.Data["network_count"].(float64)

	logger.Info("Agent %s discovered: %d routes, %d networks",
		agent.ID, int(routeCount), int(networkCount))

	successCount := 0
	skippedCount := 0
	errorCount := 0

	// Process each discovered network
	for _, networkData := range networksData {
		networkMap, ok := networkData.(map[string]interface{})
		if !ok {
			logger.Warning("Invalid network data format")
			errorCount++
			continue
		}

		// Extract network fields
		networkCIDR, _ := networkMap["network_cidr"].(string)
		networkName, _ := networkMap["network_name"].(string)
		networkType, _ := networkMap["network_type"].(string)
		// Default to true if is_active is not explicitly set to false
		isActive := true
		if val, ok := networkMap["is_active"].(bool); ok {
			isActive = val
		}

		if networkCIDR == "" {
			logger.Warning("Network missing CIDR")
			errorCount++
			continue
		}

		// Default values if not provided
		if networkName == "" {
			networkName = networkCIDR
		}
		if networkType == "" {
			networkType = "discovered"
		}

		// Store network in database
		inserted, err := g.storeDiscoveredNetwork(agent.ID, networkCIDR, networkName, networkType, isActive)
		if err != nil {
			logger.Error("Failed to store network %s: %v", networkCIDR, err)
			errorCount++
			continue
		}

		if inserted {
			successCount++
			logger.Debug("Stored new network: %s (%s)", networkName, networkCIDR)
		} else {
			skippedCount++
		}
	}

	logger.Info("Route discovery processed for agent %s: %d new networks, %d existing, %d errors",
		agent.ID, successCount, skippedCount, errorCount)

	// Send success acknowledgment to agent
	g.sendRouteDiscoveryAck(agent, successCount, skippedCount, errorCount)

	// Store route discovery event in audit log
	g.storeRouteDiscoveryEvent(agent.ID, int(routeCount), int(networkCount), successCount, errorCount)
}

// storeDiscoveredNetwork stores discovered network in database
// Returns (inserted=true, nil) if new network was inserted
// Returns (inserted=false, nil) if network already exists
// Returns (false, error) if database error occurred
func (g *Gateway) storeDiscoveredNetwork(agentID string, networkCIDR string, networkName string, networkType string, isActive bool) (bool, error) {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		return false, fmt.Errorf("database not available")
	}

	db := g.connectionPool.GetDB()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Check if network already exists (by CIDR)
	var existingID string
	checkQuery := `SELECT id FROM networks WHERE network_cidr = $1 LIMIT 1`
	err := db.QueryRowContext(ctx, checkQuery, networkCIDR).Scan(&existingID)

	if err == nil {
		// Network already exists - skip insert
		logger.Debug("Network %s already exists with ID %s", networkCIDR, existingID)
		return false, nil
	}

	if err != sql.ErrNoRows {
		// Database error (not "no rows found")
		return false, fmt.Errorf("failed to check existing network: %w", err)
	}

	// Network doesn't exist - insert new record
	// Note: created_by and updated_by are UUID columns - set to NULL for agent-discovered networks
	insertQuery := `
		INSERT INTO networks (
			network_name,
			network_cidr,
			network_type,
			description,
			is_active,
			discovered_by_agent
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	description := fmt.Sprintf("Auto-discovered from agent %s", agentID)

	var newID string
	err = db.QueryRowContext(ctx, insertQuery,
		networkName,
		networkCIDR,
		networkType,
		description,
		isActive,
		agentID,
	).Scan(&newID)

	if err != nil {
		return false, fmt.Errorf("failed to insert network: %w", err)
	}

	logger.Info("Inserted new network: %s (%s) with ID %s", networkName, networkCIDR, newID)
	return true, nil
}

// sendRouteDiscoveryAck sends route discovery acknowledgment to agent
func (g *Gateway) sendRouteDiscoveryAck(agent *AgentConnection, successCount int, skippedCount int, errorCount int) {
	ackMsg := GatewayMessage{
		Type:      "route_discovery_ack",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success":        true,
			"networks_added": successCount,
			"networks_exist": skippedCount,
			"errors":         errorCount,
			"timestamp":      time.Now().Unix(),
		},
	}

	if err := agent.SendMessage(ackMsg); err != nil {
		logger.Error("Failed to send route discovery ack to agent %s: %v", agent.ID, err)
	}
}

// sendRouteDiscoveryError sends route discovery error to agent
func (g *Gateway) sendRouteDiscoveryError(agent *AgentConnection, errorMsg string) {
	errorResponse := GatewayMessage{
		Type:      "route_discovery_error",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"error":     errorMsg,
			"timestamp": time.Now().Unix(),
		},
	}

	if err := agent.SendMessage(errorResponse); err != nil {
		logger.Error("Failed to send route discovery error to agent %s: %v", agent.ID, err)
	}
}

// handleRawRouteDiscovery processes raw route data from agent and stores in database
// This performs a full sync: routes not in the current discovery are removed
func (g *Gateway) handleRawRouteDiscovery(agent *AgentConnection, routesData []interface{}) {
	logger.Info("Processing %d raw routes from agent %s", len(routesData), agent.ID)

	successCount := 0
	errorCount := 0
	discoveredCIDRs := make(map[string]bool)

	// Parse each route and store in database
	for _, routeData := range routesData {
		routeMap, ok := routeData.(map[string]interface{})
		if !ok {
			logger.Warning("Invalid route data format")
			errorCount++
			continue
		}

		// Extract route fields
		destinationCIDR, _ := routeMap["destination_cidr"].(string)
		gateway, _ := routeMap["gateway"].(string)
		interfaceName, _ := routeMap["interface_name"].(string)
		metric, _ := routeMap["metric"].(float64)
		routingTableID, _ := routeMap["routing_table_id"].(float64)

		if destinationCIDR == "" {
			logger.Warning("Route missing destination_cidr")
			errorCount++
			continue
		}

		// Track discovered CIDRs for cleanup
		discoveredCIDRs[destinationCIDR] = true

		// Store route in database
		err := g.storeAgentRoute(agent.ID, destinationCIDR, gateway, interfaceName, int(metric), int(routingTableID))
		if err != nil {
			logger.Error("Failed to store route %s: %v", destinationCIDR, err)
			errorCount++
			continue
		}

		successCount++
		logger.Debug("Stored route: %s via %s (agent: %s)", destinationCIDR, gateway, agent.ID)
	}

	// Remove stale routes that no longer exist in kernel
	removedCount := g.removeStaleAgentRoutes(agent.ID, discoveredCIDRs)

	logger.Info("Route discovery completed for agent %s: %d routes stored, %d removed, %d errors",
		agent.ID, successCount, removedCount, errorCount)

	// Send acknowledgment
	g.sendRawRouteDiscoveryAck(agent, successCount, errorCount)

	// Log event
	g.storeRouteDiscoveryEvent(agent.ID, len(routesData), 0, successCount, errorCount)
}

// removeStaleAgentRoutes removes routes from DB that are no longer in kernel
func (g *Gateway) removeStaleAgentRoutes(agentID string, currentCIDRs map[string]bool) int {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		return 0
	}

	db := g.connectionPool.GetDB()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get all routes for this agent from DB
	query := `SELECT destination_cidr FROM routing_agent_routes WHERE agent_id = $1`
	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		logger.Error("Failed to query agent routes for cleanup: %v", err)
		return 0
	}
	defer rows.Close()

	// Find routes to delete (in DB but not in current discovery)
	var staleCIDRs []string
	for rows.Next() {
		var cidr string
		if err := rows.Scan(&cidr); err != nil {
			continue
		}
		if !currentCIDRs[cidr] {
			staleCIDRs = append(staleCIDRs, cidr)
		}
	}

	if len(staleCIDRs) == 0 {
		return 0
	}

	// Delete stale routes
	deleteQuery := `DELETE FROM routing_agent_routes WHERE agent_id = $1 AND destination_cidr = $2`
	removedCount := 0
	for _, cidr := range staleCIDRs {
		_, err := db.ExecContext(ctx, deleteQuery, agentID, cidr)
		if err != nil {
			logger.Warning("Failed to delete stale route %s: %v", cidr, err)
			continue
		}
		removedCount++
		logger.Debug("Removed stale route: %s (agent: %s)", cidr, agentID)
	}

	logger.Info("Cleaned up %d stale routes for agent %s", removedCount, agentID)
	return removedCount
}

// storeAgentRoute stores a discovered route in the routing_agent_routes table
func (g *Gateway) storeAgentRoute(agentID string, destinationCIDR string, gateway string, interfaceName string, metric int, routingTableID int) error {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		return fmt.Errorf("database not available")
	}

	db := g.connectionPool.GetDB()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Upsert route: update if exists (by agent_id + destination_cidr), insert if new
	query := `
		INSERT INTO routing_agent_routes (
			agent_id,
			destination_cidr,
			gateway,
			interface_name,
			metric,
			routing_table_id,
			is_manageable,
			last_seen,
			discovered_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		ON CONFLICT (agent_id, destination_cidr, routing_table_id)
		DO UPDATE SET
			gateway = EXCLUDED.gateway,
			interface_name = EXCLUDED.interface_name,
			metric = EXCLUDED.metric,
			last_seen = NOW()
	`

	// Determine if route is manageable (not default route, not localhost, has gateway)
	isManageable := destinationCIDR != "0.0.0.0/0" &&
		destinationCIDR != "default" &&
		destinationCIDR != "127.0.0.0/8" &&
		gateway != ""

	_, err := db.ExecContext(ctx, query,
		agentID,
		destinationCIDR,
		gateway,
		interfaceName,
		metric,
		routingTableID,
		isManageable,
	)

	return err
}

// sendRawRouteDiscoveryAck sends acknowledgment for raw route discovery
func (g *Gateway) sendRawRouteDiscoveryAck(agent *AgentConnection, successCount int, errorCount int) {
	ackMsg := GatewayMessage{
		Type:      "route_discovery_ack",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success":       errorCount == 0,
			"routes_stored": successCount,
			"errors":        errorCount,
			"timestamp":     time.Now().Unix(),
		},
	}

	if err := agent.SendMessage(ackMsg); err != nil {
		logger.Error("Failed to send route discovery ack to agent %s: %v", agent.ID, err)
	}
}

// storeRouteDiscoveryEvent stores route discovery event in audit log
func (g *Gateway) storeRouteDiscoveryEvent(agentID string, routeCount int, networkCount int, networksAdded int, errors int) {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		logger.Warning("Cannot store route discovery event - database not available")
		return
	}

	db := g.connectionPool.GetDB()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := `
		INSERT INTO routing_sync_log (
			agent_id,
			sync_timestamp,
			success,
			routes_applied,
			routes_removed,
			error_message
		) VALUES ($1, $2, $3, $4, $5, $6)
	`

	errorMsg := ""
	if errors > 0 {
		errorMsg = fmt.Sprintf("Route discovery: %d errors during network extraction", errors)
	}

	_, err := db.ExecContext(ctx, query,
		agentID,
		time.Now(),
		errors == 0,
		networksAdded,
		0,
		errorMsg,
	)

	if err != nil {
		logger.Error("Failed to store route discovery event for agent %s: %v", agentID, err)
	}
}
