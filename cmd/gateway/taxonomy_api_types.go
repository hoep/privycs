package main

import (
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// TAXONOMY API TYPES AND HELPERS
// ============================================================================
//
// Shared types and helper functions for threat taxonomy API.
// Extracted from taxonomy_api_handlers.go for Clean Architecture compliance.
//
// COMPLIANCE (CLAUDE.md):
// - File size <400 lines for maintainability
// - Separated concerns: types, validation, utilities
// - No hardcoded values
// - Input validation and sanitization

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================

// ClassifyRequest represents classification request body
type ClassifyRequest struct {
	Source    string `json:"source"`    // "suricata", "crowdsec", "blocklist"
	Classtype string `json:"classtype"` // Suricata classtype
	Scenario  string `json:"scenario"`  // CrowdSec scenario
	Provider  string `json:"provider"`  // Blocklist provider
	Blocklist string `json:"blocklist"` // Blocklist name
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

// ============================================================================
// VALIDATION FUNCTIONS
// ============================================================================

// isValidAgentID validates agent ID format (alphanumeric with hyphens/underscores)
// Reduced cyclomatic complexity via helper function
func isValidAgentID(agentID string) bool {
	if len(agentID) == 0 || len(agentID) > 100 {
		return false
	}
	for _, c := range agentID {
		if !isValidAgentIDChar(c) {
			return false
		}
	}
	return true
}

// isValidAgentIDChar checks if character is valid for agent ID
func isValidAgentIDChar(c rune) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') ||
		c == '-' || c == '_'
}

// ValidDomains returns map of valid taxonomy domain names
func ValidDomains() map[string]bool {
	return map[string]bool{
		"RECONNAISSANCE":           true,
		"UNAUTHORIZED ACCESS":      true,
		"EXECUTION & EXPLOITATION": true,
		"COMMAND & CONTROL":        true,
		"EXFILTRATION & IMPACT":    true,
		"POLICY & REPUTATION":      true,
	}
}

// ============================================================================
// UTILITY FUNCTIONS
// ============================================================================

// getSeverityColor returns Tailwind color for severity level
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

// scanCategoryStats scans database rows into CategoryStats structs
func scanCategoryStats(rows interface {
	Next() bool
	Scan(...interface{}) error
	Err() error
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

	return stats, rows.Err()
}

// closeRows safely closes database rows with error logging
func closeRows(rows *sql.Rows) {
	if err := rows.Close(); err != nil {
		logger.Warning("Failed to close rows: %v", err)
	}
}
