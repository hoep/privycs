package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// syncOverlayClientRouting syncs overlay client routing for all connected peers at startup
// This ensures bypass networks and routing rules are applied even if peers were already
// connected before the agent started (e.g., after system reboot)
func (w *WebSocketAgent) syncOverlayClientRouting() {
	// Wait a moment for connection to stabilize
	time.Sleep(2 * time.Second)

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
		logger.Error("Failed to send overlay routing sync request: %v", err)
		return
	}

	logger.Debug("Overlay client routing sync request sent to Gateway")
}
