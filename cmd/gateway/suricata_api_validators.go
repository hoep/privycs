package main

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"unicode"

	"github.com/hoep/privycs/internal/gateway/services"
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
	if !services.IsValidInterface(req.Interface) {
		return fmt.Errorf("interface must be alphanumeric")
	}
	if req.HomeNet == "" {
		return fmt.Errorf("home_net is required")
	}
	if !services.IsValidCIDR(req.HomeNet) {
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
	if !services.IsValidServiceAction(req.Action) {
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
		Limit:     0, // Default: 0 = no limit
		Offset:    0, // Default offset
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
	if filters.TimeRange != "" && !services.IsValidTimeRange(filters.TimeRange) {
		return fmt.Errorf("time_range must be one of [1h, 24h, 7d, 30d, 1y, all]")
	}
	if filters.Severity != "" && !services.IsValidSeverity(filters.Severity) {
		return fmt.Errorf("severity must be one of [critical, high, medium, low]")
	}
	// limit must be >= 0 (0 means no limit)
	if filters.Limit < 0 {
		return fmt.Errorf("limit must be >= 0 (0 = no limit)")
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
	// Excluded categories are Suricata classtype descriptions: short, printable.
	if req.AutoBanExcludedCategories != nil {
		list := *req.AutoBanExcludedCategories
		if len(list) > maxExcludedCategories {
			return fmt.Errorf("auto_ban_excluded_categories allows at most %d entries", maxExcludedCategories)
		}
		for _, c := range list {
			if len(c) > maxExcludedCategoryLen {
				return fmt.Errorf("auto_ban_excluded_categories entries must be at most %d characters", maxExcludedCategoryLen)
			}
			for _, r := range c {
				if !unicode.IsPrint(r) {
					return fmt.Errorf("auto_ban_excluded_categories entries must be printable text")
				}
			}
		}
	}
	return nil
}

const (
	maxExcludedCategories  = 50
	maxExcludedCategoryLen = 100
)

// ============================================================================
// FORMAT VALIDATION FUNCTIONS

// Format validators (isValid*) moved to internal/gateway/services
// (suricata_validators_service.go).
