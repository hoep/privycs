package main

// Coverage tests for peer_analytics_api.go.
//
// The queries run against a real database in traffic_rollups_integration_test.go;
// here only the wiring of the handler and its errors are tested.
//
// Helper/test names use the distinct "pacov" prefix to avoid colliding with
// other coverage test files in package main.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// pacovGateway builds a Gateway whose dbManager resolves to a mocked *sql.DB and
// returns the mock so the test can register query expectations.
func pacovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// pacovExpect registers the four queries of a request.
func pacovExpect(mock sqlmock.Sqlmock, tier string, now time.Time) {
	mock.ExpectQuery(`FROM peer_traffic_metrics_` + tier + `.*FROM peers`).WillReturnRows(
		sqlmock.NewRows([]string{"rx", "tx", "connected", "handshake", "stability"}).AddRow(int64(700), int64(534), 2, 5.0, 87.5))
	mock.ExpectQuery(`GROUP BY time ORDER BY time`).WillReturnRows(
		sqlmock.NewRows([]string{"time", "rx", "tx"}).AddRow(now, int64(100), int64(200)))
	mock.ExpectQuery(`SELECT id, name, interface_name`).WillReturnRows(
		sqlmock.NewRows([]string{"id", "name", "interface_name", "agent_id", "is_connected", "rx", "tx", "last_seen"}).
			AddRow(42, "peer-a", "wg0", "agent-1", true, int64(10), int64(20), nil))
	mock.ExpectQuery(`JOIN .* USING \(protocol, agent_id, interface_name, peer\)`).WillReturnRows(
		sqlmock.NewRows([]string{"time", "id", "name", "is_connected"}).AddRow(now, 42, "peer-a", true))
}

func pacovDo(t *testing.T, g *Gateway, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rr := httptest.NewRecorder()
	g.HandleGetPeerAnalytics(rr, req)
	return rr
}

// pacovDecode unmarshals the response body into a PeerMetricsResponse.
func pacovDecode(t *testing.T, rr *httptest.ResponseRecorder) PeerMetricsResponse {
	t.Helper()
	var resp PeerMetricsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode body: %v (body=%s)", err, rr.Body.String())
	}
	return resp
}

func TestPeerAnalytics_Tiers(t *testing.T) {
	for query, want := range map[string]string{
		"":                                "1min",
		"?time_range=1w&agent_id=a":       "hourly",
		"?time_range=1m&peer_id=42":       "daily",
		"?time_range=1h&interface_name=w": "1min",
	} {
		g, mock := pacovGateway(t)
		pacovExpect(mock, want, time.Now())
		rr := pacovDo(t, g, "/api/v1/analytics/peer-metrics"+query)
		if rr.Code != http.StatusOK {
			t.Fatalf("%q: %d %s", query, rr.Code, rr.Body)
		}
		resp := pacovDecode(t, rr)
		if resp.DataSource.Type != want || !resp.DataSource.IsAggregated || resp.DataSource.DataPoints != 1 {
			t.Errorf("%q: data source %+v", query, resp.DataSource)
		}
		if resp.Metrics.TotalTrafficBytes != 1234 || resp.Metrics.ConnectionStability != 87.5 || resp.Metrics.ActiveConnections != 2 {
			t.Errorf("%q: metrics %+v", query, resp.Metrics)
		}
		if len(resp.Peers) != 1 || resp.Peers[0].ID != 42 || len(resp.ConnectionHistory) != 1 {
			t.Errorf("%q: peers %+v history %+v", query, resp.Peers, resp.ConnectionHistory)
		}
	}
}

// A failed query is an error, not "no traffic".
func TestPeerAnalytics_Errors(t *testing.T) {
	g, mock := pacovGateway(t)
	mock.ExpectQuery(`FROM peers`).WillReturnError(assertErr("boom"))
	if rr := pacovDo(t, g, "/x"); rr.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", rr.Code)
	}
	if rr := pacovDo(t, g, "/x?peer_id=abc"); rr.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", rr.Code)
	}
}

// assertErr is a tiny error helper local to this file.
type pacovErr string

func (e pacovErr) Error() string { return string(e) }

func assertErr(msg string) error { return pacovErr(msg) }
