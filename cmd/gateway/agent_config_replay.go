package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// replayOnConnectModules are configuration modules an agent applies to
// memory or to kernel state that a reboot clears; it keeps no copy of its
// own. They are sent again whenever the agent connects. Until v0.9.6.40 an
// agent restart (every release) or a host reboot lost them silently: the
// security metrics interval fell back to its default, and the Firewall
// page's rules were gone after a reboot.
var replayOnConnectModules = []string{"security_metrics_config", "firewall_config"}

// ReplayAgentConfigOnConnect sends an agent that has just connected the
// stored modules above and its TCP tunnels.
func (g *Gateway) ReplayAgentConfigOnConnect(agentID string) {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	repo := repository.NewAgentConfigDriftSQL(g.dbManager.GetDB())
	for _, module := range replayOnConnectModules {
		if _, err := repo.GetModuleVersion(ctx, agentID, module); err != nil {
			continue // nothing stored for this agent
		}
		g.notifyAgentConfigUpdated(agentID, module)
	}
	// TCP tunnels live in agent memory only; before, they were sent on
	// create, update and delete, never on connect.
	if tunnels, err := g.GetTCPTunnels(ctx, agentID); err == nil && len(tunnels) > 0 {
		g.pushTCPTunnelsToAgent(agentID)
	} else if err != nil {
		logger.Warning("TCP tunnels for agent %s not replayed: %v", agentID, err)
	}

	g.replayDNSBlocklistOnConnect(ctx, agentID)
	g.replaySuricataAutoUpdateOnConnect(ctx, agentID)
	g.replayCrowdSecSettingsOnConnect(ctx, agentID)
	g.scheduleShieldProviderLinkReplay(agentID)
}

// replayDNSBlocklistOnConnect sends the stored DNS blocklist configuration.
// It used to be push-only: saved while the agent was offline, it never
// arrived, and the agent kept its previous blocklist.
func (g *Gateway) replayDNSBlocklistOnConnect(ctx context.Context, agentID string) {
	db := g.dbManager.GetDB()
	var exists bool
	if err := db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM dns_blocklist_config WHERE agent_id = $1)`, agentID).Scan(&exists); err != nil || !exists {
		return
	}
	cfg, err := getDNSBlocklistConfig(ctx, db, agentID)
	if err != nil {
		logger.Warning("DNS blocklist for agent %s not replayed: %v", agentID, err)
		return
	}
	// The tracked dispatch can wait for the agent; keep the connect path free.
	go func() {
		pctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		g.PushDNSBlocklistConfigToAgent(pctx, agentID, cfg)
	}()
}

// shieldLinkReplayDelay gives the agent time to bring its provider
// namespaces back (overlay startup waits up to 60 s for the config sync)
// before a link that needs one is re-activated.
var shieldLinkReplayDelay = 2 * time.Minute

// scheduleShieldProviderLinkReplay re-activates the agent's active
// shield-provider links. Their ip rule, routing table, NAT and return route
// live in kernel state only and were never restored after a reboot: the link
// stayed "active" in the console while shield clients had no exit.
// Activation on the agent is idempotent, so a gateway restart (every agent
// reconnects) repeats it harmlessly.
func (g *Gateway) scheduleShieldProviderLinkReplay(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rows, err := g.dbManager.GetDB().QueryContext(ctx,
		`SELECT id FROM overlay_shield_provider_links WHERE shield_agent_id = $1 AND link_status = 'active'`, agentID)
	if err != nil {
		logger.Warning("Shield-provider links for agent %s not replayed: %v", agentID, err)
		return
	}
	var ids []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		logger.Warning("Shield-provider links for agent %s not replayed: %v", agentID, err)
		return
	}
	_ = rows.Close()
	if len(ids) == 0 {
		return
	}
	logger.Info("Re-activating %d shield-provider link(s) of agent %s in %s", len(ids), agentID, shieldLinkReplayDelay)
	time.AfterFunc(shieldLinkReplayDelay, func() {
		if g.GetAgentByID(agentID) == nil {
			return // disconnected again; the next connect schedules it
		}
		for _, id := range ids {
			g.activateShieldProviderLinkAsync(id)
		}
	})
}

// replaySuricataAutoUpdateOnConnect sends the stored rule auto-update schedule.
// Saved while the agent was offline it never arrived (the only sender was the
// save handler). Only the auto-update keys are sent: the agent applies them
// without touching the Suricata YAML or restarting the engine.
func (g *Gateway) replaySuricataAutoUpdateOnConnect(ctx context.Context, agentID string) {
	cfg, err := NewSuricataRepository(g.dbManager.GetDB).GetConfig(ctx, agentID)
	if err != nil || cfg == nil {
		return // no Suricata settings stored for this agent
	}
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return
	}
	if err := agent.SendMessage(GatewayMessage{
		Type: "suricata_config_update",
		Data: map[string]interface{}{
			"config": map[string]interface{}{
				"auto_update_enabled":   cfg.AutoUpdateEnabled,
				"auto_update_frequency": cfg.AutoUpdateFrequency,
				"auto_update_hour":      cfg.AutoUpdateHour,
				"auto_update_minute":    cfg.AutoUpdateMinute,
			},
			"updated_by": "gateway (agent connected)",
			"sent_at":    time.Now().Format(time.RFC3339),
		},
	}); err != nil {
		logger.Warning("Suricata auto-update schedule for agent %s not replayed: %v", agentID, err)
	}
}

// replayCrowdSecSettingsOnConnect sends the stored CrowdSec ban settings. They
// were sent only on save: saved while the agent was offline they never
// arrived. The agent reloads CrowdSec only when profiles.yaml changes, which
// also rewrites profiles that still hold the progressive-ban expression
// CrowdSec could not evaluate (agents before 0.9.6.41).
func (g *Gateway) replayCrowdSecSettingsOnConnect(ctx context.Context, agentID string) {
	var req CrowdSecSettingsUpdateRequest
	err := g.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT ban_duration, progressive_ban, progressive_multiplier, debug_mode FROM crowdsec_settings WHERE agent_id = $1`,
		agentID).Scan(&req.BanDuration, &req.ProgressiveBan, &req.ProgressiveMultiplier, &req.DebugMode)
	if err != nil {
		return // no settings stored for this agent
	}
	g.sendCrowdSecSettingsUpdate(agentID, req)
}
