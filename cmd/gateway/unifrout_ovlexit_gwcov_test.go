package main

// Hermetic coverage tests for unified_routing_crossprotocol_api.go and
// overlay_exit_assignment_api.go. All DB-touching branches are driven with
// a sqlmock connection that has NO expectations set ("Strategy 1"): the
// handler's first DB call fails, exercising the query-construction and
// error-handling paths without fragile query-string matching. Happy paths
// use targeted sqlmock.NewRows expectations matching the scanned columns.

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

var errAssignmentUpdateFailedForTest = errors.New("update failed")

// newUnifRoutCovGateway builds a Gateway backed by a sqlmock DB connection.
func newUnifRoutCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
		agents: map[string]*AgentConnection{},
	}, mock
}

func setVars(r *http.Request, vars map[string]string) *http.Request {
	return mux.SetURLVars(r, vars)
}

// ============================================================================
// HandleCrossProtocolSelectExit
// ============================================================================

func TestHandleCrossProtocolSelectExit_InvalidProtocol(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/bogus/1/select", nil)
	r = setVars(r, map[string]string{"protocol": "bogus", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolSelectExit(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolSelectExit_InvalidClientID(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/wireguard/abc/select", nil)
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolSelectExit(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolSelectExit_ManualSelection_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{
		"exit_id":       5,
		"exit_protocol": "wireguard",
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/wireguard/1/select", bytes.NewReader(body))
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolSelectExit(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleCrossProtocolSelectExit_AutoSelect_ClientLookupFails404(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	// Empty body -> automatic selection branch; getAgentIDForClient will
	// fail against the empty sqlmock connection.
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/openvpn/1/select", nil)
	r = setVars(r, map[string]string{"protocol": "openvpn", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolSelectExit(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleCrossProtocolUpdatePolicy
// ============================================================================

func TestHandleCrossProtocolUpdatePolicy_InvalidProtocol(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPut, "/api/v1/unified-routing/clients/bogus/1/policy", nil)
	r = setVars(r, map[string]string{"protocol": "bogus", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolUpdatePolicy(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolUpdatePolicy_InvalidClientID(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPut, "/api/v1/unified-routing/clients/wireguard/abc/policy", nil)
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolUpdatePolicy(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolUpdatePolicy_BadJSON(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPut, "/api/v1/unified-routing/clients/wireguard/1/policy", bytes.NewReader([]byte("{bad")))
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolUpdatePolicy(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolUpdatePolicy_MissingPolicy(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/unified-routing/clients/wireguard/1/policy", bytes.NewReader(body))
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolUpdatePolicy(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolUpdatePolicy_WireGuard_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{"policy": "geo", "region": "eu", "interval_seconds": 60})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/unified-routing/clients/wireguard/1/policy", bytes.NewReader(body))
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolUpdatePolicy(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleCrossProtocolUpdatePolicy_OpenVPN_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{"policy": "manual"})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/unified-routing/clients/openvpn/2/policy", bytes.NewReader(body))
	r = setVars(r, map[string]string{"protocol": "openvpn", "id": "2"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolUpdatePolicy(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleCrossProtocolGetAssignment
// ============================================================================

func TestHandleCrossProtocolGetAssignment_InvalidProtocol(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/clients/bogus/1/assignment", nil)
	r = setVars(r, map[string]string{"protocol": "bogus", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolGetAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolGetAssignment_InvalidClientID(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/clients/wireguard/abc/assignment", nil)
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolGetAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolGetAssignment_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/clients/wireguard/1/assignment", nil)
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolGetAssignment(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleCrossProtocolApplyRouting
// ============================================================================

func TestHandleCrossProtocolApplyRouting_InvalidProtocol(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/bogus/1/apply", nil)
	r = setVars(r, map[string]string{"protocol": "bogus", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolApplyRouting(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolApplyRouting_InvalidClientID(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/wireguard/abc/apply", nil)
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolApplyRouting(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolApplyRouting_BadJSON(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/wireguard/1/apply", bytes.NewReader([]byte("{bad")))
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolApplyRouting(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolApplyRouting_MissingRequiredFields(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/wireguard/1/apply", bytes.NewReader(body))
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolApplyRouting(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolApplyRouting_ClientLookupFails404(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{
		"exit_id":       3,
		"exit_protocol": "openvpn",
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/clients/wireguard/1/apply", bytes.NewReader(body))
	r = setVars(r, map[string]string{"protocol": "wireguard", "id": "1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolApplyRouting(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleCrossProtocolStats / HandleCrossProtocolAgentStats
// ============================================================================

func TestHandleCrossProtocolStats_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/stats", nil)
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolStats(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleCrossProtocolAgentStats_MissingAgentID(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/stats/", nil)
	r = setVars(r, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolAgentStats(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolAgentStats_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/unified-routing/stats/agent-1", nil)
	r = setVars(r, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolAgentStats(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleCrossProtocolHealthCheck
// ============================================================================

func TestHandleCrossProtocolHealthCheck_Returns200(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/unified-routing/health-check", nil)
	w := httptest.NewRecorder()

	gw.HandleCrossProtocolHealthCheck(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["success"] != true {
		t.Errorf("expected success=true, got %v", resp["success"])
	}
}

// ============================================================================
// HandleGetExitAssignments
// ============================================================================

func TestHandleGetExitAssignments_MissingParams(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits", nil)
	w := httptest.NewRecorder()

	gw.HandleGetExitAssignments(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleGetExitAssignments_InvalidInterfaceID(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits?interface_id=abc&interface_vpn_type=wireguard", nil)
	w := httptest.NewRecorder()

	gw.HandleGetExitAssignments(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleGetExitAssignments_InvalidVPNType(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits?interface_id=1&interface_vpn_type=bogus", nil)
	w := httptest.NewRecorder()

	gw.HandleGetExitAssignments(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleGetExitAssignments_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits?interface_id=1&interface_vpn_type=ipsec", nil)
	w := httptest.NewRecorder()

	gw.HandleGetExitAssignments(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleGetExitAssignments_HappyPath(t *testing.T) {
	gw, mock := newUnifRoutCovGateway(t)

	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "interface_vpn_type", "exit_id", "exit_vpn_type",
		"priority", "weight", "enabled", "notes", "created_at", "updated_at",
		"interface_name", "agent_id", "exit_name", "country_code", "endpoint",
		"health_status", "latency_ms",
	}).AddRow(
		1, 1, "wireguard", "5", "wireguard",
		100, 100, true, "note", time.Now(), time.Now(),
		"wg0", "agent-1", "exit-name", "US", "1.2.3.4:51820",
		"healthy", 20,
	)
	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits?interface_id=1&interface_vpn_type=wireguard", nil)
	w := httptest.NewRecorder()

	gw.HandleGetExitAssignments(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["total"] != float64(1) {
		t.Errorf("expected total=1, got %v", resp["total"])
	}
}

// ============================================================================
// HandleCreateExitAssignment
// ============================================================================

func TestHandleCreateExitAssignment_BadJSON(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewReader([]byte("{bad")))
	w := httptest.NewRecorder()

	gw.HandleCreateExitAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCreateExitAssignment_MissingRequiredFields(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewReader(body))
	w := httptest.NewRecorder()

	gw.HandleCreateExitAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCreateExitAssignment_InvalidInterfaceVPNType(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{
		"interface_id":       1,
		"interface_vpn_type": "bogus",
		"exit_id":            "5",
		"exit_vpn_type":      "wireguard",
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewReader(body))
	w := httptest.NewRecorder()

	gw.HandleCreateExitAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCreateExitAssignment_InvalidExitVPNType(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{
		"interface_id":       1,
		"interface_vpn_type": "wireguard",
		"exit_id":            "5",
		"exit_vpn_type":      "bogus",
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewReader(body))
	w := httptest.NewRecorder()

	gw.HandleCreateExitAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleCreateExitAssignment_InterfaceNotFound(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{
		"interface_id":       1,
		"interface_vpn_type": "wireguard",
		"exit_id":            "5",
		"exit_vpn_type":      "wireguard",
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewReader(body))
	w := httptest.NewRecorder()

	gw.HandleCreateExitAssignment(w, r)

	// WGOverlayInterfaceExists fails against the empty sqlmock connection.
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleCreateExitAssignment_OpenVPNInterfaceNotFound(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{
		"interface_id":       2,
		"interface_vpn_type": "openvpn",
		"exit_id":            "5",
		"exit_vpn_type":      "openvpn",
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewReader(body))
	w := httptest.NewRecorder()

	gw.HandleCreateExitAssignment(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleUpdateExitAssignment
// ============================================================================

func TestHandleUpdateExitAssignment_InvalidID(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPut, "/api/v1/overlay/interface-exits/abc", nil)
	r = setVars(r, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()

	gw.HandleUpdateExitAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleUpdateExitAssignment_BadJSON(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodPut, "/api/v1/overlay/interface-exits/1", bytes.NewReader([]byte("{bad")))
	r = setVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	gw.HandleUpdateExitAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleUpdateExitAssignment_ExistsCheckFails404(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	body, _ := json.Marshal(map[string]interface{}{"priority": 50})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/overlay/interface-exits/1", bytes.NewReader(body))
	r = setVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	gw.HandleUpdateExitAssignment(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleUpdateExitAssignment_NoUpdatesProvided(t *testing.T) {
	gw, mock := newUnifRoutCovGateway(t)

	mock.ExpectQuery("SELECT EXISTS").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	body, _ := json.Marshal(map[string]interface{}{})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/overlay/interface-exits/1", bytes.NewReader(body))
	r = setVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	gw.HandleUpdateExitAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleUpdateExitAssignment_UpdateDBErrorReturns500(t *testing.T) {
	gw, mock := newUnifRoutCovGateway(t)

	mock.ExpectQuery("SELECT EXISTS").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec("UPDATE overlay_provider_interface_exits").
		WillReturnError(errAssignmentUpdateFailedForTest)

	body, _ := json.Marshal(map[string]interface{}{"priority": 50})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/overlay/interface-exits/1", bytes.NewReader(body))
	r = setVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	gw.HandleUpdateExitAssignment(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleDeleteExitAssignment
// ============================================================================

func TestHandleDeleteExitAssignment_InvalidID(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/interface-exits/abc", nil)
	r = setVars(r, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()

	gw.HandleDeleteExitAssignment(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteExitAssignment_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/interface-exits/1", nil)
	r = setVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	gw.HandleDeleteExitAssignment(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleDeleteExitAssignment_NotFound(t *testing.T) {
	gw, mock := newUnifRoutCovGateway(t)

	mock.ExpectExec("DELETE FROM overlay_provider_interface_exits").
		WillReturnResult(sqlmock.NewResult(0, 0))

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/interface-exits/99", nil)
	r = setVars(r, map[string]string{"id": "99"})
	w := httptest.NewRecorder()

	gw.HandleDeleteExitAssignment(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestHandleDeleteExitAssignment_HappyPath(t *testing.T) {
	gw, mock := newUnifRoutCovGateway(t)

	mock.ExpectExec("DELETE FROM overlay_provider_interface_exits").
		WillReturnResult(sqlmock.NewResult(0, 1))

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/interface-exits/1", nil)
	r = setVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	gw.HandleDeleteExitAssignment(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleGetInterfacesForExit
// ============================================================================

func TestHandleGetInterfacesForExit_MissingParams(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/exit-interfaces", nil)
	w := httptest.NewRecorder()

	gw.HandleGetInterfacesForExit(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleGetInterfacesForExit_InvalidVPNType(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/exit-interfaces?exit_id=5&exit_vpn_type=bogus", nil)
	w := httptest.NewRecorder()

	gw.HandleGetInterfacesForExit(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestHandleGetInterfacesForExit_DBErrorReturns500(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/exit-interfaces?exit_id=5&exit_vpn_type=wireguard", nil)
	w := httptest.NewRecorder()

	gw.HandleGetInterfacesForExit(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleGetAvailableExits
// ============================================================================

func TestHandleGetAvailableExits_DefaultAll_ErrorsSwallowedReturns200(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	// Both the WG and OpenVPN queries fail against the empty sqlmock
	// connection; both errors are logged/swallowed by the handler, which
	// always returns 200 with whatever it collected (empty list here).
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/available-exits", nil)
	w := httptest.NewRecorder()

	gw.HandleGetAvailableExits(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["total"] != float64(0) {
		t.Errorf("expected total=0, got %v", resp["total"])
	}
}

func TestHandleGetAvailableExits_WireGuardOnly(t *testing.T) {
	gw, _ := newUnifRoutCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/available-exits?vpn_type=wireguard&agent_id=agent-1", nil)
	w := httptest.NewRecorder()

	gw.HandleGetAvailableExits(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}
}
