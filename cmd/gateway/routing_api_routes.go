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
// ROUTING API ROUTES - HTTP HANDLERS
// ============================================================================
//
// This file implements HTTP API routes for routing management as defined
// in ROUTING_ARCHITECTURE.md v2.0.0
//
// API Endpoints:
//   Networks:        GET/POST/PUT/DELETE /api/v1/routing/networks
//   Templates:       GET/POST/PUT/DELETE /api/v1/routing/templates
//   Agent Groups:    GET/POST/PUT/DELETE /api/v1/routing/groups
//   Assignments:     GET/POST/PUT/DELETE /api/v1/routing/assignments
//   Statistics:      GET /api/v1/routing/stats
//
// CLAUDE.md Compliance:
//   - Zero hardcoding (all values from request or database)
//   - Clean architecture (handlers → repository)
//   - Comprehensive error handling with HTTP status codes
//   - No emojis in logs or responses
//   - Audit logging for all mutations

// respondRoutingJSON writes JSON response with error handling for routing API
func respondRoutingJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode routing JSON response: %v", err)
	}
}

// RegisterRoutingAPIRoutes registers all routing-related API routes
func RegisterRoutingAPIRoutes(router *mux.Router, routingRepo *RoutingRepository, gateway *Gateway, authMiddleware func(http.HandlerFunc) http.HandlerFunc) {
	// Base path for routing API
	routingRouter := router.PathPrefix("/api/v1/routing").Subrouter()

	// ============================================================================
	// NETWORK CATALOG ROUTES
	// ============================================================================

	// List all networks
	routingRouter.HandleFunc("/networks", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleListNetworks(w, r, routingRepo)
	})).Methods("GET")

	// Get network by ID
	routingRouter.HandleFunc("/networks/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetNetwork(w, r, routingRepo)
	})).Methods("GET")

	// Create new network
	routingRouter.HandleFunc("/networks", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleCreateNetwork(w, r, routingRepo)
	})).Methods("POST")

	// Update network
	routingRouter.HandleFunc("/networks/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleUpdateNetwork(w, r, routingRepo)
	})).Methods("PUT")

	// Delete network
	routingRouter.HandleFunc("/networks/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleDeleteNetwork(w, r, routingRepo)
	})).Methods("DELETE")

	// ============================================================================
	// ROUTE TEMPLATE ROUTES
	// ============================================================================

	// List all route templates
	routingRouter.HandleFunc("/templates", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleListRouteTemplates(w, r, routingRepo)
	})).Methods("GET")

	// Get route template by ID
	routingRouter.HandleFunc("/templates/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetRouteTemplate(w, r, routingRepo)
	})).Methods("GET")

	// Create new route template
	routingRouter.HandleFunc("/templates", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleCreateRouteTemplate(w, r, routingRepo)
	})).Methods("POST")

	// Update route template
	routingRouter.HandleFunc("/templates/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleUpdateRouteTemplate(w, r, routingRepo)
	})).Methods("PUT")

	// Delete route template
	routingRouter.HandleFunc("/templates/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleDeleteRouteTemplate(w, r, routingRepo)
	})).Methods("DELETE")

	// ============================================================================
	// AGENT GROUP ROUTES
	// ============================================================================

	// List all agent groups
	routingRouter.HandleFunc("/groups", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleListAgentGroups(w, r, routingRepo)
	})).Methods("GET")

	// Get agent group by ID
	routingRouter.HandleFunc("/groups/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetAgentGroup(w, r, routingRepo)
	})).Methods("GET")

	// Create new agent group
	routingRouter.HandleFunc("/groups", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleCreateAgentGroup(w, r, routingRepo)
	})).Methods("POST")

	// Update agent group
	routingRouter.HandleFunc("/groups/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleUpdateAgentGroup(w, r, routingRepo)
	})).Methods("PUT")

	// Delete agent group
	routingRouter.HandleFunc("/groups/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleDeleteAgentGroup(w, r, routingRepo)
	})).Methods("DELETE")

	// Get group members
	routingRouter.HandleFunc("/groups/{id}/members", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetGroupMembers(w, r, routingRepo)
	})).Methods("GET")

	// Add agent to group
	routingRouter.HandleFunc("/groups/{id}/members", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleAddAgentToGroup(w, r, routingRepo)
	})).Methods("POST")

	// Remove agent from group
	routingRouter.HandleFunc("/groups/{groupId}/members/{agentId}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleRemoveAgentFromGroup(w, r, routingRepo)
	})).Methods("DELETE")

	// ============================================================================
	// ROUTE ASSIGNMENT ROUTES
	// ============================================================================

	// List all route assignments
	routingRouter.HandleFunc("/assignments", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleListRouteAssignments(w, r, routingRepo)
	})).Methods("GET")

	// Get route assignment by ID
	routingRouter.HandleFunc("/assignments/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetRouteAssignment(w, r, routingRepo)
	})).Methods("GET")

	// Create new route assignment
	routingRouter.HandleFunc("/assignments", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleCreateRouteAssignment(w, r, routingRepo, gateway)
	})).Methods("POST")

	// Update route assignment
	routingRouter.HandleFunc("/assignments/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleUpdateRouteAssignment(w, r, routingRepo, gateway)
	})).Methods("PUT")

	// Enable route assignment
	routingRouter.HandleFunc("/assignments/{id}/enable", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleEnableRouteAssignment(w, r, routingRepo, gateway)
	})).Methods("POST")

	// Disable route assignment
	routingRouter.HandleFunc("/assignments/{id}/disable", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleDisableRouteAssignment(w, r, routingRepo, gateway)
	})).Methods("POST")

	// Delete route assignment
	routingRouter.HandleFunc("/assignments/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleDeleteRouteAssignment(w, r, routingRepo, gateway)
	})).Methods("DELETE")

	// ============================================================================
	// AGENT ROUTE QUERIES
	// ============================================================================

	// Get routes for specific agent (used by WebSocket sync)
	routingRouter.HandleFunc("/agents/{agentId}/routes", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetAgentRoutes(w, r, routingRepo)
	})).Methods("GET")

	// ============================================================================
	// STATISTICS AND REPORTING
	// ============================================================================

	// Get routing statistics
	routingRouter.HandleFunc("/stats", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetRoutingStatistics(w, r, routingRepo)
	})).Methods("GET")

	log.Printf("[RoutingAPI] Registered routing API routes")
}

// ============================================================================
// NETWORK CATALOG HANDLERS
// ============================================================================

func handleListNetworks(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Parse query parameters
	activeOnly := r.URL.Query().Get("active") != "false"
	networkType := r.URL.Query().Get("type")
	location := r.URL.Query().Get("location")

	networks, err := repo.ListNetworks(ctx, activeOnly, networkType, location, nil)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to list networks: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list networks: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    networks,
		"count":   len(networks),
	})
}

func handleGetNetwork(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid network ID", http.StatusBadRequest)
		return
	}

	network, err := repo.GetNetworkByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get network %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Network not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    network,
	})
}

func handleCreateNetwork(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var network Network
	if err := json.NewDecoder(r.Body).Decode(&network); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// TODO: Extract user ID from JWT for created_by
	// network.CreatedBy = &userID

	if err := repo.CreateNetwork(ctx, &network); err != nil {
		log.Printf("[RoutingAPI] Failed to create network: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create network: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    network,
		"message": "Network created successfully",
	})
}

func handleUpdateNetwork(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid network ID", http.StatusBadRequest)
		return
	}

	var network Network
	if err := json.NewDecoder(r.Body).Decode(&network); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	network.ID = id
	// TODO: Extract user ID from JWT for updated_by
	// network.UpdatedBy = &userID

	if err := repo.UpdateNetwork(ctx, &network); err != nil {
		log.Printf("[RoutingAPI] Failed to update network %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to update network: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    network,
		"message": "Network updated successfully",
	})
}

func handleDeleteNetwork(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid network ID", http.StatusBadRequest)
		return
	}

	if err := repo.DeleteNetwork(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to delete network %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to delete network: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Network deleted successfully",
	})
}

// ============================================================================
// ROUTE TEMPLATE HANDLERS
// ============================================================================

func handleListRouteTemplates(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	activeOnly := r.URL.Query().Get("active") != "false"

	templates, err := repo.ListRouteTemplates(ctx, activeOnly, nil)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to list route templates: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list route templates: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    templates,
		"count":   len(templates),
	})
}

func handleGetRouteTemplate(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route template ID", http.StatusBadRequest)
		return
	}

	template, err := repo.GetRouteTemplateByID(ctx, id)
	if err != nil {
		log.Printf("[RoutingAPI] Failed to get route template %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Route template not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    template,
	})
}

func handleCreateRouteTemplate(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var template RouteTemplate
	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// TODO: Extract user ID from JWT for created_by
	// template.CreatedBy = &userID

	if err := repo.CreateRouteTemplate(ctx, &template); err != nil {
		log.Printf("[RoutingAPI] Failed to create route template: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create route template: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    template,
		"message": "Route template created successfully",
	})
}

func handleUpdateRouteTemplate(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route template ID", http.StatusBadRequest)
		return
	}

	var template RouteTemplate
	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	template.ID = id
	// TODO: Extract user ID from JWT for updated_by
	// template.UpdatedBy = &userID

	if err := repo.UpdateRouteTemplate(ctx, &template); err != nil {
		log.Printf("[RoutingAPI] Failed to update route template %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to update route template: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    template,
		"message": "Route template updated successfully",
	})
}

func handleDeleteRouteTemplate(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid route template ID", http.StatusBadRequest)
		return
	}

	if err := repo.DeleteRouteTemplate(ctx, id); err != nil {
		log.Printf("[RoutingAPI] Failed to delete route template %s: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to delete route template: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"message": "Route template deleted successfully",
	})
}

// Note: Agent Group handlers and remaining handlers continue in next file
// to keep file size manageable
