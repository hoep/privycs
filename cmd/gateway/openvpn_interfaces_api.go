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
// OpenVPN Interface API Handlers
// ============================================================================

// HandleGetOpenVPNInterfaces returns all OpenVPN interfaces with optional filtering.
// GET /api/v1/openvpn/interfaces
func (g *Gateway) HandleGetOpenVPNInterfaces(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	status := r.URL.Query().Get("status")
	interfaceType := r.URL.Query().Get("type")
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

	filters := &OpenVPNInterfaceListFilters{
		Limit:  limit,
		Offset: offset,
	}
	if agentID != "" {
		filters.AgentID = &agentID
	}
	if status != "" {
		filters.Status = &status
	}
	if interfaceType != "" {
		filters.InterfaceType = &interfaceType
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	interfaces, total, err := repo.GetAll(r.Context(), filters)
	if err != nil {
		log.Printf("ERROR: Failed to get OpenVPN interfaces: %v", err)
		http.Error(w, "Failed to retrieve interfaces", http.StatusInternalServerError)
		return
	}

	response := make([]OpenVPNInterfaceResponse, 0, len(interfaces))
	for _, iface := range interfaces {
		response = append(response, convertOpenVPNInterfaceToResponse(iface))
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interfaces": response,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleGetOpenVPNInterface returns a single OpenVPN interface by ID.
// GET /api/v1/openvpn/interfaces/{id}
func (g *Gateway) HandleGetOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get OpenVPN interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	clients, _ := clientRepo.GetByInterfaceID(r.Context(), id)

	response := convertOpenVPNInterfaceToResponse(*iface)
	if clients != nil {
		response.Clients = make([]OpenVPNClientResponse, 0, len(clients))
		for _, client := range clients {
			response.Clients = append(response.Clients, convertOpenVPNClientToResponse(client))
		}
	}

	if iface.CAID != nil {
		caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
		ca, _ := caRepo.GetByIDPublic(r.Context(), *iface.CAID)
		if ca != nil {
			response.CA = &OpenVPNCAResponse{
				ID:         ca.ID,
				Name:       ca.Name,
				CommonName: ca.CommonName,
				CreatedAt:  ca.CreatedAt,
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleCreateOpenVPNInterface creates a new OpenVPN interface.
// POST /api/v1/openvpn/interfaces
func (g *Gateway) HandleCreateOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	var req OpenVPNInterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.AgentID == "" || req.InterfaceName == "" {
		http.Error(w, "agent_id and interface_name are required", http.StatusBadRequest)
		return
	}

	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		http.Error(w, "Agent not found or not connected", http.StatusNotFound)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	existing, _ := repo.GetByName(r.Context(), req.AgentID, req.InterfaceName)
	if existing != nil {
		http.Error(w, "Interface with this name already exists", http.StatusConflict)
		return
	}

	// Validate Role+Mode combination before processing
	if req.InterfaceRole != "" && req.InterfaceMode != "" {
		if statusCode, errMsg := validateOpenVPNRoleModeCombination(req); statusCode != 0 {
			log.Printf("ERROR: OpenVPN Role+Mode validation failed: %s", errMsg)
			http.Error(w, errMsg, statusCode)
			return
		}
	}

	// Set defaults
	if req.Protocol == "" {
		req.Protocol = "udp"
	}
	if req.Cipher == "" {
		req.Cipher = "AES-256-GCM"
	}
	if req.InterfaceRole == "" {
		req.InterfaceRole = "server"
	}
	if req.InterfaceMode == "" {
		req.InterfaceMode = "server"
	}

	// Send command to agent to create interface configuration (async - don't wait for response)
	msg := GatewayMessage{
		Type:      "openvpn_create_interface",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": req.InterfaceName,
			"interface_type": req.InterfaceType,
			"interface_role": req.InterfaceRole,
			"interface_mode": req.InterfaceMode,
			"listen_port":    req.ListenPort,
			"protocol":       req.Protocol,
			"server_network": req.ServerNetwork,
			"push_dns":       req.PushDNS,
			"cipher":         req.Cipher,
		},
	}

	// Send command async (don't block HTTP response)
	log.Printf("DEBUG: Sending async openvpn_create_interface command for interface %s", req.InterfaceName)
	go func() {
		log.Printf("DEBUG: Executing SendMessage for interface %s", req.InterfaceName)
		if err := agent.SendMessage(msg); err != nil {
			log.Printf("ERROR: Failed to send create interface command to agent: %v", err)
		} else {
			log.Printf("DEBUG: Successfully sent openvpn_create_interface command for interface %s", req.InterfaceName)
		}
	}()

	// Convert string to *string for ServerNetwork
	var serverNetwork *string
	if req.ServerNetwork != "" {
		serverNetwork = &req.ServerNetwork
	}

	// Convert int to *int for CAID
	var caID *int
	if req.CAID > 0 {
		caID = &req.CAID
	}

	dbReq := &CreateOpenVPNInterfaceRequest{
		AgentID:       req.AgentID,
		InterfaceName: req.InterfaceName,
		InterfaceType: req.InterfaceType,
		InterfaceRole: req.InterfaceRole,
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenPort:    req.ListenPort,
			Protocol:      req.Protocol,
			ServerNetwork: serverNetwork,
			PushDNS:       req.PushDNS,
		},
		OVPNInterfacePKI: OVPNInterfacePKI{
			CAID: caID,
		},
	}

	created, err := repo.Create(r.Context(), dbReq)
	if err != nil {
		log.Printf("ERROR: Failed to create interface: %v", err)
		http.Error(w, "Failed to create interface", http.StatusInternalServerError)
		return
	}

	g.logOpenVPNControlEvent(req.AgentID, req.InterfaceName, "create", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertOpenVPNInterfaceToResponse(*created))
}

// HandleUpdateOpenVPNInterface updates an OpenVPN interface.
// PUT /api/v1/openvpn/interfaces/{id}
func (g *Gateway) HandleUpdateOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	var req OpenVPNInterfaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate Role+Mode combination if both provided
	if req.InterfaceRole != "" && req.InterfaceMode != "" {
		if statusCode, errMsg := validateOpenVPNRoleModeCombination(req); statusCode != 0 {
			log.Printf("ERROR: OpenVPN Role+Mode validation failed: %s", errMsg)
			http.Error(w, errMsg, statusCode)
			return
		}
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	existing, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", id, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Send update command to agent (async)
	agent := g.GetAgentByID(existing.AgentID)
	if agent != nil {
		msg := GatewayMessage{
			Type:      "openvpn_update_interface",
			AgentID:   existing.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name": existing.InterfaceName,
				"interface_type": req.InterfaceType,
				"interface_role": req.InterfaceRole,
				"interface_mode": req.InterfaceMode,
				"listen_port":    req.ListenPort,
				"protocol":       req.Protocol,
			},
		}

		go func() {
			if err := agent.SendMessage(msg); err != nil {
				log.Printf("ERROR: Failed to send update interface command to agent: %v", err)
			}
		}()
	}

	// Build update request
	updateReq := &CreateOpenVPNInterfaceRequest{
		AgentID:       existing.AgentID,       // Can't change agent
		InterfaceName: existing.InterfaceName, // Can't change name
		InterfaceType: req.InterfaceType,
		InterfaceRole: req.InterfaceRole,
		InterfaceMode: req.InterfaceMode,
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenPort: req.ListenPort,
			Protocol:   req.Protocol,
		},
	}

	updated, err := repo.Update(r.Context(), id, updateReq)
	if err != nil {
		log.Printf("ERROR: Failed to update interface: %v", err)
		http.Error(w, "Failed to update interface", http.StatusInternalServerError)
		return
	}

	g.logOpenVPNControlEvent(existing.AgentID, existing.InterfaceName, "update", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertOpenVPNInterfaceToResponse(*updated))
}

// HandleDeleteOpenVPNInterface deletes an OpenVPN interface.
// DELETE /api/v1/openvpn/interfaces/{id}
func (g *Gateway) HandleDeleteOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid interface ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// Send delete command to agent (async)
	agent := g.GetAgentByID(iface.AgentID)
	if agent != nil {
		msg := GatewayMessage{
			Type:      "openvpn_delete_interface",
			AgentID:   iface.AgentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"interface_name": iface.InterfaceName,
			},
		}

		go func() {
			if err := agent.SendMessage(msg); err != nil {
				log.Printf("ERROR: Failed to send delete interface command to agent: %v", err)
			}
		}()
	}

	if err := repo.Delete(r.Context(), id); err != nil {
		log.Printf("ERROR: Failed to delete interface: %v", err)
		http.Error(w, "Failed to delete interface", http.StatusInternalServerError)
		return
	}

	g.logOpenVPNControlEvent(iface.AgentID, iface.InterfaceName, "delete", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface deleted successfully",
	})
}

// ============================================================================
// Helper Functions
// ============================================================================

func convertOpenVPNInterfaceToResponse(iface OpenVPNInterface) OpenVPNInterfaceResponse {
	resp := OpenVPNInterfaceResponse{
		ID:                   iface.ID,
		AgentID:              iface.AgentID,
		InterfaceName:        iface.InterfaceName,
		InterfaceType:        iface.InterfaceType,
		InterfaceRole:        iface.InterfaceRole,
		InterfaceMode:        iface.InterfaceMode,
		ListenAddress:        iface.ListenAddress,
		ListenPort:           iface.ListenPort,
		Protocol:             iface.Protocol,
		DeviceType:           iface.DeviceType,
		Topology:             iface.Topology,
		CAID:                 iface.CAID,
		CRLVerify:            iface.CRLVerify,
		AuthType:             iface.AuthType,
		AuthUserPassOptional: iface.AuthUserPassOptional,
		UsernameAsCommonName: iface.UsernameAsCommonName,
		Cipher:               iface.Cipher,
		AuthDigest:           iface.AuthDigest,
		TLSVersionMin:        iface.TLSVersionMin,
		KeepaliveInterval:    iface.KeepaliveInterval,
		KeepaliveTimeout:     iface.KeepaliveTimeout,
		MaxClients:           iface.MaxClients,
		DuplicateCN:          iface.DuplicateCN,
		ClientToClient:       iface.ClientToClient,
		LogVerbosity:         iface.LogVerbosity,
		StatusInterval:       iface.StatusInterval,
		Status:               iface.Status,
		Autostart:            iface.Autostart,
		SystemdEnabled:       iface.SystemdEnabled,
		ClientCount:          iface.ClientCount,
		CreatedAt:            iface.CreatedAt,
		UpdatedAt:            iface.UpdatedAt,
	}

	if iface.ServerNetwork != nil {
		resp.ServerNetwork = *iface.ServerNetwork
	}
	if iface.ProcessID != nil {
		resp.ProcessID = iface.ProcessID
	}

	return resp
}

func convertOpenVPNClientToResponse(client OpenVPNClient) OpenVPNClientResponse {
	resp := OpenVPNClientResponse{
		ID:                 client.ID,
		InterfaceID:        client.InterfaceID,
		ClientName:         client.ClientName,
		ClientType:         client.ClientType,
		CertificateRevoked: client.CertificateRevoked,
		BytesReceived:      client.BytesReceived,
		BytesSent:          client.BytesSent,
		IsConnected:        client.IsConnected,
		CanDownloadConfig:  !client.CertificateRevoked,
		CreatedAt:          client.CreatedAt,
		UpdatedAt:          client.UpdatedAt,
	}

	if client.UserID != nil {
		resp.UserID = *client.UserID
	}
	if client.AssignedIP != nil {
		resp.AssignedIP = *client.AssignedIP
	}

	return resp
}

func (g *Gateway) logOpenVPNControlEvent(agentID, interfaceName, eventType string, r *http.Request, success bool, errorMsg string) {
	userEmail := ""
	if email := r.Context().Value("user_email"); email != nil {
		userEmail = email.(string)
	}

	eventID := uuid.New().String()

	_, err := g.dbManager.GetDB().Exec(`
		INSERT INTO openvpn_control_events
		(event_id, interface_name, agent_id, event_type, user_email, success, error_message, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, eventID, interfaceName, agentID, eventType, userEmail, success, errorMsg, time.Now())

	if err != nil {
		log.Printf("WARN: Failed to log OpenVPN control event: %v", err)
	}
}

// validateOpenVPNRoleModeCombination validates OpenVPN interface role and mode combination
// Returns HTTP status code and error message if validation fails, (0, "") if valid
func validateOpenVPNRoleModeCombination(req OpenVPNInterfaceCreateRequest) (int, string) {
	// Validate Role and Mode are provided together
	if (req.InterfaceRole == "" && req.InterfaceMode != "") || (req.InterfaceRole != "" && req.InterfaceMode == "") {
		return http.StatusBadRequest, "both interface_role and interface_mode must be provided together, or neither"
	}

	// If neither Role nor Mode provided, use legacy InterfaceType (backward compatibility)
	if req.InterfaceRole == "" && req.InterfaceMode == "" {
		// Legacy validation: ensure InterfaceType is valid
		validTypes := []string{"server", "client", "p2p"}
		isValid := false
		for _, t := range validTypes {
			if req.InterfaceType == t {
				isValid = true
				break
			}
		}
		if !isValid {
			return http.StatusBadRequest, "invalid interface_type: must be server, client, or p2p"
		}
		return 0, ""
	}

	// Validate Role
	validRoles := []string{"server", "client", "routing", "overlay", "overlay_providers", "overlay_clients"}
	isValidRole := false
	for _, role := range validRoles {
		if req.InterfaceRole == role {
			isValidRole = true
			break
		}
	}
	if !isValidRole {
		return http.StatusBadRequest, "invalid interface_role: must be server, client, routing, overlay, overlay_providers, or overlay_clients"
	}

	// Validate Mode
	validModes := []string{"server", "client", "hybrid"}
	isValidMode := false
	for _, mode := range validModes {
		if req.InterfaceMode == mode {
			isValidMode = true
			break
		}
	}
	if !isValidMode {
		return http.StatusBadRequest, "invalid interface_mode: must be server, client, or hybrid"
	}

	// Validate Mode consistency with configuration
	// server mode: must have listen_port, no endpoints
	// client mode: must have endpoints, typically no listen_port
	// hybrid mode: must have both listen_port and endpoints
	if req.InterfaceMode == "server" {
		if req.ListenPort <= 0 {
			return http.StatusBadRequest, "server mode requires a valid listen_port"
		}
	} else if req.InterfaceMode == "client" {
		// Client mode typically doesn't require listen_port for OpenVPN
		// This is different from WireGuard where clients might still listen
	} else if req.InterfaceMode == "hybrid" {
		if req.ListenPort <= 0 {
			return http.StatusBadRequest, "hybrid mode requires a valid listen_port"
		}
	}

	return 0, ""
}
