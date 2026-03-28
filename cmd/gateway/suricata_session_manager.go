// cmd/gateway/suricata_session_manager.go
package main

import (
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// ============================================================================
// SURICATA SESSION MANAGER
// ============================================================================
//
// Manages WebSocket stream sessions for Suricata installation progress.
// Provides session-based message broadcasting to forward agent progress
// updates to the correct WebSocket client.
//
// Architecture:
// - Frontend opens WebSocket to /api/v1/admin/suricata/stream/{session_id}
// - Session registered in manager with WebSocket connection
// - Agent sends progress messages with type "suricata_install_progress"
// - Gateway routes progress to correct session via BroadcastToSession
// - Session manager forwards message to WebSocket client
//
// Thread Safety:
// - All operations protected by RWMutex
// - Safe for concurrent access from multiple goroutines

// SuricataSessionManager manages active WebSocket stream sessions
type SuricataSessionManager struct {
	sessions      map[string]*safeWSConn // session_id → thread-safe WebSocket connection
	agentSessions map[string]string      // agent_id → session_id
	mutex         sync.RWMutex
}

// NewSuricataSessionManager creates a new session manager
func NewSuricataSessionManager() *SuricataSessionManager {
	return &SuricataSessionManager{
		sessions:      make(map[string]*safeWSConn),
		agentSessions: make(map[string]string),
	}
}

// RegisterSession registers a new WebSocket stream session
func (sm *SuricataSessionManager) RegisterSession(sessionID string, conn *websocket.Conn) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.sessions[sessionID] = &safeWSConn{conn: conn}
	log.Printf("INFO: [Suricata Session] Registered session: %s", sessionID)
}

// RegisterAgentSession associates an agent with a session for progress forwarding
func (sm *SuricataSessionManager) RegisterAgentSession(agentID, sessionID string) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.agentSessions[agentID] = sessionID
	log.Printf("INFO: [Suricata Session] Mapped agent %s to session %s", agentID, sessionID)
}

// UnregisterSession removes a WebSocket stream session
func (sm *SuricataSessionManager) UnregisterSession(sessionID string) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	// Remove session
	delete(sm.sessions, sessionID)

	// Remove agent mapping if exists
	for agentID, sessID := range sm.agentSessions {
		if sessID == sessionID {
			delete(sm.agentSessions, agentID)
			log.Printf("INFO: [Suricata Session] Unmapped agent %s from session %s", agentID, sessionID)
			break
		}
	}

	log.Printf("INFO: [Suricata Session] Unregistered session: %s", sessionID)
}

// BroadcastToSession sends a message to a specific session
func (sm *SuricataSessionManager) BroadcastToSession(sessionID string, message interface{}) error {
	sm.mutex.RLock()
	conn, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		log.Printf("WARN: [Suricata Session] Session not found: %s", sessionID)
		return nil // Not an error - session may have closed
	}

	// Send message to WebSocket
	if err := conn.WriteJSON(message); err != nil {
		log.Printf("ERROR: [Suricata Session] Failed to send message to session %s: %v", sessionID, err)
		// Remove session if connection is broken
		sm.UnregisterSession(sessionID)
		return err
	}

	log.Printf("DEBUG: [Suricata Session] Broadcast to session %s: %+v", sessionID, message)
	return nil
}

// BroadcastToAgentSession sends a message to the session associated with an agent
func (sm *SuricataSessionManager) BroadcastToAgentSession(agentID string, message interface{}) error {
	sm.mutex.RLock()
	sessionID, exists := sm.agentSessions[agentID]
	sm.mutex.RUnlock()

	if !exists {
		log.Printf("WARN: [Suricata Session] No session found for agent: %s", agentID)
		return nil // Not an error - agent may not have an active installation
	}

	return sm.BroadcastToSession(sessionID, message)
}

// GetActiveSessionCount returns the number of active sessions
func (sm *SuricataSessionManager) GetActiveSessionCount() int {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	return len(sm.sessions)
}
