package main

// Coverage tests for previously-untested handlers and DB helpers in
// ipsec_interfaces_api.go (WS5 monolith grind).
//
// Everything is driven through httptest + sqlmock; no real database or network
// is touched and no live agent WebSocket is required. Each target is exercised
// on a reachable path: list/get/status happy paths plus the easy error branches
// (400 bad id, 404 not-found, 500 DB error) and the small DB-helper round-trips.
//
// Helpers are prefixed ipifCov to avoid colliding with the shared
// newHandlerCovGateway / covWithClaims helpers in
// handler_coverage_ipsec_openvpn_test.go.

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ipifCovFixedTime is a stable value for the NOT NULL created_at/updated_at
// timestamp columns the interface Scan() targets (time.Time, not pointers).
var ipifCovFixedTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// ipifCovInterfaceColumns mirrors the 60-column SELECT list shared by
// getIPSecInterfaces (list) and GetInterfaceRowByID (single). Order is
// significant: it must match the Scan() call sites verbatim.
var ipifCovInterfaceColumns = []string{
	"id", "agent_id", "interface_name", "interface_type", "interface_role", "interface_mode",
	"listen_port", "local_id", "remote_id", "local_addrs", "remote_addrs",
	"virtual_ip_pool", "virtual_ip_pool_ipv6", "push_dns", "push_routes",
	"ike_version", "ike_proposals", "ike_lifetime", "rekey_time", "dpd_delay", "dpd_timeout",
	"fragmentation", "mobike", "encap", "send_cert_request", "send_cert",
	"esp_proposals", "esp_lifetime", "local_ts", "remote_ts", "start_action", "close_action",
	"dpd_action", "mode", "replay_window", "compress",
	"auth_method", "local_auth_method", "remote_auth_method", "local_cert_id", "remote_cert_id",
	"ca_id", "psk_encrypted", "local_key_encrypted", "eap_identity", "eap_method",
	"eap_enabled",
	"status", "autostart", "pq_safe",
	"ppk_id", "ppk_secret_encrypted", "created_at", "updated_at",
	"overlay_provider_interface_id", "overlay_provider_vpn_type", "overlay_routing_policy",
	"ca_name", "connection_count", "connected_count",
}

// ipifCovInterfaceRow builds one driver row for the 60-column interface SELECT.
// NULL-able pointer/array columns are left nil; the small set of NOT NULL
// columns the handler relies on (id, agent_id, name, type, role, port, status)
// get concrete values so the response body is meaningful.
func ipifCovInterfaceRow(id int, agentID, name string) []interface{} {
	r := make([]interface{}, len(ipifCovInterfaceColumns))
	for i := range r {
		r[i] = nil
	}
	r[0] = int64(id)         // id
	r[1] = agentID           // agent_id
	r[2] = name              // interface_name
	r[3] = "roadwarrior"     // interface_type
	r[4] = "server"          // interface_role
	r[5] = "ikev2"           // interface_mode
	r[6] = int64(500)        // listen_port
	r[9] = "{}"              // local_addrs (pq.Array)
	r[10] = "{}"             // remote_addrs (pq.Array)
	r[13] = "{}"             // push_dns
	r[14] = "{}"             // push_routes
	r[15] = int64(2)         // ike_version
	r[16] = "{}"             // ike_proposals
	r[26] = "{}"             // esp_proposals
	r[28] = "{}"             // local_ts
	r[29] = "{}"             // remote_ts
	r[36] = "pubkey"         // auth_method
	r[46] = false            // eap_enabled
	r[47] = "active"         // status
	r[48] = false            // autostart
	r[49] = false            // pq_safe
	r[52] = ipifCovFixedTime // created_at (time.Time, NOT NULL)
	r[53] = ipifCovFixedTime // updated_at (time.Time, NOT NULL)
	// last three columns: ca_name, connection_count, connected_count
	r[len(r)-3] = ""       // ca_name
	r[len(r)-2] = int64(0) // connection_count
	r[len(r)-1] = int64(0) // connected_count
	return r
}

// ipifCovAddInterfaceRow appends a fully-populated 60-column interface row.
func ipifCovAddInterfaceRow(rows *sqlmock.Rows, id int, agentID, name string) *sqlmock.Rows {
	vals := ipifCovInterfaceRow(id, agentID, name)
	dv := make([]driver.Value, len(vals))
	for i, v := range vals {
		dv[i] = v
	}
	return rows.AddRow(dv...)
}

// ipifCovGateway builds a Gateway with a mocked DB (no agents connected).
func ipifCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	g, mock := newHandlerCovGateway(t)
	return g, mock
}

// ===========================================================================
// HandleGetIPSecInterfaces -- list happy path + DB error
// ===========================================================================

func TestIpifCovHandleGetIPSecInterfaces_RoundTrip_200(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 7, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Interfaces []map[string]interface{} `json:"interfaces"`
		Total      int                      `json:"total"`
		Limit      int                      `json:"limit"`
		Offset     int                      `json:"offset"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Total != 1 || len(body.Interfaces) != 1 {
		t.Errorf("want total=1 len=1, got total=%d len=%d", body.Total, len(body.Interfaces))
	}
	if body.Limit != 100 || body.Offset != 0 {
		t.Errorf("want default limit=100 offset=0, got limit=%d offset=%d", body.Limit, body.Offset)
	}
}

func TestIpifCovHandleGetIPSecInterfaces_WithFilters_200(t *testing.T) {
	g, mock := ipifCovGateway(t)
	// Filters add WHERE clauses + bound args; count then main query.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WillReturnRows(sqlmock.NewRows(ipifCovInterfaceColumns))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/interfaces?agent_id=agent-1&status=active&type=roadwarrior&role=server&limit=25&offset=5", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Limit  int `json:"limit"`
		Offset int `json:"offset"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Limit != 25 || body.Offset != 5 {
		t.Errorf("want limit=25 offset=5, got limit=%d offset=%d", body.Limit, body.Offset)
	}
}

func TestIpifCovHandleGetIPSecInterfaces_DBError_500(t *testing.T) {
	g, mock := ipifCovGateway(t)
	// The count query fails first.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetIPSecInterface -- bad id, not found, DB error, happy path
// ===========================================================================

func TestIpifCovHandleGetIPSecInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "notanint"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestIpifCovHandleGetIPSecInterface_NotFound_404(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/3", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIpifCovHandleGetIPSecInterface_DBError_500(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/3", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIpifCovHandleGetIPSecInterface_RoundTrip_200(t *testing.T) {
	g, mock := ipifCovGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 3, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnRows(rows)
	// HandleGetIPSecInterface then loads connections for the interface.
	mock.ExpectQuery(`ipsec_connections`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/3", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["interface_name"] != "ipsec0" {
		t.Errorf("want interface_name=ipsec0, got %v", body["interface_name"])
	}
}

// ===========================================================================
// HandleGetIPSecInterfaceStatus -- bad id, not found, agent-offline cached 200
// ===========================================================================

func TestIpifCovHandleGetIPSecInterfaceStatus_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "xyz"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterfaceStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestIpifCovHandleGetIPSecInterfaceStatus_NotFound_404(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(8).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/8/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "8"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterfaceStatus(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// With no agent connected the handler returns the DB-cached status (200,
// agent_online=false, cached=true) instead of contacting the agent.
func TestIpifCovHandleGetIPSecInterfaceStatus_AgentOffline_CachedStatus(t *testing.T) {
	g, mock := ipifCovGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 8, "agent-offline", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(8).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/8/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "8"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecInterfaceStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		AgentOnline bool   `json:"agent_online"`
		Cached      bool   `json:"cached"`
		Status      string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.AgentOnline || !body.Cached {
		t.Errorf("want agent_online=false cached=true, got online=%v cached=%v", body.AgentOnline, body.Cached)
	}
	if body.Status != "active" {
		t.Errorf("want cached status=active, got %q", body.Status)
	}
}

// ===========================================================================
// HandleSetIPSecAutostart -- bad id, bad json, not found, happy path
// ===========================================================================

func TestIpifCovHandleSetIPSecAutostart_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	g.HandleSetIPSecAutostart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestIpifCovHandleSetIPSecAutostart_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/interfaces/3/autostart",
		httpBody(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleSetIPSecAutostart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpifCovHandleSetIPSecAutostart_NotFound_404(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/interfaces/3/autostart",
		httpBody(`{"enabled":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleSetIPSecAutostart(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIpifCovHandleSetIPSecAutostart_RoundTrip_200(t *testing.T) {
	g, mock := ipifCovGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 3, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnRows(rows)
	mock.ExpectExec(`UPDATE ipsec_interfaces SET autostart`).
		WithArgs(3, true).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// logIPSecControlEvent inserts a control-event audit row (best-effort).
	mock.ExpectExec(`.*`).WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/interfaces/3/autostart",
		httpBody(`{"enabled":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleSetIPSecAutostart(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Success   bool `json:"success"`
		Autostart bool `json:"autostart"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.Success || !body.Autostart {
		t.Errorf("want success=true autostart=true, got %+v", body)
	}
}

func TestIpifCovHandleSetIPSecAutostart_UpdateError_500(t *testing.T) {
	g, mock := ipifCovGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 3, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnRows(rows)
	mock.ExpectExec(`UPDATE ipsec_interfaces SET autostart`).
		WithArgs(3, true).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/interfaces/3/autostart",
		httpBody(`{"enabled":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleSetIPSecAutostart(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// Control handlers -- agent-not-connected (503) branch
//
// Start/Stop/Restart all load the interface then return 503 when the agent is
// not connected. With no agent registered this branch is reachable without a
// live WebSocket.
// ===========================================================================

func TestIpifCovHandleStartIPSecInterface_AgentNotConnected_503(t *testing.T) {
	g, mock := ipifCovGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 4, "agent-offline", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(4).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/4/start", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "4"})
	w := httptest.NewRecorder()
	g.HandleStartIPSecInterface(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIpifCovHandleStopIPSecInterface_AgentNotConnected_503(t *testing.T) {
	g, mock := ipifCovGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 4, "agent-offline", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(4).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/4/stop", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "4"})
	w := httptest.NewRecorder()
	g.HandleStopIPSecInterface(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIpifCovHandleStartIPSecInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	w := httptest.NewRecorder()
	g.HandleStartIPSecInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ===========================================================================
// DB helpers -- direct unit coverage
// ===========================================================================

func TestIpifCovDeleteIPSecInterface_RoundTrip(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectExec(`DELETE FROM ipsec_connections WHERE interface_id = \$1`).
		WithArgs(11).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(`DELETE FROM ipsec_interfaces WHERE id = \$1`).
		WithArgs(11).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := g.deleteIPSecInterface(context.Background(), 11); err != nil {
		t.Fatalf("deleteIPSecInterface: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestIpifCovUpdateIPSecInterfaceStatus_RoundTrip(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectExec(`UPDATE ipsec_interfaces SET status`).
		WithArgs(11, "active").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := g.updateIPSecInterfaceStatus(context.Background(), 11, "active"); err != nil {
		t.Fatalf("updateIPSecInterfaceStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestIpifCovUpdateIPSecInterfaceAutostart_RoundTrip(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectExec(`UPDATE ipsec_interfaces SET autostart`).
		WithArgs(11, true).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := g.updateIPSecInterfaceAutostart(context.Background(), 11, true); err != nil {
		t.Fatalf("updateIPSecInterfaceAutostart: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestIpifCovGetIPSecInterfaceByName_Found(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectQuery(`SELECT id FROM ipsec_interfaces WHERE agent_id = \$1 AND interface_name = \$2`).
		WithArgs("agent-1", "ipsec0").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 5, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(5).
		WillReturnRows(rows)

	iface, err := g.getIPSecInterfaceByName(context.Background(), "agent-1", "ipsec0")
	if err != nil {
		t.Fatalf("getIPSecInterfaceByName: %v", err)
	}
	if iface == nil || iface.InterfaceName != "ipsec0" {
		t.Errorf("want interface ipsec0, got %+v", iface)
	}
}

func TestIpifCovGetIPSecInterfaceByName_NotFound(t *testing.T) {
	g, mock := ipifCovGateway(t)
	mock.ExpectQuery(`SELECT id FROM ipsec_interfaces WHERE agent_id = \$1 AND interface_name = \$2`).
		WithArgs("agent-1", "missing").
		WillReturnError(sql.ErrNoRows)

	iface, err := g.getIPSecInterfaceByName(context.Background(), "agent-1", "missing")
	if err == nil {
		t.Fatalf("want error for missing interface, got nil (iface=%+v)", iface)
	}
}

// ===========================================================================
// convertIPSecInterfaceToResponse -- pure mapping
// ===========================================================================

func TestIpifCovConvertIPSecInterfaceToResponse_Mapping(t *testing.T) {
	t.Parallel()
	iface := IPSecInterface{
		IPSecInterfaceIdentity: IPSecInterfaceIdentity{
			ID:            42,
			AgentID:       "agent-x",
			InterfaceName: "ipsec7",
			InterfaceType: "roadwarrior",
			InterfaceRole: "server",
		},
		IPSecInterfaceNetwork: IPSecInterfaceNetwork{ListenPort: 500},
		IPSecInterfaceAuth:    IPSecInterfaceAuth{AuthMethod: "pubkey"},
		IPSecInterfaceStatus:  IPSecInterfaceStatus{Status: "active"},
	}
	resp := convertIPSecInterfaceToResponse(iface)
	if resp.ID != 42 || resp.AgentID != "agent-x" || resp.InterfaceName != "ipsec7" {
		t.Errorf("identity fields not mapped: %+v", resp)
	}
	if resp.ListenPort != 500 || resp.AuthMethod != "pubkey" || resp.Status != "active" {
		t.Errorf("config fields not mapped: %+v", resp)
	}
}

// httpBody wraps a JSON string in a request body reader.
func httpBody(s string) *strings.Reader { return strings.NewReader(s) }
