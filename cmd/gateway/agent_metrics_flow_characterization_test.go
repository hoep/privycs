package main

// Characterization (golden-output) tests for AgentMetricsAPIHandler.checkMetricsFlow.
//
// L3 of the high-risk service-extraction verification stack
// (docs/refactor/highrisk_service_extraction_verification.md): these pin the
// EXACT classification (status / healthy / seconds) that checkMetricsFlow
// produces for controlled inputs, written against the pre-extraction handler so
// the move into services.ClassifyMetricsFlowByHeartbeat /
// services.ApplyMetricLagDegradation is provably behaviour-preserving.
//
// checkMetricsFlow reads h.gateway.agents (heartbeats) and, only when healthy,
// the lazy h.gateway.dbManager.GetLastVPNMetricTime() (SELECT MAX(time) FROM
// wireguard_metrics_timeseries). The unhealthy paths never touch the DB.

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// newMetricsFlowTestHandler builds an AgentMetricsAPIHandler whose Gateway has
// the given agents and a sqlmock-backed dbManager (metricsReader wired so the
// healthy-path GetLastVPNMetricTime call resolves).
func newMetricsFlowTestHandler(t *testing.T, agents map[string]*AgentConnection) (*AgentMetricsAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	cp := &ConnectionPoolManager{currentDB: db}
	dm := &DatabaseManager{connectionPool: cp, metricsReader: NewDatabaseMetricsReader(cp)}
	g := &Gateway{agents: agents, dbManager: dm}
	return &AgentMetricsAPIHandler{gateway: g}, mock
}

func TestCheckMetricsFlow_NoAgents_Disconnected(t *testing.T) {
	h, _ := newMetricsFlowTestHandler(t, map[string]*AgentConnection{})
	got := h.checkMetricsFlow(time.Now())
	if got.Status != "disconnected" || got.Healthy {
		t.Fatalf("got %+v, want disconnected/unhealthy", got)
	}
	if !got.LastUpdateTime.IsZero() || got.SecondsSinceUpdate != 0 {
		t.Errorf("want zero LastUpdateTime + 0 seconds, got %+v", got)
	}
}

// Agents present but none has sent a heartbeat (zero time) -> disconnected.
func TestCheckMetricsFlow_ZeroHeartbeat_Disconnected(t *testing.T) {
	h, _ := newMetricsFlowTestHandler(t, map[string]*AgentConnection{
		"a1": {ID: "a1"}, // LastHeartbeat is the zero time
	})
	got := h.checkMetricsFlow(time.Now())
	if got.Status != "disconnected" || got.Healthy {
		t.Fatalf("got %+v, want disconnected/unhealthy", got)
	}
}

// Stale heartbeat (>30s) -> disconnected; the DB is never consulted.
func TestCheckMetricsFlow_StaleHeartbeat_Disconnected(t *testing.T) {
	now := time.Now()
	h, _ := newMetricsFlowTestHandler(t, map[string]*AgentConnection{
		"a1": {ID: "a1", LastHeartbeat: now.Add(-45 * time.Second)},
	})
	got := h.checkMetricsFlow(now)
	if got.Status != "disconnected" || got.Healthy {
		t.Fatalf("got %+v, want disconnected/unhealthy", got)
	}
	if got.SecondsSinceUpdate != 45 {
		t.Errorf("SecondsSinceUpdate = %d, want 45", got.SecondsSinceUpdate)
	}
}

// Fresh heartbeat + recent metric -> active (metric lag within threshold).
func TestCheckMetricsFlow_FreshHeartbeat_RecentMetric_Active(t *testing.T) {
	now := time.Now()
	h, mock := newMetricsFlowTestHandler(t, map[string]*AgentConnection{
		"a1": {ID: "a1", LastHeartbeat: now.Add(-5 * time.Second)},
	})
	// secondsSinceHeartbeat = 5; threshold for degrade is >15. Metric 10s ago -> no degrade.
	mock.ExpectQuery("wireguard_metrics_timeseries").
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(now.Add(-10 * time.Second)))
	got := h.checkMetricsFlow(now)
	if got.Status != "active" || !got.Healthy {
		t.Fatalf("got %+v, want active/healthy", got)
	}
	if got.SecondsSinceUpdate != 5 {
		t.Errorf("SecondsSinceUpdate = %d, want 5", got.SecondsSinceUpdate)
	}
}

// Fresh heartbeat + lagging metric (> heartbeat+10) -> degraded.
func TestCheckMetricsFlow_FreshHeartbeat_LaggingMetric_Degraded(t *testing.T) {
	now := time.Now()
	h, mock := newMetricsFlowTestHandler(t, map[string]*AgentConnection{
		"a1": {ID: "a1", LastHeartbeat: now.Add(-5 * time.Second)},
	})
	// secondsSinceHeartbeat = 5; metric 20s ago; 20 > 5+10 -> degraded.
	mock.ExpectQuery("wireguard_metrics_timeseries").
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(now.Add(-20 * time.Second)))
	got := h.checkMetricsFlow(now)
	if got.Status != "degraded" || got.Healthy {
		t.Fatalf("got %+v, want degraded/unhealthy", got)
	}
}

// Fresh heartbeat but the metric lookup errors -> stays active (degrade skipped).
func TestCheckMetricsFlow_FreshHeartbeat_MetricError_StaysActive(t *testing.T) {
	now := time.Now()
	h, mock := newMetricsFlowTestHandler(t, map[string]*AgentConnection{
		"a1": {ID: "a1", LastHeartbeat: now.Add(-5 * time.Second)},
	})
	mock.ExpectQuery("wireguard_metrics_timeseries").
		WillReturnRows(sqlmock.NewRows([]string{"max"})) // no rows -> NullTime invalid -> error
	got := h.checkMetricsFlow(now)
	if got.Status != "active" || !got.Healthy {
		t.Fatalf("got %+v, want active/healthy (degrade skipped on metric error)", got)
	}
}

// Most-recent heartbeat across multiple agents wins.
func TestCheckMetricsFlow_PicksMostRecentHeartbeat(t *testing.T) {
	now := time.Now()
	h, mock := newMetricsFlowTestHandler(t, map[string]*AgentConnection{
		"stale": {ID: "stale", LastHeartbeat: now.Add(-300 * time.Second)},
		"fresh": {ID: "fresh", LastHeartbeat: now.Add(-3 * time.Second)},
	})
	mock.ExpectQuery("wireguard_metrics_timeseries").
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(now.Add(-4 * time.Second)))
	got := h.checkMetricsFlow(now)
	if got.Status != "active" || !got.Healthy || got.SecondsSinceUpdate != 3 {
		t.Fatalf("got %+v, want active/healthy/3s (most-recent heartbeat)", got)
	}
}
