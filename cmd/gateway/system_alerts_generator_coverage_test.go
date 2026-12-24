package main

// Coverage tests for system_alerts_generator.go.
//
// Constructors and the pure status/check methods are exercised directly.
// The createAlert HTTP path is redirected to an in-process httptest loopback
// server (no external network), so alert-emitting branches of
// checkAgentConnections / checkGatewayHealth can be covered without a live
// gateway endpoint. StartMonitoring (which spawns tickers) is deliberately
// not invoked. DB health is checked via a sqlmock-backed pool ping.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// sagCovGateway builds a minimal Gateway with the given agents map.
func sagCovGateway(agents map[string]*AgentConnection) *Gateway {
	if agents == nil {
		agents = make(map[string]*AgentConnection)
	}
	return &Gateway{
		agents:      agents,
		agentsMutex: sync.RWMutex{},
	}
}

// sagCovAlertSink returns a generator whose store counts the alerts it is
// given. The returned server is an idle loopback kept for the callers' Close.
func sagCovAlertSink(t *testing.T, g *Gateway) (*SystemAlertsGenerator, *int32, *httptest.Server) {
	t.Helper()
	var count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	sag := NewSystemAlertsGenerator(g)
	sag.store = func(_ context.Context, _ *SystemAlert) (bool, error) {
		atomic.AddInt32(&count, 1)
		return true, nil
	}
	return sag, &count, srv
}

// --- NewSystemAlertsGenerator --------------------------------------------

func TestSagCovNewSystemAlertsGenerator(t *testing.T) {
	g := sagCovGateway(nil)
	sag := NewSystemAlertsGenerator(g)
	if sag.gateway != g {
		t.Fatalf("gateway not wired through")
	}
	if sag.knownAgents == nil {
		t.Fatalf("knownAgents map not initialised")
	}
	if sag.store == nil {
		t.Fatalf("alert store not wired")
	}
}

// --- GetAgentConnectionStatus --------------------------------------------

func TestSagCovGetAgentConnectionStatusNilGateway(t *testing.T) {
	sag := NewSystemAlertsGenerator(nil)
	res := sag.GetAgentConnectionStatus()
	if res["status"] != "error" {
		t.Fatalf("expected error status, got %v", res["status"])
	}
	if res["agent_count"] != 0 {
		t.Fatalf("expected agent_count 0, got %v", res["agent_count"])
	}
}

func TestSagCovGetAgentConnectionStatusCritical(t *testing.T) {
	sag := NewSystemAlertsGenerator(sagCovGateway(nil))
	res := sag.GetAgentConnectionStatus()
	if res["status"] != "critical" {
		t.Fatalf("expected critical with zero agents, got %v", res["status"])
	}
	if res["agent_count"] != 0 {
		t.Fatalf("expected agent_count 0, got %v", res["agent_count"])
	}
}

func TestSagCovGetAgentConnectionStatusWarning(t *testing.T) {
	agents := map[string]*AgentConnection{
		"a1": {ID: "a1", Location: "eu", LastHeartbeat: time.Now()},
	}
	sag := NewSystemAlertsGenerator(sagCovGateway(agents))
	sag.expected = func() int { return 1 }
	if res := sag.GetAgentConnectionStatus(); res["status"] != "healthy" {
		t.Fatalf("the only site is connected, got %v", res["status"])
	}
	sag.expected = func() int { return 2 }
	res := sag.GetAgentConnectionStatus()
	if res["status"] != "warning" {
		t.Fatalf("expected warning with one of two agents, got %v", res["status"])
	}
	if res["agent_count"] != 1 {
		t.Fatalf("expected agent_count 1, got %v", res["agent_count"])
	}
}

func TestSagCovGetAgentConnectionStatusHealthyAndStale(t *testing.T) {
	agents := map[string]*AgentConnection{
		"fresh": {ID: "fresh", LastHeartbeat: time.Now()},
		"stale": {ID: "stale", LastHeartbeat: time.Now().Add(-5 * time.Minute)},
	}
	sag := NewSystemAlertsGenerator(sagCovGateway(agents))
	res := sag.GetAgentConnectionStatus()
	if res["status"] != "healthy" {
		t.Fatalf("expected healthy with two agents, got %v", res["status"])
	}
	list, ok := res["agents"].([]map[string]interface{})
	if !ok || len(list) != 2 {
		t.Fatalf("expected 2 agent entries, got %v", res["agents"])
	}
	var sawStale, sawConnected bool
	for _, a := range list {
		switch a["status"] {
		case "stale":
			sawStale = true
		case "connected":
			sawConnected = true
		}
	}
	if !sawStale || !sawConnected {
		t.Fatalf("expected both stale and connected statuses, got stale=%v connected=%v", sawStale, sawConnected)
	}
}

// --- checkAgentConnections -----------------------------------------------

func TestSagCovCheckAgentConnectionsNilGateway(t *testing.T) {
	sag := NewSystemAlertsGenerator(nil)
	// Must return without panic; lastAgentCheck untouched.
	sag.checkAgentConnections()
	if !sag.lastAgentCheck.IsZero() {
		t.Fatalf("expected lastAgentCheck untouched for nil gateway")
	}
}

func TestSagCovCheckAgentConnectionsNewAgentEmitsAlert(t *testing.T) {
	agents := map[string]*AgentConnection{
		"new1": {ID: "new1", LastHeartbeat: time.Now()},
	}
	sag, count, srv := sagCovAlertSink(t, sagCovGateway(agents))
	defer srv.Close()

	sag.checkAgentConnections()

	if atomic.LoadInt32(count) < 1 {
		t.Fatalf("expected at least one alert for new agent")
	}
	if _, ok := sag.knownAgents["new1"]; !ok {
		t.Fatalf("expected new1 recorded in knownAgents after check")
	}
	if sag.lastAgentCheck.IsZero() {
		t.Fatalf("expected lastAgentCheck updated")
	}
}

func TestSagCovCheckAgentConnectionsDisconnectEmitsAlert(t *testing.T) {
	// Known agent that is no longer present -> disconnect alert.
	sag, count, srv := sagCovAlertSink(t, sagCovGateway(nil))
	defer srv.Close()
	sag.knownAgents["gone"] = time.Now().Add(-time.Minute)

	sag.checkAgentConnections()

	if atomic.LoadInt32(count) < 1 {
		t.Fatalf("expected disconnect alert")
	}
	if _, ok := sag.knownAgents["gone"]; ok {
		t.Fatalf("expected gone agent dropped from knownAgents")
	}
}

func TestSagCovCheckAgentConnectionsStaleEmitsAlert(t *testing.T) {
	stale := time.Now().Add(-5 * time.Minute)
	agents := map[string]*AgentConnection{
		"slowpoke": {ID: "slowpoke", LastHeartbeat: stale},
	}
	g := sagCovGateway(agents)
	sag, count, srv := sagCovAlertSink(t, g)
	defer srv.Close()
	// Pre-seed knownAgents so it is NOT treated as "new" (only stale path fires).
	sag.knownAgents["slowpoke"] = stale

	sag.checkAgentConnections()

	if atomic.LoadInt32(count) < 1 {
		t.Fatalf("expected stale-connection alert")
	}
}

// --- checkGatewayHealth ---------------------------------------------------

func TestSagCovCheckGatewayHealthNilGateway(t *testing.T) {
	sag := NewSystemAlertsGenerator(nil)
	sag.checkGatewayHealth() // must not panic
}

func TestSagCovCheckGatewayHealthDBDownEmitsAlert(t *testing.T) {
	// dbManager nil -> database-down alert AND no-agents alert.
	sag, count, srv := sagCovAlertSink(t, sagCovGateway(nil))
	defer srv.Close()

	sag.checkGatewayHealth()

	if atomic.LoadInt32(count) < 1 {
		t.Fatalf("expected at least one health alert (db down / no agents)")
	}
}

func TestSagCovCheckGatewayHealthHealthyNoAlerts(t *testing.T) {
	// Healthy DB (ping ok) + two agents -> no alert emitted.
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectPing()

	agents := map[string]*AgentConnection{
		"a1": {ID: "a1", LastHeartbeat: time.Now()},
		"a2": {ID: "a2", LastHeartbeat: time.Now()},
	}
	g := sagCovGateway(agents)
	g.dbManager = &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}

	sag, count, srv := sagCovAlertSink(t, g)
	defer srv.Close()

	sag.checkGatewayHealth()

	if atomic.LoadInt32(count) != 0 {
		t.Fatalf("expected zero alerts for healthy gateway with two agents, got %d", atomic.LoadInt32(count))
	}
}

// The generator stores its alerts in the database itself. It used to post them
// to the gateway's own admin-only API without credentials and got 403, so no
// system alert (site disconnected/reconnected) was ever stored.
func TestSagCovCreateAlertWritesToDatabase(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	g := sagCovGateway(nil)
	g.connectionPool = &ConnectionPoolManager{currentDB: db}
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`INSERT INTO system_alerts_history`).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at"}).AddRow(1, time.Now()))

	sag := NewSystemAlertsGenerator(g)
	sag.createAlert(AlertData{AlertType: "agent_disconnected", Severity: "critical", Category: "agent",
		Title: "Agent Disconnected: site-a", Message: "gone", ServerID: "site-a"})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("alert was not written to the database: %v", err)
	}
}
