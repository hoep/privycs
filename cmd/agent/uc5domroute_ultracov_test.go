package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// Coverage tests for cmd/agent/websocket_agent_domain_routing.go
//
// This file shells out exclusively through swappable package-level vars
// (execCommand, writeFileWithSudo, readFileWithSudo, mkdirWithSudo). These
// tests swap those vars to canned commands / stubs so the exec + parse paths
// run without touching real iptables/ip/ipset/dnsmasq binaries or the network.
//
// CRITICAL: all swapped vars are process-globals. NONE of these tests call
// t.Parallel(); every swap is restored via t.Cleanup so `go test -race` stays
// clean. Goroutine-spawning paths (startDomainResolver / startIpsetBridge with
// active domain groups) are deliberately NOT exercised with live groups, so no
// background goroutine can read execCommand after the swap is restored.
//
// Every top-level identifier is prefixed "Uc5DomRoute" to avoid collisions with
// the many other *_ultracov_test.go files in this package.
// ============================================================================

// uc5domrouteRoute is a single command-output route: if the joined "name args"
// string contains .contains, return .out (exit 0) or a failing command.
type uc5domrouteRoute struct {
	contains string
	out      string
	fail     bool
}

// uc5domrouteHandler builds an execCommand handler that matches the joined
// command string against routes in order; unmatched commands succeed with empty
// output (so existence -C/Run checks pass and parsers see nothing).
func uc5domrouteHandler(routes ...uc5domrouteRoute) func(string, []string) *exec.Cmd {
	return func(name string, args []string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		for _, r := range routes {
			if strings.Contains(j, r.contains) {
				if r.fail {
					return exec.Command("false")
				}
				return exec.Command("printf", "%s", r.out)
			}
		}
		return exec.Command("printf", "%s", "")
	}
}

// uc5domrouteSwapExec installs h as execCommand and restores it on cleanup.
func uc5domrouteSwapExec(t *testing.T, h func(string, []string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return h(name, args) }
}

// uc5domrouteSwapWrite swaps writeFileWithSudo and restores it on cleanup.
func uc5domrouteSwapWrite(t *testing.T, fn func(string, []byte, os.FileMode) error) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = fn
}

// uc5domrouteSwapRead swaps readFileWithSudo and restores it on cleanup.
func uc5domrouteSwapRead(t *testing.T, fn func(string) ([]byte, error)) {
	t.Helper()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = fn
}

// uc5domrouteSwapMkdir swaps mkdirWithSudo and restores it on cleanup.
func uc5domrouteSwapMkdir(t *testing.T, fn func(string, os.FileMode) error) {
	t.Helper()
	orig := mkdirWithSudo
	t.Cleanup(func() { mkdirWithSudo = orig })
	mkdirWithSudo = fn
}

// uc5domrouteAgent builds a minimal agent with a large buffered priority channel
// so sendMessage always takes its success branch.
func uc5domrouteAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "uc5-agent"},
		prioritySendCh: make(chan []byte, 512),
	}
}

// uc5domrouteDrain reads all currently-buffered priority messages and returns
// their Type fields (non-blocking).
func uc5domrouteDrain(w *WebSocketAgent) []string {
	var types []string
	for {
		select {
		case b := <-w.prioritySendCh:
			var m GatewayMessage
			_ = json.Unmarshal(b, &m)
			types = append(types, m.Type)
		default:
			return types
		}
	}
}

// uc5domrouteHasType reports whether want is present in types.
func uc5domrouteHasType(types []string, want string) bool {
	for _, tp := range types {
		if tp == want {
			return true
		}
	}
	return false
}

// uc5domrouteResetState clears the mutable maps of the package-global drState so
// tests don't interfere with each other. It does NOT touch running/stopChan (no
// test starts the resolver/bridge goroutines).
func uc5domrouteResetState() {
	drState.mu.Lock()
	drState.resolvedIPs = make(map[int]map[string]map[string]bool)
	drState.ipsetBridgeIPs = make(map[string]map[string]bool)
	drState.ipsetToTable = make(map[string]string)
	drState.ipsetDomains = make(map[string][]string)
	drState.tableExitInfo = make(map[string]tableExitEntry)
	drState.mu.Unlock()
}

// uc5domrouteInvalidateRuleCache forces getDomainRoutingRuleCache to refresh.
func uc5domrouteInvalidateRuleCache() {
	domainRoutingRuleCache.mu.Lock()
	domainRoutingRuleCache.rules = nil
	domainRoutingRuleCache.age = time.Time{}
	domainRoutingRuleCache.mu.Unlock()
}

// ---------------------------------------------------------------------------
// Pure helpers (no swaps needed)
// ---------------------------------------------------------------------------

func TestUc5DomRouteMarkHelpers(t *testing.T) {
	cases := map[int]string{
		0:   "0x80000000",
		5:   "0x80000005",
		255: "0x800000ff",
		256: "0x80000000", // 256 & 0xFF == 0
	}
	for gid, want := range cases {
		if got := domainRoutingMarkHex(gid); got != want {
			t.Errorf("domainRoutingMarkHex(%d)=%s want %s", gid, got, want)
		}
	}
	if got := domainRoutingMarkMaskHex(); got != "0x800000ff" {
		t.Errorf("domainRoutingMarkMaskHex()=%s want 0x800000ff", got)
	}
}

func TestUc5DomRouteIpToSubnet(t *testing.T) {
	w := uc5domrouteAgent()
	cases := []struct {
		ip, prefix, want string
	}{
		{"10.100.10.5", "24", "10.100.10.0/24"},
		{"10.8.0.7", "32", "10.8.0.0/24"},         // /32 widened to /24
		{"10.100.255.5", "31", "10.100.255.4/31"}, // real network masking
		{"1.2.3", "24", ""},                       // not 4 octets
		{"1.2.3.4", "40", ""},                     // prefix out of range
		{"1.2.3.4", "abc", ""},                    // non-numeric prefix
	}
	for _, c := range cases {
		if got := w.ipToSubnet(c.ip, c.prefix); got != c.want {
			t.Errorf("ipToSubnet(%s,%s)=%q want %q", c.ip, c.prefix, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// Default-gateway / exit-gateway resolution
// ---------------------------------------------------------------------------

func TestUc5DomRouteGetSystemDefaultGateway(t *testing.T) {
	w := uc5domrouteAgent()

	// Success
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show default", out: "default via 192.0.2.1 dev eth0\n"},
	))
	gw, dev, err := w.getSystemDefaultGateway()
	if err != nil || gw != "192.0.2.1" || dev != "eth0" {
		t.Fatalf("success: gw=%q dev=%q err=%v", gw, dev, err)
	}

	// Empty output -> error
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show default", out: ""},
	))
	if _, _, err := w.getSystemDefaultGateway(); err == nil {
		t.Fatalf("empty output should error")
	}

	// Unparseable (no via/dev) -> error
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show default", out: "default scope link\n"},
	))
	if _, _, err := w.getSystemDefaultGateway(); err == nil {
		t.Fatalf("unparseable output should error")
	}

	// Command failure -> error
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show default", fail: true},
	))
	if _, _, err := w.getSystemDefaultGateway(); err == nil {
		t.Fatalf("command failure should error")
	}
}

func TestUc5DomRouteResolveExitGateway(t *testing.T) {
	w := uc5domrouteAgent()

	// default protocol -> uses getSystemDefaultGateway
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show default", out: "default via 10.0.0.1 dev eth0\n"},
	))
	gw, dev, err := w.resolveDomainRoutingExitGateway(DomainRoutingSyncGroupAgent{ExitProtocol: "default"})
	if err != nil || gw != "10.0.0.1" || dev != "eth0" {
		t.Fatalf("default proto: gw=%q dev=%q err=%v", gw, dev, err)
	}

	// unsupported protocol -> error (no exec needed)
	uc5domrouteSwapExec(t, uc5domrouteHandler())
	if _, _, err := w.resolveDomainRoutingExitGateway(DomainRoutingSyncGroupAgent{ExitProtocol: "nope"}); err == nil {
		t.Fatalf("unsupported protocol should error")
	}

	// ipsec protocol -> falls through to computed gateway; veth link checks run
	gw, dev, err = w.resolveDomainRoutingExitGateway(DomainRoutingSyncGroupAgent{
		ExitProtocol: "ipsec", ExitID: 3, GroupName: "streaming",
	})
	if err != nil || gw == "" || dev == "" {
		t.Fatalf("ipsec proto: gw=%q dev=%q err=%v", gw, dev, err)
	}
}

// ---------------------------------------------------------------------------
// Routing table setup
// ---------------------------------------------------------------------------

func TestUc5DomRouteSetupDomainRoutingTable(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	group := DomainRoutingSyncGroupAgent{ExitProtocol: "default", ID: 1}

	// Error path: exit device does not exist yet.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show default", out: "default via 10.0.0.1 dev eth0\n"},
		uc5domrouteRoute{contains: "link show eth0", fail: true},
	))
	if err := w.setupDomainRoutingTable(group, "501"); err == nil ||
		!strings.Contains(err.Error(), "does not exist yet") {
		t.Fatalf("expected 'does not exist yet' error, got %v", err)
	}

	// Success path: device exists, route added and verified.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show default", out: "default via 10.0.0.1 dev eth0\n"},
		uc5domrouteRoute{contains: "route show table 501 default", out: "default via 10.0.0.1 dev eth0\n"},
		uc5domrouteRoute{contains: "route show table main", out: "10.20.0.0/24 dev eth1 scope link\n"},
	))
	if err := w.setupDomainRoutingTable(group, "501"); err != nil {
		t.Fatalf("success path errored: %v", err)
	}
	drState.mu.Lock()
	_, ok := drState.tableExitInfo["501"]
	drState.mu.Unlock()
	if !ok {
		t.Fatalf("tableExitInfo not recorded for table 501")
	}
}

func TestUc5DomRouteCopyLocalRoutes(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show table main", out: "" +
			"default via 10.0.0.1 dev eth0\n" +
			"10.20.0.0/24 dev eth1 proto kernel scope link src 10.20.0.5\n" +
			"10.30.0.0/24 via 10.20.0.1 dev eth1 metric 100\n" +
			"172.16.0.0/24 dev v0-1 scope link\n" + // overlay veth: skipped
			"192.168.5.0/24 dev eth2 linkdown\n"}, // linkdown: skipped
	))
	// Should not panic; exercises the parse + add loop.
	w.copyLocalRoutesToDomainRoutingTable("501", "v0-9")
}

// ---------------------------------------------------------------------------
// ipset management
// ---------------------------------------------------------------------------

func TestUc5DomRouteEnsureIpset(t *testing.T) {
	w := uc5domrouteAgent()

	// Fast path: set already exists (`ipset list -name` succeeds).
	uc5domrouteSwapExec(t, uc5domrouteHandler())
	if err := w.ensureDomainRoutingIpset(1); err != nil {
		t.Fatalf("fast path errored: %v", err)
	}

	// Create path: list -name fails -> create succeeds.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-name", fail: true},
	))
	if err := w.ensureDomainRoutingIpset(2); err != nil {
		t.Fatalf("create path errored: %v", err)
	}

	// Create failure -> error.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-name", fail: true},
		uc5domrouteRoute{contains: "create dr-3", fail: true},
	))
	if err := w.ensureDomainRoutingIpset(3); err == nil {
		t.Fatalf("create failure should error")
	}
}

func TestUc5DomRouteAddDelIpsetIP(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler())

	if err := w.addIPToDomainRoutingIpset("", 1); err == nil {
		t.Fatalf("empty ip should error")
	}
	if err := w.addIPToDomainRoutingIpset("not-an-ip", 1); err == nil {
		t.Fatalf("invalid ip should error")
	}
	if err := w.addIPToDomainRoutingIpset("1.2.3.4/32", 1); err != nil {
		t.Fatalf("valid ip errored: %v", err)
	}

	// add failure -> error
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "add dr-1", fail: true},
	))
	if err := w.addIPToDomainRoutingIpset("9.9.9.9", 1); err == nil {
		t.Fatalf("add failure should error")
	}

	// del: invalid silently ignored, valid runs
	uc5domrouteSwapExec(t, uc5domrouteHandler())
	w.delIPFromDomainRoutingIpset("bad", 1)
	w.delIPFromDomainRoutingIpset("1.2.3.4", 1)
}

// ---------------------------------------------------------------------------
// fwmark infra
// ---------------------------------------------------------------------------

func TestUc5DomRouteFwmarkInfra(t *testing.T) {
	w := uc5domrouteAgent()

	// Add path: mangle -C fails (add), fwmark rule absent (add).
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-C PREROUTING", fail: true},
		uc5domrouteRoute{contains: "rule show priority 750", out: ""},
	))
	if err := w.ensureDomainRoutingFwmarkInfra(1, "domain_route_1"); err != nil {
		t.Fatalf("add path errored: %v", err)
	}

	// mangle add failure -> error.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-C PREROUTING", fail: true},
		uc5domrouteRoute{contains: "-A PREROUTING", fail: true},
	))
	if err := w.ensureDomainRoutingFwmarkInfra(2, "domain_route_2"); err == nil {
		t.Fatalf("mangle add failure should error")
	}

	// Idempotent path: everything already exists (default success).
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750",
			out: "750:\tfrom all fwmark 0x80000004/0x800000ff lookup domain_route_4\n"},
	))
	if err := w.ensureDomainRoutingFwmarkInfra(4, "domain_route_4"); err != nil {
		t.Fatalf("idempotent path errored: %v", err)
	}

	// removeDomainRoutingFwmarkInfra: just runs.
	uc5domrouteSwapExec(t, uc5domrouteHandler())
	w.removeDomainRoutingFwmarkInfra(1, "domain_route_1")
}

func TestUc5DomRouteFwmarkRuleExists(t *testing.T) {
	w := uc5domrouteAgent()
	mark := domainRoutingMarkHex(1)
	mask := domainRoutingMarkMaskHex()

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750",
			out: "750:\tfrom all fwmark " + mark + "/" + mask + " lookup domain_route_1\n"},
	))
	if !w.domainRoutingFwmarkRuleExists(mark, mask, "domain_route_1") {
		t.Fatalf("expected fwmark rule to be found")
	}

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750", out: "750:\tfrom all lookup other\n"},
	))
	if w.domainRoutingFwmarkRuleExists(mark, mask, "domain_route_1") {
		t.Fatalf("expected fwmark rule NOT found")
	}

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750", fail: true},
	))
	if w.domainRoutingFwmarkRuleExists(mark, mask, "domain_route_1") {
		t.Fatalf("command failure should return false")
	}
}

// ---------------------------------------------------------------------------
// ip rule cache + CIDR rule management
// ---------------------------------------------------------------------------

func TestUc5DomRouteIPRuleCacheAndEnsure(t *testing.T) {
	w := uc5domrouteAgent()

	// Populate cache from a listing containing one CIDR rule.
	uc5domrouteInvalidateRuleCache()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750",
			out: "750:\tfrom all to 1.2.3.0/24 lookup domain_route_1\n"},
	))
	if !w.domainRoutingIPRuleExists("1.2.3.0/24", "domain_route_1") {
		t.Fatalf("expected existing rule to be found via cache")
	}
	// ensure existing rule -> no-op success
	if err := w.ensureDomainRoutingIPRule("1.2.3.0/24", "domain_route_1"); err != nil {
		t.Fatalf("ensure existing rule errored: %v", err)
	}

	// Add path: empty cache -> rule absent -> add succeeds.
	uc5domrouteInvalidateRuleCache()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750", out: ""},
	))
	if err := w.ensureDomainRoutingIPRule("5.6.7.0/24", "domain_route_1"); err != nil {
		t.Fatalf("add path errored: %v", err)
	}

	// Add failure path.
	uc5domrouteInvalidateRuleCache()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750", out: ""},
		uc5domrouteRoute{contains: "rule add to", fail: true},
	))
	if err := w.ensureDomainRoutingIPRule("8.8.8.0/24", "domain_route_1"); err == nil {
		t.Fatalf("add failure should error")
	}
}

func TestUc5DomRouteRemoveRules(t *testing.T) {
	w := uc5domrouteAgent()
	listOut := "" +
		"750:\tfrom all to 9.9.9.0/24 lookup domain_route_1\n" +
		"750:\tfrom all to 8.8.8.8 lookup domain_route_1\n"

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750", out: listOut},
	))
	// stale CIDR removed, bare IP preserved (just exercises the parse/branches)
	w.removeStaleIPRules("domain_route_1", []string{"1.1.1.0/24"})
	w.removeAllDomainRoutingIPRules("domain_route_1")
	w.removeDomainRoutingIPRule("9.9.9.0/24", "domain_route_1")
}

func TestUc5DomRouteCleanupLegacyPerIPRules(t *testing.T) {
	w := uc5domrouteAgent()
	listOut := "" +
		"750:\tfrom all to 8.8.8.8 lookup domain_route_1\n" + // bare /32 -> delete
		"750:\tfrom all to 1.2.3.0/24 lookup domain_route_1\n" + // CIDR -> preserve
		"750:\tfrom all fwmark 0x80000001/0x800000ff lookup domain_route_1\n" + // fwmark -> skip
		"750:\tfrom all to 7.7.7.7 lookup other_table\n" // non-domain table -> skip
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750", out: listOut},
	))
	w.cleanupLegacyPerIPDomainRoutingRules()
}

func TestUc5DomRouteCleanupLegacyArtifacts(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		// priority-800 listing empty -> loop breaks immediately
		uc5domrouteRoute{contains: "rule show priority 800", out: ""},
	))
	w.cleanupLegacyDomainRoutingArtifacts()
}

func TestUc5DomRouteCleanupAllDoHRules(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "iptables -S FORWARD",
			out: "-A FORWARD -p tcp --dport 443 -j DROP\n-A FORWARD -j ACCEPT\n"},
		uc5domrouteRoute{contains: "ip6tables -S FORWARD",
			out: "-A FORWARD -p tcp --dport 443 -j DROP\n"},
	))
	w.cleanupAllDoHRules()
}

// ---------------------------------------------------------------------------
// dnsmasq ipset config
// ---------------------------------------------------------------------------

func TestUc5DomRouteConfigureDnsmasqIpsets(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()

	var wrote string
	uc5domrouteSwapWrite(t, func(path string, data []byte, _ os.FileMode) error {
		wrote = path
		return nil
	})

	// Active group with domains -> ipset created + config + restart.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "which ipset", out: "/usr/sbin/ipset\n"},
	))
	w.configureDnsmasqIpsets([]DomainRoutingSyncGroupAgent{
		{ID: 5, GroupName: "streaming", Enabled: true, Domains: []string{"*.netflix.com", "example.com"}},
	})
	if !strings.Contains(wrote, "privycs-domain-routing.conf") {
		t.Fatalf("expected dnsmasq config write, got %q", wrote)
	}
	drState.mu.Lock()
	_, mapped := drState.ipsetToTable["dr-5"]
	drState.mu.Unlock()
	if !mapped {
		t.Fatalf("ipsetToTable mapping not registered for dr-5")
	}

	// No active groups -> empty config path.
	wrote = ""
	w.configureDnsmasqIpsets(nil)
	if !strings.Contains(wrote, "privycs-domain-routing.conf") {
		t.Fatalf("expected empty-config write, got %q", wrote)
	}
}

// ---------------------------------------------------------------------------
// ipset scan + learned-IP reporting
// ---------------------------------------------------------------------------

func TestUc5DomRouteScanIpsets(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	drState.mu.Lock()
	drState.ipsetToTable["dr-1"] = "domain_route_1"
	drState.mu.Unlock()

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "ipset list dr-1 -output save",
			out: "create dr-1 hash:ip\nadd dr-1 1.2.3.4\nadd dr-1 5.6.7.8\nadd dr-1 not-an-ip\n"},
	))
	w.scanIpsetsAndCreateRules()

	drState.mu.Lock()
	got := drState.ipsetBridgeIPs["dr-1"]
	drState.mu.Unlock()
	if len(got) != 2 || !got["1.2.3.4"] || !got["5.6.7.8"] {
		t.Fatalf("expected 2 parsed IPs, got %v", got)
	}
}

func TestUc5DomRouteReportLearnedIPs(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()

	// Empty -> no message.
	w.reportLearnedIPsToGateway()
	if len(uc5domrouteDrain(w)) != 0 {
		t.Fatalf("empty state should send no message")
	}

	drState.mu.Lock()
	drState.ipsetBridgeIPs["dr-6"] = map[string]bool{"1.2.3.4": true}
	drState.mu.Unlock()
	w.reportLearnedIPsToGateway()
	if !uc5domrouteHasType(uc5domrouteDrain(w), "domain_routing_learned_ips") {
		t.Fatalf("expected domain_routing_learned_ips message")
	}
}

func TestUc5DomRouteEnsureDefaultRoutes(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	drState.mu.Lock()
	drState.tableExitInfo["501"] = tableExitEntry{GatewayIP: "10.0.0.1", VethDev: "v0-1"}
	drState.tableExitInfo["502"] = tableExitEntry{GatewayIP: "10.0.0.2", VethDev: "v0-2"}
	drState.mu.Unlock()

	// 501: default missing but veth present -> repaired.
	// 502: default present -> skipped.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show table 502 default", out: "default via 10.0.0.2 dev v0-2\n"},
		uc5domrouteRoute{contains: "route show table 501 default", out: ""},
		uc5domrouteRoute{contains: "link show v0-1", out: "1: v0-1\n"},
	))
	w.ensureRoutingTableDefaultRoutes()
}

func TestUc5DomRouteProactiveResolveEmpty(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	// No tracked domains -> returns without DNS.
	w.proactiveResolve()
}

// ---------------------------------------------------------------------------
// device / subnet detection
// ---------------------------------------------------------------------------

func TestUc5DomRouteGetIPSecOutDevice(t *testing.T) {
	w := uc5domrouteAgent()

	// Method 1: xfrm state + addr show.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "xfrm state list", out: "src 192.0.2.5 dst 198.51.100.9\n\tproto esp\n"},
		uc5domrouteRoute{contains: "addr show to 192.0.2.5", out: "5: eth0    inet 192.0.2.5/24 scope global eth0\n"},
	))
	if dev := w.getIPSecOutDevice(); dev != "eth0" {
		t.Fatalf("method1: got %q want eth0", dev)
	}

	// Method 2: fallback via route get 8.8.8.8.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "xfrm state list", out: ""},
		uc5domrouteRoute{contains: "route get 8.8.8.8", out: "8.8.8.8 via 192.0.2.1 dev eth1 src 192.0.2.5\n"},
	))
	if dev := w.getIPSecOutDevice(); dev != "eth1" {
		t.Fatalf("method2: got %q want eth1", dev)
	}

	// Nothing found -> empty.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "xfrm state list", out: ""},
		uc5domrouteRoute{contains: "route get 8.8.8.8", out: ""},
	))
	if dev := w.getIPSecOutDevice(); dev != "" {
		t.Fatalf("empty: got %q want ''", dev)
	}
}

func TestUc5DomRouteDetectDnsmasqIPv6(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-6 -o addr show scope global", out: "" +
			"3: wg0    inet6 fd00::1/64 scope global\n" + // wg skipped
			"2: eth0    inet6 2001:db8::5/64 scope global\n"},
	))
	if got := w.detectDnsmasqIPv6(); got != "2001:db8::5" {
		t.Fatalf("got %q want 2001:db8::5", got)
	}

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-6 -o addr show scope global", fail: true},
	))
	if got := w.detectDnsmasqIPv6(); got != "" {
		t.Fatalf("failure should return ''")
	}
}

func TestUc5DomRouteDetectVPNSubnets(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-4 -o addr show", out: "" +
			"3: wg0    inet 10.100.10.1/24 brd 10.100.10.255 scope global wg0\n" +
			"4: tun0   inet 10.8.0.1/24 scope global tun0\n" +
			"2: eth0   inet 192.0.2.5/24 scope global eth0\n"},
		uc5domrouteRoute{contains: "swanctl --list-pools", out: "pool1 10.100.126.0 0 / 0 / 253\n"},
	))
	subnets := w.detectVPNSubnets()
	if len(subnets) == 0 {
		t.Fatalf("expected VPN subnets, got none")
	}
}

func TestUc5DomRouteDetectIPSecPoolSubnets(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "swanctl --list-pools", out: "" +
			"pool4 10.100.126.0 1 / 0 / 253\n" +
			"pool6 fd00:abcd:: 0 / 0 / 70000\n"},
	))
	subnets := w.detectIPSecPoolSubnets()
	var hasV4, hasV6 bool
	for _, s := range subnets {
		if s == "10.100.126.0/24" {
			hasV4 = true
		}
		if strings.HasPrefix(s, "fd00:abcd::/") {
			hasV6 = true
		}
	}
	if !hasV4 || !hasV6 {
		t.Fatalf("expected v4+v6 pool subnets, got %v", subnets)
	}
}

// ---------------------------------------------------------------------------
// local DNS target IP + stale DNAT
// ---------------------------------------------------------------------------

func TestUc5DomRouteGetLocalDNSTargetIP(t *testing.T) {
	w := uc5domrouteAgent()

	// A private IP is available on an interface.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "addr show", out: "3: wg0    inet 10.8.0.1/24 scope global wg0\n"},
	))
	if got := w.getLocalDNSTargetIP(); got != "10.8.0.1" {
		t.Fatalf("got %q want 10.8.0.1", got)
	}

	// Only public IPs -> empty (public never selected).
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "addr show", out: "2: eth0    inet 203.0.113.5/24 scope global eth0\n"},
	))
	if got := w.getLocalDNSTargetIP(); got != "" {
		t.Fatalf("public-only should return '', got %q", got)
	}
}

func TestUc5DomRouteFirstPrivateInetOnIface(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "addr show eth1", out: "5: eth1    inet 10.20.0.5/24 scope global eth1\n"},
	))
	if got := w.firstPrivateInetOnIface("eth1"); got != "10.20.0.5" {
		t.Fatalf("got %q want 10.20.0.5", got)
	}
	// Empty output -> "".
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "addr show eth1", out: ""},
	))
	if got := w.firstPrivateInetOnIface("eth1"); got != "" {
		t.Fatalf("empty should return ''")
	}
}

func TestUc5DomRouteRemoveStalePublicDNAT(t *testing.T) {
	w := uc5domrouteAgent()

	// Public IP present -> stale-delete loop runs.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-4 -o addr show eth0", out: "2: eth0    inet 203.0.113.5/24 scope global eth0\n"},
		uc5domrouteRoute{contains: "-D PREROUTING", fail: true}, // break inner loop quickly
	))
	w.removeStalePublicDNSDNAT("10.8.0.0/24", "10.8.0.1")

	// Private IP on eth0 -> early return.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-4 -o addr show eth0", out: "2: eth0    inet 10.0.0.5/24 scope global eth0\n"},
	))
	w.removeStalePublicDNSDNAT("10.8.0.0/24", "10.8.0.1")
}

func TestUc5DomRouteDiscoverInternalDNSServers(t *testing.T) {
	w := uc5domrouteAgent()

	// From ss output.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "ss -tulnp", out: "udp UNCONN 0 0 10.0.0.53:53 0.0.0.0:* users:((dnsmasq))\n"},
	))
	if got := w.discoverInternalDNSServers(); len(got) != 1 || got[0] != "10.0.0.53" {
		t.Fatalf("ss path: got %v want [10.0.0.53]", got)
	}

	// ss empty -> resolv.conf fallback.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "ss -tulnp", out: ""},
		uc5domrouteRoute{contains: "cat /etc/resolv.conf", out: "nameserver 10.0.0.1\nnameserver 127.0.0.1\n"},
	))
	if got := w.discoverInternalDNSServers(); len(got) != 1 || got[0] != "10.0.0.1" {
		t.Fatalf("resolv path: got %v want [10.0.0.1]", got)
	}
}

// ---------------------------------------------------------------------------
// IPSec pool DNS config
// ---------------------------------------------------------------------------

func TestUc5DomRouteEnsureIPSecPoolDNSConfig(t *testing.T) {
	w := uc5domrouteAgent()
	var wrote string
	uc5domrouteSwapWrite(t, func(path string, data []byte, _ os.FileMode) error {
		wrote = path
		return nil
	})
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "grep -rl", out: "/etc/swanctl/conf.d/a.conf\n"},
		uc5domrouteRoute{contains: "cat /etc/swanctl/conf.d/a.conf",
			out: "conn a {\n        pools = p\n        dns = 9.9.9.9\n    }\n"},
	))
	w.ensureIPSecPoolDNSConfig("10.0.0.53")
	if !strings.Contains(wrote, "a.conf") {
		t.Fatalf("expected conf write, got %q", wrote)
	}
}

// ---------------------------------------------------------------------------
// DNS firewall + resolver-discovery block + FD limit
// ---------------------------------------------------------------------------

func TestUc5DomRouteEnsureDNSFirewallProtection(t *testing.T) {
	w := uc5domrouteAgent()
	// All -C checks fail so every rule is (attempted to be) added.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-C INPUT", fail: true},
	))
	w.ensureDNSFirewallProtection()
}

func TestUc5DomRouteEnsureResolverDiscoveryBlocked(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapWrite(t, func(path string, data []byte, _ os.FileMode) error { return nil })
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "restart dnsmasq", out: ""},
	))
	// os.ReadFile of the real conf path may hit either the already-present
	// (early-return) branch or the write branch depending on the host; both are
	// exercised safely. Just verify it doesn't panic.
	w.ensureDNSResolverDiscoveryBlocked()
}

func TestUc5DomRouteEnsureDnsmasqFDLimit(t *testing.T) {
	// Already-configured -> early return, no write.
	uc5domrouteSwapRead(t, func(string) ([]byte, error) {
		return []byte("[Service]\nLimitNOFILE=65535\n"), nil
	})
	wrote := false
	uc5domrouteSwapWrite(t, func(string, []byte, os.FileMode) error { wrote = true; return nil })
	uc5domrouteSwapMkdir(t, func(string, os.FileMode) error { return nil })
	uc5domrouteSwapExec(t, uc5domrouteHandler())
	ensureDnsmasqFDLimit()
	if wrote {
		t.Fatalf("already-configured path should not write")
	}

	// Needs configuration -> mkdir + write + reload + restart.
	uc5domrouteSwapRead(t, func(string) ([]byte, error) { return nil, os.ErrNotExist })
	wrote = false
	uc5domrouteSwapWrite(t, func(string, []byte, os.FileMode) error { wrote = true; return nil })
	ensureDnsmasqFDLimit()
	if !wrote {
		t.Fatalf("unconfigured path should write override")
	}
}

// ---------------------------------------------------------------------------
// DNS interception rules
// ---------------------------------------------------------------------------

func TestUc5DomRouteCleanupLegacyDNSInterceptionRules(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-C PREROUTING", fail: true}, // REDIRECT absent -> break
		uc5domrouteRoute{contains: "rule show from", out: ""},   // no legacy ip rule
	))
	w.cleanupLegacyDNSInterceptionRules("10.8.0.0/24")
}

func TestUc5DomRouteEnsureDNSInterceptionDNAT(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-4 -o addr show eth0", out: "2: eth0 inet 10.0.0.5/24 scope global eth0\n"}, // private -> removeStale early-return
		uc5domrouteRoute{contains: "-C PREROUTING", fail: true},                                                 // DNAT absent -> add
		uc5domrouteRoute{contains: "-6 -o addr show scope global", out: ""},                                     // no v6 -> skip v6 DNAT
		uc5domrouteRoute{contains: "rule show from", out: ""},
	))
	w.ensureDNSInterceptionDNAT("10.8.0.0/24", "10.0.0.5")
}

func TestUc5DomRouteEnsureVPNSubnetRoutesInTable100(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "-4 -o addr show", out: "" +
			"3: wg0 inet 10.100.10.1/24 scope global wg0\n" +
			"7: wg_FSN inet 10.255.0.4/31 scope global wg_FSN\n"},
		uc5domrouteRoute{contains: "-6 -o addr show scope global", out: ""},
		uc5domrouteRoute{contains: "route show table 100", out: ""}, // routes missing -> add
		uc5domrouteRoute{contains: "route show table main dev wg_FSN", out: "10.104.113.0/24 dev wg_FSN scope link\n"},
		uc5domrouteRoute{contains: "swanctl --list-pools", out: "pool4 10.100.126.0 1 / 0 / 253\n"},
		uc5domrouteRoute{contains: "xfrm state list", out: "src 192.0.2.5 dst 198.51.100.9\n"},
		uc5domrouteRoute{contains: "addr show to 192.0.2.5", out: "2: eth0 inet 192.0.2.5/24 scope global eth0\n"},
	))
	w.ensureVPNSubnetRoutesInTable100()
}

// ---------------------------------------------------------------------------
// Conntrack discovery + domain resolution
// ---------------------------------------------------------------------------

func TestUc5DomRouteDiscoverIPsViaConntrack(t *testing.T) {
	w := uc5domrouteAgent()

	// No IPSec subnets -> early return.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "swanctl --list-pools", out: ""},
	))
	if got := w.discoverIPsViaConntrack(DomainRoutingSyncGroupAgent{Domains: []string{"*.nflxvideo.net"}}); len(got) != 0 {
		t.Fatalf("no ipsec subnets should discover nothing")
	}

	// With subnets + conntrack output; reverse DNS to 127.0.0.1:53 fails fast.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "swanctl --list-pools", out: "pool4 10.100.126.0 1 / 0 / 253\n"},
		uc5domrouteRoute{contains: "conntrack -L", out: "tcp 6 ESTABLISHED src=10.100.126.5 dst=203.0.113.9 dport=443\n"},
		uc5domrouteRoute{contains: "route get 203.0.113.9", out: "203.0.113.9 via 192.0.2.1 dev eth0\n"},
	))
	got := w.discoverIPsViaConntrack(DomainRoutingSyncGroupAgent{ID: 1, Domains: []string{"*.nflxvideo.net"}})
	if len(got) != 0 {
		t.Fatalf("reverse DNS should not resolve in test env, got %v", got)
	}
}

func TestUc5DomRouteResolveDomains(t *testing.T) {
	w := uc5domrouteAgent()
	// No execCommand involved; resolves against 127.0.0.1:53 (may or may not be
	// up in the test env). Exercises the wildcard-strip + parse loop either way.
	_ = w.resolveDomainRoutingDomains([]string{"*.example.com", ""})
	_ = w.resolveDomainRoutingDomainsGrouped([]string{"example.com", "  "})
}

// ---------------------------------------------------------------------------
// Stale-group cleanup
// ---------------------------------------------------------------------------

func TestUc5DomRouteCleanupStaleGroups(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750",
			out: "750:\tfrom all fwmark 0x80000009/0x800000ff lookup domain_route_9\n"},
	))
	// group 9 not in current set -> removeDomainRoutingGroupFull(9) runs.
	w.cleanupStaleDomainRoutingGroups(nil)
}

func TestUc5DomRouteRemoveGroupFull(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	drState.mu.Lock()
	drState.ipsetToTable["dr-3"] = "domain_route_3"
	drState.tableExitInfo["503"] = tableExitEntry{GatewayIP: "10.0.0.1", VethDev: "v0-3"}
	drState.mu.Unlock()

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "rule show priority 750", out: ""},
	))
	w.removeDomainRoutingGroupFull(3)

	drState.mu.Lock()
	_, stillMapped := drState.ipsetToTable["dr-3"]
	_, stillExit := drState.tableExitInfo["503"]
	drState.mu.Unlock()
	if stillMapped || stillExit {
		t.Fatalf("group state not cleaned up: mapped=%v exit=%v", stillMapped, stillExit)
	}
}

// ---------------------------------------------------------------------------
// applyDomainRoutingGroup error result
// ---------------------------------------------------------------------------

func TestUc5DomRouteApplyGroupSetupError(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	// Unsupported exit protocol -> setup fails -> error result (no retry).
	uc5domrouteSwapExec(t, uc5domrouteHandler())
	res := w.applyDomainRoutingGroup(DomainRoutingSyncGroupAgent{ID: 42, GroupName: "bad", ExitProtocol: "bogus"})
	if ok, _ := res["success"].(bool); ok {
		t.Fatalf("expected success=false for unsupported protocol, got %v", res)
	}
	if _, hasErr := res["error"]; !hasErr {
		t.Fatalf("expected error in result, got %v", res)
	}
}

// ---------------------------------------------------------------------------
// sendDomainRoutingAck
// ---------------------------------------------------------------------------

func TestUc5DomRouteSendAck(t *testing.T) {
	w := uc5domrouteAgent()
	w.sendDomainRoutingAck(false, "boom", nil)
	w.sendDomainRoutingAck(true, "", []map[string]interface{}{{"group_id": 1}})
	types := uc5domrouteDrain(w)
	if len(types) != 2 || !uc5domrouteHasType(types, "domain_routing_ack") {
		t.Fatalf("expected 2 ack messages, got %v", types)
	}
}

// ---------------------------------------------------------------------------
// Full sync (no goroutine paths: CIDR-only group, no domains/DNS-intercept)
// ---------------------------------------------------------------------------

func TestUc5DomRouteHandleSync(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	uc5domrouteInvalidateRuleCache()
	uc5domrouteSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show default", out: "default via 10.0.0.1 dev eth0\n"},
		uc5domrouteRoute{contains: "route show table 500 default", out: "default via 10.0.0.1 dev eth0\n"},
		uc5domrouteRoute{contains: "route show table main", out: "10.20.0.0/24 dev eth1 scope link\n"},
		uc5domrouteRoute{contains: "rule show priority 750", out: ""},
		uc5domrouteRoute{contains: "rule show priority 800", out: ""},
		uc5domrouteRoute{contains: "which ipset", out: "/usr/sbin/ipset\n"},
	))

	msg := GatewayMessage{
		Type: "domain_routing_sync",
		Data: map[string]interface{}{
			"groups": []interface{}{
				map[string]interface{}{
					"id":                    0,
					"group_name":            "cidr-only",
					"exit_protocol":         "default",
					"exit_id":               0,
					"enabled":               true,
					"cidrs":                 []interface{}{"1.2.3.0/24"},
					"domains":               []interface{}{},
					"dns_intercept_enabled": false,
					"auto_resolve_enabled":  false,
				},
			},
		},
	}
	w.handleDomainRoutingSync(msg)

	if !uc5domrouteHasType(uc5domrouteDrain(w), "domain_routing_ack") {
		t.Fatalf("expected domain_routing_ack after sync")
	}
}

func TestUc5DomRouteHandleSyncMissingGroups(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	// No "groups" field -> immediate failure ack.
	w.handleDomainRoutingSync(GatewayMessage{Type: "domain_routing_sync", Data: map[string]interface{}{}})
	if !uc5domrouteHasType(uc5domrouteDrain(w), "domain_routing_ack") {
		t.Fatalf("expected failure ack for missing groups")
	}
}

// ---------------------------------------------------------------------------
// Domain routing test handler + individual checks
// ---------------------------------------------------------------------------

func TestUc5DomRouteTestChecks(t *testing.T) {
	w := uc5domrouteAgent()

	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show table 500", out: "default via 192.0.2.1 dev eth0\n"},
		uc5domrouteRoute{contains: "rule list", out: "750:\tfrom all to 1.2.3.0/24 lookup domain_route_0\n"},
		uc5domrouteRoute{contains: "ipset list dr-0", out: "Name: dr-0\nType: hash:ip\nMembers:\n1.2.3.4\n"},
	))

	if p, _ := w.testRoutingTableExists(500, "domain_route_0")["passed"].(bool); !p {
		t.Fatalf("testRoutingTableExists should pass")
	}
	if p, _ := w.testIPRuleExists("1.2.3.0/24", "domain_route_0")["passed"].(bool); !p {
		t.Fatalf("testIPRuleExists should pass")
	}
	if p, _ := w.testExitReachable(500)["passed"].(bool); !p {
		t.Fatalf("testExitReachable should pass")
	}
	if p, _ := w.testDnsmasqIpset(0)["passed"].(bool); !p {
		t.Fatalf("testDnsmasqIpset should pass")
	}
	// DNS resolution fails in test env -> reported as warning (passed=true).
	dns := w.testDNSResolution("example.com")
	if p, _ := dns["passed"].(bool); !p {
		t.Fatalf("testDNSResolution should pass (warning) on failure")
	}
}

func TestUc5DomRouteTestChecksFailures(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show table 500", out: ""},
		uc5domrouteRoute{contains: "rule list", out: "750:\tfrom all to 9.9.9.9 lookup other\n"},
		uc5domrouteRoute{contains: "ipset list dr-0", fail: true},
	))
	if p, _ := w.testRoutingTableExists(500, "domain_route_0")["passed"].(bool); p {
		t.Fatalf("empty table should fail")
	}
	if p, _ := w.testIPRuleExists("1.2.3.0/24", "domain_route_0")["passed"].(bool); p {
		t.Fatalf("missing rule should fail")
	}
	if p, _ := w.testExitReachable(500)["passed"].(bool); p {
		t.Fatalf("no route should fail")
	}
	if p, _ := w.testDnsmasqIpset(0)["passed"].(bool); p {
		t.Fatalf("missing ipset should fail")
	}
}

func TestUc5DomRouteTestTraceroute(t *testing.T) {
	w := uc5domrouteAgent()
	// Gateway matches first hop -> passed.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show table 500", out: "default via 10.200.32.98 dev v0-1\n"},
		uc5domrouteRoute{contains: "traceroute", out: " 1  10.200.32.98  0.456 ms\n 2  185.1.2.3  1.0 ms\n"},
	))
	if p, _ := w.testTraceroute("185.1.2.3", 500)["passed"].(bool); !p {
		t.Fatalf("matching first hop should pass")
	}

	// No hops respond -> failed.
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show table 500", out: "default via 10.200.32.98 dev v0-1\n"},
		uc5domrouteRoute{contains: "traceroute", out: " 1  * * *\n"},
	))
	if p, _ := w.testTraceroute("185.1.2.3", 500)["passed"].(bool); p {
		t.Fatalf("no responding hops should fail")
	}
}

func TestUc5DomRouteHandleDomainRoutingTest(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteSwapExec(t, uc5domrouteHandler(
		uc5domrouteRoute{contains: "route show table 500", out: "default via 192.0.2.1 dev eth0\n"},
		uc5domrouteRoute{contains: "rule list", out: "750:\tfrom all to 1.2.3.0/24 lookup domain_route_0\n"},
		uc5domrouteRoute{contains: "ipset list dr-0", out: "Name: dr-0\nMembers:\n1.2.3.4\n"},
	))

	msg := GatewayMessage{
		Type: "domain_routing_test",
		Data: map[string]interface{}{
			"request_id": "req-1",
			"group_id":   float64(0),
			"domains":    []interface{}{"example.com"},
			"cidrs":      []interface{}{"1.2.3.0/24"},
		},
	}
	w.handleDomainRoutingTest(msg)

	types := uc5domrouteDrain(w)
	if !uc5domrouteHasType(types, "domain_routing_test_plan") ||
		!uc5domrouteHasType(types, "domain_routing_test_response") {
		t.Fatalf("expected plan + response messages, got %v", types)
	}
}

// Every reconnect re-sends the domain routing groups. Unchanged ipset
// directives must not restart dnsmasq (which also restarted CoreDNS).
func TestUc5DomRouteConfigureDnsmasqIpsetsUnchangedNoRestart(t *testing.T) {
	w := uc5domrouteAgent()
	uc5domrouteResetState()
	groups := []DomainRoutingSyncGroupAgent{{ID: 7, GroupName: "bank", Enabled: true, Domains: []string{"bank.example"}}}

	var stored string
	uc5domrouteSwapWrite(t, func(path string, data []byte, _ os.FileMode) error {
		stored = string(data)
		return nil
	})
	restarts := 0
	base := uc5domrouteHandler(uc5domrouteRoute{contains: "which ipset", out: "/usr/sbin/ipset\n"})
	uc5domrouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		j := name + " " + strings.Join(args, " ")
		if strings.Contains(j, "systemctl restart dnsmasq") {
			restarts++
		}
		if name == "cat" && len(args) == 1 && strings.HasSuffix(args[0], "privycs-domain-routing.conf") {
			return exec.Command("printf", "%s", stored)
		}
		return base(name, args)
	})

	w.configureDnsmasqIpsets(groups)
	if restarts != 1 || stored == "" {
		t.Fatalf("first apply: restarts=%d written=%v, want 1 restart and a write", restarts, stored != "")
	}
	w.configureDnsmasqIpsets(groups)
	if restarts != 1 {
		t.Fatalf("unchanged directives restarted dnsmasq (restarts=%d)", restarts)
	}
}
