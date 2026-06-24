package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SURICATA API HELPER FUNCTIONS
// ============================================================================
//
// This file contains helper utility functions for Suricata API handlers.
// Extracted from suricata_api_handlers.go for CLAUDE.md compliance.
//
// HELPER FUNCTIONS:
// - sendErrorResponse
// - generateRequestID
// - generateSessionID
// - convertConfigUpdateToMap

// ============================================================================
// RESPONSE HELPER FUNCTIONS
// ============================================================================

// sendErrorResponse sends standardized error response with CORS headers
func (g *Gateway) sendErrorResponse(w http.ResponseWriter, requestID string,
	statusCode int, errorCode string, message string, details string) {

	errorResp := ErrorResponse{
		Status:    "error",
		Code:      errorCode,
		Message:   message,
		Details:   details,
		RequestID: requestID,
	}

	// Set CORS headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(errorResp); err != nil {
		logger.Error("[Suricata API] Failed to encode error response: %v", err)
	}

	// Audit log: Error response
	logger.Error("[Suricata API] %s - %s: %s (Details: %s, RequestID: %s)",
		errorCode, message, details, requestID, requestID)
}

// ============================================================================
// UTILITY HELPER FUNCTIONS
// ============================================================================

// generateRequestID generates unique request ID for tracing
func generateRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID
		return fmt.Sprintf("req_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("req_%s", hex.EncodeToString(b))
}

// generateSessionID generates unique session ID for WebSocket streaming
func generateSessionID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID
		return fmt.Sprintf("session_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("session_%s", hex.EncodeToString(b))
}

// convertConfigUpdateToMap converts SuricataConfigUpdateRequest to map for WebSocket
func convertConfigUpdateToMap(req *SuricataConfigUpdateRequest) map[string]interface{} {
	data := make(map[string]interface{})

	if req.AutoBanEnabled != nil {
		data["auto_ban_enabled"] = *req.AutoBanEnabled
	}
	if req.AutoBanCritical != nil {
		data["auto_ban_critical"] = *req.AutoBanCritical
	}
	if req.AutoBanHigh != nil {
		data["auto_ban_high"] = *req.AutoBanHigh
	}
	if req.AutoBanMedium != nil {
		data["auto_ban_medium"] = *req.AutoBanMedium
	}
	if req.AutoBanLow != nil {
		data["auto_ban_low"] = *req.AutoBanLow
	}
	if req.BanDurationCritical != nil {
		data["ban_duration_critical"] = *req.BanDurationCritical
	}
	if req.BanDurationHigh != nil {
		data["ban_duration_high"] = *req.BanDurationHigh
	}
	if req.BanDurationMedium != nil {
		data["ban_duration_medium"] = *req.BanDurationMedium
	}
	if req.BanDurationLow != nil {
		data["ban_duration_low"] = *req.BanDurationLow
	}
	if req.AutoBanCategories != nil {
		data["auto_ban_categories"] = req.AutoBanCategories
	}
	if req.ThresholdCount != nil {
		data["threshold_count"] = *req.ThresholdCount
	}
	if req.ThresholdWindow != nil {
		data["threshold_window"] = *req.ThresholdWindow
	}
	if req.AutoUpdateEnabled != nil {
		data["auto_update_enabled"] = *req.AutoUpdateEnabled
	}
	if req.AutoUpdateFrequency != nil {
		data["auto_update_frequency"] = *req.AutoUpdateFrequency
	}
	if req.AutoUpdateHour != nil {
		data["auto_update_hour"] = *req.AutoUpdateHour
	}
	if req.AutoUpdateMinute != nil {
		data["auto_update_minute"] = *req.AutoUpdateMinute
	}
	if req.RespectCrowdSecWhitelist != nil {
		data["respect_crowdsec_whitelist"] = *req.RespectCrowdSecWhitelist
	}
	if req.EnableETOpen != nil {
		data["enable_et_open"] = *req.EnableETOpen
	}
	if req.EnableETProapi != nil {
		data["enable_et_pro"] = *req.EnableETProapi
	}

	return data
}
