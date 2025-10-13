package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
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
func (h *AlertsHandler) RegisterRoutes(router interface{}) {
	// Support both mux.Router and http.ServeMux
	switch r := router.(type) {
	case *mux.Router:
		// For gorilla/mux router
		r.HandleFunc("/api/v1/alerts/create", h.CreateAlert)
		r.HandleFunc("/api/v1/alerts/active", h.GetActiveAlerts)
		r.HandleFunc("/api/v1/alerts/history", h.GetAlertHistory)
		r.HandleFunc("/api/v1/alerts/statistics", h.GetAlertStatistics)
		r.HandleFunc("/api/v1/alerts/acknowledge", h.AcknowledgeAlert)
		r.HandleFunc("/api/v1/alerts/resolve", h.ResolveAlert)
		r.HandleFunc("/api/v1/alerts/auto-resolve", h.AutoResolveOldAlerts)
	case *http.ServeMux:
		// For standard http.ServeMux
		r.HandleFunc("/api/v1/alerts/create", h.CreateAlert)
		r.HandleFunc("/api/v1/alerts/active", h.GetActiveAlerts)
		r.HandleFunc("/api/v1/alerts/history", h.GetAlertHistory)
		r.HandleFunc("/api/v1/alerts/statistics", h.GetAlertStatistics)
		r.HandleFunc("/api/v1/alerts/acknowledge", h.AcknowledgeAlert)
		r.HandleFunc("/api/v1/alerts/resolve", h.ResolveAlert)
		r.HandleFunc("/api/v1/alerts/auto-resolve", h.AutoResolveOldAlerts)
	}
}

// CreateAlert handles POST /api/v1/alerts/create
func (h *AlertsHandler) CreateAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var alert SystemAlert
	if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Set hostname if not provided
	if alert.Hostname == nil || *alert.Hostname == "" {
		alert.Hostname = &h.hostname
	}

	// Generate alert ID if not provided
	if alert.AlertID == "" {
		alert.AlertID = fmt.Sprintf("alert_%d_%s", time.Now().Unix(), generateRandomString(8))
	}

	// Check cooldown if this is a recurring alert type
	if alert.CooldownUntil == nil {
		inCooldown, err := h.repository.CheckAlertCooldown(alert.AlertType)
		if err == nil && inCooldown {
			w.WriteHeader(http.StatusTooManyRequests)
			h.respondJSON(w, map[string]string{
				"status":  "cooldown",
				"message": "Alert type is in cooldown period",
			})
			return
		}

		// Set cooldown for 5 minutes
		cooldownTime := time.Now().Add(5 * time.Minute)
		alert.CooldownUntil = &cooldownTime
	}

	// Ensure JSON fields are not nil to avoid PostgreSQL errors
	if alert.ActionsAvailable == nil {
		alert.ActionsAvailable = []byte("{}")
	}
	if alert.Metadata == nil {
		alert.Metadata = []byte("{}")
	}

	// Save to database
	if err := h.repository.CreateAlert(&alert); err != nil {
		http.Error(w, fmt.Sprintf("Failed to create alert: %v", err), http.StatusInternalServerError)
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
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	alerts, err := h.repository.GetActiveAlerts()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get active alerts: %v", err), http.StatusInternalServerError)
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
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse query parameters
	hours := 24
	if h := r.URL.Query().Get("hours"); h != "" {
		if parsed, err := strconv.Atoi(h); err == nil {
			hours = parsed
		}
	}

	category := r.URL.Query().Get("category")
	severity := r.URL.Query().Get("severity")

	alerts, err := h.repository.GetAlertHistory(hours, category, severity)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get alert history: %v", err), http.StatusInternalServerError)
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
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats, err := h.repository.GetAlertStatistics()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get alert statistics: %v", err), http.StatusInternalServerError)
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
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AlertID        string `json:"alert_id"`
		AcknowledgedBy string `json:"acknowledged_by"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	if req.AlertID == "" {
		http.Error(w, "alert_id is required", http.StatusBadRequest)
		return
	}

	if req.AcknowledgedBy == "" {
		req.AcknowledgedBy = "system"
	}

	if err := h.repository.AcknowledgeAlert(req.AlertID, req.AcknowledgedBy); err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Failed to acknowledge alert: %v", err), http.StatusInternalServerError)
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
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AlertID    string `json:"alert_id"`
		Method     string `json:"method"`
		ResolvedBy string `json:"resolved_by"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	if req.AlertID == "" {
		http.Error(w, "alert_id is required", http.StatusBadRequest)
		return
	}

	if req.Method == "" {
		req.Method = "manual"
	}

	if req.ResolvedBy == "" {
		req.ResolvedBy = "system"
	}

	if err := h.repository.ResolveAlert(req.AlertID, req.Method, req.ResolvedBy); err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Failed to resolve alert: %v", err), http.StatusInternalServerError)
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
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := h.repository.AutoResolveOldAlerts(); err != nil {
		http.Error(w, fmt.Sprintf("Failed to auto-resolve alerts: %v", err), http.StatusInternalServerError)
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
