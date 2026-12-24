package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// AgentUpdatesAPIHandler handles system updates for remote agents
type AgentUpdatesAPIHandler struct {
	gateway *Gateway
	// Track pending update operations per agent
	pendingOps map[string]*UpdateOperation
	opMutex    sync.RWMutex
	upgrades   map[string]siteUpgrade // by site, guarded by opMutex
}

// siteUpgrade is the last upgrade of a site as far as this gateway saw it.
type siteUpgrade struct {
	lastSign time.Time
	result   map[string]interface{} // nil while it runs
}

// upgradeSilence is how long an upgrade counts as running without a sign from
// the site. The site gives one at least every 30 minutes.
const upgradeSilence = 40 * time.Minute

// noteUpgrade records a sign of a site's upgrade; result is nil until it ends.
func (h *AgentUpdatesAPIHandler) noteUpgrade(agentID string, result map[string]interface{}) {
	h.opMutex.Lock()
	defer h.opMutex.Unlock()
	if h.upgrades == nil {
		h.upgrades = make(map[string]siteUpgrade)
	}
	h.upgrades[agentID] = siteUpgrade{lastSign: time.Now(), result: result}
}

// upgradeState is what a page has to know that connects during or after an
// upgrade.
func (h *AgentUpdatesAPIHandler) upgradeState(agentID string) map[string]interface{} {
	h.opMutex.RLock()
	defer h.opMutex.RUnlock()
	upgrade, known := h.upgrades[agentID]
	state := map[string]interface{}{
		"type":     "upgrade_state",
		"running":  known && upgrade.result == nil && time.Since(upgrade.lastSign) < upgradeSilence,
		"finished": upgrade.result != nil,
	}
	if upgrade.result != nil {
		state["success"], state["error"] = upgrade.result["success"], upgrade.result["error"]
	}
	return state
}

// UpdateOperation tracks a pending update operation
type UpdateOperation struct {
	CommandID   uuid.UUID
	AgentID     string
	Type        string // "check" or "upgrade"
	StartTime   time.Time
	WebSocketID string
}

// NewAgentUpdatesAPIHandler creates a new agent updates handler
func NewAgentUpdatesAPIHandler(gateway *Gateway) *AgentUpdatesAPIHandler {
	return &AgentUpdatesAPIHandler{
		gateway:    gateway,
		pendingOps: make(map[string]*UpdateOperation),
	}
}

// HandleCheckAgentUpdates initiates update check on a remote agent
func (h *AgentUpdatesAPIHandler) HandleCheckAgentUpdates(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]

	logger.Info("[AgentUpdates] Check updates requested for agent: %s", agentID)

	// Verify agent is connected
	h.gateway.agentsMutex.RLock()
	agent, exists := h.gateway.agents[agentID]
	h.gateway.agentsMutex.RUnlock()

	if !exists {
		respondSiteOffline(w)
		return
	}

	// Create command to send to agent (Enterprise C&C format)
	commandID := uuid.New()
	command := GatewayMessage{
		Type:      "command",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command_type": "system_check_updates",
			"command_id":   commandID.String(),
			"payload":      map[string]interface{}{},
		},
	}

	// Track the operation
	h.opMutex.Lock()
	h.pendingOps[commandID.String()] = &UpdateOperation{
		CommandID: commandID,
		AgentID:   agentID,
		Type:      "check",
		StartTime: time.Now(),
	}
	h.opMutex.Unlock()

	// Send command to agent
	select {
	case agent.commandChannel <- command:
		logger.Info("[AgentUpdates] Sent check updates command to agent %s", agentID)
	default:
		respondWithError(w, http.StatusServiceUnavailable, "Agent command channel full", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"command_id": commandID.String(),
		"message":    "Update check initiated",
	})
}

// HandleUpgradeAgent initiates system upgrade on a remote agent
func (h *AgentUpdatesAPIHandler) HandleUpgradeAgent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]

	logger.Info("[AgentUpdates] Upgrade requested for agent: %s", agentID)

	// Verify agent is connected
	h.gateway.agentsMutex.RLock()
	agent, exists := h.gateway.agents[agentID]
	h.gateway.agentsMutex.RUnlock()

	if !exists {
		respondSiteOffline(w)
		return
	}

	// Create command to send to agent (Enterprise C&C format)
	commandID := uuid.New()
	command := GatewayMessage{
		Type:      "command",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command_type": "system_upgrade",
			"command_id":   commandID.String(),
			"payload":      map[string]interface{}{},
		},
	}

	// Track the operation
	h.opMutex.Lock()
	h.pendingOps[commandID.String()] = &UpdateOperation{
		CommandID: commandID,
		AgentID:   agentID,
		Type:      "upgrade",
		StartTime: time.Now(),
	}
	h.opMutex.Unlock()

	// Send command to agent
	select {
	case agent.commandChannel <- command:
		logger.Info("[AgentUpdates] Sent upgrade command to agent %s", agentID)
		h.noteUpgrade(agentID, nil)
	default:
		respondWithError(w, http.StatusServiceUnavailable, "Agent command channel full", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"command_id": commandID.String(),
		"message":    "Upgrade initiated",
	})
}

// WebSocket upgrader for update streaming
var updateWSUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     checkOrigin,
}

// HandleUpdateWebSocket handles WebSocket connections for real-time update streaming
func (h *AgentUpdatesAPIHandler) HandleUpdateWebSocket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]

	logger.Info("[AgentUpdates] WebSocket connection requested for agent: %s", agentID)

	// Upgrade to WebSocket
	conn, err := updateWSUpgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Info("[AgentUpdates] WebSocket upgrade failed: %v", err)
		return
	}
	defer func() { _ = conn.Close() }()

	// Register this WebSocket connection for receiving agent updates
	wsID := uuid.New().String()
	h.gateway.registerUpdateListener(agentID, wsID, conn)
	defer h.gateway.unregisterUpdateListener(agentID, wsID)
	// What the page missed while it was not connected.
	h.gateway.sendUpdateEventTo(agentID, wsID, h.upgradeState(agentID))

	// Keep connection alive and handle client messages
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Info("[AgentUpdates] WebSocket error: %v", err)
			}
			break
		}
	}
}

// HandleAgentUpdateResult processes update results from agents
func (h *AgentUpdatesAPIHandler) HandleAgentUpdateResult(agentID string, data map[string]interface{}) {
	resultType, _ := data["result_type"].(string)

	switch resultType {
	case "update_check_result":
		h.gateway.broadcastUpdateEvent(agentID, map[string]interface{}{
			"type":     "update_check_result",
			"packages": data["packages"],
			"os_info":  data["os_info"],
			"warning":  data["warning"],
		})

	case "update_check_error":
		h.gateway.broadcastUpdateEvent(agentID, map[string]interface{}{
			"type":  "update_check_error",
			"error": data["error"],
		})

	case "upgrade_output":
		h.noteUpgrade(agentID, nil)
		h.gateway.broadcastUpdateEvent(agentID, map[string]interface{}{
			"type":      "upgrade_output",
			"line":      data["line"],
			"line_type": data["line_type"],
		})

	case "upgrade_complete":
		h.noteUpgrade(agentID, data)
		h.gateway.broadcastUpdateEvent(agentID, map[string]interface{}{
			"type":    "upgrade_complete",
			"success": data["success"],
			"error":   data["error"],
		})

	case "dkms_host_action_required":
		// Forwarded verbatim: the agent already rendered the host-side commands,
		// and the UI shows them unchanged so an operator can copy them.
		h.gateway.broadcastUpdateEvent(agentID, map[string]interface{}{
			"type":           "dkms_host_action_required",
			"container_type": data["container_type"],
			"kernel":         data["kernel"],
			"stray_packages": data["stray_packages"],
			"host_commands":  data["host_commands"],
			"explanation":    data["explanation"],
		})
	}
}

// RegisterAgentUpdatesRoutes registers routes for agent updates
func (h *AgentUpdatesAPIHandler) RegisterAgentUpdatesRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// API endpoints for initiating updates
	router.HandleFunc("/api/v1/sites/{agentId}/updates/check",
		authMiddleware.RequireAdmin(h.HandleCheckAgentUpdates)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/sites/{agentId}/updates/upgrade",
		authMiddleware.RequireAdmin(h.HandleUpgradeAgent)).Methods("POST", "OPTIONS")

	// WebSocket endpoint for real-time update streaming
	router.HandleFunc("/ws/updates/{agentId}",
		authMiddleware.RequireAdmin(h.HandleUpdateWebSocket)).Methods("GET")

	logger.Info("[AgentUpdates] Routes registered for agent updates")
}

// Gateway methods for update listener management

// registerUpdateListener registers a WebSocket connection for receiving agent updates
func (g *Gateway) registerUpdateListener(agentID, wsID string, conn *websocket.Conn) {
	g.updateListenersMutex.Lock()
	defer g.updateListenersMutex.Unlock()

	if g.updateListeners == nil {
		g.updateListeners = make(map[string]map[string]*safeWSConn)
	}

	if g.updateListeners[agentID] == nil {
		g.updateListeners[agentID] = make(map[string]*safeWSConn)
	}

	g.updateListeners[agentID][wsID] = &safeWSConn{conn: conn}
	logger.Info("[Gateway] Registered update listener %s for agent %s", wsID, agentID)
}

// unregisterUpdateListener removes a WebSocket connection from the listeners
func (g *Gateway) unregisterUpdateListener(agentID, wsID string) {
	g.updateListenersMutex.Lock()
	defer g.updateListenersMutex.Unlock()

	if g.updateListeners != nil && g.updateListeners[agentID] != nil {
		delete(g.updateListeners[agentID], wsID)
		logger.Info("[Gateway] Unregistered update listener %s for agent %s", wsID, agentID)
	}
}

// broadcastUpdateEvent sends an update event to all WebSocket listeners for an agent.
// Each connection has its own write mutex (safeWSConn) to prevent concurrent write panics.
func (g *Gateway) broadcastUpdateEvent(agentID string, event map[string]interface{}) {
	g.updateListenersMutex.RLock()
	defer g.updateListenersMutex.RUnlock()

	eventType, _ := event["type"].(string)
	logger.Info("[AgentUpdates] Broadcasting event type=%s to agent %s", eventType, agentID)

	if g.updateListeners == nil || g.updateListeners[agentID] == nil {
		logger.Info("[AgentUpdates] No listeners registered for agent %s", agentID)
		return
	}

	listenerCount := len(g.updateListeners[agentID])
	logger.Info("[AgentUpdates] Found %d listeners for agent %s", listenerCount, agentID)

	eventJSON, err := json.Marshal(event)
	if err != nil {
		logger.Info("[Gateway] Failed to marshal update event: %v", err)
		return
	}

	for wsID, conn := range g.updateListeners[agentID] {
		if err := conn.WriteMessage(websocket.TextMessage, eventJSON); err != nil {
			logger.Info("[Gateway] Failed to send update event to listener %s: %v", wsID, err)
		} else {
			logger.Info("[AgentUpdates] Successfully sent event to listener %s", wsID)
		}
	}
}

// sendUpdateEventTo sends an event to one listener.
func (g *Gateway) sendUpdateEventTo(agentID, wsID string, event map[string]interface{}) {
	g.updateListenersMutex.RLock()
	conn := g.updateListeners[agentID][wsID]
	g.updateListenersMutex.RUnlock()
	if conn == nil {
		return
	}
	if err := conn.WriteJSON(event); err != nil {
		logger.Info("[AgentUpdates] Failed to send the state to listener %s: %v", wsID, err)
	}
}

// handleAgentUpdateMessage processes update-related messages from agents
func (g *Gateway) handleAgentUpdateMessage(agent *AgentConnection, msg GatewayMessage) {
	if g.agentUpdatesHandler == nil {
		logger.Info("[Gateway] Agent updates handler not initialized")
		return
	}

	data := msg.Data
	if data == nil {
		return
	}

	g.agentUpdatesHandler.HandleAgentUpdateResult(agent.ID, data)
}

// safeWSConn wraps a WebSocket connection with a write mutex to prevent
// concurrent writes which cause panics in the gorilla/websocket library.
type safeWSConn struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (s *safeWSConn) WriteMessage(messageType int, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.WriteMessage(messageType, data)
}

func (s *safeWSConn) WriteJSON(v interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.WriteJSON(v)
}

func (s *safeWSConn) Close() error {
	return s.conn.Close()
}

// InitAgentUpdatesHandler initializes the agent updates handler
func (g *Gateway) InitAgentUpdatesHandler() {
	g.agentUpdatesHandler = NewAgentUpdatesAPIHandler(g)
	g.updateListeners = make(map[string]map[string]*safeWSConn)
}

// GetAgentUpdatesHandler returns the agent updates handler
func (g *Gateway) GetAgentUpdatesHandler() *AgentUpdatesAPIHandler {
	return g.agentUpdatesHandler
}

// handleSystemUpdateResult is called when agent sends update-related results
func (g *Gateway) handleSystemUpdateResult(agent *AgentConnection, msg GatewayMessage) {
	// Message type is in msg.Type, not msg.Data["type"]
	msgType := msg.Type

	// Forward to the agent updates handler
	if g.agentUpdatesHandler != nil {
		// Convert message data to include result_type for handler
		data := make(map[string]interface{})
		for k, v := range msg.Data {
			data[k] = v
		}
		data["result_type"] = msgType

		g.agentUpdatesHandler.HandleAgentUpdateResult(agent.ID, data)
	}

	logger.Info("[Gateway] Received system update result from agent %s: type=%s", agent.ID, msgType)
}

// Message type constants for update messages
const (
	MsgTypeUpdateCheckResult  = "update_check_result"
	MsgTypeUpdateCheckError   = "update_check_error"
	MsgTypeUpgradeOutput      = "upgrade_output"
	MsgTypeUpgradeComplete    = "upgrade_complete"
	MsgTypeSystemCheckUpdates = "system_check_updates"
	MsgTypeSystemUpgrade      = "system_upgrade"
)

// isSystemUpdateMessage checks if a message is related to system updates
func isSystemUpdateMessage(msgType string) bool {
	switch msgType {
	case MsgTypeUpdateCheckResult, MsgTypeUpdateCheckError,
		MsgTypeUpgradeOutput, MsgTypeUpgradeComplete:
		return true
	}
	return false
}

// FormatPackageForResponse formats a package for API response
func FormatPackageForResponse(name, currentVersion, newVersion, arch, source string) map[string]interface{} {
	return map[string]interface{}{
		"name":           name,
		"currentVersion": currentVersion,
		"newVersion":     newVersion,
		"arch":           arch,
		"source":         source,
	}
}

// AgentUpdatesMessage represents an update-related message from an agent
type AgentUpdatesMessage struct {
	Type      string                 `json:"type"`
	CommandID string                 `json:"command_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// ValidateUpdateMessage validates an update message from an agent
func ValidateUpdateMessage(msg map[string]interface{}) error {
	msgType, ok := msg["type"].(string)
	if !ok || msgType == "" {
		return fmt.Errorf("missing or invalid message type")
	}
	return nil
}
