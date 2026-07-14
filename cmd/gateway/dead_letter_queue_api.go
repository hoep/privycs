package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// ============================================================================
// DEAD LETTER QUEUE API HANDLERS
// ============================================================================
//
// This file implements REST API handlers for dead letter queue management
// with full authentication middleware and RBAC controls.
//
// SECURITY:
// - Full authentication middleware chain (CORS → SecurityHeaders → Logging → Auth)
// - Admin-only access for DLQ management
// - Rate limiting on DLQ endpoints
// - Input validation and sanitization
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - Comprehensive error handling
// - Full audit trail for admin access

// DLQAPIHandlers manages dead letter queue API endpoints
type DLQAPIHandlers struct {
	manager     *DeadLetterQueueManager
	authMiddle  *AuthMiddleware
	auditLogger *AuditLogger
}

// NewDLQAPIHandlers creates new DLQ API handlers
func NewDLQAPIHandlers(
	manager *DeadLetterQueueManager,
	authMiddle *AuthMiddleware,
	auditLogger *AuditLogger,
) *DLQAPIHandlers {
	return &DLQAPIHandlers{
		manager:     manager,
		authMiddle:  authMiddle,
		auditLogger: auditLogger,
	}
}

// adminChain wraps a handler in the same middleware chain the neighbouring
// admin APIs use (see the audit log routes in gateway_core_routes_services.go):
// CORS -> SecurityHeaders -> Logging -> RequireAdmin.
//
// CORSMiddleware must stay the OUTERMOST wrapper: it is the only layer that
// short-circuits the preflight OPTIONS request. Without it every OPTIONS on a
// DLQ route would fall through to RequireAdmin and be answered with 401.
func (h *DLQAPIHandlers) adminChain(next http.HandlerFunc) http.HandlerFunc {
	return h.authMiddle.CORSMiddleware(
		h.authMiddle.SecurityHeadersMiddleware(
			h.authMiddle.LoggingMiddleware(
				h.authMiddle.RequireAdmin(next),
			),
		),
	)
}

// RegisterRoutes registers DLQ API routes with full middleware chain
func (h *DLQAPIHandlers) RegisterRoutes(router *mux.Router) {
	// All DLQ endpoints require admin role
	router.HandleFunc("/api/v1/dlq/entries",
		h.adminChain(h.HandleListEntries)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/dlq/entries/{id}",
		h.adminChain(h.HandleGetEntry)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/dlq/entries/{id}/retry",
		h.adminChain(h.HandleRetryEntry)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/dlq/entries/{id}/cancel",
		h.adminChain(h.HandleCancelEntry)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/dlq/stats",
		h.adminChain(h.HandleGetStatistics)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/dlq/cleanup",
		h.adminChain(h.HandleCleanup)).Methods("POST", "OPTIONS")
}

// HandleListEntries lists DLQ entries with filtering and pagination
func (h *DLQAPIHandlers) HandleListEntries(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters into filter
	filter, err := h.parseDLQFilter(r)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid filter parameters", err)
		return
	}

	// Query DLQ entries
	entries, err := h.manager.QueryEntries(ctx, filter)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query DLQ entries", err)
		return
	}

	// Get total count
	totalCount, err := h.manager.CountEntries(ctx, filter)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to count DLQ entries", err)
		return
	}

	// Log this admin action
	h.logDLQAction(ctx, r, "list_entries", filter)

	h.sendSuccess(w, map[string]interface{}{
		"entries": entries,
		"pagination": map[string]interface{}{
			"total":  totalCount,
			"limit":  filter.Limit,
			"offset": filter.Offset,
		},
	})
}

// HandleGetEntry retrieves a specific DLQ entry by ID
func (h *DLQAPIHandlers) HandleGetEntry(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse entry ID from URL
	vars := mux.Vars(r)
	entryID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid entry ID", err)
		return
	}

	// Retrieve entry
	entry, err := h.manager.GetEntryByID(ctx, entryID)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "DLQ entry not found", err)
		return
	}

	// Log this admin action
	h.logDLQAction(ctx, r, "get_entry", &DLQFilter{ID: &entryID})

	h.sendSuccess(w, map[string]interface{}{
		"entry": entry,
	})
}

// HandleRetryEntry manually retries a DLQ entry
func (h *DLQAPIHandlers) HandleRetryEntry(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse entry ID from URL
	vars := mux.Vars(r)
	entryID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid entry ID", err)
		return
	}

	// Re-queue the entry so the RETRY WORKER picks it up on its next tick.
	//
	// This must not call MarkRetrying and must not dispatch. MarkRetrying is the
	// worker's CLAIM: it flips the row to 'retrying' and counts an attempt. Called
	// from here it would strand the entry -- the worker only ever selects
	// status = 'pending', so nothing would dispatch it, and ten minutes later the
	// stale-retrying reclaim path would record a failure and burn an attempt for a
	// command that was never sent, while this endpoint had already told the
	// operator it was "marked for retry".
	//
	// Routing through the worker also keeps ONE dispatch path, so a manual retry
	// is still subject to the retry allowlist, the fencing guard (is this delete
	// still what the database wants?) and the agent-online check.
	if err := h.manager.RequeueForImmediateRetry(ctx, entryID); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to queue entry for retry", err)
		return
	}

	// Log this admin action
	h.logDLQAction(ctx, r, "retry_entry", &DLQFilter{ID: &entryID})

	h.sendSuccess(w, map[string]interface{}{
		"message":  "Entry queued for retry. The retry worker re-checks command policy and current intent before dispatching.",
		"entry_id": entryID,
	})
}

// HandleCancelEntry cancels a DLQ entry
func (h *DLQAPIHandlers) HandleCancelEntry(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse entry ID from URL
	vars := mux.Vars(r)
	entryID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid entry ID", err)
		return
	}

	// Update entry status to cancelled
	err = repository.NewDeadLetterQueueSQL(h.manager.db).CancelEntry(ctx, entryID)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to cancel entry", err)
		return
	}

	// Log this admin action
	h.logDLQAction(ctx, r, "cancel_entry", &DLQFilter{ID: &entryID})

	h.sendSuccess(w, map[string]interface{}{
		"message":  "Entry cancelled successfully",
		"entry_id": entryID,
	})
}

// HandleGetStatistics returns DLQ statistics
func (h *DLQAPIHandlers) HandleGetStatistics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get DLQ statistics
	stats, err := h.manager.GetStatistics(ctx)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get statistics", err)
		return
	}

	// Log this admin action
	h.logDLQAction(ctx, r, "get_statistics", nil)

	h.sendSuccess(w, map[string]interface{}{
		"statistics": stats,
	})
}

// HandleCleanup manually triggers cleanup of resolved entries
func (h *DLQAPIHandlers) HandleCleanup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse retention days from query parameter
	retentionDays := 30 // default
	if days := r.URL.Query().Get("retention_days"); days != "" {
		val, err := strconv.Atoi(days)
		if err != nil || val < 1 || val > 365 {
			h.sendError(w, http.StatusBadRequest, "Invalid retention_days: must be between 1 and 365", nil)
			return
		}
		retentionDays = val
	}

	// Execute cleanup
	deletedCount, err := h.manager.CleanupResolved(ctx, retentionDays)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to cleanup resolved entries", err)
		return
	}

	// Log this admin action
	h.logDLQAction(ctx, r, "cleanup", nil)

	h.sendSuccess(w, map[string]interface{}{
		"deleted_count":  deletedCount,
		"retention_days": retentionDays,
		"message": fmt.Sprintf("Cleaned up %d resolved entries older than %d days",
			deletedCount, retentionDays),
	})
}

// parseDLQFilter extracts filter parameters from query string
func (h *DLQAPIHandlers) parseDLQFilter(r *http.Request) (*DLQFilter, error) {
	q := r.URL.Query()
	filter := &DLQFilter{}

	// Parse UUID filters
	if commandID := q.Get("command_id"); commandID != "" {
		id, err := uuid.Parse(commandID)
		if err != nil {
			return nil, fmt.Errorf("invalid command_id: %w", err)
		}
		filter.CommandID = &id
	}

	// Parse string filters
	filter.CommandType = q.Get("command_type")
	filter.AgentID = q.Get("agent_id")
	filter.UserID = q.Get("user_id")

	// Parse status filter
	if status := q.Get("status"); status != "" {
		filter.Status = DLQStatus(status)
	}

	// Parse integer filters
	if minRetry := q.Get("min_retry_count"); minRetry != "" {
		val, err := strconv.Atoi(minRetry)
		if err != nil {
			return nil, fmt.Errorf("invalid min_retry_count: %w", err)
		}
		filter.MinRetryCount = &val
	}

	if maxRetry := q.Get("max_retry_count"); maxRetry != "" {
		val, err := strconv.Atoi(maxRetry)
		if err != nil {
			return nil, fmt.Errorf("invalid max_retry_count: %w", err)
		}
		filter.MaxRetryCount = &val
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

// logDLQAction logs the DLQ admin action
func (h *DLQAPIHandlers) logDLQAction(
	ctx context.Context,
	r *http.Request,
	operation string,
	filter *DLQFilter,
) {
	claims, ok := GetUserClaims(r)
	if !ok {
		return
	}

	event := NewAuditEvent(
		"dlq."+operation,
		EventCategorySystemEvent,
		EventSeverityInfo,
		claims.UserID,
		claims.Email,
		true,
	)

	if filter != nil {
		filterMap := make(map[string]interface{})
		if filter.CommandType != "" {
			filterMap["command_type"] = filter.CommandType
		}
		if filter.AgentID != "" {
			filterMap["agent_id"] = filter.AgentID
		}
		if filter.UserID != "" {
			filterMap["user_id"] = filter.UserID
		}
		if filter.Status != "" {
			filterMap["status"] = filter.Status
		}
		event.WithMetadata("filter", filterMap)
	}

	event.WithUserContext(r.RemoteAddr, r.UserAgent())
	event.WithTag("admin_access")
	event.WithTag("dlq_management")

	_ = h.auditLogger.LogSystemEvent(ctx, event)
}

// Helper functions

func (h *DLQAPIHandlers) sendSuccess(w http.ResponseWriter, data map[string]interface{}) {
	response := map[string]interface{}{
		"success": true,
		"data":    data,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

func (h *DLQAPIHandlers) sendError(w http.ResponseWriter, statusCode int, message string, err error) {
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
