package main

// Unit-test coverage for previously-untested helpers and self-contained HTTP
// handlers in site_to_site_wizard_api.go (and the pure config renderer/parser in
// site_to_site_external_config.go that the wizard depends on). All targets below
// were at 0% statement coverage.
//
// Two flavours of test live here:
//
//   - PURE functions (no DB / no network): validateTunnelAddresses,
//     isExternalEndpoint, peerHostFromTransit, peerLabel, s2sPeerName,
//     sanitizeInterfaceName, buildIdempotentRoutingLines, generateExternalWGConfig,
//     wgPublicFromPrivate, generateWGKeyPair, splitConfigCSV, parseExternalWGConfig.
//
//   - HTTP handlers driven via httptest + sqlmock (no real DB / network):
//     handleListLinks, handleGetLink, handleSuggestSubnet, handleDownloadExternalConfig.
//
// Helper and test names are uniquely prefixed (s2sCov / TestS2SCov_) so they do
// not collide with the existing handler_coverage_*_test.go helpers
// (newSQLMockDBManager, covWithClaims, newHandlerCovGateway).

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/netutil"
)

// s2sCovNewGatewayMock builds a Gateway whose dbManager / connectionPool both
// resolve to the same mocked *sql.DB.
func s2sCovNewGatewayMock(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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

// s2sCovNewHandler returns a wizard handler backed by a mocked Gateway.
func s2sCovNewHandler(t *testing.T) (*SiteToSiteWizardHandler, sqlmock.Sqlmock) {
	t.Helper()
	g, mock := s2sCovNewGatewayMock(t)
	return NewSiteToSiteWizardHandler(g), mock
}

// ===========================================================================
// validateTunnelAddresses
// ===========================================================================

func TestS2SCov_ValidateTunnelAddresses_OK(t *testing.T) {
	net, err := netutil.ValidateTunnelAddresses("10.100.50.254/24", "10.100.50.1/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if net != "10.100.50.0/24" {
		t.Errorf("want shared network 10.100.50.0/24, got %q", net)
	}
}

func TestS2SCov_ValidateTunnelAddresses_Errors(t *testing.T) {
	cases := []struct {
		name, a, b, wantSub string
	}{
		{"bad A", "not-a-cidr", "10.0.0.1/24", "invalid site A tunnel address"},
		{"bad B", "10.0.0.1/24", "garbage", "invalid site B tunnel address"},
		{"family mismatch", "10.0.0.1/24", "fd00::1/64", "same IP family"},
		{"prefix mismatch", "10.0.0.1/24", "10.0.0.2/25", "prefix lengths differ"},
		{"different network", "10.0.0.1/24", "10.0.1.2/24", "not in the same network"},
		{"same IP", "10.0.0.1/24", "10.0.0.1/24", "they must differ"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			net, err := netutil.ValidateTunnelAddresses(c.a, c.b)
			if err == nil {
				t.Fatalf("expected error, got net=%q", net)
			}
			if !strings.Contains(err.Error(), c.wantSub) {
				t.Errorf("error %q missing %q", err.Error(), c.wantSub)
			}
		})
	}
}

// ===========================================================================
// isExternalEndpoint
// ===========================================================================

func TestS2SCov_IsExternalEndpoint(t *testing.T) {
	if !isExternalEndpoint(extProfileStandard) {
		t.Error("standard must be external")
	}
	if !isExternalEndpoint(extProfileFritzbox) {
		t.Error("fritzbox must be external")
	}
	if isExternalEndpoint("agent") {
		t.Error("agent must not be external")
	}
	if isExternalEndpoint("") {
		t.Error("empty must not be external")
	}
}

// ===========================================================================
// peerHostFromTransit
// ===========================================================================

func TestS2SCov_PeerHostFromTransit(t *testing.T) {
	// /30: agent at .1, the only other usable host is .2 (network .0 + broadcast .3 skipped).
	got, err := netutil.PeerHostFromTransit("10.255.0.1/30")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10.255.0.2/32" {
		t.Errorf("/30 want 10.255.0.2/32, got %q", got)
	}

	// /31 (RFC 3021): both addresses usable; agent at .0 -> peer is .1.
	got, err = netutil.PeerHostFromTransit("10.255.0.0/31")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10.255.0.1/32" {
		t.Errorf("/31 want 10.255.0.1/32, got %q", got)
	}
}

func TestS2SCov_PeerHostFromTransit_Invalid(t *testing.T) {
	if _, err := netutil.PeerHostFromTransit("not-a-cidr"); err == nil {
		t.Error("expected error for invalid CIDR")
	}
}

func TestS2SCov_PeerHostFromTransit_NoPeerAvailable(t *testing.T) {
	// /32: only the agent's own address exists -> no peer host available.
	if _, err := netutil.PeerHostFromTransit("10.255.0.1/32"); err == nil {
		t.Error("expected error when no peer host is available in a /32")
	}
}

// ===========================================================================
// peerLabel
// ===========================================================================

func TestS2SCov_PeerLabel(t *testing.T) {
	if got := peerLabel(mixedSide{external: true, letter: "b"}); got != "ext-b" {
		t.Errorf("external want ext-b, got %q", got)
	}
	if got := peerLabel(mixedSide{external: false, agentID: "agent-x"}); got != "agent-x" {
		t.Errorf("agent want agent-x, got %q", got)
	}
}

// ===========================================================================
// s2sPeerName
// ===========================================================================

func TestS2SCov_S2SPeerName(t *testing.T) {
	cases := []struct{ link, remote, want string }{
		{"DC1-DC2", "agent-privycs-nbg", "DC1-DC2 → nbg"},
		{"DC1-DC2", "agent-hel", "DC1-DC2 → hel"},
		{"OnlyLink", "", "OnlyLink"},
		{"", "agent-privycs-nbg", "S2S → nbg"},
		{"", "", "Site-to-Site Peer"},
	}
	for _, c := range cases {
		if got := netutil.S2SPeerName(c.link, c.remote); got != c.want {
			t.Errorf("netutil.S2SPeerName(%q,%q) = %q, want %q", c.link, c.remote, got, c.want)
		}
	}
}

// ===========================================================================
// sanitizeInterfaceName
// ===========================================================================

func TestS2SCov_SanitizeInterfaceName(t *testing.T) {
	// Disallowed characters become underscores; "wg_" prefix added.
	if got := sanitizeInterfaceName("FSN - NBG"); got != "wg_FSN___NBG" {
		t.Errorf("got %q", got)
	}
	// Truncated to 12 chars of payload (15 total incl. "wg_").
	got := sanitizeInterfaceName("abcdefghijklmnopqrstuvwxyz")
	if got != "wg_abcdefghijkl" {
		t.Errorf("truncation: got %q", got)
	}
	if len(got) != 15 {
		t.Errorf("Linux iface max length: got len %d (%q)", len(got), got)
	}
}

// ===========================================================================
// buildIdempotentRoutingLines
// ===========================================================================

func TestS2SCov_BuildIdempotentRoutingLines_WithRoutes(t *testing.T) {
	peer := "[Peer]\nPublicKey = K\nAllowedIPs = 10.0.0.2/32, 192.168.5.0/24\n"
	out := buildIdempotentRoutingLines(peer, []string{"10.255.0.1/30"}, 1234)
	if !strings.HasPrefix(out, "Table = off\n") {
		t.Fatalf("expected Table = off prefix, got:\n%s", out)
	}
	if !strings.Contains(out, "PostUp = ip route replace 192.168.5.0/24 dev %i metric 1234") {
		t.Errorf("missing PostUp replace with metric: %s", out)
	}
	if !strings.Contains(out, "PostDown = ip route del 192.168.5.0/24 dev %i metric 1234") {
		t.Errorf("missing PostDown del: %s", out)
	}
}

func TestS2SCov_BuildIdempotentRoutingLines_SkipsOwnAndDefault(t *testing.T) {
	// Own address subnet and 0.0.0.0/0 are skipped -> no routable lines -> "".
	peer := "[Peer]\nAllowedIPs = 10.99.0.0/24, 0.0.0.0/0\n"
	out := buildIdempotentRoutingLines(peer, []string{"10.99.0.1/24"}, 0)
	if out != "" {
		t.Errorf("expected empty output when only own/default routes, got:\n%s", out)
	}
}

func TestS2SCov_BuildIdempotentRoutingLines_IPv6(t *testing.T) {
	peer := "[Peer]\nAllowedIPs = fd00:dead::/64\n"
	out := buildIdempotentRoutingLines(peer, nil, 0)
	if !strings.Contains(out, "ip -6 route replace fd00:dead::/64 dev %i") {
		t.Errorf("expected ip -6 route for IPv6 AllowedIPs, got:\n%s", out)
	}
}

// ===========================================================================
// generateExternalWGConfig (pure renderer)
// ===========================================================================

func TestS2SCov_GenerateExternalWGConfig_DialOut(t *testing.T) {
	out := generateExternalWGConfig(externalConfigParams{
		profile:             extProfileStandard,
		devicePrivateKey:    "PRIV",
		deviceAddress:       "10.100.50.253/24",
		serverPublicKey:     "SRVPUB",
		serverEndpoint:      "vpn.example.net:51820",
		allowedIPs:          []string{"10.100.50.254/32", "192.168.1.0/24"},
		persistentKeepalive: 25,
	})
	for _, want := range []string{
		"[Interface]",
		"PrivateKey = PRIV",
		"Address = 10.100.50.253/24",
		"[Peer]",
		"PublicKey = SRVPUB",
		"AllowedIPs = 10.100.50.254/32, 192.168.1.0/24",
		"Endpoint = vpn.example.net:51820",
		"PersistentKeepalive = 25",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered config missing %q:\n%s", want, out)
		}
	}
	// Dial-out side renders no ListenPort.
	if strings.Contains(out, "ListenPort") {
		t.Errorf("dial-out config must not include ListenPort:\n%s", out)
	}
}

func TestS2SCov_GenerateExternalWGConfig_Listening(t *testing.T) {
	out := generateExternalWGConfig(externalConfigParams{
		devicePrivateKey: "PRIV",
		deviceAddress:    "192.168.178.1/24",
		deviceListenPort: 51820,
		serverPublicKey:  "SRVPUB",
		presharedKey:     "PSK",
		allowedIPs:       []string{"10.100.50.254/32"},
	})
	if !strings.Contains(out, "ListenPort = 51820") {
		t.Errorf("listening device must include ListenPort:\n%s", out)
	}
	if !strings.Contains(out, "PresharedKey = PSK") {
		t.Errorf("must render PresharedKey when set:\n%s", out)
	}
	// No keepalive / no endpoint on the listening side.
	if strings.Contains(out, "PersistentKeepalive") || strings.Contains(out, "Endpoint =") {
		t.Errorf("listening device must not include Endpoint/keepalive:\n%s", out)
	}
}

// ===========================================================================
// wgPublicFromPrivate + generateWGKeyPair (round-trip)
// ===========================================================================

func TestS2SCov_WGKeyPairRoundTrip(t *testing.T) {
	priv, pub, err := generateWGKeyPair()
	if err != nil {
		t.Fatalf("generateWGKeyPair: %v", err)
	}
	if priv == "" || pub == "" {
		t.Fatal("empty keys returned")
	}
	derived, err := wgPublicFromPrivate(priv)
	if err != nil {
		t.Fatalf("wgPublicFromPrivate: %v", err)
	}
	if derived != pub {
		t.Errorf("derived public key %q != generated %q", derived, pub)
	}
}

func TestS2SCov_WGPublicFromPrivate_Invalid(t *testing.T) {
	if _, err := wgPublicFromPrivate("@@@not-base64@@@"); err == nil {
		t.Error("expected base64 error")
	}
	// Valid base64 but wrong length.
	if _, err := wgPublicFromPrivate("YWJj"); err == nil {
		t.Error("expected length error for short key")
	}
}

// ===========================================================================
// splitConfigCSV + parseExternalWGConfig (pure parser)
// ===========================================================================

func TestS2SCov_SplitConfigCSV(t *testing.T) {
	got := splitConfigCSV(" a , ,b,  , c ")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("idx %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestS2SCov_ParseExternalWGConfig_OK(t *testing.T) {
	raw := "" +
		"[Interface]\n" +
		"PrivateKey = abc\n" +
		"Address = 10.100.50.253/24\n" +
		"# a comment\n" +
		"[Peer]\n" +
		"PublicKey = PUBKEY  # inline\n" +
		"PresharedKey = PSK\n" +
		"Endpoint = host.example.net:51820\n" +
		"AllowedIPs = 10.100.50.254/32, 192.168.1.0/24\n" +
		"PersistentKeepalive = 25\n"
	cfg, err := parseExternalWGConfig(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.peerPublicKey != "PUBKEY" {
		t.Errorf("public key: got %q", cfg.peerPublicKey)
	}
	if cfg.peerPresharedKey != "PSK" {
		t.Errorf("psk: got %q", cfg.peerPresharedKey)
	}
	if cfg.peerEndpoint != "host.example.net:51820" {
		t.Errorf("endpoint: got %q", cfg.peerEndpoint)
	}
	if len(cfg.interfaceAddress) != 1 || cfg.interfaceAddress[0] != "10.100.50.253/24" {
		t.Errorf("iface address: got %v", cfg.interfaceAddress)
	}
	if len(cfg.peerAllowedIPs) != 2 {
		t.Errorf("allowed ips: got %v", cfg.peerAllowedIPs)
	}
	if cfg.persistentKeepalive != 25 {
		t.Errorf("keepalive: got %d", cfg.persistentKeepalive)
	}
}

func TestS2SCov_ParseExternalWGConfig_NoPeerKey(t *testing.T) {
	if _, err := parseExternalWGConfig("[Interface]\nAddress = 10.0.0.1/24\n"); err == nil {
		t.Error("expected error when no [Peer] PublicKey present")
	}
}

// ===========================================================================
// handleSuggestSubnet (httptest + sqlmock)
// ===========================================================================

func TestS2SCov_HandleSuggestSubnet_QueryError_FallbackDefault(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/suggest-subnet", nil)
	w := httptest.NewRecorder()
	h.handleSuggestSubnet(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"subnet":"10.100.50.0/24"`) {
		t.Errorf("expected default subnet fallback: %s", w.Body.String())
	}
}

func TestS2SCov_HandleSuggestSubnet_NextFree(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	// 10.100.50.0/24 is used -> next free is 10.100.51.0/24.
	rows := sqlmock.NewRows([]string{"address"}).
		AddRow("10.100.50.254/24").
		AddRow("10.200.1.1/24") // ignored: not in 10.100.x range
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/suggest-subnet", nil)
	w := httptest.NewRecorder()
	h.handleSuggestSubnet(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"subnet":"10.100.51.0/24"`) {
		t.Errorf("expected next free subnet 10.100.51.0/24: %s", w.Body.String())
	}
}

// ===========================================================================
// handleListLinks (httptest + sqlmock)
// ===========================================================================

func TestS2SCov_HandleListLinks_QueryError_500(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	mock.ExpectQuery(`FROM site_to_site_links`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links", nil)
	w := httptest.NewRecorder()
	h.handleListLinks(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to query links") {
		t.Errorf("expected query-failure message: %s", w.Body.String())
	}
}

func TestS2SCov_HandleListLinks_OneRow_200(t *testing.T) {
	h, mock := s2sCovNewHandler(t)

	linkCols := []string{
		"id", "link_name", "site_a_agent_id", "site_a_subnet", "site_a_lan_networks",
		"site_b_agent_id", "site_b_subnet", "site_b_lan_networks",
		"status", "error_message", "created_at",
		"site_a_hostname", "site_b_hostname", "transit_subnet", "server_side",
		"site_a_interface_id", "site_b_interface_id",
	}
	mock.ExpectQuery(`FROM site_to_site_links`).WillReturnRows(
		sqlmock.NewRows(linkCols).AddRow(
			"link-1", "DC1-DC2", "agent-a", "10.100.50.254/24", "192.168.1.0/24",
			"agent-b", "10.100.50.1/24", "192.168.2.0/24",
			"connected", "", "2026-06-01T00:00:00Z",
			"host-a", "host-b", "10.255.0.0/30", "a", 11, 12,
		),
	)
	// The live-stats query is best-effort; an error leaves stats empty but the
	// handler still returns 200 with the link. Both ends' interface ids are
	// returned so the console can pair them.
	mock.ExpectQuery(`FROM site_to_site_links l`).WillReturnError(errors.New("no stats"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links", nil)
	w := httptest.NewRecorder()
	h.handleListLinks(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, want := range []string{
		`"success":true`,
		`"link_name":"DC1-DC2"`,
		`"site_a_agent_id":"agent-a"`,
		`"site_a_hostname":"host-a"`,
		`"transit_subnet":"10.255.0.0/30"`,
		`"server_side":"a"`,
		`"site_a_interface_id":11`,
		`"site_b_interface_id":12`,
		`"gateway_hostname"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("list body missing %q:\n%s", want, body)
		}
	}
}

// ===========================================================================
// handleGetLink (httptest + sqlmock)
// ===========================================================================

func TestS2SCov_HandleGetLink_NotFound_404(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	mock.ExpectQuery(`FROM site_to_site_links`).
		WithArgs("missing").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links/missing", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "missing"})
	w := httptest.NewRecorder()
	h.handleGetLink(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Link not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}

func TestS2SCov_HandleGetLink_DBError_500(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	mock.ExpectQuery(`FROM site_to_site_links`).
		WithArgs("x").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "x"})
	w := httptest.NewRecorder()
	h.handleGetLink(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to get link") {
		t.Errorf("expected get-failure message: %s", w.Body.String())
	}
}

func TestS2SCov_HandleGetLink_OK_200(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	cols := []string{
		"link_name", "site_a_agent_id", "site_a_subnet", "site_a_interface_id",
		"site_b_agent_id", "site_b_subnet", "site_b_interface_id",
		"status", "error_message", "created_at", "transit_subnet",
	}
	mock.ExpectQuery(`FROM site_to_site_links`).
		WithArgs("link-1").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			"DC1-DC2", "agent-a", "10.100.50.254/24", int64(11),
			"agent-b", "10.100.50.1/24", int64(22),
			"connected", "", "2026-06-01T00:00:00Z", "10.255.0.0/30",
		))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links/link-1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "link-1"})
	w := httptest.NewRecorder()
	h.handleGetLink(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, want := range []string{
		`"id":"link-1"`,
		`"link_name":"DC1-DC2"`,
		`"site_a_interface_id":11`,
		`"site_b_interface_id":22`,
		`"transit_subnet":"10.255.0.0/30"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("get body missing %q:\n%s", want, body)
		}
	}
}

// ===========================================================================
// handleDownloadExternalConfig (httptest + sqlmock)
// ===========================================================================

func TestS2SCov_HandleDownloadExternalConfig_BadSide_400(t *testing.T) {
	h, _ := s2sCovNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links/l/config/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "l", "side": "x"})
	w := httptest.NewRecorder()
	h.handleDownloadExternalConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "side must be 'a' or 'b'") {
		t.Errorf("expected bad-side message: %s", w.Body.String())
	}
}

func TestS2SCov_HandleDownloadExternalConfig_NotFound_404(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	mock.ExpectQuery(`FROM site_to_site_links`).
		WithArgs("l").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links/l/config/a", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "l", "side": "a"})
	w := httptest.NewRecorder()
	h.handleDownloadExternalConfig(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "link side not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}

func TestS2SCov_HandleDownloadExternalConfig_NotExternal_400(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	// endpoint_type "agent" -> isExternalEndpoint false -> 400.
	mock.ExpectQuery(`FROM site_to_site_links`).
		WithArgs("l").
		WillReturnRows(sqlmock.NewRows([]string{"site_a_endpoint_type", "site_a_private_key_encrypted"}).
			AddRow("agent", ""))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links/l/config/a", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "l", "side": "a"})
	w := httptest.NewRecorder()
	h.handleDownloadExternalConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "not an external device") {
		t.Errorf("expected not-external message: %s", w.Body.String())
	}
}

func TestS2SCov_HandleDownloadExternalConfig_StoredConfig_200(t *testing.T) {
	h, mock := s2sCovNewHandler(t)
	// External side with a stored (here: plaintext; fieldEncryptionManager nil in
	// tests so decrypt passes through unchanged) rendered .conf -> file download.
	stored := "[Interface]\nPrivateKey = P\nAddress = 10.100.50.253/24\n"
	mock.ExpectQuery(`FROM site_to_site_links`).
		WithArgs("l").
		WillReturnRows(sqlmock.NewRows([]string{"site_b_endpoint_type", "site_b_private_key_encrypted"}).
			AddRow(extProfileStandard, stored))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/site-to-site/links/l/config/b", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "l", "side": "b"})
	w := httptest.NewRecorder()
	h.handleDownloadExternalConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("expected text/plain content type, got %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.Contains(cd, ".conf") {
		t.Errorf("expected .conf attachment, got %q", cd)
	}
	if w.Body.String() != stored {
		t.Errorf("body mismatch:\n%s", w.Body.String())
	}
}
