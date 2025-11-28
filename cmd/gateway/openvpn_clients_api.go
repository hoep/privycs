package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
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
		log.Printf("ERROR: Failed to get OpenVPN clients: %v", err)
		http.Error(w, "Failed to retrieve clients", http.StatusInternalServerError)
		return
	}

	response := make([]OpenVPNClientResponse, 0, len(clients))
	for _, client := range clients {
		response = append(response, convertOpenVPNClientToResponse(client))
	}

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
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get OpenVPN client %d: %v", id, err)
		http.Error(w, "Failed to retrieve client", http.StatusInternalServerError)
		return
	}

	response := convertOpenVPNClientToResponse(*client)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleCreateOpenVPNClient creates a new OpenVPN client.
// POST /api/v1/openvpn/interfaces/{interface_id}/clients
func (g *Gateway) HandleCreateOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["interface_id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	var req OpenVPNClientCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ClientName == "" {
		http.Error(w, "client_name is required", http.StatusBadRequest)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), interfaceID)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", interfaceID, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	existing, _ := clientRepo.GetByName(r.Context(), interfaceID, req.ClientName)
	if existing != nil {
		http.Error(w, "Client with this name already exists", http.StatusConflict)
		return
	}

	clientType := req.ClientType
	if clientType == "" {
		clientType = "user"
	}

	dbReq := &CreateOpenVPNClientRequest{
		InterfaceID: interfaceID,
		ClientName:  req.ClientName,
		ClientType:  clientType,
		OVPNClientCCD: OVPNClientCCD{
			PushRoutes: req.PushRoutes,
			IRoute:     req.IRoutes,
		},
	}

	if req.UserID != "" {
		dbReq.UserID = &req.UserID
	}

	created, err := clientRepo.Create(r.Context(), dbReq)
	if err != nil {
		log.Printf("ERROR: Failed to create client: %v", err)
		http.Error(w, "Failed to create client", http.StatusInternalServerError)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_create_client",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"client_name":    req.ClientName,
			"client_type":    clientType,
		},
	}

	_, _ = g.sendCommandWithTimeout(agent, msg, 30*time.Second)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertOpenVPNClientToResponse(*created))
}

// HandleUpdateOpenVPNClient updates an OpenVPN client.
// PUT /api/v1/openvpn/clients/{id}
func (g *Gateway) HandleUpdateOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	var req OpenVPNClientCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	existing, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get client %d: %v", id, err)
		http.Error(w, "Failed to retrieve client", http.StatusInternalServerError)
		return
	}

	clientType := req.ClientType
	if clientType == "" {
		clientType = existing.ClientType
	}

	dbReq := &CreateOpenVPNClientRequest{
		InterfaceID: existing.InterfaceID,
		ClientName:  existing.ClientName,
		ClientType:  clientType,
		OVPNClientCCD: OVPNClientCCD{
			PushRoutes: req.PushRoutes,
			IRoute:     req.IRoutes,
		},
	}

	if req.UserID != "" {
		dbReq.UserID = &req.UserID
	} else if existing.UserID != nil {
		dbReq.UserID = existing.UserID
	}

	updated, err := repo.Update(r.Context(), id, dbReq)
	if err != nil {
		log.Printf("ERROR: Failed to update client: %v", err)
		http.Error(w, "Failed to update client", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertOpenVPNClientToResponse(*updated))
}

// HandleDeleteOpenVPNClient deletes an OpenVPN client.
// DELETE /api/v1/openvpn/clients/{id}
func (g *Gateway) HandleDeleteOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Failed to retrieve client", http.StatusInternalServerError)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
	if err == nil {
		agent := g.GetAgentByID(iface.AgentID)
		if agent != nil {
			msg := GatewayMessage{
				Type:      "openvpn_delete_client",
				AgentID:   iface.AgentID,
				Timestamp: time.Now(),
				RequestID: uuid.New().String(),
				Data: map[string]interface{}{
					"interface_name": iface.InterfaceName,
					"client_name":    client.ClientName,
				},
			}
			_, _ = g.sendCommandWithTimeout(agent, msg, 30*time.Second)
		}
	}

	if err := repo.Delete(r.Context(), id); err != nil {
		log.Printf("ERROR: Failed to delete client: %v", err)
		http.Error(w, "Failed to delete client", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Client deleted successfully",
	})
}

// HandleDisconnectOpenVPNClient forcefully disconnects an OpenVPN client.
// POST /api/v1/openvpn/clients/{id}/disconnect
func (g *Gateway) HandleDisconnectOpenVPNClient(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get client %d: %v", id, err)
		http.Error(w, "Failed to retrieve client", http.StatusInternalServerError)
		return
	}

	if !client.IsConnected {
		http.Error(w, "Client is not connected", http.StatusBadRequest)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", client.InterfaceID, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_disconnect_client",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"client_name":    client.ClientName,
		},
	}

	_, _ = g.sendCommandWithTimeout(agent, msg, 10*time.Second)

	disconnectStatus := &ConnectionStatusUpdate{
		IsConnected:    false,
		RealAddress:    "",
		VirtualAddress: "",
		BytesReceived:  0,
		BytesSent:      0,
	}

	_ = repo.UpdateConnectionStatusByCommonName(r.Context(), client.InterfaceID, client.ClientName, disconnectStatus)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Client disconnected successfully",
	})
}

// HandleRegenerateOpenVPNClientCert regenerates a client certificate.
// POST /api/v1/openvpn/clients/{id}/regenerate-cert
func (g *Gateway) HandleRegenerateOpenVPNClientCert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get client %d: %v", id, err)
		http.Error(w, "Failed to retrieve client", http.StatusInternalServerError)
		return
	}

	if client.CertificateRevoked {
		http.Error(w, "Cannot regenerate certificate for revoked client", http.StatusBadRequest)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", client.InterfaceID, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_regenerate_cert",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"client_name":    client.ClientName,
		},
	}

	_, _ = g.sendCommandWithTimeout(agent, msg, 30*time.Second)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Certificate regenerated successfully",
	})
}
