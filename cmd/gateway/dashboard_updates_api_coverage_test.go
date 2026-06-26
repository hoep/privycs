package main

// Coverage tests for the previously-untested dashboard-updates handlers and
// helpers in dashboard_updates_api.go.
//
// Everything is driven via httptest + sqlmock and in-memory struct state; no
// real database, network, agent dispatch, apt/cscli/suricata execution, or
// agent fan-out goroutine is touched:
//
//   - refreshGatewayUpdatesSummary (apt/cscli/suricata exec) is AVOIDED by
//     pre-populating dashboardUpdatesStore.gateway with a fresh lastGateway, so
//     HandleDashboardUpdates' needsRefresh branch is false.
//   - triggerAgentUpdatesRefresh (spawns goroutines + SendCommandAndWait to live
//     agents) is AVOIDED by never passing ?refresh=true.
//
// The module-level dashboardUpdatesStore is shared process state; duCovReset
// clears it before each test for order independence.
//
// Distinct name prefix `duCov` keeps these clear of other coverage-test
// prefixes (ttCov, bulkCov, waCov, ...).

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func duCovGatewayWithMock(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	dbm := &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}
	return &Gateway{
		dbManager:      dbm,
		connectionPool: dbm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// duCovReset clears the process-global dashboard-updates store and seeds a fresh
// gateway summary so HandleDashboardUpdates does NOT take the exec-shelling
// refresh branch.
func duCovReset(seedGateway bool) {
	dashboardUpdatesStore.Lock()
	dashboardUpdatesStore.agents = make(map[string]*DashboardUpdatesSummary)
	if seedGateway {
		dashboardUpdatesStore.gateway = &DashboardUpdatesSummary{
			AgentID:   "gateway",
			AgentName: "Gateway Server",
			Online:    true,
		}
		dashboardUpdatesStore.lastGateway = time.Now()
	} else {
		dashboardUpdatesStore.gateway = nil
		dashboardUpdatesStore.lastGateway = time.Time{}
	}
	dashboardUpdatesStore.Unlock()
}

func TestDuCovHandleDashboardUpdatesSuccess(t *testing.T) {
	duCovReset(true)
	g, mock := duCovGatewayWithMock(t)

	rows := sqlmock.NewRows([]string{"agent_id", "display_name", "agent_version"}).
		AddRow("agent-1", "Host One", "0.9.0").
		AddRow("agent-2", "Host Two", "")
	mock.ExpectQuery("FROM agent_configurations").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/updates", nil)
	w := httptest.NewRecorder()

	g.HandleDashboardUpdates(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["success"] != true {
		t.Fatalf("expected success=true, got %v", resp["success"])
	}
	// gateway summary + 2 agents from the version rows = 3 systems.
	if c, ok := resp["total_systems"].(float64); !ok || int(c) != 3 {
		t.Fatalf("expected total_systems=3, got %v", resp["total_systems"])
	}
}

func TestDuCovHandleDashboardUpdatesAgentVersionQueryError(t *testing.T) {
	duCovReset(true)
	g, _ := duCovGatewayWithMock(t)
	// No expectation registered -> ListAgentVersionsRows errors. The handler
	// tolerates this (err == nil guard) and still returns 200 with just the
	// seeded gateway summary.

	r := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/updates", nil)
	w := httptest.NewRecorder()

	g.HandleDashboardUpdates(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if c, ok := resp["total_systems"].(float64); !ok || int(c) != 1 {
		t.Fatalf("expected total_systems=1 (gateway only), got %v", resp["total_systems"])
	}
}

func TestDuCovHandleDashboardUpdatesIncludesReportedAgent(t *testing.T) {
	duCovReset(true)
	g, mock := duCovGatewayWithMock(t)

	// Seed an agent summary as if it had reported via handleUpdatesSummary.
	dashboardUpdatesStore.Lock()
	dashboardUpdatesStore.agents["agent-1"] = &DashboardUpdatesSummary{
		AgentID:        "agent-1",
		SystemUpdates:  5,
		CrowdSecUpdate: true,
		SuricataUpdate: true,
		RulesetStale:   true,
	}
	dashboardUpdatesStore.Unlock()

	rows := sqlmock.NewRows([]string{"agent_id", "display_name", "agent_version"}).
		AddRow("agent-1", "Host One", "0.9.0")
	mock.ExpectQuery("FROM agent_configurations").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/updates", nil)
	w := httptest.NewRecorder()

	g.HandleDashboardUpdates(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// total_system aggregates SystemUpdates across systems (gateway 0 + agent 5).
	if v, ok := resp["total_system"].(float64); !ok || int(v) != 5 {
		t.Fatalf("expected total_system=5, got %v", resp["total_system"])
	}
	// total_security counts crowdsec + suricata + ruleset-stale = 3.
	if v, ok := resp["total_security"].(float64); !ok || int(v) != 3 {
		t.Fatalf("expected total_security=3, got %v", resp["total_security"])
	}
}

func TestDuCovHandleUpdatesSummaryStores(t *testing.T) {
	duCovReset(false)
	g, mock := duCovGatewayWithMock(t)

	// resolveAgentDisplayName runs a QueryRow; return a name row.
	mock.ExpectQuery("FROM agent_configurations WHERE agent_id").
		WithArgs("agent-77").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("My Host"))

	agent := &AgentConnection{ID: "agent-77"}
	msg := GatewayMessage{
		Type:    "updates_summary",
		AgentID: "agent-77",
		Data: map[string]interface{}{
			"summary": map[string]interface{}{
				"system_updates":  float64(3),
				"crowdsec_update": true,
			},
		},
	}

	g.handleUpdatesSummary(agent, msg)

	dashboardUpdatesStore.RLock()
	stored, ok := dashboardUpdatesStore.agents["agent-77"]
	dashboardUpdatesStore.RUnlock()
	if !ok {
		t.Fatalf("expected summary stored for agent-77")
	}
	if stored.SystemUpdates != 3 || !stored.CrowdSecUpdate {
		t.Fatalf("stored summary fields wrong: %+v", stored)
	}
	if !stored.Online {
		t.Fatalf("stored summary should be Online")
	}
	if stored.AgentName != "My Host" {
		t.Fatalf("expected resolved display name, got %q", stored.AgentName)
	}
}

func TestDuCovHandleUpdatesSummaryNoSummaryKey(t *testing.T) {
	duCovReset(false)
	g, _ := duCovGatewayWithMock(t)

	// Missing "summary" key -> early return, nothing stored, no DB touched.
	g.handleUpdatesSummary(&AgentConnection{ID: "agent-x"}, GatewayMessage{
		Data: map[string]interface{}{},
	})

	dashboardUpdatesStore.RLock()
	_, ok := dashboardUpdatesStore.agents["agent-x"]
	dashboardUpdatesStore.RUnlock()
	if ok {
		t.Fatalf("nothing should be stored when summary key is absent")
	}
}

func TestDuCovResolveAgentDisplayNameFound(t *testing.T) {
	duCovReset(false)
	g, mock := duCovGatewayWithMock(t)
	mock.ExpectQuery("FROM agent_configurations WHERE agent_id").
		WithArgs("agent-9").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Resolved Name"))

	if got := g.resolveAgentDisplayName("agent-9"); got != "Resolved Name" {
		t.Fatalf("expected resolved name, got %q", got)
	}
}

func TestDuCovResolveAgentDisplayNameFallsBackToID(t *testing.T) {
	duCovReset(false)
	g, _ := duCovGatewayWithMock(t)
	// No expectation -> query errors -> falls back to the agentID itself.
	if got := g.resolveAgentDisplayName("agent-fallback"); got != "agent-fallback" {
		t.Fatalf("expected fallback to agentID, got %q", got)
	}
}

func TestDuCovGetLatestAgentVersion(t *testing.T) {
	// getLatestAgentVersion reads a .version-agent file relative to the test
	// binary / cwd. In the test environment that file is typically absent, so the
	// function returns "". Either a clean version string or "" is acceptable; the
	// point is that it does not panic and returns a trimmed value.
	v := getLatestAgentVersion()
	if v != "" && len(v) != len(stringsTrimSpaceDuCov(v)) {
		t.Fatalf("expected trimmed version, got %q", v)
	}
}

// stringsTrimSpaceDuCov mirrors strings.TrimSpace without importing strings just
// for one assertion; keeps the helper local and uniquely named.
func stringsTrimSpaceDuCov(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\n' || s[start] == '\t' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\n' || s[end-1] == '\t' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
