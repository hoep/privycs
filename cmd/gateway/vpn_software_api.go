package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// VPN Software Management API Handlers
// Allows installation and management of VPN software packages on agents

// VPNSoftwareStatus represents the installation status of VPN software
type VPNSoftwareStatus struct {
	WireGuard  *WireGuardStatus  `json:"wireguard"`
	AmneziaWG  *AmneziaWGStatus  `json:"amneziawg"`
	OpenVPN    *OpenVPNStatus    `json:"openvpn"`
	StrongSwan *StrongSwanStatus `json:"strongswan"`
}

// WireGuardStatus represents WireGuard installation status
type WireGuardStatus struct {
	Status         string `json:"status"` // installed, not_installed
	Installed      bool   `json:"installed"`
	KernelModule   bool   `json:"kernel_module"`
	Tools          bool   `json:"tools"`
	Version        string `json:"version,omitempty"`
	ServiceEnabled bool   `json:"service_enabled"`
	ServiceRunning bool   `json:"service_running"`
}

// AmneziaWGStatus represents AmneziaWG installation status.
// Same field shape as WireGuardStatus — kernel module + userspace tools — so
// the frontend card can mirror the WireGuard layout 1:1.
type AmneziaWGStatus struct {
	Status         string `json:"status"` // installed, not_installed
	Installed      bool   `json:"installed"`
	KernelModule   bool   `json:"kernel_module"`
	Tools          bool   `json:"tools"`
	Version        string `json:"version,omitempty"`
	ServiceEnabled bool   `json:"service_enabled"` // not used (per-interface)
	ServiceRunning bool   `json:"service_running"` // not used (per-interface)
}

// OpenVPNStatus represents OpenVPN installation status
type OpenVPNStatus struct {
	Status         string `json:"status"`
	Installed      bool   `json:"installed"`
	Server         bool   `json:"server"`
	EasyRSA        bool   `json:"easyrsa"`
	Version        string `json:"version,omitempty"`
	ServiceEnabled bool   `json:"service_enabled"`
	ServiceRunning bool   `json:"service_running"`
}

// StrongSwanStatus represents strongSwan installation status
type StrongSwanStatus struct {
	Status         string `json:"status"`
	Installed      bool   `json:"installed"`
	Core           bool   `json:"core"`
	Swanctl        bool   `json:"swanctl"`
	Charon         bool   `json:"charon"`
	Version        string `json:"version,omitempty"`
	ServiceEnabled bool   `json:"service_enabled"`
	ServiceRunning bool   `json:"service_running"`
}

// VPNSoftwareInstallRequest represents a request to install VPN software
type VPNSoftwareInstallRequest struct {
	Software string                 `json:"software"` // wireguard, openvpn, strongswan
	Options  map[string]interface{} `json:"options"`
}

// VPNSoftwareServiceRequest represents a request to enable/disable a service
type VPNSoftwareServiceRequest struct {
	Software string `json:"software"`
}

// HandleGetVPNSoftwareStatus returns the installation status of VPN software on an agent
// GET /api/v1/admin/agent/{agent-id}/vpn-software/status
func (g *Gateway) HandleGetVPNSoftwareStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent-id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent-id is required", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// Send command to agent to check VPN software status
	// Use the standard command message format
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"command": "vpn_software_status",
			"args":    map[string]interface{}{},
		},
	}

	resp, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		logger.Error("Failed to get VPN software status from agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get software status", err)
		return
	}

	if resp == nil || resp.Data == nil {
		respondWithError(w, http.StatusInternalServerError, "No response from agent", nil)
		return
	}

	// Extract result from response
	if result, ok := resp.Data["result"]; ok {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp.Data)
}

// HandleInstallVPNSoftware installs VPN software on an agent
// POST /api/v1/admin/agent/{agent-id}/vpn-software/install
func (g *Gateway) HandleInstallVPNSoftware(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent-id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent-id is required", nil)
		return
	}

	var req VPNSoftwareInstallRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Software == "" {
		respondWithError(w, http.StatusBadRequest, "software is required", nil)
		return
	}

	// Validate software name
	validSoftware := map[string]bool{
		"wireguard":  true,
		"amneziawg":  true,
		"openvpn":    true,
		"strongswan": true,
	}
	if !validSoftware[req.Software] {
		respondWithError(w, http.StatusBadRequest, "Invalid software name", nil)
		return
	}

	// Get agent connection
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// Send install command to agent using standard command format
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"command": "vpn_software_install",
			"args": map[string]interface{}{
				"software": req.Software,
				"options":  req.Options,
			},
		},
	}

	logger.Info("Sending VPN software install command for %s to agent %s", req.Software, agentID)

	// Use longer timeout for package installation (5 minutes)
	resp, err := g.sendCommandWithTimeout(agent, msg, 5*time.Minute)
	if err != nil {
		logger.Error("Failed to install %s on agent %s: %v", req.Software, agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to install software", err)
		return
	}

	if resp == nil || resp.Data == nil {
		respondWithError(w, http.StatusInternalServerError, "No response from agent", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp.Data)
}

// HandleEnableVPNSoftware enables a VPN software service on an agent
// POST /api/v1/admin/agent/{agent-id}/vpn-software/enable
func (g *Gateway) HandleEnableVPNSoftware(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent-id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent-id is required", nil)
		return
	}

	var req VPNSoftwareServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Software == "" {
		respondWithError(w, http.StatusBadRequest, "software is required", nil)
		return
	}

	agent := g.GetAgentByID(agentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"command": "vpn_software_enable",
			"args": map[string]interface{}{
				"software": req.Software,
			},
		},
	}

	resp, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		logger.Error("Failed to enable %s on agent %s: %v", req.Software, agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to enable service", err)
		return
	}

	if resp == nil || resp.Data == nil {
		respondWithError(w, http.StatusInternalServerError, "No response from agent", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp.Data)
}

// HandleDisableVPNSoftware disables a VPN software service on an agent
// POST /api/v1/admin/agent/{agent-id}/vpn-software/disable
func (g *Gateway) HandleDisableVPNSoftware(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent-id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent-id is required", nil)
		return
	}

	var req VPNSoftwareServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Software == "" {
		respondWithError(w, http.StatusBadRequest, "software is required", nil)
		return
	}

	agent := g.GetAgentByID(agentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"command": "vpn_software_disable",
			"args": map[string]interface{}{
				"software": req.Software,
			},
		},
	}

	resp, err := g.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		logger.Error("Failed to disable %s on agent %s: %v", req.Software, agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to disable service", err)
		return
	}

	if resp == nil || resp.Data == nil {
		respondWithError(w, http.StatusInternalServerError, "No response from agent", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp.Data)
}

// RegisterVPNSoftwareRoutes registers the VPN software management API routes
func (g *Gateway) RegisterVPNSoftwareRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/admin/agent/{agent-id}/vpn-software/status",
		authMiddleware.RequireAdmin(g.HandleGetVPNSoftwareStatus)).Methods("GET")
	router.HandleFunc("/api/v1/admin/agent/{agent-id}/vpn-software/install",
		authMiddleware.RequireAdmin(g.HandleInstallVPNSoftware)).Methods("POST")
	router.HandleFunc("/api/v1/admin/agent/{agent-id}/vpn-software/enable",
		authMiddleware.RequireAdmin(g.HandleEnableVPNSoftware)).Methods("POST")
	router.HandleFunc("/api/v1/admin/agent/{agent-id}/vpn-software/disable",
		authMiddleware.RequireAdmin(g.HandleDisableVPNSoftware)).Methods("POST")
}
