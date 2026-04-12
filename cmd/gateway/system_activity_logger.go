package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"
)

// SystemActivityEvent represents a system activity event
// GDPR Compliance: Contains personal data (IP addresses, usernames) subject to retention policies
// SOC2 Compliance: Complete audit trail structure for all system activities
type SystemActivityEvent struct {
	EventID        string                 `json:"event_id"`
	EventType      string                 `json:"event_type"`
	EventCategory  string                 `json:"event_category"`
	EventTimestamp time.Time              `json:"event_timestamp"`
	ActorType      string                 `json:"actor_type,omitempty"`
	ActorID        string                 `json:"actor_id,omitempty"`
	ActorUsername  string                 `json:"actor_username,omitempty"`
	ActorIPAddress net.IP                 `json:"actor_ip_address,omitempty"`
	TargetType     string                 `json:"target_type,omitempty"`
	TargetID       string                 `json:"target_id,omitempty"`
	TargetName     string                 `json:"target_name,omitempty"`
	Severity       string                 `json:"severity"`
	Success        bool                   `json:"success"`
	ErrorMessage   string                 `json:"error_message,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	SessionID      string                 `json:"session_id,omitempty"`
	RequestID      string                 `json:"request_id,omitempty"`
	UserAgent      string                 `json:"user_agent,omitempty"`
}

// LogSystemEvent stores system event in database and broadcasts via WebSocket
// Validates input, ensures database integrity, and provides real-time notifications
func (g *Gateway) LogSystemEvent(event *SystemActivityEvent) error {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return fmt.Errorf("database manager not available")
	}

	// Set defaults
	if event.EventTimestamp.IsZero() {
		event.EventTimestamp = time.Now()
	}
	if event.Severity == "" {
		event.Severity = "info"
	}

	// Generate event ID if not provided
	if event.EventID == "" {
		event.EventID = fmt.Sprintf("%s_%s_%d",
			event.EventCategory, event.EventType, time.Now().UnixNano())
	}

	// Serialize metadata to JSON
	var metadataJSON []byte
	var err error
	if event.Metadata != nil && len(event.Metadata) > 0 {
		metadataJSON, err = json.Marshal(event.Metadata)
		if err != nil {
			log.Printf("[ERROR] Failed to marshal metadata: %v", err)
			metadataJSON = []byte("{}")
		}
	} else {
		// Empty metadata as empty JSON object
		metadataJSON = []byte("{}")
	}

	// Convert IP address to string for database storage
	var ipAddress *string
	if event.ActorIPAddress != nil {
		ipStr := event.ActorIPAddress.String()
		ipAddress = &ipStr
	}

	// Insert into database with proper NULL handling
	_, err = g.dbManager.GetDB().ExecContext(context.Background(), `
		INSERT INTO system_activity_events (
			event_id, event_type, event_category, event_timestamp,
			actor_type, actor_id, actor_username, actor_ip_address,
			target_type, target_id, target_name,
			severity, success, error_message, metadata,
			session_id, request_id, user_agent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`, event.EventID, event.EventType, event.EventCategory, event.EventTimestamp,
		nullString(event.ActorType), nullString(event.ActorID), nullString(event.ActorUsername), ipAddress,
		nullString(event.TargetType), nullString(event.TargetID), nullString(event.TargetName),
		event.Severity, event.Success, nullString(event.ErrorMessage), metadataJSON,
		nullString(event.SessionID), nullString(event.RequestID), nullString(event.UserAgent))

	if err != nil {
		return fmt.Errorf("failed to store system activity event: %w", err)
	}

	log.Printf("[INFO] System Event: %s | category=%s, actor=%s, target=%s, severity=%s",
		event.EventType, event.EventCategory, event.ActorID, event.TargetID, event.Severity)

	// Broadcast to frontend clients
	g.broadcastSystemActivityEvent(event)

	return nil
}

// Helper function to convert empty strings to NULL for database
func nullString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// broadcastSystemActivityEvent broadcasts system activity events to frontend WebSocket clients
func (g *Gateway) broadcastSystemActivityEvent(event *SystemActivityEvent) {
	updateMessage := map[string]interface{}{
		"type": "system_activity_update",
		"data": map[string]interface{}{
			"event_id":        event.EventID,
			"event_type":      event.EventType,
			"event_category":  event.EventCategory,
			"event_timestamp": event.EventTimestamp.Unix(),
			"actor_type":      event.ActorType,
			"actor_id":        event.ActorID,
			"actor_username":  event.ActorUsername,
			"target_type":     event.TargetType,
			"target_id":       event.TargetID,
			"target_name":     event.TargetName,
			"severity":        event.Severity,
			"success":         event.Success,
			"error_message":   event.ErrorMessage,
			"metadata":        event.Metadata,
		},
	}

	g.BroadcastToFrontendClients(updateMessage)
	log.Printf("[DEBUG] gateway: Broadcast system_%s event to frontend clients", event.EventType)
}

// Service Lifecycle Events
func (g *Gateway) LogGatewayStarted() {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "gateway_started",
		EventCategory: "service",
		ActorType:     "system",
		ActorID:       "system",
		Severity:      "info",
		Success:       true,
	}); err != nil {
		log.Printf("[ERROR] Failed to log gateway_started event: %v", err)
	}
}

func (g *Gateway) LogGatewayStopped() {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "gateway_stopped",
		EventCategory: "service",
		ActorType:     "system",
		ActorID:       "system",
		Severity:      "info",
		Success:       true,
	}); err != nil {
		log.Printf("[ERROR] Failed to log gateway_stopped event: %v", err)
	}
}

func (g *Gateway) LogAgentConnected(agentID, agentName string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "agent_connected",
		EventCategory: "service",
		ActorType:     "agent",
		ActorID:       agentID,
		TargetType:    "service",
		TargetID:      "gateway",
		TargetName:    "Gateway",
		Severity:      "info",
		Success:       true,
		Metadata: map[string]interface{}{
			"agent_name": agentName,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log agent_connected event: %v", err)
	}
}

func (g *Gateway) LogAgentDisconnected(agentID, agentName, reason string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "agent_disconnected",
		EventCategory: "service",
		ActorType:     "agent",
		ActorID:       agentID,
		TargetType:    "service",
		TargetID:      "gateway",
		TargetName:    "Gateway",
		Severity:      "warning",
		Success:       true,
		ErrorMessage:  reason,
		Metadata: map[string]interface{}{
			"agent_name": agentName,
			"reason":     reason,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log agent_disconnected event: %v", err)
	}
}

// Authentication Events
func (g *Gateway) LogUserLogin(userID, username string, ipAddr net.IP, sessionID string, success bool) {
	severity := "info"
	eventType := "user_login"
	if !success {
		severity = "warning"
		eventType = "user_login_failed"
	}

	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:      eventType,
		EventCategory:  "auth",
		ActorType:      "user",
		ActorID:        userID,
		ActorUsername:  username,
		ActorIPAddress: ipAddr,
		SessionID:      sessionID,
		Severity:       severity,
		Success:        success,
	}); err != nil {
		log.Printf("[ERROR] Failed to log user login event: %v", err)
	}
}

func (g *Gateway) LogUserLogout(userID, username string, sessionID string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "user_logout",
		EventCategory: "auth",
		ActorType:     "user",
		ActorID:       userID,
		ActorUsername: username,
		SessionID:     sessionID,
		Severity:      "info",
		Success:       true,
	}); err != nil {
		log.Printf("[ERROR] Failed to log user logout event: %v", err)
	}
}

// User Management Events
func (g *Gateway) LogUserCreated(actorID, actorUsername string, targetUserID, targetUsername string, role string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "user_created",
		EventCategory: "user",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "user",
		TargetID:      targetUserID,
		TargetName:    targetUsername,
		Severity:      "info",
		Success:       true,
		Metadata: map[string]interface{}{
			"role": role,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log user_created event: %v", err)
	}
}

func (g *Gateway) LogUserDeleted(actorID, actorUsername string, targetUserID, targetUsername string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "user_deleted",
		EventCategory: "user",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "user",
		TargetID:      targetUserID,
		TargetName:    targetUsername,
		Severity:      "warning",
		Success:       true,
	}); err != nil {
		log.Printf("[ERROR] Failed to log user_deleted event: %v", err)
	}
}

func (g *Gateway) LogUserRoleChanged(actorID, actorUsername string, targetUserID, targetUsername, oldRole, newRole string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "user_role_changed",
		EventCategory: "user",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "user",
		TargetID:      targetUserID,
		TargetName:    targetUsername,
		Severity:      "info",
		Success:       true,
		Metadata: map[string]interface{}{
			"old_role": oldRole,
			"new_role": newRole,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log user_role_changed event: %v", err)
	}
}

func (g *Gateway) LogUserDisabled(actorID, actorUsername string, targetUserID, targetUsername string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "user_disabled",
		EventCategory: "user",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "user",
		TargetID:      targetUserID,
		TargetName:    targetUsername,
		Severity:      "warning",
		Success:       true,
	}); err != nil {
		log.Printf("[ERROR] Failed to log user_disabled event: %v", err)
	}
}

func (g *Gateway) LogUserEnabled(actorID, actorUsername string, targetUserID, targetUsername string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "user_enabled",
		EventCategory: "user",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "user",
		TargetID:      targetUserID,
		TargetName:    targetUsername,
		Severity:      "info",
		Success:       true,
	}); err != nil {
		log.Printf("[ERROR] Failed to log user_enabled event: %v", err)
	}
}

// VPN Management Events - Interface Operations
func (g *Gateway) LogInterfaceCreated(actorID, actorUsername string, interfaceID, interfaceName, interfaceType, agentID string, metadata map[string]interface{}) {
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	metadata["interface_type"] = interfaceType
	metadata["agent_id"] = agentID

	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "interface_created",
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "interface",
		TargetID:      interfaceID,
		TargetName:    interfaceName,
		Severity:      "info",
		Success:       true,
		Metadata:      metadata,
	}); err != nil {
		log.Printf("[ERROR] Failed to log interface_created event: %v", err)
	}
}

func (g *Gateway) LogInterfaceDeleted(actorID, actorUsername string, interfaceID, interfaceName, agentID string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "interface_deleted",
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "interface",
		TargetID:      interfaceID,
		TargetName:    interfaceName,
		Severity:      "warning",
		Success:       true,
		Metadata: map[string]interface{}{
			"agent_id": agentID,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log interface_deleted event: %v", err)
	}
}

func (g *Gateway) LogInterfaceUpdated(actorID, actorUsername string, interfaceID, interfaceName string, changes map[string]interface{}) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "interface_updated",
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "interface",
		TargetID:      interfaceID,
		TargetName:    interfaceName,
		Severity:      "info",
		Success:       true,
		Metadata:      changes,
	}); err != nil {
		log.Printf("[ERROR] Failed to log interface_updated event: %v", err)
	}
}

func (g *Gateway) LogInterfaceControlAction(actorID, actorUsername string, interfaceID, interfaceName, action, agentID string, success bool) {
	eventType := fmt.Sprintf("interface_%s", action)
	severity := "info"
	if !success {
		severity = "error"
	}

	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     eventType,
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "interface",
		TargetID:      interfaceID,
		TargetName:    interfaceName,
		Severity:      severity,
		Success:       success,
		Metadata: map[string]interface{}{
			"agent_id": agentID,
			"action":   action,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log interface control action event: %v", err)
	}
}

// VPN Management Events - Peer Operations
func (g *Gateway) LogPeerCreated(actorID, actorUsername string, peerID, peerName, interfaceName string, metadata map[string]interface{}) {
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	metadata["interface_name"] = interfaceName

	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "peer_created",
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "peer",
		TargetID:      peerID,
		TargetName:    peerName,
		Severity:      "info",
		Success:       true,
		Metadata:      metadata,
	}); err != nil {
		log.Printf("[ERROR] Failed to log peer_created event: %v", err)
	}
}

func (g *Gateway) LogPeerDeleted(actorID, actorUsername string, peerID, peerName, interfaceName string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "peer_deleted",
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "peer",
		TargetID:      peerID,
		TargetName:    peerName,
		Severity:      "warning",
		Success:       true,
		Metadata: map[string]interface{}{
			"interface_name": interfaceName,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log peer_deleted event: %v", err)
	}
}

func (g *Gateway) LogPeerUpdated(actorID, actorUsername string, peerID, peerName, interfaceName string, changes map[string]interface{}) {
	if changes == nil {
		changes = make(map[string]interface{})
	}
	changes["interface_name"] = interfaceName

	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "peer_updated",
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "peer",
		TargetID:      peerID,
		TargetName:    peerName,
		Severity:      "info",
		Success:       true,
		Metadata:      changes,
	}); err != nil {
		log.Printf("[ERROR] Failed to log peer_updated event: %v", err)
	}
}

func (g *Gateway) LogPeerConfigDownloaded(actorID, actorUsername string, peerID, peerName, format string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "peer_config_downloaded",
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "peer",
		TargetID:      peerID,
		TargetName:    peerName,
		Severity:      "info",
		Success:       true,
		Metadata: map[string]interface{}{
			"download_format": format,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log peer_config_downloaded event: %v", err)
	}
}

// OpenVPN Overlay Exit Events
func (g *Gateway) LogOpenvpnExitDeleted(actorID, actorUsername string, exitID int, exitName, providerName string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "openvpn_exit_deleted",
		EventCategory: "vpn",
		ActorType:     "user",
		ActorID:       actorID,
		ActorUsername: actorUsername,
		TargetType:    "openvpn_exit",
		TargetID:      fmt.Sprintf("%d", exitID),
		TargetName:    exitName,
		Severity:      "warning",
		Success:       true,
		Metadata: map[string]interface{}{
			"provider_name": providerName,
		},
	}); err != nil {
		log.Printf("[ERROR] Failed to log openvpn_exit_deleted event: %v", err)
	}
}

// Security Events
func (g *Gateway) LogUnauthorizedAccessAttempt(ipAddr net.IP, endpoint, reason string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:      "unauthorized_access_attempt",
		EventCategory:  "security",
		ActorType:      "unknown",
		ActorIPAddress: ipAddr,
		TargetType:     "service",
		TargetName:     endpoint,
		Severity:       "warning",
		Success:        false,
		ErrorMessage:   reason,
	}); err != nil {
		log.Printf("[ERROR] Failed to log unauthorized_access_attempt event: %v", err)
	}
}

func (g *Gateway) LogRateLimitExceeded(userID, username string, ipAddr net.IP, endpoint string) {
	if err := g.LogSystemEvent(&SystemActivityEvent{
		EventType:      "rate_limit_exceeded",
		EventCategory:  "security",
		ActorType:      "user",
		ActorID:        userID,
		ActorUsername:  username,
		ActorIPAddress: ipAddr,
		TargetType:     "service",
		TargetName:     endpoint,
		Severity:       "warning",
		Success:        false,
	}); err != nil {
		log.Printf("[ERROR] Failed to log rate_limit_exceeded event: %v", err)
	}
}
