package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AGENT IP RULES API (v0.9.0.12)
// ============================================================================
//
// Per-agent `ip rule` (Policy Routing) CRUD. All endpoints sit under the
// existing /api/v1/routing prefix and are registered from
// RegisterAgentIPRulesAPIRoutes(), wired into RegisterRoutingAPIRoutes() so
// auth+rate-limiting come for free.
//
//   GET    /api/v1/routing/agents/{agentId}/rules                 list
//   POST   /api/v1/routing/agents/{agentId}/rules                 create
//   GET    /api/v1/routing/agents/{agentId}/rules/{ruleId}        get
//   PUT    /api/v1/routing/agents/{agentId}/rules/{ruleId}        update
//   DELETE /api/v1/routing/agents/{agentId}/rules/{ruleId}        delete
//   POST   /api/v1/routing/agents/{agentId}/rules/{ruleId}/enable     toggle on
//   POST   /api/v1/routing/agents/{agentId}/rules/{ruleId}/disable    toggle off
//   POST   /api/v1/routing/agents/{agentId}/rules/sync             manual push
//
// Mutations trigger an asynchronous ip_rules_sync push to the agent if it's
// connected -- analogous to triggerRoutingResync(). The agent does the delta
// reconciliation against the kernel.
//
// ============================================================================

// RegisterAgentIPRulesAPIRoutes wires the routes onto the existing
// /api/v1/routing subrouter. Called from RegisterRoutingAPIRoutes.
func RegisterAgentIPRulesAPIRoutes(
	routingRouter *mux.Router,
	repo *AgentIPRulesRepository,
	gateway *Gateway,
	authMiddleware func(http.HandlerFunc) http.HandlerFunc,
) {
	base := "/agents/{agentId}/rules"

	routingRouter.HandleFunc(base, authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleListAgentIPRules(w, r, repo, gateway)
	})).Methods("GET")

	routingRouter.HandleFunc(base, authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleCreateAgentIPRule(w, r, repo, gateway)
	})).Methods("POST")

	routingRouter.HandleFunc(base+"/sync", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleTriggerAgentIPRulesSync(w, r, gateway)
	})).Methods("POST")

	routingRouter.HandleFunc(base+"/{ruleId}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetAgentIPRule(w, r, repo)
	})).Methods("GET")

	routingRouter.HandleFunc(base+"/{ruleId}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleUpdateAgentIPRule(w, r, repo, gateway)
	})).Methods("PUT")

	routingRouter.HandleFunc(base+"/{ruleId}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleDeleteAgentIPRule(w, r, repo, gateway)
	})).Methods("DELETE")

	routingRouter.HandleFunc(base+"/{ruleId}/enable", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleSetAgentIPRuleEnabled(w, r, repo, gateway, true)
	})).Methods("POST")

	routingRouter.HandleFunc(base+"/{ruleId}/disable", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleSetAgentIPRuleEnabled(w, r, repo, gateway, false)
	})).Methods("POST")

	logger.Info("[AgentIPRulesAPI] Registered ip-rule routes under /api/v1/routing/agents/{agentId}/rules")
}

// ----------------------------------------------------------------------------
// Handlers
// ----------------------------------------------------------------------------

func handleListAgentIPRules(w http.ResponseWriter, r *http.Request, repo *AgentIPRulesRepository, gw *Gateway) {
	agentID := strings.TrimSpace(mux.Vars(r)["agentId"])
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Agent ID is required", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rules, err := repo.ListForAgent(ctx, agentID, false /* include disabled */)
	if err != nil {
		logger.Error("[AgentIPRulesAPI] List failed for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list ip rules", err)
		return
	}

	var lastSync *ipRulesSyncState
	if gw != nil {
		lastSync = gw.ipRulesSync.get(agentID)
	}
	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    rules,
		"count":   len(rules),
		"sync":    lastSync,
	})
}

func handleGetAgentIPRule(w http.ResponseWriter, r *http.Request, repo *AgentIPRulesRepository) {
	vars := mux.Vars(r)
	ruleID, err := uuid.Parse(vars["ruleId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid rule ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rule, err := repo.Get(ctx, ruleID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "IP rule not found", nil)
		return
	}
	if err != nil {
		logger.Error("[AgentIPRulesAPI] Get failed for rule %s: %v", ruleID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get ip rule", err)
		return
	}

	// Path agent ID must match the row's agent ID -- prevents cross-agent
	// enumeration via a guessed UUID.
	if strings.TrimSpace(vars["agentId"]) != rule.AgentID {
		respondWithError(w, http.StatusNotFound, "IP rule not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    rule,
	})
}

func handleCreateAgentIPRule(w http.ResponseWriter, r *http.Request, repo *AgentIPRulesRepository, gw *Gateway) {
	agentID := strings.TrimSpace(mux.Vars(r)["agentId"])
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Agent ID is required", nil)
		return
	}

	var rule AgentIPRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Always trust path agent ID -- body's agent_id is ignored.
	rule.AgentID = agentID

	if err := validateIPRule(&rule); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := repo.Create(ctx, &rule); err != nil {
		logger.Error("[AgentIPRulesAPI] Create failed for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create ip rule", err)
		return
	}

	// Best-effort sync push; if agent is offline we'll catch up on reconnect.
	triggerIPRulesResyncAsync(gw, agentID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    rule,
	})
}

func handleUpdateAgentIPRule(w http.ResponseWriter, r *http.Request, repo *AgentIPRulesRepository, gw *Gateway) {
	vars := mux.Vars(r)
	agentID := strings.TrimSpace(vars["agentId"])
	ruleID, err := uuid.Parse(vars["ruleId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid rule ID", nil)
		return
	}

	var rule AgentIPRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	rule.ID = ruleID
	rule.AgentID = agentID

	if err := validateIPRule(&rule); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Confirm the row exists AND belongs to this agent before writing.
	existing, err := repo.Get(ctx, ruleID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "IP rule not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load ip rule", err)
		return
	}
	if existing.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "IP rule not found", nil)
		return
	}

	if err := repo.Update(ctx, &rule); err != nil {
		logger.Error("[AgentIPRulesAPI] Update failed for rule %s: %v", ruleID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update ip rule", err)
		return
	}

	triggerIPRulesResyncAsync(gw, agentID)

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    rule,
	})
}

func handleDeleteAgentIPRule(w http.ResponseWriter, r *http.Request, repo *AgentIPRulesRepository, gw *Gateway) {
	vars := mux.Vars(r)
	agentID := strings.TrimSpace(vars["agentId"])
	ruleID, err := uuid.Parse(vars["ruleId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid rule ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	existing, err := repo.Get(ctx, ruleID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "IP rule not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load ip rule", err)
		return
	}
	if existing.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "IP rule not found", nil)
		return
	}

	if err := repo.Delete(ctx, ruleID); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete ip rule", err)
		return
	}

	triggerIPRulesResyncAsync(gw, agentID)

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"deleted": ruleID,
	})
}

func handleSetAgentIPRuleEnabled(
	w http.ResponseWriter, r *http.Request,
	repo *AgentIPRulesRepository, gw *Gateway, enabled bool,
) {
	vars := mux.Vars(r)
	agentID := strings.TrimSpace(vars["agentId"])
	ruleID, err := uuid.Parse(vars["ruleId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid rule ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	existing, err := repo.Get(ctx, ruleID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "IP rule not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load ip rule", err)
		return
	}
	if existing.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "IP rule not found", nil)
		return
	}

	if err := repo.SetEnabled(ctx, ruleID, enabled, nil); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to toggle ip rule", err)
		return
	}

	triggerIPRulesResyncAsync(gw, agentID)

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"enabled": enabled,
	})
}

func handleTriggerAgentIPRulesSync(w http.ResponseWriter, r *http.Request, gw *Gateway) {
	agentID := strings.TrimSpace(mux.Vars(r)["agentId"])
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Agent ID is required", nil)
		return
	}

	if err := gw.triggerIPRulesResync(agentID); err != nil {
		// ErrAgentNotFound -> 409 site_offline, anything else -> 500.
		if err == ErrAgentNotFound {
			respondSiteOffline(w)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to trigger sync", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"queued":  true,
	})
}

// ----------------------------------------------------------------------------
// Validation
// ----------------------------------------------------------------------------

// validateIPRule enforces the API contract -- a superset of the DB CHECKs so
// we return clean 400s instead of opaque pg constraint errors. Mirrors the
// constraints in migrations/003_agent_ip_rules.up.sql exactly.
func validateIPRule(rule *AgentIPRule) error {
	rule.RuleName = strings.TrimSpace(rule.RuleName)
	if rule.RuleName == "" {
		return fmt.Errorf("rule_name is required")
	}
	if len(rule.RuleName) > 100 {
		return fmt.Errorf("rule_name must be 100 characters or fewer")
	}

	if rule.Priority < 1 || rule.Priority > 32765 {
		return fmt.Errorf("priority must be between 1 and 32765 (slots 0 and 32766+ are kernel-managed)")
	}

	if !IsValidIPRuleAction(rule.Action) {
		return fmt.Errorf("action must be one of: lookup, blackhole, unreachable, prohibit")
	}

	// Action vs table_id mutual constraint.
	if rule.Action == string(AgentIPRuleActionLookup) {
		if rule.TableID == nil {
			return fmt.Errorf("action=lookup requires table_id")
		}
		if *rule.TableID < 0 || *rule.TableID > 252 {
			return fmt.Errorf("table_id must be between 0 and 252")
		}
	} else if rule.TableID != nil {
		return fmt.Errorf("action=%s must not set table_id", rule.Action)
	}

	// At least one selector.
	if (rule.FromCIDR == nil || *rule.FromCIDR == "") &&
		(rule.ToCIDR == nil || *rule.ToCIDR == "") &&
		rule.Fwmark == nil {
		return fmt.Errorf("at least one selector (from_cidr, to_cidr, or fwmark) is required")
	}

	// CIDR shape validation. Strings are user-supplied so this also acts as
	// an injection-defence pre-filter for the agent which feeds them into
	// `ip rule add` later.
	for name, cidr := range map[string]*string{"from_cidr": rule.FromCIDR, "to_cidr": rule.ToCIDR} {
		if cidr == nil || *cidr == "" {
			continue
		}
		if err := normalizeRoutingCIDR(cidr); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if rule.FromCIDR != nil && rule.ToCIDR != nil && *rule.FromCIDR != "" && *rule.ToCIDR != "" &&
		strings.Contains(*rule.FromCIDR, ":") != strings.Contains(*rule.ToCIDR, ":") {
		return fmt.Errorf("from_cidr and to_cidr must be the same IP version")
	}

	// fwmark / fwmask: bigint range, but we also enforce the 32-bit ceiling
	// the CHECK enforces so users get a clean message before pg slaps it.
	if rule.Fwmark != nil && (*rule.Fwmark < 0 || *rule.Fwmark > 0xFFFFFFFF) {
		return fmt.Errorf("fwmark must be between 0 and 4294967295")
	}
	if rule.Fwmask != nil && (*rule.Fwmask < 0 || *rule.Fwmask > 0xFFFFFFFF) {
		return fmt.Errorf("fwmask must be between 0 and 4294967295")
	}
	if rule.Fwmask != nil && rule.Fwmark == nil {
		return fmt.Errorf("fwmask requires fwmark")
	}

	return nil
}

// triggerIPRulesResyncAsync fires-and-forgets a push so HTTP latency doesn't
// depend on the agent's response. nil-safe: a nil gateway pointer (test/CI)
// is silently skipped.
func triggerIPRulesResyncAsync(gw *Gateway, agentID string) {
	if gw == nil {
		return
	}
	go func() {
		if err := gw.triggerIPRulesResync(agentID); err != nil && err != ErrAgentNotFound {
			logger.Warning("[AgentIPRulesAPI] Async resync for %s failed: %v", agentID, err)
		}
	}()
}
