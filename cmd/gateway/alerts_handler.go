package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// AlertsHandler manages alert-related HTTP endpoints
type AlertsHandler struct {
	repository *AlertsRepository
	hostname   string
}

// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *AlertsHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		fmt.Printf("ERROR: Failed to encode JSON response: %v\n", err)
	}
}

// NewAlertsHandler creates a new alerts handler
func NewAlertsHandler(getDB func() *sql.DB) *AlertsHandler {
	hostname, _ := os.Hostname()
	return &AlertsHandler{
		repository: NewAlertsRepository(getDB),
		hostname:   hostname,
	}
}

// RegisterRoutes registers all alert-related routes
func (h *AlertsHandler) RegisterRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// All alert endpoints are protected. active and statistics are readable by the
	// api role: they report what is currently wrong and how often, which is what a
	// monitoring integration exists to collect. create, acknowledge, resolve and
	// auto-resolve change alert state and stay admin-only.
	//
	// These routes carry no .Methods() restriction, so the handlers enforce the
	// method themselves (GetActiveAlerts returns 405 for anything but GET). That is
	// what makes widening the role safe here; a handler without that check would
	// have let the api role POST to a route it can only read.
	router.HandleFunc("/api/v1/alerts/create", authMiddleware.RequireAdmin(h.CreateAlert))
	router.HandleFunc("/api/v1/alerts/active", authMiddleware.RequireAPIAccess(h.GetActiveAlerts))
	router.HandleFunc("/api/v1/alerts/history", authMiddleware.RequireAPIAccess(h.GetAlertHistory))
	router.HandleFunc("/api/v1/alerts/history/counts", authMiddleware.RequireAPIAccess(h.GetAlertHistoryCounts))
	// Holds the addresses of the users.
	router.HandleFunc("/api/v1/alerts/deliveries", authMiddleware.RequireAdmin(h.GetNotificationDeliveries))
	router.HandleFunc("/api/v1/alerts/statistics", authMiddleware.RequireAPIAccess(h.GetAlertStatistics))
	router.HandleFunc("/api/v1/alerts/acknowledge", authMiddleware.RequireAdmin(h.AcknowledgeAlert))
	router.HandleFunc("/api/v1/alerts/resolve", authMiddleware.RequireAdmin(h.ResolveAlert))
	router.HandleFunc("/api/v1/alerts/auto-resolve", authMiddleware.RequireAdmin(h.AutoResolveOldAlerts))
}

// CreateAlert handles POST /api/v1/alerts/create
func (h *AlertsHandler) CreateAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	var alert SystemAlert
	if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	stored, err := storeSystemAlert(r.Context(), h.repository, h.hostname, &alert)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create alert", err)
		return
	}
	if !stored {
		w.WriteHeader(http.StatusTooManyRequests)
		h.respondJSON(w, map[string]string{
			"status":  "cooldown",
			"message": "Alert type is in cooldown period",
		})
		return
	}

	// Log alert creation
	fmt.Printf("Alert created: [%s] %s - %s\n", alert.Severity, alert.Title, alert.Message)

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, alert)
}

// GetActiveAlerts handles GET /api/v1/alerts/active
func (h *AlertsHandler) GetActiveAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	alerts, err := h.repository.GetActiveAlerts(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get active alerts", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"status": "success",
		"count":  len(alerts),
		"alerts": alerts,
	})
}

// GetAlertHistory handles GET /api/v1/alerts/history
func (h *AlertsHandler) GetAlertHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	// Parse query parameters
	hours, limit, offset := historyPage(r)
	category := r.URL.Query().Get("category")
	severity := r.URL.Query().Get("severity")

	alerts, err := h.repository.GetAlertHistory(r.Context(), hours, category, severity, limit, offset)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get alert history", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"status":   "success",
		"hours":    hours,
		"category": category,
		"severity": severity,
		"count":    len(alerts),
		"alerts":   alerts,
	})
}

// GetAlertStatistics handles GET /api/v1/alerts/statistics
func (h *AlertsHandler) GetAlertStatistics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	stats, err := h.repository.GetAlertStatistics(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get alert statistics", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"status":     "success",
		"statistics": stats,
		"timestamp":  time.Now().Unix(),
	})
}

// AcknowledgeAlert handles POST /api/v1/alerts/acknowledge
func (h *AlertsHandler) AcknowledgeAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	var req struct {
		AlertID        string `json:"alert_id"`
		AcknowledgedBy string `json:"acknowledged_by"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.AlertID == "" {
		respondWithError(w, http.StatusBadRequest, "alert_id is required", nil)
		return
	}

	if req.AcknowledgedBy == "" {
		req.AcknowledgedBy = "system"
	}

	if err := h.repository.AcknowledgeAlert(r.Context(), req.AlertID, req.AcknowledgedBy); err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error(), err)
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to acknowledge alert", err)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]string{
		"status":  "success",
		"message": "Alert acknowledged successfully",
	})
}

// ResolveAlert handles POST /api/v1/alerts/resolve
func (h *AlertsHandler) ResolveAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	var req struct {
		AlertID    string `json:"alert_id"`
		Method     string `json:"method"`
		ResolvedBy string `json:"resolved_by"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.AlertID == "" {
		respondWithError(w, http.StatusBadRequest, "alert_id is required", nil)
		return
	}

	if req.Method == "" {
		req.Method = "manual"
	}

	if req.ResolvedBy == "" {
		req.ResolvedBy = "system"
	}

	if err := h.repository.ResolveAlert(r.Context(), req.AlertID, req.Method, req.ResolvedBy); err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error(), err)
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to resolve alert", err)
		}
		return
	}

	fmt.Printf("Alert resolved: %s by %s (%s)\n", req.AlertID, req.ResolvedBy, req.Method)

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]string{
		"status":  "success",
		"message": "Alert resolved successfully",
	})
}

// AutoResolveOldAlerts handles POST /api/v1/alerts/auto-resolve
func (h *AlertsHandler) AutoResolveOldAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	if err := h.repository.AutoResolveOldAlerts(r.Context()); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to auto-resolve alerts", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]string{
		"status":  "success",
		"message": "Old alerts auto-resolved successfully",
	})
}

// Helper function to generate random strings
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

// storeSystemAlert fills in hostname, ID, the 5-minute cooldown of its alert
// type and empty JSON fields, then saves the alert. It returns false when the
// alert type is in its cooldown. Used by the HTTP handler and, directly, by the
// system alerts generator.
func storeSystemAlert(ctx context.Context, repo *AlertsRepository, hostname string, alert *SystemAlert) (bool, error) {
	if alert.Hostname == nil || *alert.Hostname == "" {
		alert.Hostname = &hostname
	}
	if alert.AlertID == "" {
		alert.AlertID = fmt.Sprintf("alert_%d_%s", time.Now().Unix(), generateRandomString(8))
	}
	if alert.CooldownUntil == nil {
		inCooldown, err := repo.CheckAlertCooldown(ctx, alert.AlertType, alert.ServerID)
		if err == nil && inCooldown {
			return false, nil
		}
		cooldownTime := time.Now().Add(5 * time.Minute)
		alert.CooldownUntil = &cooldownTime
	}
	if alert.ActionsAvailable == nil {
		alert.ActionsAvailable = []byte("{}")
	}
	if alert.Metadata == nil {
		alert.Metadata = []byte("{}")
	}
	if err := repo.CreateAlert(ctx, alert); err != nil {
		return false, err
	}
	return true, nil
}
