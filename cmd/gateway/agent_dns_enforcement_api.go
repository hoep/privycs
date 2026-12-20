package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// AgentDNSEnforcementConfig represents the per-agent DNS bypass enforcement
// settings. Mode controls how the agent's iptables/ipset rules are
// configured to interfere with client-side DoH/DoT bypass attempts. The
// primary DNS IPs are the resolvers the agent pushes to its clients
// (existing dns_ipv4_primary / dns_ipv6_primary columns) and are exposed
// here so the operator UI can edit them in the same place as the mode.
type AgentDNSEnforcementConfig struct {
	Mode             string `json:"dns_enforcement_mode"` // off | block_bypass | force_via_redirect
	DNSIPv4Primary   string `json:"dns_ipv4_primary"`
	DNSIPv6Primary   string `json:"dns_ipv6_primary"`
	DNSIPv4Secondary string `json:"dns_ipv4_secondary,omitempty"`
	DNSIPv6Secondary string `json:"dns_ipv6_secondary,omitempty"`
}

// validDNSEnforcementModes mirrors the DB CHECK constraint added in
// migration 133. Keep in sync — a mode value rejected here also gets
// rejected by the DB but with a less friendly error.
var validDNSEnforcementModes = map[string]bool{
	"off":                true,
	"block_bypass":       true,
	"force_via_redirect": true,
}

// handleGetAgentDNSEnforcement returns the current DNS-enforcement settings
// for an agent. Used by the frontend's Agent Settings panel.
func (g *Gateway) handleGetAgentDNSEnforcement(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	var cfg AgentDNSEnforcementConfig
	err := repository.NewDNSAgentConfigSQL(g.dbManager.GetDB()).
		GetDNSEnforcementRow(r.Context(), agentID).Scan(
		&cfg.Mode,
		&cfg.DNSIPv4Primary,
		&cfg.DNSIPv6Primary,
		&cfg.DNSIPv4Secondary,
		&cfg.DNSIPv6Secondary,
	)
	if err == sql.ErrNoRows {
		// Brand-new agent that hasn't been seen yet — return defaults so
		// the UI can render an editable form rather than a 404.
		cfg = AgentDNSEnforcementConfig{Mode: "off"}
	} else if err != nil {
		logger.Error("Failed to load DNS enforcement for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load configuration", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"config":  cfg,
	})
}

// handleUpdateAgentDNSEnforcement persists new DNS-enforcement settings and
// pushes them to the agent immediately if it's connected. The mode is
// CHECK-validated at the DB layer too, but we validate up-front here for
// a cleaner error message.
func (g *Gateway) handleUpdateAgentDNSEnforcement(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	var req AgentDNSEnforcementConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if !validDNSEnforcementModes[req.Mode] {
		respondWithError(w, http.StatusBadRequest,
			"dns_enforcement_mode must be one of: off, block_bypass, force_via_redirect", nil)
		return
	}

	// The addresses become iptables DNAT/allow targets on the agent; they were
	// stored unchecked.
	for _, f := range []struct {
		name, val string
		v6        bool
	}{
		{"dns_ipv4_primary", req.DNSIPv4Primary, false},
		{"dns_ipv4_secondary", req.DNSIPv4Secondary, false},
		{"dns_ipv6_primary", req.DNSIPv6Primary, true},
		{"dns_ipv6_secondary", req.DNSIPv6Secondary, true},
	} {
		if f.val == "" {
			continue
		}
		ip := net.ParseIP(f.val)
		if ip == nil || (ip.To4() == nil) != f.v6 {
			family := "IPv4"
			if f.v6 {
				family = "IPv6"
			}
			respondWithError(w, http.StatusBadRequest, fmt.Sprintf("%s must be an %s address", f.name, family), nil)
			return
		}
	}

	result, err := repository.NewDNSAgentConfigSQL(g.dbManager.GetDB()).UpdateDNSEnforcement(r.Context(),
		req.Mode,
		req.DNSIPv4Primary,
		req.DNSIPv6Primary,
		req.DNSIPv4Secondary,
		req.DNSIPv6Secondary,
		agentID,
	)
	if err != nil {
		logger.Error("Failed to update DNS enforcement for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update configuration", nil)
		return
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		respondWithError(w, http.StatusNotFound, "Agent not found", nil)
		return
	}

	logger.Info("Updated DNS enforcement for agent %s: mode=%s, primary_v4=%s, primary_v6=%s",
		agentID, req.Mode, req.DNSIPv4Primary, req.DNSIPv6Primary)

	// Push to the agent immediately if it's connected. sendSystemConfig
	// reads the row we just wrote, so the agent's iptables get rebuilt
	// within one WebSocket round-trip. If the agent isn't connected,
	// it'll pick up the new mode on its next reconnect — also fine.
	g.agentsMutex.RLock()
	agent, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()
	if connected {
		g.sendSystemConfig(agent)
	}

	g.respondJSON(w, map[string]interface{}{
		"agent_connected": connected,
		"success":         true,
		"message":         "DNS enforcement updated",
	})
}
