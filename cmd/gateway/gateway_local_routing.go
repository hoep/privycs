package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// applyGatewayRouting applies routing configuration directly to the gateway/server
// This is called when route assignments target "gateway" instead of a remote agent
func (g *Gateway) applyGatewayRouting(agentID string) error {
	if agentID != "gateway" {
		return fmt.Errorf("invalid target: expected 'gateway', got '%s'", agentID)
	}

	// Check if routing repository is available
	if g.connectionPool == nil {
		return fmt.Errorf("connection pool not initialized")
	}

	// Create routing repository instance
	routingRepo := &RoutingRepository{
		connectionPool: g.connectionPool,
	}

	// Query ASSIGNED routes for gateway from database (agent_routes_expanded view)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	routes, err := routingRepo.GetAssignedRoutesForAgent(ctx, "gateway")
	if err != nil {
		logger.Error("Failed to query assigned routes for gateway: %v", err)
		return fmt.Errorf("failed to query assigned routes: %w", err)
	}

	logger.Info("Applying %d routes to gateway (local server)", len(routes))

	// Get current kernel routing table state
	currentRoutes, err := g.getKernelRoutes()
	if err != nil {
		logger.Warning("Failed to get current kernel routes: %v", err)
		currentRoutes = make(map[string]bool)
	}

	// Track routes to add and remove
	desiredRoutes := make(map[string]RouteSpec)
	appliedCount := 0
	removedCount := 0
	errorCount := 0

	// Build desired route set - convert AgentRouteExpanded to RouteSpec
	for _, route := range routes {
		spec := RouteSpec{
			Destination: route.DestinationCIDR,
			Gateway:     "",
			Interface:   "",
			Metric:      route.Metric,
			Table:       route.RoutingTableID,
		}

		if route.Gateway != nil {
			spec.Gateway = *route.Gateway
		}
		if route.InterfaceName != nil {
			spec.Interface = *route.InterfaceName
		}

		routeKey := g.buildRouteKey(spec)
		desiredRoutes[routeKey] = spec
	}

	// Add new routes (ONLY ADD - never auto-delete)
	for routeKey, route := range desiredRoutes {
		if !currentRoutes[routeKey] {
			if err := g.addKernelRoute(route); err != nil {
				logger.Error("Failed to add route %s: %v", routeKey, err)
				errorCount++
			} else {
				logger.Info("Added route: %s", routeKey)
				appliedCount++
			}
		} else {
			logger.Debug("Route already exists: %s", routeKey)
		}
	}

	// NOTE: We do NOT automatically remove routes!
	// Routes are only removed when explicitly deleted via UI (handleDeleteRouteAssignment)
	// This prevents accidental deletion of WireGuard routes and other system routes
	logger.Debug("Routing sync complete - only added missing routes, no automatic deletions")

	// Store routing sync status
	success := errorCount == 0
	errorMsg := ""
	if errorCount > 0 {
		errorMsg = fmt.Sprintf("%d errors occurred during route sync", errorCount)
	}

	g.storeRoutingSyncStatus("gateway", success, appliedCount, removedCount, errorMsg)

	if success {
		logger.Info("Gateway routing sync completed: %d routes applied, %d routes removed", appliedCount, removedCount)
	} else {
		logger.Error("Gateway routing sync completed with errors: %s", errorMsg)
	}

	return nil
}

// getKernelRoutes retrieves current routes from Linux kernel routing table
func (g *Gateway) getKernelRoutes() (map[string]bool, error) {
	cmd := exec.Command("sudo", "ip", "route", "show")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to execute ip route show: %w (output: %s)", err, string(output))
	}

	routes := make(map[string]bool)
	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Parse route line to extract key information
		// Example: "10.0.0.0/8 via 192.168.1.1 dev eth0"
		parts := strings.Fields(line)
		if len(parts) >= 1 {
			destination := parts[0]
			routes[destination] = true
		}
	}

	return routes, nil
}

// addKernelRoute adds a route to the Linux kernel routing table
func (g *Gateway) addKernelRoute(route RouteSpec) error {
	args := []string{"ip", "route", "add"}

	// Destination
	args = append(args, route.Destination)

	// Gateway
	if route.Gateway != "" {
		args = append(args, "via", route.Gateway)
	}

	// Interface
	if route.Interface != "" {
		args = append(args, "dev", route.Interface)
	}

	// Metric
	if route.Metric > 0 {
		args = append(args, "metric", strconv.Itoa(route.Metric))
	}

	// Routing table
	if route.Table > 0 && route.Table != 254 {
		args = append(args, "table", strconv.Itoa(route.Table))
	}

	logger.Debug("Executing: sudo %s", strings.Join(args, " "))

	cmd := exec.Command("sudo", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore "File exists" errors (route already present)
		if strings.Contains(string(output), "File exists") {
			logger.Debug("Route already exists: %s", route.Destination)
			return nil
		}
		return fmt.Errorf("failed to add route: %w (output: %s)", err, string(output))
	}

	return nil
}

// deleteKernelRoute removes a route from the Linux kernel routing table
func (g *Gateway) deleteKernelRoute(destination string) error {
	// Validate destination CIDR
	if _, _, err := security.ValidateIPOrCIDR(destination); err != nil {
		return fmt.Errorf("invalid destination CIDR: %w", err)
	}

	args := []string{"ip", "route", "del", destination}

	logger.Debug("Executing: sudo %s", strings.Join(args, " "))

	cmd := exec.Command("sudo", args...) // #nosec G204 -- destination validated by security.ValidateIPOrCIDR above
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore "No such process" errors (route doesn't exist)
		if strings.Contains(string(output), "No such process") {
			logger.Debug("Route already removed: %s", destination)
			return nil
		}
		return fmt.Errorf("failed to delete route: %w (output: %s)", err, string(output))
	}

	return nil
}

// buildRouteKey creates a unique key for route comparison
func (g *Gateway) buildRouteKey(route RouteSpec) string {
	key := route.Destination
	if route.Gateway != "" {
		key += " via " + route.Gateway
	}
	if route.Interface != "" {
		key += " dev " + route.Interface
	}
	return key
}

// isPrivycsRoute checks if a route was created by Privycs
// For now, we use a simple heuristic - in future, we could add route comments/labels
func (g *Gateway) isPrivycsRoute(routeKey string) bool {
	// TODO: Implement more sophisticated route tracking
	// Options:
	// 1. Store route metadata in database
	// 2. Use route comments (ip route add ... comment "privycs:route_id")
	// 3. Use specific routing tables (e.g., table 100 for Privycs routes)

	// For now, only remove routes from our managed networks
	// This prevents accidental deletion of system routes
	managedPrefixes := []string{
		"10.",     // RFC1918 Class A
		"172.16.", // RFC1918 Class B
		"172.17.",
		"172.18.",
		"172.19.",
		"172.20.",
		"172.21.",
		"172.22.",
		"172.23.",
		"172.24.",
		"172.25.",
		"172.26.",
		"172.27.",
		"172.28.",
		"172.29.",
		"172.30.",
		"172.31.",
		"192.168.", // RFC1918 Class C
	}

	for _, prefix := range managedPrefixes {
		if strings.HasPrefix(routeKey, prefix) {
			return true
		}
	}

	return false
}

// RouteSpec represents a routing table entry
type RouteSpec struct {
	Destination string
	Gateway     string
	Interface   string
	Metric      int
	Table       int
}

// triggerGatewayRoutingSync manually triggers routing sync for the gateway itself
// This is called from API endpoints when routes targeting "gateway" are modified
func (g *Gateway) triggerGatewayRoutingSync() error {
	logger.Info("Manual routing sync triggered for gateway (local server)")
	go func() {
		if err := g.applyGatewayRouting("gateway"); err != nil {
			logger.Error("Failed to apply gateway routing: %v", err)
		}
	}()
	return nil
}

// watchGatewayRouteChanges starts a background goroutine that monitors for gateway route changes
// This ensures gateway routes stay in sync when modified through the UI
func (g *Gateway) watchGatewayRouteChanges() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Periodic sync check for gateway routes
			if err := g.applyGatewayRouting("gateway"); err != nil {
				logger.Debug("Gateway routing sync check: %v", err)
			}
		case <-g.shutdownCh:
			log.Printf("Gateway route watch stopped")
			return
		}
	}
}
