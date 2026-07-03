package main

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Clients API Handlers
// ============================================================================

// HandleGetOpenVPNClients returns all OpenVPN clients with optional filtering.
// GET /api/v1/openvpn/clients
func (g *Gateway) HandleGetOpenVPNClients(w http.ResponseWriter, r *http.Request) {
	interfaceIDStr := r.URL.Query().Get("interface_id")
	userID := r.URL.Query().Get("user_id")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100
	offset := 0
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	filters := &OpenVPNClientListFilters{
		Limit:  limit,
		Offset: offset,
	}
	if interfaceIDStr != "" {
		if interfaceID, err := strconv.Atoi(interfaceIDStr); err == nil {
			filters.InterfaceID = &interfaceID
		}
	}
	if userID != "" {
		filters.UserID = &userID
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	clients, total, err := repo.GetAll(r.Context(), filters)
	if err != nil {
		logger.Error("Failed to get OpenVPN clients: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve clients", nil)
		return
	}

	response := make([]OpenVPNClientResponse, 0, len(clients))
	for _, client := range clients {
		response = append(response, convertOpenVPNClientToResponse(client))
	}

	// Enrich with MTU fragmentation warnings for overlay_clients
	g.enrichOpenVPNMtuWarnings(r.Context(), response)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"clients": response,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// HandleGetOpenVPNClient returns a single OpenVPN client by ID.
// GET /api/v1/openvpn/clients/{id}
func (g *Gateway) HandleGetOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get OpenVPN client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	response := convertOpenVPNClientToResponse(*client)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleGetOpenVPNInterfaceClients returns all clients for a given interface.
// GET /api/v1/openvpn/interfaces/{id}/clients
//
// Pre-fix this route had only a POST handler (HandleCreateOpenVPNClient) registered;
// frontend AddExtendedClientModal called GET on the same path to fetch existing
// clients for next-free-IP suggestion, got 404, silently caught, defaulted
// usedIPs to empty, and suggested .2 every time — which then collided with
// already-allocated IPs. Wrapping HandleGetOpenVPNClients with a forced
// interface filter is the minimal fix that fits the existing repo API.
func (g *Gateway) HandleGetOpenVPNInterfaceClients(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	filters := &OpenVPNClientListFilters{
		InterfaceID: &interfaceID,
		Limit:       1000, // single-interface client lists are bounded; high cap to avoid pagination round-trip
	}
	clients, total, err := repo.GetAll(r.Context(), filters)
	if err != nil {
		logger.Error("Failed to get OpenVPN clients for interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve clients", nil)
		return
	}

	response := make([]OpenVPNClientResponse, 0, len(clients))
	for _, client := range clients {
		response = append(response, convertOpenVPNClientToResponse(client))
	}

	g.enrichOpenVPNMtuWarnings(r.Context(), response)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"clients": response,
		"total":   total,
	})
}
