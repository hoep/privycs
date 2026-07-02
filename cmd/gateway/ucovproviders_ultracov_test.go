package main

// Coverage tests for overlay_providers_simplified_api.go
// (SimplifiedOverlayProviderAPI handlers).
//
// Strategy: exercise the cheap, robust branches -- input validation
// (bad path vars, malformed JSON, missing/invalid query params, the
// mutually-exclusive peer_id/country validation) plus the DB-error
// branches. For the DB-error paths we back the handler with a sqlmock
// *sql.DB that has NO expectations registered, so every repository
// query returns an error and the handler must respond with its
// documented 500 (or, for the ErrNoRows-distinguishing handlers, still
// 500 because the generic sqlmock error is not sql.ErrNoRows).
//
// Every top-level identifier is prefixed with "UcOvProviders" to avoid
// collisions when merged with sibling test files.

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// UcOvProvidersAPI builds a SimplifiedOverlayProviderAPI whose getDB
// returns a sqlmock-backed *sql.DB with no expectations registered.
// Only the fields exercised by validation / DB-error branches are set;
// namespaceManager/gateway/etc. are intentionally nil because those
// branches are never reached in the paths under test.
func UcOvProvidersAPI(t *testing.T) *SimplifiedOverlayProviderAPI {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &SimplifiedOverlayProviderAPI{
		getDB: func() *sql.DB { return db },
	}
}

// UcOvProvidersReq builds an httptest request with the given mux vars.
func UcOvProvidersReq(method, target, body string, vars map[string]string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

// ---------------------------------------------------------------------------
// Invalid path-variable (non-numeric peer_id / rule_id) -> 400
// ---------------------------------------------------------------------------

func TestUcOvProviders_GetProviderPeer_InvalidID(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleGetProviderPeer(w, UcOvProvidersReq(http.MethodGet, "/x", "", map[string]string{"peer_id": "abc"}))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestUcOvProviders_DeactivateProviderPeer_InvalidID(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleDeactivateProviderPeer(w, UcOvProvidersReq(http.MethodPost, "/x", "", map[string]string{"peer_id": "nope"}))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvProviders_UpdateProviderPeer_InvalidID(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleUpdateProviderPeer(w, UcOvProvidersReq(http.MethodPatch, "/x", "{}", map[string]string{"peer_id": "xx"}))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvProviders_HealthCheck_InvalidID(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleHealthCheckProviderPeer(w, UcOvProvidersReq(http.MethodPost, "/x", "", map[string]string{"peer_id": "bad"}))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvProviders_DeleteRoutingRule_InvalidID(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleDeleteRoutingRule(w, UcOvProvidersReq(http.MethodDelete, "/x", "", map[string]string{"rule_id": "abc"}))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// Malformed JSON body -> 400
// ---------------------------------------------------------------------------

func TestUcOvProviders_ActivateProviderPeer_BadJSON(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleActivateProviderPeer(w, UcOvProvidersReq(http.MethodPost, "/x", "{not json", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvProviders_SelectBestProvider_BadJSON(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleSelectBestProvider(w, UcOvProvidersReq(http.MethodPost, "/x", "]]", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvProviders_SetRoutingRule_BadJSON(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleSetRoutingRule(w, UcOvProvidersReq(http.MethodPost, "/x", "garbage", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUcOvProviders_UpdateProviderPeer_BadJSON(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleUpdateProviderPeer(w, UcOvProvidersReq(http.MethodPatch, "/x", "{bad", map[string]string{"peer_id": "5"}))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// SetRoutingRule mutual-exclusivity validation (peer_id XOR country) -> 400
// ---------------------------------------------------------------------------

func TestUcOvProviders_SetRoutingRule_NeitherSet(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	body := `{"server_interface_id":1,"routing_provider_peer_id":2,"routing_policy":"manual"}`
	api.HandleSetRoutingRule(w, UcOvProvidersReq(http.MethodPost, "/x", body, nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 when neither peer_id nor country set, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exactly one of") {
		t.Errorf("expected mutual-exclusivity message, got %s", w.Body.String())
	}
}

func TestUcOvProviders_SetRoutingRule_BothSet(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	body := `{"server_interface_id":1,"peer_id":7,"peer_country_code":"DE","routing_provider_peer_id":2,"routing_policy":"manual"}`
	api.HandleSetRoutingRule(w, UcOvProvidersReq(http.MethodPost, "/x", body, nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 when both peer_id and country set, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// GetRoutingRules query-param validation
// ---------------------------------------------------------------------------

func TestUcOvProviders_GetRoutingRules_MissingInterfaceID(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleGetRoutingRules(w, UcOvProvidersReq(http.MethodGet, "/api/v1/overlay/routing-rules", "", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on missing interface_id, got %d", w.Code)
	}
}

func TestUcOvProviders_GetRoutingRules_InvalidInterfaceID(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleGetRoutingRules(w, UcOvProvidersReq(http.MethodGet, "/api/v1/overlay/routing-rules?interface_id=abc", "", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on non-numeric interface_id, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// DB-error branches -> 500 (no sqlmock expectations registered)
// ---------------------------------------------------------------------------

func TestUcOvProviders_ListProviderPeers_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleListProviderPeers(w, UcOvProvidersReq(http.MethodGet, "/api/v1/overlay/providers", "", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestUcOvProviders_GetProviderPeer_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleGetProviderPeer(w, UcOvProvidersReq(http.MethodGet, "/x", "", map[string]string{"peer_id": "42"}))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestUcOvProviders_ListProviderInterfaces_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleListProviderInterfaces(w, UcOvProvidersReq(http.MethodGet, "/api/v1/overlay/interfaces", "", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestUcOvProviders_GetRoutingRules_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleGetRoutingRules(w, UcOvProvidersReq(http.MethodGet, "/api/v1/overlay/routing-rules?interface_id=3", "", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestUcOvProviders_SelectBestProvider_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	body := `{"provider_interface_id":1,"policy":"lowest_latency"}`
	api.HandleSelectBestProvider(w, UcOvProvidersReq(http.MethodPost, "/x", body, nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestUcOvProviders_UpdateProviderPeer_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	body := `{"country_code":"DE","city":"Berlin","latency_ms":12.5}`
	api.HandleUpdateProviderPeer(w, UcOvProvidersReq(http.MethodPatch, "/x", body, map[string]string{"peer_id": "9"}))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestUcOvProviders_DeleteRoutingRule_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleDeleteRoutingRule(w, UcOvProvidersReq(http.MethodDelete, "/x", "", map[string]string{"rule_id": "5"}))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestUcOvProviders_HealthCheck_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleHealthCheckProviderPeer(w, UcOvProvidersReq(http.MethodPost, "/x", "", map[string]string{"peer_id": "11"}))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestUcOvProviders_SyncOverlayStatus_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleSyncOverlayStatus(w, UcOvProvidersReq(http.MethodPost, "/api/v1/overlay/sync-status", "", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

func TestUcOvProviders_ActivateProviderPeer_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleActivateProviderPeer(w, UcOvProvidersReq(http.MethodPost, "/x", `{"peer_id":3}`, nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on peer lookup DB error, got %d", w.Code)
	}
}

func TestUcOvProviders_DeactivateProviderPeer_DBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	api.HandleDeactivateProviderPeer(w, UcOvProvidersReq(http.MethodPost, "/x", "", map[string]string{"peer_id": "8"}))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on peer lookup DB error, got %d", w.Code)
	}
}

func TestUcOvProviders_SetRoutingRule_PeerBranchDBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	body := `{"server_interface_id":1,"peer_id":7,"routing_provider_peer_id":2,"routing_policy":"manual","priority":10}`
	api.HandleSetRoutingRule(w, UcOvProvidersReq(http.MethodPost, "/x", body, nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on upsert DB error, got %d", w.Code)
	}
}

func TestUcOvProviders_SetRoutingRule_CountryBranchDBError(t *testing.T) {
	t.Parallel()
	api := UcOvProvidersAPI(t)
	w := httptest.NewRecorder()
	body := `{"server_interface_id":1,"peer_country_code":"DE","routing_provider_peer_id":2,"routing_policy":"manual","priority":10}`
	api.HandleSetRoutingRule(w, UcOvProvidersReq(http.MethodPost, "/x", body, nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on upsert DB error, got %d", w.Code)
	}
}
