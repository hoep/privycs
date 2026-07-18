package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// TAXONOMY API LEGACY HANDLERS
// ============================================================================
//
// Legacy Gateway-based handlers for threat category statistics.
// Retained for backward compatibility with existing frontend code.
// Extracted from taxonomy_api_handlers.go for Clean Architecture compliance.
//
// DEPRECATION NOTICE:
// These endpoints use older Gateway-based pattern.
// New implementations should use TaxonomyAPIHandler pattern instead.
//
// COMPLIANCE (CLAUDE.md):
// - File size <400 lines for maintainability
// - Parameterized queries
// - Proper error handling
// - Max function complexity: <50 lines

// ============================================================================
// LEGACY CATEGORY STATISTICS ENDPOINTS
// ============================================================================

// handleGetTopCategories returns top N threat categories by count
// Supports filtering by source: consolidated (default), crowdsec, suricata
// LEGACY: Gateway-based handler, use TaxonomyAPIHandler pattern for new endpoints
func (g *Gateway) handleGetTopCategories(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse query parameters
	source := r.URL.Query().Get("source") // consolidated, crowdsec, suricata
	if source == "" {
		source = "consolidated"
	}

	limit := 6 // Top 6 categories

	// Lookback window in days. Default 7 (the old hardcoded 24h buried all but the
	// last day). Clamp to a sane [1, 365].
	windowDays := 7
	if v := r.URL.Query().Get("days"); v != "" {
		if n, perr := strconv.Atoi(v); perr == nil && n >= 1 && n <= 365 {
			windowDays = n
		}
	}

	var stats []CategoryStats
	var err error

	switch source {
	case "crowdsec":
		stats, err = g.getTopCategoriesCrowdSec(agentID, limit, windowDays)
	case "suricata":
		stats, err = g.getTopCategoriesSuricata(agentID, limit, windowDays)
	default: // consolidated
		stats, err = g.getTopCategoriesConsolidated(agentID, limit, windowDays)
	}

	if err != nil {
		logger.Error("Failed to get top categories (source=%s): %v", source, err)
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Failed to get category statistics",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"categories": stats,
		"source":     source,
		"limit":      limit,
	})
}

// ============================================================================
// LEGACY DATA RETRIEVAL FUNCTIONS
// ============================================================================

// getTopCategoriesConsolidated returns top categories from all sources combined
func (g *Gateway) getTopCategoriesConsolidated(agentID string, limit, windowDays int) ([]CategoryStats, error) {
	rows, err := repository.NewTaxonomyLegacySQL(g.dbManager.GetDB()).ListTopCategoriesCombinedRows(context.Background(), agentID, limit, windowDays)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows)

	return scanCategoryStats(rows)
}

// getTopCategoriesCrowdSec returns top categories from CrowdSec decisions only
func (g *Gateway) getTopCategoriesCrowdSec(agentID string, limit, windowDays int) ([]CategoryStats, error) {
	rows, err := repository.NewTaxonomyLegacySQL(g.dbManager.GetDB()).ListTopCategoriesCrowdSecRows(context.Background(), agentID, limit, windowDays)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows)

	return scanCategoryStats(rows)
}

// getTopCategoriesSuricata returns top categories from Suricata alerts only
func (g *Gateway) getTopCategoriesSuricata(agentID string, limit, windowDays int) ([]CategoryStats, error) {
	rows, err := repository.NewTaxonomyLegacySQL(g.dbManager.GetDB()).ListTopCategoriesSuricataRows(context.Background(), agentID, limit, windowDays)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows)

	return scanCategoryStats(rows)
}
