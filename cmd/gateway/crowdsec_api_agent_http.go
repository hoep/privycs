package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// AGENT-FACING HTTP ENDPOINTS (Agent → Gateway)
// ============================================================================
// This file contains HTTP handlers for agent-to-gateway communication
// Agents report metrics, alerts, and decisions to the gateway

// handleReportCrowdSecMetrics handles metrics reporting from agent

func (g *Gateway) handleReportCrowdSecMetrics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Decode and validate raw metrics data
	rawData, err := g.decodeAndValidateMetricsRequest(r, agentID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Convert to CrowdSecMetrics struct
	req, err := g.convertRawMetricsToStruct(rawData, agentID)
	if err != nil {
		logger.Error("Failed to convert metrics data: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to process metrics", nil)
		return
	}

	// Store metrics in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.RecordMetrics(r.Context(), req); err != nil {
		logger.Error("Failed to record CrowdSec metrics for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to record metrics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Metrics recorded successfully",
	})
}

// decodeAndValidateMetricsRequest decodes and validates the metrics request
func (g *Gateway) decodeAndValidateMetricsRequest(r *http.Request, agentID string) (map[string]interface{}, error) {
	var rawData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&rawData); err != nil {
		return nil, fmt.Errorf("Invalid request body: %w", err)
	}

	// Validate agent_id matches. Previously this returned http.ErrAbortHandler --
	// a sentinel meant to be PANICked to drop the connection, not returned as a
	// user-facing error; its .Error() string ("net/http: abort Handler") leaked
	// into the 400 response body. Return a meaningful message instead.
	if rawAgentID, ok := rawData["agent_id"].(string); !ok || rawAgentID != agentID {
		return nil, fmt.Errorf("Agent ID mismatch")
	}

	return rawData, nil
}

// convertRawMetricsToStruct converts raw metrics data to CrowdSecMetrics struct
func (g *Gateway) convertRawMetricsToStruct(rawData map[string]interface{}, agentID string) (*CrowdSecMetrics, error) {
	// Convert to JSON bytes for proper array handling
	jsonBytes, err := json.Marshal(rawData)
	if err != nil {
		return nil, err
	}

	// Debug log to see what we're receiving
	logger.Debug("CrowdSec metrics received for agent %s - collections_list present: %v, scenarios_list present: %v",
		agentID, rawData["collections_list"] != nil, rawData["scenarios_list"] != nil)

	var req CrowdSecMetrics
	if err := json.Unmarshal(jsonBytes, &req); err != nil {
		return nil, err
	}

	// Debug log after unmarshalling
	logger.Debug("CrowdSec metrics after unmarshal - CollectionsList length: %d, ScenariosList length: %d",
		len(req.CollectionsList), len(req.ScenariosList))

	return &req, nil
}

// handleReportCrowdSecAlert handles alert reporting from agent
func (g *Gateway) handleReportCrowdSecAlert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Accept raw JSON map from cscli alerts list -o json
	var rawAlert map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&rawAlert); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Convert raw cscli alert to CrowdSecAlert struct
	alert := g.convertRawAlertToStruct(agentID, rawAlert)

	// Store alert in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateAlert(r.Context(), alert); err != nil {
		logger.Error("Failed to create CrowdSec alert for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create alert", nil)
		return
	}

	// TODO: Trigger notification if configured

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"message":  "Alert recorded successfully",
		"alert_id": alert.ID,
	})
}

// convertRawAlertToStruct converts raw cscli JSON to CrowdSecAlert struct
func (g *Gateway) convertRawAlertToStruct(agentID string, raw map[string]interface{}) *CrowdSecAlert {
	alert := &CrowdSecAlert{
		AgentID: agentID,
	}

	// Extract basic fields
	g.extractAlertBasicFields(alert, raw)

	// Extract timestamps
	g.extractAlertTimestamps(alert, raw)

	// Extract source IP
	g.extractAlertSourceIP(alert, raw)

	// Extract decisions and metadata
	g.extractAlertDecisionsAndMetadata(alert, raw)

	return alert
}

// extractAlertBasicFields extracts basic string and numeric fields from raw alert
func (g *Gateway) extractAlertBasicFields(alert *CrowdSecAlert, raw map[string]interface{}) {
	if scenario, ok := raw["scenario"].(string); ok {
		alert.Scenario = scenario
	}
	if message, ok := raw["message"].(string); ok {
		alert.Message = message
	}
	if eventsCount, ok := raw["events_count"].(float64); ok {
		alert.EventsCount = int(eventsCount)
	}
	if capacity, ok := raw["capacity"].(float64); ok {
		cap := int(capacity)
		alert.Capacity = &cap
	}
	if leakspeed, ok := raw["leakspeed"].(string); ok {
		alert.Leakspeed = &leakspeed
	}
	if simulated, ok := raw["simulated"].(bool); ok {
		alert.Simulated = simulated
	}
	if uuid, ok := raw["uuid"].(string); ok {
		alert.AlertID = &uuid
	}
}

// extractAlertTimestamps extracts and parses timestamp fields from raw alert
func (g *Gateway) extractAlertTimestamps(alert *CrowdSecAlert, raw map[string]interface{}) {
	if createdAt, ok := raw["created_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
			alert.CreatedAt = t
		}
	}
	if startsAt, ok := raw["start_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, startsAt); err == nil {
			alert.StartsAt = &t
		}
	}
	if stopsAt, ok := raw["stop_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, stopsAt); err == nil {
			alert.StopsAt = &t
		}
	}
}

// extractAlertSourceIP extracts source IP address from raw alert
func (g *Gateway) extractAlertSourceIP(alert *CrowdSecAlert, raw map[string]interface{}) {
	if source, ok := raw["source"].(map[string]interface{}); ok {
		if ipStr, ok := source["ip"].(string); ok {
			if ip := net.ParseIP(ipStr); ip != nil {
				alert.IPAddress = &ip
			}
		}
	}
}

// extractAlertDecisionsAndMetadata extracts decisions and metadata JSON from raw alert
func (g *Gateway) extractAlertDecisionsAndMetadata(alert *CrowdSecAlert, raw map[string]interface{}) {
	// Store full decisions as JSON
	if decisions, ok := raw["decisions"]; ok {
		if decisionsJSON, err := json.Marshal(decisions); err == nil {
			alert.Decisions = json.RawMessage(decisionsJSON)
		}
	}

	// Store meta, source, and events as metadata
	metadata := make(map[string]interface{})
	if meta, ok := raw["meta"]; ok {
		metadata["meta"] = meta
	}
	if source, ok := raw["source"]; ok {
		metadata["source"] = source
	}
	if events, ok := raw["events"]; ok {
		metadata["events"] = events
	}
	if len(metadata) > 0 {
		if metadataJSON, err := json.Marshal(metadata); err == nil {
			alert.Metadata = json.RawMessage(metadataJSON)
		}
	}
}

// handleReportCrowdSecDecision handles decision reporting from agent
func (g *Gateway) handleReportCrowdSecDecision(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req CrowdSecDecision
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Set agent_id
	req.AgentID = agentID

	// Store decision in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(r.Context(), &req); err != nil {
		logger.Error("Failed to create CrowdSec decision for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create decision", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":     true,
		"message":     "Decision recorded successfully",
		"decision_id": req.ID,
	})
}
