package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DNS STACK DEPLOY + LEARNED-RULES SYNC API
// ============================================================================
//
// Two admin endpoints supporting the deployable DNS stack + learned-IP sync
// feature:
//
//   POST /api/v1/agents/{agentId}/dns/deploy-stack
//        Sends the deploy_dns_stack command to the agent (optionally installing
//        CoreDNS) and returns the agent's status result.
//
//   POST /api/v1/domain-routing/groups/{id}/sync-learned
//        Immediately merges a synced target group's source learned_ips into the
//        target and re-syncs to the target agent (the same merge the background
//        learned-rules sync worker performs on its interval).

// DNSStackDeployRequest is the body for the deploy-stack endpoint.
type DNSStackDeployRequest struct {
	InstallCoreDNS bool `json:"install_coredns"`
}

// HandleDeployDNSStack sends the deploy_dns_stack command to the agent and
// returns the agent's status result. The agent installs/repairs the
// dnsmasq/ipset/ip-rule domain-routing stack and, when install_coredns is true,
// also installs the optional CoreDNS resolver. Admin-auth (route is registered
// behind createAuthChain -> RequireAdmin).
func (g *Gateway) HandleDeployDNSStack(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := strings.TrimSpace(vars["agentId"])
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	var req DNSStackDeployRequest
	// Body is optional; default install_coredns=false when absent/empty.
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err.Error() != "EOF" {
			respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
			return
		}
	}

	// Verify the agent is currently connected before attempting the command.
	if g.GetAgentByID(agentID) == nil {
		respondSiteOffline(w)
		return
	}

	logger.Info("Deploying DNS stack to agent %s (install_coredns=%v)", agentID, req.InstallCoreDNS)

	result, err := g.SendCommandAndWait(agentID, "deploy_dns_stack", map[string]interface{}{
		"install_coredns": req.InstallCoreDNS,
	}, 120*time.Second)
	if err != nil {
		logger.Error("deploy_dns_stack failed for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusBadGateway, "DNS stack deployment failed: "+err.Error(), nil)
		return
	}

	// When CoreDNS was just installed, push the full DNS config immediately so the
	// minimal bootstrap Corefile is replaced with the real one (bind mode, zones,
	// custom + web-access records) and CoreDNS reloads -- instead of waiting for the
	// periodic sync worker. Best-effort: the deploy itself already succeeded.
	if req.InstallCoreDNS {
		if pushErr := g.PushDNSConfigToAgent(agentID); pushErr != nil {
			logger.Warning("post-install DNS config push to agent %s failed: %v", agentID, pushErr)
		}
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"agent":   agentID,
		"result":  result,
	})
}

// HandleSyncLearnedDomainRouting immediately merges the source group's
// learned_ips into a single synced target group (the group identified by {id}
// must have source_group_id set) and, if anything changed, re-syncs the target
// agent. Returns the merged learned-IP count. This is the manual-trigger
// equivalent of one iteration of the background learned-rules sync worker.
func (g *Gateway) HandleSyncLearnedDomainRouting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	targetGroupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	target, err := repo.GetGroup(ctx, targetGroupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Group not found", nil)
			return
		}
		logger.Error("Failed to load target group for learned sync: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load group", nil)
		return
	}
	if target.SourceGroupID == nil {
		respondWithError(w, http.StatusBadRequest, "Group is not a synced copy (no source_group_id)", nil)
		return
	}

	changed, mergedCount, err := repo.MergeLearnedIPsFromSource(ctx, targetGroupID)
	if errors.Is(err, repository.ErrDomainsDiffer) {
		respondWithError(w, http.StatusConflict, "This rule no longer has all domains of the original, so its addresses are not taken over", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to merge learned IPs for group %d: %v", targetGroupID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to merge learned IPs", nil)
		return
	}

	if changed {
		logger.Info("Learned-IP sync: merged into group %d (agent %s), now %d IPs; re-syncing",
			targetGroupID, target.AgentID, mergedCount)
		g.pushDomainRouting(target.AgentID)
	}

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"changed":      changed,
		"merged_count": mergedCount,
	})
}
