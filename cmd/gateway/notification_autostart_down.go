package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// autostartDownCooldown keeps one interface from being reported repeatedly.
// Snapshots arrive continuously, so without it a single down interface would
// notify on every one.
const autostartDownCooldown = 6 * time.Hour

var (
	autostartDownMu       sync.Mutex
	autostartDownReported = map[string]time.Time{}
)

// notifyAutostartInterfaceDown reports an interface that is configured to come
// up by itself and did not.
//
// This is the gap that let a site-to-site tunnel sit dead for two minutes after
// a reboot on 2026-09-03 with nothing saying so. The cause there was
// systemd-networkd-wait-online holding back network-online.target for its full
// 120-second timeout, but the cause is not the point: whatever stops an
// autostart interface from coming up, somebody should hear about it rather than
// notice by hand.
//
// Deliberately NOT reported: an interface whose autostart is off. That one is
// down because it was meant to be.
func (g *Gateway) notifyAutostartInterfaceDown(agentID, interfaceName, status string) {
	if g == nil || g.notificationDispatcher == nil {
		return
	}

	key := agentID + "/" + interfaceName
	autostartDownMu.Lock()
	last, seen := autostartDownReported[key]
	if seen && time.Since(last) < autostartDownCooldown {
		autostartDownMu.Unlock()
		return
	}
	autostartDownReported[key] = time.Now()
	autostartDownMu.Unlock()

	logger.Warning("gateway: autostart interface %s on %s is %s -- notifying", interfaceName, agentID, status)

	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     EventVPNInterfaceDown,
		Severity: SeverityWarning,
		Category: CategoryVPNChanges,
		Title:    fmt.Sprintf("%s is down but set to start automatically", interfaceName),
		Message: fmt.Sprintf(
			"Interface %s on agent %s is %s although autostart is enabled, so it should have come up by itself. On the host, check: systemctl status wg-quick@%s and journalctl -u wg-quick@%s -b",
			interfaceName, agentID, status, interfaceName, interfaceName),
		Source:   agentID,
		SourceID: interfaceName,
		Metadata: map[string]interface{}{
			"agent_id":       agentID,
			"interface_name": interfaceName,
			"status":         status,
			"autostart":      true,
		},
		NotifyAll: true,
	})
}

// clearAutostartInterfaceDown forgets an interface once it is up again, so a
// later failure is reported immediately instead of waiting out the cooldown,
// and gives the all-clear when it had been reported down.
func (g *Gateway) clearAutostartInterfaceDown(agentID, interfaceName string) {
	autostartDownMu.Lock()
	_, reported := autostartDownReported[agentID+"/"+interfaceName]
	delete(autostartDownReported, agentID+"/"+interfaceName)
	autostartDownMu.Unlock()
	if !reported || g == nil || g.notificationDispatcher == nil {
		return
	}
	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:      EventVPNInterfaceUp,
		Severity:  SeveritySuccess,
		Category:  CategoryVPNChanges,
		Title:     fmt.Sprintf("%s is up again", interfaceName),
		Message:   fmt.Sprintf("Interface %s on agent %s is running again.", interfaceName, agentID),
		Source:    agentID,
		SourceID:  interfaceName,
		Metadata:  map[string]interface{}{"agent_id": agentID, "interface_name": interfaceName},
		NotifyAll: true,
	})
}
