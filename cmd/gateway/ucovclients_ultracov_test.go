package main

// Additional coverage for the OpenVPN clients HTTP handlers in
// openvpn_clients_api.go. These tests complement the existing
// openvpn_clients_api_coverage_test.go / _validation_test.go files by
// exercising branches those files leave uncovered:
//
//   - HandleGetOpenVPNClients success path (empty result) plus the
//     limit/offset/interface_id/user_id query-parameter parsing branches.
//   - HandleGetOpenVPNInterfaceClients success path (empty result).
//   - HandleUpdateOpenVPNClient malformed-JSON 400, not-found 404 and
//     generic DB-error 500 branches (reached past the twin guard).
//   - HandleDeleteOpenVPNClient not-found 404 and generic DB-error 500
//     branches (reached past the twin guard).
//
// The mutating handlers run a digital-twin guard before their first client
// lookup; we short-circuit that guard with WithTwinEngineWriter so no
// interface_twins queries are needed and the mock only has to satisfy the
// single openvpn_clients lookup. No real database, network, agent WebSocket
// or shell command is touched.
//
// Every top-level identifier is prefixed UcOvClients to avoid collisions with
// other test files in package main. The shared newHandlerCovGateway helper
// (handler_coverage_ipsec_openvpn_test.go) is reused, not redeclared.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ucOvClientsCountRows returns a single-column COUNT(*) result with value n so
// the pagination COUNT query in GetAll succeeds.
func ucOvClientsCountRows(n int) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"count"}).AddRow(n)
}

// ucOvClientsEmptySelectRows returns a zero-row result for the big
// openvpnClientSelectQuery; with no rows added, scanClients never scans, so the
// column set is irrelevant to the (skipped) row-scan.
func ucOvClientsEmptySelectRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id"})
}

// ===========================================================================
// HandleGetOpenVPNClients -- success (empty) 200 + query-param parsing
// ===========================================================================

func TestUcOvClientsGetClients_Empty200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients`).
		WillReturnRows(ucOvClientsCountRows(0))
	mock.ExpectQuery(`INNER JOIN openvpn_interfaces`).
		WillReturnRows(ucOvClientsEmptySelectRows())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/clients", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClients(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !UcOvClientsContains(body, `"total":0`) {
		t.Fatalf("expected total:0 in body, got %s", body)
	}
}

// interface_id + user_id + limit + offset all set: exercises every filter and
// pagination-parsing branch in the handler before the (empty) DB result.
func TestUcOvClientsGetClients_Filters200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients`).
		WillReturnRows(ucOvClientsCountRows(0))
	mock.ExpectQuery(`INNER JOIN openvpn_interfaces`).
		WillReturnRows(ucOvClientsEmptySelectRows())

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/openvpn/clients?interface_id=5&user_id=u-1&limit=50&offset=10", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClients(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !UcOvClientsContains(body, `"limit":50`) || !UcOvClientsContains(body, `"offset":10`) {
		t.Fatalf("expected limit:50/offset:10 echoed in body, got %s", body)
	}
}

// Invalid / out-of-range pagination values are ignored and defaults applied
// (limit stays 100, offset stays 0). Also covers the interface_id parse-failure
// branch (non-numeric => filter left unset).
func TestUcOvClientsGetClients_InvalidPagination200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients`).
		WillReturnRows(ucOvClientsCountRows(0))
	mock.ExpectQuery(`INNER JOIN openvpn_interfaces`).
		WillReturnRows(ucOvClientsEmptySelectRows())

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/openvpn/clients?interface_id=notnum&limit=bad&offset=-9", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClients(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !UcOvClientsContains(body, `"limit":100`) || !UcOvClientsContains(body, `"offset":0`) {
		t.Fatalf("expected default limit:100/offset:0, got %s", body)
	}
}

// ===========================================================================
// HandleGetOpenVPNInterfaceClients -- success (empty) 200
// ===========================================================================

func TestUcOvClientsGetInterfaceClients_Empty200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients`).
		WillReturnRows(ucOvClientsCountRows(0))
	mock.ExpectQuery(`INNER JOIN openvpn_interfaces`).
		WillReturnRows(ucOvClientsEmptySelectRows())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/3/clients", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaceClients(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !UcOvClientsContains(body, `"total":0`) {
		t.Fatalf("expected total:0 in body, got %s", body)
	}
}

// ===========================================================================
// HandleUpdateOpenVPNClient -- bad JSON 400, not found 404, DB error 500
// (twin guard short-circuited via WithTwinEngineWriter, so no twin queries)
// ===========================================================================

func TestUcOvClientsUpdate_BadJSON400(t *testing.T) {
	t.Parallel()
	g, _ := newHandlerCovGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("not-json"))
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNClient(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcOvClientsUpdate_NotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`INNER JOIN openvpn_interfaces`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNClient(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcOvClientsUpdate_DBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`INNER JOIN openvpn_interfaces`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNClient(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteOpenVPNClient -- not found 404, DB error 500
// ===========================================================================

func TestUcOvClientsDelete_NotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`INNER JOIN openvpn_interfaces`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNClient(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcOvClientsDelete_DBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`INNER JOIN openvpn_interfaces`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNClient(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// UcOvClientsContains is a tiny substring helper (avoids importing strings just for
// Contains) kept UcOvClients-adjacent to steer clear of package-level clashes.
func UcOvClientsContains(haystack, needle string) bool {
	return bytes.Contains([]byte(haystack), []byte(needle))
}
