package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayHistoryAPIHandler handles endpoint history API
type OverlayHistoryAPIHandler struct {
	historyRepo repositories.EndpointHistoryRepository
}

// NewOverlayHistoryAPIHandler creates history API handler
func NewOverlayHistoryAPIHandler(db *sql.DB) *OverlayHistoryAPIHandler {
	return &OverlayHistoryAPIHandler{
		historyRepo: persistence.NewPostgresEndpointHistoryRepository(db),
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	limit := h.parseIntParam(r, "limit", 50)
	offset := h.parseIntParam(r, "offset", 0)

	response, err := h.buildHistoryResponse(r.Context(), interfaceID, limit, offset)
	if err != nil {
		logger.Error("Build history response failed: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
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
