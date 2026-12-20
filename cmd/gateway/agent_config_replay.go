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
}
