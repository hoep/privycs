package logger

import (
	"encoding/json"
	"fmt"
	"time"
)

// LogLevelMessage represents a log level configuration message sent over WebSocket
type LogLevelMessage struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Config    LogConfig `json:"config"`
}

// LogControlMessage represents control messages for logging system
type LogControlMessage struct {
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Action    string                 `json:"action"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// Message types for WebSocket communication
const (
	MsgTypeLogConfig    = "log_config"
	MsgTypeLogControl   = "log_control"
	MsgTypeLogRequest   = "log_request"
	MsgTypeLogResponse  = "log_response"
)

// Control actions
const (
	ActionSetLevel      = "set_level"
	ActionGetLevel      = "get_level"
	ActionEnableDebug   = "enable_debug"
	ActionDisableDebug  = "disable_debug"
	ActionGetStatus     = "get_status"
)

// NewLogLevelMessage creates a new log level message
func NewLogLevelMessage(config LogConfig) *LogLevelMessage {
	return &LogLevelMessage{
		Type:      MsgTypeLogConfig,
		Timestamp: time.Now(),
		Config:    config,
	}
}

// NewLogControlMessage creates a new log control message
func NewLogControlMessage(action string, data map[string]interface{}) *LogControlMessage {
	return &LogControlMessage{
		Type:      MsgTypeLogControl,
		Timestamp: time.Now(),
		Action:    action,
		Data:      data,
	}
}

// ToJSON converts message to JSON
func (llm *LogLevelMessage) ToJSON() ([]byte, error) {
	return json.Marshal(llm)
}

// ToJSON converts control message to JSON
func (lcm *LogControlMessage) ToJSON() ([]byte, error) {
	return json.Marshal(lcm)
}

// LogLevelMessageFromJSON creates message from JSON
func LogLevelMessageFromJSON(data []byte) (*LogLevelMessage, error) {
	var msg LogLevelMessage
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// LogControlMessageFromJSON creates control message from JSON
func LogControlMessageFromJSON(data []byte) (*LogControlMessage, error) {
	var msg LogControlMessage
	err := json.Unmarshal(data, &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// WebSocketLogHandler handles WebSocket log communication
type WebSocketLogHandler struct {
	configManager *LogConfigManager
	sendChan      chan []byte
}

// NewWebSocketLogHandler creates a new WebSocket log handler
func NewWebSocketLogHandler(sendChan chan []byte) *WebSocketLogHandler {
	return &WebSocketLogHandler{
		configManager: GetGlobalConfigManager(),
		sendChan:      sendChan,
	}
}

// HandleMessage processes incoming WebSocket log messages
func (wlh *WebSocketLogHandler) HandleMessage(messageData []byte) error {
	// Try to parse as control message first
	if controlMsg, err := LogControlMessageFromJSON(messageData); err == nil {
		return wlh.handleControlMessage(controlMsg)
	}
	
	// Try to parse as config message
	if configMsg, err := LogLevelMessageFromJSON(messageData); err == nil {
		return wlh.handleConfigMessage(configMsg)
	}
	
	return fmt.Errorf("unknown log message format")
}

// handleControlMessage processes control messages
func (wlh *WebSocketLogHandler) handleControlMessage(msg *LogControlMessage) error {
	switch msg.Action {
	case ActionSetLevel:
		if levelStr, ok := msg.Data["level"].(string); ok {
			level := ParseLogLevel(levelStr)
			SetGlobalLevel(level)
			wlh.sendResponse("level_set", map[string]interface{}{
				"level": level.String(),
			})
		}
	case ActionGetLevel:
		currentLevel := GetGlobalLevel()
		wlh.sendResponse("current_level", map[string]interface{}{
			"level": currentLevel.String(),
		})
	case ActionEnableDebug:
		SetGlobalLevel(DEBUG)
		wlh.sendResponse("debug_enabled", map[string]interface{}{
			"level": "DEBUG",
		})
	case ActionDisableDebug:
		SetGlobalLevel(INFO)
		wlh.sendResponse("debug_disabled", map[string]interface{}{
			"level": "INFO",
		})
	case ActionGetStatus:
		wlh.sendStatus()
	}
	return nil
}

// handleConfigMessage processes config messages
func (wlh *WebSocketLogHandler) handleConfigMessage(msg *LogLevelMessage) error {
	wlh.configManager.SetGlobalConfig(msg.Config)
	return nil
}

// sendResponse sends a response message
func (wlh *WebSocketLogHandler) sendResponse(action string, data map[string]interface{}) {
	response := NewLogControlMessage(action, data)
	response.Type = MsgTypeLogResponse
	
	if jsonData, err := response.ToJSON(); err == nil {
		wlh.sendChan <- jsonData
	}
}

// sendStatus sends current logging status
func (wlh *WebSocketLogHandler) sendStatus() {
	config := wlh.configManager.GetGlobalConfig()
	data := map[string]interface{}{
		"level":     config.Level.String(),
		"component": config.Component,
		"modules":   config.Modules,
	}
	wlh.sendResponse("status", data)
}

// BroadcastLogLevel broadcasts log level to connected agents
func (wlh *WebSocketLogHandler) BroadcastLogLevel(level LogLevel) {
	config := LogConfig{
		Level:     level,
		Component: "gateway",
		Modules:   make(map[string]LogLevel),
	}
	
	msg := NewLogLevelMessage(config)
	if jsonData, err := msg.ToJSON(); err == nil {
		wlh.sendChan <- jsonData
	}
}