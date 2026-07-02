package main

// Coverage for cmd/gateway/shield_provider_link_api.go.
//
// Targets the pure helpers (validateCreateShieldLinkRequest, normalizeSubnet,
// pqStringArray.Scan) plus the HTTP handlers' validation / error / early-return
// branches and a couple of sqlmock-driven happy paths. Async activation is
// deliberately NOT exercised (those spawn goroutines that call SendCommandAndWait
// on an unwired gateway); we stick to the synchronous, deterministic branches.
//
// All top-level identifiers are prefixed UcShieldLink to guarantee no collision
// when merged with sibling test files in package main.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// UcShieldLinkGateway builds a Gateway whose dbManager.GetDB() returns the
// supplied sqlmock-backed *sql.DB, mirroring gwWithMockDB used elsewhere.
func UcShieldLinkGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	gw := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}
	return gw, mock
}

// ============================================================================
// validateCreateShieldLinkRequest -- pure validation branches
// ============================================================================

func TestUcShieldLinkValidateRequest(t *testing.T) {
	t.Parallel()

	valid := CreateShieldLinkRequest{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "wireguard",
		ProviderType:        "openvpn",
		ProviderID:          2,
	}
	if err := validateCreateShieldLinkRequest(&valid); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}

	cases := []struct {
		name string
		req  CreateShieldLinkRequest
	}{
		{"missing shield id", CreateShieldLinkRequest{ShieldInterfaceType: "wireguard", ProviderType: "openvpn", ProviderID: 2}},
		{"bad shield type", CreateShieldLinkRequest{ShieldInterfaceID: 1, ShieldInterfaceType: "bogus", ProviderType: "openvpn", ProviderID: 2}},
		{"bad provider type", CreateShieldLinkRequest{ShieldInterfaceID: 1, ShieldInterfaceType: "wireguard", ProviderType: "bogus", ProviderID: 2}},
		{"missing provider id", CreateShieldLinkRequest{ShieldInterfaceID: 1, ShieldInterfaceType: "wireguard", ProviderType: "openvpn"}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := validateCreateShieldLinkRequest(&tc.req); err == nil {
				t.Errorf("%s: expected validation error, got nil", tc.name)
			}
		})
	}
}

// ============================================================================
// normalizeSubnet -- pure formatting branches
// ============================================================================

func TestUcShieldLinkNormalizeSubnet(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"10.100.113.1/24", "10.100.113.0/24"},         // >=24 zeroes last octet
		{"10.100.113.7/25", "10.100.113.0/25"},         // /25 also >=24 -> zeroed
		{"10.100.113.5/16", "10.100.113.5/16"},         // <24 returned unchanged
		{"no-slash", "no-slash"},                       // not a CIDR -> unchanged
		{"10.0.0.1/notanumber", "10.0.0.1/notanumber"}, // bad mask -> unchanged
		{"1.2.3/24", "1.2.3/24"},                       // not 4 octets -> unchanged
	}
	for _, c := range cases {
		if got := normalizeSubnet(c.in); got != c.want {
			t.Errorf("normalizeSubnet(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// ============================================================================
// pqStringArray.Scan -- postgres TEXT[] parsing
// ============================================================================

func TestUcShieldLinkPqStringArrayScan(t *testing.T) {
	t.Parallel()

	var a pqStringArray
	if err := a.Scan(nil); err != nil || a != nil {
		t.Errorf("nil src: err=%v val=%v", err, a)
	}
	if err := a.Scan([]byte("{}")); err != nil || a != nil {
		t.Errorf("empty braces: err=%v val=%v", err, a)
	}
	if err := a.Scan([]byte("{10.0.0.0/24,192.168.0.0/24}")); err != nil {
		t.Fatalf("two-element: %v", err)
	}
	if len(a) != 2 || a[0] != "10.0.0.0/24" || a[1] != "192.168.0.0/24" {
		t.Errorf("parsed = %v", a)
	}
	if err := a.Scan(12345); err == nil {
		t.Error("non-byte src should error")
	}
}

// ============================================================================
// HandleCreateShieldProviderLink
// ============================================================================

func TestUcShieldLinkCreateInvalidJSON(t *testing.T) {
	t.Parallel()
	gw := &Gateway{} // decode fails before any DB access
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links", strings.NewReader("{not-json"))
	w := httptest.NewRecorder()
	gw.HandleCreateShieldProviderLink(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestUcShieldLinkCreateValidationError(t *testing.T) {
	t.Parallel()
	gw := &Gateway{} // fails validation before any DB access
	body, _ := json.Marshal(CreateShieldLinkRequest{ShieldInterfaceType: "wireguard", ProviderType: "openvpn", ProviderID: 2})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links", bytes.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleCreateShieldProviderLink(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestUcShieldLinkCreateShieldNotFound(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").WillReturnError(sql.ErrNoRows)

	body, _ := json.Marshal(CreateShieldLinkRequest{
		ShieldInterfaceID: 1, ShieldInterfaceType: "wireguard",
		ProviderType: "wireguard", ProviderID: 2,
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links", bytes.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleCreateShieldProviderLink(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d want 404", w.Code)
	}
}

func TestUcShieldLinkCreateProviderNotFound(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM wireguard_interfaces").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address"}).
			AddRow(1, "wgshield0", "agent-a", "10.100.113.1/24"))
	mock.ExpectQuery("FROM v_overlay_providers").WillReturnError(sql.ErrNoRows)

	body, _ := json.Marshal(CreateShieldLinkRequest{
		ShieldInterfaceID: 1, ShieldInterfaceType: "wireguard",
		ProviderType: "wireguard", ProviderID: 2,
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links", bytes.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleCreateShieldProviderLink(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d want 404", w.Code)
	}
}

func TestUcShieldLinkCreateHappy(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)

	mock.ExpectQuery("FROM wireguard_interfaces").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address"}).
			AddRow(1, "wgshield0", "agent-a", "10.100.113.1/24"))
	mock.ExpectQuery("FROM v_overlay_providers").
		WillReturnRows(sqlmock.NewRows([]string{
			"provider_type", "provider_id", "provider_name", "namespace",
			"veth_host", "veth_ns", "veth_host_ip", "veth_ns_ip",
			"tunnel_device", "agent_id", "is_active", "interface_id",
		}).AddRow("wireguard", 2, "prov-nl", "ns_nl", "vh", "vn", "10.200.0.1", "10.200.0.2", "wg-nl", "agent-b", true, 9))
	mock.ExpectQuery("get_next_routing_table_number").
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(6001))
	mock.ExpectQuery("INSERT INTO overlay_shield_provider_links").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	body, _ := json.Marshal(CreateShieldLinkRequest{
		ShieldInterfaceID: 1, ShieldInterfaceType: "wireguard",
		ProviderType: "wireguard", ProviderID: 2, AutoActivate: false,
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links", bytes.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleCreateShieldProviderLink(w, r)
	if w.Code != http.StatusCreated {
		t.Errorf("status = %d want 201; body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleListShieldProviderLinks
// ============================================================================

func TestUcShieldLinkListDBError(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM overlay_shield_provider_links").WillReturnError(sql.ErrConnDone)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/shield-links", nil)
	w := httptest.NewRecorder()
	gw.HandleListShieldProviderLinks(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

func TestUcShieldLinkListHappy(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)

	cols := []string{
		"id", "shield_interface_id", "shield_interface_type", "shield_interface_name",
		"shield_client_subnet", "shield_agent_id", "provider_type", "provider_agent_id",
		"provider_wg_peer_id", "provider_ovpn_exit_id", "provider_namespace",
		"provider_tunnel_device", "link_status", "routing_rules_count", "nat_rules_count",
		"last_error", "created_at", "activated_at",
	}
	rows := sqlmock.NewRows(cols).
		AddRow(1, 10, "wireguard", "wgshield0", "10.100.113.0/24", "agent-a", "wireguard", "agent-b",
			int64(7), nil, "ns_nl", "wg-nl", "active", 3, 1, "boom", time.Now(), time.Now()).
		AddRow(2, 11, "openvpn", "ovpnshield0", "10.100.114.0/24", "agent-c", "openvpn", "agent-d",
			nil, int64(5), "ns_de", "tun-de", "pending", 0, 0, nil, time.Now(), nil)
	mock.ExpectQuery("FROM overlay_shield_provider_links").WillReturnRows(rows)

	// Include query params so the filter branches (status/type/agent_id) build.
	r := httptest.NewRequest(http.MethodGet,
		"/api/v1/overlay/shield-links?shield_interface_id=10&shield_type=wireguard&provider_type=wireguard&status=active&agent_id=agent-a", nil)
	w := httptest.NewRecorder()
	gw.HandleListShieldProviderLinks(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d want 200; body=%s", w.Code, w.Body.String())
	}
	var got struct {
		Links []ShieldLinkResponse `json:"links"`
		Count int                  `json:"count"`
	}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 2 || len(got.Links) != 2 {
		t.Fatalf("count=%d links=%d", got.Count, len(got.Links))
	}
	if got.Links[0].ProviderID != 7 || got.Links[1].ProviderID != 5 {
		t.Errorf("provider id mapping: %+v", got.Links)
	}
	if got.Links[0].LastError == nil || *got.Links[0].LastError != "boom" {
		t.Errorf("last_error not surfaced: %+v", got.Links[0])
	}
}

// ============================================================================
// HandleListAvailableProviders
// ============================================================================

func TestUcShieldLinkAvailableProvidersDBError(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM v_overlay_providers").WillReturnError(sql.ErrConnDone)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/available-providers", nil)
	w := httptest.NewRecorder()
	gw.HandleListAvailableProviders(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

func TestUcShieldLinkAvailableProvidersHappy(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)

	cols := []string{
		"provider_type", "provider_id", "provider_name", "namespace",
		"tunnel_device", "agent_id", "country_code", "city", "latency_ms",
		"health_status", "is_active",
	}
	rows := sqlmock.NewRows(cols).
		AddRow("wireguard", 7, "prov-nl", "ns_nl", "wg-nl", "agent-b", "NL", "Amsterdam", int64(23), "healthy", true).
		AddRow("openvpn", 5, "prov-de", "ns_de", "tun-de", "agent-d", nil, nil, nil, nil, false)
	mock.ExpectQuery("FROM v_overlay_providers").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/available-providers?type=all&agent_id=agent-b", nil)
	w := httptest.NewRecorder()
	gw.HandleListAvailableProviders(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d want 200; body=%s", w.Code, w.Body.String())
	}
	var got struct {
		Providers []ProviderInfoResponse `json:"providers"`
		Count     int                    `json:"count"`
	}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 2 {
		t.Fatalf("count=%d", got.Count)
	}
	if got.Providers[0].CountryCode == nil || *got.Providers[0].CountryCode != "NL" {
		t.Errorf("country_code not surfaced: %+v", got.Providers[0])
	}
	if got.Providers[1].CountryCode != nil {
		t.Errorf("null country_code should stay nil: %+v", got.Providers[1])
	}
}

// ============================================================================
// HandleActivateShieldProviderLink
// ============================================================================

func TestUcShieldLinkActivateInvalidID(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/abc/activate", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	gw.HandleActivateShieldProviderLink(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestUcShieldLinkActivateNotFound(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM overlay_shield_provider_links WHERE id").WillReturnError(sql.ErrNoRows)

	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/9/activate", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	gw.HandleActivateShieldProviderLink(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d want 404", w.Code)
	}
}

// UcShieldLinkLinkRow builds a full GetLinkByIDRow result with the given status.
func UcShieldLinkLinkRow(status string) *sqlmock.Rows {
	cols := []string{
		"id", "shield_interface_id", "shield_interface_type", "shield_interface_name",
		"shield_agent_id", "shield_client_subnet",
		"provider_type", "provider_agent_id", "provider_namespace",
		"provider_veth_host", "provider_veth_ns", "provider_veth_host_ip", "provider_veth_ns_ip",
		"provider_tunnel_device", "routing_table_base", "routing_priority", "link_status",
	}
	return sqlmock.NewRows(cols).AddRow(
		5, 10, "wireguard", "wgshield0",
		"agent-a", "10.100.113.0/24",
		"wireguard", "agent-b", "ns_nl",
		"vh", "vn", "10.200.0.1", "10.200.0.2",
		"wg-nl", 6001, 100, status,
	)
}

// Already-active links return 200 early with no status mutation and no goroutine.
func TestUcShieldLinkActivateAlreadyActive(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM overlay_shield_provider_links WHERE id").
		WillReturnRows(UcShieldLinkLinkRow("active"))

	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/5/activate", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	gw.HandleActivateShieldProviderLink(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d want 200; body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already active") {
		t.Errorf("body missing already-active message: %s", w.Body.String())
	}
}

// ============================================================================
// HandleDeactivateShieldProviderLink
// ============================================================================

func TestUcShieldLinkDeactivateInvalidID(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/xyz/deactivate", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "xyz"})
	w := httptest.NewRecorder()
	gw.HandleDeactivateShieldProviderLink(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestUcShieldLinkDeactivateNotFound(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM overlay_shield_provider_links WHERE id").WillReturnError(sql.ErrNoRows)

	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/9/deactivate", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	gw.HandleDeactivateShieldProviderLink(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d want 404", w.Code)
	}
}

// pending status short-circuits to 200 (already inactive), no goroutine.
func TestUcShieldLinkDeactivateAlreadyInactive(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM overlay_shield_provider_links WHERE id").
		WillReturnRows(UcShieldLinkLinkRow("pending"))

	r := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/5/deactivate", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	gw.HandleDeactivateShieldProviderLink(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d want 200; body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already inactive") {
		t.Errorf("body missing already-inactive message: %s", w.Body.String())
	}
}

// ============================================================================
// HandleDeleteShieldProviderLink
// ============================================================================

func TestUcShieldLinkDeleteInvalidID(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	r := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/shield-links/bad", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	gw.HandleDeleteShieldProviderLink(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestUcShieldLinkDeleteNotFound(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM overlay_shield_provider_links WHERE id").WillReturnError(sql.ErrNoRows)

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/shield-links/9", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	gw.HandleDeleteShieldProviderLink(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d want 404", w.Code)
	}
}

// Non-active link deletes without a synchronous deactivate (no goroutine, no
// SendCommandAndWait). DELETE then returns 200.
func TestUcShieldLinkDeleteHappy(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM overlay_shield_provider_links WHERE id").
		WillReturnRows(UcShieldLinkLinkRow("inactive"))
	mock.ExpectExec("DELETE FROM overlay_shield_provider_links").
		WillReturnResult(sqlmock.NewResult(0, 1))

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/shield-links/5", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	gw.HandleDeleteShieldProviderLink(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d want 200; body=%s", w.Code, w.Body.String())
	}
}

func TestUcShieldLinkDeleteDBError(t *testing.T) {
	t.Parallel()
	gw, mock := UcShieldLinkGateway(t)
	mock.ExpectQuery("FROM overlay_shield_provider_links WHERE id").
		WillReturnRows(UcShieldLinkLinkRow("inactive"))
	mock.ExpectExec("DELETE FROM overlay_shield_provider_links").
		WillReturnError(sql.ErrConnDone)

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/shield-links/5", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	gw.HandleDeleteShieldProviderLink(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}
