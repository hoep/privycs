package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Fast failover for overlay provider exits.
//
// Exit health in the database comes from the agent's peer health report, which
// arrives only every few minutes. Until it does, a dead exit still counts as
// healthy: its clients stay on it, and the rerouter may even pick it as the
// TARGET for clients leaving another dead exit.
//
// The PeerStatusManager sees an exit's tunnel die much earlier: every exit runs
// in its own namespaced interface whose single peer is the provider server, and
// a handshake timeout there is confirmed within seconds. This file turns that
// confirmed connection loss into "exit offline + immediate reroute".
//
// Only the DOWN direction is fast. An exit becomes healthy again solely through
// the health report, whose ping proves the tunnel carries traffic -- a returning
// handshake alone does not, so clients are never moved onto an exit too early.

// notifyExitWentOffline broadcasts the change and starts the reroute. A DI seam
// so tests can observe the decision.
var notifyExitWentOffline = func(g *Gateway, event ExitHealthChangeEvent) {
	g.broadcastExitHealthChange(event)
	if g.exitHealthRerouter != nil {
		g.exitHealthRerouter.TriggerImmediateReroute(event.PeerName)
	}
	g.requestMissingExits() // OpenVPN and IPSec devices
}

// handleExitConnectionLost is the PeerStatusManager connection-lost callback. It
// acts only when interfaceName is a WireGuard overlay provider exit of agentID
// that the database does not yet list as offline.
func (g *Gateway) handleExitConnectionLost(agentID, interfaceName string) {
	if g.dbManager == nil || agentID == "" || interfaceName == "" {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := repository.NewPeerHealthSQL(db)
	oldStatus, err := repo.GetWGPeerHealthByName(ctx, interfaceName, agentID)
	if err != nil {
		// Not an overlay provider exit (regular client or site peer), or no DB.
		return
	}
	if oldStatus == "offline" {
		return
	}

	if _, err := repo.UpdateWGPeerHealthByName(ctx, agentID, interfaceName, "offline", false, 0); err != nil {
		logger.Warning("[FastFailover] Exit %s on %s lost its tunnel but could not be marked offline: %v",
			interfaceName, agentID, err)
		return
	}

	logger.Warning("[FastFailover] Exit %s on %s lost its tunnel handshake - marked offline (was %s), rerouting clients",
		interfaceName, agentID, oldStatus)
	notifyExitWentOffline(g, ExitHealthChangeEvent{
		PeerName:  interfaceName,
		OldStatus: oldStatus,
		NewStatus: "offline",
		Timestamp: time.Now(),
	})
}
