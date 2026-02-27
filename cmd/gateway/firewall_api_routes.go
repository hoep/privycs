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
	router.HandleFunc("/api/v1/firewall/status", auth.RequireAuthentication(h.GetFirewallStatus)).Methods("GET")
	router.HandleFunc("/api/v1/firewall/rules/{user_id}", auth.RequireAdmin(h.ClearUserFirewallRules)).Methods("DELETE")
}

// SyncFirewallRulesRequest represents the request to sync firewall rules
type SyncFirewallRulesRequest struct {
	InterfaceID int `json:"interface_id"`
}

// SyncUserFirewallRules triggers firewall rule regeneration for a user
func (h *FirewallAPIHandler) SyncUserFirewallRules(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	var req SyncFirewallRulesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Default interface ID if not provided
	if req.InterfaceID == 0 {
		req.InterfaceID = 1
	}

	err := h.firewallService.SyncUserRules(r.Context(), userID, req.InterfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to sync firewall rules", err)
		return
	}

	// Get applied rules count
	rules, err := h.cacheRepo.ListUserRules(r.Context(), userID)
	if err != nil {
		// Log error but don't fail
		rules = []FirewallRuleCacheEntry{}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":             true,
		"message":             "Firewall rules synchronized successfully",
		"rules_applied_count": len(rules),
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
	vars := mux.Vars(r)
	userID := vars["user_id"]

	err := h.firewallService.ClearUserChain(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to clear user firewall rules", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "User firewall rules cleared successfully",
	})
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

// SyncAllFirewalls triggers firewall rule regeneration for all users
func (h *FirewallAPIHandler) SyncAllFirewalls(w http.ResponseWriter, r *http.Request) {
	// Default interface ID
	interfaceID := 1

	// Sync all users with network access
	err := h.firewallService.SyncAllUsers(r.Context(), interfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to sync all firewalls", err)
		return
	}

	// Get total rules count after sync
	rules, err := h.cacheRepo.ListAllRules(r.Context())
	if err != nil {
		// Log error but don't fail
		rules = []FirewallRuleCacheEntry{}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":             true,
		"message":             "All firewall rules synchronized successfully",
		"rules_applied_count": len(rules),
	})
}
