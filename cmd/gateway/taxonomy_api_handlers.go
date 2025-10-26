package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// THREAT TAXONOMY API HANDLERS
// ============================================================================
//
// HTTP API endpoints for unified threat taxonomy system.
// Gateway-only component (Agent does NOT call these endpoints).
//
// COMPLIANCE (CLAUDE.md):
// - Input validation and sanitization
// - SQL injection prevention via parameterized queries
// - No hardcoded values
// - Rate limiting applied via middleware
// - CORS headers for frontend access

// TaxonomyAPIHandler provides HTTP handlers for taxonomy endpoints
type TaxonomyAPIHandler struct {
	getDB func() *sql.DB
	repo  *TaxonomyRepository
}

// NewTaxonomyAPIHandler creates handler with DB connection provider
func NewTaxonomyAPIHandler(getDB func() *sql.DB) *TaxonomyAPIHandler {
	return &TaxonomyAPIHandler{
		getDB: getDB,
		repo:  NewTaxonomyRepository(getDB),
	}
}

// ============================================================================
// DOMAIN ENDPOINTS
// ============================================================================

// HandleGetDomains returns all threat domains with counts
// GET /api/v1/taxonomy/domains?agent_id={agent_id}
func (h *TaxonomyAPIHandler) HandleGetDomains(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Extract agent_id from query parameters
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		http.Error(w, `{"error":"agent_id is required"}`, http.StatusBadRequest)
		return
	}

	// Input sanitization - agentID should be alphanumeric with hyphens
	if !isValidAgentID(agentID) {
		http.Error(w, `{"error":"invalid agent_id format"}`, http.StatusBadRequest)
		return
	}

	domains, err := h.repo.GetAllDomains(ctx, agentID)
	if err != nil {
		log.Printf("[ERROR] Failed to get domains for agent %s: %v", agentID, err)
		http.Error(w, `{"error":"failed to retrieve threat domains"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"domains": domains,
		"count":   len(domains),
	}); err != nil {
		log.Printf("[ERROR] Failed to encode domains response: %v", err)
	}
}

// HandleGetDomainStatistics returns statistics for a specific domain
// GET /api/v1/taxonomy/domains/{domain}?agent_id={agent_id}
func (h *TaxonomyAPIHandler) HandleGetDomainStatistics(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Extract domain from URL path
	vars := mux.Vars(r)
	domain := vars["domain"]
	if domain == "" {
		http.Error(w, `{"error":"domain is required"}`, http.StatusBadRequest)
		return
	}

	// Extract agent_id from query parameters
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		http.Error(w, `{"error":"agent_id is required"}`, http.StatusBadRequest)
		return
	}

	// Input sanitization
	if !isValidAgentID(agentID) {
		http.Error(w, `{"error":"invalid agent_id format"}`, http.StatusBadRequest)
		return
	}

	// Validate domain name (must be one of the 6 valid domains)
	validDomains := map[string]bool{
		"RECONNAISSANCE":           true,
		"UNAUTHORIZED ACCESS":      true,
		"EXECUTION & EXPLOITATION": true,
		"COMMAND & CONTROL":        true,
		"EXFILTRATION & IMPACT":    true,
		"POLICY & REPUTATION":      true,
	}
	if !validDomains[domain] {
		http.Error(w, `{"error":"invalid domain name"}`, http.StatusBadRequest)
		return
	}

	stats, err := h.repo.GetDomainStatistics(ctx, agentID, domain)
	if err != nil {
		log.Printf("[ERROR] Failed to get domain statistics for %s (agent %s): %v", domain, agentID, err)
		http.Error(w, `{"error":"failed to retrieve domain statistics"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if err := json.NewEncoder(w).Encode(stats); err != nil {
		log.Printf("[ERROR] Failed to encode domain statistics response: %v", err)
	}
}

// ============================================================================
// CATEGORY ENDPOINTS
// ============================================================================

// HandleGetCategories returns all categories for a specific domain
// GET /api/v1/taxonomy/categories?domain={domain}
func (h *TaxonomyAPIHandler) HandleGetCategories(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Extract domain from query parameters
	domain := r.URL.Query().Get("domain")
	if domain == "" {
		http.Error(w, `{"error":"domain is required"}`, http.StatusBadRequest)
		return
	}

	// Validate domain name
	validDomains := map[string]bool{
		"RECONNAISSANCE":           true,
		"UNAUTHORIZED ACCESS":      true,
		"EXECUTION & EXPLOITATION": true,
		"COMMAND & CONTROL":        true,
		"EXFILTRATION & IMPACT":    true,
		"POLICY & REPUTATION":      true,
	}
	if !validDomains[domain] {
		http.Error(w, `{"error":"invalid domain name"}`, http.StatusBadRequest)
		return
	}

	categories, err := h.repo.GetCategoriesByDomain(ctx, domain)
	if err != nil {
		log.Printf("[ERROR] Failed to get categories for domain %s: %v", domain, err)
		http.Error(w, `{"error":"failed to retrieve categories"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"domain":     domain,
		"categories": categories,
		"count":      len(categories),
	}); err != nil {
		log.Printf("[ERROR] Failed to encode categories response: %v", err)
	}
}

// ============================================================================
// CLASSIFICATION ENDPOINTS
// ============================================================================

// ClassifyRequest represents classification request body
type ClassifyRequest struct {
	Source    string `json:"source"`    // "suricata", "crowdsec", "blocklist"
	Classtype string `json:"classtype"` // Suricata classtype
	Scenario  string `json:"scenario"`  // CrowdSec scenario
	Provider  string `json:"provider"`  // Blocklist provider
	Blocklist string `json:"blocklist"` // Blocklist name
}

// HandleClassifyThreat classifies a threat based on source and identifier
// POST /api/v1/taxonomy/classify
// Body: {"source": "suricata", "classtype": "trojan-activity"}
func (h *TaxonomyAPIHandler) HandleClassifyThreat(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Parse request body
	var req ClassifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	// Validate source
	if req.Source == "" {
		http.Error(w, `{"error":"source is required"}`, http.StatusBadRequest)
		return
	}

	var mapping *TaxonomyMapping
	var err error

	switch req.Source {
	case "suricata":
		if req.Classtype == "" {
			http.Error(w, `{"error":"classtype is required for suricata source"}`, http.StatusBadRequest)
			return
		}
		mapping, err = h.repo.ClassifySuricataAlert(ctx, req.Classtype)

	case "crowdsec":
		if req.Scenario == "" {
			http.Error(w, `{"error":"scenario is required for crowdsec source"}`, http.StatusBadRequest)
			return
		}
		mapping, err = h.repo.ClassifyCrowdSecDecision(ctx, req.Scenario)

	case "blocklist":
		if req.Provider == "" {
			http.Error(w, `{"error":"provider is required for blocklist source"}`, http.StatusBadRequest)
			return
		}
		mapping, err = h.repo.ClassifyBlocklistIP(ctx, req.Provider, req.Blocklist)

	default:
		http.Error(w, `{"error":"invalid source, must be one of: suricata, crowdsec, blocklist"}`, http.StatusBadRequest)
		return
	}

	if err != nil {
		log.Printf("[ERROR] Classification failed for %s: %v", req.Source, err)
		http.Error(w, `{"error":"classification failed"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if err := json.NewEncoder(w).Encode(mapping); err != nil {
		log.Printf("[ERROR] Failed to encode classification response: %v", err)
	}
}

// ============================================================================
// ROUTE REGISTRATION
// ============================================================================

// RegisterTaxonomyRoutes registers all taxonomy API routes
func RegisterTaxonomyRoutes(router *mux.Router, getDB func() *sql.DB) {
	handler := NewTaxonomyAPIHandler(getDB)

	// Domain endpoints
	router.HandleFunc("/api/v1/taxonomy/domains", handler.HandleGetDomains).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/taxonomy/domains/{domain}", handler.HandleGetDomainStatistics).Methods("GET", "OPTIONS")

	// Category endpoints
	router.HandleFunc("/api/v1/taxonomy/categories", handler.HandleGetCategories).Methods("GET", "OPTIONS")

	// Classification endpoints
	router.HandleFunc("/api/v1/taxonomy/classify", handler.HandleClassifyThreat).Methods("POST", "OPTIONS")

	log.Println("[INFO] Threat Taxonomy API routes registered")
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// isValidAgentID validates agent ID format (alphanumeric with hyphens/underscores)
func isValidAgentID(agentID string) bool {
	if len(agentID) == 0 || len(agentID) > 100 {
		return false
	}
	for _, c := range agentID {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// CategoryStats represents statistics for a single threat category
type CategoryStats struct {
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
	Domain       string `json:"domain"`
	Count        int    `json:"count"`
	Severity     string `json:"severity"`
	Color        string `json:"color"`
}

// handleGetTopCategories returns top N threat categories by count
// Supports filtering by source: consolidated (default), crowdsec, suricata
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
		log.Printf("[ERROR] Failed to get top categories (source=%s): %v", source, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Failed to get category statistics",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"categories": stats,
		"source":     source,
		"limit":      limit,
	})
}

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

	rows, err := g.dbManager.GetDB().Query(query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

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

	rows, err := g.dbManager.GetDB().Query(query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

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

	rows, err := g.dbManager.GetDB().Query(query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Printf("Warning: Failed to close rows: %v", err)
		}
	}()

	return scanCategoryStats(rows)
}

// scanCategoryStats scans database rows into CategoryStats structs
func scanCategoryStats(rows interface {
	Next() bool
	Scan(...interface{}) error
}) ([]CategoryStats, error) {
	var stats []CategoryStats

	for rows.Next() {
		var s CategoryStats
		var severity *string

		if err := rows.Scan(&s.CategoryID, &s.CategoryName, &s.Domain, &severity, &s.Count); err != nil {
			return nil, err
		}

		// Set severity (default to medium if null)
		if severity != nil {
			s.Severity = *severity
		} else {
			s.Severity = "medium"
		}

		// Assign color based on severity
		s.Color = getSeverityColor(s.Severity)

		stats = append(stats, s)
	}

	return stats, nil
}

// getSeverityColor returns Tailwind color for severity
func getSeverityColor(severity string) string {
	switch severity {
	case "critical":
		return "#dc2626" // red-600
	case "high":
		return "#ea580c" // orange-600
	case "medium":
		return "#ca8a04" // yellow-600
	case "low":
		return "#2563eb" // blue-600
	default:
		return "#6b7280" // gray-500
	}
}
