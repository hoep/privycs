package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/pkg/logger"
)

// handleGetSystemActivity returns system activity events with filtering
// GET /api/v1/system-activity?range=1h&limit=50&category=auth&severity=warning

func (g *Gateway) handleGetSystemActivity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	// Parse query parameters
	rangeParam := r.URL.Query().Get("range")
	limitStr := r.URL.Query().Get("limit")
	category := r.URL.Query().Get("category")
	severity := r.URL.Query().Get("severity")

	// Default values
	if rangeParam == "" {
		rangeParam = "24h"
	}
	limit := 50
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil {
			limit = parsedLimit
		}
	}

	// Build WHERE clause for filters
	whereConditions := "WHERE 1=1"
	args := []interface{}{}
	argCounter := 1

	// Time range filter
	if rangeParam != "all" {
		var interval string
		switch rangeParam {
		case "1h":
			interval = "1 hour"
		case "24h":
			interval = "24 hours"
		case "7d":
			interval = "7 days"
		case "30d":
			interval = "30 days"
		default:
			interval = "24 hours"
		}
		whereConditions += " AND event_timestamp >= NOW() - INTERVAL '" + interval + "'"
	}

	// Category filter
	if category != "" {
		whereConditions += " AND event_category = $" + strconv.Itoa(argCounter)
		args = append(args, category)
		argCounter++
	}

	// Severity filter
	if severity != "" {
		whereConditions += " AND severity = $" + strconv.Itoa(argCounter)
		args = append(args, severity)
		argCounter++
	}

	// Query database
	query := `
		SELECT
			id, event_id, event_type, event_category, event_timestamp,
			actor_type, actor_id, actor_username, actor_ip_address,
			target_type, target_id, target_name,
			severity, success, error_message, metadata,
			session_id, request_id, user_agent
		FROM system_activity_events
		` + whereConditions + `
		ORDER BY event_timestamp DESC
		LIMIT $` + strconv.Itoa(argCounter)

	args = append(args, limit)

	rows, err := g.dbManager.GetDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		logger.Error("Failed to query system activity events: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database query failed", nil)
		return
	}
	defer func() {
		_ = rows.Close()
	}()

	events := []map[string]interface{}{}
	for rows.Next() {
		var (
			id, eventID, eventType, eventCategory                                string
			actorType, actorID, actorUsername, targetType, targetID, targetName  *string
			severity, errorMessage, sessionID, requestID, userAgent, actorIPAddr *string
			eventTimestamp                                                       interface{}
			success                                                              bool
			metadata                                                             []byte
		)

		err := rows.Scan(
			&id, &eventID, &eventType, &eventCategory, &eventTimestamp,
			&actorType, &actorID, &actorUsername, &actorIPAddr,
			&targetType, &targetID, &targetName,
			&severity, &success, &errorMessage, &metadata,
			&sessionID, &requestID, &userAgent,
		)
		if err != nil {
			logger.Error("Failed to scan system activity event: %v", err)
			continue
		}

		event := map[string]interface{}{
			"id":             id,
			"event_id":       eventID,
			"type":           "system",
			"event_type":     eventType,
			"event_category": eventCategory,
			"timestamp":      eventTimestamp,
			"actor_type":     actorType,
			"actor_id":       actorID,
			"actor_username": actorUsername,
			"actor_ip":       actorIPAddr,
			"target_type":    targetType,
			"target_id":      targetID,
			"target_name":    targetName,
			"severity":       severity,
			"success":        success,
			"error_message":  errorMessage,
			"session_id":     sessionID,
			"request_id":     requestID,
			"user_agent":     userAgent,
		}

		// Parse metadata JSON
		if metadata != nil {
			var metadataMap map[string]interface{}
			if err := json.Unmarshal(metadata, &metadataMap); err == nil {
				event["metadata"] = metadataMap
			}
		}

		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query system activity events: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database query failed", nil)
		return
	}

	// Send response
	response := map[string]interface{}{
		"status": "success",
		"count":  len(events),
		"events": events,
		"filters": map[string]interface{}{
			"range":    rangeParam,
			"limit":    limit,
			"category": category,
			"severity": severity,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}
