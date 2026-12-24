package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Coverage for pure helpers that carried no tests. These are the functions that
// shape data before it reaches a database, an iptables rule or a VPN client
// config, so a wrong answer here is a real defect rather than a cosmetic one.
// All of them run without a database, an agent or a network.

// ---------------------------------------------------------------------------
// agent_port_forwards_api.go :: parsePortForwardID
// ---------------------------------------------------------------------------

func TestPHC_ParsePortForwardID(t *testing.T) {
	t.Parallel()
	// Serial ids are positive. Zero, negatives and junk must be rejected so the
	// handler answers 400 instead of querying for a row that cannot exist.
	for _, in := range []string{"1", " 42 ", "999999"} {
		if _, err := parsePortForwardID(in); err != nil {
			t.Errorf("parsePortForwardID(%q) = error %v, want accepted", in, err)
		}
	}
	for _, in := range []string{"", "0", "-1", "abc", "1.5", "1e3", " "} {
		if id, err := parsePortForwardID(in); err == nil {
			t.Errorf("parsePortForwardID(%q) = %d, want rejected", in, id)
		}
	}
	if id, err := parsePortForwardID(" 42 "); err != nil || id != 42 {
		t.Errorf("surrounding whitespace must be trimmed: got (%d, %v)", id, err)
	}
}

// ---------------------------------------------------------------------------
// agent_port_forwards_api.go :: validatePortForward
// ---------------------------------------------------------------------------

func phcValidForward() *AgentPortForward {
	return &AgentPortForward{
		Protocol:    "tcp",
		ListenPort:  8443,
		DestPort:    443,
		DestIP:      "10.0.0.5",
		WGInterface: "wg0",
	}
}

func TestPHC_ValidatePortForward_AcceptsMinimalForward(t *testing.T) {
	t.Parallel()
	fwd := phcValidForward()
	if err := validatePortForward(fwd); err != nil {
		t.Fatalf("minimal valid forward rejected: %v", err)
	}
	// The validator doubles as a normaliser; the handler relies on the defaults
	// it fills in rather than setting them itself.
	if fwd.ListenFamily != "v4" { // the family of the only target
		t.Errorf("listen_family default = %q, want \"v4\"", fwd.ListenFamily)
	}
	if fwd.TargetKind != "ip" {
		t.Errorf("target_kind default = %q, want \"ip\"", fwd.TargetKind)
	}
}

func TestPHC_ValidatePortForward_NormalisesProtocolCase(t *testing.T) {
	t.Parallel()
	fwd := phcValidForward()
	fwd.Protocol = "  TCP  "
	if err := validatePortForward(fwd); err != nil {
		t.Fatalf("padded upper-case protocol rejected: %v", err)
	}
	if fwd.Protocol != "tcp" {
		t.Errorf("protocol = %q, want lower-cased and trimmed", fwd.Protocol)
	}
}

func TestPHC_ValidatePortForward_RejectsBadFields(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		mutch func(*AgentPortForward)
	}{
		{"unknown protocol", func(f *AgentPortForward) { f.Protocol = "sctp" }},
		{"listen port zero", func(f *AgentPortForward) { f.ListenPort = 0 }},
		{"listen port above range", func(f *AgentPortForward) { f.ListenPort = 65536 }},
		{"dest port zero", func(f *AgentPortForward) { f.DestPort = 0 }},
		{"dest port above range", func(f *AgentPortForward) { f.DestPort = 70000 }},
		{"unknown listen family", func(f *AgentPortForward) { f.ListenFamily = "v5" }},
		{"unknown target kind", func(f *AgentPortForward) { f.TargetKind = "service" }},
		{"empty dest ip", func(f *AgentPortForward) { f.DestIP = "" }},
		{"dest ip is a CIDR", func(f *AgentPortForward) { f.DestIP = "10.0.0.0/24" }},
		{"dest ip is a hostname", func(f *AgentPortForward) { f.DestIP = "host.local" }},
		{"empty wg interface", func(f *AgentPortForward) { f.WGInterface = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fwd := phcValidForward()
			tc.mutch(fwd)
			if err := validatePortForward(fwd); err == nil {
				t.Error("want rejection, got accepted")
			}
		})
	}
}

func TestPHC_ValidatePortForward_ShellMetacharactersInDestIPRejected(t *testing.T) {
	t.Parallel()
	// dest_ip is interpolated into the agent's iptables --to-destination, so the
	// shape check is the injection pre-filter. Anything that is not a bare IP
	// must not get through.
	for _, bad := range []string{"10.0.0.5; rm -rf /", "10.0.0.5 && id", "$(whoami)", "10.0.0.5|nc"} {
		fwd := phcValidForward()
		fwd.DestIP = bad
		if err := validatePortForward(fwd); err == nil {
			t.Errorf("dest_ip %q accepted, want rejected", bad)
		}
	}
}

func TestPHC_ValidatePortForward_DestIPv6Rules(t *testing.T) {
	t.Parallel()
	ptrTo := func(s string) *string { return &s }

	t.Run("blank normalises to nil", func(t *testing.T) {
		fwd := phcValidForward()
		fwd.DestIPv6 = ptrTo("   ")
		if err := validatePortForward(fwd); err != nil {
			t.Fatalf("blank dest_ipv6 rejected: %v", err)
		}
		if fwd.DestIPv6 != nil {
			t.Errorf("dest_ipv6 = %v, want nil so the column stores NULL", *fwd.DestIPv6)
		}
	})

	t.Run("valid v6 alongside v4 accepted", func(t *testing.T) {
		fwd := phcValidForward()
		fwd.DestIPv6 = ptrTo(" 2001:db8::1 ")
		if err := validatePortForward(fwd); err != nil {
			t.Fatalf("dual-stack forward rejected: %v", err)
		}
		if fwd.DestIPv6 == nil || *fwd.DestIPv6 != "2001:db8::1" {
			t.Errorf("dest_ipv6 not trimmed: %v", fwd.DestIPv6)
		}
	})

	t.Run("v4 address in dest_ipv6 rejected", func(t *testing.T) {
		fwd := phcValidForward()
		fwd.DestIPv6 = ptrTo("10.0.0.6")
		if err := validatePortForward(fwd); err == nil {
			t.Error("an IPv4 address in dest_ipv6 must be rejected")
		}
	})

	t.Run("v6 in both fields rejected", func(t *testing.T) {
		// IPv6-only forwards put the address in dest_ip; setting both would make
		// the agent emit two v6 rules for one forward.
		fwd := phcValidForward()
		fwd.DestIP = "2001:db8::1"
		fwd.DestIPv6 = ptrTo("2001:db8::2")
		if err := validatePortForward(fwd); err == nil {
			t.Error("dest_ipv6 combined with an IPv6 dest_ip must be rejected")
		}
	})
}

// ---------------------------------------------------------------------------
// routing_api_routes.go :: normalizeNetworkVlan
// ---------------------------------------------------------------------------

func TestPHC_NormalizeNetworkVlan(t *testing.T) {
	t.Parallel()
	// The DB CHECK allows 1-4094, so a client sending 0 for "untagged" would
	// trip the constraint unless it is coalesced to NULL first.
	zero := 0
	n := &Network{VlanID: &zero}
	normalizeNetworkVlan(n)
	if n.VlanID != nil {
		t.Errorf("VLAN 0 must become nil, got %d", *n.VlanID)
	}

	tagged := 42
	n = &Network{VlanID: &tagged}
	normalizeNetworkVlan(n)
	if n.VlanID == nil || *n.VlanID != 42 {
		t.Error("a real VLAN tag must survive untouched")
	}

	n = &Network{}
	normalizeNetworkVlan(n)
	if n.VlanID != nil {
		t.Error("absent VLAN must stay absent")
	}
}

// ---------------------------------------------------------------------------
// web_access_proxy.go :: isWebSocketUpgrade
// ---------------------------------------------------------------------------

func TestPHC_IsWebSocketUpgrade(t *testing.T) {
	t.Parallel()
	mk := func(conn, upg string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		if conn != "" {
			r.Header.Set("Connection", conn)
		}
		if upg != "" {
			r.Header.Set("Upgrade", upg)
		}
		return r
	}

	if !isWebSocketUpgrade(mk("Upgrade", "websocket")) {
		t.Error("canonical upgrade request not recognised")
	}
	if !isWebSocketUpgrade(mk("upgrade", "WebSocket")) {
		t.Error("header matching must be case-insensitive")
	}
	for _, tc := range []struct{ conn, upg string }{
		{"", ""},
		{"Upgrade", ""},
		{"", "websocket"},
		{"keep-alive", "websocket"},
		{"Upgrade", "h2c"},
	} {
		if isWebSocketUpgrade(mk(tc.conn, tc.upg)) {
			t.Errorf("Connection=%q Upgrade=%q must not count as a websocket upgrade", tc.conn, tc.upg)
		}
	}
}

// ---------------------------------------------------------------------------
// websocket_ipsec_metrics_handler.go :: toInt64 / toFloat64
// ---------------------------------------------------------------------------

func TestPHC_NumericCoercionFromJSON(t *testing.T) {
	t.Parallel()
	// Metrics arrive as decoded JSON, where every number is a float64. The
	// coercers exist so a missing or oddly-typed field reads as 0 rather than
	// panicking the metrics handler.
	if got := toInt64(float64(42.9)); got != 42 {
		t.Errorf("toInt64(42.9) = %d, want 42 (truncation, not rounding)", got)
	}
	if got := toInt64(int64(7)); got != 7 {
		t.Errorf("toInt64(int64) = %d, want 7", got)
	}
	if got := toInt64(9); got != 9 {
		t.Errorf("toInt64(int) = %d, want 9", got)
	}
	for _, v := range []interface{}{nil, "12", true, []int{1}} {
		if got := toInt64(v); got != 0 {
			t.Errorf("toInt64(%v) = %d, want 0 for unsupported types", v, got)
		}
	}

	if got := toFloat64(1.5); got != 1.5 {
		t.Errorf("toFloat64(1.5) = %v, want 1.5", got)
	}
	if got := toFloat64(int64(3)); got != 3 {
		t.Errorf("toFloat64(int64) = %v, want 3", got)
	}
	if got := toFloat64(4); got != 4 {
		t.Errorf("toFloat64(int) = %v, want 4", got)
	}
	for _, v := range []interface{}{nil, "1.5", false} {
		if got := toFloat64(v); got != 0 {
			t.Errorf("toFloat64(%v) = %v, want 0 for unsupported types", v, got)
		}
	}
}

// ---------------------------------------------------------------------------
// websocket_openvpn_ip_change_handler.go :: extractOpenVPNCleanIP
// ---------------------------------------------------------------------------

func TestPHC_ExtractOpenVPNCleanIP(t *testing.T) {
	t.Parallel()
	// OpenVPN reports real_address in several shapes depending on proto and
	// family. The extracted address is compared against the stored one to decide
	// whether a client roamed, so a wrong parse means a spurious IP-change event.
	cases := []struct{ in, want string }{
		{"1.2.3.4:1194", "1.2.3.4"},
		{"udp:1.2.3.4:1194", "1.2.3.4"},
		{"udp4:1.2.3.4:1194", "1.2.3.4"},
		{"tcp:1.2.3.4:443", "1.2.3.4"},
		{"tcp4:1.2.3.4:443", "1.2.3.4"},
		{"tcp6:[2a03::1]:443", "2a03::1"},
		{"udp6:[2a03::1]:1194", "2a03::1"},
		{"[2a03::1]:1194", "2a03::1"},
		{"1.2.3.4", "1.2.3.4"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := extractOpenVPNCleanIP(tc.in); got != tc.want {
			t.Errorf("extractOpenVPNCleanIP(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// twin_autosync.go :: dnsHostRouteForms / mergedPushDNS / mergedPushRoutes
// ---------------------------------------------------------------------------

func TestPHC_DNSHostRouteForms(t *testing.T) {
	t.Parallel()
	// These strings have to match what the agent's config generator emits, or
	// the twin reconciler will see a difference that is not one and rewrite the
	// clone's config on every pass.
	if got := dnsHostRouteForms(""); got != nil {
		t.Errorf("no resolver must yield no routes, got %v", got)
	}
	if got := dnsHostRouteForms("10.8.0.1"); len(got) != 1 || got[0] != "10.8.0.1 255.255.255.255 vpn_gateway" {
		t.Errorf("IPv4 route form = %v", got)
	}
	if got := dnsHostRouteForms("fd00::1"); len(got) != 1 || got[0] != "fd00::1/128 vpn_gateway" {
		t.Errorf("IPv6 route form = %v", got)
	}
}

func TestPHC_MergedPushDNS_KeepsCloneEntriesFirst(t *testing.T) {
	t.Parallel()
	// Invariant 1: nothing the clone already pushes may be dropped.
	// Invariant 2: the clone agent's own resolver leads.
	// Invariant 3: the source's resolvers follow, minus the source agent's own.
	got := mergedPushDNS(
		[]string{"10.1.0.1", "9.9.9.9"}, // source pushes its agent resolver + a public one
		[]string{"1.1.1.1"},             // clone already pushes one
		"10.1.0.1",                      // source agent resolver
		"10.2.0.1",                      // clone agent resolver
	)
	want := []string{"10.2.0.1", "1.1.1.1", "9.9.9.9"}
	if !pushSetsEqual(got, want) {
		t.Errorf("mergedPushDNS = %v, want %v", got, want)
	}
}

func TestPHC_MergedPushDNS_WithoutCloneResolverKeepsSourceEntry(t *testing.T) {
	t.Parallel()
	// When the clone has no resolver of its own there is no prepend artefact to
	// strip, so the source's resolver must survive.
	got := mergedPushDNS([]string{"10.1.0.1", "9.9.9.9"}, nil, "10.1.0.1", "")
	want := []string{"10.1.0.1", "9.9.9.9"}
	if !pushSetsEqual(got, want) {
		t.Errorf("mergedPushDNS = %v, want %v", got, want)
	}
}

func TestPHC_MergedPushDNS_Deduplicates(t *testing.T) {
	t.Parallel()
	got := mergedPushDNS([]string{"9.9.9.9", "9.9.9.9"}, []string{"9.9.9.9"}, "", "")
	if len(got) != 1 || got[0] != "9.9.9.9" {
		t.Errorf("duplicates must collapse, got %v", got)
	}
	if got := mergedPushDNS(nil, nil, "", ""); len(got) != 0 {
		t.Errorf("empty input must yield an empty set, got %v", got)
	}
}

func TestPHC_MergedPushRoutes_MirrorsTheDNSMerge(t *testing.T) {
	t.Parallel()
	// The route set has to stay in step with mergedPushDNS: the clone agent's
	// generated route leads, the clone's existing routes follow, and the route
	// generated for the SOURCE agent's resolver is dropped.
	srcRoutes := []string{"10.1.0.1 255.255.255.255 vpn_gateway", "9.9.9.9 255.255.255.255 vpn_gateway"}
	cloneRoutes := []string{"1.1.1.1 255.255.255.255 vpn_gateway"}
	got := mergedPushRoutes(srcRoutes, cloneRoutes, "10.1.0.1", "10.2.0.1")
	want := []string{
		"10.2.0.1 255.255.255.255 vpn_gateway",
		"1.1.1.1 255.255.255.255 vpn_gateway",
		"9.9.9.9 255.255.255.255 vpn_gateway",
	}
	if !pushSetsEqual(got, want) {
		t.Errorf("mergedPushRoutes = %v, want %v", got, want)
	}
}

func TestPHC_MergedPushRoutes_KeepsSourceRouteWhenCloneHasNoResolver(t *testing.T) {
	t.Parallel()
	srcRoutes := []string{"10.1.0.1 255.255.255.255 vpn_gateway"}
	got := mergedPushRoutes(srcRoutes, nil, "10.1.0.1", "")
	if !pushSetsEqual(got, srcRoutes) {
		t.Errorf("mergedPushRoutes = %v, want %v", got, srcRoutes)
	}
}

// ---------------------------------------------------------------------------
// twin_autosync.go :: pushSetsEqual
// ---------------------------------------------------------------------------

func TestPHC_PushSetsEqual_IsOrderSensitive(t *testing.T) {
	t.Parallel()
	// Order is resolver priority, so a reordering is a real change and must not
	// compare equal.
	if !pushSetsEqual([]string{"a", "b"}, []string{"a", "b"}) {
		t.Error("identical sets must compare equal")
	}
	if pushSetsEqual([]string{"a", "b"}, []string{"b", "a"}) {
		t.Error("a reordering must count as a difference")
	}
	if pushSetsEqual([]string{"a"}, []string{"a", "b"}) {
		t.Error("different lengths must not compare equal")
	}
	if !pushSetsEqual(nil, []string{}) {
		t.Error("nil and empty are both the empty set")
	}
}

// ---------------------------------------------------------------------------
// telegram_notification_service.go :: ValidateBotToken
// ---------------------------------------------------------------------------

type phcRoundTripper struct {
	status int
	body   string
	err    error
}

func (rt phcRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	if rt.err != nil {
		return nil, rt.err
	}
	return &http.Response{
		StatusCode: rt.status,
		Body:       io.NopCloser(strings.NewReader(rt.body)),
		Header:     make(http.Header),
	}, nil
}

func phcTelegram(rt phcRoundTripper) *TelegramService {
	return &TelegramService{httpClient: &http.Client{Transport: rt}}
}

func TestPHC_ValidateBotToken(t *testing.T) {
	t.Parallel()

	t.Run("returns the bot username on success", func(t *testing.T) {
		s := phcTelegram(phcRoundTripper{status: 200, body: `{"ok":true,"result":{"username":"privycs_bot"}}`})
		name, err := s.ValidateBotToken("token")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if name != "privycs_bot" {
			t.Errorf("username = %q, want \"privycs_bot\"", name)
		}
	})

	t.Run("rejects a token Telegram declines", func(t *testing.T) {
		s := phcTelegram(phcRoundTripper{status: 401, body: `{"ok":false}`})
		if _, err := s.ValidateBotToken("bad"); err == nil {
			t.Error("want an error when Telegram answers ok=false")
		}
	})

	t.Run("reports unparsable responses", func(t *testing.T) {
		s := phcTelegram(phcRoundTripper{status: 200, body: `not json`})
		if _, err := s.ValidateBotToken("token"); err == nil {
			t.Error("want an error for a non-JSON body")
		}
	})

	t.Run("reports transport failures", func(t *testing.T) {
		s := phcTelegram(phcRoundTripper{err: io.ErrUnexpectedEOF})
		if _, err := s.ValidateBotToken("token"); err == nil {
			t.Error("want an error when the API cannot be reached")
		}
	})
}
