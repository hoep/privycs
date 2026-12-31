package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// syncOverlayClientRouting syncs overlay client routing for all connected peers at startup
// This ensures bypass networks and routing rules are applied even if peers were already
// connected before the agent started (e.g., after system reboot)
func (w *WebSocketAgent) syncOverlayClientRouting() {
	// Wait for overlay_config_sync to populate the state with VethSubnet data.
	// This prevents a race condition where routing setup runs before the Gateway
	// has sent the overlay configuration, causing getVethGatewayIP() to fall back
	// to stale/calculated gateway IPs that no longer match the actual veth subnets.
	if ok := w.overlayState.WaitForConfigSync(30 * time.Second); !ok {
		logger.Warning("Overlay config sync did not complete within 30s, proceeding with routing sync anyway")
	} else {
		logger.Info("Overlay config sync completed, proceeding with routing sync")
	}

	// Wait for startup sequence to finish creating namespaces and veths.
	// This is event-driven (channel-based) instead of a fixed sleep, so it
	// unblocks immediately when veths are ready rather than guessing a delay.
	if ok := w.overlayState.WaitForStartup(3 * time.Minute); !ok {
		logger.Warning("Overlay startup did not complete within 3 minutes, proceeding with routing sync anyway")
	} else {
		logger.Info("Overlay startup completed, veths ready for routing sync")
	}

	logger.Info("Requesting overlay client routing sync from Gateway...")

	// Send sync request to Gateway
	msg := GatewayMessage{
		Type: "agent_request",
		Data: map[string]interface{}{
			"request_type": "sync_overlay_client_routing",
			"agent_id":     w.config.AgentID,
		},
	}

	if err := w.SendMessage(msg); err != nil {
		logNotSent(logger.Error, "Failed to send overlay routing sync request: %v", err)
		return
	}

	logger.Debug("Overlay client routing sync request sent to Gateway")
}
