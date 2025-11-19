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
	manager *OverlayNamespaceManager
}

// NewOverlayNamespaceAPIHandler creates a new namespace API handler
func NewOverlayNamespaceAPIHandler(getDB func() *sql.DB) *OverlayNamespaceAPIHandler {
	return &OverlayNamespaceAPIHandler{
		getDB:   getDB,
		manager: NewOverlayNamespaceManager(getDB),
	}
}

// ActivatePeerRequest represents peer activation request
type ActivatePeerRequest struct {
	PeerID      int `json:"peer_id"`
	InterfaceID int `json:"interface_id"`
}

// ActivatePeerResponse represents peer activation response
type ActivatePeerResponse struct {
	Success      bool   `json:"success"`
	PeerID       int    `json:"peer_id"`
	Namespace    string `json:"namespace"`
	Message      string `json:"message"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// DeactivatePeerRequest represents peer deactivation request
type DeactivatePeerRequest struct {
	PeerID int `json:"peer_id"`
}

// DeactivatePeerResponse represents peer deactivation response
type DeactivatePeerResponse struct {
	Success      bool   `json:"success"`
	PeerID       int    `json:"peer_id"`
	Message      string `json:"message"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// ListNamespacesResponse represents namespace list response
type ListNamespacesResponse struct {
	Namespaces []NamespaceInfo `json:"namespaces"`
	Total      int             `json:"total"`
}

// NamespaceInfo represents namespace information
type NamespaceInfo struct {
	PeerID       int    `json:"peer_id"`
	Namespace    string `json:"namespace"`
	CountryCode  string `json:"country_code"`
	Endpoint     string `json:"endpoint"`
	InterfaceID  int    `json:"interface_id"`
	IsActive     bool   `json:"is_active"`
	Status       string `json:"status"`
}

// HandleActivatePeer activates a peer in its namespace
// POST /api/v1/overlay/peers/activate
func (h *OverlayNamespaceAPIHandler) HandleActivatePeer(w http.ResponseWriter, r *http.Request) {
	var req ActivatePeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate
	if req.PeerID <= 0 || req.InterfaceID <= 0 {
		http.Error(w, "peer_id and interface_id are required", http.StatusBadRequest)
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
		json.NewEncoder(w).Encode(response)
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
		json.NewEncoder(w).Encode(response)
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
	json.NewEncoder(w).Encode(response)
}

// HandleDeactivatePeer deactivates a peer and removes its namespace
// POST /api/v1/overlay/peers/deactivate
func (h *OverlayNamespaceAPIHandler) HandleDeactivatePeer(w http.ResponseWriter, r *http.Request) {
	var req DeactivatePeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.PeerID <= 0 {
		http.Error(w, "peer_id is required", http.StatusBadRequest)
		return
	}

	// Get peer namespace
	var namespace string
	err := h.getDB().QueryRowContext(r.Context(), `
		SELECT network_namespace
		FROM wireguard_peers
		WHERE id = $1
	`, req.PeerID).Scan(&namespace)

	if err != nil {
		logger.Error("Failed to get peer namespace: %v", err)
		response := DeactivatePeerResponse{
			Success:      false,
			PeerID:       req.PeerID,
			ErrorMessage: fmt.Sprintf("Peer not found: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Deactivate peer namespace
	err = h.manager.DeactivatePeerNamespace(r.Context(), req.PeerID, namespace)
	if err != nil {
		logger.Error("Failed to deactivate peer namespace: %v", err)
		response := DeactivatePeerResponse{
			Success:      false,
			PeerID:       req.PeerID,
			ErrorMessage: fmt.Sprintf("Deactivation failed: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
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
	json.NewEncoder(w).Encode(response)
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
		http.Error(w, "Database query failed", http.StatusInternalServerError)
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

		// Check namespace status
		status, err := h.manager.GetNamespaceStatus(r.Context(), info.Namespace)
		if err != nil {
			info.Status = "error"
		} else if status.Exists {
			if status.InterfaceUp {
				info.Status = "active"
			} else {
				info.Status = "created"
			}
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
	json.NewEncoder(w).Encode(response)
}

// HandleGetNamespaceStatus gets status of a specific namespace
// GET /api/v1/overlay/namespaces/{namespace}/status
func (h *OverlayNamespaceAPIHandler) HandleGetNamespaceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	namespace := vars["namespace"]

	if namespace == "" {
		http.Error(w, "namespace is required", http.StatusBadRequest)
		return
	}

	status, err := h.manager.GetNamespaceStatus(r.Context(), namespace)
	if err != nil {
		logger.Error("Failed to get namespace status: %v", err)
		http.Error(w, fmt.Sprintf("Failed to get status: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(status)
}

// HandleCleanupOrphanedNamespaces cleans up orphaned namespaces
// POST /api/v1/overlay/namespaces/cleanup
func (h *OverlayNamespaceAPIHandler) HandleCleanupOrphanedNamespaces(w http.ResponseWriter, r *http.Request) {
	err := h.manager.CleanupOrphanedNamespaces(r.Context())
	if err != nil {
		logger.Error("Failed to cleanup orphaned namespaces: %v", err)
		http.Error(w, fmt.Sprintf("Cleanup failed: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Orphaned namespaces cleaned up successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// RegisterOverlayNamespaceRoutes registers namespace-related routes
func RegisterOverlayNamespaceRoutes(
	router *mux.Router,
	getDB func() *sql.DB,
	authMiddleware *AuthMiddleware,
) {
	handler := NewOverlayNamespaceAPIHandler(getDB)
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

	logger.Info("Overlay Namespace API endpoints registered")
}
