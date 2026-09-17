package main

import (
	"testing"
	"time"
)

// On 2026-09-17 agent-privycs-us became readable but not commandable for three and a
// half hours. The whole sequence is in the gateway log, inside one second:
//
//	15:34:22 Closing old connection for agent agent-privycs-us before registering new one
//	15:34:22 WebSocket normal close ... use of closed network connection
//	15:34:22 Agent re-registered (already connected) - ID=agent-privycs-us
//	15:34:22 EVENT [AGENT_DISCONNECTED] reason=unregistered
//	15:34:22 Agent unregistered - ID=agent-privycs-us, Total agents=4
//
// RegisterAgent replaces the entry and closes the connection it replaced; that
// connection's read loop then fails and its teardown removed the entry BY ID --
// deleting the successor. The successor kept reading, so metrics and last_seen stayed
// current and every dashboard showed the agent online, while SendCommandAndWait
// answered "agent not connected" to every caller. 82 auto-bans failed in a row.

func testAgentConn(id string) *AgentConnection {
	return &AgentConnection{ID: id, ConnectedAt: time.Now(), LastHeartbeat: time.Now()}
}

// TestUnregisterAgentConnKeepsSuccessor is the regression test for the incident: the
// replaced connection's teardown must not remove the connection that replaced it.
func TestUnregisterAgentConnKeepsSuccessor(t *testing.T) {
	g := &Gateway{agents: make(map[string]*AgentConnection)}

	old := testAgentConn("agent-privycs-us")
	g.agents[old.ID] = old

	// Reconnect: a new connection takes the entry, as RegisterAgent does.
	fresh := testAgentConn("agent-privycs-us")
	g.agents[fresh.ID] = fresh

	// The replaced connection now tears itself down.
	g.UnregisterAgentConn(old)

	current, exists := g.agents["agent-privycs-us"]
	if !exists {
		t.Fatal("the replaced connection's teardown removed the agent entirely;" +
			" the successor is alive and would be readable but not commandable" +
			" -- this is the 2026-09-17 outage")
	}
	if current != fresh {
		t.Error("the registered connection is not the successor")
	}
}

// TestUnregisterAgentConnRemovesItsOwnEntry pins the other direction: a connection
// that IS the registered one must still be removed, or a dead socket stays registered
// and commands vanish into it.
func TestUnregisterAgentConnRemovesItsOwnEntry(t *testing.T) {
	g := &Gateway{agents: make(map[string]*AgentConnection)}

	conn := testAgentConn("agent-privycs-us")
	g.agents[conn.ID] = conn

	g.UnregisterAgentConn(conn)

	if _, exists := g.agents["agent-privycs-us"]; exists {
		t.Error("a connection that owned the entry did not remove it on teardown;" +
			" commands would be written to a closed socket")
	}
}

// TestUnregisterAgentConnToleratesMissingAndNil pins the no-op cases, so a double
// teardown or a connection that never registered cannot panic in a defer.
func TestUnregisterAgentConnToleratesMissingAndNil(t *testing.T) {
	g := &Gateway{agents: make(map[string]*AgentConnection)}

	g.UnregisterAgentConn(nil)
	g.UnregisterAgentConn(testAgentConn("never-registered"))

	if len(g.agents) != 0 {
		t.Errorf("unexpected entries: %v", g.agents)
	}
}

// TestTimeHeuristicWouldNotHaveSavedTheSuccessor documents why the guard that was
// replaced could not work. It skipped the unregister when the dying connection's
// LastHeartbeat was recent -- but a connection whose failure is noticed late has a
// STALE heartbeat, which is exactly the case that deletes a successor.
func TestTimeHeuristicWouldNotHaveSavedTheSuccessor(t *testing.T) {
	old := testAgentConn("agent-privycs-us")
	old.LastHeartbeat = time.Now().Add(-90 * time.Second) // discovered late

	if time.Since(old.LastHeartbeat) <= 30*time.Second {
		t.Fatal("test setup: the dying connection must look stale")
	}

	// The old guard would have proceeded to UnregisterAgent(agent.ID) here, and
	// removed whatever entry existed. Identity is what distinguishes the cases.
	g := &Gateway{agents: make(map[string]*AgentConnection)}
	fresh := testAgentConn("agent-privycs-us")
	g.agents[fresh.ID] = fresh

	g.UnregisterAgentConn(old)

	if g.agents["agent-privycs-us"] != fresh {
		t.Error("identity check failed for a stale-heartbeat predecessor," +
			" which is precisely the case the time heuristic could not cover")
	}
}

// ---------------------------------------------------------------------------
// Noticing the state, whatever caused it
// ---------------------------------------------------------------------------

// TestOrphanedConnectionDetected pins that an inbound message on a connection nothing
// has registered is recognised. Nothing noticed this for three and a half hours:
// every liveness signal the gateway has is inbound, and inbound was working.
func TestOrphanedConnectionDetected(t *testing.T) {
	clearOrphanedConnectionNotice("agent-privycs-us")
	g := &Gateway{agents: make(map[string]*AgentConnection)}

	orphan := testAgentConn("agent-privycs-us") // delivering messages, registered nowhere

	if !g.noteAgentConnectionIfOrphaned(orphan) {
		t.Error("a connection that is sending while unregistered was not recognised;" +
			" the gateway can read it and cannot command it")
	}
}

func TestRegisteredConnectionIsNotReportedAsOrphaned(t *testing.T) {
	clearOrphanedConnectionNotice("agent-privycs-dev")
	g := &Gateway{agents: make(map[string]*AgentConnection)}

	conn := testAgentConn("agent-privycs-dev")
	g.agents[conn.ID] = conn

	if g.noteAgentConnectionIfOrphaned(conn) {
		t.Error("the normal case was reported as orphaned")
	}
}

// TestSupersededConnectionIsNotReportedAsOrphaned pins that a connection draining
// after being replaced is NOT an alert. The agent is commandable through its
// successor, so reporting it would be the alert-flood mistake in a new place.
func TestSupersededConnectionIsNotReportedAsOrphaned(t *testing.T) {
	clearOrphanedConnectionNotice("agent-privycs-us")
	g := &Gateway{agents: make(map[string]*AgentConnection)}

	fresh := testAgentConn("agent-privycs-us")
	g.agents[fresh.ID] = fresh
	old := testAgentConn("agent-privycs-us")

	if g.noteAgentConnectionIfOrphaned(old) {
		t.Error("a superseded connection was reported although the agent is" +
			" commandable through its successor")
	}
}

// TestOrphanedConnectionNoticeIsRateLimited pins the cooldown: the condition persists
// across every message, and one report per message would be its own flood.
func TestOrphanedConnectionNoticeIsRateLimited(t *testing.T) {
	clearOrphanedConnectionNotice("agent-rate-limited")

	if !shouldNotifyOrphanedConnection("agent-rate-limited") {
		t.Fatal("the first report must go out")
	}
	if shouldNotifyOrphanedConnection("agent-rate-limited") {
		t.Error("a second report went out immediately; the condition holds on every" +
			" message, so this would report thousands of times")
	}
}

// TestOrphanedConnectionNoticeClears pins that clearing lets a recurrence be reported
// at once rather than waiting out a stale cooldown.
func TestOrphanedConnectionNoticeClears(t *testing.T) {
	clearOrphanedConnectionNotice("agent-clearing")

	_ = shouldNotifyOrphanedConnection("agent-clearing")
	clearOrphanedConnectionNotice("agent-clearing")

	if !shouldNotifyOrphanedConnection("agent-clearing") {
		t.Error("a recurrence after clearing was suppressed")
	}
}
