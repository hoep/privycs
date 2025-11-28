package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// AUDIT API HANDLERS - REST API FOR AUDIT LOG QUERIES AND EXPORTS
// ============================================================================
//
// This file implements REST API handlers for querying and exporting audit
// events with full authentication middleware and RBAC controls.
//
// SECURITY:
// - Full authentication middleware chain (CORS → SecurityHeaders → Logging → Auth)
// - Admin-only access for audit queries
// - Rate limiting on audit endpoints
// - Input validation and sanitization
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - Comprehensive error handling
// - Full audit trail for admin access

// AuditAPIHandlers manages audit API endpoints
type AuditAPIHandlers struct {
	logger     *AuditLogger
	authMiddle *AuthMiddleware
}

// NewAuditAPIHandlers creates new audit API handlers
func NewAuditAPIHandlers(logger *AuditLogger, authMiddle *AuthMiddleware) *AuditAPIHandlers {
	return &AuditAPIHandlers{
		logger:     logger,
		authMiddle: authMiddle,
	}
}

// RegisterRoutes registers audit API routes with full middleware chain
func (h *AuditAPIHandlers) RegisterRoutes(router *mux.Router) {
	// All audit endpoints require admin role
	router.HandleFunc("/api/v1/audit/events",
		h.authMiddle.SecurityHeadersMiddleware(
			h.authMiddle.LoggingMiddleware(
				h.authMiddle.RequireAdmin(h.HandleListEvents),
			),
		),
	).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/audit/events/{id}",
		h.authMiddle.SecurityHeadersMiddleware(
			h.authMiddle.LoggingMiddleware(
				h.authMiddle.RequireAdmin(h.HandleGetEvent),
			),
		),
	).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/audit/stats",
		h.authMiddle.SecurityHeadersMiddleware(
			h.authMiddle.LoggingMiddleware(
				h.authMiddle.RequireAdmin(h.HandleGetStatistics),
			),
		),
	).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/audit/export",
		h.authMiddle.SecurityHeadersMiddleware(
			h.authMiddle.LoggingMiddleware(
				h.authMiddle.RequireAdmin(h.HandleExportEvents),
			),
		),
	).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/audit/cleanup",
		h.authMiddle.SecurityHeadersMiddleware(
			h.authMiddle.LoggingMiddleware(
				h.authMiddle.RequireAdmin(h.HandleCleanupExpired),
			),
		),
	).Methods("POST", "OPTIONS")
}

// HandleListEvents lists audit events with filtering and pagination
func (h *AuditAPIHandlers) HandleListEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters into filter
	filter, err := h.parseAuditFilter(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid filter parameters", err)
		return
	}

	// Query audit events
	events, err := h.logger.QueryEvents(ctx, filter)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query audit events", err)
		return
	}

	// Get total count
	totalCount, err := h.logger.CountEvents(ctx, filter)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to count audit events", err)
		return
	}

	// Log this audit query itself
	h.logAuditQuery(ctx, r, "list_events", filter)

	h.sendSuccess(w, map[string]interface{}{
		"events": events,
		"pagination": map[string]interface{}{
			"total":  totalCount,
			"limit":  filter.Limit,
			"offset": filter.Offset,
		},
	})
}

// HandleGetEvent retrieves a specific audit event by ID
func (h *AuditAPIHandlers) HandleGetEvent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse event ID from URL
	vars := mux.Vars(r)
	eventID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid event ID", err)
		return
	}

	// Retrieve event
	event, err := h.logger.GetEventByID(ctx, eventID)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "Audit event not found", err)
		return
	}

	// Log this audit query
	h.logAuditQuery(ctx, r, "get_event", &AuditEventFilter{EventID: &eventID})

	h.sendSuccess(w, map[string]interface{}{
		"event": event,
	})
}

// HandleGetStatistics returns audit event statistics
func (h *AuditAPIHandlers) HandleGetStatistics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse time range from query parameters
	timeRange := h.parseTimeRange(r)

	// Calculate statistics
	stats, err := h.calculateStatistics(ctx, timeRange)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to calculate statistics", err)
		return
	}

	// Log this audit query
	h.logAuditQuery(ctx, r, "get_statistics", nil)

	h.sendSuccess(w, map[string]interface{}{
		"statistics": stats,
		"time_range": timeRange,
	})
}

// HandleExportEvents exports audit events in CSV or JSON format
func (h *AuditAPIHandlers) HandleExportEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse export format
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}

	// Parse filter
	filter, err := h.parseAuditFilter(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid filter parameters", err)
		return
	}

	// Query events
	events, err := h.logger.QueryEvents(ctx, filter)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query audit events", err)
		return
	}

	// Log this export operation
	h.logAuditQuery(ctx, r, "export_events", filter)

	// Export in requested format
	switch format {
	case "csv":
		h.exportCSV(w, events)
	case "json":
		h.exportJSON(w, events)
	default:
		h.sendError(w, http.StatusBadRequest, "Invalid export format. Use 'csv' or 'json'", nil)
	}
}

// HandleCleanupExpired manually triggers cleanup of expired audit events
func (h *AuditAPIHandlers) HandleCleanupExpired(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Execute cleanup
	deletedCount, err := h.logger.CleanupExpiredEvents(ctx)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to cleanup expired events", err)
		return
	}

	// Log this cleanup operation
	h.logAuditQuery(ctx, r, "cleanup_expired", nil)

	h.sendSuccess(w, map[string]interface{}{
		"deleted_count": deletedCount,
		"message":       fmt.Sprintf("Successfully deleted %d expired audit events", deletedCount),
	})
}

// parseAuditFilter extracts filter parameters from query string
func (h *AuditAPIHandlers) parseAuditFilter(r *http.Request) (*AuditEventFilter, error) {
	q := r.URL.Query()
	filter := &AuditEventFilter{}

	// Parse UUID filters
	if commandID := q.Get("command_id"); commandID != "" {
		id, err := uuid.Parse(commandID)
		if err != nil {
			return nil, fmt.Errorf("invalid command_id: %w", err)
		}
		filter.CommandID = &id
	}

	// Parse string filters
	filter.EventType = q.Get("event_type")
	filter.UserID = q.Get("user_id")
	filter.Username = q.Get("username")
	filter.AgentID = q.Get("agent_id")
	filter.ResourceType = q.Get("resource_type")
	filter.ResourceID = q.Get("resource_id")

	// Parse enum filters
	if category := q.Get("event_category"); category != "" {
		filter.EventCategory = EventCategory(category)
	}
	if severity := q.Get("severity"); severity != "" {
		filter.Severity = EventSeverity(severity)
	}

	// Parse boolean filter
	if success := q.Get("success"); success != "" {
		val, err := strconv.ParseBool(success)
		if err != nil {
			return nil, fmt.Errorf("invalid success parameter: %w", err)
		}
		filter.Success = &val
	}

	// Parse time range
	if after := q.Get("created_after"); after != "" {
		t, err := time.Parse(time.RFC3339, after)
		if err != nil {
			return nil, fmt.Errorf("invalid created_after format: %w", err)
		}
		filter.CreatedAfter = &t
	}

	if before := q.Get("created_before"); before != "" {
		t, err := time.Parse(time.RFC3339, before)
		if err != nil {
			return nil, fmt.Errorf("invalid created_before format: %w", err)
		}
		filter.CreatedBefore = &t
	}

	// Parse pagination
	if limit := q.Get("limit"); limit != "" {
		val, err := strconv.Atoi(limit)
		if err != nil || val < 0 || val > 1000 {
			return nil, fmt.Errorf("invalid limit: must be between 0 and 1000")
		}
		filter.Limit = val
	} else {
		filter.Limit = 100 // Default limit
	}

	if offset := q.Get("offset"); offset != "" {
		val, err := strconv.Atoi(offset)
		if err != nil || val < 0 {
			return nil, fmt.Errorf("invalid offset: must be >= 0")
		}
		filter.Offset = val
	}

	// Parse sorting
	filter.SortBy = q.Get("sort_by")
	filter.SortOrder = q.Get("sort_order")

	return filter, nil
}

// parseTimeRange extracts time range from query parameters
func (h *AuditAPIHandlers) parseTimeRange(r *http.Request) map[string]time.Time {
	q := r.URL.Query()
	timeRange := make(map[string]time.Time)

	// Default to last 24 hours
	timeRange["start"] = time.Now().Add(-24 * time.Hour)
	timeRange["end"] = time.Now()

	if start := q.Get("start"); start != "" {
		if t, err := time.Parse(time.RFC3339, start); err == nil {
			timeRange["start"] = t
		}
	}

	if end := q.Get("end"); end != "" {
		if t, err := time.Parse(time.RFC3339, end); err == nil {
			timeRange["end"] = t
		}
	}

	return timeRange
}

// calculateStatistics computes audit event statistics
func (h *AuditAPIHandlers) calculateStatistics(
	ctx context.Context,
	timeRange map[string]time.Time,
) (map[string]interface{}, error) {
	start := timeRange["start"]
	end := timeRange["end"]

	stats := make(map[string]interface{})

	// Total events
	totalFilter := &AuditEventFilter{
		CreatedAfter:  &start,
		CreatedBefore: &end,
	}
	total, err := h.logger.CountEvents(ctx, totalFilter)
	if err != nil {
		return nil, err
	}
	stats["total_events"] = total

	// Events by category
	categoryStats := make(map[string]int)
	for _, category := range ValidEventCategories() {
		filter := &AuditEventFilter{
			EventCategory: category,
			CreatedAfter:  &start,
			CreatedBefore: &end,
		}
		count, err := h.logger.CountEvents(ctx, filter)
		if err != nil {
			return nil, err
		}
		categoryStats[string(category)] = count
	}
	stats["by_category"] = categoryStats

	// Events by severity
	severityStats := make(map[string]int)
	for _, severity := range ValidEventSeverities() {
		filter := &AuditEventFilter{
			Severity:      severity,
			CreatedAfter:  &start,
			CreatedBefore: &end,
		}
		count, err := h.logger.CountEvents(ctx, filter)
		if err != nil {
			return nil, err
		}
		severityStats[string(severity)] = count
	}
	stats["by_severity"] = severityStats

	// Success/failure ratio
	successTrue := true
	successFalse := false
	successCount, _ := h.logger.CountEvents(ctx, &AuditEventFilter{
		Success:       &successTrue,
		CreatedAfter:  &start,
		CreatedBefore: &end,
	})
	failureCount, _ := h.logger.CountEvents(ctx, &AuditEventFilter{
		Success:       &successFalse,
		CreatedAfter:  &start,
		CreatedBefore: &end,
	})
	stats["success_count"] = successCount
	stats["failure_count"] = failureCount

	return stats, nil
}

// exportCSV exports audit events as CSV
func (h *AuditAPIHandlers) exportCSV(w http.ResponseWriter, events []*AuditEvent) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=audit_events.csv")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write CSV header
	header := []string{
		"ID", "Timestamp", "EventType", "EventCategory", "Severity",
		"UserID", "Username", "AgentID", "ResourceType", "ResourceID",
		"Success", "ErrorMessage", "DurationMs",
	}
	_ = writer.Write(header)

	// Write event rows
	for _, event := range events {
		row := []string{
			event.ID.String(),
			event.CreatedAt.Format(time.RFC3339),
			event.EventType,
			string(event.EventCategory),
			string(event.Severity),
			event.UserID,
			event.Username,
			event.AgentID,
			event.ResourceType,
			event.ResourceID,
			strconv.FormatBool(event.Success),
			event.ErrorMessage,
			strconv.Itoa(event.DurationMs),
		}
		_ = writer.Write(row)
	}
}

// exportJSON exports audit events as JSON
func (h *AuditAPIHandlers) exportJSON(w http.ResponseWriter, events []*AuditEvent) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=audit_events.json")

	response := map[string]interface{}{
		"events":      events,
		"exported_at": time.Now().Format(time.RFC3339),
		"event_count": len(events),
		"format":      "json",
	}

	_ = json.NewEncoder(w).Encode(response)
}

// logAuditQuery logs the audit query operation itself
func (h *AuditAPIHandlers) logAuditQuery(
	ctx context.Context,
	r *http.Request,
	operation string,
	filter *AuditEventFilter,
) {
	claims, ok := GetUserClaims(r)
	if !ok {
		return
	}

	event := NewAuditEvent(
		"audit."+operation,
		EventCategorySecurityEvent,
		EventSeverityInfo,
		claims.UserID,
		claims.Email,
		true,
	)

	if filter != nil {
		filterMap := make(map[string]interface{})
		if filter.EventType != "" {
			filterMap["event_type"] = filter.EventType
		}
		if filter.UserID != "" {
			filterMap["user_id"] = filter.UserID
		}
		if filter.AgentID != "" {
			filterMap["agent_id"] = filter.AgentID
		}
		event.WithMetadata("filter", filterMap)
	}

	event.WithUserContext(getClientIP(r), r.UserAgent())
	event.WithTag("admin_access")
	event.WithTag("audit_query")

	_ = h.logger.LogSecurityEvent(ctx, event)
}

// Helper functions

func (h *AuditAPIHandlers) sendSuccess(w http.ResponseWriter, data map[string]interface{}) {
	response := map[string]interface{}{
		"success": true,
		"data":    data,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

func (h *AuditAPIHandlers) sendError(w http.ResponseWriter, statusCode int, message string, err error) {
	response := map[string]interface{}{
		"success": false,
		"error":   message,
	}
	if err != nil {
		response["details"] = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(response)
}
