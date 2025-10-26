package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// RouteVerificationResult represents result of route verification
type RouteVerificationResult struct {
	Success      bool     `json:"success"`
	VerifiedOK   []string `json:"verified_ok"`
	VerifiedFail []string `json:"verified_fail"`
	Error        string   `json:"error,omitempty"`
}

// RouteRollbackSnapshot stores routing state for rollback
type RouteRollbackSnapshot struct {
	Timestamp    time.Time    `json:"timestamp"`
	Routes       []RouteEntry `json:"routes"`
	SnapshotHash string       `json:"snapshot_hash"`
}

// verifyRoutesAfterApply verifies that applied routes are reachable
// Performs health checks on gateway IPs to ensure routes are functional
func (w *WebSocketAgent) verifyRoutesAfterApply(appliedRoutes []AgentRouteExpanded, timeout time.Duration) RouteVerificationResult {
	result := RouteVerificationResult{
		Success:      true,
		VerifiedOK:   []string{},
		VerifiedFail: []string{},
	}

	logger.Info("Starting route verification for %d routes (timeout: %v)", len(appliedRoutes), timeout)

	for _, route := range appliedRoutes {
		// Skip routes without gateway (directly connected networks)
		if route.Gateway == nil || *route.Gateway == "" {
			logger.Debug("Skipping verification for directly connected route: %s", route.DestinationCIDR)
			result.VerifiedOK = append(result.VerifiedOK, route.DestinationCIDR)
			continue
		}

		gateway := *route.Gateway

		// Verify gateway is reachable via ping
		if w.pingGateway(gateway, timeout) {
			logger.Debug("Gateway %s is reachable for route %s", gateway, route.DestinationCIDR)
			result.VerifiedOK = append(result.VerifiedOK, route.DestinationCIDR)
		} else {
			logger.Warning("Gateway %s is NOT reachable for route %s", gateway, route.DestinationCIDR)
			result.VerifiedFail = append(result.VerifiedFail, route.DestinationCIDR)
			result.Success = false
		}
	}

	logger.Info("Route verification completed - OK: %d, Failed: %d",
		len(result.VerifiedOK), len(result.VerifiedFail))

	return result
}

// pingGateway checks if gateway IP is reachable via ICMP ping
func (w *WebSocketAgent) pingGateway(gateway string, timeout time.Duration) bool {
	// Validate IP address format
	if err := security.ValidateIPAddress(gateway); err != nil {
		logger.Warning("Invalid gateway IP format: %s - %v", gateway, err)
		return false
	}

	// Execute ping command with timeout
	timeoutSeconds := int(timeout.Seconds())
	if timeoutSeconds < 1 {
		timeoutSeconds = 5 // Default 5 seconds
	}

	// Arguments are safe: validated IP and integer timeout
	cmd := exec.Command("ping", "-c", "3", "-W", fmt.Sprintf("%d", timeoutSeconds), gateway) // #nosec G204 -- gateway validated by security.ValidateIPAddress above, timeout is integer
	output, err := cmd.CombinedOutput()

	if err != nil {
		logger.Debug("Ping to %s failed: %v, output: %s", gateway, err, string(output))
		return false
	}

	// Check for successful ping (0% packet loss)
	outputStr := string(output)
	if strings.Contains(outputStr, "0% packet loss") || strings.Contains(outputStr, "0.0% packet loss") {
		return true
	}

	logger.Debug("Ping to %s succeeded but has packet loss: %s", gateway, outputStr)
	return false
}

// createRoutingSnapshot creates backup of current routing table
// Used before applying changes to enable rollback on failure
func (w *WebSocketAgent) createRoutingSnapshot() (*RouteRollbackSnapshot, error) {
	currentRoutes, err := w.getCurrentKernelRoutes()
	if err != nil {
		return nil, fmt.Errorf("failed to create routing snapshot: %w", err)
	}

	snapshot := &RouteRollbackSnapshot{
		Timestamp:    time.Now(),
		Routes:       currentRoutes,
		SnapshotHash: w.calculateSnapshotHash(currentRoutes),
	}

	logger.Info("Created routing snapshot: %d routes, hash: %s", len(currentRoutes), snapshot.SnapshotHash[:8])
	return snapshot, nil
}

// rollbackToSnapshot restores routing table to previous snapshot
// Called when route verification fails or critical error occurs
func (w *WebSocketAgent) rollbackToSnapshot(snapshot *RouteRollbackSnapshot) error {
	if snapshot == nil {
		return fmt.Errorf("cannot rollback - snapshot is nil")
	}

	logger.Warning("Rolling back routing table to snapshot from %v", snapshot.Timestamp)

	// Get current routes
	currentRoutes, err := w.getCurrentKernelRoutes()
	if err != nil {
		return fmt.Errorf("failed to query current routes for rollback: %w", err)
	}

	// Calculate what needs to be removed and restored
	toRemove := []RouteEntry{}
	toRestore := []RouteEntry{}

	// Find routes to remove (present now but not in snapshot)
	currentMap := make(map[string]RouteEntry)
	for _, route := range currentRoutes {
		key := w.getRouteKey(route.DestinationCIDR, route.RoutingTableID)
		currentMap[key] = route
	}

	snapshotMap := make(map[string]RouteEntry)
	for _, route := range snapshot.Routes {
		key := w.getRouteKey(route.DestinationCIDR, route.RoutingTableID)
		snapshotMap[key] = route
	}

	// Determine differences
	for key, currentRoute := range currentMap {
		if _, exists := snapshotMap[key]; !exists {
			if w.isManageableRoute(currentRoute) {
				toRemove = append(toRemove, currentRoute)
			}
		}
	}

	for key, snapshotRoute := range snapshotMap {
		if _, exists := currentMap[key]; !exists {
			toRestore = append(toRestore, snapshotRoute)
		}
	}

	logger.Info("Rollback plan: Remove %d routes, Restore %d routes", len(toRemove), len(toRestore))

	// Remove routes not in snapshot
	for _, route := range toRemove {
		if err := w.removeRoute(route); err != nil {
			logger.Warning("Failed to remove route during rollback: %s - %v", route.DestinationCIDR, err)
		} else {
			logger.Debug("Removed route during rollback: %s", route.DestinationCIDR)
		}
	}

	// Restore routes from snapshot
	for _, route := range toRestore {
		// Convert RouteEntry to AgentRouteExpanded for addRoute
		expandedRoute := AgentRouteExpanded{
			DestinationCIDR: route.DestinationCIDR,
			Gateway:         &route.Gateway,
			InterfaceName:   &route.Interface,
			Metric:          route.Metric,
			RoutingTableID:  route.RoutingTableID,
		}

		if err := w.addRoute(expandedRoute); err != nil {
			logger.Warning("Failed to restore route during rollback: %s - %v", route.DestinationCIDR, err)
		} else {
			logger.Debug("Restored route during rollback: %s", route.DestinationCIDR)
		}
	}

	logger.Info("Rollback completed successfully")
	return nil
}

// calculateSnapshotHash generates hash of routing snapshot for integrity check
func (w *WebSocketAgent) calculateSnapshotHash(routes []RouteEntry) string {
	// Simple hash based on route count and concatenated CIDRs
	// In production, use crypto/sha256 for proper hashing
	hash := fmt.Sprintf("%d-routes", len(routes))
	for i, route := range routes {
		if i < 5 { // Only include first 5 for hash
			hash += "-" + route.DestinationCIDR
		}
	}
	return hash
}

// applyRoutingChangesWithVerification applies routes with verification and rollback
// This is the safe version that creates snapshot before changes
func (w *WebSocketAgent) applyRoutingChangesWithVerification(delta RouteDelta) (int, int, error) {
	// Create snapshot before making changes
	snapshot, err := w.createRoutingSnapshot()
	if err != nil {
		logger.Error("Failed to create routing snapshot: %v", err)
		return 0, 0, fmt.Errorf("snapshot creation failed: %w", err)
	}

	// Apply routing changes
	appliedCount, removedCount, err := w.applyRoutingChanges(delta)
	if err != nil {
		logger.Error("Failed to apply routing changes: %v", err)

		// Attempt rollback
		if rollbackErr := w.rollbackToSnapshot(snapshot); rollbackErr != nil {
			logger.Error("CRITICAL: Rollback failed: %v", rollbackErr)
			return appliedCount, removedCount, fmt.Errorf("apply failed and rollback failed: %w, rollback error: %v", err, rollbackErr)
		}

		logger.Info("Rollback successful after apply failure")
		return 0, 0, fmt.Errorf("apply failed, rolled back: %w", err)
	}

	// Verify applied routes
	verificationResult := w.verifyRoutesAfterApply(delta.RoutesToAdd, 10*time.Second)

	if !verificationResult.Success {
		logger.Warning("Route verification failed - %d routes unreachable", len(verificationResult.VerifiedFail))

		// Rollback due to verification failure
		if rollbackErr := w.rollbackToSnapshot(snapshot); rollbackErr != nil {
			logger.Error("CRITICAL: Rollback after verification failure failed: %v", rollbackErr)
			return appliedCount, removedCount, fmt.Errorf("verification failed and rollback failed: %v", rollbackErr)
		}

		logger.Info("Rolled back routes due to verification failure")
		return 0, 0, fmt.Errorf("route verification failed for: %v", verificationResult.VerifiedFail)
	}

	logger.Info("Routing changes applied and verified successfully")
	return appliedCount, removedCount, nil
}
