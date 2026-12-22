package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// UpdateEndpointsRequest represents the public endpoint update request
type UpdateEndpointsRequest struct {
	PublicIPv4         string `json:"public_ipv4"`
	PublicIPv6         string `json:"public_ipv6"`
	PublicFQDN         string `json:"public_fqdn"`
	EndpointPreference string `json:"endpoint_preference"`
	// The DNS servers are optional: a request without them keeps the stored
	// ones. Until v0.9.6.39 every save of the Endpoints page, which never
	// sends them, wrote them as empty and VPN clients lost their DNS servers.
	DNSIPv4Primary   *string `json:"dns_ipv4_primary,omitempty"`
	DNSIPv4Secondary *string `json:"dns_ipv4_secondary,omitempty"`
	DNSIPv6Primary   *string `json:"dns_ipv6_primary,omitempty"`
	DNSIPv6Secondary *string `json:"dns_ipv6_secondary,omitempty"`
}

func strOrEmpty(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// handleUpdatePublicEndpoints updates agent public endpoints (Admin UI)

func (g *Gateway) handleUpdatePublicEndpoints(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req UpdateEndpointsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode endpoint update request for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	logger.Info("Admin updating endpoints for agent %s - IPv4: %s, IPv6: %s, FQDN: %s, Preference: %s, DNS: %s/%s (IPv4), %s/%s (IPv6)",
		agentID, req.PublicIPv4, req.PublicIPv6, req.PublicFQDN, req.EndpointPreference,
		strOrEmpty(req.DNSIPv4Primary), strOrEmpty(req.DNSIPv4Secondary), strOrEmpty(req.DNSIPv6Primary), strOrEmpty(req.DNSIPv6Secondary))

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
	err := repository.NewAgentConfigEndpointsSQL(db).
		GetEndpointModuleDesiredStateRow(r.Context(), agentID).Scan(&desiredState)

	if err == nil {
		// Managed config exists - check if it's managed by gateway
		var existingConfig map[string]interface{}
		if json.Unmarshal([]byte(desiredState), &existingConfig) == nil {
			if managed, ok := existingConfig["managed_by_gateway"].(bool); ok && managed {
				logger.Warning("Agent %s tried to auto-report endpoints, but configuration is managed by gateway - REJECTING", agentID)
				respondWithError(w, http.StatusForbidden, "Endpoint configuration is managed by gateway - auto-detection not allowed", nil)
				return
			}
		}
	}

	logger.Info("Agent %s reporting auto-detected public endpoints - IPv4: %s, IPv6: %s, FQDN: %s",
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
	err := repository.NewAgentConfigEndpointsSQL(db).
		GetEndpointModuleDesiredStateRow(r.Context(), agentID).Scan(&desiredState)

	if err == sql.ErrNoRows {
		// No managed config exists - agent can auto-detect
		respondWithError(w, http.StatusNotFound, "No endpoint configuration found", nil)
		return
	}

	if err != nil {
		logger.Error("Failed to query endpoint config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query endpoint config", nil)
		return
	}

	// Return the desired state (which includes managed_by_gateway flag)
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write([]byte(desiredState)); err != nil {
		logger.Warning("Failed to write response: %v", err)
	}
}

// updateEndpoints is the shared implementation for updating endpoints
// validateEndpointsRequest checks the endpoint values before they are stored
// and written into every client configuration as the WireGuard Endpoint. They
// were stored unchecked.
func validateEndpointsRequest(req *UpdateEndpointsRequest) error {
	addr := func(name, v string, v6 bool) error {
		if v == "" {
			return nil
		}
		ip := net.ParseIP(v)
		if ip == nil || (ip.To4() == nil) != v6 {
			family := "IPv4"
			if v6 {
				family = "IPv6"
			}
			return fmt.Errorf("%s must be an %s address", name, family)
		}
		return nil
	}
	if err := addr("public_ipv4", req.PublicIPv4, false); err != nil {
		return err
	}
	if err := addr("public_ipv6", req.PublicIPv6, true); err != nil {
		return err
	}
	if req.PublicFQDN != "" && !isValidFQDN(req.PublicFQDN) {
		return fmt.Errorf("public_fqdn %q is not a valid host name", req.PublicFQDN)
	}
	switch req.EndpointPreference {
	case "", "auto", "fqdn", "ipv4", "ipv6":
	default:
		return fmt.Errorf("endpoint_preference must be auto, fqdn, ipv4 or ipv6")
	}
	for _, d := range []struct {
		name string
		v    *string
		v6   bool
	}{
		{"dns_ipv4_primary", req.DNSIPv4Primary, false}, {"dns_ipv4_secondary", req.DNSIPv4Secondary, false},
		{"dns_ipv6_primary", req.DNSIPv6Primary, true}, {"dns_ipv6_secondary", req.DNSIPv6Secondary, true},
	} {
		if d.v != nil {
			if err := addr(d.name, *d.v, d.v6); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *Gateway) updateEndpoints(w http.ResponseWriter, agentID string, req *UpdateEndpointsRequest) {
	if err := validateEndpointsRequest(req); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	endpointRepo := repository.NewAgentConfigEndpointsSQL(g.dbManager.GetDB())

	// Ensure agent configuration exists
	_ = endpointRepo.EnsureAgentConfiguration(context.Background(), agentID)

	// Update agent public endpoints and DNS servers
	err := endpointRepo.UpdateAgentEndpoints(context.Background(),
		req.PublicIPv4, req.PublicIPv6, req.PublicFQDN, req.EndpointPreference,
		req.DNSIPv4Primary, req.DNSIPv4Secondary, req.DNSIPv6Primary, req.DNSIPv6Secondary,
		agentID,
	)

	if err != nil {
		logger.Error("Failed to update public endpoints: %v", err)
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
		logger.Error("Failed to marshal endpoint config: %v", err)
	}

	err = endpointRepo.UpsertEndpointConfigModule(context.Background(), agentID, string(desiredStateJSON))
	if err != nil {
		logger.Error("Failed to insert/update agent_config_modules: %v", err)
	} else {
		logger.Info("Successfully saved endpoint config to agent_config_modules for agent %s", agentID)
	}

	logger.Info("Endpoint configuration updated for agent %s - pushing to agent via WebSocket", agentID)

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
	err := repository.NewAgentConfigEndpointsSQL(g.dbManager.GetDB()).
		InsertSystemActivityEvent(context.Background(),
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
		logger.Error("Failed to log endpoint configuration change: %v", err)
	} else {
		logger.Info("Logged endpoint configuration change for agent %s", agentID)
	}
}

// pushEndpointConfigToAgent sends endpoint configuration to agent via WebSocket
func (g *Gateway) pushEndpointConfigToAgent(agentID string, req *UpdateEndpointsRequest) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		logger.Warning("Agent %s not connected - config will be applied on next connect", agentID)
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
		logger.Error("Failed to send config update to agent %s: %v", agentID, err)
	} else {
		logger.Info("Config update successfully pushed to agent %s via WebSocket", agentID)
	}
}

// handleTriggerIPDetection triggers agent to re-detect public IPs (Admin UI)
func (g *Gateway) handleTriggerIPDetection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	logger.Info("Triggering IP detection for agent %s", agentID)

	// "Reset to Agent Values" calls this. After the first save the endpoint
	// module carries the admin lock, and every report the site sent back was
	// dropped, so the button changed nothing. The lock is released first;
	// the next save on the page sets it again.
	if err := repository.NewAgentConfigEndpointsSQL(g.dbManager.GetDB()).
		ReleaseEndpointAdminLock(r.Context(), agentID); err != nil {
		logger.Error("Failed to release the endpoint admin lock for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to turn auto-detection back on", nil)
		return
	}

	// Send WebSocket command to agent to trigger IP detection
	err := g.SendCommandToAgent(agentID, map[string]interface{}{
		"command": "detect_public_ip",
		"force":   true,
	})

	if err != nil {
		logger.Error("Failed to trigger IP detection for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Auto-detection is on again, but the site could not be asked for its addresses now (%v). It reports them when it next connects.", err),
		})
		return
	}

	logger.Info("[SUCCESS] IP detection triggered for agent %s", agentID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "IP detection triggered successfully. New values will be available shortly.",
	})
}
