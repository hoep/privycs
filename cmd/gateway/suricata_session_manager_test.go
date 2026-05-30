package main

// Coverage tests for suricata_session_manager.go (Phase F-153).
//
// Covers:
//   NewSuricataSessionManager   -- constructor
//   RegisterSession             -- session_id -> safeWSConn
//   RegisterAgentSession        -- agent_id -> session_id mapping
//   UnregisterSession           -- removes session AND its agent mapping
//   BroadcastToAgentSession     -- the no-mapping fast-fail branch
//   GetActiveSessionCount       -- map-size readout
//
// The websocket-write branches (BroadcastToSession with a live conn)
// would need a real WebSocket fixture; they are exercised by
// integration tests.

import (
	"testing"
)

func TestNewSuricataSessionManager_InitializesMaps(t *testing.T) {
	t.Parallel()
	sm := NewSuricataSessionManager()
	if sm == nil {
		t.Fatal("manager must not be nil")
	}
	if sm.sessions == nil {
		t.Error("sessions map not initialised")
	}
	if sm.agentSessions == nil {
		t.Error("agentSessions map not initialised")
	}
}

// CONTRACT PIN: RegisterSession stores the connection under the
// supplied session ID without invoking any methods on the
// websocket.Conn. We pass nil to verify the storage path is safe
// for unit tests (the writes happen only during BroadcastToSession).
func TestRegisterSession_StoresUnderID(t *testing.T) {
	t.Parallel()
	sm := NewSuricataSessionManager()
	sm.RegisterSession("sess-1", nil)
	if _, ok := sm.sessions["sess-1"]; !ok {
		t.Error("session not stored under its ID")
	}
}

func TestRegisterAgentSession_StoresMapping(t *testing.T) {
	t.Parallel()
	sm := NewSuricataSessionManager()
	sm.RegisterAgentSession("agent-7", "sess-1")
	if sm.agentSessions["agent-7"] != "sess-1" {
		t.Errorf("mapping wrong: %v", sm.agentSessions)
	}
}

// CONTRACT PIN: UnregisterSession MUST remove BOTH the session
// entry AND the agent mapping that pointed at it. Otherwise a
// later BroadcastToAgentSession would silently target a closed
// session and fail.
func TestUnregisterSession_RemovesSessionAndAgentMapping(t *testing.T) {
	t.Parallel()
	sm := NewSuricataSessionManager()
	sm.RegisterSession("sess-1", nil)
	sm.RegisterAgentSession("agent-7", "sess-1")

	sm.UnregisterSession("sess-1")

	if _, ok := sm.sessions["sess-1"]; ok {
		t.Error("session entry not removed")
	}
	if _, ok := sm.agentSessions["agent-7"]; ok {
		t.Error("agent mapping not cleaned up")
	}
}

// CONTRACT PIN: when an agent has no associated session,
// BroadcastToAgentSession MUST return nil (not an error). An
// install-progress message for an agent that hasn't opened a
// stream socket yet is a no-op, not a failure -- the agent may
// simply not be installing right now.
func TestBroadcastToAgentSession_NoMappingReturnsNil(t *testing.T) {
	t.Parallel()
	sm := NewSuricataSessionManager()
	err := sm.BroadcastToAgentSession("never-registered", map[string]string{})
	if err != nil {
		t.Errorf("missing mapping should NOT error, got %v", err)
	}
}

func TestGetActiveSessionCount_TracksRegistrations(t *testing.T) {
	t.Parallel()
	sm := NewSuricataSessionManager()
	if sm.GetActiveSessionCount() != 0 {
		t.Errorf("fresh manager count: got %d want 0", sm.GetActiveSessionCount())
	}
	sm.RegisterSession("a", nil)
	sm.RegisterSession("b", nil)
	if sm.GetActiveSessionCount() != 2 {
		t.Errorf("after 2 registers: got %d want 2", sm.GetActiveSessionCount())
	}
	sm.UnregisterSession("a")
	if sm.GetActiveSessionCount() != 1 {
		t.Errorf("after 1 unregister: got %d want 1", sm.GetActiveSessionCount())
	}
}
