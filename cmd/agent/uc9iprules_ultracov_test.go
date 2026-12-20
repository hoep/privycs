package main

import (
	"encoding/json"
	"os/exec"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/ip_rules_sync_handler.go
// All identifiers prefixed "Uc9IpRules" to avoid collisions with the many
// other *_ultracov_test.go files in this package.
// ============================================================================

// Uc9IpRulesNewAgent builds a minimal WebSocketAgent usable for handler tests.
// prioritySendCh is buffered so sendMessage never blocks.
func Uc9IpRulesNewAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "uc9-agent"},
		prioritySendCh: make(chan []byte, 16),
	}
}

// Uc9IpRulesCmdOK returns a command that exits 0 with no output.
func Uc9IpRulesCmdOK() *exec.Cmd { return exec.Command("true") }

// Uc9IpRulesCmdFail returns a command that exits non-zero.
func Uc9IpRulesCmdFail() *exec.Cmd { return exec.Command("false") }

// Uc9IpRulesCmdOutput returns a command that prints s (verbatim) and exits 0.
func Uc9IpRulesCmdOutput(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// Uc9IpRulesInt returns a pointer to i.
func Uc9IpRulesInt(i int) *int { return &i }

// Uc9IpRulesInt64 returns a pointer to i.
func Uc9IpRulesInt64(i int64) *int64 { return &i }

// ----------------------------------------------------------------------------
// Pure: normaliseCIDR
// ----------------------------------------------------------------------------

func TestUc9IpRulesNormaliseCIDR(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"all", ""},
		{"10.0.0.5", "10.0.0.5/32"},
		{"10.0.0.0/24", "10.0.0.0/24"},
		{"fe80::1", "fe80::1/128"},
		{"2001:db8::/48", "2001:db8::/48"},
	}
	for _, c := range cases {
		if got := normaliseCIDR(c.in); got != c.want {
			t.Errorf("normaliseCIDR(%q)=%q want %q", c.in, got, c.want)
		}
	}
}

// ----------------------------------------------------------------------------
// Pure: parseFwmark
// ----------------------------------------------------------------------------

func TestUc9IpRulesParseFwmark(t *testing.T) {
	cases := []struct {
		in         string
		mark, mask int64
	}{
		{"0x1", 1, 0xFFFFFFFF},
		{"0x1/0xffffffff", 1, 0xFFFFFFFF},
		{"0xa/0xff", 10, 255},
		{"0x2/0x0", 2, 0},
		{"garbage", 0, 0xFFFFFFFF},     // both parses fail -> defaults
		{"0x5/notahex", 5, 0xFFFFFFFF}, // mask parse fails -> default mask
	}
	for _, c := range cases {
		mark, mask := parseFwmark(c.in)
		if mark != c.mark || mask != c.mask {
			t.Errorf("parseFwmark(%q)=(%d,%d) want (%d,%d)", c.in, mark, mask, c.mark, c.mask)
		}
	}
}

// ----------------------------------------------------------------------------
// Pure: resolveTableID
// ----------------------------------------------------------------------------

func TestUc9IpRulesResolveTableID(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"main", 254, true},
		{"default", 253, true},
		{"local", 255, true},
		{"100", 100, true},
		{"0", 0, true},
		{"bogus", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		got, ok := resolveTableID(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("resolveTableID(%q)=(%d,%v) want (%d,%v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

// ----------------------------------------------------------------------------
// Pure: parseIPRuleTokens
// ----------------------------------------------------------------------------

func TestUc9IpRulesParseIPRuleTokens(t *testing.T) {
	// from + lookup numeric table
	r := parseIPRuleTokens("from 10.0.0.0/24 lookup 100")
	if r.FromCIDR != "10.0.0.0/24" || r.Action != "lookup" || r.TableID == nil || *r.TableID != 100 {
		t.Errorf("case1 got %+v", r)
	}

	// fwmark with implicit-all mask (omitted) + named table main
	r = parseIPRuleTokens("from 10.0.1.5/32 fwmark 0x1/0xffffffff lookup main")
	if r.Fwmark == nil || *r.Fwmark != 1 {
		t.Errorf("case2 fwmark got %+v", r)
	}
	if r.Fwmask != nil {
		t.Errorf("case2 expected nil fwmask, got %v", *r.Fwmask)
	}
	if r.TableID == nil || *r.TableID != 254 {
		t.Errorf("case2 table got %+v", r)
	}

	// fwmark with non-default mask -> Fwmask set
	r = parseIPRuleTokens("fwmark 0x1/0xff lookup 5")
	if r.Fwmask == nil || *r.Fwmask != 255 {
		t.Errorf("case3 fwmask got %+v", r)
	}

	// to + blackhole
	r = parseIPRuleTokens("to 192.168.5.0/24 blackhole")
	if r.ToCIDR != "192.168.5.0/24" || r.Action != "blackhole" {
		t.Errorf("case4 got %+v", r)
	}

	// unreachable and prohibit
	if parseIPRuleTokens("unreachable").Action != "unreachable" {
		t.Errorf("case5 unreachable")
	}
	if parseIPRuleTokens("prohibit").Action != "prohibit" {
		t.Errorf("case5 prohibit")
	}

	// from all -> wildcard becomes empty
	r = parseIPRuleTokens("from all lookup main")
	if r.FromCIDR != "" {
		t.Errorf("case6 expected empty FromCIDR, got %q", r.FromCIDR)
	}

	// unrecognized tokens silently ignored, still picks up lookup
	r = parseIPRuleTokens("iif eth0 tos 0x10 lookup 5")
	if r.Action != "lookup" || r.TableID == nil || *r.TableID != 5 {
		t.Errorf("case7 got %+v", r)
	}

	// dangling keyword with no value at end -> ignored, no panic
	r = parseIPRuleTokens("from")
	if r.FromCIDR != "" {
		t.Errorf("case8 dangling from got %+v", r)
	}

	// empty token stream
	r = parseIPRuleTokens("")
	if r.Action != "" || r.FromCIDR != "" {
		t.Errorf("case9 empty got %+v", r)
	}
}

// ----------------------------------------------------------------------------
// Pure: int64PtrEq / intPtrEq
// ----------------------------------------------------------------------------

func TestUc9IpRulesPtrEq(t *testing.T) {
	if !int64PtrEq(nil, nil) {
		t.Error("int64 nil/nil")
	}
	if int64PtrEq(Uc9IpRulesInt64(1), nil) || int64PtrEq(nil, Uc9IpRulesInt64(1)) {
		t.Error("int64 nil vs val")
	}
	if !int64PtrEq(Uc9IpRulesInt64(5), Uc9IpRulesInt64(5)) {
		t.Error("int64 equal")
	}
	if int64PtrEq(Uc9IpRulesInt64(5), Uc9IpRulesInt64(6)) {
		t.Error("int64 diff")
	}

	if !intPtrEq(nil, nil) {
		t.Error("int nil/nil")
	}
	if intPtrEq(Uc9IpRulesInt(1), nil) || intPtrEq(nil, Uc9IpRulesInt(1)) {
		t.Error("int nil vs val")
	}
	if !intPtrEq(Uc9IpRulesInt(5), Uc9IpRulesInt(5)) {
		t.Error("int equal")
	}
	if intPtrEq(Uc9IpRulesInt(5), Uc9IpRulesInt(6)) {
		t.Error("int diff")
	}
}

// ----------------------------------------------------------------------------
// Pure: ipRuleMatchesDesired
// ----------------------------------------------------------------------------

func TestUc9IpRulesMatchesDesired(t *testing.T) {
	kr := kernelIPRule{
		Action:   "lookup",
		FromCIDR: "10.0.0.0/24",
		ToCIDR:   "",
		Fwmark:   Uc9IpRulesInt64(1),
		Fwmask:   nil,
		TableID:  Uc9IpRulesInt(100),
	}
	dr := AgentIPRule{
		Action:   "lookup",
		FromCIDR: "10.0.0.0/24",
		ToCIDR:   "",
		Fwmark:   Uc9IpRulesInt64(1),
		Fwmask:   nil,
		TableID:  Uc9IpRulesInt(100),
	}
	if !ipRuleMatchesDesired(kr, dr) {
		t.Fatal("expected match")
	}

	// action mismatch
	bad := dr
	bad.Action = "blackhole"
	if ipRuleMatchesDesired(kr, bad) {
		t.Error("action mismatch should fail")
	}

	// from mismatch
	bad = dr
	bad.FromCIDR = "172.16.0.0/24"
	if ipRuleMatchesDesired(kr, bad) {
		t.Error("from mismatch should fail")
	}

	// to mismatch
	bad = dr
	bad.ToCIDR = "192.168.0.0/24"
	if ipRuleMatchesDesired(kr, bad) {
		t.Error("to mismatch should fail")
	}

	// fwmark mismatch
	bad = dr
	bad.Fwmark = Uc9IpRulesInt64(2)
	if ipRuleMatchesDesired(kr, bad) {
		t.Error("fwmark mismatch should fail")
	}

	// fwmask mismatch
	bad = dr
	bad.Fwmask = Uc9IpRulesInt64(255)
	if ipRuleMatchesDesired(kr, bad) {
		t.Error("fwmask mismatch should fail")
	}

	// table mismatch
	bad = dr
	bad.TableID = Uc9IpRulesInt(200)
	if ipRuleMatchesDesired(kr, bad) {
		t.Error("table mismatch should fail")
	}
}

func TestUc9IpRulesMatchesDesiredTrimmedFrom(t *testing.T) {
	kr := kernelIPRule{Action: "lookup", FromCIDR: "10.0.0.0/24", TableID: Uc9IpRulesInt(5)}
	dr := AgentIPRule{Action: "lookup", FromCIDR: "  10.0.0.0/24  ", TableID: Uc9IpRulesInt(5)}
	if !ipRuleMatchesDesired(kr, dr) {
		t.Error("desired FromCIDR is trimmed before compare, should match")
	}
}

// ----------------------------------------------------------------------------
// Pure: buildIPRuleArgs
// ----------------------------------------------------------------------------

func TestUc9IpRulesBuildArgs(t *testing.T) {
	// invalid verb
	if _, err := buildIPRuleArgs("frob", AgentIPRule{}); err == nil {
		t.Error("bad verb should error")
	}

	// lookup with from + table
	args, err := buildIPRuleArgs("add", AgentIPRule{
		FromCIDR: "10.0.0.0/24",
		Priority: 1000,
		Action:   "lookup",
		TableID:  Uc9IpRulesInt(100),
	})
	if err != nil {
		t.Fatalf("valid lookup rule: %v", err)
	}
	want := []string{"rule", "add", "from", "10.0.0.0/24", "pref", "1000", "lookup", "100"}
	if len(args) != len(want) {
		t.Fatalf("args len got %v want %v", args, want)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Fatalf("args[%d]=%q want %q (full %v)", i, args[i], want[i], args)
		}
	}

	// blackhole action with to
	args, err = buildIPRuleArgs("del", AgentIPRule{
		ToCIDR:   "192.168.5.0/24",
		Priority: 2000,
		Action:   "blackhole",
	})
	if err != nil || args[len(args)-1] != "blackhole" {
		t.Errorf("blackhole rule got %v err %v", args, err)
	}

	// fwmark + fwmask token
	args, err = buildIPRuleArgs("add", AgentIPRule{
		Priority: 500,
		Fwmark:   Uc9IpRulesInt64(1),
		Fwmask:   Uc9IpRulesInt64(0xff),
		Action:   "lookup",
		TableID:  Uc9IpRulesInt(10),
	})
	if err != nil {
		t.Fatalf("fwmark rule: %v", err)
	}
	foundMark := false
	for i, a := range args {
		if a == "fwmark" && i+1 < len(args) && args[i+1] == "0x1/0xff" {
			foundMark = true
		}
	}
	if !foundMark {
		t.Errorf("expected fwmark 0x1/0xff in %v", args)
	}

	// fwmark only (default mask omitted)
	args, _ = buildIPRuleArgs("add", AgentIPRule{
		Priority: 500,
		Fwmark:   Uc9IpRulesInt64(3),
		Action:   "lookup",
		TableID:  Uc9IpRulesInt(10),
	})
	for i, a := range args {
		if a == "fwmark" && args[i+1] != "0x3" {
			t.Errorf("fwmark-only token got %q", args[i+1])
		}
	}

	// error cases
	errCases := []struct {
		name string
		rule AgentIPRule
	}{
		{"invalid from", AgentIPRule{FromCIDR: "not-a-cidr", Priority: 100, Action: "blackhole"}},
		{"invalid to", AgentIPRule{ToCIDR: "999.999.0.0/8", Priority: 100, Action: "blackhole"}},
		{"fwmark neg", AgentIPRule{Priority: 100, Fwmark: Uc9IpRulesInt64(-1), Action: "blackhole"}},
		{"fwmark over", AgentIPRule{Priority: 100, Fwmark: Uc9IpRulesInt64(0x1FFFFFFFF), Action: "blackhole"}},
		{"fwmask over", AgentIPRule{Priority: 100, Fwmark: Uc9IpRulesInt64(1), Fwmask: Uc9IpRulesInt64(0x1FFFFFFFF), Action: "blackhole"}},
		{"prio low", AgentIPRule{Priority: 0, Action: "blackhole"}},
		{"prio high", AgentIPRule{Priority: 40000, Action: "blackhole"}},
		{"lookup no table", AgentIPRule{Priority: 100, Action: "lookup"}},
		{"table over", AgentIPRule{Priority: 100, Action: "lookup", TableID: Uc9IpRulesInt(300)}},
		{"table neg", AgentIPRule{Priority: 100, Action: "lookup", TableID: Uc9IpRulesInt(-1)}},
		{"empty action", AgentIPRule{Priority: 100, Action: ""}},
		{"unsupported action", AgentIPRule{Priority: 100, Action: "nat"}},
	}
	for _, ec := range errCases {
		if _, err := buildIPRuleArgs("add", ec.rule); err == nil {
			t.Errorf("%s: expected error", ec.name)
		}
	}
}

// ----------------------------------------------------------------------------
// Exec-backed: listKernelIPRules
// ----------------------------------------------------------------------------

func TestUc9IpRulesListKernel(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	output := "0:\tfrom all lookup local\n" +
		"1000:\tfrom 10.0.0.0/24 lookup 100\n" +
		"2000:\tto 192.168.5.0/24 blackhole\n" +
		"not-a-rule-line\n" +
		"\n"
	output6 := "0:\tfrom all lookup local\n" +
		"1500:\tfrom 2001:db8::/64 lookup 100 proto 201\n"
	execCommand = func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "-6" {
			return Uc9IpRulesCmdOutput(output6)
		}
		return Uc9IpRulesCmdOutput(output)
	}

	w := Uc9IpRulesNewAgent()
	rules, err := w.listKernelIPRules()
	if err != nil {
		t.Fatalf("listKernelIPRules err: %v", err)
	}
	if len(rules) != 5 {
		t.Fatalf("expected 3 IPv4 + 2 IPv6 parsed rules, got %d: %+v", len(rules), rules)
	}
	if !rules[4].V6 || rules[4].FromCIDR != "2001:db8::/64" || !rules[4].Owned || rules[1].V6 {
		t.Errorf("IPv6 rule not read as such: %+v / %+v", rules[4], rules[1])
	}
	// The IPv6 rule now matches its desired form, so it is not re-added.
	tid := 100
	if !ipRuleMatchesDesired(rules[4], AgentIPRule{Priority: 1500, FromCIDR: "2001:db8::/64", Action: "lookup", TableID: &tid}) {
		t.Error("IPv6 kernel rule must match its desired rule")
	}
	if ipRuleMatchesDesired(rules[1], AgentIPRule{Priority: 1000, FromCIDR: "2001:db8::/64", Action: "lookup", TableID: &tid}) {
		t.Error("an IPv4 kernel rule must not match an IPv6 desired rule")
	}
	args, _ := buildIPRuleArgs("add", AgentIPRule{Priority: 1500, FromCIDR: "2001:db8::/64", Action: "lookup", TableID: &tid})
	if args[0] != "-6" {
		t.Errorf("IPv6 add must use -6: %v", args)
	}
	if rules[1].Priority != 1000 || rules[1].FromCIDR != "10.0.0.0/24" {
		t.Errorf("rule1 mismatch: %+v", rules[1])
	}
	if rules[2].Action != "blackhole" {
		t.Errorf("rule2 action: %+v", rules[2])
	}
}

func TestUc9IpRulesListKernelError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdFail() }

	w := Uc9IpRulesNewAgent()
	if _, err := w.listKernelIPRules(); err == nil {
		t.Error("expected error when ip rule list fails")
	}
}

// ----------------------------------------------------------------------------
// Exec-backed: addKernelIPRule
// ----------------------------------------------------------------------------

func TestUc9IpRulesAddKernel(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	valid := AgentIPRule{
		RuleName: "r1",
		Priority: 1000,
		Action:   "lookup",
		TableID:  Uc9IpRulesInt(100),
	}
	w := Uc9IpRulesNewAgent()

	// success
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdOK() }
	if err := w.addKernelIPRule(valid); err != nil {
		t.Errorf("add success: %v", err)
	}

	// exec failure
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdFail() }
	if err := w.addKernelIPRule(valid); err == nil {
		t.Error("expected exec failure error")
	}

	// buildIPRuleArgs failure (returns before exec)
	if err := w.addKernelIPRule(AgentIPRule{Priority: 1000, Action: "bogus"}); err == nil {
		t.Error("expected build-args error")
	}
}

// ----------------------------------------------------------------------------
// Exec-backed: deleteKernelIPRule
// ----------------------------------------------------------------------------

func TestUc9IpRulesDeleteKernel(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	kr := kernelIPRule{
		Priority: 1000,
		FromCIDR: "10.0.0.0/24",
		Action:   "lookup",
		TableID:  Uc9IpRulesInt(100),
	}
	w := Uc9IpRulesNewAgent()

	// success
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdOK() }
	if err := w.deleteKernelIPRule(kr); err != nil {
		t.Errorf("delete success: %v", err)
	}

	// "No such" output on failure -> treated as success
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "printf 'RTNETLINK answers: No such file or directory'; exit 2")
	}
	if err := w.deleteKernelIPRule(kr); err != nil {
		t.Errorf("No such should be success: %v", err)
	}

	// genuine failure
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "printf 'some other error'; exit 2")
	}
	if err := w.deleteKernelIPRule(kr); err == nil {
		t.Error("expected genuine delete failure")
	}

	// pref-only fallback path: kr with empty action -> buildIPRuleArgs fails, uses pref fallback
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdOK() }
	if err := w.deleteKernelIPRule(kernelIPRule{Priority: 1500, Action: ""}); err != nil {
		t.Errorf("pref-only fallback: %v", err)
	}
}

// ----------------------------------------------------------------------------
// Exec-backed: reconcileIPRules
// ----------------------------------------------------------------------------

func TestUc9IpRulesReconcileAdd(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdOK() }

	w := Uc9IpRulesNewAgent()
	desired := []AgentIPRule{
		{RuleName: "add-me", Priority: 1000, Action: "lookup", TableID: Uc9IpRulesInt(100)},
	}
	applied, removed, errs := w.reconcileIPRules(desired, nil)
	if applied != 1 || removed != 0 || len(errs) != 0 {
		t.Errorf("add: applied=%d removed=%d errs=%v", applied, removed, errs)
	}
}

func TestUc9IpRulesReconcileNoOp(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// Should never be invoked on a pure no-op; make it fail loudly if it is.
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdFail() }

	w := Uc9IpRulesNewAgent()
	desired := []AgentIPRule{
		{RuleName: "same", Priority: 1000, Action: "lookup", TableID: Uc9IpRulesInt(100), FromCIDR: "10.0.0.0/24"},
	}
	current := []kernelIPRule{
		{Priority: 1000, Action: "lookup", TableID: Uc9IpRulesInt(100), FromCIDR: "10.0.0.0/24", Owned: true},
	}
	applied, removed, errs := w.reconcileIPRules(desired, current)
	if applied != 0 || removed != 0 || len(errs) != 0 {
		t.Errorf("noop: applied=%d removed=%d errs=%v", applied, removed, errs)
	}
}

func TestUc9IpRulesReconcileDrift(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdOK() }

	w := Uc9IpRulesNewAgent()
	desired := []AgentIPRule{
		{RuleName: "drifted", Priority: 1000, Action: "lookup", TableID: Uc9IpRulesInt(200), FromCIDR: "10.0.0.0/24"},
	}
	// present rule at same priority but different table -> drift -> delete+add
	current := []kernelIPRule{
		{Priority: 1000, Action: "lookup", TableID: Uc9IpRulesInt(100), FromCIDR: "10.0.0.0/24"},
	}
	applied, removed, errs := w.reconcileIPRules(desired, current)
	if applied != 1 || removed != 0 || len(errs) != 0 {
		t.Errorf("drift: applied=%d removed=%d errs=%v", applied, removed, errs)
	}
}

func TestUc9IpRulesReconcileOutOfWindowIgnored(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdOK() }

	w := Uc9IpRulesNewAgent()
	// current rule sits outside the claimed window and must be ignored when
	// indexing; desired rule at same priority still added cleanly.
	current := []kernelIPRule{
		{Priority: 40000, Action: "lookup", TableID: Uc9IpRulesInt(9)},
		{Priority: 0, Action: "lookup", TableID: Uc9IpRulesInt(9)},
	}
	desired := []AgentIPRule{
		{RuleName: "x", Priority: 1000, Action: "blackhole"},
	}
	applied, _, errs := w.reconcileIPRules(desired, current)
	if applied != 1 || len(errs) != 0 {
		t.Errorf("out-of-window: applied=%d errs=%v", applied, errs)
	}
}

func TestUc9IpRulesReconcileAddError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdFail() }

	w := Uc9IpRulesNewAgent()
	desired := []AgentIPRule{
		{RuleName: "willfail", Priority: 1000, Action: "lookup", TableID: Uc9IpRulesInt(100)},
	}
	applied, _, errs := w.reconcileIPRules(desired, nil)
	if applied != 0 || len(errs) == 0 {
		t.Errorf("add-error: applied=%d errs=%v", applied, errs)
	}
}

// ----------------------------------------------------------------------------
// Handler: sendIPRulesSyncResponse
// ----------------------------------------------------------------------------

func TestUc9IpRulesSendResponse(t *testing.T) {
	w := Uc9IpRulesNewAgent()
	w.sendIPRulesSyncResponse(true, 3, 1, "")

	select {
	case data := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if msg.Type != "ip_rules_sync" || msg.AgentID != "uc9-agent" {
			t.Errorf("response meta: %+v", msg)
		}
		if msg.Data["success"] != true {
			t.Errorf("success flag: %v", msg.Data["success"])
		}
		if msg.Data["applied_count"].(float64) != 3 {
			t.Errorf("applied_count: %v", msg.Data["applied_count"])
		}
	default:
		t.Fatal("expected a response message on prioritySendCh")
	}
}

// ----------------------------------------------------------------------------
// Handler: handleIPRulesSync
// ----------------------------------------------------------------------------

func TestUc9IpRulesHandleSync(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// list returns empty (no current rules); adds succeed.
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdOK() }

	w := Uc9IpRulesNewAgent()
	msg := GatewayMessage{
		Type: "ip_rules_sync",
		Data: map[string]interface{}{
			"rules": []interface{}{
				map[string]interface{}{
					"rule_name": "r1",
					"priority":  float64(1000),
					"action":    "lookup",
					"table_id":  float64(100),
				},
				// malformed entry that unmarshals but adds nothing wrong
				map[string]interface{}{
					"rule_name": "r2",
					"priority":  float64(1100),
					"action":    "blackhole",
				},
			},
		},
	}
	w.handleIPRulesSync(msg)

	select {
	case data := <-w.prioritySendCh:
		var resp GatewayMessage
		if err := json.Unmarshal(data, &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if resp.Data["success"] != true {
			t.Errorf("expected success, got %+v", resp.Data)
		}
		if resp.Data["applied_count"].(float64) != 2 {
			t.Errorf("expected applied_count=2, got %v", resp.Data["applied_count"])
		}
	default:
		t.Fatal("expected sync response")
	}
}

func TestUc9IpRulesHandleSyncMissingRules(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdOK() }

	w := Uc9IpRulesNewAgent()
	// no "rules" key -> treated as empty desired set
	msg := GatewayMessage{Type: "ip_rules_sync", Data: map[string]interface{}{}}
	w.handleIPRulesSync(msg)

	select {
	case data := <-w.prioritySendCh:
		var resp GatewayMessage
		if err := json.Unmarshal(data, &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if resp.Data["applied_count"].(float64) != 0 {
			t.Errorf("expected applied_count=0, got %v", resp.Data["applied_count"])
		}
	default:
		t.Fatal("expected sync response for empty rules")
	}
}

func TestUc9IpRulesHandleSyncListError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// kernel query fails -> handler reports failure and returns early.
	execCommand = func(name string, args ...string) *exec.Cmd { return Uc9IpRulesCmdFail() }

	w := Uc9IpRulesNewAgent()
	msg := GatewayMessage{Type: "ip_rules_sync", Data: map[string]interface{}{
		"rules": []interface{}{},
	}}
	w.handleIPRulesSync(msg)

	select {
	case data := <-w.prioritySendCh:
		var resp GatewayMessage
		if err := json.Unmarshal(data, &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if resp.Data["success"] != false {
			t.Errorf("expected failure on kernel query error, got %+v", resp.Data)
		}
	default:
		t.Fatal("expected failure response")
	}
}
