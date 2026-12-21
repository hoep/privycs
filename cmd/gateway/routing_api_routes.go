package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"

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
		logger.Error("Failed to encode routing JSON response: %v", err)
	}
}

// networkStatusWriter records the status a network handler answered with.
type networkStatusWriter struct {
	http.ResponseWriter
	status int
}

func (w *networkStatusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// resyncAfterNetworkChange pushes the access rules after a successful network
// update or delete.
func resyncAfterNetworkChange(gateway *Gateway, status int) {
	if gateway == nil || status >= 300 || testing.Testing() {
		return
	}
	gateway.resyncUserAccess()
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

	// Update network. A changed CIDR or a deactivated network changes the
	// access rules, so they are pushed again; before, the agents kept ACCEPT
	// rules for the old CIDR until an unrelated sync.
	routingRouter.HandleFunc("/networks/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		sw := &networkStatusWriter{ResponseWriter: w, status: http.StatusOK}
		handleUpdateNetwork(sw, r, routingRepo)
		resyncAfterNetworkChange(gateway, sw.status)
	})).Methods("PUT")

	// Delete network (same reason)
	routingRouter.HandleFunc("/networks/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		sw := &networkStatusWriter{ResponseWriter: w, status: http.StatusOK}
		handleDeleteNetwork(sw, r, routingRepo)
		resyncAfterNetworkChange(gateway, sw.status)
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

	// ============================================================================
	// AGENT IP RULES ROUTES (v0.9.0.12) -- per-agent Linux ip rule (Policy Routing)
	// Reuses the routing repo's connection pool so we don't fan out repository
	// construction across main.go. Mounted under the same /api/v1/routing subrouter
	// so auth + logging are inherited.
	// ============================================================================
	if ipRulesRepo, err := NewAgentIPRulesRepository(routingRepo.connectionPool); err != nil {
		logger.Error("[RoutingAPI] Failed to init AgentIPRulesRepository: %v", err)
	} else {
		RegisterAgentIPRulesAPIRoutes(routingRouter, ipRulesRepo, gateway, authMiddleware)
	}

	// ============================================================================
	// AGENT PORT FORWARDS ROUTES -- per-agent inbound port-forwarding (ingress).
	// Reuses the routing repo's connection pool, mounted under the same
	// /api/v1/routing subrouter so auth + logging are inherited.
	// ============================================================================
	if portForwardsRepo, err := NewAgentPortForwardsRepository(routingRepo.connectionPool); err != nil {
		logger.Error("[RoutingAPI] Failed to init AgentPortForwardsRepository: %v", err)
	} else {
		RegisterAgentPortForwardsAPIRoutes(routingRouter, portForwardsRepo, gateway, authMiddleware)
	}

	logger.Info("[RoutingAPI] Registered routing API routes")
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
		logger.Info("[RoutingAPI] Failed to list networks: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list networks", err)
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
		respondWithError(w, http.StatusBadRequest, "Invalid network ID", nil)
		return
	}

	network, err := repo.GetNetworkByID(ctx, id)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to get network %s: %v", id, err)
		respondWithError(w, http.StatusNotFound, "Network not found", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    network,
	})
}

// normalizeNetworkVlan coalesces a VLAN id of 0 to NULL. A subnet without a
// VLAN tag is represented as NULL in the DB (the CHECK constraint requires
// 1-4094); clients that send 0 for "untagged" must not trip that constraint.
func normalizeNetworkVlan(network *Network) {
	if network.VlanID != nil && *network.VlanID == 0 {
		network.VlanID = nil
	}
}

func handleCreateNetwork(w http.ResponseWriter, r *http.Request, repo *RoutingRepository) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var network Network
	if err := json.NewDecoder(r.Body).Decode(&network); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Treat VLAN 0 as "no VLAN tag" - the DB CHECK constraint requires 1-4094,
	// so coalesce a stray 0 to NULL rather than failing the insert.
	normalizeNetworkVlan(&network)

	// TODO: Extract user ID from JWT for created_by
	// network.CreatedBy = &userID

	if err := repo.CreateNetwork(ctx, &network); err != nil {
		logger.Info("[RoutingAPI] Failed to create network: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create network", err)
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
		respondWithError(w, http.StatusBadRequest, "Invalid network ID", nil)
		return
	}

	var network Network
	if err := json.NewDecoder(r.Body).Decode(&network); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	network.ID = id
	// Treat VLAN 0 as "no VLAN tag" so an existing tag can be cleared on update.
	normalizeNetworkVlan(&network)
	// TODO: Extract user ID from JWT for updated_by
	// network.UpdatedBy = &userID

	if err := repo.UpdateNetwork(ctx, &network); err != nil {
		logger.Info("[RoutingAPI] Failed to update network %s: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update network", err)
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
		respondWithError(w, http.StatusBadRequest, "Invalid network ID", nil)
		return
	}

	if err := repo.DeleteNetwork(ctx, id); err != nil {
		logger.Info("[RoutingAPI] Failed to delete network %s: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete network", err)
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
		logger.Info("[RoutingAPI] Failed to list route templates: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list route templates", err)
		return
	}

	// v0.9.0.11: hydrate the multi-network junction for each template so
	// the table can render the network-list cell without N extra fetches.
	// Best-effort: if junction lookup fails for one template, leave its
	// NetworkIDs empty and continue (the table-cell renderer treats empty
	// as "legacy single-network or custom CIDR").
	for i := range templates {
		if nids, nerr := repo.GetTemplateNetworkIDs(ctx, templates[i].ID); nerr == nil {
			templates[i].NetworkIDs = nids
		}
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
		respondWithError(w, http.StatusBadRequest, "Invalid route template ID", nil)
		return
	}

	template, err := repo.GetRouteTemplateByID(ctx, id)
	if err != nil {
		logger.Info("[RoutingAPI] Failed to get route template %s: %v", id, err)
		respondWithError(w, http.StatusNotFound, "Route template not found", err)
		return
	}

	// v0.9.0.11: hydrate the multi-network junction so the frontend's
	// pre-fill in Edit mode reflects the current associations.
	if nids, nerr := repo.GetTemplateNetworkIDs(ctx, id); nerr == nil {
		template.NetworkIDs = nids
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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// v0.9.0.11: when network_ids is non-empty, the multi-network junction
	// is authoritative -- null out the legacy single destination_network_id
	// so the agent_routes_expanded view's Path A fires (junction fan-out).
	if len(template.NetworkIDs) > 0 {
		template.DestinationNetworkID = nil
	}

	// TODO: Extract user ID from JWT for created_by

	if err := repo.CreateRouteTemplate(ctx, &template); err != nil {
		logger.Info("[RoutingAPI] Failed to create route template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create route template", err)
		return
	}

	// Persist the junction rows after the parent row exists.
	if len(template.NetworkIDs) > 0 {
		if err := repo.SetTemplateNetworkIDs(ctx, template.ID, template.NetworkIDs); err != nil {
			logger.Info("[RoutingAPI] Template %s created but failed to save network_ids: %v", template.ID, err)
			respondWithError(w, http.StatusInternalServerError, "Template created but multi-network association failed", err)
			return
		}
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
		respondWithError(w, http.StatusBadRequest, "Invalid route template ID", nil)
		return
	}

	var template RouteTemplate
	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	template.ID = id
	// v0.9.0.11: same multi-network precedence as Create -- junction wins,
	// legacy destination_network_id is nulled.
	if len(template.NetworkIDs) > 0 {
		template.DestinationNetworkID = nil
	}
	// TODO: Extract user ID from JWT for updated_by

	if err := repo.UpdateRouteTemplate(ctx, &template); err != nil {
		logger.Info("[RoutingAPI] Failed to update route template %s: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update route template", err)
		return
	}

	// Always write the junction on Update -- empty list clears, non-empty
	// replaces. This is the canonical sync point: whatever the form sent
	// becomes the new association set.
	if err := repo.SetTemplateNetworkIDs(ctx, id, template.NetworkIDs); err != nil {
		logger.Info("[RoutingAPI] Template %s updated but failed to sync network_ids: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Template updated but multi-network sync failed", err)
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
		respondWithError(w, http.StatusBadRequest, "Invalid route template ID", nil)
		return
	}

	if err := repo.DeleteRouteTemplate(ctx, id); err != nil {
		logger.Info("[RoutingAPI] Failed to delete route template %s: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete route template", err)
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
