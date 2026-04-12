package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// UpdateEndpointsRequest represents the public endpoint update request
type UpdateEndpointsRequest struct {
	PublicIPv4         string `json:"public_ipv4"`
	PublicIPv6         string `json:"public_ipv6"`
	PublicFQDN         string `json:"public_fqdn"`
	EndpointPreference string `json:"endpoint_preference"`
	DNSIPv4Primary     string `json:"dns_ipv4_primary"`
	DNSIPv4Secondary   string `json:"dns_ipv4_secondary"`
	DNSIPv6Primary     string `json:"dns_ipv6_primary"`
	DNSIPv6Secondary   string `json:"dns_ipv6_secondary"`
}

// handleUpdatePublicEndpoints updates agent public endpoints (Admin UI)

func (g *Gateway) handleUpdatePublicEndpoints(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req UpdateEndpointsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[ERROR] Failed to decode endpoint update request for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	log.Printf("[INFO] Admin updating endpoints for agent %s - IPv4: %s, IPv6: %s, FQDN: %s, Preference: %s, DNS: %s/%s (IPv4), %s/%s (IPv6)",
		agentID, req.PublicIPv4, req.PublicIPv6, req.PublicFQDN, req.EndpointPreference,
		req.DNSIPv4Primary, req.DNSIPv4Secondary, req.DNSIPv6Primary, req.DNSIPv6Secondary)

	g.updateEndpoints(w, agentID, &req)
}

// handleAgentReportPublicEndpoints allows agents to self-report their public IPs (Agent-facing)
// IMPORTANT: This is ONLY called if agent checked /config/endpoint and got 404
// If there's a managed config, agent won't even call this endpoint
func (g *Gateway) handleAgentReportPublicEndpoints(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req UpdateEndpointsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Double-check: If there's a managed configuration, reject auto-report
	// This is a safety net in case agent didn't check properly
	db := g.dbManager.GetDB()
	var desiredState string
	err := db.QueryRowContext(r.Context(), `
		SELECT desired_state
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = 'endpoint'`,
		agentID,
	).Scan(&desiredState)

	if err == nil {
		// Managed config exists - check if it's managed by gateway
		var existingConfig map[string]interface{}
		if json.Unmarshal([]byte(desiredState), &existingConfig) == nil {
			if managed, ok := existingConfig["managed_by_gateway"].(bool); ok && managed {
				log.Printf("[WARNING] Agent %s tried to auto-report endpoints, but configuration is managed by gateway - REJECTING", agentID)
				respondWithError(w, http.StatusForbidden, "Endpoint configuration is managed by gateway - auto-detection not allowed", nil)
				return
			}
		}
	}

	log.Printf("[INFO] Agent %s reporting auto-detected public endpoints - IPv4: %s, IPv6: %s, FQDN: %s",
		agentID, req.PublicIPv4, req.PublicIPv6, req.PublicFQDN)

	g.updateEndpoints(w, agentID, &req)
}

// handleGetEndpointConfig returns endpoint configuration for agent (to check before auto-detection)
func (g *Gateway) handleGetEndpointConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	db := g.dbManager.GetDB()

	// Try to get endpoint config from agent_config_modules first
	var desiredState string
	err := db.QueryRowContext(r.Context(), `
		SELECT desired_state
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = 'endpoint'`,
		agentID,
	).Scan(&desiredState)

	if err == sql.ErrNoRows {
		// No managed config exists - agent can auto-detect
		respondWithError(w, http.StatusNotFound, "No endpoint configuration found", nil)
		return
	}

	if err != nil {
		log.Printf("[ERROR] Failed to query endpoint config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query endpoint config", nil)
		return
	}

	// Return the desired state (which includes managed_by_gateway flag)
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write([]byte(desiredState)); err != nil {
		log.Printf("Warning: Failed to write response: %v", err)
	}
}

// updateEndpoints is the shared implementation for updating endpoints
func (g *Gateway) updateEndpoints(w http.ResponseWriter, agentID string, req *UpdateEndpointsRequest) {
	db := g.dbManager.GetDB()

	// Ensure agent configuration exists
	_, _ = db.ExecContext(context.Background(), `
		INSERT INTO agent_configurations (agent_id, status)
		VALUES ($1, 'active')
		ON CONFLICT (agent_id) DO NOTHING`, agentID,
	)

	// Update agent public endpoints and DNS servers
	_, err := db.ExecContext(context.Background(), `
		UPDATE agent_configurations
		SET public_ipv4 = $1,
		    public_ipv6 = $2,
		    public_fqdn = $3,
		    endpoint_preference = $4,
		    dns_ipv4_primary = $5,
		    dns_ipv4_secondary = $6,
		    dns_ipv6_primary = $7,
		    dns_ipv6_secondary = $8,
		    updated_at = NOW()
		WHERE agent_id = $9`,
		req.PublicIPv4, req.PublicIPv6, req.PublicFQDN, req.EndpointPreference,
		req.DNSIPv4Primary, req.DNSIPv4Secondary, req.DNSIPv6Primary, req.DNSIPv6Secondary,
		agentID,
	)

	if err != nil {
		log.Printf("ERROR: Failed to update public endpoints: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update public endpoints", nil)
		return
	}

	// Write endpoint configuration to agent_config_modules for config stream
	desiredStateJSON, err := json.Marshal(map[string]interface{}{
		"public_ipv4":         req.PublicIPv4,
		"public_ipv6":         req.PublicIPv6,
		"public_fqdn":         req.PublicFQDN,
		"endpoint_preference": req.EndpointPreference,
		"dns_ipv4_primary":    req.DNSIPv4Primary,
		"dns_ipv4_secondary":  req.DNSIPv4Secondary,
		"dns_ipv6_primary":    req.DNSIPv6Primary,
		"dns_ipv6_secondary":  req.DNSIPv6Secondary,
		"managed_by_gateway":  true,
	})
	if err != nil {
		log.Printf("[ERROR] Failed to marshal endpoint config: %v", err)
	}

	_, err = db.ExecContext(context.Background(), `
		INSERT INTO agent_config_modules (agent_id, module_name, module_version, desired_state, status, auto_apply)
		VALUES ($1, 'endpoint', 1, $2, 'pending', true)
		ON CONFLICT (agent_id, module_name)
		DO UPDATE SET desired_state = EXCLUDED.desired_state,
		              module_version = 1,
		              status = 'pending',
		              updated_at = NOW()`,
		agentID, string(desiredStateJSON),
	)
	if err != nil {
		log.Printf("[ERROR] Failed to insert/update agent_config_modules: %v", err)
	} else {
		log.Printf("[INFO] Successfully saved endpoint config to agent_config_modules for agent %s", agentID)
	}

	log.Printf("[INFO] Endpoint configuration updated for agent %s - pushing to agent via WebSocket", agentID)

	// Log system activity event for endpoint configuration change
	g.logEndpointConfigurationChange(agentID, req)

	// Push config update to agent via WebSocket
	g.pushEndpointConfigToAgent(agentID, req)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Public endpoints updated successfully and pushed to agent",
	})
}

// logEndpointConfigurationChange logs system activity event for endpoint configuration changes
func (g *Gateway) logEndpointConfigurationChange(agentID string, req *UpdateEndpointsRequest) {
	db := g.dbManager.GetDB()

	// Build details message
	details := ""
	if req.PublicIPv4 != "" {
		details += "IPv4: " + req.PublicIPv4
	}
	if req.PublicIPv6 != "" {
		if details != "" {
			details += ", "
		}
		details += "IPv6: " + req.PublicIPv6
	}
	if req.PublicFQDN != "" {
		if details != "" {
			details += ", "
		}
		details += "FQDN: " + req.PublicFQDN
	}
	if req.EndpointPreference != "" {
		if details != "" {
			details += ", "
		}
		details += "Preference: " + req.EndpointPreference
	}

	// Insert system activity event
	_, err := db.ExecContext(context.Background(), `
		INSERT INTO system_activity_events (
			event_id, event_type, actor_type, actor_id, actor_username,
			target_type, target_id, target_name, details, severity, success, event_timestamp
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW()
		)`,
		generateID(),
		"endpoint_config_updated",
		"admin",
		"system",
		"Admin",
		"agent",
		agentID,
		agentID,
		details,
		"info",
		true,
	)

	if err != nil {
		log.Printf("[ERROR] Failed to log endpoint configuration change: %v", err)
	} else {
		log.Printf("[INFO] Logged endpoint configuration change for agent %s", agentID)
	}
}

// pushEndpointConfigToAgent sends endpoint configuration to agent via WebSocket
func (g *Gateway) pushEndpointConfigToAgent(agentID string, req *UpdateEndpointsRequest) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		log.Printf("[WARNING] Agent %s not connected - config will be applied on next connect", agentID)
		return
	}

	// Send config_update command to agent
	configUpdate := GatewayMessage{
		Type: "config_update",
		Data: map[string]interface{}{
			"module": "endpoint",
			"config": map[string]interface{}{
				"public_ipv4":         req.PublicIPv4,
				"public_ipv6":         req.PublicIPv6,
				"public_fqdn":         req.PublicFQDN,
				"endpoint_preference": req.EndpointPreference,
				"dns_ipv4_primary":    req.DNSIPv4Primary,
				"dns_ipv4_secondary":  req.DNSIPv4Secondary,
				"dns_ipv6_primary":    req.DNSIPv6Primary,
				"dns_ipv6_secondary":  req.DNSIPv6Secondary,
				"managed_by_gateway":  true,
			},
		},
	}

	if err := agent.SendCommand(configUpdate); err != nil {
		log.Printf("[ERROR] Failed to send config update to agent %s: %v", agentID, err)
	} else {
		log.Printf("[INFO] Config update successfully pushed to agent %s via WebSocket", agentID)
	}
}

// handleTriggerIPDetection triggers agent to re-detect public IPs (Admin UI)
func (g *Gateway) handleTriggerIPDetection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("[INFO] Triggering IP detection for agent %s", agentID)

	// Send WebSocket command to agent to trigger IP detection
	err := g.SendCommandToAgent(agentID, map[string]interface{}{
		"command": "detect_public_ip",
		"force":   true,
	})

	if err != nil {
		log.Printf("[ERROR] Failed to trigger IP detection for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to trigger IP detection: %v", err),
		})
		return
	}

	log.Printf("[SUCCESS] IP detection triggered for agent %s", agentID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "IP detection triggered successfully. New values will be available shortly.",
	})
}
