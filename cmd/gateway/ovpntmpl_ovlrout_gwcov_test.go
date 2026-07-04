package main

// Hermetic coverage tests for openvpn_client_templates_api.go and
// overlay_client_routing_api.go handler branches not already exercised by
// openvpn_client_templates_api_validation_test.go, handler_coverage_ipsec_openvpn_test.go,
// overlay_client_routing_api_test.go, overlay_client_routing_api_validation_test.go and
// overlay_client_routing_api_coverage_test.go.
//
// Uses sqlmock with NO query expectations set so the first DB call inside the
// use case / routing manager errors out deterministically (Strategy 1),
// covering not-found / DB-error branches without fragile query-string matching.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// newOvTmplRoutTestGateway builds a Gateway backed by sqlmock with no
// expectations configured.
func newOvTmplRoutTestGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}
}

// ---------------------------------------------------------------------
// openvpn_client_templates_api.go
// ---------------------------------------------------------------------

func TestGwCovHandleGetOpenVPNClientTemplate_NotFound_404(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGwCovHandleCreateOpenVPNClientTemplate_ValidBody_DBError_400(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	body := `{"template_name":"tmpl","interface_id":1,"tunnel_type":"full"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	// Inject a user id into the context to exercise the CreatedBy assignment path.
	req = req.WithContext(context.WithValue(req.Context(), ctxKeyUserID, "user-1"))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClientTemplate(w, req)
	// No DB expectations set -> use case's INSERT errors -> handler maps it to 400.
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGwCovHandleUpdateOpenVPNClientTemplate_InvalidTunnelType_400(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	body := `{"tunnel_type":"weird"}`
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGwCovHandleUpdateOpenVPNClientTemplate_ValidBody_DBError_400(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGwCovHandleDeleteOpenVPNClientTemplate_InvalidID_400(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestGwCovHandleDeleteOpenVPNClientTemplate_NotFound_404(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGwCovHandleGenerateCCDFromTemplate_InvalidID_400(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGenerateCCDFromTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestGwCovHandleGenerateCCDFromTemplate_NotFound_404(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGenerateCCDFromTemplate(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// overlay_client_routing_api.go
// ---------------------------------------------------------------------

func TestGwCovHandleSelectExit_ClientNotFoundInAnyProtocol_400(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	// No sqlmock expectations set -> WireGuard/OpenVPN/IPSec existence checks
	// all error out -> clientProtocol stays empty -> 400.
	body := `{"client_peer_id":1,"provider_interface_id":2,"policy":"lowest_latency"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleSelectExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("wireguard_peers")) {
		t.Errorf("expected protocol-not-found message, got %s", w.Body.String())
	}
}

func TestGwCovHandleGetPeerExit_NotAssigned_200(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	// No expectations -> selectManualExit errors -> handler reports "assigned: false".
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleGetPeerExit(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte(`"assigned":false`)) {
		t.Errorf("expected assigned:false in body, got %s", w.Body.String())
	}
}

func TestGwCovHandleSetRoundRobin_DefaultsAndDBError_500(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	// region and interval_seconds omitted -> defaults applied; no sqlmock
	// expectations -> UpsertRoundRobinRoutingRule errors -> 500.
	body := `{"server_interface_id":3}`
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleSetRoundRobin(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestGwCovRegisterOverlayClientRoutingRoutes_Registers(t *testing.T) {
	g := newOvTmplRoutTestGateway(t)
	router := mux.NewRouter()
	// Should not panic and should register at least one route.
	g.RegisterOverlayClientRoutingRoutes(router)
	matched := false
	err := router.Walk(func(route *mux.Route, r *mux.Router, ancestors []*mux.Route) error {
		matched = true
		return nil
	})
	if err != nil {
		t.Fatalf("router.Walk: %v", err)
	}
	if !matched {
		t.Errorf("expected at least one route registered")
	}
}
