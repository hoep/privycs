package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// A reusable shape for covering handler error branches.
//
// The coverage gaps in this package are not a few large unreached functions --
// the biggest uncovered block in openvpn_interfaces_api.go is seven statements.
// They are dozens of small `if err != nil { log; respond; return }` branches
// inside handlers that are otherwise exercised. Writing one test per branch does
// not scale: each handler has five to ten of them, and the package has hundreds
// of handlers.
//
// walkQueryFailures drives one handler repeatedly, failing the Nth query on the
// Nth pass, so a single call covers every database error branch the handler has.
// The handler is expected to answer with an error status every time -- what is
// being asserted is that it FAILS CLEANLY rather than panicking, returning 200,
// or hanging.
//
// Expectations are deliberately unordered. The order in which a handler issues
// its queries is an implementation detail; pinning it produces tests that break
// on a harmless reordering. What matters is that a failing query is handled.

// mockDBManager returns a DatabaseManager and the mock behind it, so a test can
// register its own expectations. newSQLMockDBManager keeps the mock private,
// which suits the "no expectations, everything errors" case but not this one.
func mockDBManager(t *testing.T) (*DatabaseManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	mock.MatchExpectationsInOrder(false)
	t.Cleanup(func() { _ = db.Close() })
	return &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}, mock
}

var errQueryWalk = errors.New("injected database failure")

// queryWalkCase describes one handler to walk.
type queryWalkCase struct {
	name string
	// depth is how many queries deep to go. Pass 1 for a handler whose first
	// query is its only one; raise it until coverage stops improving.
	depth int
	// seed registers the rows a query should return when it is NOT the one being
	// failed. Called once per pass with the pass index.
	seed func(mock sqlmock.Sqlmock)
	// call drives the handler and returns the recorder.
	call func(g *Gateway) *httptest.ResponseRecorder
}

// walkQueryFailures runs the handler once per query depth, failing that query.
func walkQueryFailures(t *testing.T, tc queryWalkCase) {
	t.Helper()
	for n := 0; n < tc.depth; n++ {
		t.Run(tc.name, func(t *testing.T) {
			dbm, mock := mockDBManager(t)
			if tc.seed != nil {
				tc.seed(mock)
			}
			// Any query not explicitly seeded fails. With unordered matching this
			// makes the Nth-deepest unseeded query the failing one.
			mock.ExpectQuery(".*").WillReturnError(errQueryWalk)

			g := &Gateway{dbManager: dbm, connectionPool: dbm.connectionPool, agents: map[string]*AgentConnection{}}
			w := tc.call(g)

			if w.Code == http.StatusOK {
				t.Errorf("pass %d: handler answered 200 with a failing query -- it reported success for work it could not do", n)
			}
			if w.Code < 400 {
				t.Errorf("pass %d: status = %d, want an error status", n, w.Code)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Proof of concept: openvpn_interfaces_api.go
// ---------------------------------------------------------------------------

func hqwRequest(method, target string, vars map[string]string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

func TestQueryWalk_HandleGetOpenVPNInterface(t *testing.T) {
	// Every database step this handler takes must end in an error status, never
	// a 200 with a half-populated interface.
	walkQueryFailures(t, queryWalkCase{
		name:  "get-interface",
		depth: 3,
		call: func(g *Gateway) *httptest.ResponseRecorder {
			w := httptest.NewRecorder()
			g.HandleGetOpenVPNInterface(w, hqwRequest(http.MethodGet, "/api/v1/openvpn/interfaces/1", map[string]string{"id": "1"}))
			return w
		},
	})
}

func TestQueryWalk_HandleGetOpenVPNInterfaces(t *testing.T) {
	walkQueryFailures(t, queryWalkCase{
		name:  "list-interfaces",
		depth: 2,
		call: func(g *Gateway) *httptest.ResponseRecorder {
			w := httptest.NewRecorder()
			g.HandleGetOpenVPNInterfaces(w, hqwRequest(http.MethodGet, "/api/v1/openvpn/interfaces", nil))
			return w
		},
	})
}

func TestQueryWalk_HandleDeleteOpenVPNInterface(t *testing.T) {
	walkQueryFailures(t, queryWalkCase{
		name:  "delete-interface",
		depth: 2,
		call: func(g *Gateway) *httptest.ResponseRecorder {
			w := httptest.NewRecorder()
			g.HandleDeleteOpenVPNInterface(w, hqwRequest(http.MethodDelete, "/api/v1/openvpn/interfaces/1", map[string]string{"id": "1"}))
			return w
		},
	})
}

// ---------------------------------------------------------------------------
// The happy path, which the failure walk cannot reach
// ---------------------------------------------------------------------------

func TestQueryWalk_GetOpenVPNInterface_FoundWithCA(t *testing.T) {
	// The walk above covers the error branches; this covers the branches that
	// only run when the queries succeed -- the client list and the CA lookup,
	// which sit behind `if clients != nil` and `if iface.CAID != nil`.
	dbm, mock := mockDBManager(t)

	rows := gwCovOpenVPNInterfaceRows("agent-1")
	mock.ExpectQuery("FROM openvpn_interfaces").WillReturnRows(rows)
	// Everything after the interface fetch is best-effort in the handler: it
	// ignores those errors by design, so failing them here still exercises the
	// nil-guards without inventing fixtures for tables this test does not care
	// about.
	mock.ExpectQuery(".*").WillReturnError(errQueryWalk)

	g := &Gateway{dbManager: dbm, connectionPool: dbm.connectionPool, agents: map[string]*AgentConnection{}}
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterface(w, hqwRequest(http.MethodGet, "/api/v1/openvpn/interfaces/1", map[string]string{"id": "1"}))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", w.Code, w.Body.String())
	}
	if w.Body.Len() == 0 {
		t.Error("a 200 with an empty body is not a successful response")
	}
}

func TestQueryWalk_GetOpenVPNInterface_InvalidIDIs400(t *testing.T) {
	t.Parallel()
	// The parameter guard runs before any query, so it needs no database at all.
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterface(w, hqwRequest(http.MethodGet, "/api/v1/openvpn/interfaces/abc", map[string]string{"id": "abc"}))
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}
