package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/dataretention/infrastructure/persistence"
)

// ============================================================================
// SECURITY METRICS HTTP API ENDPOINTS (Gateway)
// ============================================================================
//
// This file implements HTTP REST API endpoints for querying security metrics.
//
// ENDPOINTS (ALL REQUIRE AUTHENTICATION):
// GET /api/v1/security-metrics/latest/{agent_id}
// GET /api/v1/security-metrics/history/{agent_id}
// GET /api/v1/security-metrics/source-specific/{agent_id}/{source}
// GET /api/v1/security-metrics/ban-statistics/{agent_id}
// GET /api/v1/security-metrics/ban-release-statistics/{agent_id}
//
// COMPLIANCE: CLAUDE.md
// - ALL endpoints require authentication (RequireAdmin middleware)
// - Full middleware chain: CORS + SecurityHeaders + Logging + Authentication
// - Parameterized queries
// - Comprehensive error handling
// - Proper HTTP status codes
// - Max function complexity: <50 lines

// RegisterSecurityMetricsRoutes registers security metrics API routes with authentication
func (g *Gateway) RegisterSecurityMetricsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/security-metrics/latest/{agent_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetLatestMetrics))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/security-metrics/history/{agent_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetMetricsHistory))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/security-metrics/source-specific/{agent_id}/{source}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetSourceSpecific))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/security-metrics/ban-statistics/{agent_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetBanStatistics))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/security-metrics/ban-release-statistics/{agent_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetBanReleaseStatistics))))).Methods("GET", "OPTIONS")

	logger.Info("Registered security metrics API routes with authentication (5 endpoints)")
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
		logger.Error("Failed to get latest metrics for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve metrics", nil)
		return
	}

	if metrics == nil {
		respondWithError(w, http.StatusNotFound, "No metrics found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(metrics)
}

// handleGetMetricsHistory returns metrics history within a time range
// Automatically uses adaptive table selection when cleanup is enabled
// Use ?adaptive=false to force raw tables (for debugging/testing)
// handleGetMetricsHistory returns metrics history within a time range
// Refactored for reduced function length (<50 lines) via helper functions
func (g *Gateway) handleGetMetricsHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse time range parameters
	timeParams, err := parseTimeRangeParams(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Check if adaptive should be used
	adaptiveParam := r.URL.Query().Get("adaptive")
	if g.shouldUseAdaptive(ctx, adaptiveParam) {
		logger.Debug("Using adaptive table selection for agent=%s", agentID)
		req := AdaptiveMetricsRequest{
			Ctx:      ctx,
			AgentID:  agentID,
			Source:   timeParams.Source,
			From:     timeParams.From,
			To:       timeParams.To,
			Response: w,
			Request:  r,
		}
		g.handleAdaptiveMetricsHistory(req)
		return
	}

	// Standard behavior - use raw tables
	logger.Debug("Using raw tables for agent=%s (adaptive disabled)", agentID)
	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	history, err := repo.GetCommonMetricsHistory(ctx, agentID, timeParams.Source, timeParams.From, timeParams.To)
	if err != nil {
		logger.Error("Failed to get metrics history for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve metrics history", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"source":   timeParams.Source,
		"from":     timeParams.From,
		"to":       timeParams.To,
		"count":    len(history),
		"metrics":  history,
	})
}

// handleGetSourceSpecific returns source-specific metrics (full JSONB data)
// Refactored for reduced function length (<50 lines) via helper functions
func (g *Gateway) handleGetSourceSpecific(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	source := vars["source"]

	// Validate source
	if source != "crowdsec" && source != "suricata" {
		respondWithError(w, http.StatusBadRequest, "Invalid source (must be 'crowdsec' or 'suricata')", nil)
		return
	}

	// Parse time range parameters
	timeParams, err := parseTimeRangeParams(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	metrics, err := repo.GetSourceSpecificMetrics(ctx, agentID, source, timeParams.From, timeParams.To)
	if err != nil {
		logger.Error("Failed to get source-specific metrics for %s/%s: %v", agentID, source, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve source-specific metrics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"source":   source,
		"from":     timeParams.From,
		"to":       timeParams.To,
		"count":    len(metrics),
		"metrics":  metrics,
	})
}

// handleGetBanStatistics returns ban creation statistics from actual ban tables
func (g *Gateway) handleGetBanStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Query parameters
	fromStr := r.URL.Query().Get("from")      // Required: RFC3339 timestamp
	toStr := r.URL.Query().Get("to")          // Required: RFC3339 timestamp
	interval := r.URL.Query().Get("interval") // Required: "minute", "hour", "day"

	if fromStr == "" || toStr == "" || interval == "" {
		respondWithError(w, http.StatusBadRequest, "Missing required parameters: from, to, interval", nil)
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid 'from' timestamp format (use RFC3339)", nil)
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid 'to' timestamp format (use RFC3339)", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	stats, err := repo.GetBanStatistics(ctx, agentID, from, to, interval)
	if err != nil {
		logger.Error("Failed to get ban statistics for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve ban statistics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id":   agentID,
		"from":       from,
		"to":         to,
		"interval":   interval,
		"count":      len(stats),
		"statistics": stats,
	})
}

// handleGetBanReleaseStatistics returns ban release/expiration statistics from actual ban tables
func (g *Gateway) handleGetBanReleaseStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Query parameters
	fromStr := r.URL.Query().Get("from")      // Required: RFC3339 timestamp
	toStr := r.URL.Query().Get("to")          // Required: RFC3339 timestamp
	interval := r.URL.Query().Get("interval") // Required: "minute", "hour", "day"

	if fromStr == "" || toStr == "" || interval == "" {
		respondWithError(w, http.StatusBadRequest, "Missing required parameters: from, to, interval", nil)
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid 'from' timestamp format (use RFC3339)", nil)
		return
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid 'to' timestamp format (use RFC3339)", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := NewSecurityMetricsRepository(g.dbManager.GetDB)
	stats, err := repo.GetBanReleaseStatistics(ctx, agentID, from, to, interval)
	if err != nil {
		logger.Error("Failed to get ban release statistics for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve ban release statistics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id":   agentID,
		"from":       from,
		"to":         to,
		"interval":   interval,
		"count":      len(stats),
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
		logger.Debug("Adaptive explicitly disabled via parameter")
		return false
	}

	// Check retention config. Tolerate a nil dbManager / nil *sql.DB (e.g. unit
	// tests that exercise the parameter logic without a database): default to
	// raw tables rather than dereferencing a nil receiver.
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		logger.Warning("Database not available, defaulting to raw tables")
		return false
	}
	retentionConfigRepo := persistence.NewPostgresRetentionConfigRepository(g.dbManager.GetDB())
	config, err := retentionConfigRepo.GetActive(ctx)
	if err != nil {
		logger.Warning("Failed to get retention config, defaulting to raw tables: %v", err)
		return false
	}

	// If cleanup enabled, use adaptive automatically
	if config.CleanupEnabled {
		logger.Debug("Cleanup enabled (dry_run=%v) - using adaptive table selection", config.DryRun)
		return true
	}

	logger.Debug("Cleanup disabled - using raw tables")
	return false
}

// handleAdaptiveMetricsHistory handles adaptive table selection for metrics history
// Refactored to use struct pattern (7 parameters → 1 struct) for CLAUDE.md compliance
func (g *Gateway) handleAdaptiveMetricsHistory(req AdaptiveMetricsRequest) {
	// Create repositories
	retentionConfigRepo := persistence.NewPostgresRetentionConfigRepository(g.dbManager.GetDB())
	adaptiveRepo := repository.NewAdaptiveSecurityMetricsRepository(g.dbManager.GetDB(), retentionConfigRepo)

	// Convert parameters to pointers for repository
	var agentIDPtr *string
	if req.AgentID != "" && req.AgentID != "all" {
		agentIDPtr = &req.AgentID
	}

	var sourcePtr *string
	if req.Source != "" {
		sourcePtr = &req.Source
	}

	// Query with adaptive table selection
	data, selection, err := adaptiveRepo.GetSecurityMetricsCommon(req.Ctx, req.From, req.To, agentIDPtr, sourcePtr)
	if err != nil {
		logger.Error("Adaptive metrics history failed: %v", err)
		respondWithError(req.Response, http.StatusInternalServerError, "Adaptive metrics history failed", err)
		return
	}

	// Return with metadata
	req.Response.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(req.Response).Encode(map[string]interface{}{
		"agent_id": req.AgentID,
		"source":   req.Source,
		"from":     req.From,
		"to":       req.To,
		"count":    len(data),
		"metrics":  data,
		"metadata": map[string]interface{}{
			"table_name":  selection.TableName,
			"table_type":  string(selection.TableType),
			"granularity": selection.Granularity,
			"available":   selection.Available,
			"reason":      selection.Reason,
		},
		"time_range": map[string]interface{}{
			"start":    req.From,
			"end":      req.To,
			"duration": req.To.Sub(req.From).String(),
		},
	})

	logger.Info("Adaptive metrics history: agent=%s, table=%s, type=%s, rows=%d",
		req.AgentID, selection.TableName, selection.TableType, len(data))
}

// ============================================================================
// HELPER FUNCTIONS AND TYPES (Complexity Reduction)
// ============================================================================

// TimeRangeParams holds parsed time range parameters
type TimeRangeParams struct {
	From   time.Time
	To     time.Time
	Source string
}

// AdaptiveMetricsRequest encapsulates parameters for adaptive metrics query
// Reduces function parameter count from 7 to 2 (struct pattern)
type AdaptiveMetricsRequest struct {
	Ctx      context.Context
	AgentID  string
	Source   string
	From     time.Time
	To       time.Time
	Response http.ResponseWriter
	Request  *http.Request
}

// parseTimeRangeParams extracts and validates time range parameters from request
// Reduces function length and code duplication
func parseTimeRangeParams(r *http.Request) (*TimeRangeParams, error) {
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	if fromStr == "" || toStr == "" {
		return nil, fmt.Errorf("missing required parameters: from, to")
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		return nil, fmt.Errorf("invalid 'from' timestamp format (use RFC3339)")
	}

	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		return nil, fmt.Errorf("invalid 'to' timestamp format (use RFC3339)")
	}

	return &TimeRangeParams{
		From:   from,
		To:     to,
		Source: r.URL.Query().Get("source"),
	}, nil
}
