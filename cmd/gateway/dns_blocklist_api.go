package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// DNS BLOCKLIST API (ad / tracker / malware blocking)
// =============================================================================
//
// Per-agent DNS blocklist configuration stored in dns_blocklist_config
// (migration 053). On save the gateway dispatches the config to the connected
// agent over WebSocket (message type "dns_blocklist_config"), mirroring the
// Suricata auto-update dispatch. The agent downloads the selected dnsmasq
// blocklists and writes /etc/dnsmasq.d/privycs-blocklist.conf.
//
// ENDPOINTS (ADMIN AUTH):
// GET /api/v1/sites/{agent_id}/dns/blocklist - Get blocklist config
// PUT /api/v1/sites/{agent_id}/dns/blocklist - Update + push blocklist config

const defaultDNSBlocklistSources = ""
const defaultDNSBlocklistFrequency = "1d"

// DNSBlocklistConfig is the per-agent blocklist configuration row.
type DNSBlocklistConfig struct {
	AgentID         string `json:"agent_id"`
	Enabled         bool   `json:"enabled"`
	Sources         string `json:"sources"`
	UpdateFrequency string `json:"update_frequency"`
	// CustomSources holds extra user-provided blocklist source URLs (one per
	// line), fetched and merged alongside the curated sources.
	CustomSources string `json:"custom_sources"`
	// AllowlistDomains holds domains that must never be blocked (one per line),
	// applied as dnsmasq override rules that win over the blocklist.
	AllowlistDomains string `json:"allowlist_domains"`
}

// HandleGetDNSBlocklist returns the blocklist config for an agent.
// GET /api/v1/sites/{agent_id}/dns/blocklist
func (h *DNSAPIHandler) HandleGetDNSBlocklist(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" || !isValidAgentID(agentID) {
		h.writeError(w, "invalid agent_id", http.StatusBadRequest)
		return
	}

	cfg, err := getDNSBlocklistConfig(ctx, h.getDB(), agentID)
	if err != nil {
		logger.Error("Failed to get DNS blocklist config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to retrieve DNS blocklist configuration", http.StatusInternalServerError)
		return
	}

	h.writeJSON(w, map[string]interface{}{"success": true, "config": cfg})
}

// HandleUpdateDNSBlocklist upserts the blocklist config and pushes it to the agent.
// PUT /api/v1/sites/{agent_id}/dns/blocklist
func (h *DNSAPIHandler) HandleUpdateDNSBlocklist(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" || !isValidAgentID(agentID) {
		h.writeError(w, "invalid agent_id", http.StatusBadRequest)
		return
	}

	var req struct {
		Enabled          bool   `json:"enabled"`
		Sources          string `json:"sources"`
		UpdateFrequency  string `json:"update_frequency"`
		CustomSources    string `json:"custom_sources"`
		AllowlistDomains string `json:"allowlist_domains"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cfg := &DNSBlocklistConfig{
		AgentID:          agentID,
		Enabled:          req.Enabled,
		Sources:          strings.TrimSpace(req.Sources),
		UpdateFrequency:  strings.TrimSpace(req.UpdateFrequency),
		CustomSources:    strings.TrimSpace(req.CustomSources),
		AllowlistDomains: strings.TrimSpace(req.AllowlistDomains),
	}
	if cfg.Sources == "" {
		cfg.Sources = defaultDNSBlocklistSources
	}
	if cfg.UpdateFrequency == "" {
		cfg.UpdateFrequency = defaultDNSBlocklistFrequency
	}

	// RULE D: the expected state is written BEFORE the dispatch below, never after.
	// The tracked dispatch is synchronous and its completion hook can run INLINE, so
	// a write placed after it would clobber the hook's corrected value and
	// re-introduce the "database lies about reality" defect. This ordering was
	// already correct and must stay that way -- it is also what makes the DLQ fence
	// possible, since the row is the durable record of intent the fence re-reads.
	if err := upsertDNSBlocklistConfig(ctx, h.getDB(), cfg); err != nil {
		logger.Error("Failed to save DNS blocklist config for agent %s: %v", agentID, err)
		h.writeError(w, "failed to save DNS blocklist configuration", http.StatusInternalServerError)
		return
	}

	// Push to the agent if connected. If it is NOT connected the push is simply
	// lost: the blocklist is push-only with no periodic reconciler, and the agent
	// restores its OWN last-persisted file on start -- i.e. the previous config,
	// not this row. Re-applying then needs a fresh PUT or a manual DNS sync. The
	// 200 below is still honest: it reports the database write, which did happen.
	if h.gateway != nil {
		h.gateway.PushDNSBlocklistConfigToAgent(ctx, agentID, cfg)
	}

	logger.Info("DNS blocklist config updated for agent %s (enabled=%v, sources=%s)",
		agentID, cfg.Enabled, cfg.Sources)
	h.writeJSON(w, map[string]interface{}{"success": true, "config": cfg})
}

// PushDNSBlocklistConfigToAgent sends the blocklist config to a connected agent
// on the TRACKED path.
//
// It used to be fire-and-forget: it sent the frame and logged a warning on error,
// so a push that never landed left ad/malware filtering OFF on the agent while
// the API had already answered 200 and the UI showed it on. Nothing repaired that
// -- the blocklist is push-only, with no periodic reconciler -- and nothing
// recorded it either. The command is now persisted BEFORE it leaves the gateway
// (the FK precondition for dead-lettering) and its outcome is recorded, so a lost
// push becomes a real, retryable outcome behind the DNSBlocklistConfigIntentHolds
// fence instead of silent drift.
//
// The offline behaviour is deliberately PRESERVED: an agent that is not connected
// is logged at Warning and nothing is dispatched, exactly as before, and nothing is
// enqueued for an agent that was never sent anything.
//
// That offline case remains a KNOWN GAP, and this comment will not pretend
// otherwise: the push is lost, not deferred. dnsBlocklistManager.attach restores the
// agent's own last-persisted file on start -- the PREVIOUS config, not the row the
// gateway just saved -- and nothing re-pushes on connect (the only callers are the
// PUT handler and the manual admin sync endpoint). Applying a config saved while the
// agent was offline needs a fresh PUT or a manual DNS sync. Closing that gap means
// pushing on agent-connect, which is a separate change.
func (g *Gateway) PushDNSBlocklistConfigToAgent(ctx context.Context, agentID string, cfg *DNSBlocklistConfig) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()
	if !exists || agent == nil {
		logger.Warning("Agent %s not connected, DNS blocklist config NOT applied and not queued -- it needs a fresh PUT or a manual DNS sync once the agent is back", agentID)
		return
	}

	if _, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeDNSBlocklistConfig,
		Payload:     dnsBlocklistCommandPayload(cfg),
		AgentID:     agentID,
		UserID:      trackedRouterPushInitiatorUserID,
		Username:    trackedRouterPushInitiatorUsername,
	}); err != nil {
		logger.Warning("Failed to push DNS blocklist config to agent %s: %v", agentID, err)
	}
}

// getDNSBlocklistConfig reads the row, returning defaults if none exists yet.
func getDNSBlocklistConfig(ctx context.Context, db *sql.DB, agentID string) (*DNSBlocklistConfig, error) {
	cfg := &DNSBlocklistConfig{
		AgentID:         agentID,
		Enabled:         false,
		Sources:         defaultDNSBlocklistSources,
		UpdateFrequency: defaultDNSBlocklistFrequency,
	}
	row := db.QueryRowContext(ctx,
		`SELECT enabled, sources, update_frequency,
		        COALESCE(custom_sources, ''), COALESCE(allowlist_domains, '')
		 FROM dns_blocklist_config WHERE agent_id = $1`,
		agentID)
	err := row.Scan(&cfg.Enabled, &cfg.Sources, &cfg.UpdateFrequency,
		&cfg.CustomSources, &cfg.AllowlistDomains)
	if err == sql.ErrNoRows {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func upsertDNSBlocklistConfig(ctx context.Context, db *sql.DB, cfg *DNSBlocklistConfig) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO dns_blocklist_config (agent_id, enabled, sources, update_frequency, custom_sources, allowlist_domains, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, NOW())
		 ON CONFLICT (agent_id) DO UPDATE SET
		   enabled = EXCLUDED.enabled,
		   sources = EXCLUDED.sources,
		   update_frequency = EXCLUDED.update_frequency,
		   custom_sources = EXCLUDED.custom_sources,
		   allowlist_domains = EXCLUDED.allowlist_domains,
		   updated_at = NOW()`,
		cfg.AgentID, cfg.Enabled, cfg.Sources, cfg.UpdateFrequency, cfg.CustomSources, cfg.AllowlistDomains)
	return err
}
