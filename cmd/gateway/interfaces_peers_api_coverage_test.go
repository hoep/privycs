package main

// Coverage tests for previously-untested helpers and HTTP handlers in
// interfaces_peers_api.go.
//
// All tests drive code via httptest + sqlmock; no real database, network,
// agent dispatch, key encryption, or process execution is touched. The two
// HTTP handlers are exercised on their reachable status branches that do not
// require a live agent WebSocket; the pure helper functions are exercised
// directly.
//
// Distinct test/helper prefix `ipCov` (interfaces-peers coverage) to avoid
// collisions with existing helpers (newSQLMockDBManager, covWithClaims, etc.).

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ipCovGateway builds a Gateway whose dbManager/connectionPool resolve to the
// same mocked *sql.DB and returns the mock so tests can register expectations.
func ipCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}
	return g, mock
}

// ipCovValidKey returns a syntactically-valid 44-char base64 WireGuard key
// (32 non-zero bytes) that passes validateWireGuardKey.
func ipCovValidKey() string {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i + 1)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

// ---------------------------------------------------------------------------
// validateWireGuardKey
// ---------------------------------------------------------------------------

func TestIpCovValidateWireGuardKey(t *testing.T) {
	valid := ipCovValidKey()

	if err := validateWireGuardKey("", "public_key", false); err != nil {
		t.Fatalf("optional empty key should pass: %v", err)
	}
	if err := validateWireGuardKey("", "public_key", true); err == nil {
		t.Fatalf("required empty key should fail")
	}
	if err := validateWireGuardKey("INSERT_YOUR_KEY", "public_key", true); err == nil {
		t.Fatalf("placeholder key should fail")
	}
	if err := validateWireGuardKey("tooshort", "public_key", true); err == nil {
		t.Fatalf("wrong-length key should fail")
	}
	// 44 chars but not valid base64 (contains illegal chars).
	if err := validateWireGuardKey(strings.Repeat("!", 44), "public_key", true); err == nil {
		t.Fatalf("non-base64 key should fail")
	}
	// 44-char base64 that decodes to all zeros must be rejected.
	zeros := base64.StdEncoding.EncodeToString(make([]byte, 32))
	if err := validateWireGuardKey(zeros, "public_key", true); err == nil {
		t.Fatalf("all-zeros key should fail")
	}
	// valid key that happens to contain a placeholder word
	if err := validateWireGuardKey("XXXtodoYOURAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", "public_key", true); err != nil {
		t.Errorf("valid key refused: %v", err)
	}
	if err := validateWireGuardKey(valid, "public_key", true); err != nil {
		t.Fatalf("valid key should pass: %v", err)
	}
}

// ---------------------------------------------------------------------------
// validateAddPeerRequest
// ---------------------------------------------------------------------------

func TestIpCovValidateAddPeerRequest(t *testing.T) {
	g := &Gateway{}
	valid := ipCovValidKey()

	// Regular client peer missing wg_interface_ip -> error.
	if err := g.validateAddPeerRequest(&AddPeerRequest{PublicKey: valid}, false); err == nil {
		t.Fatalf("missing wg_interface_ip should fail")
	}
	// Regular client peer with bad tunnel_type -> error.
	err := g.validateAddPeerRequest(&AddPeerRequest{
		PublicKey:     valid,
		WgInterfaceIP: "10.0.0.2",
		TunnelType:    "weird",
	}, false)
	if err == nil {
		t.Fatalf("invalid tunnel_type should fail")
	}
	// Valid split tunnel with networks -> ok.
	err = g.validateAddPeerRequest(&AddPeerRequest{
		PublicKey:      valid,
		WgInterfaceIP:  "10.0.0.2",
		TunnelType:     "split",
		ServerNetworks: "10.0.0.0/24",
	}, false)
	if err != nil {
		t.Fatalf("valid split tunnel should pass: %v", err)
	}
	// VPN provider peer requires an endpoint.
	if err := g.validateAddPeerRequest(&AddPeerRequest{PublicKey: valid}, true); err == nil {
		t.Fatalf("provider peer without endpoint should fail")
	}
	// VPN provider peer endpoint without port -> error.
	if err := g.validateAddPeerRequest(&AddPeerRequest{PublicKey: valid, Endpoint: "vpn.example.com"}, true); err == nil {
		t.Fatalf("provider endpoint without port should fail")
	}
	// VPN provider peer with valid endpoint -> ok.
	if err := g.validateAddPeerRequest(&AddPeerRequest{PublicKey: valid, Endpoint: "vpn.example.com:51820"}, true); err != nil {
		t.Fatalf("valid provider peer should pass: %v", err)
	}
}

// ---------------------------------------------------------------------------
// buildAllowedIPs
// ---------------------------------------------------------------------------

func TestIpCovBuildAllowedIPs(t *testing.T) {
	g := &Gateway{}

	if got := g.buildAllowedIPs(&AddPeerRequest{}); len(got) != 0 {
		t.Fatalf("empty request should yield no allowed IPs, got %v", got)
	}
	got := g.buildAllowedIPs(&AddPeerRequest{
		WgInterfaceIP:   "10.0.0.2/32",
		WgInterfaceIPv6: "fd00::2/128",
	})
	if len(got) != 2 || got[0] != "10.0.0.2/32" || got[1] != "fd00::2/128" {
		t.Fatalf("unexpected allowed IPs: %v", got)
	}
}

// ---------------------------------------------------------------------------
// findNextFreeIPv4 / findNextFreeIPv6
// ---------------------------------------------------------------------------

func TestIpCovFindNextFreeIPv4(t *testing.T) {
	if got := findNextFreeIPv4("", map[string]bool{}); got != "" {
		t.Fatalf("empty interface IP should yield empty, got %q", got)
	}
	if got := findNextFreeIPv4("garbage", map[string]bool{}); got != "" {
		t.Fatalf("malformed interface IP should yield empty, got %q", got)
	}
	if got := findNextFreeIPv4("10.100.110.254/24", map[string]bool{}); got != "10.100.110.2/32" {
		t.Fatalf("expected first free .2, got %q", got)
	}
	used := map[string]bool{"10.100.110.2": true, "10.100.110.3": true}
	if got := findNextFreeIPv4("10.100.110.254/24", used); got != "10.100.110.4/32" {
		t.Fatalf("expected next free .4, got %q", got)
	}
}

func TestIpCovFindNextFreeIPv6(t *testing.T) {
	if got := findNextFreeIPv6("", map[string]bool{}); got != "" {
		t.Fatalf("empty interface IPv6 should yield empty, got %q", got)
	}
	if got := findNextFreeIPv6("fd42:42:42::1/64", map[string]bool{}); got != "fd42:42:42::2/128" {
		t.Fatalf("expected first free ::2, got %q", got)
	}
	used := map[string]bool{"fd42:42:42::2": true}
	if got := findNextFreeIPv6("fd42:42:42::1/64", used); got != "fd42:42:42::3/128" {
		t.Fatalf("expected next free ::3, got %q", got)
	}
}

// ---------------------------------------------------------------------------
// HandleAddPeerToInterface -- early reachable branches (no agent/DB role query)
// ---------------------------------------------------------------------------

func TestIpCovHandleAddPeerUnauthenticated(t *testing.T) {
	g, _ := ipCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/interfaces/5/peers", strings.NewReader(`{}`))
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	w := httptest.NewRecorder()

	g.HandleAddPeerToInterface(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestIpCovHandleAddPeerInvalidInterfaceID(t *testing.T) {
	g, _ := ipCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/interfaces/abc/peers", strings.NewReader(`{}`))
	r = mux.SetURLVars(r, map[string]string{"id": "abc"})
	r = covWithClaims(r)
	w := httptest.NewRecorder()

	g.HandleAddPeerToInterface(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestIpCovHandleAddPeerInvalidBody(t *testing.T) {
	g, _ := ipCovGateway(t)
	r := httptest.NewRequest(http.MethodPost, "/api/interfaces/5/peers", strings.NewReader(`{not json`))
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	r = covWithClaims(r)
	w := httptest.NewRecorder()

	g.HandleAddPeerToInterface(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleGetNextFreeIP -- all four reachable status branches
// ---------------------------------------------------------------------------

func TestIpCovHandleGetNextFreeIPInvalidID(t *testing.T) {
	g, _ := ipCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/abc/next-free-ip", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()

	g.HandleGetNextFreeIP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestIpCovHandleGetNextFreeIPInterfaceNotFound(t *testing.T) {
	g, mock := ipCovGateway(t)
	// GetInterfaceAddress query returns no rows -> 404.
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(5).
		WillReturnError(sqlmock.ErrCancelled)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/5/next-free-ip", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	w := httptest.NewRecorder()

	g.HandleGetNextFreeIP(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestIpCovHandleGetNextFreeIPListError(t *testing.T) {
	g, mock := ipCovGateway(t)
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).AddRow("10.100.110.254/24,fd42:42:42::1/64"))
	// ListPeerAllowedIPsByInterfaceRows query errors -> 500.
	mock.ExpectQuery("SELECT allowed_ips FROM wireguard_peers").
		WithArgs(7).
		WillReturnError(sqlmock.ErrCancelled)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/7/next-free-ip", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "7"})
	w := httptest.NewRecorder()

	g.HandleGetNextFreeIP(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestIpCovHandleGetNextFreeIPSuccess(t *testing.T) {
	g, mock := ipCovGateway(t)
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).AddRow("10.100.110.254/24,fd42:42:42::1/64"))
	// One peer already uses .2, so the handler should pick .3 next.
	mock.ExpectQuery("SELECT allowed_ips FROM wireguard_peers").
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"allowed_ips"}).AddRow("10.100.110.2/32, fd42:42:42::2/128"))
	mock.ExpectQuery(`FROM agent_port_forwards`).
		WillReturnRows(sqlmock.NewRows([]string{"host"}))

	r := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/9/next-free-ip", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "9"})
	w := httptest.NewRecorder()

	g.HandleGetNextFreeIP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "10.100.110.3/32") {
		t.Fatalf("expected next free IPv4 .3 in body, got %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "fd42:42:42::3/128") {
		t.Fatalf("expected next free IPv6 ::3 in body, got %s", w.Body.String())
	}
}
