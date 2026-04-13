package main

import (
	"context"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
)

// ============================================================================
// WIREGUARD SYNCHRONIZATION HELPERS
// ============================================================================
// Task 5.5.2: RoutingIntegrationManager API Integration
//
// These functions integrate the RoutingIntegrationManager with the Routing API
// to automatically synchronize Route Assignments with WireGuard Peer AllowedIPs

// syncRouteAssignmentToWireGuard synchronizes a single route assignment with WireGuard peer AllowedIPs
// This is called after creating a route assignment to ensure WireGuard peers have the destination network
// in their AllowedIPs, allowing traffic to flow through the VPN tunnel.
//
// Process:
// 1. Determine target agents (direct agent or agents in agent group)
// 2. Initialize RoutingIntegrationRepository and RoutingIntegrationManager
// 3. Call AddRouteToWireGuardAllowedIPs for each target agent
// 4. Handle errors gracefully (log but don't fail the route creation)
func syncRouteAssignmentToWireGuard(ctx context.Context, gateway *Gateway, assignment RouteAssignment) error {
	// Get target agents
	targetAgents, err := getTargetAgentsForAssignment(ctx, gateway, assignment)
	if err != nil {
		return fmt.Errorf("failed to get target agents: %w", err)
	}

	if len(targetAgents) == 0 {
		logger.Info("[RoutingAPI] No target agents found for assignment %s", assignment.ID)
		return nil
	}

	// Initialize integration components
	integrationRepo := NewRoutingIntegrationRepository(gateway.dbManager.GetDB())
	integrationManager := usecases.NewRoutingIntegrationManager(integrationRepo)

	// Convert domain RouteAssignment to usecases.RouteAssignment
	usecaseAssignment := convertToUsecaseAssignment(assignment)

	// Sync route to WireGuard for each target agent
	var syncErrors []error
	for _, agentID := range targetAgents {
		if err := integrationManager.AddRouteToWireGuardAllowedIPs(ctx, usecaseAssignment, agentID); err != nil {
			logger.Info("[RoutingAPI] Failed to sync route to WireGuard for agent %s: %v", agentID, err)
			syncErrors = append(syncErrors, fmt.Errorf("agent %s: %w", agentID, err))
			continue
		}
		logger.Info("[RoutingAPI] Successfully synced route assignment %s to WireGuard for agent %s", assignment.ID, agentID)
	}

	if len(syncErrors) > 0 {
		return fmt.Errorf("sync failed for %d/%d agents: %v", len(syncErrors), len(targetAgents), syncErrors)
	}

	return nil
}

// removeRouteAssignmentFromWireGuard removes a route assignment from WireGuard peer AllowedIPs
// This is called before deleting or disabling a route assignment to ensure WireGuard peers
// no longer have the destination network in their AllowedIPs.
func removeRouteAssignmentFromWireGuard(ctx context.Context, gateway *Gateway, assignment RouteAssignment) error {
	// Get target agents
	targetAgents, err := getTargetAgentsForAssignment(ctx, gateway, assignment)
	if err != nil {
		return fmt.Errorf("failed to get target agents: %w", err)
	}

	if len(targetAgents) == 0 {
		logger.Info("[RoutingAPI] No target agents found for assignment %s", assignment.ID)
		return nil
	}

	// Initialize integration components
	integrationRepo := NewRoutingIntegrationRepository(gateway.dbManager.GetDB())
	integrationManager := usecases.NewRoutingIntegrationManager(integrationRepo)

	// Convert domain RouteAssignment to usecases.RouteAssignment
	usecaseAssignment := convertToUsecaseAssignment(assignment)

	// Remove route from WireGuard for each target agent
	var syncErrors []error
	for _, agentID := range targetAgents {
		if err := integrationManager.RemoveRouteFromWireGuardAllowedIPs(ctx, usecaseAssignment, agentID); err != nil {
			logger.Info("[RoutingAPI] Failed to remove route from WireGuard for agent %s: %v", agentID, err)
			syncErrors = append(syncErrors, fmt.Errorf("agent %s: %w", agentID, err))
			continue
		}
		logger.Info("[RoutingAPI] Successfully removed route assignment %s from WireGuard for agent %s", assignment.ID, agentID)
	}

	if len(syncErrors) > 0 {
		return fmt.Errorf("removal failed for %d/%d agents: %v", len(syncErrors), len(targetAgents), syncErrors)
	}

	return nil
}

// syncAllRoutesForAgent synchronizes all active route assignments for an agent with WireGuard AllowedIPs
// This is called when an agent connects to ensure WireGuard peers have all assigned routes.
func syncAllRoutesForAgent(ctx context.Context, gateway *Gateway, agentID string) error {
	// Initialize integration components
	integrationRepo := NewRoutingIntegrationRepository(gateway.dbManager.GetDB())
	integrationManager := usecases.NewRoutingIntegrationManager(integrationRepo)

	// Perform full sync for agent
	if err := integrationManager.SyncRoutesWithWireGuardAllowedIPs(ctx, agentID); err != nil {
		return fmt.Errorf("failed to sync routes for agent %s: %w", agentID, err)
	}

	logger.Info("[RoutingAPI] Successfully synced all routes to WireGuard for agent %s", agentID)
	return nil
}

// getTargetAgentsForAssignment determines which agents are affected by a route assignment
// Returns agent IDs based on target_type (direct agent or agents in agent group)
func getTargetAgentsForAssignment(ctx context.Context, gateway *Gateway, assignment RouteAssignment) ([]string, error) {
	if assignment.TargetType == "agent" {
		// Direct agent assignment
		if assignment.AgentID == nil || *assignment.AgentID == "" {
			return nil, fmt.Errorf("agent_id is required for target_type 'agent'")
		}
		return []string{*assignment.AgentID}, nil
	}

	if assignment.TargetType == "agent_group" {
		// Agent group assignment - get all agents in group
		if assignment.AgentGroupID == nil {
			return nil, fmt.Errorf("agent_group_id is required for target_type 'agent_group'")
		}

		query := `
			SELECT agent_id
			FROM agent_group_members
			WHERE agent_group_id = $1 AND is_active = true
			ORDER BY joined_at ASC
		`

		rows, err := gateway.dbManager.GetDB().QueryContext(ctx, query, *assignment.AgentGroupID)
		if err != nil {
			return nil, fmt.Errorf("failed to query agent group members: %w", err)
		}
		defer rows.Close()

		var agentIDs []string
		for rows.Next() {
			var agentID string
			if err := rows.Scan(&agentID); err != nil {
				return nil, fmt.Errorf("failed to scan agent ID: %w", err)
			}
			agentIDs = append(agentIDs, agentID)
		}

		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating agent group members: %w", err)
		}

		return agentIDs, nil
	}

	return nil, fmt.Errorf("unsupported target_type: %s", assignment.TargetType)
}

// convertToUsecaseAssignment converts a domain RouteAssignment to a usecases.RouteAssignment
// This handles the impedance mismatch between gateway domain models and use case models
func convertToUsecaseAssignment(assignment RouteAssignment) usecases.RouteAssignment {
	ua := usecases.RouteAssignment{
		ID:              assignment.ID.String(),
		RouteTemplateID: assignment.RouteTemplateID.String(),
		TargetType:      assignment.TargetType,
		Enabled:         assignment.Enabled,
	}

	// Handle optional fields
	if assignment.AgentID != nil {
		ua.AgentID = *assignment.AgentID
	}

	if assignment.AgentGroupID != nil {
		ua.AgentGroupID = assignment.AgentGroupID.String()
	}

	if assignment.OverrideGateway != nil {
		ua.OverrideGateway = *assignment.OverrideGateway
	}

	if assignment.OverrideInterface != nil {
		ua.OverrideInterface = *assignment.OverrideInterface
	}

	return ua
}

// syncWireGuardAllowedIPsForAgent is a Gateway method that triggers full WireGuard sync for an agent
// This is called when an agent connects to ensure WireGuard AllowedIPs match route assignments
func (g *Gateway) syncWireGuardAllowedIPsForAgent(agentID string) error {
	ctx := context.Background()
	return syncAllRoutesForAgent(ctx, g, agentID)
}
