package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ============================================================================
// SURICATA API VALIDATION FUNCTIONS
// ============================================================================
//
// This file contains all validation functions for Suricata API handlers.
// Extracted from suricata_api_handlers.go for CLAUDE.md compliance.
//
// VALIDATION FUNCTIONS:
// - validateInstallRequest
// - validateServiceControlRequest
// - parseAlertFilters
// - validateAlertFilters
// - validateConfigUpdateRequest
// - isValidUUID
// - isValidInterface
// - isValidCIDR
// - isValidSingleCIDR
// - isValidServiceAction
// - isValidTimeRange
// - isValidSeverity

// ============================================================================
// REQUEST VALIDATION FUNCTIONS
// ============================================================================

// validateInstallRequest validates SuricataInstallRequest fields
func validateInstallRequest(req *SuricataInstallRequest) error {
	if req.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if req.Interface == "" {
		return fmt.Errorf("interface is required")
	}
	if !isValidInterface(req.Interface) {
		return fmt.Errorf("interface must be alphanumeric")
	}
	if req.HomeNet == "" {
		return fmt.Errorf("home_net is required")
	}
	if !isValidCIDR(req.HomeNet) {
		return fmt.Errorf("home_net must be valid CIDR notation")
	}
	return nil
}

// validateServiceControlRequest validates SuricataServiceControlRequest fields
func validateServiceControlRequest(req *SuricataServiceControlRequest) error {
	if req.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if req.Action == "" {
		return fmt.Errorf("action is required")
	}
	if !isValidServiceAction(req.Action) {
		return fmt.Errorf("action must be one of [start, stop, restart]")
	}
	return nil
}

// AlertFilters holds parsed alert query filters
type AlertFilters struct {
	AgentID   string
	TimeRange string
	Severity  string
	Category  string
	Limit     int
	Offset    int
}

// parseAlertFilters extracts and parses alert query parameters from HTTP request
func parseAlertFilters(r *http.Request) AlertFilters {
	filters := AlertFilters{
		AgentID:   r.URL.Query().Get("agent_id"),
		TimeRange: r.URL.Query().Get("time_range"),
		Severity:  r.URL.Query().Get("severity"),
		Category:  r.URL.Query().Get("category"),
		Limit:     1000, // Default: reasonable limit for UI lists
		Offset:    0,    // Default offset
	}

	// Parse limit parameter - if explicitly set to 0, means no limit
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filters.Limit = limit
		}
	}

	// Parse offset parameter
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			filters.Offset = offset
		}
	}

	return filters
}

// validateAlertFilters validates alert query filters
func validateAlertFilters(filters *AlertFilters) error {
	if filters.TimeRange != "" && !isValidTimeRange(filters.TimeRange) {
		return fmt.Errorf("time_range must be one of [1h, 24h, 7d, 30d]")
	}
	if filters.Severity != "" && !isValidSeverity(filters.Severity) {
		return fmt.Errorf("severity must be one of [critical, high, medium, low]")
	}
	// limit=0 means no limit, otherwise must be between 1 and 50000
	if filters.Limit < 0 || filters.Limit > 50000 {
		return fmt.Errorf("limit must be 0 (no limit) or between 1 and 50000")
	}
	if filters.Offset < 0 {
		return fmt.Errorf("offset must be >= 0")
	}
	return nil
}

// validateConfigUpdateRequest validates SuricataConfigUpdateRequest fields
func validateConfigUpdateRequest(req *SuricataConfigUpdateRequest) error {
	if req.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}

	// Validate duration formats if provided
	if req.BanDurationCritical != nil && *req.BanDurationCritical != "" {
		if _, err := time.ParseDuration(*req.BanDurationCritical); err != nil {
			return fmt.Errorf("ban_duration_critical must be valid duration format (e.g., '24h')")
		}
	}
	if req.BanDurationHigh != nil && *req.BanDurationHigh != "" {
		if _, err := time.ParseDuration(*req.BanDurationHigh); err != nil {
			return fmt.Errorf("ban_duration_high must be valid duration format (e.g., '1h')")
		}
	}
	if req.BanDurationMedium != nil && *req.BanDurationMedium != "" {
		if _, err := time.ParseDuration(*req.BanDurationMedium); err != nil {
			return fmt.Errorf("ban_duration_medium must be valid duration format (e.g., '30m')")
		}
	}
	if req.BanDurationLow != nil && *req.BanDurationLow != "" {
		if _, err := time.ParseDuration(*req.BanDurationLow); err != nil {
			return fmt.Errorf("ban_duration_low must be valid duration format (e.g., '15m')")
		}
	}
	if req.ThresholdWindow != nil && *req.ThresholdWindow != "" {
		if _, err := time.ParseDuration(*req.ThresholdWindow); err != nil {
			return fmt.Errorf("threshold_window must be valid duration format (e.g., '5m')")
		}
	}
	// Validate threshold count range
	if req.ThresholdCount != nil {
		if *req.ThresholdCount < 1 || *req.ThresholdCount > 100 {
			return fmt.Errorf("threshold_count must be between 1 and 100")
		}
	}
	return nil
}

// ============================================================================
// FORMAT VALIDATION FUNCTIONS
// ============================================================================

// isValidUUID validates UUID format (basic check)
func isValidUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	// Basic UUID v4 format check: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	parts := strings.Split(s, "-")
	if len(parts) != 5 {
		return false
	}
	if len(parts[0]) != 8 || len(parts[1]) != 4 || len(parts[2]) != 4 ||
		len(parts[3]) != 4 || len(parts[4]) != 12 {
		return false
	}
	return true
}

// isValidInterface validates network interface name (alphanumeric)
func isValidInterface(s string) bool {
	if s == "" || len(s) > 16 {
		return false
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

// isValidCIDR validates CIDR notation (basic check)
func isValidCIDR(s string) bool {
	if s == "" {
		return false
	}

	// Support multiple CIDRs separated by comma, semicolon, or newline
	// Split by multiple delimiters
	cidrs := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n'
	})

	if len(cidrs) == 0 {
		return false
	}

	// Validate each CIDR
	for _, cidr := range cidrs {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}

		if !isValidSingleCIDR(cidr) {
			return false
		}
	}

	return true
}

// isValidSingleCIDR validates a single CIDR notation (IPv4 or IPv6)
func isValidSingleCIDR(s string) bool {
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return false
	}

	ip := parts[0]
	prefix, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}

	// Check if IPv4
	ipv4Parts := strings.Split(ip, ".")
	if len(ipv4Parts) == 4 {
		// Validate IPv4 prefix (0-32)
		if prefix < 0 || prefix > 32 {
			return false
		}
		// Validate each octet
		for _, octet := range ipv4Parts {
			val, err := strconv.Atoi(octet)
			if err != nil || val < 0 || val > 255 {
				return false
			}
		}
		return true
	}

	// Check if IPv6 (simplified - contains colon)
	if strings.Contains(ip, ":") {
		// Validate IPv6 prefix (0-128)
		if prefix < 0 || prefix > 128 {
			return false
		}
		// Basic IPv6 validation (at least one colon)
		return true
	}

	return false
}

// isValidServiceAction validates service control action
func isValidServiceAction(action string) bool {
	return action == "start" || action == "stop" || action == "restart"
}

// isValidTimeRange validates time range parameter
func isValidTimeRange(tr string) bool {
	return tr == "1h" || tr == "24h" || tr == "7d" || tr == "30d"
}

// isValidSeverity validates severity parameter
func isValidSeverity(s string) bool {
	return s == "critical" || s == "high" || s == "medium" || s == "low"
}
