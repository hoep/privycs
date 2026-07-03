package main

// Coverage tests for ipsec_overlay_client_routing_api.go.
//
// Strategy (per task guidance):
//   1. Pure helpers (findSlash, nullStringValue, nullInt64Value) tested directly.
//   2. Handler validation / error branches via httptest + the shared
//      no-expectations sqlmock DB manager (newSQLMockDBManager) so any DB call
//      errors out and the handler takes its documented error path.
//
// Happy paths are intentionally skipped: the queries go through the
// repository.IPSecSQL layer with multi-column scans that are fragile to mock
// reliably, so we only assert the pre-DB and DB-error branches here.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// Pure helpers
// =========================================================================

func TestGw1IpsecOvlApiFindSlash(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want int
	}{
		{"", -1},
		{"10.0.0.1", -1},
		{"10.0.0.1/32", 8},
		{"/leading", 0},
		{"fd00::1/64", 7},
	}
	for _, c := range cases {
		if got := findSlash(c.in); got != c.want {
			t.Errorf("findSlash(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestGw1IpsecOvlApiNullStringValue(t *testing.T) {
	t.Parallel()
	if got := nullStringValue(sql.NullString{Valid: true, String: "abc"}); got != "abc" {
		t.Errorf("valid NullString: got %q want abc", got)
	}
	if got := nullStringValue(sql.NullString{Valid: false, String: "ignored"}); got != "" {
		t.Errorf("invalid NullString: got %q want empty", got)
	}
}

func TestGw1IpsecOvlApiNullInt64Value(t *testing.T) {
	t.Parallel()
	if got := nullInt64Value(sql.NullInt64{Valid: true, Int64: 42}); got != 42 {
		t.Errorf("valid NullInt64: got %d want 42", got)
	}
	if got := nullInt64Value(sql.NullInt64{Valid: false, Int64: 99}); got != 0 {
		t.Errorf("invalid NullInt64: got %d want 0", got)
	}
}

// =========================================================================
// Router helpers
// =========================================================================

func gw1IpsecOvlApiRouter(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/connections/{id}/routing", gw.HandleAssignIPSecConnectionRouting).Methods(http.MethodPost)
	r.HandleFunc("/api/v1/ipsec/connections/{id}/routing", gw.HandleRemoveIPSecConnectionRouting).Methods(http.MethodDelete)
	r.HandleFunc("/api/v1/ipsec/connections/{id}/routing", gw.HandleGetIPSecConnectionRouting).Methods(http.MethodGet)
	r.HandleFunc("/api/v1/ipsec/connections/{id}/bypass-networks", gw.HandleListIPSecBypassNetworks).Methods(http.MethodGet)
	r.HandleFunc("/api/v1/ipsec/connections/{id}/bypass-networks", gw.HandleAddIPSecBypassNetwork).Methods(http.MethodPost)
	r.HandleFunc("/api/v1/ipsec/connections/{id}/bypass-networks/{networkId}", gw.HandleDeleteIPSecBypassNetwork).Methods(http.MethodDelete)
	return r
}

func gw1IpsecOvlApiGateway(t *testing.T) *Gateway {
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

// =========================================================================
// HandleAssignIPSecConnectionRouting
// =========================================================================

func TestGw1IpsecOvlApiAssign_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	// Direct call with empty mux vars -> Atoi("") fails.
	gw := gw1IpsecOvlApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	gw.HandleAssignIPSecConnectionRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid connection ID") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestGw1IpsecOvlApiAssign_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/5/routing", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestGw1IpsecOvlApiAssign_MissingExitIDReturns400(t *testing.T) {
	t.Parallel()
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/5/routing", bytes.NewBufferString(`{"exit_id":0}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "exit_id is required") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestGw1IpsecOvlApiAssign_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/5/routing", bytes.NewBufferString(`{"exit_id":3}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	// First connection lookup query errors (no sqlmock expectation) -> 500.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// =========================================================================
// HandleRemoveIPSecConnectionRouting
// =========================================================================

func TestGw1IpsecOvlApiRemove_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	gw := gw1IpsecOvlApiGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	w := httptest.NewRecorder()
	gw.HandleRemoveIPSecConnectionRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw1IpsecOvlApiRemove_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/connections/7/routing", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// =========================================================================
// HandleGetIPSecConnectionRouting
// =========================================================================

func TestGw1IpsecOvlApiGet_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	gw := gw1IpsecOvlApiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	gw.HandleGetIPSecConnectionRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw1IpsecOvlApiGet_DBErrorReturnsUnassigned(t *testing.T) {
	t.Parallel()
	// On a scan error the exitID NullInt64 stays invalid, so the handler
	// takes the "assigned:false" 200 branch rather than the 500 path.
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/9/routing", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"assigned":false`) {
		t.Errorf("expected assigned:false, got: %s", w.Body.String())
	}
}

// =========================================================================
// HandleListIPSecBypassNetworks
// =========================================================================

func TestGw1IpsecOvlApiList_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	gw := gw1IpsecOvlApiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	gw.HandleListIPSecBypassNetworks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw1IpsecOvlApiList_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/4/bypass-networks", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// =========================================================================
// HandleAddIPSecBypassNetwork
// =========================================================================

func TestGw1IpsecOvlApiAdd_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	gw := gw1IpsecOvlApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	gw.HandleAddIPSecBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw1IpsecOvlApiAdd_MissingNetworkReturns400(t *testing.T) {
	t.Parallel()
	// Valid connection id -> twin-clone guard resolves interface to 0 on the
	// no-expectations DB (safe no-op), then the empty network field is rejected.
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/5/bypass-networks", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "network is required") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestGw1IpsecOvlApiAdd_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/connections/5/bypass-networks", bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// =========================================================================
// HandleDeleteIPSecBypassNetwork
// =========================================================================

func TestGw1IpsecOvlApiDelete_InvalidConnIDReturns400(t *testing.T) {
	t.Parallel()
	gw := gw1IpsecOvlApiGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	w := httptest.NewRecorder()
	gw.HandleDeleteIPSecBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGw1IpsecOvlApiDelete_InvalidNetworkIDReturns400(t *testing.T) {
	t.Parallel()
	// Valid connection id but non-numeric networkId -> 400 after the guard.
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/connections/5/bypass-networks/abc", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid network ID") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestGw1IpsecOvlApiDelete_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	// Valid conn + network ids -> delete query errors (no expectation) -> 500.
	router := gw1IpsecOvlApiRouter(gw1IpsecOvlApiGateway(t))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/connections/5/bypass-networks/8", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}
