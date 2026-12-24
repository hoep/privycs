package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// ROUTE ASSIGNMENT HANDLERS
// ============================================================================
//
// This file implements HTTP handlers for route assignment operations
// Extracted from routing_api_routes_groups.go for file size compliance

// handleListRouteAssignments returns the assignments, and what became of their
// routes on each site.
func handleListRouteAssignments(w http.ResponseWriter, r *http.Request, repo *RoutingRepository, gateway *Gateway) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	enabledOnly := r.URL.Query().Get("enabled") != "false"
	targetType := r.URL.Query().Get("target_type")

	assignments, err := repo.ListRouteAssignments(ctx, enabledOnly, targetType)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to list route assignments: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list route assignments", err)
		return
	}

	routes, err := repo.GetAssignedRoutesForAgent(ctx, "")
	if err != nil {
		logger.Info("[RoutingAPI] Failed to list assigned routes: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list route assignments", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    assignments,
		"count":   len(assignments),
		"routes":  gateway.assignedRouteStatuses(routes),
	})
}

func handleGetRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid route assignment ID", nil)
		return
	}

	assignment, err := repo.GetRouteAssignmentByID(ctx, id)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to get route assignment %s: %v", id, err)
		respondWithError(w, http.StatusNotFound, "Route assignment not found", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    assignment,
	})
}

func handleCreateRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	assignment := RouteAssignment{Enabled: true} // unless the request says otherwise
	if err := json.NewDecoder(r.Body).Decode(&assignment); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	err := normalizeRouteAssignmentInput(&assignment)
	if err == nil {
		err = repo.CreateRouteAssignment(ctx, &assignment)
	}
	if err != nil {
		respondRoutingFailure(w, "create the route assignment", err)
		return
	}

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

func handleUpdateRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	id, err := parseRouteAssignmentID(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid route assignment ID", nil)
		return
	}

	var changes json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&changes); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	// What the request leaves out stays as it is, the overrides above all.
	assignment, err := repo.GetRouteAssignmentByID(ctx, id)
	if err != nil {
		respondRoutingFailure(w, "save the route assignment", err)
		return
	}
	if err := json.Unmarshal(changes, assignment); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	assignment.ID = id
	if err = normalizeRouteAssignmentInput(assignment); err == nil {
		err = repo.UpdateRouteAssignment(ctx, assignment)
	}
	if err != nil {
		respondRoutingFailure(w, "save the route assignment", err)
		return
	}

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

func handleEnableRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	changeRouteAssignment(w, r, "enable", "enabled", repo.EnableRouteAssignment)
}

func handleDisableRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	changeRouteAssignment(w, r, "disable", "disabled", repo.DisableRouteAssignment)
}

func handleDeleteRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	changeRouteAssignment(w, r, "delete", "deleted", repo.DeleteRouteAssignment)
}

func changeRouteAssignment(w http.ResponseWriter, r *http.Request, verb, done string, change func(context.Context, uuid.UUID) error) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	id, err := parseRouteAssignmentID(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid route assignment ID", nil)
		return
	}
	if err := change(ctx, id); err != nil {
		respondRoutingFailure(w, verb+" the route assignment", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Route assignment " + done + " successfully",
	})
}
