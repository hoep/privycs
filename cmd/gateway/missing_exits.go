package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// A device of a shield gets its exit when it connects. When no exit was healthy
// at that moment (the first exit has just been created, say), nothing gave it one
// later, and its traffic kept leaving with the site's own address. The loop below
// makes up for it: as soon as an exit is reported healthy, and every interval.
// Devices that have a working exit are never touched.
//
// An OpenVPN or IPSec device whose exit went offline is handled here as well: it
// kept the dead exit until it connected again. WireGuard devices are moved by the
// OverlayExitHealthRerouter.

// requestMissingExits asks for a pass now; it never blocks.
func (g *Gateway) requestMissingExits() {
	select {
	case g.missingExits <- struct{}{}:
	default: // one is already waiting
	}
}

func (g *Gateway) assignMissingExitsLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-g.missingExits:
		}
		g.assignMissingExits(ctx)
	}
}

func (g *Gateway) assignMissingExits(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	db := g.dbManager.GetDB()

	peers, err := repository.ListWireGuardDevicesWithoutExit(ctx, db)
	if err != nil {
		logger.Error("[MissingExits] WireGuard devices not read: %v", err)
	}
	for _, d := range peers {
		if g.GetAgentByID(d.AgentID) != nil {
			g.autoCreateWireGuardRoutingRule(ctx, d.AgentID, d.ID, d.Name, d.InterfaceID, d.Endpoint)
		}
	}

	connections, err := repository.ListIPSecDevicesWithoutExit(ctx, db)
	if err != nil {
		logger.Error("[MissingExits] IPSec devices not read: %v", err)
	}
	for _, d := range connections {
		if g.GetAgentByID(d.AgentID) != nil {
			g.autoCreateIPSecRoutingRule(ctx, d.AgentID, d.ID, d.VirtualIP, d.VirtualIPv6, d.Name)
		}
	}

	stranded, err := repository.ListIPSecDevicesOnDeadExit(ctx, db)
	if err != nil {
		logger.Error("[MissingExits] IPSec devices on offline exits not read: %v", err)
	}
	for _, d := range stranded {
		if g.GetAgentByID(d.AgentID) != nil {
			logger.Info("[MissingExits] The exit of IPSec connection %d is offline, choosing another", d.ID)
			g.processIPSecAutoRouting(ctx, d.AgentID, d.ID, d.VirtualIP, d.VirtualIPv6, d.Name)
		}
	}

	if _, err := g.TriggerMissingOpenVPNRouting(); err != nil {
		logger.Error("[MissingExits] OpenVPN devices: %v", err)
	}
}
