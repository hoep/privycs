package main

import (
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// NotificationThresholdAPI handles notification threshold endpoints
type NotificationThresholdAPI struct {
	thresholdService *NotificationThresholdService
	flappingDetector *FlappingDetector
}

// NewNotificationThresholdAPI creates a new threshold API handler
func NewNotificationThresholdAPI(thresholdService *NotificationThresholdService, flappingDetector *FlappingDetector) *NotificationThresholdAPI {
	return &NotificationThresholdAPI{
		thresholdService: thresholdService,
		flappingDetector: flappingDetector,
	}
}

// RegisterRoutes registers threshold API routes
func (api *NotificationThresholdAPI) RegisterRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Get/Update current thresholds
	router.HandleFunc("/api/v1/user/notifications/thresholds",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.handleThresholds))))).Methods("GET", "PUT", "OPTIONS")

	// Get available presets
	router.HandleFunc("/api/v1/user/notifications/thresholds/presets",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.GetPresets))))).Methods("GET", "OPTIONS")

	// Apply preset
	router.HandleFunc("/api/v1/user/notifications/thresholds/apply-preset",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.ApplyPreset))))).Methods("POST", "OPTIONS")

	// Reset to defaults
	router.HandleFunc("/api/v1/user/notifications/thresholds/reset",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.ResetToDefaults))))).Methods("POST", "OPTIONS")
}

// handleThresholds routes GET/PUT requests for thresholds
func (api *NotificationThresholdAPI) handleThresholds(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		api.GetThresholds(w, r)
	case http.MethodPut:
		api.UpdateThresholds(w, r)
	case http.MethodOptions:
		w.WriteHeader(http.StatusOK)
	default:
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
	}
}

// GetThresholds returns the user's notification thresholds
func (api *NotificationThresholdAPI) GetThresholds(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	thresholds, err := api.thresholdService.GetThresholds(r.Context(), SystemThresholdsKey)
	if err != nil {
		logger.Error("Failed to get the system notification thresholds (requested by %s): %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get thresholds", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(thresholds)
}

// UpdateThresholds updates the user's notification thresholds
func (api *NotificationThresholdAPI) UpdateThresholds(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var thresholds NotificationThresholds
	if err := json.NewDecoder(r.Body).Decode(&thresholds); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate thresholds
	if err := api.validateThresholds(&thresholds); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Mark as custom preset if values differ from presets
	thresholds.PresetName = "custom"

	if err := api.thresholdService.UpdateThresholds(r.Context(), SystemThresholdsKey, &thresholds); err != nil {
		logger.Error("Failed to update the system notification thresholds (by %s): %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update thresholds", nil)
		return
	}

	// Return updated thresholds
	updated, err := api.thresholdService.GetThresholds(r.Context(), SystemThresholdsKey)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get updated thresholds", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(updated)
}

// GetPresets returns available notification presets
func (api *NotificationThresholdAPI) GetPresets(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	presets := api.thresholdService.GetPresets()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"presets": presets,
	})
}

// ApplyPreset applies a preset to user thresholds
func (api *NotificationThresholdAPI) ApplyPreset(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req struct {
		Preset string `json:"preset"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate preset
	var preset NotificationThresholdPreset
	switch req.Preset {
	case "relaxed":
		preset = PresetRelaxed
	case "aggressive":
		preset = PresetAggressive
	case "balanced":
		preset = PresetBalanced
	default:
		respondWithError(w, http.StatusBadRequest, "Invalid preset. Must be one of: relaxed, balanced, aggressive", nil)
		return
	}

	thresholds, err := api.thresholdService.ApplyPreset(r.Context(), SystemThresholdsKey, preset)
	if err != nil {
		logger.Error("Failed to apply preset %s to the system notification thresholds (by %s): %v", preset, claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to apply preset", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(thresholds)
}

// ResetToDefaults resets user thresholds to balanced defaults
func (api *NotificationThresholdAPI) ResetToDefaults(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	thresholds, err := api.thresholdService.ApplyPreset(r.Context(), SystemThresholdsKey, PresetBalanced)
	if err != nil {
		logger.Error("Failed to reset the system notification thresholds (by %s): %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to reset thresholds", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(thresholds)
}

// validateThresholds validates threshold values
func (api *NotificationThresholdAPI) validateThresholds(t *NotificationThresholds) error {
	// Agent thresholds
	if t.AgentDisconnectThresholdSeconds < 10 || t.AgentDisconnectThresholdSeconds > 600 {
		return &ThresholdValidationError{"agent_disconnect_threshold_seconds must be between 10 and 600"}
	}
	if t.AgentReconnectCooldownSeconds < 60 || t.AgentReconnectCooldownSeconds > 3600 {
		return &ThresholdValidationError{"agent_reconnect_cooldown_seconds must be between 60 and 3600"}
	}
	if t.AgentFlapWindowSeconds < 60 || t.AgentFlapWindowSeconds > 1800 {
		return &ThresholdValidationError{"agent_flap_window_seconds must be between 60 and 1800"}
	}
	if t.AgentFlapThresholdCount < 2 || t.AgentFlapThresholdCount > 20 {
		return &ThresholdValidationError{"agent_flap_threshold_count must be between 2 and 20"}
	}

	// VPN thresholds
	if t.VPNMetricsStaleThresholdSeconds < 10 || t.VPNMetricsStaleThresholdSeconds > 600 {
		return &ThresholdValidationError{"vpn_metrics_stale_threshold_seconds must be between 10 and 600"}
	}
	if t.VPNMetricsFailureCount < 1 || t.VPNMetricsFailureCount > 20 {
		return &ThresholdValidationError{"vpn_metrics_failure_count must be between 1 and 20"}
	}
	if t.VPNHighLatencyThresholdMs < 10 || t.VPNHighLatencyThresholdMs > 1000 {
		return &ThresholdValidationError{"vpn_high_latency_threshold_ms must be between 10 and 1000"}
	}
	if t.VPNPacketLossThresholdPercent < 1 || t.VPNPacketLossThresholdPercent > 50 {
		return &ThresholdValidationError{"vpn_packet_loss_threshold_percent must be between 1 and 50"}
	}

	// Certificate thresholds
	if t.CertWarningDays < 1 || t.CertWarningDays > 365 {
		return &ThresholdValidationError{"cert_warning_days must be between 1 and 365"}
	}
	if t.CertCriticalDays < 1 || t.CertCriticalDays > 90 {
		return &ThresholdValidationError{"cert_critical_days must be between 1 and 90"}
	}
	if t.CertCriticalDays >= t.CertWarningDays {
		return &ThresholdValidationError{"cert_critical_days must be less than cert_warning_days"}
	}
	if t.CertCheckIntervalHours < 1 || t.CertCheckIntervalHours > 168 {
		return &ThresholdValidationError{"cert_check_interval_hours must be between 1 and 168"}
	}

	// System resource thresholds
	if t.CPUWarningThresholdPercent < 50 || t.CPUWarningThresholdPercent > 99 {
		return &ThresholdValidationError{"cpu_warning_threshold_percent must be between 50 and 99"}
	}
	if t.CPUCriticalThresholdPercent < 60 || t.CPUCriticalThresholdPercent > 100 {
		return &ThresholdValidationError{"cpu_critical_threshold_percent must be between 60 and 100"}
	}
	if t.CPUCriticalThresholdPercent <= t.CPUWarningThresholdPercent {
		return &ThresholdValidationError{"cpu_critical_threshold_percent must be greater than cpu_warning_threshold_percent"}
	}

	if t.MemoryWarningThresholdPercent < 50 || t.MemoryWarningThresholdPercent > 99 {
		return &ThresholdValidationError{"memory_warning_threshold_percent must be between 50 and 99"}
	}
	if t.MemoryCriticalThresholdPercent < 60 || t.MemoryCriticalThresholdPercent > 100 {
		return &ThresholdValidationError{"memory_critical_threshold_percent must be between 60 and 100"}
	}
	if t.MemoryCriticalThresholdPercent <= t.MemoryWarningThresholdPercent {
		return &ThresholdValidationError{"memory_critical_threshold_percent must be greater than memory_warning_threshold_percent"}
	}

	if t.DiskWarningThresholdPercent < 50 || t.DiskWarningThresholdPercent > 99 {
		return &ThresholdValidationError{"disk_warning_threshold_percent must be between 50 and 99"}
	}
	if t.DiskCriticalThresholdPercent < 60 || t.DiskCriticalThresholdPercent > 100 {
		return &ThresholdValidationError{"disk_critical_threshold_percent must be between 60 and 100"}
	}
	if t.DiskCriticalThresholdPercent <= t.DiskWarningThresholdPercent {
		return &ThresholdValidationError{"disk_critical_threshold_percent must be greater than disk_warning_threshold_percent"}
	}

	// Security thresholds
	if t.BruteForceAttemptThreshold < 1 || t.BruteForceAttemptThreshold > 50 {
		return &ThresholdValidationError{"brute_force_attempt_threshold must be between 1 and 50"}
	}
	if t.BruteForceWindowMinutes < 1 || t.BruteForceWindowMinutes > 60 {
		return &ThresholdValidationError{"brute_force_window_minutes must be between 1 and 60"}
	}

	// General settings
	if t.NotificationCooldownMinutes < 1 || t.NotificationCooldownMinutes > 120 {
		return &ThresholdValidationError{"notification_cooldown_minutes must be between 1 and 120"}
	}

	validSeverities := map[string]bool{"info": true, "warning": true, "critical": true}
	if !validSeverities[t.MinSeverity] {
		return &ThresholdValidationError{"min_severity must be one of: info, warning, critical"}
	}

	// Escalation settings
	if t.EscalationTier2Count < 1 || t.EscalationTier2Count > 20 {
		return &ThresholdValidationError{"escalation_tier2_count must be between 1 and 20"}
	}
	if t.EscalationTier3Count < 2 || t.EscalationTier3Count > 30 {
		return &ThresholdValidationError{"escalation_tier3_count must be between 2 and 30"}
	}
	if t.EscalationTier3Count <= t.EscalationTier2Count {
		return &ThresholdValidationError{"escalation_tier3_count must be greater than escalation_tier2_count"}
	}
	if t.EscalationWindowMinutes < 5 || t.EscalationWindowMinutes > 60 {
		return &ThresholdValidationError{"escalation_window_minutes must be between 5 and 60"}
	}

	return nil
}

// ThresholdValidationError represents a threshold validation error
type ThresholdValidationError struct {
	Message string
}

func (e *ThresholdValidationError) Error() string {
	return e.Message
}
