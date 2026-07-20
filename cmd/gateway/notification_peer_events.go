package main

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// Peer-level connect/disconnect notifications (WireGuard / AmneziaWG).
//
// Until now only whole-agent heartbeat loss produced a notification; an
// individual peer going offline was silent. These fire on the agent's
// peer_connected / peer_disconnected edge events, reusing the existing
// NotificationDispatcher and the per-source FlappingDetector so a roaming client
// that flaps on/off is suppressed rather than spamming.
//
// Default ON, disableable: only an explicit system_config row
// 'peer_notifications.enabled' = 'false' turns them off. No migration -- an absent
// key means enabled.

const peerNotifEnabledKey = "peer_notifications.enabled"
const peerNotifCacheTTL = 30 * time.Second

var peerNotifCache = struct {
	mu       sync.Mutex
	enabled  bool
	loadedAt time.Time
	valid    bool
}{}

// notifyPeerStateChange dispatches a peer connect/disconnect notification unless
// disabled or suppressed by the flapping detector. Safe to call from a goroutine;
// it performs DB work (config gate + flap tracking) and must not run on a hot
// lock-holding path.
func (g *Gateway) notifyPeerStateChange(agentID, interfaceName, peerName, peerPublicKey string, connected bool) {
	if g.notificationDispatcher == nil || g.healthMonitor == nil || peerPublicKey == "" {
		return
	}
	if !g.peerNotificationsEnabled() {
		return
	}

	eventType := EventPeerDisconnected
	if connected {
		eventType = EventPeerConnected
	}

	// Per-peer flapping suppression: sourceType "peer", sourceID = public key.
	if g.healthMonitor.shouldSuppressFlapping(peerPublicKey, "peer", string(eventType)) {
		return
	}

	if connected {
		g.notificationDispatcher.Dispatch(CreatePeerConnectedEvent(agentID, interfaceName, peerName, peerPublicKey))
	} else {
		g.notificationDispatcher.Dispatch(CreatePeerDisconnectedEvent(agentID, interfaceName, peerName, peerPublicKey))
	}
}

// peerNotificationsEnabled reports whether peer notifications are on. Default ON;
// cached for peerNotifCacheTTL so a high-frequency peer event stream does not hit
// the DB on every edge.
func (g *Gateway) peerNotificationsEnabled() bool {
	peerNotifCache.mu.Lock()
	if peerNotifCache.valid && time.Since(peerNotifCache.loadedAt) < peerNotifCacheTTL {
		v := peerNotifCache.enabled
		peerNotifCache.mu.Unlock()
		return v
	}
	peerNotifCache.mu.Unlock()

	enabled := g.loadPeerNotificationsEnabled()

	peerNotifCache.mu.Lock()
	peerNotifCache.enabled = enabled
	peerNotifCache.loadedAt = time.Now()
	peerNotifCache.valid = true
	peerNotifCache.mu.Unlock()
	return enabled
}

// loadPeerNotificationsEnabled reads the gate from system_config. Absent key or
// any read error -> enabled (the default), so notifications never silently vanish
// because of a transient DB hiccup; only an explicit 'false' disables them.
func (g *Gateway) loadPeerNotificationsEnabled() bool {
	if g.dbManager == nil {
		return true
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var v string
	if err := repository.NewSystemConfigKVSQL(db).GetValueRow(ctx, peerNotifEnabledKey).Scan(&v); err != nil {
		return true
	}
	return strings.TrimSpace(strings.ToLower(v)) != "false"
}
