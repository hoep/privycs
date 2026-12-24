package main

// Coverage tests for ipsec_connections_api.go.
//
// Two groups:
//
//   1. Validation-branch tests (TestHandle*_BadID_400, original Phase F-210):
//      pure path/JSON validation, no DB.
//   2. Round-trip tests (TestIPSecConn_*): exercise the SQL read paths
//      (getIPSecConnections / getIPSecConnectionByID) and the early branches
//      of the create handler via httptest + sqlmock, asserting real column
//      mapping, the JSON envelope, 404 on ErrNoRows, and that no secret-shaped
//      field leaks in a connection response.
//
// Handlers that require a live agent WebSocket deploy (sendCommandWithTimeout
// past the agent-connected guard) are only covered up to their reachable
// pre-WS branches: HandleCreateIPSecConnection (400/404), and the bad-ID 400
// branches of Delete/Update/Initiate/Terminate. Their full happy paths
// (agent command + status DB write) are intentionally skipped here.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// ===========================================================================
// Original validation-branch tests (no DB)
// ===========================================================================

func TestHandleGetIPSecConnection_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteIPSecConnection_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateIPSecConnection_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleInitiateIPSecConnection_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleInitiateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleTerminateIPSecConnection_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleTerminateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ===========================================================================
// Round-trip helpers
// ===========================================================================

// newIPSecConnTestGateway builds a Gateway whose dbManager and connectionPool
// both point at the same mocked *sql.DB. The list handler reads via
// g.dbManager.GetDB(); the MTU-enrichment helper reads via
// g.connectionPool.GetDB() but early-returns while mtuFragHandler is nil, so no
// extra query is queued.
func newIPSecConnTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// ipsecConnColumns mirrors the exact column order scanned by
// getIPSecConnections / getIPSecConnectionByID (30 columns, JOIN included).
var ipsecConnColumns = []string{
	"id", "interface_id", "connection_name", "remote_id", "remote_address",
	"local_ts", "remote_ts", "peer_networks", "server_networks",
	"is_connected", "connected_since", "last_byte_delta_at",
	"bytes_in", "bytes_out", "packets_in", "packets_out",
	"ike_sa_state", "child_sa_state", "rekey_time", "user_id",
	"device_type",
	"created_at", "updated_at",
	"interface_name", "agent_id",
	"virtual_ip", "interface_role",
	"virtual_ip_ipv6", "remote_cert_id", "expires_at",
}

// ===========================================================================
// HandleGetIPSecConnections (list) -- full round-trip
// ===========================================================================

func TestIPSecConn_List_RoundTrip(t *testing.T) {
	g, mock := newIPSecConnTestGateway(t)
	now := time.Now().Truncate(time.Second)

	// COUNT query (no filters -> bare WHERE 1=1)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_connections c WHERE 1=1`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	// SELECT query with default LIMIT 100 OFFSET 0
	mock.ExpectQuery(`FROM ipsec_connections c\s+JOIN ipsec_interfaces i`).
		WithArgs(100, 0).
		WillReturnRows(sqlmock.NewRows(ipsecConnColumns).AddRow(
			7, 3, "phone-conn", "user@vpn.example", "203.0.113.9",
			"{10.0.0.0/24}", "{10.8.0.0/24}", "{192.168.5.0/24}", "{10.9.0.0/24}",
			true, now, now,
			int64(111), int64(222), int64(3), int64(4),
			"ESTABLISHED", "INSTALLED", now, "user-42",
			"mobile",
			now, now,
			"ipsec-srv0", "agent-aaa",
			"10.8.0.5", "overlay_clients",
			"fd00::5", 12, now,
		))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecConnections(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}

	var body struct {
		Connections []IPSecConnectionResponse `json:"connections"`
		Total       int                       `json:"total"`
		Limit       int                       `json:"limit"`
		Offset      int                       `json:"offset"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Total != 1 || body.Limit != 100 || body.Offset != 0 {
		t.Errorf("envelope wrong: total=%d limit=%d offset=%d", body.Total, body.Limit, body.Offset)
	}
	if len(body.Connections) != 1 {
		t.Fatalf("want 1 connection, got %d", len(body.Connections))
	}
	c := body.Connections[0]
	if c.ID != 7 || c.InterfaceID != 3 || c.ConnectionName != "phone-conn" {
		t.Errorf("scalars wrong: %+v", c)
	}
	if c.RemoteID == nil || *c.RemoteID != "user@vpn.example" {
		t.Errorf("remote_id not unwrapped: %+v", c.RemoteID)
	}
	if !c.IsConnected || c.BytesIn != 111 || c.BytesOut != 222 {
		t.Errorf("status/bytes wrong: connected=%v in=%d out=%d", c.IsConnected, c.BytesIn, c.BytesOut)
	}
	if c.VirtualIPv6 == nil || *c.VirtualIPv6 != "fd00::5" || c.RemoteCertID == nil || *c.RemoteCertID != 12 || c.ExpiresAt == nil {
		t.Errorf("ipv6/cert/expiry not returned: %+v", c)
	}
	if len(c.PeerNetworks) != 1 || c.PeerNetworks[0] != "192.168.5.0/24" {
		t.Errorf("peer_networks not unwrapped: %+v", c.PeerNetworks)
	}
	if c.InterfaceName != "ipsec-srv0" || c.InterfaceRole != "overlay_clients" {
		t.Errorf("joined interface fields wrong: name=%q role=%q", c.InterfaceName, c.InterfaceRole)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// Filtering by interface_id + is_connected must bind both as args in COUNT and
// SELECT, with LIMIT/OFFSET appended after.
func TestIPSecConn_List_WithFilters(t *testing.T) {
	g, mock := newIPSecConnTestGateway(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_connections c WHERE 1=1 AND c\.interface_id = \$1 AND c\.is_connected = \$2`).
		WithArgs(3, true).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery(`AND c\.interface_id = \$1 AND c\.is_connected = \$2.*LIMIT \$3 OFFSET \$4`).
		WithArgs(3, true, 5, 10).
		WillReturnRows(sqlmock.NewRows(ipsecConnColumns))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections?interface_id=3&is_connected=true&limit=5&offset=10", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecConnections(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Total  int `json:"total"`
		Limit  int `json:"limit"`
		Offset int `json:"offset"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Total != 0 || body.Limit != 5 || body.Offset != 10 {
		t.Errorf("envelope wrong: total=%d limit=%d offset=%d", body.Total, body.Limit, body.Offset)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestIPSecConn_List_DBError_500(t *testing.T) {
	g, mock := newIPSecConnTestGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_connections`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecConnections(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// HandleGetIPSecConnection (single) -- round-trip + 404
// ===========================================================================

func TestIPSecConn_Get_RoundTrip(t *testing.T) {
	g, mock := newIPSecConnTestGateway(t)
	now := time.Now().Truncate(time.Second)

	mock.ExpectQuery(`FROM ipsec_connections c\s+JOIN ipsec_interfaces i ON c\.interface_id = i\.id\s+WHERE c\.id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows(ipsecConnColumns).AddRow(
			7, 3, "phone-conn", "user@vpn.example", nil,
			"{10.0.0.0/24}", "{10.8.0.0/24}", "{}", "{}",
			false, nil, nil,
			int64(0), int64(0), int64(0), int64(0),
			nil, nil, nil, nil,
			"laptop",
			now, now,
			"ipsec-srv0", "agent-aaa",
			nil, "server",
			nil, nil, nil,
		))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecConnection(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var c IPSecConnectionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &c); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if c.ID != 7 || c.ConnectionName != "phone-conn" || c.DeviceType != "laptop" {
		t.Errorf("fields wrong: %+v", c)
	}

	// SECURITY: the connection entity carries no PSK/private-key field; assert
	// the serialized response leaks no secret-shaped keys.
	raw := strings.ToLower(w.Body.String())
	for _, k := range []string{"\"psk\"", "private_key", "\"secret\"", "ca_key"} {
		if strings.Contains(raw, k) {
			t.Errorf("SECURITY: response leaked secret-shaped key %q: %s", k, w.Body.String())
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestIPSecConn_Get_NotFound_404(t *testing.T) {
	g, mock := newIPSecConnTestGateway(t)
	mock.ExpectQuery(`FROM ipsec_connections c\s+JOIN ipsec_interfaces i ON c\.interface_id = i\.id\s+WHERE c\.id = \$1`).
		WithArgs(999).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/999", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "999"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecConnection(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleCreateIPSecConnection -- branches reachable without a live agent
// ===========================================================================

// Empty connection_name is rejected 400 by ValidateIPSecConnectionCreate before
// any agent command or DB write. The twin guard is bypassed via the engine-writer
// context so no twin/settings queries are needed.
func TestIPSecConn_Create_EmptyName_400_NoDBWrite(t *testing.T) {
	g, _ := newIPSecConnTestGateway(t)

	body := bytes.NewBufferString(`{"connection_name":""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/3/connections", body)
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "connection_name is required") {
		t.Errorf("want validation message, got %s", w.Body.String())
	}
}

func TestIPSecConn_Create_BadJSON_400(t *testing.T) {
	g, _ := newIPSecConnTestGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/3/connections",
		bytes.NewBufferString(`{not-json`))
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIPSecConn_Create_BadInterfaceID_400(t *testing.T) {
	g, _ := newIPSecConnTestGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/abc/connections", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// Valid name but parent interface missing -> 404 (still no agent WS needed).
func TestIPSecConn_Create_InterfaceNotFound_404(t *testing.T) {
	g, mock := newIPSecConnTestGateway(t)

	// getIPSecInterfaceByID returns ErrNoRows.
	mock.ExpectQuery(`FROM ipsec_interfaces`).
		WithArgs(3).
		WillReturnError(sql.ErrNoRows)

	body := bytes.NewBufferString(`{"connection_name":"valid-name"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/3/connections", body)
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecConnection(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// Pure helper coverage
// ===========================================================================

func TestConvertIPSecConnectionToResponse_Mapping(t *testing.T) {
	t.Parallel()
	rid := "user@vpn.example"
	conn := IPSecConnection{
		ID: 9, InterfaceID: 2, ConnectionName: "c9",
		RemoteID: &rid, IsConnected: true, BytesIn: 5, BytesOut: 6,
		DeviceType: "router", InterfaceName: "ipsec0", InterfaceRole: "overlay_clients",
	}
	r := convertIPSecConnectionToResponse(conn)
	if r.ID != 9 || r.ConnectionName != "c9" || r.DeviceType != "router" {
		t.Errorf("mapping wrong: %+v", r)
	}
	if r.RemoteID == nil || *r.RemoteID != rid {
		t.Errorf("remote_id not carried: %+v", r.RemoteID)
	}
	if !r.IsConnected || r.BytesIn != 5 || r.BytesOut != 6 {
		t.Errorf("status/bytes wrong: %+v", r)
	}
}

// TestResolveS2SConnectionOwner is a data-plane regression guard (Plan §3.1,
// s2s-ownership failure class): an unowned site-to-site IPSec connection must be
// assigned the 'system' user (which holds the site's network grants) so the
// network-access ACL does not treat it as unassigned/default-deny. Road-warrior
// and overlay connections, and connections with a real owner, must be untouched.
func TestResolveS2SConnectionOwner(t *testing.T) {
	sp := func(s string) *string { return &s }
	got := func(p *string) string {
		if p == nil {
			return "<nil>"
		}
		return *p
	}
	cases := []struct {
		name   string
		userID *string
		ifType string
		want   string
	}{
		{"s2s dashed + nil owner -> system", nil, "site-to-site", "system"},
		{"s2s underscore + nil owner -> system", nil, "site_to_site", "system"},
		{"s2s + empty owner -> system", sp(""), "site-to-site", "system"},
		{"s2s + real owner -> unchanged", sp("user-123"), "site-to-site", "user-123"},
		{"roadwarrior + nil -> unchanged (nil)", nil, "roadwarrior", "<nil>"},
		{"overlay_clients + nil -> unchanged (nil)", nil, "overlay_clients", "<nil>"},
		{"roadwarrior + real owner -> unchanged", sp("u1"), "roadwarrior", "u1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if g := got(resolveS2SConnectionOwner(tc.userID, tc.ifType)); g != tc.want {
				t.Errorf("resolveS2SConnectionOwner(%v, %q) = %q, want %q", tc.userID, tc.ifType, g, tc.want)
			}
		})
	}
}
