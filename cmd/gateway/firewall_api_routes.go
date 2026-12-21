package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

// FirewallAPIHandler handles HTTP API requests for firewall management
type FirewallAPIHandler struct {
	firewallService *FirewallService
	cacheRepo       *FirewallRulesCacheRepository
	// syncAgents pushes the access rules to every connected agent. The sync
	// and clear endpoints use it (owner decision 2026-12-21): they used to
	// build chains on the gateway host, which enforces nothing for VPN
	// clients, and wrote cache rows without an agent marked as applied.
	syncAgents func()
}

// NewFirewallAPIHandler creates a new firewall API handler
func NewFirewallAPIHandler(firewallService *FirewallService, cacheRepo *FirewallRulesCacheRepository) *FirewallAPIHandler {
	return &FirewallAPIHandler{
		firewallService: firewallService,
		cacheRepo:       cacheRepo,
	}
}

// RegisterFirewallRoutes registers firewall API routes with authentication
func (h *FirewallAPIHandler) RegisterFirewallRoutes(router *mux.Router, auth *AuthMiddleware) {
	// Admin-only firewall management routes
	router.HandleFunc("/api/v1/firewall/sync/{user_id}", auth.RequireAdmin(h.SyncUserFirewallRules)).Methods("POST")
	router.HandleFunc("/api/v1/firewall/rules/{user_id}", auth.RequireAdmin(h.GetUserFirewallRules)).Methods("GET")
	router.HandleFunc("/api/v1/firewall/test", auth.RequireAdmin(h.TestFirewallAccess)).Methods("POST")
	router.HandleFunc("/api/v1/firewall/status", auth.RequireAPIAccess(h.GetFirewallStatus)).Methods("GET")
	router.HandleFunc("/api/v1/firewall/rules/{user_id}", auth.RequireAdmin(h.ClearUserFirewallRules)).Methods("DELETE")
}

// SyncFirewallRulesRequest represents the request to sync firewall rules
type SyncFirewallRulesRequest struct {
	InterfaceID int `json:"interface_id"`
}

// SyncUserFirewallRules pushes the access rules to the agents. The rules of
// every user are resolved per agent, so this syncs all users; the user in the
// path is kept for API compatibility.
func (h *FirewallAPIHandler) SyncUserFirewallRules(w http.ResponseWriter, r *http.Request) {
	h.respondAgentSync(w, "Access rules are being pushed to all connected sites")
}

// respondAgentSync starts the agent sync and answers 202: the agents apply
// the rules and acknowledge them on their own; the Firewall Rules tab shows
// each rule as pending until then.
func (h *FirewallAPIHandler) respondAgentSync(w http.ResponseWriter, message string) {
	if h.syncAgents == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Agent sync is not available", nil)
		return
	}
	go h.syncAgents()
	respondWithJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"message": message,
	})
}

// GetUserFirewallRules retrieves current firewall rules for a user
func (h *FirewallAPIHandler) GetUserFirewallRules(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	rules, err := h.cacheRepo.ListUserRules(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get user firewall rules", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    rules,
		"count":   len(rules),
	})
}

// TestFirewallAccessRequest represents a request to test firewall access
type TestFirewallAccessRequest struct {
	UserID        string `json:"user_id"`
	DestinationIP string `json:"destination_ip"`
	Protocol      string `json:"protocol"`
	Port          int    `json:"port"`
}

// TestFirewallAccess performs a dry-run test of firewall access
func (h *FirewallAPIHandler) TestFirewallAccess(w http.ResponseWriter, r *http.Request) {
	var req TestFirewallAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate required fields
	if req.UserID == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required", nil)
		return
	}

	if req.DestinationIP == "" {
		respondWithError(w, http.StatusBadRequest, "destination_ip is required", nil)
		return
	}

	if req.Protocol == "" {
		req.Protocol = "tcp"
	}

	allowed, err := h.firewallService.TestUserAccess(r.Context(), req.UserID, req.DestinationIP, req.Protocol, req.Port)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to test firewall access", err)
		return
	}

	var explanation string
	if allowed {
		explanation = fmt.Sprintf("Access would be allowed: %s -> %s:%d/%s", req.UserID, req.DestinationIP, req.Port, req.Protocol)
	} else {
		explanation = fmt.Sprintf("Access would be denied: %s -> %s:%d/%s", req.UserID, req.DestinationIP, req.Port, req.Protocol)
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"allowed":     allowed,
		"explanation": explanation,
	})
}

// GetFirewallStatus retrieves firewall service status and statistics
func (h *FirewallAPIHandler) GetFirewallStatus(w http.ResponseWriter, r *http.Request) {
	// Get rule statistics from cache
	stats, err := h.cacheRepo.GetRuleStats(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get firewall stats", err)
		return
	}

	// Add service-level information
	status := map[string]interface{}{
		"mode":          "iptables",
		"active":        true,
		"health":        "healthy",
		"total_rules":   stats["total_rules"],
		"total_users":   stats["total_users"],
		"applied_rules": stats["applied_rules"],
		"expired_rules": stats["expired_rules"],
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    status,
	})
}

// ClearUserFirewallRules clears all firewall rules for a user (admin emergency operation)
func (h *FirewallAPIHandler) ClearUserFirewallRules(w http.ResponseWriter, r *http.Request) {
	// The agents enforce what the grants say; clearing rules on its own would
	// be undone by the next sync. To cut a user's access, deactivate the user
	// or revoke the grants.
	h.respondAgentSync(w, "Access rules are being pushed to all connected sites; to remove a user's access, deactivate the user or revoke the grants")
}

// GetAllFirewallRules retrieves all firewall rules across all users
func (h *FirewallAPIHandler) GetAllFirewallRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.cacheRepo.ListAllRules(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get firewall rules", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    rules,
		"count":   len(rules),
	})
}

// SyncAllFirewalls pushes the access rules to every connected agent.
func (h *FirewallAPIHandler) SyncAllFirewalls(w http.ResponseWriter, r *http.Request) {
	h.respondAgentSync(w, "Access rules are being pushed to all connected sites")
}
