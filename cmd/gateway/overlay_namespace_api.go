package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayNamespaceAPIHandler handles namespace-related API endpoints
type OverlayNamespaceAPIHandler struct {
	getDB   func() *sql.DB
	gateway *Gateway
	manager *OverlayNamespaceManager
}

// NewOverlayNamespaceAPIHandler creates a new namespace API handler
func NewOverlayNamespaceAPIHandler(getDB func() *sql.DB, gateway *Gateway) *OverlayNamespaceAPIHandler {
	return &OverlayNamespaceAPIHandler{
		getDB:   getDB,
		gateway: gateway,
		manager: NewOverlayNamespaceManager(getDB, gateway),
	}
}

// ActivatePeerRequest represents peer activation request
type ActivatePeerRequest struct {
	PeerID      int  `json:"peer_id"`
	InterfaceID int  `json:"interface_id"`
	Autostart   bool `json:"autostart"` // Enable autostart on agent boot
}

// ActivatePeerResponse represents peer activation response
type ActivatePeerResponse struct {
	Success      bool   `json:"success"`
	PeerID       int    `json:"peer_id"`
	PeerName     string `json:"peer_name,omitempty"`
	Namespace    string `json:"namespace"`
	ConfigHash   string `json:"config_hash,omitempty"`
	Autostart    bool   `json:"autostart"`
	Message      string `json:"message"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// DeactivatePeerRequest represents peer deactivation request
type DeactivatePeerRequest struct {
	PeerID          int  `json:"peer_id"`
	RemoveAutostart bool `json:"remove_autostart"` // Remove from autostart list
}

// DeactivatePeerResponse represents peer deactivation response
type DeactivatePeerResponse struct {
	Success      bool   `json:"success"`
	PeerID       int    `json:"peer_id"`
	Message      string `json:"message"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// SyncRequest represents agent sync request
type SyncRequest struct {
	AgentID    string              `json:"agent_id"`
	Namespaces []NamespaceSyncInfo `json:"namespaces"`
	UpdatedAt  string              `json:"updated_at"`
}

// NamespaceSyncInfo represents namespace sync information from agent
type NamespaceSyncInfo struct {
	PeerName    string `json:"peer_name"`
	PeerID      int    `json:"peer_id"`
	InterfaceID int    `json:"interface_id"`
	Autostart   bool   `json:"autostart"`
	ConfigHash  string `json:"config_hash"`
	Status      string `json:"status"`
	NamespaceUp bool   `json:"namespace_up"`
	WireguardUp bool   `json:"wireguard_up"`
}

// ListNamespacesResponse represents namespace list response
type ListNamespacesResponse struct {
	Namespaces []NamespaceInfo `json:"namespaces"`
	Total      int             `json:"total"`
}

// NamespaceInfo represents namespace information
type NamespaceInfo struct {
	PeerID      int    `json:"peer_id"`
	Namespace   string `json:"namespace"`
	CountryCode string `json:"country_code"`
	Endpoint    string `json:"endpoint"`
	InterfaceID int    `json:"interface_id"`
	IsActive    bool   `json:"is_active"`
	Status      string `json:"status"`
}

// HandleActivatePeer activates a peer in its namespace
// POST /api/v1/overlay/peers/activate
func (h *OverlayNamespaceAPIHandler) HandleActivatePeer(w http.ResponseWriter, r *http.Request) {
	var req ActivatePeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate
	if req.PeerID <= 0 || req.InterfaceID <= 0 {
		respondWithError(w, http.StatusBadRequest, "peer_id and interface_id are required", nil)
		return
	}

	// Get peer namespace
	var namespace string
	err := h.getDB().QueryRowContext(r.Context(), `
		SELECT network_namespace
		FROM wireguard_peers
		WHERE id = $1 AND interface_id = $2
	`, req.PeerID, req.InterfaceID).Scan(&namespace)

	if err != nil {
		logger.Error("Failed to get peer namespace: %v", err)
		response := ActivatePeerResponse{
			Success:      false,
			PeerID:       req.PeerID,
			ErrorMessage: fmt.Sprintf("Peer not found: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(response)
		return
	}

	// Activate peer namespace
	err = h.manager.ActivatePeerNamespace(r.Context(), req.PeerID, req.InterfaceID)
	if err != nil {
		logger.Error("Failed to activate peer namespace: %v", err)
		response := ActivatePeerResponse{
			Success:      false,
			PeerID:       req.PeerID,
			Namespace:    namespace,
			ErrorMessage: fmt.Sprintf("Activation failed: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(response)
		return
	}

	// Success
	response := ActivatePeerResponse{
		Success:   true,
		PeerID:    req.PeerID,
		Namespace: namespace,
		Message:   fmt.Sprintf("Peer %d activated successfully in namespace %s", req.PeerID, namespace),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// HandleDeactivatePeer deactivates a peer and removes its namespace
// POST /api/v1/overlay/peers/deactivate
func (h *OverlayNamespaceAPIHandler) HandleDeactivatePeer(w http.ResponseWriter, r *http.Request) {
	var req DeactivatePeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.PeerID <= 0 {
		respondWithError(w, http.StatusBadRequest, "peer_id is required", nil)
		return
	}

	// Get peer interface_id for deactivation
	var interfaceID int
	err := h.getDB().QueryRowContext(r.Context(), `
		SELECT interface_id
		FROM wireguard_peers
		WHERE id = $1
	`, req.PeerID).Scan(&interfaceID)

	if err != nil {
		logger.Error("Failed to get peer interface: %v", err)
		response := DeactivatePeerResponse{
			Success:      false,
			PeerID:       req.PeerID,
			ErrorMessage: fmt.Sprintf("Peer not found: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(response)
		return
	}

	// Deactivate peer namespace via agent
	err = h.manager.DeactivatePeerNamespace(r.Context(), req.PeerID, interfaceID)
	if err != nil {
		logger.Error("Failed to deactivate peer namespace: %v", err)
		response := DeactivatePeerResponse{
			Success:      false,
			PeerID:       req.PeerID,
			ErrorMessage: fmt.Sprintf("Deactivation failed: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(response)
		return
	}

	// Success
	response := DeactivatePeerResponse{
		Success: true,
		PeerID:  req.PeerID,
		Message: fmt.Sprintf("Peer %d deactivated successfully", req.PeerID),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// HandleListNamespaces lists all overlay peer namespaces
// GET /api/v1/overlay/namespaces
func (h *OverlayNamespaceAPIHandler) HandleListNamespaces(w http.ResponseWriter, r *http.Request) {
	// Get all overlay peers with namespaces
	rows, err := h.getDB().QueryContext(r.Context(), `
		SELECT
			p.id,
			p.network_namespace,
			p.country_code,
			p.endpoint,
			p.interface_id,
			p.is_active
		FROM wireguard_peers p
		WHERE p.peer_type = 'overlay'
		  AND p.network_namespace IS NOT NULL
		  AND p.network_namespace != ''
		ORDER BY p.id
	`)

	if err != nil {
		logger.Error("Failed to query peer namespaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database query failed", nil)
		return
	}
	defer rows.Close()

	var namespaces []NamespaceInfo
	for rows.Next() {
		var info NamespaceInfo
		var countryCode sql.NullString
		err := rows.Scan(
			&info.PeerID,
			&info.Namespace,
			&countryCode,
			&info.Endpoint,
			&info.InterfaceID,
			&info.IsActive,
		)
		if err != nil {
			logger.Error("Failed to scan peer namespace: %v", err)
			continue
		}

		info.CountryCode = countryCode.String

		// Status is based on database health_status field
		// Actual namespace status is queried via agent when needed
		if info.Namespace != "" {
			info.Status = "active"
		} else {
			info.Status = "inactive"
		}

		namespaces = append(namespaces, info)
	}

	response := ListNamespacesResponse{
		Namespaces: namespaces,
		Total:      len(namespaces),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// HandleGetNamespaceStatus gets status of a specific namespace
// GET /api/v1/overlay/namespaces/{namespace}/status
func (h *OverlayNamespaceAPIHandler) HandleGetNamespaceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	namespace := vars["namespace"]

	if namespace == "" {
		respondWithError(w, http.StatusBadRequest, "namespace is required", nil)
		return
	}

	// Query database for namespace status
	var peerID, interfaceID int
	var peerName, healthStatus string
	err := h.getDB().QueryRowContext(r.Context(), `
		SELECT p.id, p.interface_id, p.peer_name, COALESCE(p.health_status, 'offline')
		FROM wireguard_peers p
		WHERE p.network_namespace = $1
	`, namespace).Scan(&peerID, &interfaceID, &peerName, &healthStatus)

	if err != nil {
		logger.Error("Failed to get namespace from database: %v", err)
		// Return status indicating namespace not found in DB
		status := &NamespaceStatus{
			Namespace: namespace,
			Exists:    false,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(status)
		return
	}

	status := &NamespaceStatus{
		Namespace:   namespace,
		Exists:      true,
		InterfaceUp: healthStatus == "healthy",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(status)
}

// HandleCleanupOrphanedNamespaces cleans up orphaned namespaces
// POST /api/v1/overlay/namespaces/cleanup
func (h *OverlayNamespaceAPIHandler) HandleCleanupOrphanedNamespaces(w http.ResponseWriter, r *http.Request) {
	err := h.manager.CleanupOrphanedNamespaces(r.Context())
	if err != nil {
		logger.Error("Failed to cleanup orphaned namespaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Cleanup failed", err)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Orphaned namespaces cleaned up successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// HandleSyncNamespaces receives namespace state sync from agent
// POST /api/v1/overlay/namespaces/sync
func (h *OverlayNamespaceAPIHandler) HandleSyncNamespaces(w http.ResponseWriter, r *http.Request) {
	var req SyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	logger.Info("Received namespace sync from agent %s with %d namespaces", req.AgentID, len(req.Namespaces))

	// Update database with agent's namespace state
	for _, ns := range req.Namespaces {
		_, err := h.getDB().ExecContext(r.Context(), `
			UPDATE wireguard_peers
			SET overlay_autostart = $1,
			    overlay_config_hash = $2,
			    overlay_namespace_status = $3,
			    overlay_last_sync = NOW()
			WHERE id = $4
		`, ns.Autostart, ns.ConfigHash, ns.Status, ns.PeerID)

		if err != nil {
			logger.Warning("Failed to update peer %d sync data: %v", ns.PeerID, err)
		}
	}

	// Return list of valid peer names for orphan detection on agent
	rows, err := h.getDB().QueryContext(r.Context(), `
		SELECT p.peer_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.peer_name IS NOT NULL
		  AND p.peer_name != ''
	`, req.AgentID)

	if err != nil {
		logger.Error("Failed to query valid peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}
	defer rows.Close()

	var validPeerNames []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			validPeerNames = append(validPeerNames, name)
		}
	}

	response := map[string]interface{}{
		"success":          true,
		"valid_peer_names": validPeerNames,
		"synced_count":     len(req.Namespaces),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleGetAutostartPeers returns peers with autostart enabled for an agent
// GET /api/v1/overlay/namespaces/autostart/{agent_id}
func (h *OverlayNamespaceAPIHandler) HandleGetAutostartPeers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	rows, err := h.getDB().QueryContext(r.Context(), `
		SELECT
			p.id,
			p.peer_name,
			p.interface_id,
			p.endpoint,
			p.public_key,
			p.persistent_keepalive,
			COALESCE(p.private_key_encrypted, i.private_key_encrypted) as private_key,
			COALESCE(NULLIF(p.wg_interface_ip, ''), p.allowed_ips) as address,
			i.dns,
			i.mtu,
			p.overlay_config_hash
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.overlay_autostart = true
		  AND p.peer_name IS NOT NULL
		  AND p.peer_name != ''
	`, agentID)

	if err != nil {
		logger.Error("Failed to query autostart peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}
	defer rows.Close()

	type AutostartPeer struct {
		PeerID      int    `json:"peer_id"`
		PeerName    string `json:"peer_name"`
		InterfaceID int    `json:"interface_id"`
		Endpoint    string `json:"endpoint"`
		PublicKey   string `json:"public_key"`
		Keepalive   int    `json:"keepalive"`
		PrivateKey  string `json:"private_key"`
		Address     string `json:"address"`
		DNS         string `json:"dns"`
		MTU         int    `json:"mtu"`
		ConfigHash  string `json:"config_hash"`
	}

	var peers []AutostartPeer
	for rows.Next() {
		var p AutostartPeer
		var dns, configHash sql.NullString
		var mtu sql.NullInt64
		err := rows.Scan(
			&p.PeerID, &p.PeerName, &p.InterfaceID, &p.Endpoint,
			&p.PublicKey, &p.Keepalive, &p.PrivateKey, &p.Address,
			&dns, &mtu, &configHash,
		)
		if err != nil {
			logger.Warning("Failed to scan autostart peer: %v", err)
			continue
		}
		p.DNS = dns.String
		p.MTU = int(mtu.Int64)
		p.ConfigHash = configHash.String
		peers = append(peers, p)
	}

	response := map[string]interface{}{
		"success":  true,
		"agent_id": agentID,
		"peers":    peers,
		"count":    len(peers),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// RegisterOverlayNamespaceRoutes registers namespace-related routes
func RegisterOverlayNamespaceRoutes(
	router *mux.Router,
	getDB func() *sql.DB,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	handler := NewOverlayNamespaceAPIHandler(getDB, gateway)
	authChain := createAuthChain(authMiddleware)

	// Peer activation/deactivation
	router.HandleFunc("/api/v1/overlay/peers/activate",
		authChain(handler.HandleActivatePeer)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/peers/deactivate",
		authChain(handler.HandleDeactivatePeer)).Methods("POST", "OPTIONS")

	// Namespace listing and status
	router.HandleFunc("/api/v1/overlay/namespaces",
		authChain(handler.HandleListNamespaces)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/overlay/namespaces/{namespace}/status",
		authChain(handler.HandleGetNamespaceStatus)).Methods("GET", "OPTIONS")

	// Maintenance
	router.HandleFunc("/api/v1/overlay/namespaces/cleanup",
		authChain(handler.HandleCleanupOrphanedNamespaces)).Methods("POST", "OPTIONS")

	// Sync endpoint for agent state synchronization
	router.HandleFunc("/api/v1/overlay/namespaces/sync",
		authChain(handler.HandleSyncNamespaces)).Methods("POST", "OPTIONS")

	// Get autostart peers for an agent
	router.HandleFunc("/api/v1/overlay/namespaces/autostart/{agent_id}",
		authChain(handler.HandleGetAutostartPeers)).Methods("GET", "OPTIONS")

	logger.Info("Overlay Namespace API endpoints registered")
}
