package main

import (
	"context"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"

	"github.com/gorilla/mux"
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

	var stats []CategoryStats
	var err error

	switch source {
	case "crowdsec":
		stats, err = g.getTopCategoriesCrowdSec(agentID, limit)
	case "suricata":
		stats, err = g.getTopCategoriesSuricata(agentID, limit)
	default: // consolidated
		stats, err = g.getTopCategoriesConsolidated(agentID, limit)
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
func (g *Gateway) getTopCategoriesConsolidated(agentID string, limit int) ([]CategoryStats, error) {
	query := `
		WITH combined_categories AS (
			-- CrowdSec decisions
			SELECT
				threat_category_id,
				threat_category_name,
				threat_domain,
				threat_severity,
				COUNT(*) as count
			FROM crowdsec_decisions
			WHERE agent_id = $1
			  AND is_active = true
			  AND threat_category_id IS NOT NULL
			GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity

			UNION ALL

			-- Suricata alerts
			SELECT
				threat_category_id,
				threat_category_name,
				threat_domain,
				threat_severity,
				COUNT(*) as count
			FROM suricata_alerts
			WHERE agent_id = $1
			  AND threat_category_id IS NOT NULL
			  AND timestamp >= NOW() - INTERVAL '24 hours'
			GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		)
		SELECT
			threat_category_id,
			threat_category_name,
			threat_domain,
			threat_severity,
			SUM(count)::int as total_count
		FROM combined_categories
		GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		ORDER BY total_count DESC
		LIMIT $2`

	rows, err := g.dbManager.GetDB().QueryContext(context.Background(), query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows)

	return scanCategoryStats(rows)
}

// getTopCategoriesCrowdSec returns top categories from CrowdSec decisions only
func (g *Gateway) getTopCategoriesCrowdSec(agentID string, limit int) ([]CategoryStats, error) {
	query := `
		SELECT
			threat_category_id,
			threat_category_name,
			threat_domain,
			threat_severity,
			COUNT(*)::int as count
		FROM crowdsec_decisions
		WHERE agent_id = $1
		  AND is_active = true
		  AND threat_category_id IS NOT NULL
		GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		ORDER BY count DESC
		LIMIT $2`

	rows, err := g.dbManager.GetDB().QueryContext(context.Background(), query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows)

	return scanCategoryStats(rows)
}

// getTopCategoriesSuricata returns top categories from Suricata alerts only (last 24h)
func (g *Gateway) getTopCategoriesSuricata(agentID string, limit int) ([]CategoryStats, error) {
	query := `
		SELECT
			threat_category_id,
			threat_category_name,
			threat_domain,
			threat_severity,
			COUNT(*)::int as count
		FROM suricata_alerts
		WHERE agent_id = $1
		  AND threat_category_id IS NOT NULL
		  AND timestamp >= NOW() - INTERVAL '24 hours'
		GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		ORDER BY count DESC
		LIMIT $2`

	rows, err := g.dbManager.GetDB().QueryContext(context.Background(), query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows)

	return scanCategoryStats(rows)
}
