package main

// Handler-level coverage tests for previously-untested WireGuard peer, peer
// template, and overlay routing-interface HTTP handlers. These targets were at
// 0% statement coverage:
//
//   - peers_api.go            : HandleGetPeers (nil-DB + DB-error branches)
//   - peer_templates_api.go   : HandleListPeerTemplates / HandleGetPeerTemplate /
//                               HandleCreatePeerTemplate / HandleUpdatePeerTemplate /
//                               HandleDeletePeerTemplate / HandleListTemplatesByInterface
//   - overlay_routing_api.go  : HandleListRoutingInterfaces / HandleLinkRoutingInterfaces /
//                               HandleUnlinkRoutingInterface / HandleConfigureGeoRules /
//                               HandleListGeoRules
//
// All tests drive the handlers via httptest + sqlmock; no real database or
// network is touched. Each handler is exercised on its happy path (where it is
// reachable without a live agent WebSocket) plus the easy error branches
// (400 bad param / body, 404 not found, 500 DB error).
//
// Helper and test-function names are unique to this file to avoid colliding
// with the existing handler_coverage_*_test.go helpers (newSQLMockDBManager,
// covWithClaims, etc.).

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// wgpeerNewGatewayMock builds a Gateway whose dbManager / connectionPool both
// resolve to the same mocked *sql.DB, mirroring the pattern used by the other
// handler-coverage suites but with a distinct name.
func wgpeerNewGatewayMock(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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

// wgpeerNewOverlayHandlerMock builds an OverlayRoutingAPIHandler backed by a
// sqlmock *sql.DB. NewOverlayRoutingAPIHandler dereferences getDB() during
// construction, so the closure must return the live mocked handle.
func wgpeerNewOverlayHandlerMock(t *testing.T) (*OverlayRoutingAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	getDB := func() *sql.DB { return db }
	return NewOverlayRoutingAPIHandler(getDB, nil), mock
}

// ===========================================================================
// peers_api.go :: HandleGetPeers
// ===========================================================================

func TestWGPeer_HandleGetPeers_NilDBManager_500(t *testing.T) {
	g := &Gateway{dbManager: nil}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers", nil)
	w := httptest.NewRecorder()
	g.HandleGetPeers(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected error envelope: %s", w.Body.String())
	}
}

func TestWGPeer_HandleGetPeers_DBError_500(t *testing.T) {
	g, mock := wgpeerNewGatewayMock(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers", nil)
	w := httptest.NewRecorder()
	g.HandleGetPeers(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to query peers") {
		t.Errorf("expected query-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// peer_templates_api.go :: HandleListPeerTemplates
// ===========================================================================

func TestWGPeer_HandleListPeerTemplates_Empty_200(t *testing.T) {
	g, mock := wgpeerNewGatewayMock(t)
	// Empty result set -> use case returns an empty slice, handler 200 with count 0.
	cols := []string{
		"id", "template_name", "interface_id", "interface_name", "interface_role",
		"tunnel_type", "server_networks", "peer_networks", "persistent_keepalive",
		"peer_type", "description", "created_by", "bypass_networks", "excluded_networks",
		"routing_policy", "round_robin_region", "round_robin_interval",
		"created_at", "updated_at",
	}
	mock.ExpectQuery(`FROM peer_templates pt`).WillReturnRows(sqlmock.NewRows(cols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/peer-templates", nil)
	w := httptest.NewRecorder()
	g.HandleListPeerTemplates(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"success":true`) {
		t.Errorf("missing success flag: %s", body)
	}
	if !strings.Contains(body, `"count":0`) {
		t.Errorf("expected count 0: %s", body)
	}
}

func TestWGPeer_HandleListPeerTemplates_DBError_500(t *testing.T) {
	g, mock := wgpeerNewGatewayMock(t)
	mock.ExpectQuery(`FROM peer_templates pt`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/peer-templates", nil)
	w := httptest.NewRecorder()
	g.HandleListPeerTemplates(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list templates") {
		t.Errorf("expected list-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// peer_templates_api.go :: HandleGetPeerTemplate
// ===========================================================================

func TestWGPeer_HandleGetPeerTemplate_InvalidID_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/peer-templates/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetPeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid template ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleGetPeerTemplate_NotFound_404(t *testing.T) {
	g, mock := wgpeerNewGatewayMock(t)
	mock.ExpectQuery(`FROM peer_templates pt`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/peer-templates/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetPeerTemplate(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Template not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}

// ===========================================================================
// peer_templates_api.go :: HandleCreatePeerTemplate (validation branches)
// ===========================================================================

func TestWGPeer_HandleCreatePeerTemplate_BadBody_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peer-templates",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	g.HandleCreatePeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected invalid-body message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleCreatePeerTemplate_MissingName_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peer-templates",
		bytes.NewBufferString(`{"interface_id":1,"tunnel_type":"full"}`))
	w := httptest.NewRecorder()
	g.HandleCreatePeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "template_name is required") {
		t.Errorf("expected template_name message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleCreatePeerTemplate_MissingInterface_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peer-templates",
		bytes.NewBufferString(`{"template_name":"t","tunnel_type":"full"}`))
	w := httptest.NewRecorder()
	g.HandleCreatePeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "interface_id is required") {
		t.Errorf("expected interface_id message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleCreatePeerTemplate_BadTunnelType_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peer-templates",
		bytes.NewBufferString(`{"template_name":"t","interface_id":1,"tunnel_type":"weird"}`))
	w := httptest.NewRecorder()
	g.HandleCreatePeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "tunnel_type must be 'full' or 'split'") {
		t.Errorf("expected tunnel_type message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleCreatePeerTemplate_SplitNoNetworks_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peer-templates",
		bytes.NewBufferString(`{"template_name":"t","interface_id":1,"tunnel_type":"split"}`))
	w := httptest.NewRecorder()
	g.HandleCreatePeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Split tunnel requires at least one") {
		t.Errorf("expected split-tunnel message: %s", w.Body.String())
	}
}

// ===========================================================================
// peer_templates_api.go :: HandleUpdatePeerTemplate (validation branches)
// ===========================================================================

func TestWGPeer_HandleUpdatePeerTemplate_InvalidID_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/peer-templates/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	g.HandleUpdatePeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid template ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleUpdatePeerTemplate_BadTunnelType_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/peer-templates/3",
		bytes.NewBufferString(`{"tunnel_type":"weird"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdatePeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "tunnel_type must be 'full' or 'split'") {
		t.Errorf("expected tunnel_type message: %s", w.Body.String())
	}
}

// ===========================================================================
// peer_templates_api.go :: HandleDeletePeerTemplate
// ===========================================================================

func TestWGPeer_HandleDeletePeerTemplate_InvalidID_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/peer-templates/z", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "z"})
	w := httptest.NewRecorder()
	g.HandleDeletePeerTemplate(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestWGPeer_HandleDeletePeerTemplate_Happy_200(t *testing.T) {
	g, mock := wgpeerNewGatewayMock(t)
	mock.ExpectExec(`DELETE FROM peer_templates`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/peer-templates/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleDeletePeerTemplate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Template deleted successfully") {
		t.Errorf("expected delete-success message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleDeletePeerTemplate_NotFound_404(t *testing.T) {
	g, mock := wgpeerNewGatewayMock(t)
	// Zero rows affected -> use case returns "template not found" -> handler 404.
	mock.ExpectExec(`DELETE FROM peer_templates`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 0))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/peer-templates/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeletePeerTemplate(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to delete template") {
		t.Errorf("expected delete-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// peer_templates_api.go :: HandleListTemplatesByInterface
// ===========================================================================

func TestWGPeer_HandleListTemplatesByInterface_InvalidID_400(t *testing.T) {
	g, _ := wgpeerNewGatewayMock(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/bad/templates", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	g.HandleListTemplatesByInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("expected invalid-interface message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleListTemplatesByInterface_DBError_500(t *testing.T) {
	g, mock := wgpeerNewGatewayMock(t)
	mock.ExpectQuery(`FROM peer_templates pt`).
		WithArgs(2).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/2/templates", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "2"})
	w := httptest.NewRecorder()
	g.HandleListTemplatesByInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list templates") {
		t.Errorf("expected list-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// overlay_routing_api.go :: HandleListRoutingInterfaces
// ===========================================================================

// TestWGPeer_HandleListRoutingInterfaces_DroppedTable_500 replaces a test that asserted this
// endpoint returns 200 with `"total":0`.
//
// GET /api/v1/overlay/routing-interfaces calls OverlayProviderRepository.ListAll, whose only
// backing relation was overlay_providers -- a table dropped by migration 072. It therefore
// answers HTTP 500 in production and always has:
//
//	pq: relation "overlay_providers" does not exist
//
// The old test reached 200 only by handing sqlmock a fabricated 21-column empty result set for
// a table that does not exist. sqlmock matches SQL as TEXT and never contacts PostgreSQL, so
// it happily served rows for a relation the database has no knowledge of. That assertion
// documented a defect as a contract: it would have gone on passing forever while the endpoint
// 500'd for every real caller.
//
// 500 is the honest status here. The endpoint is genuinely non-functional, and the repository
// now says so precisely instead of emitting a statement PostgreSQL rejects. Restoring the
// FEATURE is an owner decision, not a test fix -- the working provider list already exists at
// OverlayProviderAPIHandler.HandleListProviders, which reads wireguard_peers and returns 200
// today; pointing this route at that path would change behaviour and is out of scope here.
func TestWGPeer_HandleListRoutingInterfaces_DroppedTable_500(t *testing.T) {
	h, mock := wgpeerNewOverlayHandlerMock(t)

	// No query expectation is registered on purpose: ListAll must NOT reach the database.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/routing-interfaces", nil)
	w := httptest.NewRecorder()
	h.HandleListRoutingInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 (overlay_providers was dropped), got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list routing interfaces") {
		t.Errorf("expected the list-failure message: %s", w.Body.String())
	}
	// The repository must fail without issuing SQL against the dropped table.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("ListAll must not issue SQL: %v", err)
	}
}

// TestWGPeer_HandleListRoutingInterfaces_DBError_500 pins that the handler maps a repository
// failure onto 500 and does not leak the underlying error text to the caller.
//
// The former `mock.ExpectQuery("FROM overlay_providers").WillReturnError(...)` is gone: that
// expectation could never match, because the repository no longer issues SQL for a table that
// does not exist. Keeping it would have implied a query path that has not existed since
// migration 072.
func TestWGPeer_HandleListRoutingInterfaces_DBError_500(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/routing-interfaces", nil)
	w := httptest.NewRecorder()
	h.HandleListRoutingInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list routing interfaces") {
		t.Errorf("expected list-failure message: %s", w.Body.String())
	}
	// The precise schema explanation belongs in the log, not the HTTP body.
	if strings.Contains(w.Body.String(), "overlay_providers") {
		t.Errorf("internal schema detail must not leak to the client: %s", w.Body.String())
	}
}

// ===========================================================================
// overlay_routing_api.go :: HandleLinkRoutingInterfaces (param/body branches)
// ===========================================================================

func TestWGPeer_HandleLinkRoutingInterfaces_InvalidInterfaceID_400(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/x/overlay/links",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	h.HandleLinkRoutingInterfaces(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("expected invalid-interface message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleLinkRoutingInterfaces_BadBody_400(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/1/overlay/links",
		bytes.NewBufferString("{nope"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleLinkRoutingInterfaces(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected invalid-body message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleLinkRoutingInterfaces_NoProviders_400(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)
	// Empty routing_interface_ids -> parseProviderIDs returns an error -> 400.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/1/overlay/links",
		bytes.NewBufferString(`{"routing_interface_ids":[],"routing_strategy":"failover"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleLinkRoutingInterfaces(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "at least one routing interface required") {
		t.Errorf("expected provider-required message: %s", w.Body.String())
	}
}

// ===========================================================================
// overlay_routing_api.go :: HandleUnlinkRoutingInterface
// ===========================================================================

func TestWGPeer_HandleUnlinkRoutingInterface_InvalidInterfaceID_400(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/x/overlay/links/p", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "x", "provider_id": "p"})
	w := httptest.NewRecorder()
	h.HandleUnlinkRoutingInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("expected invalid-interface message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleUnlinkRoutingInterface_InvalidProviderID_400(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/1/overlay/links/not-a-uuid", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1", "provider_id": "not-a-uuid"})
	w := httptest.NewRecorder()
	h.HandleUnlinkRoutingInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid provider ID") {
		t.Errorf("expected invalid-provider message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleUnlinkRoutingInterface_Happy_200(t *testing.T) {
	h, mock := wgpeerNewOverlayHandlerMock(t)
	mock.ExpectExec(`DELETE FROM server_routing_links`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	const pid = "11111111-1111-1111-1111-111111111111"
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/1/overlay/links/"+pid, nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1", "provider_id": pid})
	w := httptest.NewRecorder()
	h.HandleUnlinkRoutingInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Routing interface unlinked") {
		t.Errorf("expected unlink message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleUnlinkRoutingInterface_DBError_500(t *testing.T) {
	h, mock := wgpeerNewOverlayHandlerMock(t)
	mock.ExpectExec(`DELETE FROM server_routing_links`).
		WillReturnError(errors.New("boom"))

	const pid = "11111111-1111-1111-1111-111111111111"
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/interfaces/1/overlay/links/"+pid, nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1", "provider_id": pid})
	w := httptest.NewRecorder()
	h.HandleUnlinkRoutingInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to unlink routing interface") {
		t.Errorf("expected unlink-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// overlay_routing_api.go :: HandleConfigureGeoRules (param/body branches)
// ===========================================================================

func TestWGPeer_HandleConfigureGeoRules_InvalidInterfaceID_400(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/x/overlay/geo-rules",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	h.HandleConfigureGeoRules(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("expected invalid-interface message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleConfigureGeoRules_BadBody_400(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/interfaces/1/overlay/geo-rules",
		bytes.NewBufferString("{broken"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleConfigureGeoRules(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected invalid-body message: %s", w.Body.String())
	}
}

// ===========================================================================
// overlay_routing_api.go :: HandleListGeoRules
// ===========================================================================

func TestWGPeer_HandleListGeoRules_InvalidInterfaceID_400(t *testing.T) {
	h, _ := wgpeerNewOverlayHandlerMock(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/x/overlay/geo-rules", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	h.HandleListGeoRules(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("expected invalid-interface message: %s", w.Body.String())
	}
}

func TestWGPeer_HandleListGeoRules_DBError_500(t *testing.T) {
	h, mock := wgpeerNewOverlayHandlerMock(t)
	mock.ExpectQuery(`peer_routing_rules`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/1/overlay/geo-rules", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleListGeoRules(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list geo-rules") {
		t.Errorf("expected geo-rules-failure message: %s", w.Body.String())
	}
}
