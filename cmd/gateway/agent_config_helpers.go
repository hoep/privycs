package main

import (
	"log"
	"time"
)

// ============================================================================
// WEBSOCKET NOTIFICATION HELPER
// ============================================================================

// notifyAgentConfigUpdated sends a WebSocket notification to agent
func (g *Gateway) notifyAgentConfigUpdated(agentID, moduleName string) {
	// Find agent connection
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	for _, agent := range g.agents {
		if agent.ID == agentID {
			message := GatewayMessage{
				Type:      "config_updated",
				AgentID:   agentID,
				Timestamp: time.Now(),
				Data: map[string]interface{}{
					"module": moduleName,
				},
			}

			if err := agent.SendMessage(message); err != nil {
				log.Printf("ERROR: Failed to send config_updated notification to agent %s: %v", agentID, err)
			} else {
				log.Printf("INFO: Sent config_updated notification to agent %s for module %s", agentID, moduleName)
			}
			break
		}
	}
}
