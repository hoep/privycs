package main

// Coverage tests for the previously-untested overlay client-routing API handlers
// in overlay_client_routing_api.go. All tests drive the REAL handlers through
// httptest with a Gateway whose dbManager points at a sqlmock *sql.DB.
//
// Only branches that return BEFORE any agent dispatch (triggerRoutingUpdate /
// triggerBypassNetworkUpdate) are exercised: input-validation 400s, the
// default-provider-lookup 400, and DB-error 404/500s. The success paths that
// fan out a WebSocket command to a live agent are deliberately NOT driven.
//
// With no sqlmock expectations registered every query returns an error, so the
// handlers take their documented DB-error branch instead of dereferencing a nil
// *sql.DB. NewOverlayClientRoutingManager / NewGeoIPLookup spawn no goroutine
// and start no ticker, so this is -race clean against sqlmock.
//
// Test prefix: TestOCR_ / helper prefix: ocrCov

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ocrCovGateway builds a Gateway whose dbManager + connectionPool resolve to the
// same mocked *sql.DB.
func ocrCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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

// ocrCovVars wraps r with the given mux path vars.
func ocrCovVars(r *http.Request, vars map[string]string) *http.Request {
	return mux.SetURLVars(r, vars)
}

// ---------------------------------------------------------------------------
// HandleSelectExit
// ---------------------------------------------------------------------------

func TestOCR_SelectExit_BadJSON400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("{bad"))
	rec := httptest.NewRecorder()
	g.HandleSelectExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_SelectExit_MissingClientPeerID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"provider_interface_id":3}`))
	rec := httptest.NewRecorder()
	g.HandleSelectExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("client_peer_id is required")) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestOCR_SelectExit_MissingProviderID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"client_peer_id":7}`))
	rec := httptest.NewRecorder()
	g.HandleSelectExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("provider_interface_id is required")) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleListAvailableExits / HandleListAvailableRegions
// ---------------------------------------------------------------------------

func TestOCR_ListAvailableExits_NoDefault400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	// provider_interface_id absent -> default lookup Scan errors -> 400.
	req := httptest.NewRequest(http.MethodGet, "/exits", nil)
	rec := httptest.NewRecorder()
	g.HandleListAvailableExits(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_ListAvailableExits_DBError500(t *testing.T) {
	g, _ := ocrCovGateway(t)
	// provider_interface_id supplied -> GetAvailableExits query errors -> 500.
	req := httptest.NewRequest(http.MethodGet, "/exits?provider_interface_id=4", nil)
	rec := httptest.NewRecorder()
	g.HandleListAvailableExits(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_ListAvailableRegions_DBError500(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/regions?provider_interface_id=4", nil)
	rec := httptest.NewRecorder()
	g.HandleListAvailableRegions(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleSetPeerExit
// ---------------------------------------------------------------------------

func TestOCR_SetPeerExit_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/abc/exit", bytes.NewBufferString("{}")), map[string]string{"peerId": "abc"})
	rec := httptest.NewRecorder()
	g.HandleSetPeerExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_SetPeerExit_BadJSON400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/5/exit", bytes.NewBufferString("nope")), map[string]string{"peerId": "5"})
	rec := httptest.NewRecorder()
	g.HandleSetPeerExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_SetPeerExit_MissingExitPeerID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/5/exit", bytes.NewBufferString(`{"server_interface_id":2}`)), map[string]string{"peerId": "5"})
	rec := httptest.NewRecorder()
	g.HandleSetPeerExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("exit_peer_id is required")) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestOCR_SetPeerExit_MissingServerIfaceID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/5/exit", bytes.NewBufferString(`{"exit_peer_id":9}`)), map[string]string{"peerId": "5"})
	rec := httptest.NewRecorder()
	g.HandleSetPeerExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("server_interface_id is required")) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleGetPeerExit / HandleGetPeerRouting
// ---------------------------------------------------------------------------

func TestOCR_GetPeerExit_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodGet, "/peer/zz/exit", nil), map[string]string{"peerId": "zz"})
	rec := httptest.NewRecorder()
	g.HandleGetPeerExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_GetPeerRouting_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodGet, "/peer/zz/routing", nil), map[string]string{"peerId": "zz"})
	rec := httptest.NewRecorder()
	g.HandleGetPeerRouting(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_GetPeerRouting_NotConfigured200(t *testing.T) {
	g, mock := ocrCovGateway(t)
	expectClientLookups(mock, 123, 0, 0, 0)
	req := ocrCovVars(httptest.NewRequest(http.MethodGet, "/peer/123/routing", nil), map[string]string{"peerId": "123"})
	rec := httptest.NewRecorder()
	g.HandleGetPeerRouting(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"configured":false`)) {
		t.Fatalf("unknown client: got %d (%s)", rec.Code, rec.Body.String())
	}
}

// A database error used to read as "no rule configured".
func TestOCR_GetPeerRouting_DBError500(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodGet, "/peer/123/routing", nil), map[string]string{"peerId": "123"})
	rec := httptest.NewRecorder()
	g.HandleGetPeerRouting(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleSetRoundRobin
// ---------------------------------------------------------------------------

func TestOCR_SetRoundRobin_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/x/round-robin", bytes.NewBufferString("{}")), map[string]string{"peerId": "x"})
	rec := httptest.NewRecorder()
	g.HandleSetRoundRobin(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_SetRoundRobin_BadJSON400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/5/round-robin", bytes.NewBufferString("nope")), map[string]string{"peerId": "5"})
	rec := httptest.NewRecorder()
	g.HandleSetRoundRobin(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_SetRoundRobin_MissingServerIfaceID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/5/round-robin", bytes.NewBufferString(`{"region":"europe"}`)), map[string]string{"peerId": "5"})
	rec := httptest.NewRecorder()
	g.HandleSetRoundRobin(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("server_interface_id is required")) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleListBypassNetworks / HandleAddBypassNetwork / HandleDeleteBypassNetwork
// ---------------------------------------------------------------------------

func TestOCR_ListBypassNetworks_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodGet, "/iface/x/bypass", nil), map[string]string{"interfaceId": "x"})
	rec := httptest.NewRecorder()
	g.HandleListBypassNetworks(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_ListBypassNetworks_DBError500(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodGet, "/iface/3/bypass", nil), map[string]string{"interfaceId": "3"})
	rec := httptest.NewRecorder()
	g.HandleListBypassNetworks(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_AddBypassNetwork_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPost, "/iface/x/bypass", bytes.NewBufferString("{}")), map[string]string{"interfaceId": "x"})
	rec := httptest.NewRecorder()
	g.HandleAddBypassNetwork(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_AddBypassNetwork_BadJSON400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPost, "/iface/3/bypass", bytes.NewBufferString("nope")), map[string]string{"interfaceId": "3"})
	rec := httptest.NewRecorder()
	g.HandleAddBypassNetwork(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_AddBypassNetwork_MissingNetwork400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPost, "/iface/3/bypass", bytes.NewBufferString(`{"description":"d"}`)), map[string]string{"interfaceId": "3"})
	rec := httptest.NewRecorder()
	g.HandleAddBypassNetwork(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("network is required")) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestOCR_AddBypassNetwork_InvalidCIDR400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	// Valid required field but malformed CIDR -> AddBypassNetwork returns "invalid CIDR" -> 400,
	// before any agent dispatch.
	req := ocrCovVars(httptest.NewRequest(http.MethodPost, "/iface/3/bypass", bytes.NewBufferString(`{"network":"not-a-cidr"}`)), map[string]string{"interfaceId": "3"})
	rec := httptest.NewRecorder()
	g.HandleAddBypassNetwork(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("invalid CIDR")) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestOCR_DeleteBypassNetwork_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodDelete, "/bypass/x", nil), map[string]string{"networkId": "x"})
	rec := httptest.NewRecorder()
	g.HandleDeleteBypassNetwork(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleGetPeerGeoInfo / HandleUpdatePeerGeoInfo
// ---------------------------------------------------------------------------

func TestOCR_GetPeerGeoInfo_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodGet, "/peer/x/geo", nil), map[string]string{"peerId": "x"})
	rec := httptest.NewRecorder()
	g.HandleGetPeerGeoInfo(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_GetPeerGeoInfo_NotFound404(t *testing.T) {
	g, _ := ocrCovGateway(t)
	// Geo-info row Scan errors (no expectation) -> 404.
	req := ocrCovVars(httptest.NewRequest(http.MethodGet, "/peer/42/geo", nil), map[string]string{"peerId": "42"})
	rec := httptest.NewRecorder()
	g.HandleGetPeerGeoInfo(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_UpdatePeerGeoInfo_BadID400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/x/geo", bytes.NewBufferString("{}")), map[string]string{"peerId": "x"})
	rec := httptest.NewRecorder()
	g.HandleUpdatePeerGeoInfo(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_UpdatePeerGeoInfo_BadJSON400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/5/geo", bytes.NewBufferString("nope")), map[string]string{"peerId": "5"})
	rec := httptest.NewRecorder()
	g.HandleUpdatePeerGeoInfo(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOCR_UpdatePeerGeoInfo_MissingClientIP400(t *testing.T) {
	g, _ := ocrCovGateway(t)
	req := ocrCovVars(httptest.NewRequest(http.MethodPut, "/peer/5/geo", bytes.NewBufferString(`{}`)), map[string]string{"peerId": "5"})
	rec := httptest.NewRecorder()
	g.HandleUpdatePeerGeoInfo(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("client_ip is required")) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}
