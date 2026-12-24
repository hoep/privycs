package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleTestDomainRoutingGroup runs live diagnostic checks on the agent
func (g *Gateway) HandleTestDomainRoutingGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	group, err := repo.GetGroup(ctx, groupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Group not found", nil)
			return
		}
		logger.Error("Failed to get group for test: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get group", nil)
		return
	}

	// Find connected agent
	g.agentsMutex.RLock()
	agent, exists := g.agents[group.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		respondSiteOffline(w)
		return
	}

	// Separate domains from CIDRs to send as sample data
	domains := make([]string, 0)
	cidrs := make([]string, 0)
	for _, rule := range group.Rules {
		if !rule.Enabled {
			continue
		}
		if rule.RuleType == "ip_range" {
			cidrs = append(cidrs, rule.DomainPattern)
		} else {
			domains = append(domains, rule.DomainPattern)
		}
	}

	data := map[string]interface{}{
		"group_id": groupID,
		"domains":  domains,
		"cidrs":    cidrs,
	}

	responseChan, requestID, err := g.sendAgentCommand(agent, "domain_routing_test", data)
	if err != nil {
		logger.Error("Failed to send domain_routing_test to agent %s: %v", group.AgentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", nil)
		return
	}
	defer g.cleanupPendingCommand(requestID, responseChan)

	select {
	case response := <-responseChan:
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, response.Data)
	case <-time.After(30 * time.Second):
		respondWithError(w, http.StatusGatewayTimeout, "Timeout waiting for agent test results", nil)
	}
}

// handleDomainRoutingTestPlan forwards the check plan to browser clients
func (g *Gateway) handleDomainRoutingTestPlan(agent *AgentConnection, msg GatewayMessage) {
	g.BroadcastToFrontendClients(map[string]interface{}{
		"type": "domain_routing_test_plan",
		"data": msg.Data,
	})
}

// handleDomainRoutingTestProgress forwards incremental check results to browser clients
func (g *Gateway) handleDomainRoutingTestProgress(agent *AgentConnection, msg GatewayMessage) {
	g.BroadcastToFrontendClients(map[string]interface{}{
		"type": "domain_routing_test_progress",
		"data": msg.Data,
	})
}

// handleDomainRoutingTestResponse routes the agent's test response to the waiting HTTP handler
func (g *Gateway) handleDomainRoutingTestResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	if requestID == "" {
		logger.Error("domain_routing_test_response missing request_id from agent %s", agent.ID)
		return
	}

	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		logger.Warning("No pending command found for domain_routing_test request_id %s from agent %s", requestID, agent.ID)
		return
	}

	select {
	case responseChan <- &msg:
		logger.Info("Domain routing test response delivered for request_id %s", requestID)
	default:
		logger.Warning("Domain routing test response channel full for request_id %s", requestID)
	}
}

// handleDomainRoutingLearnedIPs stores IPs learned by the agent's ipset bridge
// so they can be sent back on the next sync for instant ip rule creation.
func (g *Gateway) handleDomainRoutingLearnedIPs(agent *AgentConnection, msg GatewayMessage) {
	groups, ok := msg.Data["groups"].(map[string]interface{})
	if !ok || len(groups) == 0 {
		return
	}

	keys, _ := msg.Data["rules_keys"].(map[string]interface{})

	db := g.dbManager.GetDB()
	for groupIDStr, ipsRaw := range groups {
		var groupID int
		if _, err := fmt.Sscanf(groupIDStr, "%d", &groupID); err != nil {
			continue
		}

		ipsArr, ok := ipsRaw.([]interface{})
		if !ok {
			continue
		}

		ips := make([]string, 0, len(ipsArr))
		for _, ip := range ipsArr {
			if s, ok := ip.(string); ok && s != "" {
				ips = append(ips, s)
			}
		}

		if len(ips) == 0 {
			continue
		}

		// Merge with existing learned_ips to avoid losing IPs that aren't
		// currently in the ipset (e.g. after restart when ipsets are still filling up).
		// Uses jsonb set-union: existing IPs + new IPs, deduplicated.
		rulesKey, _ := keys[groupIDStr].(string)
		ipsJSON, _ := json.Marshal(ips)
		err := repository.NewDomainRoutingSyncSQL(db).
			StoreLearnedIPs(context.Background(), string(ipsJSON), groupID, agent.ID, rulesKey)
		if err != nil {
			logger.Warning("Failed to store learned IPs for group %d: %v", groupID, err)
		}
	}
}
