package logger

import (
	"fmt"
	"time"
)

// EventType represents the type of event being logged
type EventType string

const (
	// Peer connection events
	PeerConnected    EventType = "PEER_CONNECTED"
	PeerDisconnected EventType = "PEER_DISCONNECTED"
	PeerHandshake    EventType = "PEER_HANDSHAKE"
	PeerTimeout      EventType = "PEER_TIMEOUT"

	// Interface events
	InterfaceUp     EventType = "INTERFACE_UP"
	InterfaceDown   EventType = "INTERFACE_DOWN"
	InterfaceReload EventType = "INTERFACE_RELOAD"

	// Agent events
	AgentConnected    EventType = "AGENT_CONNECTED"
	AgentDisconnected EventType = "AGENT_DISCONNECTED"
	AgentAuth         EventType = "AGENT_AUTH"
	AgentHeartbeat    EventType = "AGENT_HEARTBEAT"

	// Gateway events
	GatewayActive   EventType = "GATEWAY_ACTIVE"
	GatewayInactive EventType = "GATEWAY_INACTIVE"
	GatewayStartup  EventType = "GATEWAY_STARTUP"
	GatewayShutdown EventType = "GATEWAY_SHUTDOWN"

	// System events
	SystemStartup  EventType = "SYSTEM_STARTUP"
	SystemShutdown EventType = "SYSTEM_SHUTDOWN"
	ConfigUpdate   EventType = "CONFIG_UPDATE"
)

// EventData represents structured event data
type EventData struct {
	Type      EventType              `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Component string                 `json:"component"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// EventLogger handles structured event logging
type EventLogger struct {
	logger *Logger
}

// NewEventLogger creates a new event logger
func NewEventLogger(component string, level LogLevel) *EventLogger {
	return &EventLogger{
		logger: NewLogger(component, level),
	}
}

// LogEvent logs a structured event
func (el *EventLogger) LogEvent(eventType EventType, message string, details map[string]interface{}) {
	// Log at appropriate level based on event type
	switch eventType {
	case PeerConnected, PeerDisconnected, GatewayActive, GatewayStartup:
		el.logger.Info("EVENT [%s] %s | %v", eventType, message, formatDetails(details))
	case PeerTimeout, InterfaceDown, AgentDisconnected, GatewayInactive:
		el.logger.Warning("EVENT [%s] %s | %v", eventType, message, formatDetails(details))
	case SystemShutdown, GatewayShutdown:
		el.logger.Error("EVENT [%s] %s | %v", eventType, message, formatDetails(details))
	default:
		el.logger.Debug("EVENT [%s] %s | %v", eventType, message, formatDetails(details))
	}
}

// Convenience methods for common events
func (el *EventLogger) PeerConnected(peerKey, allowedIPs, endpoint string, interfaceName string) {
	details := map[string]interface{}{
		"peer_key":    maskPeerKey(peerKey),
		"allowed_ips": allowedIPs,
		"endpoint":    endpoint,
		"interface":   interfaceName,
	}
	el.LogEvent(PeerConnected, "Peer connected", details)
}

func (el *EventLogger) PeerDisconnected(peerKey, reason string, interfaceName string, lastSeen time.Time) {
	details := map[string]interface{}{
		"peer_key":         maskPeerKey(peerKey),
		"reason":           reason,
		"interface":        interfaceName,
		"last_seen":        lastSeen.Format("2006-01-02 15:04:05"),
		"offline_duration": time.Since(lastSeen).String(),
	}
	el.LogEvent(PeerDisconnected, "Peer disconnected", details)
}

func (el *EventLogger) PeerHandshake(peerKey string, interfaceName string, timeSinceLastHandshake time.Duration) {
	details := map[string]interface{}{
		"peer_key":             maskPeerKey(peerKey),
		"interface":            interfaceName,
		"time_since_handshake": timeSinceLastHandshake.String(),
	}
	el.LogEvent(PeerHandshake, "Peer handshake received", details)
}

func (el *EventLogger) PeerTimeout(peerKey string, interfaceName string, timeoutDuration time.Duration) {
	details := map[string]interface{}{
		"peer_key":         maskPeerKey(peerKey),
		"interface":        interfaceName,
		"timeout_duration": timeoutDuration.String(),
	}
	el.LogEvent(PeerTimeout, "Peer timeout detected", details)
}

func (el *EventLogger) InterfaceUp(interfaceName string, peerCount int) {
	details := map[string]interface{}{
		"interface":  interfaceName,
		"peer_count": peerCount,
	}
	el.LogEvent(InterfaceUp, "Interface brought up", details)
}

func (el *EventLogger) InterfaceDown(interfaceName string, reason string) {
	details := map[string]interface{}{
		"interface": interfaceName,
		"reason":    reason,
	}
	el.LogEvent(InterfaceDown, "Interface brought down", details)
}

func (el *EventLogger) AgentConnected(agentID, hostname, version string) {
	details := map[string]interface{}{
		"agent_id": agentID,
		"hostname": hostname,
		"version":  version,
	}
	el.LogEvent(AgentConnected, "Agent connected", details)
}

func (el *EventLogger) AgentDisconnected(agentID, reason string, connectedDuration time.Duration) {
	details := map[string]interface{}{
		"agent_id":           agentID,
		"reason":             reason,
		"connected_duration": connectedDuration.String(),
	}
	el.LogEvent(AgentDisconnected, "Agent disconnected", details)
}

func (el *EventLogger) GatewayActive(gatewayID, hostname string, port int, agentCount int) {
	details := map[string]interface{}{
		"gateway_id":  gatewayID,
		"hostname":    hostname,
		"port":        port,
		"agent_count": agentCount,
	}
	el.LogEvent(GatewayActive, "Gateway is active and accepting connections", details)
}

func (el *EventLogger) GatewayInactive(gatewayID, reason string, downtime time.Duration) {
	details := map[string]interface{}{
		"gateway_id": gatewayID,
		"reason":     reason,
		"downtime":   downtime.String(),
	}
	el.LogEvent(GatewayInactive, "Gateway is inactive", details)
}

func (el *EventLogger) GatewayStartup(gatewayID, version string, port int) {
	details := map[string]interface{}{
		"gateway_id": gatewayID,
		"version":    version,
		"port":       port,
	}
	el.LogEvent(GatewayStartup, "Gateway starting up", details)
}

func (el *EventLogger) GatewayShutdown(gatewayID, reason string, uptime time.Duration) {
	details := map[string]interface{}{
		"gateway_id": gatewayID,
		"reason":     reason,
		"uptime":     uptime.String(),
	}
	el.LogEvent(GatewayShutdown, "Gateway shutting down", details)
}

// Helper functions
func maskPeerKey(fullKey string) string {
	if len(fullKey) <= 8 {
		return fullKey
	}
	return fullKey[:8] + "..."
}

func formatDetails(details map[string]interface{}) string {
	if len(details) == 0 {
		return ""
	}

	result := ""
	for key, value := range details {
		if result != "" {
			result += ", "
		}
		result += key + "=" + toString(value)
	}
	return result
}

func toString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case int, int64, float64:
		return fmt.Sprintf("%v", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// Global event logger
var globalEventLogger *EventLogger

// InitGlobalEventLogger initializes the global event logger
func InitGlobalEventLogger(component string, level LogLevel) {
	globalEventLogger = NewEventLogger(component, level)
}

// SetGlobalEventLevel updates the event logger's level.
//
// The event logger carries its OWN Logger, so SetGlobalLevel does not reach it:
// without this, raising the level to ERROR would silence ordinary log calls while
// the event logger kept emitting its Info-level peer and gateway events. A
// runtime level change has to touch both to mean what it says.
func SetGlobalEventLevel(level LogLevel) {
	if globalEventLogger != nil && globalEventLogger.logger != nil {
		globalEventLogger.logger.SetLevel(level)
	}
}

// GetGlobalEventLevel returns the event logger's level, or INFO when the event
// logger has not been initialised.
func GetGlobalEventLevel() LogLevel {
	if globalEventLogger != nil && globalEventLogger.logger != nil {
		return globalEventLogger.logger.GetLevel()
	}
	return INFO
}

// Global event logging functions
func LogPeerConnected(peerKey, allowedIPs, endpoint, interfaceName string) {
	if globalEventLogger != nil {
		globalEventLogger.PeerConnected(peerKey, allowedIPs, endpoint, interfaceName)
	}
}

func LogPeerDisconnected(peerKey, reason, interfaceName string, lastSeen time.Time) {
	if globalEventLogger != nil {
		globalEventLogger.PeerDisconnected(peerKey, reason, interfaceName, lastSeen)
	}
}

func LogPeerHandshake(peerKey, interfaceName string, timeSinceLastHandshake time.Duration) {
	if globalEventLogger != nil {
		globalEventLogger.PeerHandshake(peerKey, interfaceName, timeSinceLastHandshake)
	}
}

func LogPeerTimeout(peerKey, interfaceName string, timeoutDuration time.Duration) {
	if globalEventLogger != nil {
		globalEventLogger.PeerTimeout(peerKey, interfaceName, timeoutDuration)
	}
}

func LogInterfaceUp(interfaceName string, peerCount int) {
	if globalEventLogger != nil {
		globalEventLogger.InterfaceUp(interfaceName, peerCount)
	}
}

func LogInterfaceDown(interfaceName string, reason string) {
	if globalEventLogger != nil {
		globalEventLogger.InterfaceDown(interfaceName, reason)
	}
}

func LogAgentConnected(agentID, hostname, version string) {
	if globalEventLogger != nil {
		globalEventLogger.AgentConnected(agentID, hostname, version)
	}
}

func LogAgentDisconnected(agentID, reason string, connectedDuration time.Duration) {
	if globalEventLogger != nil {
		globalEventLogger.AgentDisconnected(agentID, reason, connectedDuration)
	}
}

func LogGatewayActive(gatewayID, hostname string, port int, agentCount int) {
	if globalEventLogger != nil {
		globalEventLogger.GatewayActive(gatewayID, hostname, port, agentCount)
	}
}

func LogGatewayInactive(gatewayID, reason string, downtime time.Duration) {
	if globalEventLogger != nil {
		globalEventLogger.GatewayInactive(gatewayID, reason, downtime)
	}
}

func LogGatewayStartup(gatewayID, version string, port int) {
	if globalEventLogger != nil {
		globalEventLogger.GatewayStartup(gatewayID, version, port)
	}
}

func LogGatewayShutdown(gatewayID, reason string, uptime time.Duration) {
	if globalEventLogger != nil {
		globalEventLogger.GatewayShutdown(gatewayID, reason, uptime)
	}
}
