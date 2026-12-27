package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// The periodic health report runs every few minutes, and the gateway gives no
// exit to a device before it is reported healthy. A newly started exit is
// therefore checked on its own until it carries traffic, for this long at most.
const newExitCheckAttempts = 10

// Variables, so that tests need neither the wait nor a namespace.
var (
	newExitCheckPause = 3 * time.Second
	newExitProbe      = func(r *PeerHealthReporter, exitType, name string, id int) PeerHealthEntry {
		if exitType == "openvpn" {
			return checkOpenVPNNamespace(name, id)
		}
		return r.checkWireGuardNamespace(name, id, 0)
	}
)

// checkNewExit follows up on a command that started an exit: when it worked, the
// exit is checked in the background. The command's own result is passed through.
func (w *WebSocketAgent) checkNewExit(exitType string, args map[string]interface{}, result *CommandResult) *CommandResult {
	name, _ := args["peer_name"].(string)
	id, _ := args["peer_id"].(float64)
	if exitType == "openvpn" {
		name, _ = args["exit_name"].(string)
		id, _ = args["exit_id"].(float64)
	}
	if w.peerHealthReporter != nil && result != nil && result.Success && name != "" {
		go w.peerHealthReporter.reportNewExit(exitType, name, int(id))
	}
	return result
}

// reportNewExit reports the exit as soon as it is healthy. An exit that does not
// get there is left to the periodic report: it says offline until then anyway.
func (r *PeerHealthReporter) reportNewExit(exitType, name string, id int) {
	for i := 0; i < newExitCheckAttempts; i++ {
		select {
		case <-r.stopCh:
			return
		case <-time.After(newExitCheckPause):
		}
		if newExitProbe(r, exitType, name, id).HealthStatus != "healthy" {
			continue
		}
		// The first answer includes the setup of the tunnel, often two seconds.
		// Devices would avoid the exit for minutes, so the latency is taken again.
		if entry := newExitProbe(r, exitType, name, id); entry.HealthStatus == "healthy" {
			logger.Info("[PeerHealthReporter] New exit %s is healthy", name)
			r.setReportedDown(namespacePrefix+name, false)
			r.send([]PeerHealthEntry{entry})
			return
		}
	}
	logger.Warning("[PeerHealthReporter] New exit %s does not carry traffic yet", name)
}
