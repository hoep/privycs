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
	json.NewEncoder(w).Encode(map[string]interface{}{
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
	json.NewEncoder(w).Encode(map[string]interface{}{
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

	// Validate target_type and corresponding fields
	if assignment.TargetType != "agent" && assignment.TargetType != "agent_group" {
		http.Error(w, "target_type must be 'agent' or 'agent_group'", http.StatusBadRequest)
		return
	}

	if assignment.TargetType == "agent" && (assignment.AgentID == nil || *assignment.AgentID == "") {
		http.Error(w, "agent_id is required when target_type is 'agent'", http.StatusBadRequest)
		return
	}

	if assignment.TargetType == "agent_group" && assignment.AgentGroupID == nil {
		http.Error(w, "agent_group_id is required when target_type is 'agent_group'", http.StatusBadRequest)
		return
	}

	// TODO: Extract user ID from JWT for created_by
	// assignment.CreatedBy = &userID

	if err := repo.CreateRouteAssignment(ctx, &assignment); err != nil {
		log.Printf("[RoutingAPI] Failed to create route assignment: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	// Trigger Gateway routing sync if assignment targets gateway
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		if err := gateway.triggerGatewayRoutingSync(); err != nil {
			log.Printf("[RoutingAPI] Failed to trigger gateway routing sync: %v", err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    assignment,
		"message": "Route assignment created successfully",
	})
}

func handleUpdateRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

	var assignment RouteAssignment
	if err := json.NewDecoder(r.Body).Decode(&assignment); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	assignment.ID = id
	// TODO: Extract user ID from JWT for updated_by
	// assignment.UpdatedBy = &userID

	if err := repo.UpdateRouteAssignment(ctx, &assignment); err != nil {
		log.Printf("[RoutingAPI] Failed to update route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to update route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	// Trigger Gateway routing sync if assignment targets gateway
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		if err := gateway.triggerGatewayRoutingSync(); err != nil {
			log.Printf("[RoutingAPI] Failed to trigger gateway routing sync: %v", err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    assignment,
		"message": "Route assignment updated successfully",
	})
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

	// Trigger Gateway routing sync if assignment targets gateway (to add routes back)
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		if err := gateway.applyGatewayRouting("gateway"); err != nil {
			log.Printf("[RoutingAPI] Failed to apply gateway routing: %v", err)
		} else {
			log.Printf("[RoutingAPI] Enabled: re-applied gateway routes")
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Route assignment enabled successfully",
	})
}

func handleDisableRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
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

	// If assignment targets gateway, explicitly delete route from kernel BEFORE disabling in DB
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		// Get expanded route information (destination CIDR)
		routes, err := repo.GetExpandedRoutesForAssignment(ctx, id)
		if err != nil {
			log.Printf("[RoutingAPI] Failed to get routes for assignment %s: %v", id, err)
			// Continue with disable even if we can't get routes
		} else if len(routes) > 0 {
			// Delete route from kernel routing table
			route := routes[0]
			if err := gateway.deleteKernelRoute(route.DestinationCIDR); err != nil {
				log.Printf("[RoutingAPI] Failed to delete kernel route %s: %v", route.DestinationCIDR, err)
				// Continue with database disable even if kernel deletion fails
			} else {
				log.Printf("[RoutingAPI] Disabled: deleted kernel route %s", route.DestinationCIDR)
			}
		}
	}

	if err := repo.DisableRouteAssignment(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to disable route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to disable route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Route assignment disabled successfully",
	})
}

func handleDeleteRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

	// Get assignment to check if it targets gateway before deletion
	assignment, err := repo.GetRouteAssignmentByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to get route assignment: %v", err), http.StatusNotFound)
		return
	}

	// If assignment targets gateway, explicitly delete route from kernel BEFORE deleting from DB
	if assignment.TargetType == "agent" && assignment.AgentID != nil && *assignment.AgentID == "gateway" {
		// Get expanded route information (destination CIDR)
		routes, err := repo.GetExpandedRoutesForAssignment(ctx, id)
		if err != nil {
			log.Printf("[RoutingAPI] Failed to get routes for assignment %s: %v", id, err)
			// Continue with deletion even if we can't get routes
		} else if len(routes) > 0 {
			// Delete route from kernel routing table
			route := routes[0]
			if err := gateway.deleteKernelRoute(route.DestinationCIDR); err != nil {
				log.Printf("[RoutingAPI] Failed to delete kernel route %s: %v", route.DestinationCIDR, err)
				// Continue with database deletion even if kernel deletion fails
			} else {
				log.Printf("[RoutingAPI] Explicitly deleted kernel route: %s", route.DestinationCIDR)
			}
		}
	}

	// Delete assignment from database
	if err := repo.DeleteRouteAssignment(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to delete route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to delete route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Route assignment deleted successfully",
	})
}
