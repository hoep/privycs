package main

import (
	"encoding/json"

	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
)

// WebSocketAgentAdapter adapts WebSocketAgent to wireguard.WebSocketAgentInterface
type WebSocketAgentAdapter struct {
	wsAgent *WebSocketAgent
}

// SendMessage converts between different GatewayMessage types
func (w *WebSocketAgentAdapter) SendMessage(msg wireguard.GatewayMessage) error {
	// Convert wireguard.GatewayMessage to main.GatewayMessage
	adaptedMsg := GatewayMessage{
		Type:      msg.Type,
		AgentID:   msg.AgentID,
		Timestamp: msg.Timestamp,
		Data:      convertToMapInterface(msg.Data),
		RequestID: msg.RequestID,
	}

	return w.wsAgent.SendMessage(adaptedMsg)
}

// GetEncryptionKey returns the encryption key from WebSocket agent
func (w *WebSocketAgentAdapter) GetEncryptionKey() string {
	return w.wsAgent.GetEncryptionKey()
}

// HasEncryptionKey checks if encryption key is available
func (w *WebSocketAgentAdapter) HasEncryptionKey() bool {
	return w.wsAgent.HasEncryptionKey()
}

// LoggedIn reports whether messages can be sent to the gateway at the moment.
func (w *WebSocketAgentAdapter) LoggedIn() bool {
	return w.wsAgent.LoggedIn()
}

// convertToMapInterface converts interface{} to map[string]interface{}
func convertToMapInterface(data interface{}) map[string]interface{} {
	if dataMap, ok := data.(map[string]interface{}); ok {
		return dataMap
	}

	// Convert struct to map via JSON marshaling/unmarshaling
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err == nil {
			var result map[string]interface{}
			if json.Unmarshal(jsonData, &result) == nil {
				return result
			}
		}
	}

	return map[string]interface{}{"data": data}
}
