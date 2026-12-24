package main

import (
	"context"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// whitelistConnectSyncAt debounces the on-connect whitelist push per agent, so a
// flapping agent cannot trigger a Suricata reload storm.
var whitelistConnectSyncAt sync.Map // agentID -> time.Time

// onConnectWhitelistSyncDebounce bounds how often a reconnect re-pushes the
// whitelist. Reconnects are infrequent (self-update, network blip, gateway
// restart); this only guards against flapping.
const onConnectWhitelistSyncDebounce = 5 * time.Minute

// syncWhitelistOnConnect pushes the agent's CrowdSec whitelist shortly after it
// (re)connects. This is the robust convergence path the periodic reconciler alone
// could not guarantee: a reconciler only pushes a sync when it INSERTS an entry,
// and only to a CONNECTED agent -- so an agent that was offline when its self-IP
// entries were reconciled would otherwise never receive them. Pushing on connect
// closes that gap for restarts, re-enrollments and blips alike.
//
// Debounced, so it stays cheap. An empty list is sent as well: the last entry may
// have been removed while the agent was offline. The agent applies the same list idempotently and updates both its CrowdSec parser
// and Suricata HOME_NET.
func (g *Gateway) syncWhitelistOnConnect(agentID string) {
	if last, ok := whitelistConnectSyncAt.Load(agentID); ok {
		if t, ok := last.(time.Time); ok && time.Since(t) < onConnectWhitelistSyncDebounce {
			return
		}
	}
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	var n int
	if err := db.QueryRowContext(context.Background(),
		`SELECT count(*) FROM crowdsec_whitelist WHERE agent_id = $1 AND is_active`, agentID).Scan(&n); err != nil {
		logger.Error("[Whitelist] Failed to count the entries of agent %s: %v", agentID, err)
		return
	}

	// Claim the debounce slot before sending, so a burst of reconnects doesn't
	// fan out into multiple concurrent pushes.
	whitelistConnectSyncAt.Store(agentID, time.Now())
	logger.Info("[Whitelist] on-connect sync for agent %s (%d active entries)", agentID, n)
	sendWhitelistSyncCommand(context.Background(), g, agentID)
}
