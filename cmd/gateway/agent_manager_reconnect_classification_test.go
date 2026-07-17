package main

import (
	"crypto/sha256"
	"database/sql"
	"os"
	"sync"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// REGRESSION: a reconnect must not downgrade the co-located agent to "Remote".
//
// RegisterAgent REPLACES the map entry with the freshly built AgentConnection,
// whose IsSystemAgent / DeploymentMode are zero. System-agent detection used to
// be gated on isNewAgent, so it ran on the FIRST connect and never again: the
// next WS reconnect wiped the classification and nothing restored it. The UI
// then showed the local agent as Remote, and every "fix" to the detection logic
// itself looked like it worked once and then regressed -- because the detection
// simply never ran a second time.
//
// These tests pin the CALL PATH, not the detection condition. The condition was
// already correct; it was unreachable on reconnect.
// ============================================================================

// amrcGateway builds a Gateway wired for RegisterAgent.
//
// RegisterAgent spawns background goroutines that unconditionally distribute the
// encryption key and push config baselines / the interface inventory. They are not
// what these tests are about, but a nil dependency there panics the whole test
// binary 200ms later, so they are given a sqlmock-backed DB with no expectations:
// every query fails, each goroutine logs and returns, and nothing is asserted on
// them. The agent's Conn stays nil, so no send is attempted either.
func amrcGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	pool := &ConnectionPoolManager{currentDB: db}
	hash := sha256.Sum256([]byte("amrc-test-master-key"))
	g := &Gateway{
		agents:         map[string]*AgentConnection{},
		agentsMutex:    sync.RWMutex{},
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agentKeyManager: &AgentKeyManager{
			getDB:     func() *sql.DB { return db },
			masterKey: hash[:],
		},
	}
	g.systemAgentManager = NewSystemAgentManager(g)
	return g
}

// amrcLocalAgentID returns the agent id the co-located agent enrols with:
// the convention is "agent-" + the gateway's own hostname.
func amrcLocalAgentID(t *testing.T) string {
	t.Helper()
	h, err := os.Hostname()
	if err != nil {
		t.Skipf("hostname unavailable: %v", err)
	}
	return "agent-" + h
}

// THE REGRESSION TEST. Registering the local agent a second time -- exactly what
// a WebSocket reconnect does -- must leave it classified as the system agent.
func TestRegisterAgentReconnectKeepsLocalAgentClassified(t *testing.T) {
	g := amrcGateway(t)
	id := amrcLocalAgentID(t)

	// First connect: detection runs, agent is marked.
	first := &AgentConnection{ID: id}
	g.RegisterAgent(first)
	if !first.IsSystemAgent {
		t.Fatalf("first connect did not classify the local agent: IsSystemAgent=%v deployment=%q",
			first.IsSystemAgent, first.DeploymentMode)
	}

	// Reconnect: a NEW connection object for the SAME id, with zero flags --
	// this is what the WS handler builds and what RegisterAgent stores.
	second := &AgentConnection{ID: id}
	g.RegisterAgent(second)

	if !second.IsSystemAgent {
		t.Fatal("a reconnect downgraded the local agent to Remote: detection did not run on re-registration")
	}
	if second.DeploymentMode != "hybrid" {
		t.Errorf("DeploymentMode after reconnect = %q, want \"hybrid\"", second.DeploymentMode)
	}

	// And the map must hold the re-classified object, since that is what
	// IsLocalAgent and the API read.
	g.agentsMutex.RLock()
	stored := g.agents[id]
	g.agentsMutex.RUnlock()
	if stored == nil || !stored.IsSystemAgent {
		t.Fatalf("the stored agent is not classified after reconnect: %+v", stored)
	}
	if !g.systemAgentManager.IsLocalAgent(id) {
		t.Fatal("IsLocalAgent is false after reconnect -- the UI would show the local agent as Remote")
	}
}

// Repeated reconnects must stay stable: detection is idempotent, so the tenth
// reconnect must be classified exactly like the first.
func TestRegisterAgentRepeatedReconnectsStayClassified(t *testing.T) {
	g := amrcGateway(t)
	id := amrcLocalAgentID(t)

	for i := 0; i < 10; i++ {
		conn := &AgentConnection{ID: id}
		g.RegisterAgent(conn)
		if !conn.IsSystemAgent {
			t.Fatalf("reconnect #%d lost the local-agent classification", i+1)
		}
	}
	if !g.systemAgentManager.IsLocalAgent(id) {
		t.Fatal("IsLocalAgent is false after repeated reconnects")
	}
}

// A remote agent must NOT be promoted by the now-unconditional detection call:
// OnAgentConnected returns early for anything that is not the local host.
func TestRegisterAgentReconnectDoesNotPromoteRemoteAgent(t *testing.T) {
	g := amrcGateway(t)

	for i := 0; i < 3; i++ {
		conn := &AgentConnection{ID: "agent-some-remote-box", Location: "DC1-A"}
		g.RegisterAgent(conn)
		if conn.IsSystemAgent {
			t.Fatalf("reconnect #%d promoted a REMOTE agent to system agent", i+1)
		}
		if conn.DeploymentMode != "" {
			t.Fatalf("reconnect #%d gave a remote agent DeploymentMode=%q", i+1, conn.DeploymentMode)
		}
	}
	if g.systemAgentManager.IsLocalAgent("agent-some-remote-box") {
		t.Fatal("a remote agent is reported as local")
	}
}
