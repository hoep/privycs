package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// handleThreatIntelLookup handles single IP threat intelligence lookup
// GET /api/v1/admin/threat-intel/lookup?ip={ip}
func (g *Gateway) handleThreatIntelLookup(w http.ResponseWriter, r *http.Request) {
	ip := r.URL.Query().Get("ip")
	if ip == "" {
		respondWithError(w, http.StatusBadRequest, "IP address is required", nil)
		return
	}

	// Trim whitespace
	ip = strings.TrimSpace(ip)

	result, err := g.threatIntelService.Lookup(r.Context(), ip)
	if err != nil {
		// Check if it's a configuration error vs lookup error
		if errors.Is(err, errThreatIntelNotConfigured) {
			w.Header().Set("Content-Type", "application/json")
			g.respondJSON(w, map[string]interface{}{
				"success":       false,
				"error":         err.Error(),
				"is_configured": false,
			})
			return
		}
		if strings.Contains(err.Error(), "private IP") {
			respondWithError(w, http.StatusBadRequest, err.Error(), err)
			return
		}
		respondWithError(w, http.StatusBadGateway, "Lookup failed: "+err.Error(), err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	// Convert to frontend-compatible format with snake_case JSON
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"data":    result.ToFrontend(),
	})
}

// handleThreatIntelBatchLookup handles batch IP threat intelligence lookup
// POST /api/v1/admin/threat-intel/batch-lookup
// Uses efficient parallel processing with caching
func (g *Gateway) handleThreatIntelBatchLookup(w http.ResponseWriter, r *http.Request) {
	var req ThreatIntelBatchLookupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if len(req.IPs) == 0 {
		respondWithError(w, http.StatusBadRequest, "At least one IP address is required", nil)
		return
	}

	// Increased limit for bulk preloading (e.g., ban lists)
	if len(req.IPs) > 100 {
		respondWithError(w, http.StatusBadRequest, "Maximum 100 IPs per batch request", nil)
		return
	}

	// Use the efficient BulkLookup function
	bulkResult := g.threatIntelService.BulkLookup(r.Context(), req.IPs)

	// Convert results to frontend-compatible format
	frontendResults := make(map[string]*FrontendThreatIntelResult)
	for ip, result := range bulkResult.Results {
		frontendResults[ip] = result.ToFrontend()
	}

	// Build response with statistics
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":      len(frontendResults) > 0 || bulkResult.FromCache > 0,
		"results":      frontendResults,
		"from_cache":   bulkResult.FromCache,
		"from_api":     bulkResult.FromAPI,
		"skipped":      bulkResult.Skipped,
		"skipped_ips":  bulkResult.SkippedIPs,
		"rate_limited": bulkResult.RateLimited,
		"total":        len(frontendResults),
	})
}

// handleGetThreatIntelSettings returns current threat intel settings
// GET /api/v1/admin/threat-intel/settings
func (g *Gateway) handleGetThreatIntelSettings(w http.ResponseWriter, r *http.Request) {
	settings := g.threatIntelService.RedactedSettings()

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"settings": settings,
	})
}

// handleUpdateThreatIntelSettings updates threat intel settings
// PUT /api/v1/admin/threat-intel/settings
func (g *Gateway) handleUpdateThreatIntelSettings(w http.ResponseWriter, r *http.Request) {
	var req ThreatIntelSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate cache TTL if provided
	if req.CacheTTLHours != nil && (*req.CacheTTLHours < 1 || *req.CacheTTLHours > 168) {
		respondWithError(w, http.StatusBadRequest, "Cache TTL must be between 1 and 168 hours", nil)
		return
	}

	if err := g.threatIntelService.UpdateSettings(r.Context(), &req); err != nil {
		logger.Error("[ThreatIntel] Failed to update settings: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update settings", nil)
		return
	}

	settings := g.threatIntelService.RedactedSettings()
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"message":  "Settings updated successfully",
		"settings": settings,
	})
}

// handleThreatIntelStatus returns current status of threat intel services
// GET /api/v1/admin/threat-intel/status
func (g *Gateway) handleThreatIntelStatus(w http.ResponseWriter, r *http.Request) {
	status := g.threatIntelService.GetStatus()

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"status":  status,
	})
}

// handleClearThreatIntelCache clears the threat intel cache
// DELETE /api/v1/admin/threat-intel/cache
func (g *Gateway) handleClearThreatIntelCache(w http.ResponseWriter, r *http.Request) {
	if err := g.threatIntelService.ClearCache(r.Context()); err != nil {
		logger.Error("[ThreatIntel] Failed to clear cache: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to clear cache", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Cache cleared successfully",
	})
}

// handleTestThreatIntelConnection tests API connectivity
// POST /api/v1/admin/threat-intel/test
func (g *Gateway) handleTestThreatIntelConnection(w http.ResponseWriter, r *http.Request) {
	// Use a known test IP (Google DNS)
	testIP := "8.8.8.8"

	result, err := g.threatIntelService.TestServices(r.Context(), testIP)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
			"test_ip": testIP,
		})
		return
	}

	// Convert to frontend format
	frontendResult := result.ToFrontend()

	// Build service results with frontend-compatible data
	serviceResults := map[string]interface{}{}

	for service, answer := range map[string]struct {
		queried bool
		data    interface{}
	}{
		"abuseipdb": {result.AbuseIPDBQueried, frontendResult.AbuseIPDB},
		"greynoise": {result.GreyNoiseQueried, frontendResult.GreyNoise},
		"otx":       {result.OTXQueried, frontendResult.OTX},
	} {
		if answer.queried {
			serviceResults[service] = map[string]interface{}{"success": true, "data": answer.data}
		} else if reason := result.ServiceErrors[service]; reason != "" {
			serviceResults[service] = map[string]interface{}{"success": false, "error": reason}
		}
	}

	response := map[string]interface{}{
		"success":         len(result.ServiceErrors) == 0,
		"test_ip":         testIP,
		"risk_score":      frontendResult.RiskScore,
		"risk_level":      frontendResult.RiskLevel,
		"threat_summary":  frontendResult.ThreatSummary,
		"service_results": serviceResults,
	}
	if len(result.ServiceErrors) > 0 {
		response["error"] = serviceErrorText(result.ServiceErrors)
	}
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}
