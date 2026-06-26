package main

// Coverage tests for the previously-untested VPN "top talkers" endpoint and its
// helpers in vpn_top_talkers_api.go.
//
// Everything is driven via httptest + sqlmock; no real database, network, agent
// dispatch, or process execution is touched. The handler's reachable status
// branches (200 success and 500 query-failure) plus the pure slice/time helpers
// and the two row-scanning query functions are exercised.
//
// The module-level topTalkersCache is shared process state; ttCovResetCache
// clears it before each test that depends on a cold cache so tests are
// order-independent and never see another test's cached rows.
//
// Distinct name prefix `ttCov` keeps these helpers/tests clear of the existing
// `bulkCov`, `waCov`, and other coverage-test prefixes.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// ttCovGatewayWithMock builds a Gateway whose dbManager resolves to a sqlmock
// *sql.DB, returning the mock so the test can register query expectations. The
// regexp query matcher lets a test match the (large) CTE queries by a short
// substring instead of the full SQL text.
func ttCovGatewayWithMock(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		connectionPool: &ConnectionPoolManager{currentDB: db},
		agents:         map[string]*AgentConnection{},
	}
	g.connectionPool = g.dbManager.connectionPool
	return g, mock
}

// ttCovResetCache clears the process-global top-talkers cache so the next call
// recomputes (and therefore hits the mocked DB).
func ttCovResetCache() {
	topTalkersCache.mu.Lock()
	topTalkersCache.computedAt = time.Time{}
	topTalkersCache.clients = nil
	topTalkersCache.interfaces = nil
	topTalkersCache.mu.Unlock()
}

func ttCovClientRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"name", "protocol", "iface", "rx", "tx"}).
		AddRow("alice", "wireguard", "wg0", int64(1000), int64(2000)).
		AddRow("bob", "openvpn", "tun0", int64(500), int64(750))
}

func ttCovInterfaceRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"iface", "protocol", "rx", "tx", "clients"}).
		AddRow("wg0", "wireguard", int64(1500), int64(2750), 2)
}

func TestTtCovHandleGetVPNTopTalkersSuccess(t *testing.T) {
	ttCovResetCache()
	g, mock := ttCovGatewayWithMock(t)

	mock.ExpectQuery("FROM allc").WillReturnRows(ttCovClientRows())
	mock.ExpectQuery("GROUP BY iface").WillReturnRows(ttCovInterfaceRows())

	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/top-talkers?limit=1", nil)
	w := httptest.NewRecorder()

	g.HandleGetVPNTopTalkers(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}

	var resp TopTalkersResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success=true")
	}
	if resp.Period != "today" {
		t.Fatalf("expected period=today, got %q", resp.Period)
	}
	// limit=1 must slice the 2 cached clients down to 1.
	if len(resp.Clients) != 1 {
		t.Fatalf("expected 1 client after limit slice, got %d", len(resp.Clients))
	}
}

func TestTtCovHandleGetVPNTopTalkersClientsQueryError(t *testing.T) {
	ttCovResetCache()
	g, _ := ttCovGatewayWithMock(t)
	// No expectations registered -> the first (clients) query fails -> 500.

	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/top-talkers", nil)
	w := httptest.NewRecorder()

	g.HandleGetVPNTopTalkers(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestTtCovHandleGetVPNTopTalkersInvalidLimitFallsBackToDefault(t *testing.T) {
	ttCovResetCache()
	g, mock := ttCovGatewayWithMock(t)
	mock.ExpectQuery("FROM allc").WillReturnRows(ttCovClientRows())
	mock.ExpectQuery("GROUP BY iface").WillReturnRows(ttCovInterfaceRows())

	// limit is non-numeric -> Atoi fails -> default (7) is used; the 2 cached
	// clients are returned (fewer than the default), exercising the sliceClients
	// "limit > len" branch.
	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/top-talkers?limit=notanumber", nil)
	w := httptest.NewRecorder()

	g.HandleGetVPNTopTalkers(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp TopTalkersResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Clients) != 2 {
		t.Fatalf("expected 2 clients, got %d", len(resp.Clients))
	}
}

func TestTtCovHandleGetVPNTopTalkersCacheServesSecondCall(t *testing.T) {
	ttCovResetCache()
	g, mock := ttCovGatewayWithMock(t)
	// Only ONE pair of expectations: the second handler call must be served from
	// the cache (computedAt fresh) without touching the DB again.
	mock.ExpectQuery("FROM allc").WillReturnRows(ttCovClientRows())
	mock.ExpectQuery("GROUP BY iface").WillReturnRows(ttCovInterfaceRows())

	for i := 0; i < 2; i++ {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/top-talkers?limit=5", nil)
		w := httptest.NewRecorder()
		g.HandleGetVPNTopTalkers(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("call %d: expected 200, got %d", i, w.Code)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interaction (cache should have served 2nd call): %v", err)
	}
}

func TestTtCovGetTopTalkersCachedInterfaceQueryError(t *testing.T) {
	ttCovResetCache()
	g, mock := ttCovGatewayWithMock(t)
	// Clients query succeeds, interfaces query has no expectation -> error path
	// inside getTopTalkersCached after the first query.
	mock.ExpectQuery("FROM allc").WillReturnRows(ttCovClientRows())

	_, _, err := g.getTopTalkersCached(context.Background())
	if err == nil {
		t.Fatalf("expected error from interfaces query, got nil")
	}
}

func TestTtCovSliceClients(t *testing.T) {
	in := []TopTalkerClient{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	if got := ttCovLen(sliceClients(in, 2)); got != 2 {
		t.Fatalf("limit 2: expected 2, got %d", got)
	}
	// limit greater than len clamps to len.
	if got := ttCovLen(sliceClients(in, 99)); got != 3 {
		t.Fatalf("limit 99: expected 3, got %d", got)
	}
}

func TestTtCovSliceInterfaces(t *testing.T) {
	in := []TopTalkerInterface{{Interface: "wg0"}, {Interface: "tun0"}}
	if got := len(sliceInterfaces(in, 1)); got != 1 {
		t.Fatalf("limit 1: expected 1, got %d", got)
	}
	if got := len(sliceInterfaces(in, 50)); got != 2 {
		t.Fatalf("limit 50: expected 2, got %d", got)
	}
}

func TestTtCovTodayStart(t *testing.T) {
	got := todayStart()
	if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 || got.Nanosecond() != 0 {
		t.Fatalf("todayStart should be local midnight, got %v", got)
	}
	now := time.Now()
	if got.Year() != now.Year() || got.Month() != now.Month() || got.Day() != now.Day() {
		t.Fatalf("todayStart date should match today: got %v", got)
	}
}

func TestTtCovQueryTopTalkerClientsScanError(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	// Return a row with too few columns -> Scan fails -> error path.
	mock.ExpectQuery("FROM allc").WillReturnRows(
		sqlmock.NewRows([]string{"name"}).AddRow("only-one-col"),
	)
	if _, err := queryTopTalkerClients(context.Background(), db, 10); err == nil {
		t.Fatalf("expected scan error, got nil")
	}
}

func TestTtCovQueryTopTalkerInterfacesScanError(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery("GROUP BY iface").WillReturnRows(
		sqlmock.NewRows([]string{"iface"}).AddRow("wg0"),
	)
	if _, err := queryTopTalkerInterfaces(context.Background(), db, 10); err == nil {
		t.Fatalf("expected scan error, got nil")
	}
}

// ttCovLen is a tiny helper so the slice-length assertions above read clearly
// and do not collide with any package-level identifier.
func ttCovLen(c []TopTalkerClient) int { return len(c) }
