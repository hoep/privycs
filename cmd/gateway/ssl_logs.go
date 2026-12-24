package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// GetDeploymentLogs returns deployment logs

func (h *SSLAPIHandler) GetDeploymentLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	limit := 100
	offset := 0
	level := r.URL.Query().Get("level")
	operation := r.URL.Query().Get("operation")

	query := `
		SELECT id, operation_type, operation_status, log_level, message,
		       progress_percentage, started_at, completed_at, created_at
		FROM ssl_deployment_logs
		WHERE configuration_id = (SELECT id FROM ssl_configurations WHERE domain = $1)
	`

	args := []interface{}{domain}
	argCount := 1

	if level != "" {
		argCount++
		query += fmt.Sprintf(" AND log_level = $%d", argCount)
		args = append(args, level)
	}

	if operation != "" {
		argCount++
		query += fmt.Sprintf(" AND operation_type = $%d", argCount)
		args = append(args, operation)
	}

	// fmt.Sprintf, not a bare string. This line read
	//
	//     query += " ORDER BY created_at DESC LIMIT $%d OFFSET $%d"
	//
	// so the SQL carried the literal text "$%d" instead of a placeholder
	// number, and the query was a syntax error on every call -- this endpoint
	// returned 500 unconditionally. The AND clauses a few lines above use
	// fmt.Sprintf correctly, which is what made the omission easy to miss.
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		argCount+1, argCount+2)
	args = append(args, limit)
	args = append(args, offset)

	rows, err := h.getDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		logger.Info("Error fetching deployment logs: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	logs := []map[string]interface{}{}
	for rows.Next() {
		var log struct {
			ID                 int        `json:"id"`
			OperationType      string     `json:"operationType"`
			OperationStatus    string     `json:"operationStatus"`
			LogLevel           string     `json:"level"`
			Message            string     `json:"message"`
			ProgressPercentage int        `json:"progress"`
			StartedAt          time.Time  `json:"startedAt"`
			CompletedAt        *time.Time `json:"completedAt"`
			CreatedAt          time.Time  `json:"timestamp"`
		}

		err := rows.Scan(&log.ID, &log.OperationType, &log.OperationStatus,
			&log.LogLevel, &log.Message, &log.ProgressPercentage,
			&log.StartedAt, &log.CompletedAt, &log.CreatedAt)
		if err != nil {
			continue
		}

		logs = append(logs, map[string]interface{}{
			"id":        log.ID,
			"operation": log.OperationType,
			"status":    log.OperationStatus,
			"level":     log.LogLevel,
			"message":   log.Message,
			"progress":  log.ProgressPercentage,
			"timestamp": log.CreatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		logger.Info("Error fetching deployment logs: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, logs)
}

// ClearDeploymentLogs clears deployment logs
func (h *SSLAPIHandler) ClearDeploymentLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var request struct {
		OlderThan *time.Time `json:"olderThan"`
	}
	_ = json.NewDecoder(r.Body).Decode(&request)

	query := `
		DELETE FROM ssl_deployment_logs
		WHERE configuration_id = (SELECT id FROM ssl_configurations WHERE domain = $1)
	`
	args := []interface{}{domain}

	if request.OlderThan != nil {
		query += " AND created_at < $2"
		args = append(args, request.OlderThan)
	}

	result, err := h.getDB().ExecContext(r.Context(), query, args...)
	if err != nil {
		logger.Info("Error clearing deployment logs: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to clear logs", nil)
		return
	}

	rowsAffected, _ := result.RowsAffected()

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success":     true,
		"rowsDeleted": rowsAffected,
		"message":     fmt.Sprintf("Cleared %d log entries", rowsAffected),
	})
}

// StreamDeploymentLogs streams deployment logs in real-time
func (h *SSLAPIHandler) StreamDeploymentLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	// Set headers for SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "Streaming not supported", nil)
		return
	}

	// Send logs as they arrive
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	lastID := 0
	for {
		select {
		case <-r.Context().Done():
			return

		case <-ticker.C:
			// Fetch new logs
			query := `
				SELECT id, operation_type, operation_status, log_level, message,
				       progress_percentage, created_at
				FROM ssl_deployment_logs
				WHERE configuration_id = (SELECT id FROM ssl_configurations WHERE domain = $1)
				  AND id > $2
				ORDER BY id ASC
				LIMIT 10
			`

			rows, err := h.getDB().QueryContext(r.Context(), query, domain, lastID)
			if err != nil {
				continue
			}

			for rows.Next() {
				var log struct {
					ID                 int       `json:"id"`
					OperationType      string    `json:"operation"`
					OperationStatus    string    `json:"status"`
					LogLevel           string    `json:"level"`
					Message            string    `json:"message"`
					ProgressPercentage int       `json:"progress"`
					CreatedAt          time.Time `json:"timestamp"`
				}

				err := rows.Scan(&log.ID, &log.OperationType, &log.OperationStatus,
					&log.LogLevel, &log.Message, &log.ProgressPercentage, &log.CreatedAt)
				if err != nil {
					continue
				}

				lastID = log.ID

				data, _ := json.Marshal(log)
				fmt.Fprintf(w, "data: %s\n\n", data)
				flusher.Flush()
			}
			logIncompleteRead("the certificate log", rows, nil)
			_ = rows.Close()
		}
	}
}
