package main

// Additional coverage for cmd/gateway/notification_health_monitor.go:
// Start, Stop, checkAgentConnectivity, checkVPNMetrics.
//
// notification_health_monitor_test.go already covers the purely-synchronous
// parts (config defaults, constructor, map mutations, getEffectiveConfig
// fallback) and explicitly skips these four as "long-running tickers that
// need the dispatcher + DB stack". We provide that stack here using a
// sqlmock-backed *sql.DB (so any query issued fails gracefully with an
// error instead of panicking on a nil *sql.DB) and a real
// NotificationDispatcher (constructed but never Start()-ed, so
// Dispatch() only does a non-blocking buffered channel send -- no consumer
// goroutine needed).

import (
	"database/sql"
	"testing"
	"time"
)

// p2notihealmoniGetDB returns a getDB closure backed by a sqlmock database
// with no expectations configured, so any query issued against it returns
// an error rather than panicking (as a literal nil *sql.DB would).
func p2notihealmoniGetDB(t *testing.T) func() *sql.DB {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	return func() *sql.DB { return dbm.GetDB() }
}

// TestP2NotiHealMoniStartThenStopNoPanic exercises Start() (which spawns the
// three monitor goroutines -- one of which, monitorCertificates, immediately
// runs a DB query synchronously) followed by Stop(), and asserts the pair
// completes cleanly without panicking or hanging.
func TestP2NotiHealMoniStartThenStopNoPanic(t *testing.T) {
	getDB := p2notihealmoniGetDB(t)
	dispatcher := NewNotificationDispatcher(getDB, nil, nil, nil, nil, nil)
	h := NewHealthMonitor(getDB, dispatcher, DefaultHealthMonitorConfig())

	h.Start()
	h.Stop() // closes shutdown + waits for all 3 monitor goroutines to exit
}

// TestP2NotiHealMoniStopWithoutStartNoPanic verifies Stop() is safe to call
// even when Start() was never invoked (wg counter is 0, so Wait() returns
// immediately).
func TestP2NotiHealMoniStopWithoutStartNoPanic(t *testing.T) {
	h := NewHealthMonitor(p2notihealmoniGetDB(t), nil, DefaultHealthMonitorConfig())
	h.Stop()
}

// TestP2NotiHealMoniCheckAgentConnectivityMarksStaleAgent verifies that an
// agent whose last-seen time is older than AgentStaleThreshold gets marked
// alerted exactly once.
func TestP2NotiHealMoniCheckAgentConnectivityMarksStaleAgent(t *testing.T) {
	getDB := p2notihealmoniGetDB(t)
	dispatcher := NewNotificationDispatcher(getDB, nil, nil, nil, nil, nil)
	config := DefaultHealthMonitorConfig()
	config.AgentStaleThreshold = 1 * time.Minute
	h := NewHealthMonitor(getDB, dispatcher, config)

	h.agentLastSeen["agent-stale"] = time.Now().Add(-10 * time.Minute)
	h.agentHostnames["agent-stale"] = "router-stale"

	h.checkAgentConnectivity()

	if !h.alertedAgents["agent-stale"] {
		t.Error("expected stale agent to be marked alerted")
	}
}

// TestP2NotiHealMoniCheckAgentConnectivityFreshAgentNotAlerted verifies a
// recently-seen agent is NOT marked alerted.
func TestP2NotiHealMoniCheckAgentConnectivityFreshAgentNotAlerted(t *testing.T) {
	getDB := p2notihealmoniGetDB(t)
	dispatcher := NewNotificationDispatcher(getDB, nil, nil, nil, nil, nil)
	config := DefaultHealthMonitorConfig()
	config.AgentStaleThreshold = 3 * time.Minute
	h := NewHealthMonitor(getDB, dispatcher, config)

	h.agentLastSeen["agent-fresh"] = time.Now()
	h.agentHostnames["agent-fresh"] = "router-fresh"

	h.checkAgentConnectivity()

	if h.alertedAgents["agent-fresh"] {
		t.Error("fresh agent must not be marked alerted")
	}
}

// TestP2NotiHealMoniCheckVPNMetricsMarksStaleMetrics verifies that when the
// agent itself is connected but its VPN metrics are stale, the metrics
// alerted flag is set.
func TestP2NotiHealMoniCheckVPNMetricsMarksStaleMetrics(t *testing.T) {
	getDB := p2notihealmoniGetDB(t)
	dispatcher := NewNotificationDispatcher(getDB, nil, nil, nil, nil, nil)
	config := DefaultHealthMonitorConfig()
	config.AgentStaleThreshold = 5 * time.Minute
	config.VPNMetricsStaleThreshold = 1 * time.Minute
	h := NewHealthMonitor(getDB, dispatcher, config)

	h.agentLastSeen["agent-1"] = time.Now() // agent itself connected
	h.agentHostnames["agent-1"] = "router-1"
	h.metricsLastSeen["agent-1"] = time.Now().Add(-10 * time.Minute) // stale metrics

	h.checkVPNMetrics()

	if !h.alertedMetrics["agent-1"] {
		t.Error("expected stale VPN metrics to be marked alerted")
	}
}

// TestP2NotiHealMoniCheckVPNMetricsSkipsDisconnectedAgent verifies that
// metrics are only checked for agents whose own connectivity is fresh; a
// disconnected agent's stale metrics must NOT trigger an alert (the agent
// disconnect alert covers that case instead).
func TestP2NotiHealMoniCheckVPNMetricsSkipsDisconnectedAgent(t *testing.T) {
	getDB := p2notihealmoniGetDB(t)
	dispatcher := NewNotificationDispatcher(getDB, nil, nil, nil, nil, nil)
	config := DefaultHealthMonitorConfig()
	config.AgentStaleThreshold = 1 * time.Minute
	config.VPNMetricsStaleThreshold = 1 * time.Minute
	h := NewHealthMonitor(getDB, dispatcher, config)

	// Agent itself is stale/disconnected (no agentLastSeen entry at all).
	h.metricsLastSeen["agent-orphan"] = time.Now().Add(-10 * time.Minute)

	h.checkVPNMetrics()

	if h.alertedMetrics["agent-orphan"] {
		t.Error("metrics for a disconnected agent must not be alerted here")
	}
}
