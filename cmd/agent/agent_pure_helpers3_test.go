package main

import (
	"context"
	"errors"
	"os/exec"
	"reflect"
	"testing"
)

// agent_pure_helpers3_test.go is the THIRD pure-function batch for cmd/agent.
// It exercises input -> output helpers only: no DB, HTTP, exec, os.Exit,
// goroutines, or global-state mutation. Names are prefixed ph3 / Ph3 to stay
// unique against the prior batches.

// ----------------------------------------------------------------------------
// crowdsec_commands.go: default-setters
// ----------------------------------------------------------------------------

func TestPh3SetDecisionTypeDefault(t *testing.T) {
	if got := setDecisionTypeDefault(""); got != "ban" {
		t.Errorf("empty -> %q, want ban", got)
	}
	if got := setDecisionTypeDefault("captcha"); got != "captcha" {
		t.Errorf("captcha -> %q, want captcha", got)
	}
}

func TestPh3SetDurationDefault(t *testing.T) {
	if got := setDurationDefault(""); got != "4h" {
		t.Errorf("empty -> %q, want 4h", got)
	}
	if got := setDurationDefault("24h"); got != "24h" {
		t.Errorf("24h -> %q, want 24h", got)
	}
}

func TestPh3SetReasonDefault(t *testing.T) {
	if got := setReasonDefault(""); got != "Manual block via Privycs Gateway" {
		t.Errorf("empty -> %q", got)
	}
	if got := setReasonDefault("spam"); got != "spam" {
		t.Errorf("spam -> %q, want spam", got)
	}
}

func TestPh3SetScenarioDefault(t *testing.T) {
	if got := setScenarioDefault(""); got != "manual/privycs" {
		t.Errorf("empty -> %q", got)
	}
	if got := setScenarioDefault("custom/x"); got != "custom/x" {
		t.Errorf("custom -> %q, want custom/x", got)
	}
}

// ----------------------------------------------------------------------------
// ip_rules_sync_handler.go: CIDR / fwmark / table helpers
// ----------------------------------------------------------------------------

func TestPh3NormaliseCIDR(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"all", ""},
		{"10.0.0.0/8", "10.0.0.0/8"},
		{"192.168.1.1", "192.168.1.1/32"},
		{"2a03::1", "2a03::1/128"},
		{"fd00::/64", "fd00::/64"},
	}
	for _, c := range cases {
		if got := normaliseCIDR(c.in); got != c.want {
			t.Errorf("normaliseCIDR(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPh3ParseFwmark(t *testing.T) {
	cases := []struct {
		in         string
		mark, mask int64
	}{
		{"0x1", 1, 0xFFFFFFFF},
		{"0x1/0xffffffff", 1, 0xFFFFFFFF},
		{"0x10/0xff", 16, 0xFF},
		{"garbage", 0, 0xFFFFFFFF},
	}
	for _, c := range cases {
		mark, mask := parseFwmark(c.in)
		if mark != c.mark || mask != c.mask {
			t.Errorf("parseFwmark(%q) = (%d,%d), want (%d,%d)", c.in, mark, mask, c.mark, c.mask)
		}
	}
}

func TestPh3ResolveTableID(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"main", 254, true},
		{"default", 253, true},
		{"local", 255, true},
		{"100", 100, true},
		{"nope", 0, false},
	}
	for _, c := range cases {
		got, ok := resolveTableID(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("resolveTableID(%q) = (%d,%v), want (%d,%v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestPh3ParseIPRuleTokens(t *testing.T) {
	// from 10.0.0.5 fwmark 0x1 lookup 100
	r := parseIPRuleTokens("from 10.0.0.5 fwmark 0x1 lookup 100")
	if r.FromCIDR != "10.0.0.5/32" {
		t.Errorf("FromCIDR = %q, want 10.0.0.5/32", r.FromCIDR)
	}
	if r.Fwmark == nil || *r.Fwmark != 1 {
		t.Errorf("Fwmark = %v, want 1", r.Fwmark)
	}
	if r.Fwmask != nil {
		t.Errorf("Fwmask = %v, want nil (implicit all-mask omitted)", r.Fwmask)
	}
	if r.Action != "lookup" || r.TableID == nil || *r.TableID != 100 {
		t.Errorf("Action/TableID = %q/%v, want lookup/100", r.Action, r.TableID)
	}

	// blackhole action, with a non-default fwmask retained
	r2 := parseIPRuleTokens("to 192.168.0.0/24 fwmark 0x10/0xff blackhole")
	if r2.ToCIDR != "192.168.0.0/24" {
		t.Errorf("ToCIDR = %q, want 192.168.0.0/24", r2.ToCIDR)
	}
	if r2.Fwmask == nil || *r2.Fwmask != 0xFF {
		t.Errorf("Fwmask = %v, want 0xFF", r2.Fwmask)
	}
	if r2.Action != "blackhole" {
		t.Errorf("Action = %q, want blackhole", r2.Action)
	}
}

func TestPh3Int64PtrEq(t *testing.T) {
	a, b := int64(5), int64(5)
	c := int64(6)
	if !int64PtrEq(nil, nil) {
		t.Error("nil,nil should be equal")
	}
	if int64PtrEq(&a, nil) {
		t.Error("ptr,nil should differ")
	}
	if !int64PtrEq(&a, &b) {
		t.Error("5,5 should be equal")
	}
	if int64PtrEq(&a, &c) {
		t.Error("5,6 should differ")
	}
}

func TestPh3IntPtrEq(t *testing.T) {
	a, b := 5, 5
	c := 6
	if !intPtrEq(nil, nil) {
		t.Error("nil,nil should be equal")
	}
	if intPtrEq(nil, &a) {
		t.Error("nil,ptr should differ")
	}
	if !intPtrEq(&a, &b) {
		t.Error("5,5 should be equal")
	}
	if intPtrEq(&a, &c) {
		t.Error("5,6 should differ")
	}
}

func TestPh3IPRuleMatchesDesired(t *testing.T) {
	mark := int64(1)
	tbl := 100
	kr := kernelIPRule{
		Action:   "lookup",
		FromCIDR: "10.0.0.5/32",
		ToCIDR:   "",
		Fwmark:   &mark,
		TableID:  &tbl,
	}
	dr := AgentIPRule{
		Action:   "lookup",
		FromCIDR: "10.0.0.5/32",
		ToCIDR:   "",
		Fwmark:   &mark,
		TableID:  &tbl,
	}
	if !ipRuleMatchesDesired(kr, dr) {
		t.Error("identical rules should match")
	}

	// differing action
	dr2 := dr
	dr2.Action = "blackhole"
	if ipRuleMatchesDesired(kr, dr2) {
		t.Error("different action should not match")
	}

	// trailing whitespace in desired FromCIDR is trimmed before compare
	dr3 := dr
	dr3.FromCIDR = " 10.0.0.5/32 "
	if !ipRuleMatchesDesired(kr, dr3) {
		t.Error("whitespace-padded from_cidr should still match")
	}

	// differing fwmark
	dr4 := dr
	otherMark := int64(2)
	dr4.Fwmark = &otherMark
	if ipRuleMatchesDesired(kr, dr4) {
		t.Error("different fwmark should not match")
	}
}

func TestPh3BuildIPRuleArgs(t *testing.T) {
	// invalid verb
	if _, err := buildIPRuleArgs("frob", AgentIPRule{}); err == nil {
		t.Error("invalid verb should error")
	}

	// lookup happy path
	tbl := 100
	args, err := buildIPRuleArgs("add", AgentIPRule{
		FromCIDR: "10.0.0.5/32",
		Priority: 1000,
		Action:   "lookup",
		TableID:  &tbl,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	want := []string{"rule", "add", "from", "10.0.0.5/32", "pref", "1000", "lookup", "100"}
	if !reflect.DeepEqual(args, want) {
		t.Errorf("args = %v, want %v", args, want)
	}

	// fwmark with mask is rendered as mark/mask
	mark, mask := int64(1), int64(0xFF)
	args2, err := buildIPRuleArgs("del", AgentIPRule{
		Fwmark:   &mark,
		Fwmask:   &mask,
		Priority: 500,
		Action:   "blackhole",
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	foundMark := false
	for i, a := range args2 {
		if a == "fwmark" && i+1 < len(args2) && args2[i+1] == "0x1/0xff" {
			foundMark = true
		}
	}
	if !foundMark {
		t.Errorf("expected fwmark 0x1/0xff in %v", args2)
	}

	// lookup without table_id must error
	if _, err := buildIPRuleArgs("add", AgentIPRule{Priority: 100, Action: "lookup"}); err == nil {
		t.Error("lookup without table_id should error")
	}

	// priority outside window must error
	if _, err := buildIPRuleArgs("add", AgentIPRule{Priority: 999999, Action: "blackhole"}); err == nil {
		t.Error("priority out of window should error")
	}

	// unsupported action must error
	if _, err := buildIPRuleArgs("add", AgentIPRule{Priority: 100, Action: "weird"}); err == nil {
		t.Error("unsupported action should error")
	}
}

// ----------------------------------------------------------------------------
// ipsec_overlay_state.go: pure string helpers + state-struct ops
// ----------------------------------------------------------------------------

func TestPh3FindSubstring(t *testing.T) {
	if !findSubstring("hello world", "world") {
		t.Error("should find world")
	}
	if findSubstring("abc", "xyz") {
		t.Error("should not find xyz")
	}
	if !findSubstring("abc", "abc") {
		t.Error("equal strings should match")
	}
}

func TestPh3ContainsEstablishedSA(t *testing.T) {
	if !containsEstablishedSA("conn1: #1, ESTABLISHED, IKEv2") {
		t.Error("ESTABLISHED should be detected")
	}
	if !containsEstablishedSA("child: INSTALLED, TUNNEL") {
		t.Error("INSTALLED should be detected")
	}
	if containsEstablishedSA("conn1: CONNECTING") {
		t.Error("CONNECTING should not be detected")
	}
	if containsEstablishedSA("") {
		t.Error("empty output should not be detected")
	}
}

func TestPh3IPSecOverlayStateSetGetRemove(t *testing.T) {
	s := NewIPSecOverlayState("agent-xyz")
	if s.AgentID != "agent-xyz" {
		t.Errorf("AgentID = %q, want agent-xyz", s.AgentID)
	}

	entry := &IPSecOverlayExitEntry{ExitName: "exit-a", ExitID: 1, Autostart: true, Status: "active"}
	s.SetExit(entry)

	got, ok := s.GetExit("exit-a")
	if !ok || got.ExitID != 1 {
		t.Fatalf("GetExit(exit-a) = (%v,%v), want entry/true", got, ok)
	}
	if _, ok := s.GetExit("missing"); ok {
		t.Error("GetExit(missing) should be false")
	}

	// second, non-autostart entry
	s.SetExit(&IPSecOverlayExitEntry{ExitName: "exit-b", ExitID: 2, Autostart: false})

	auto := s.GetAutostartExits()
	if len(auto) != 1 || auto[0].ExitName != "exit-a" {
		t.Errorf("GetAutostartExits() = %v, want [exit-a]", auto)
	}

	all := s.GetAllExits()
	if len(all) != 2 {
		t.Errorf("GetAllExits() len = %d, want 2", len(all))
	}

	s.RemoveExit("exit-a")
	if _, ok := s.GetExit("exit-a"); ok {
		t.Error("exit-a should be gone after RemoveExit")
	}

	// ToSyncMessage on the (now non-running) map: with no live namespaces the
	// status falls through to "inactive". This is a pure transform over the
	// entries that have no Status set, so set one to exercise that branch.
	s2 := NewIPSecOverlayState("agent-2")
	s2.SetExit(&IPSecOverlayExitEntry{ExitName: "e1", ExitID: 7, Status: "starting"})
	msg := s2.ToSyncMessage()
	if msg["agent_id"] != "agent-2" {
		t.Errorf("ToSyncMessage agent_id = %v, want agent-2", msg["agent_id"])
	}
	exits, ok := msg["exits"].([]map[string]interface{})
	if !ok || len(exits) != 1 {
		t.Fatalf("ToSyncMessage exits = %v, want one entry", msg["exits"])
	}
	if exits[0]["exit_name"] != "e1" || exits[0]["status"] != "starting" {
		t.Errorf("exit entry = %v, want exit_name=e1 status=starting", exits[0])
	}
}

// ----------------------------------------------------------------------------
// overlay_routing_assert.go / overlay_startup.go: small parsers
// ----------------------------------------------------------------------------

func TestPh3ExitPeerIDFromV0Dev(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"v0-3", 3},
		{"v0-42", 42},
		{"eth0", 0},
		{"v0-", 0},
		{"v0-abc", 0},
		{"v0-0", 0},
	}
	for _, c := range cases {
		if got := exitPeerIDFromV0Dev(c.in); got != c.want {
			t.Errorf("exitPeerIDFromV0Dev(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestPh3IPToNetwork(t *testing.T) {
	if got := ipToNetwork("10.0.0.5/24"); got != "10.0.0.0/24" {
		t.Errorf("ipToNetwork = %q, want 10.0.0.0/24", got)
	}
	if got := ipToNetwork("not-a-cidr"); got != "" {
		t.Errorf("ipToNetwork(invalid) = %q, want empty", got)
	}
}

// ----------------------------------------------------------------------------
// ipsec_namespace_manager.go: veth address arithmetic
// ----------------------------------------------------------------------------

func TestPh3CalculateVethIPs(t *testing.T) {
	m := NewIPSecNamespaceManager()
	cases := []struct {
		exitID           int
		host, ns, subnet string
	}{
		{0, "10.202.0.1", "10.202.0.2", "10.202.0.0/30"},
		{1, "10.202.0.5", "10.202.0.6", "10.202.0.4/30"},
		{64, "10.202.1.1", "10.202.1.2", "10.202.1.0/30"},
	}
	for _, c := range cases {
		host, ns, subnet := m.calculateVethIPs(c.exitID)
		if host != c.host || ns != c.ns || subnet != c.subnet {
			t.Errorf("calculateVethIPs(%d) = (%q,%q,%q), want (%q,%q,%q)",
				c.exitID, host, ns, subnet, c.host, c.ns, c.subnet)
		}
	}
}

// ----------------------------------------------------------------------------
// posture_collector.go: pure classifiers / parsers
// ----------------------------------------------------------------------------

func TestPh3ClassifyExecError(t *testing.T) {
	// deadline-exceeded context -> timeout
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	timedOut, tcancel := context.WithTimeout(context.Background(), 0)
	defer tcancel()
	// allow the 0-timeout to actually be deadline-exceeded
	<-timedOut.Done()
	if got := classifyExecError(timedOut, errors.New("boom")); got != "timeout" {
		t.Errorf("deadline ctx -> %q, want timeout", got)
	}

	// nil error, live ctx -> ""
	if got := classifyExecError(context.Background(), nil); got != "" {
		t.Errorf("nil err -> %q, want empty", got)
	}

	// ExitError -> "" (authoritative non-zero exit, not a probe failure)
	exitErr := &exec.ExitError{}
	if got := classifyExecError(context.Background(), exitErr); got != "" {
		t.Errorf("exit error -> %q, want empty", got)
	}

	// other error -> "exec_error"
	if got := classifyExecError(context.Background(), errors.New("nope")); got != "exec_error" {
		t.Errorf("plain err -> %q, want exec_error", got)
	}
	_ = ctx
}

func TestPh3ParseAntivirusComposite(t *testing.T) {
	cases := []struct {
		in           string
		active, name string
	}{
		{"", "", ""},
		{"active|ClamAV", "active", "ClamAV"},
		{"inactive", "inactive", ""},
	}
	for _, c := range cases {
		active, name := parseAntivirusComposite(c.in)
		if active != c.active || name != c.name {
			t.Errorf("parseAntivirusComposite(%q) = (%q,%q), want (%q,%q)",
				c.in, active, name, c.active, c.name)
		}
	}
}

// ----------------------------------------------------------------------------
// shield_metrics_collector.go: endpoint / peer-name / mock-geo helpers
// ----------------------------------------------------------------------------

func TestPh3ParseEndpointIP(t *testing.T) {
	c := &ShieldMetricsCollector{}
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"(none)", ""},
		{"192.168.1.1:51820", "192.168.1.1"},
		{"[2001:db8::1]:51418", "2001:db8::1"},
		{"bare-host", "bare-host"},
	}
	for _, tc := range cases {
		if got := c.parseEndpointIP(tc.in); got != tc.want {
			t.Errorf("parseEndpointIP(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPh3DerivePeerName(t *testing.T) {
	c := &ShieldMetricsCollector{}
	if got := c.derivePeerName("anykey", "10.0.0.2/32,10.0.0.3/32"); got != "client-10.0.0.2/32" {
		t.Errorf("derivePeerName(allowedIPs) = %q, want client-10.0.0.2/32", got)
	}
	if got := c.derivePeerName("ABCDEFGH12345678", ""); got != "peer-ABCDEFGH" {
		t.Errorf("derivePeerName(pubkey) = %q, want peer-ABCDEFGH", got)
	}
	if got := c.derivePeerName("short", ""); got != "unknown-peer" {
		t.Errorf("derivePeerName(short) = %q, want unknown-peer", got)
	}
}

func TestPh3MockGeoIPLookup(t *testing.T) {
	c := &ShieldMetricsCollector{}
	g := c.mockGeoIPLookup("1.2.3.4")
	if g == nil || g.CountryCode != "XX" || g.Country != "Unknown" {
		t.Errorf("mockGeoIPLookup = %+v, want Unknown/XX", g)
	}
}

func TestPh3MockExitGeoLocation(t *testing.T) {
	c := &ShieldMetricsCollector{}
	us := c.mockExitGeoLocation("overlay-us-east-1")
	if us == nil || us.CountryCode != "US" || us.City != "New York" {
		t.Errorf("mockExitGeoLocation(us-east) = %+v, want US/New York", us)
	}
	other := c.mockExitGeoLocation("overlay-eu-west")
	if other == nil || other.CountryCode != "XX" {
		t.Errorf("mockExitGeoLocation(eu-west) = %+v, want XX", other)
	}
}

// ----------------------------------------------------------------------------
// suricata_commands_update.go: apt version + ruleset parsers
// ----------------------------------------------------------------------------

func TestPh3NormalizeDebianVersion(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"1:7.0.10-1", "7.0.10"},
		{"7.0.10-1", "7.0.10"},
		{"7.0.10", "7.0.10"},
		{"2:6.0.1", "6.0.1"},
	}
	for _, c := range cases {
		if got := normalizeDebianVersion(c.in); got != c.want {
			t.Errorf("normalizeDebianVersion(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPh3ParseAvailableVersion(t *testing.T) {
	out := "suricata:\n  Installed: 1:7.0.5-1\n  Candidate: 1:7.0.10-1\n"
	if got := parseAvailableVersion(out); got != "7.0.10" {
		t.Errorf("parseAvailableVersion = %q, want 7.0.10", got)
	}
	if got := parseAvailableVersion("no candidate line here"); got != "unknown" {
		t.Errorf("parseAvailableVersion(none) = %q, want unknown", got)
	}
}

func TestPh3ParseRulesetUpdateInfo(t *testing.T) {
	out := "Fetching sources\nLoaded 32424 rules.\nEnabled 30000 rules.\n"
	info := parseRulesetUpdateInfo(out)
	if info["rules_loaded"] != 32424 {
		t.Errorf("rules_loaded = %v, want 32424", info["rules_loaded"])
	}
	if info["rules_enabled"] != 30000 {
		t.Errorf("rules_enabled = %v, want 30000", info["rules_enabled"])
	}

	// no recognizable lines -> defaults stay zero
	empty := parseRulesetUpdateInfo("nothing useful")
	if empty["rules_loaded"] != 0 {
		t.Errorf("rules_loaded default = %v, want 0", empty["rules_loaded"])
	}
}

// ----------------------------------------------------------------------------
// ipsec_commands.go: argument extraction
// ----------------------------------------------------------------------------

func TestPh3GetStringSliceArg(t *testing.T) {
	// []interface{} of strings
	args := map[string]interface{}{
		"a": []interface{}{"x", "y", 7, "z"}, // non-strings skipped
		"b": []string{"p", "q"},
	}
	if got := getStringSliceArg(args, "a", nil); !reflect.DeepEqual(got, []string{"x", "y", "z"}) {
		t.Errorf("getStringSliceArg(a) = %v, want [x y z]", got)
	}
	if got := getStringSliceArg(args, "b", nil); !reflect.DeepEqual(got, []string{"p", "q"}) {
		t.Errorf("getStringSliceArg(b) = %v, want [p q]", got)
	}
	def := []string{"d"}
	if got := getStringSliceArg(args, "missing", def); !reflect.DeepEqual(got, def) {
		t.Errorf("getStringSliceArg(missing) = %v, want default", got)
	}
}

// ----------------------------------------------------------------------------
// routing_sync_handler.go: stringOrDefault
// ----------------------------------------------------------------------------

func TestPh3StringOrDefault(t *testing.T) {
	w := &WebSocketAgent{}
	if got := w.stringOrDefault(nil, "fallback"); got != "fallback" {
		t.Errorf("nil -> %q, want fallback", got)
	}
	val := "real"
	if got := w.stringOrDefault(&val, "fallback"); got != "real" {
		t.Errorf("ptr -> %q, want real", got)
	}
}
