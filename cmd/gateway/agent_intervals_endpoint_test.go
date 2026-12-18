package main

// Coverage tests for agent_intervals_api and agent_config_endpoints
// (Phase F-230).

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// newIntervalsTestGateway builds a Gateway backed by sqlmock + an empty agents
// map (so the post-update WS push is a no-op: the agent is "not connected").
func newIntervalsTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}, mock
}

// --- L3 characterization tests: pin the DB-touching behaviour of both handlers
// (the previously-untested happy / defaults / not-found / db-error branches). ---

func TestHandleGetAgentIntervals_NotFound_ReturnsDefaults(t *testing.T) {
	g, mock := newIntervalsTestGateway(t)
	mock.ExpectQuery("FROM agent_configurations").
		WithArgs("a-1").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetAgentIntervals(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success   bool `json:"success"`
		Intervals struct {
			MetricsCollectionInterval  string `json:"metrics_collection_interval"`
			OverlayHealthCheckInterval string `json:"overlay_health_check_interval"`
		} `json:"intervals"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Intervals.MetricsCollectionInterval != "2s" || resp.Intervals.OverlayHealthCheckInterval != "1m" {
		t.Errorf("defaults not returned on no-rows: %+v", resp)
	}
}

func TestHandleGetAgentIntervals_DBError_500(t *testing.T) {
	g, mock := newIntervalsTestGateway(t)
	mock.ExpectQuery("FROM agent_configurations").
		WithArgs("a-1").
		WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetAgentIntervals(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

func TestHandleGetAgentIntervals_Happy_ReturnsStored(t *testing.T) {
	g, mock := newIntervalsTestGateway(t)
	rows := sqlmock.NewRows([]string{"m", "v", "c", "f", "vt", "o"}).
		AddRow("10s", "5s", "10m", "1m", "1m", "30s")
	mock.ExpectQuery("FROM agent_configurations").WithArgs("a-1").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleGetAgentIntervals(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !bytes.Contains([]byte(body), []byte(`"metrics_collection_interval":"10s"`)) {
		t.Errorf("stored intervals not echoed: %s", body)
	}
}

func TestHandleUpdateAgentIntervals_Happy_200(t *testing.T) {
	g, mock := newIntervalsTestGateway(t)
	mock.ExpectExec("UPDATE agent_configurations").WillReturnResult(sqlmock.NewResult(0, 1))

	body := `{"metrics_collection_interval":"5s","vpn_monitor_interval":"5s","crowdsec_report_interval":"5m","firewall_drift_check_interval":"30s","vpn_traffic_metrics_interval":"30s","overlay_health_check_interval":"1m"}`
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleUpdateAgentIntervals(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

const validIntervalsBody = `{"metrics_collection_interval":"2s","vpn_monitor_interval":"2s","crowdsec_report_interval":"5m","firewall_drift_check_interval":"30s","vpn_traffic_metrics_interval":"30s","overlay_health_check_interval":"1m"}`

// Invalid intervals are rejected before the database is touched: "0s" or a
// negative value used to be stored and pushed, and panicked the agent.
func TestHandleUpdateAgentIntervals_Invalid_400(t *testing.T) {
	for _, body := range []string{
		`{}`,
		strings.Replace(validIntervalsBody, `"metrics_collection_interval":"2s"`, `"metrics_collection_interval":"0s"`, 1),
		strings.Replace(validIntervalsBody, `"vpn_monitor_interval":"2s"`, `"vpn_monitor_interval":"-5s"`, 1),
		strings.Replace(validIntervalsBody, `"crowdsec_report_interval":"5m"`, `"crowdsec_report_interval":"abc"`, 1),
		strings.Replace(validIntervalsBody, `"vpn_traffic_metrics_interval":"30s"`, `"vpn_traffic_metrics_interval":"10m"`, 1),
	} {
		g, mock := newIntervalsTestGateway(t)
		req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
		req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
		w := httptest.NewRecorder()
		g.handleUpdateAgentIntervals(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body %s: want 400, got %d", body, w.Code)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("database touched for invalid body: %v", err)
		}
	}
}

func TestHandleUpdateAgentIntervals_NotFound_404(t *testing.T) {
	g, mock := newIntervalsTestGateway(t)
	mock.ExpectExec("UPDATE agent_configurations").WillReturnResult(sqlmock.NewResult(0, 0))

	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(validIntervalsBody))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "missing"})
	w := httptest.NewRecorder()
	g.handleUpdateAgentIntervals(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when no row updated, got %d", w.Code)
	}
}

func TestHandleUpdateAgentIntervals_DBError_500(t *testing.T) {
	g, mock := newIntervalsTestGateway(t)
	mock.ExpectExec("UPDATE agent_configurations").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(validIntervalsBody))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleUpdateAgentIntervals(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

func TestHandleGetAgentIntervals_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.handleGetAgentIntervals(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateAgentIntervals_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.handleUpdateAgentIntervals(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateAgentIntervals_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleUpdateAgentIntervals(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
