package main

import (
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// overlayPeersSyncDelay collects several new exits of one site into one list.
var overlayPeersSyncDelay = 5 * time.Second

var (
	overlayPeersSyncMutex  sync.Mutex
	overlayPeersSyncTimers = map[string]*time.Timer{}
)

// requestOverlayPeersSync sends a site its list of WireGuard exits shortly
// after the last request. A site gets the list at login; an exit added later
// was missing from it until the next login, and the site did not restore that
// exit when it failed.
func (g *Gateway) requestOverlayPeersSync(agentID string) {
	overlayPeersSyncMutex.Lock()
	defer overlayPeersSyncMutex.Unlock()

	if timer, waiting := overlayPeersSyncTimers[agentID]; waiting {
		timer.Reset(overlayPeersSyncDelay)
		return
	}
	overlayPeersSyncTimers[agentID] = time.AfterFunc(overlayPeersSyncDelay, func() {
		overlayPeersSyncMutex.Lock()
		delete(overlayPeersSyncTimers, agentID)
		overlayPeersSyncMutex.Unlock()

		agent := g.GetAgentByID(agentID)
		if agent == nil {
			logger.Debug("Exit list for %s not sent: not connected, it is sent at the next login", agentID)
			return
		}
		g.sendOverlayPeersToAgent(agent)
	})
}
