package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// ROUTE ASSIGNMENT HANDLERS
// ============================================================================
//
// This file implements HTTP handlers for route assignment operations
// Extracted from routing_api_routes_groups.go for file size compliance

func handleListRouteAssignments(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	enabledOnly := r.URL.Query().Get("enabled") != "false"
	targetType := r.URL.Query().Get("target_type")

	assignments, err := repo.ListRouteAssignments(ctx, enabledOnly, targetType)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to list route assignments: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list route assignments: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    assignments,
		"count":   len(assignments),
	})
}

func handleGetRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

	assignment, err := repo.GetRouteAssignmentByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Route assignment not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    assignment,
	})
}

func handleCreateRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var assignment RouteAssignment
	if err := json.NewDecoder(r.Body).Decode(&assignment); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	if err := validateRouteAssignmentInput(&assignment); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := repo.CreateRouteAssignment(ctx, &assignment); err != nil {
		log.Printf("[RoutingAPI] Failed to create route assignment: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	performPostCreateActions(ctx, gateway, assignment)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    assignment,
		"message": "Route assignment created successfully",
	})
}

func validateRouteAssignmentInput(assignment *RouteAssignment) error {
	if assignment.TargetType != "agent" && assignment.TargetType != "agent_group" {
		return fmt.Errorf("target_type must be 'agent' or 'agent_group'")
	}
	if assignment.TargetType == "agent" && (assignment.AgentID == nil || *assignment.AgentID == "") {
		return fmt.Errorf("agent_id is required when target_type is 'agent'")
	}
	if assignment.TargetType == "agent_group" && assignment.AgentGroupID == nil {
		return fmt.Errorf("agent_group_id is required when target_type is 'agent_group'")
	}
	return nil
}

func performPostCreateActions(ctx context.Context, gateway *Gateway, assignment RouteAssignment) {
	if err := syncRouteAssignmentToWireGuard(ctx, gateway, assignment); err != nil {
		log.Printf("[RoutingAPI] WARNING: Failed to sync route to WireGuard AllowedIPs: %v", err)
	}
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		if err := gateway.triggerGatewayRoutingSync(); err != nil {
			log.Printf("[RoutingAPI] Failed to trigger gateway routing sync: %v", err)
		}
	}
}

func handleUpdateRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	id, err := parseRouteAssignmentID(r)
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

	oldAssignment, err := repo.GetRouteAssignmentByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get old route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Route assignment not found: %v", err), http.StatusNotFound)
		return
	}

	var assignment RouteAssignment
	if err := json.NewDecoder(r.Body).Decode(&assignment); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	assignment.ID = id
	if err := repo.UpdateRouteAssignment(ctx, &assignment); err != nil {
		log.Printf("[RoutingAPI] Failed to update route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to update route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	performPostUpdateActions(ctx, gateway, oldAssignment, &assignment)

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    assignment,
		"message": "Route assignment updated successfully",
	})
}

func parseRouteAssignmentID(r *http.Request) (uuid.UUID, error) {
	vars := mux.Vars(r)
	return uuid.Parse(vars["id"])
}

func performPostUpdateActions(ctx context.Context, gateway *Gateway, oldAssignment *RouteAssignment, newAssignment *RouteAssignment) {
	if shouldResyncWireGuard(oldAssignment, newAssignment) {
		if err := removeRouteAssignmentFromWireGuard(ctx, gateway, *oldAssignment); err != nil {
			log.Printf("[RoutingAPI] WARNING: Failed to remove old route from WireGuard: %v", err)
		}
		if err := syncRouteAssignmentToWireGuard(ctx, gateway, *newAssignment); err != nil {
			log.Printf("[RoutingAPI] WARNING: Failed to sync new route to WireGuard: %v", err)
		}
	}
	if newAssignment.TargetType == "agent" && newAssignment.AgentID != nil && *newAssignment.AgentID == "gateway" {
		if err := gateway.triggerGatewayRoutingSync(); err != nil {
			log.Printf("[RoutingAPI] Failed to trigger gateway routing sync: %v", err)
		}
	}
}

func shouldResyncWireGuard(old, new *RouteAssignment) bool {
	return old.RouteTemplateID != new.RouteTemplateID ||
		old.OverrideGateway != new.OverrideGateway ||
		old.OverrideInterface != new.OverrideInterface
}

func handleEnableRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

	// Get assignment to check if it targets gateway
	assignment, err := repo.GetRouteAssignmentByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to get route assignment: %v", err), http.StatusNotFound)
		return
	}

	if err := repo.EnableRouteAssignment(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to enable route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to enable route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	// NEW: Sync route with WireGuard AllowedIPs when enabling (Task 5.5.2)
	assignment.Enabled = true // Update local copy to reflect enabled state
	if err := syncRouteAssignmentToWireGuard(ctx, gateway, *assignment); err != nil {
		log.Printf("[RoutingAPI] WARNING: Failed to sync enabled route to WireGuard AllowedIPs: %v", err)
		// Don't fail the request - route is enabled, WireGuard sync can be retried
	}

	// Trigger Gateway routing sync if assignment targets gateway (to add routes back)
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		if err := gateway.applyGatewayRouting("gateway"); err != nil {
			log.Printf("[RoutingAPI] Failed to apply gateway routing: %v", err)
		} else {
			log.Printf("[RoutingAPI] Enabled: re-applied gateway routes")
		}
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Route assignment enabled successfully",
	})
}

func handleDisableRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	id, err := parseRouteAssignmentID(r)
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

	assignment, err := repo.GetRouteAssignmentByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to get route assignment: %v", err), http.StatusNotFound)
		return
	}

	performPreDisableActions(ctx, gateway, repo, assignment, id)

	if err := repo.DisableRouteAssignment(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to disable route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to disable route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Route assignment disabled successfully",
	})
}

func performPreDisableActions(ctx context.Context, gateway *Gateway, repo *RoutingRepository, assignment *RouteAssignment, id uuid.UUID) {
	if err := removeRouteAssignmentFromWireGuard(ctx, gateway, *assignment); err != nil {
		log.Printf("[RoutingAPI] WARNING: Failed to remove route from WireGuard AllowedIPs: %v", err)
	}
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		deleteGatewayKernelRoute(ctx, gateway, repo, id)
	}
}

func deleteGatewayKernelRoute(ctx context.Context, gateway *Gateway, repo *RoutingRepository, id uuid.UUID) {
	routes, err := repo.GetExpandedRoutesForAssignment(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get routes for assignment %s: %v", id, err)
		return
	}
	if len(routes) > 0 {
		route := routes[0]
		if err := gateway.deleteKernelRoute(route.DestinationCIDR); err != nil {
			log.Printf("[RoutingAPI] Failed to delete kernel route %s: %v", route.DestinationCIDR, err)
		} else {
			log.Printf("[RoutingAPI] Disabled: deleted kernel route %s", route.DestinationCIDR)
		}
	}
}

func handleDeleteRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	id, err := parseRouteAssignmentID(r)
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

	assignment, err := repo.GetRouteAssignmentByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to get route assignment: %v", err), http.StatusNotFound)
		return
	}

	performPreDeleteActions(ctx, gateway, repo, assignment, id)

	if err := repo.DeleteRouteAssignment(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to delete route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to delete route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Route assignment deleted successfully",
	})
}

func performPreDeleteActions(ctx context.Context, gateway *Gateway, repo *RoutingRepository, assignment *RouteAssignment, id uuid.UUID) {
	if err := removeRouteAssignmentFromWireGuard(ctx, gateway, *assignment); err != nil {
		log.Printf("[RoutingAPI] WARNING: Failed to remove route from WireGuard AllowedIPs: %v", err)
	}
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		deleteGatewayKernelRouteExplicitly(ctx, gateway, repo, id)
	}
}

func deleteGatewayKernelRouteExplicitly(ctx context.Context, gateway *Gateway, repo *RoutingRepository, id uuid.UUID) {
	routes, err := repo.GetExpandedRoutesForAssignment(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get routes for assignment %s: %v", id, err)
		return
	}
	if len(routes) > 0 {
		route := routes[0]
		if err := gateway.deleteKernelRoute(route.DestinationCIDR); err != nil {
			log.Printf("[RoutingAPI] Failed to delete kernel route %s: %v", route.DestinationCIDR, err)
		} else {
			log.Printf("[RoutingAPI] Explicitly deleted kernel route: %s", route.DestinationCIDR)
		}
	}
}
