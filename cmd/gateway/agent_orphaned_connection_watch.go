package main

import (
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// agent_orphaned_connection_watch.go -- notices an agent connection that can be
// READ but not WRITTEN to.
//
// On 2026-09-17 agent-privycs-us spent three and a half hours in exactly that
// state. A reconnect replaced its map entry, the replaced connection's teardown
// deleted the SUCCESSOR's entry (fixed in UnregisterAgentConn), and what remained
// was a live connection delivering metrics and logs normally while
// SendCommandAndWait answered "agent not connected" to every caller. last_seen
// stayed fresh, so every dashboard showed the agent online; the only visible trace
// was 82 auto-bans failing one after another.
//
// The fix for the cause is in UnregisterAgentConn. This exists because the cause
// was not the point: NOTHING NOTICED. Every liveness signal the gateway had was
// inbound, and inbound was working. A gateway that can receive from an agent but
// cannot command it is degraded, and that must be said out loud whatever produced
// it.
//
// The check is one map lookup on a path that already runs per message, gated by a
// cooldown so a persistent split-brain reports once per interval rather than once
// per message.

// orphanedConnectionNotifyInterval bounds how often one agent's orphaned-connection
// state is reported. Long enough not to add its own flood, short enough that the
// operator hears about it well inside the hours this went unnoticed.
const orphanedConnectionNotifyInterval = 15 * time.Minute

// orphanedConnectionRegistrationGrace is how long a connection that was never
// registered may send before it counts as orphaned. Authentication sets the
// agent ID BEFORE several DB steps and RegisterAgent runs only after them; the
// agent starts sending metrics as soon as it has sent its auth message.
const orphanedConnectionRegistrationGrace = 60 * time.Second

// orphanedConnectionNotified tracks the last report per agent ID.
var orphanedConnectionNotified sync.Map

// noteAgentConnectionIfOrphaned reports an inbound message arriving on a connection
// that is no longer the registered one for its agent.
//
// Returns true when the connection is orphaned, so callers and tests can act on the
// condition rather than only on the notification.
func (g *Gateway) noteAgentConnectionIfOrphaned(agent *AgentConnection) bool {
	if agent == nil || agent.ID == "" {
		return false
	}

	g.agentsMutex.RLock()
	current, exists := g.agents[agent.ID]
	g.agentsMutex.RUnlock()

	// Registered and identical: the normal case, and the one that must cost
	// nothing beyond the lookup.
	if exists && current == agent {
		return false
	}

	// A DIFFERENT connection holds the agent: this one has been superseded and is
	// simply draining. That is orderly and not worth reporting -- the agent is
	// commandable through its successor.
	if exists {
		return false
	}

	// Nothing is registered. Before calling that a split brain, ask whether THIS
	// connection is still alive -- because a dead one draining its queue looks
	// identical from here.
	//
	// THE FALSE POSITIVE THIS FIXES. On 2026-09-19 agent-privycs-dev dropped and
	// reconnected within two seconds, and this watchdog raised CRITICAL in the
	// gap:
	//
	//	08:47:02 WebSocket close 1006 (abnormal closure): unexpected EOF
	//	08:47:02 EVENT [AGENT_DISCONNECTED] reason=unregistered, Total agents=3
	//	08:47:03 [AGENT] ... is sending messages but is NOT registered
	//	08:47:04 Agent registered - Total agents=5
	//	08:48:10 Message queue processor stopped (4 workers)
	//
	// Close() closes messageQueue but the four workers keep draining what was
	// already buffered -- here for 68 seconds after the socket died. Every one of
	// those messages found nothing registered and looked exactly like the real
	// incident this watchdog was written for. The agent was healthy throughout: a
	// command sent minutes later returned HTTP 200 in 7ms, and the alert's own
	// advice ("restart the agent") was already moot, since it had re-registered
	// two seconds in.
	//
	// A closed connection is not "readable but not commandable". It is finished.
	// The condition worth reporting needs a LIVE connection, which is what the
	// real incident had: there the SUCCESSOR was alive and unregistered.
	if agent.IsClosed() {
		return false
	}

	// THE SECOND FALSE POSITIVE. On 2026-12-03 the gateway restarted and
	// agent-privycs-us reconnected at 20:13:14; its first metrics arrived at
	// 20:13:15 and raised CRITICAL, and RegisterAgent completed at 20:13:18.
	// The connection was not orphaned, it was still being authenticated: the
	// agent ID is set before the DB steps of the auth handler, registration
	// happens after them, and a busy DB right after a restart stretches that
	// gap to seconds. The real incident had a connection that HAD been
	// registered and then lost its entry. A connection that never was is only
	// suspicious once it has sent for longer than any authentication takes.
	if !agent.registered.Load() && time.Since(agent.ConnectedAt) < orphanedConnectionRegistrationGrace {
		return false
	}

	// A live connection delivering messages while nothing is registered: the
	// gateway can hear this agent and cannot speak to it.
	if !shouldNotifyOrphanedConnection(agent.ID) {
		return true
	}

	logger.Error("[AGENT] Agent %s is sending messages but is NOT registered: the gateway can read from it "+
		"and cannot send it any command. Every command dispatch to this agent will fail with "+
		"\"agent not connected\" until it reconnects.", agent.ID)

	if g.notificationDispatcher == nil {
		return true
	}

	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "agent_connection_orphaned",
		Severity: SeverityCritical,
		Category: CategoryServerStatus,
		Title:    "Agent " + agent.ID + " is reachable but not commandable",
		Message: "Agent " + agent.ID + " keeps delivering metrics, so it shows as online everywhere, " +
			"but it is not in the gateway's connection registry: no command can be sent to it. " +
			"Auto-bans, config pushes and interface commands aimed at this agent will fail with " +
			"\"agent not connected\". Restarting the agent on its host re-registers it. " +
			"Further reports for this agent are suppressed for " + orphanedConnectionNotifyInterval.String() + ".",
		Source:    agent.ID,
		SourceID:  agent.ID,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"agent_id": agent.ID,
			"hostname": agent.Hostname,
		},
		NotifyAll: true,
	})

	return true
}

// shouldNotifyOrphanedConnection applies the per-agent cooldown. LoadOrStore makes
// the check-and-set atomic against the parallel message workers.
func shouldNotifyOrphanedConnection(agentID string) bool {
	now := time.Now()
	v, loaded := orphanedConnectionNotified.LoadOrStore(agentID, now)
	if !loaded {
		return true
	}
	last, ok := v.(time.Time)
	if !ok || now.Sub(last) >= orphanedConnectionNotifyInterval {
		orphanedConnectionNotified.Store(agentID, now)
		return true
	}
	return false
}

// clearOrphanedConnectionNotice forgets an agent's cooldown so a later recurrence is
// reported at once instead of being swallowed by a stale timestamp.
func clearOrphanedConnectionNotice(agentID string) {
	orphanedConnectionNotified.Delete(agentID)
}
