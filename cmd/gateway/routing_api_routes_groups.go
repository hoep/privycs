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
// AGENT GROUP HANDLERS
// ============================================================================

func handleListAgentGroups(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	activeOnly := r.URL.Query().Get("active") != "false"

	groups, err := repo.ListAgentGroups(ctx, activeOnly)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to list agent groups: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list agent groups: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    groups,
		"count":   len(groups),
	})
}

func handleGetAgentGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid agent group ID", http.StatusBadRequest)
		return
	}

	group, err := repo.GetAgentGroupByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get agent group %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Agent group not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    group,
	})
}

func handleCreateAgentGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var group AgentGroup
	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// TODO: Extract user ID from JWT for created_by
	// group.CreatedBy = &userID

	if err := repo.CreateAgentGroup(ctx, &group); err != nil {
		log.Printf("[RoutingAPI] Failed to create agent group: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create agent group: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    group,
		"message": "Agent group created successfully",
	})
}

func handleUpdateAgentGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid agent group ID", http.StatusBadRequest)
		return
	}

	var group AgentGroup
	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	group.ID = id
	// TODO: Extract user ID from JWT for updated_by
	// group.UpdatedBy = &userID

	if err := repo.UpdateAgentGroup(ctx, &group); err != nil {
		log.Printf("[RoutingAPI] Failed to update agent group %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to update agent group: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    group,
		"message": "Agent group updated successfully",
	})
}

func handleDeleteAgentGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid agent group ID", http.StatusBadRequest)
		return
	}

	if err := repo.DeleteAgentGroup(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to delete agent group %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to delete agent group: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Agent group deleted successfully",
	})
}

func handleGetGroupMembers(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid agent group ID", http.StatusBadRequest)
		return
	}

	members, err := repo.GetGroupMembers(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get group members for %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to get group members: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    members,
		"count":   len(members),
	})
}

func handleAddAgentToGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid agent group ID", http.StatusBadRequest)
		return
	}

	var request struct {
		AgentID string `json:"agent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	if request.AgentID == "" {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	// TODO: Extract user ID from JWT for added_by
	// var addedBy *uuid.UUID = &userID

	if err := repo.AddAgentToGroup(ctx, groupID, request.AgentID, nil); err != nil {
		log.Printf("[RoutingAPI] Failed to add agent to group: %v", err)
		http.Error(w, fmt.Sprintf("Failed to add agent to group: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Agent added to group successfully",
	})
}

func handleRemoveAgentFromGroup(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	groupID, err := uuid.Parse(vars["groupId"])
	if err != nil {
		http.Error(w, "Invalid agent group ID", http.StatusBadRequest)
		return
	}

	agentID := vars["agentId"]
	if agentID == "" {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	if err := repo.RemoveAgentFromGroup(ctx, groupID, agentID); err != nil {
		log.Printf("[RoutingAPI] Failed to remove agent from group: %v", err)
		http.Error(w, fmt.Sprintf("Failed to remove agent from group: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Agent removed from group successfully",
	})
}

// ============================================================================
// ROUTE ASSIGNMENT HANDLERS
// ============================================================================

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

func handleCreateRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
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

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    assignment,
		"message": "Route assignment created successfully",
	})
}

func handleUpdateRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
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

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    assignment,
		"message": "Route assignment updated successfully",
	})
}

func handleEnableRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

	if err := repo.EnableRouteAssignment(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to enable route assignment %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to enable route assignment: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Route assignment enabled successfully",
	})
}

func handleDisableRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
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

func handleDeleteRouteAssignment(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route assignment ID", http.StatusBadRequest)
		return
	}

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

// ============================================================================
// AGENT ROUTE QUERY HANDLERS
// ============================================================================

func handleGetAgentRoutes(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agentId"]

	if agentID == "" {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	routes, err := repo.GetRoutesForAgent(ctx, agentID)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get routes for agent %s: %v", agentID, err)
		http.Error(w, fmt.Sprintf("Failed to get agent routes: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"agent_id": agentID,
		"data":     routes,
		"count":    len(routes),
	})
}

// ============================================================================
// STATISTICS HANDLERS
// ============================================================================

func handleGetRoutingStatistics(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	stats, err := repo.GetRoutingStatistics(ctx)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get routing statistics: %v", err)
		http.Error(w, fmt.Sprintf("Failed to get routing statistics: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    stats,
	})
}
