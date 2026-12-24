package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// GetEvents returns SSL events

func (h *SSLAPIHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	limit := 50
	offset := 0
	eventType := r.URL.Query().Get("eventType")
	eventLevel := r.URL.Query().Get("eventLevel")

	query := `
		SELECT e.id, e.event_type, e.event_level, e.event_message, e.event_data,
		       e.source, e.notification_sent, e.created_at
		FROM ssl_events e
		JOIN ssl_configurations c ON c.id = e.configuration_id
		WHERE c.domain = $1
	`

	args := []interface{}{domain}
	argCount := 1

	if eventType != "" {
		argCount++
		query += fmt.Sprintf(" AND e.event_type = $%d", argCount)
		args = append(args, eventType)
	}

	if eventLevel != "" {
		argCount++
		query += fmt.Sprintf(" AND e.event_level = $%d", argCount)
		args = append(args, eventLevel)
	}

	// fmt.Sprintf, not a bare string. This line read
	//
	//     query += " ORDER BY e.created_at DESC LIMIT $%d OFFSET $%d"
	//
	// so the SQL carried the literal text "$%d" instead of a placeholder
	// number, and the query was a syntax error on every call -- this endpoint
	// returned 500 unconditionally. The AND clauses a few lines above use
	// fmt.Sprintf correctly, which is what made the omission easy to miss.
	query += fmt.Sprintf(" ORDER BY e.created_at DESC LIMIT $%d OFFSET $%d",
		argCount+1, argCount+2)
	args = append(args, limit)
	args = append(args, offset)

	rows, err := h.getDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		logger.Info("Error fetching events: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	events := []map[string]interface{}{}
	for rows.Next() {
		var event struct {
			ID               int             `json:"id"`
			EventType        string          `json:"type"`
			EventLevel       string          `json:"level"`
			EventMessage     string          `json:"message"`
			EventData        json.RawMessage `json:"data"`
			Source           string          `json:"source"`
			NotificationSent bool            `json:"notificationSent"`
			CreatedAt        time.Time       `json:"timestamp"`
		}

		err := rows.Scan(&event.ID, &event.EventType, &event.EventLevel,
			&event.EventMessage, &event.EventData, &event.Source,
			&event.NotificationSent, &event.CreatedAt)
		if err != nil {
			continue
		}

		events = append(events, map[string]interface{}{
			"id":               event.ID,
			"type":             event.EventType,
			"level":            event.EventLevel,
			"message":          event.EventMessage,
			"data":             event.EventData,
			"source":           event.Source,
			"notificationSent": event.NotificationSent,
			"timestamp":        event.CreatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		logger.Info("Error fetching events: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, events)
}

// Helper method for logging events
func (h *SSLAPIHandler) logEvent(domain, eventType, eventLevel, eventMessage string, eventData interface{}) {
	configID := h.getConfigID(domain)
	if configID == 0 && domain != "" {
		return
	}

	data, _ := json.Marshal(eventData)

	query := `
		INSERT INTO ssl_events (
			configuration_id, event_type, event_level, event_message, event_data, source
		) VALUES ($1, $2, $3, $4, $5, $6)
	`

	// The error was discarded here, which is why nobody noticed that ssl_events did
	// not exist: nine call sites wrote into nothing for as long as the table was
	// missing. Logged at Warning rather than Error -- a lost event should not read as
	// louder than the operation it describes -- but it is no longer silent.
	if _, err := h.getDB().ExecContext(context.Background(), query,
		configID, eventType, eventLevel, eventMessage, data, "api"); err != nil {
		logger.Warning("ssl: cannot record event %q for configuration %d: %v",
			eventType, configID, err)
	}
}

// Helper method for logging deployment operations
func (h *SSLAPIHandler) logDeployment(domain, operationType, operationStatus, logLevel, message string, progress int) {
	configID := h.getConfigID(domain)
	if configID == 0 {
		return
	}

	query := `
		INSERT INTO ssl_deployment_logs (
			configuration_id, operation_type, operation_status, log_level,
			message, progress_percentage
		) VALUES ($1, $2, $3, $4, $5, $6)
	`

	// Same reason as logEvent above: twenty-six call sites wrote here and discarded
	// the result, so a missing ssl_deployment_logs table cost every deployment log
	// without a trace.
	if _, err := h.getDB().ExecContext(context.Background(), query,
		configID, operationType, operationStatus, logLevel, message, progress); err != nil {
		logger.Warning("ssl: cannot record deployment log %q/%q for configuration %d: %v",
			operationType, operationStatus, configID, err)
	}
}

// Helper method to get configuration ID by domain
func (h *SSLAPIHandler) getConfigID(domain string) int {
	var id int
	query := "SELECT id FROM ssl_configurations WHERE domain = $1"
	_ = h.getDB().QueryRowContext(context.Background(), query, domain).Scan(&id)
	return id
}
