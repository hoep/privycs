package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN overlay exit history API -- split out of
// openvpn_overlay_exits_api.go for cohesion. Pure same-package relocation,
// no logic change.

// ============================================================================
// OpenVPN Overlay Exit History API
// ============================================================================

// OpenVPNOverlayExitHistoryEntry represents a history-like entry for exit status
type OpenVPNOverlayExitHistoryEntry struct {
	ID            int       `json:"id"`
	EventType     string    `json:"event_type"`
	CreatedAt     time.Time `json:"created_at"`
	ExitID        int       `json:"exit_id"`
	ExitName      string    `json:"exit_name"`
	ExitCountry   string    `json:"exit_country"`
	ProviderName  string    `json:"provider_name"`
	OldStatus     string    `json:"old_status,omitempty"`
	NewStatus     string    `json:"new_status"`
	LatencyMs     int       `json:"latency_ms"`
	TriggerReason string    `json:"trigger_reason,omitempty"`
	AgentID       string    `json:"agent_id,omitempty"`
	EventSummary  string    `json:"event_summary"`
}

// HandleGetOpenVPNOverlayExitHistory retrieves exit status history
// Since there's no dedicated history table yet, this returns current status of all exits
// formatted as history-like entries showing their current state
func (g *Gateway) HandleGetOpenVPNOverlayExitHistory(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Parse query parameters
	hoursStr := r.URL.Query().Get("hours")
	hours := 24
	if hoursStr != "" {
		if parsed, err := strconv.Atoi(hoursStr); err == nil && parsed > 0 {
			hours = parsed
		}
	}
	_ = hours // Will use when we have proper history tracking

	eventType := r.URL.Query().Get("event_type")

	// Get all providers
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(g.dbManager.GetDB())
	providers, err := providerRepo.ListAll(ctx)
	if err != nil {
		logger.Error("Failed to get OpenVPN overlay providers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get providers", nil)
		return
	}

	// Build provider name lookup
	providerNames := make(map[int]string)
	for _, p := range providers {
		providerNames[p.ID] = p.Name
	}

	// Get all exits
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(g.dbManager.GetDB())
	var allExits []*entities.OpenVPNOverlayExit

	for _, provider := range providers {
		exits, err := exitRepo.GetByProviderID(ctx, provider.ID)
		if err != nil {
			logger.Error("Failed to get exits for provider %d: %v", provider.ID, err)
			continue
		}
		allExits = append(allExits, exits...)
	}

	// Build history entries from current exit states
	entries := []OpenVPNOverlayExitHistoryEntry{}

	for _, exit := range allExits {
		// Determine event type based on current status
		currentEventType := "health_change"
		status := exit.HealthStatus.String()
		if !exit.IsActive {
			status = "inactive"
		}

		// Filter by event type if specified
		if eventType != "" && eventType != currentEventType {
			continue
		}

		// Get pointer values safely
		countryCode := ""
		if exit.CountryCode != nil {
			countryCode = *exit.CountryCode
		}
		latencyMs := 0
		if exit.LatencyMs != nil {
			latencyMs = *exit.LatencyMs
		}

		// Build summary
		var summary string
		if exit.IsActive {
			summary = fmt.Sprintf("%s: %s (latency: %dms)", exit.ExitName, status, latencyMs)
		} else {
			summary = fmt.Sprintf("%s: inactive", exit.ExitName)
		}

		entry := OpenVPNOverlayExitHistoryEntry{
			ID:           exit.ID,
			EventType:    currentEventType,
			CreatedAt:    exit.UpdatedAt,
			ExitID:       exit.ID,
			ExitName:     exit.ExitName,
			ExitCountry:  countryCode,
			ProviderName: providerNames[exit.ProviderID],
			NewStatus:    status,
			LatencyMs:    latencyMs,
			EventSummary: summary,
		}

		entries = append(entries, entry)
	}

	// Calculate stats
	healthChanges := len(entries)
	var reroutes, assignments int // Will be populated when we have proper history

	response := map[string]interface{}{
		"history":     entries,
		"total_count": len(entries),
		"limit":       50,
		"offset":      0,
		"stats": map[string]int{
			"health_changes":     healthChanges,
			"client_reroutes":    reroutes,
			"client_assignments": assignments,
		},
	}

	g.respondJSON(w, response)
}
