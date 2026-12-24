package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayHistoryAPIHandler handles endpoint history API
type OverlayHistoryAPIHandler struct {
	historyRepo repositories.EndpointHistoryRepository
	db          *sql.DB
}

// NewOverlayHistoryAPIHandler creates history API handler
func NewOverlayHistoryAPIHandler(db *sql.DB) *OverlayHistoryAPIHandler {
	return &OverlayHistoryAPIHandler{
		historyRepo: persistence.NewPostgresEndpointHistoryRepository(db),
		db:          db,
	}
}

// EndpointHistoryResponse represents history response
type EndpointHistoryResponse struct {
	History    []HistoryEntry `json:"history"`
	TotalCount int            `json:"total_count"`
	Limit      int            `json:"limit"`
	Offset     int            `json:"offset"`
}

// HistoryEntry represents single history entry
type HistoryEntry struct {
	ID          string                 `json:"id"`
	InterfaceID int                    `json:"interface_id"`
	ProviderID  string                 `json:"provider_id"`
	EventType   string                 `json:"event_type"`
	TriggerType string                 `json:"trigger_type"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   string                 `json:"created_at"`
}

// HandleGetEndpointHistory retrieves endpoint switch history
func (h *OverlayHistoryAPIHandler) HandleGetEndpointHistory(
	w http.ResponseWriter,
	r *http.Request,
) {
	interfaceID, err := h.parseInterfaceID(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	limit := h.parseIntParam(r, "limit", 50)
	offset := h.parseIntParam(r, "offset", 0)

	response, err := h.buildHistoryResponse(r.Context(), interfaceID, limit, offset)
	if err != nil {
		logger.Error("Build history response failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	h.respondJSON(w, response, http.StatusOK)
}

// parseInterfaceID parses and validates interface_id parameter
func (h *OverlayHistoryAPIHandler) parseInterfaceID(
	r *http.Request,
) (int, error) {
	interfaceIDStr := r.URL.Query().Get("interface_id")
	if interfaceIDStr == "" {
		return 0, fmt.Errorf("interface_id required")
	}

	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		return 0, fmt.Errorf("invalid interface_id")
	}

	return interfaceID, nil
}

// buildHistoryResponse builds complete history response
func (h *OverlayHistoryAPIHandler) buildHistoryResponse(
	ctx context.Context,
	interfaceID int,
	limit, offset int,
) (*EndpointHistoryResponse, error) {
	entries, err := h.historyRepo.GetByInterface(ctx, interfaceID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get history failed: %w", err)
	}

	totalCount, err := h.historyRepo.CountByInterface(ctx, interfaceID)
	if err != nil {
		logger.Error("Count history failed: %v", err)
		totalCount = len(entries)
	}

	return &EndpointHistoryResponse{
		History:    h.convertToHistoryEntries(entries),
		TotalCount: totalCount,
		Limit:      limit,
		Offset:     offset,
	}, nil
}

// convertToHistoryEntries converts domain entities to API response
func (h *OverlayHistoryAPIHandler) convertToHistoryEntries(
	entries []*entities.EndpointHistory,
) []HistoryEntry {
	result := make([]HistoryEntry, len(entries))
	for i, entry := range entries {
		result[i] = HistoryEntry{
			ID:          entry.ID.String(),
			InterfaceID: entry.InterfaceID,
			ProviderID:  entry.ProviderID.String(),
			EventType:   string(entry.EventType),
			TriggerType: string(entry.TriggerType),
			Metadata:    entry.Metadata,
			CreatedAt:   entry.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}
	return result
}

// parseIntParam parses integer query parameter with default
func (h *OverlayHistoryAPIHandler) parseIntParam(
	r *http.Request,
	name string,
	defaultValue int,
) int {
	valueStr := r.URL.Query().Get(name)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

// respondJSON sends JSON response
func (h *OverlayHistoryAPIHandler) respondJSON(
	w http.ResponseWriter,
	data interface{},
	statusCode int,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("JSON encode failed: %v", err)
	}
}

// OverlayEndpointHistoryEntry represents a unified history entry
type OverlayEndpointHistoryEntry struct {
	ID            int64     `json:"id"`
	EventType     string    `json:"event_type"`
	CreatedAt     time.Time `json:"created_at"`
	PeerID        *int      `json:"peer_id,omitempty"`
	PeerName      string    `json:"peer_name,omitempty"`
	PeerCountry   string    `json:"peer_country,omitempty"`
	OldStatus     string    `json:"old_status,omitempty"`
	NewStatus     string    `json:"new_status,omitempty"`
	ExitPeerID    *int      `json:"exit_peer_id,omitempty"`
	ExitPeerName  string    `json:"exit_peer_name,omitempty"`
	ExitEndpoint  string    `json:"exit_endpoint,omitempty"`
	ExitCountry   string    `json:"exit_country,omitempty"`
	LatencyMs     *float64  `json:"latency_ms,omitempty"`
	RoutingPolicy string    `json:"routing_policy,omitempty"`
	TriggerReason string    `json:"trigger_reason,omitempty"`
	AgentID       string    `json:"agent_id,omitempty"`
	EventSummary  string    `json:"event_summary,omitempty"`
}

// HistoryStats contains aggregated counts for each event type
type HistoryStats struct {
	HealthChanges     int `json:"health_changes"`
	ClientReroutes    int `json:"client_reroutes"`
	ClientAssignments int `json:"client_assignments"`
}

// OverlayEndpointHistoryResponse represents the API response
type OverlayEndpointHistoryResponse struct {
	History    []OverlayEndpointHistoryEntry `json:"history"`
	TotalCount int                           `json:"total_count"`
	Limit      int                           `json:"limit"`
	Offset     int                           `json:"offset"`
	Stats      *HistoryStats                 `json:"stats,omitempty"`
}

// HandleGetOverlayEndpointHistory retrieves unified endpoint history from new table
func (h *OverlayHistoryAPIHandler) HandleGetOverlayEndpointHistory(w http.ResponseWriter, r *http.Request) {
	limit := h.parseIntParam(r, "limit", 50)
	offset := h.parseIntParam(r, "offset", 0)
	eventType := r.URL.Query().Get("event_type")
	hoursStr := r.URL.Query().Get("hours")

	hours := 24 // default 24 hours
	if hoursStr != "" {
		if parsed, err := strconv.Atoi(hoursStr); err == nil && parsed > 0 {
			hours = parsed
		}
	}

	ctx := r.Context()

	// Build query with optional filters
	whereClause := "WHERE h.created_at > NOW() - INTERVAL '" + strconv.Itoa(hours) + " hours'"
	args := []interface{}{}
	argNum := 1

	if eventType != "" {
		whereClause += fmt.Sprintf(" AND h.event_type = $%d", argNum)
		args = append(args, eventType)
		argNum++
	}

	// Count total
	var totalCount int
	countQuery := "SELECT COUNT(*) FROM overlay_endpoint_history h " + whereClause
	if err := h.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount); err != nil {
		logger.Error("Count overlay endpoint history failed: %v", err)
		totalCount = 0
	}

	// Get entries
	// #nosec G201 -- whereClause interpolates only an int (strconv.Itoa) and $N placeholders
	query := fmt.Sprintf(`
		SELECT
			h.id,
			h.event_type,
			h.created_at,
			h.peer_id,
			COALESCE(h.peer_name, ''),
			COALESCE(cp.client_country_code, ''),
			COALESCE(h.old_status, ''),
			COALESCE(h.new_status, ''),
			h.exit_peer_id,
			COALESCE(h.exit_peer_name, ''),
			COALESCE(h.exit_endpoint, ''),
			COALESCE(h.exit_country, ''),
			h.latency_ms,
			COALESCE(h.routing_policy, ''),
			COALESCE(h.trigger_reason, ''),
			COALESCE(h.agent_id, ''),
			CASE h.event_type
				WHEN 'health_change' THEN COALESCE(h.peer_name, '') || ': ' || COALESCE(h.old_status, '?') || ' -> ' || COALESCE(h.new_status, '?')
				WHEN 'client_assignment' THEN COALESCE(h.peer_name, '') || ' -> ' || COALESCE(h.exit_peer_name, '') || ' (' || COALESCE(h.exit_country, '?') || ')'
				WHEN 'client_reroute' THEN COALESCE(h.peer_name, '') || ' rerouted -> ' || COALESCE(h.exit_peer_name, '') || ' (' || COALESCE(h.exit_country, '?') || ')'
				ELSE h.event_type
			END as event_summary
		FROM overlay_endpoint_history h
		LEFT JOIN wireguard_peers cp ON h.peer_id = cp.id
		%s
		ORDER BY h.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argNum, argNum+1)

	args = append(args, limit, offset)

	rows, err := h.db.QueryContext(ctx, query, args...)
	if err != nil {
		logger.Error("Query overlay endpoint history failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query history", nil)
		return
	}
	defer rows.Close()

	entries := []OverlayEndpointHistoryEntry{}
	for rows.Next() {
		var entry OverlayEndpointHistoryEntry
		var peerID, exitPeerID sql.NullInt64
		var latencyMs sql.NullFloat64

		err := rows.Scan(
			&entry.ID,
			&entry.EventType,
			&entry.CreatedAt,
			&peerID,
			&entry.PeerName,
			&entry.PeerCountry,
			&entry.OldStatus,
			&entry.NewStatus,
			&exitPeerID,
			&entry.ExitPeerName,
			&entry.ExitEndpoint,
			&entry.ExitCountry,
			&latencyMs,
			&entry.RoutingPolicy,
			&entry.TriggerReason,
			&entry.AgentID,
			&entry.EventSummary,
		)
		if err != nil {
			logger.Error("Scan overlay endpoint history failed: %v", err)
			continue
		}

		if peerID.Valid {
			id := int(peerID.Int64)
			entry.PeerID = &id
		}
		if exitPeerID.Valid {
			id := int(exitPeerID.Int64)
			entry.ExitPeerID = &id
		}
		if latencyMs.Valid {
			entry.LatencyMs = &latencyMs.Float64
		}

		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Query overlay endpoint history failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query history", nil)
		return
	}

	// Query stats for all event types within the time range (not filtered by eventType)
	statsWhereClause := "WHERE created_at > NOW() - INTERVAL '" + strconv.Itoa(hours) + " hours'"
	statsQuery := `
		SELECT
			COALESCE(SUM(CASE WHEN event_type = 'health_change' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN event_type = 'client_reroute' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN event_type = 'client_assignment' THEN 1 ELSE 0 END), 0)
		FROM overlay_endpoint_history
	` + statsWhereClause

	var stats HistoryStats
	if err := h.db.QueryRowContext(ctx, statsQuery).Scan(
		&stats.HealthChanges,
		&stats.ClientReroutes,
		&stats.ClientAssignments,
	); err != nil {
		logger.Error("Query history stats failed: %v", err)
		// Continue with empty stats on error
	}

	response := OverlayEndpointHistoryResponse{
		History:    entries,
		TotalCount: totalCount,
		Limit:      limit,
		Offset:     offset,
		Stats:      &stats,
	}

	h.respondJSON(w, response, http.StatusOK)
}
