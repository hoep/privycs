package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/dataretention/infrastructure/persistence"
)

// ============================================================================
// SECURITY METRICS HTTP API ENDPOINTS (Gateway)
// ============================================================================
//
// This file implements HTTP REST API endpoints for querying security metrics.
//
// ENDPOINTS:
// GET /api/v1/security-metrics/latest/{agent_id}
// GET /api/v1/security-metrics/history/{agent_id}
// GET /api/v1/security-metrics/source-specific/{agent_id}/{source}
//
// COMPLIANCE: CLAUDE.md
// - Parameterized queries
// - Comprehensive error handling
// - Proper HTTP status codes
// - Max function complexity: <50 lines

// RegisterSecurityMetricsRoutes registers security metrics API routes
func (g *Gateway) RegisterSecurityMetricsRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/security-metrics/latest/{agent_id}", g.handleGetLatestMetrics).Methods("GET")
	router.HandleFunc("/api/v1/security-metrics/history/{agent_id}", g.handleGetMetricsHistory).Methods("GET")
	router.HandleFunc("/api/v1/security-metrics/source-specific/{agent_id}/{source}", g.handleGetSourceSpecific).Methods("GET")
	router.HandleFunc("/api/v1/security-metrics/ban-statistics/{agent_id}", g.handleGetBanStatistics).Methods("GET")
	router.HandleFunc("/api/v1/security-metrics/ban-release-statistics/{agent_id}", g.handleGetBanReleaseStatistics).Methods("GET")

	log.Printf("[INFO] Registered security metrics API routes")
}

// handleGetLatestMetrics returns the most recent metrics for an agent
func (g *Gateway) handleGetLatestMetrics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Optional source filter
	source := r.URL.Query().Get("source") // "crowdsec" or "suricata"

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	metrics, err := repo.GetLatestCommonMetrics(ctx, agentID, source)
	if err != nil {
		log.Printf("[ERROR] Failed to get latest metrics for %s: %v", agentID, err)
		http.Error(w, "Failed to retrieve metrics", http.StatusInternalServerError)
		return
	}

	if metrics == nil {
		http.Error(w, "No metrics found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(metrics)
}

// handleGetMetricsHistory returns metrics history within a time range
// Automatically uses adaptive table selection when cleanup is enabled
// Use ?adaptive=false to force raw tables (for debugging/testing)
func (g *Gateway) handleGetMetricsHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Query parameters
	source := r.URL.Query().Get("source")           // Optional: "crowdsec" or "suricata"
	fromStr := r.URL.Query().Get("from")            // Required: RFC3339 timestamp
	toStr := r.URL.Query().Get("to")                // Required: RFC3339 timestamp
	adaptiveParam := r.URL.Query().Get("adaptive")  // Optional: "false" to disable adaptive

	if fromStr == "" || toStr == "" {
		http.Error(w, "Missing required parameters: from, to", http.StatusBadRequest)
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		http.Error(w, "Invalid 'from' timestamp format (use RFC3339)", http.StatusBadRequest)
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		http.Error(w, "Invalid 'to' timestamp format (use RFC3339)", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Check if adaptive should be used
	useAdaptive := g.shouldUseAdaptive(ctx, adaptiveParam)

	if useAdaptive {
		log.Printf("[DEBUG] Using adaptive table selection for agent=%s, from=%s, to=%s",
			agentID, from.Format(time.RFC3339), to.Format(time.RFC3339))
		g.handleAdaptiveMetricsHistory(w, r, ctx, agentID, source, from, to)
		return
	}

	// Standard behavior - always use raw tables
	log.Printf("[DEBUG] Using raw tables for agent=%s (adaptive disabled)", agentID)
	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	history, err := repo.GetCommonMetricsHistory(ctx, agentID, source, from, to)
	if err != nil {
		log.Printf("[ERROR] Failed to get metrics history for %s: %v", agentID, err)
		http.Error(w, "Failed to retrieve metrics history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"source":   source,
		"from":     from,
		"to":       to,
		"count":    len(history),
		"metrics":  history,
	})
}

// handleGetSourceSpecific returns source-specific metrics (full JSONB data)
func (g *Gateway) handleGetSourceSpecific(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	source := vars["source"]

	// Validate source
	if source != "crowdsec" && source != "suricata" {
		http.Error(w, "Invalid source (must be 'crowdsec' or 'suricata')", http.StatusBadRequest)
		return
	}

	// Query parameters
	fromStr := r.URL.Query().Get("from") // Required
	toStr := r.URL.Query().Get("to")     // Required

	if fromStr == "" || toStr == "" {
		http.Error(w, "Missing required parameters: from, to", http.StatusBadRequest)
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		http.Error(w, "Invalid 'from' timestamp format (use RFC3339)", http.StatusBadRequest)
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		http.Error(w, "Invalid 'to' timestamp format (use RFC3339)", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	metrics, err := repo.GetSourceSpecificMetrics(ctx, agentID, source, from, to)
	if err != nil {
		log.Printf("[ERROR] Failed to get source-specific metrics for %s/%s: %v", agentID, source, err)
		http.Error(w, "Failed to retrieve source-specific metrics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"source":   source,
		"from":     from,
		"to":       to,
		"count":    len(metrics),
		"metrics":  metrics,
	})
}

// handleGetBanStatistics returns ban creation statistics from actual ban tables
func (g *Gateway) handleGetBanStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Query parameters
	fromStr := r.URL.Query().Get("from")     // Required: RFC3339 timestamp
	toStr := r.URL.Query().Get("to")         // Required: RFC3339 timestamp
	interval := r.URL.Query().Get("interval") // Required: "minute", "hour", "day"

	if fromStr == "" || toStr == "" || interval == "" {
		http.Error(w, "Missing required parameters: from, to, interval", http.StatusBadRequest)
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		http.Error(w, "Invalid 'from' timestamp format (use RFC3339)", http.StatusBadRequest)
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		http.Error(w, "Invalid 'to' timestamp format (use RFC3339)", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	stats, err := repo.GetBanStatistics(ctx, agentID, from, to, interval)
	if err != nil {
		log.Printf("[ERROR] Failed to get ban statistics for %s: %v", agentID, err)
		http.Error(w, "Failed to retrieve ban statistics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"from":     from,
		"to":       to,
		"interval": interval,
		"count":    len(stats),
		"statistics": stats,
	})
}

// handleGetBanReleaseStatistics returns ban release/expiration statistics from actual ban tables
func (g *Gateway) handleGetBanReleaseStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Query parameters
	fromStr := r.URL.Query().Get("from")     // Required: RFC3339 timestamp
	toStr := r.URL.Query().Get("to")         // Required: RFC3339 timestamp
	interval := r.URL.Query().Get("interval") // Required: "minute", "hour", "day"

	if fromStr == "" || toStr == "" || interval == "" {
		http.Error(w, "Missing required parameters: from, to, interval", http.StatusBadRequest)
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		http.Error(w, "Invalid 'from' timestamp format (use RFC3339)", http.StatusBadRequest)
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		http.Error(w, "Invalid 'to' timestamp format (use RFC3339)", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	stats, err := repo.GetBanReleaseStatistics(ctx, agentID, from, to, interval)
	if err != nil {
		log.Printf("[ERROR] Failed to get ban release statistics for %s: %v", agentID, err)
		http.Error(w, "Failed to retrieve ban release statistics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"from":     from,
		"to":       to,
		"interval": interval,
		"count":    len(stats),
		"statistics": stats,
	})
}

// ============================================================================
// ADAPTIVE TABLE SELECTION HANDLERS
// ============================================================================

// shouldUseAdaptive determines if adaptive table selection should be used
// Logic:
// - If adaptive=false explicitly set: return false (force raw tables)
// - Otherwise: check if cleanup is enabled in retention config
// - If cleanup enabled: return true (automatic adaptive)
// - If cleanup disabled: return false (use raw tables)
func (g *Gateway) shouldUseAdaptive(ctx context.Context, adaptiveParam string) bool {
	// Explicit opt-out
	if adaptiveParam == "false" {
		log.Printf("[DEBUG] Adaptive explicitly disabled via parameter")
		return false
	}

	// Check retention config
	retentionConfigRepo := persistence.NewPostgresRetentionConfigRepository(g.dbManager.GetDB())
	config, err := retentionConfigRepo.GetActive(ctx)
	if err != nil {
		log.Printf("[WARN] Failed to get retention config, defaulting to raw tables: %v", err)
		return false
	}

	// If cleanup enabled, use adaptive automatically
	if config.CleanupEnabled {
		log.Printf("[DEBUG] Cleanup enabled (dry_run=%v) - using adaptive table selection", config.DryRun)
		return true
	}

	log.Printf("[DEBUG] Cleanup disabled - using raw tables")
	return false
}

// handleAdaptiveMetricsHistory handles adaptive table selection for metrics history
func (g *Gateway) handleAdaptiveMetricsHistory(w http.ResponseWriter, r *http.Request, ctx context.Context, agentID, source string, from, to time.Time) {
	// Create retention config repository
	retentionConfigRepo := persistence.NewPostgresRetentionConfigRepository(g.dbManager.GetDB())

	// Create adaptive repository
	adaptiveRepo := NewAdaptiveSecurityMetricsRepository(g.dbManager.GetDB(), retentionConfigRepo)

	// Query with adaptive table selection
	var agentIDPtr *string
	if agentID != "" && agentID != "all" {
		agentIDPtr = &agentID
	}

	var sourcePtr *string
	if source != "" {
		sourcePtr = &source
	}

	data, selection, err := adaptiveRepo.GetSecurityMetricsCommon(ctx, from, to, agentIDPtr, sourcePtr)
	if err != nil {
		log.Printf("[ERROR] Adaptive metrics history failed: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return with metadata
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"source":   source,
		"from":     from,
		"to":       to,
		"count":    len(data),
		"metrics":  data,
		"metadata": map[string]interface{}{
			"table_name":   selection.TableName,
			"table_type":   string(selection.TableType),
			"granularity":  selection.Granularity,
			"available":    selection.Available,
			"reason":       selection.Reason,
		},
		"time_range": map[string]interface{}{
			"start":    from,
			"end":      to,
			"duration": to.Sub(from).String(),
		},
	})

	log.Printf("[INFO] Adaptive metrics history: agent=%s, table=%s, type=%s, rows=%d",
		agentID, selection.TableName, selection.TableType, len(data))
}
