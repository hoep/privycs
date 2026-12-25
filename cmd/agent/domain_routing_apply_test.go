package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// domainRoutingBench answers the commands of the domain routing code. Devices
// decides which exit devices exist, sets collects what went into the ipsets.
type domainRoutingBench struct {
	t        *testing.T
	devices  map[string]bool
	hasRoute map[string]bool // table -> has a default route
	blocked  map[string]bool // table -> has the blocking route
	commands []string
	setsFile string
	answers  map[string]string
}

func newDomainRoutingBench(t *testing.T) (*WebSocketAgent, *domainRoutingBench) {
	t.Helper()
	uc5domrouteResetState()
	uc5domrouteInvalidateRuleCache()
	oldFilled := filledIPSetsFile
	filledIPSetsFile = filepath.Join(t.TempDir(), "filled.json")
	t.Cleanup(func() { filledIPSetsFile = oldFilled })
	b := &domainRoutingBench{t: t, devices: map[string]bool{}, hasRoute: map[string]bool{}, blocked: map[string]bool{}, answers: map[string]string{},
		setsFile: filepath.Join(t.TempDir(), "sets")}
	uc5domrouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		b.commands = append(b.commands, line)
		say := func(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }
		for part, answer := range b.answers {
			if strings.Contains(line, part) {
				if answer == "FAIL" {
					return exec.Command("false")
				}
				return say(answer)
			}
		}
		switch {
		case strings.HasPrefix(line, "ip link show "):
			if !b.devices[args[2]] {
				return exec.Command("false")
			}
		case strings.HasPrefix(line, "ip addr show "):
			return say("    inet 10.200.0.1/30 scope global " + args[2] + "\n")
		case strings.HasPrefix(line, "ip route flush table "):
			delete(b.hasRoute, args[3])
			if !strings.HasSuffix(line, " type unicast") {
				delete(b.blocked, args[3])
			}
		case strings.HasPrefix(line, "ip route replace unreachable default "):
			b.blocked[args[len(args)-1]] = true
		case strings.HasPrefix(line, "ip route add default "):
			b.hasRoute[args[len(args)-1]] = true
		case strings.HasPrefix(line, "ip route show table ") && args[len(args)-1] == "default":
			routes := ""
			if b.hasRoute[args[3]] {
				routes = "default via 10.200.0.2 dev v0-7 \n"
			}
			if b.blocked[args[3]] {
				routes += "unreachable default metric 4294967295 \n"
			}
			return say(routes)
		case strings.HasPrefix(line, "ipset restore"):
			return exec.Command("tee", "-a", b.setsFile)
		case line == "tee "+filledIPSetsFile:
			return exec.Command(name, args...)
		}
		return say("")
	})
	return uc5domrouteAgent(), b
}

func (b *domainRoutingBench) sets() string {
	raw, err := os.ReadFile(b.setsFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		b.t.Fatal(err)
	}
	_ = os.Remove(b.setsFile)
	return string(raw)
}

func (b *domainRoutingBench) ran(part string) bool {
	for _, c := range b.commands {
		if strings.Contains(c, part) {
			return true
		}
	}
	return false
}

func TestDomainRoutingRuleFollowsItsExit(t *testing.T) {
	w, b := newDomainRoutingBench(t)
	b.devices["v0-7"] = true
	b.devices["v0-ovpn-7"] = true
	rule := DomainRoutingSyncGroupAgent{ID: 5, GroupName: "Films", ExitProtocol: "openvpn", ExitID: 7, Enabled: true, Domains: []string{"example.com"}}
	drState.synced = []DomainRoutingSyncGroupAgent{rule}

	w.applyDomainRoutingGroups(drState.synced)
	if ok, _ := drState.results[5]["success"].(bool); !ok {
		t.Fatalf("rule not applied: %v", drState.results[5])
	}
	// The WireGuard exit with the same number must not be used.
	if !b.ran("ip route add default via 10.200.0.2 dev v0-ovpn-7 table 2000000005") {
		t.Fatalf("OpenVPN exit not used:\n%s", strings.Join(b.commands, "\n"))
	}

	// Another exit that is down: nothing may go on leaving through the old one.
	rule.ExitProtocol, rule.ExitID = "wireguard", 8
	drState.synced = []DomainRoutingSyncGroupAgent{rule}
	w.applyDomainRoutingGroups(drState.synced)
	if ok, _ := drState.results[5]["success"].(bool); ok || b.hasRoute["2000000005"] {
		t.Fatalf("the old exit is still in use: %v", drState.results[5])
	}
	if reason, _ := drState.results[5]["error"].(string); !b.blocked["2000000005"] || !strings.Contains(reason, "blocked") {
		t.Fatalf("traffic of a rule without its exit is not blocked: %v", drState.results[5])
	}
	w.reportDomainRoutingResults()
	if types := uc5domrouteDrain(w); !uc5domrouteHasType(types, "domain_routing_ack") {
		t.Fatalf("not reported: %v", types)
	}

	// It is tried again, and reported once it works.
	b.commands = nil
	w.checkDomainRoutingGroups()
	if b.ran("ipset") {
		t.Fatalf("the whole rule is set up again on every try:\n%s", strings.Join(b.commands, "\n"))
	}
	if types := uc5domrouteDrain(w); len(types) != 0 {
		t.Fatalf("reported without news: %v", types)
	}
	b.devices["v0-8"] = true
	w.checkDomainRoutingGroups()
	if ok, _ := drState.results[5]["success"].(bool); !ok || !b.hasRoute["2000000005"] {
		t.Fatalf("not applied after the exit came up: %v", drState.results[5])
	}
	if types := uc5domrouteDrain(w); !uc5domrouteHasType(types, "domain_routing_ack") {
		t.Fatalf("change not reported: %v", types)
	}

	// The exit restarts and takes the route with it.
	delete(b.hasRoute, "2000000005")
	w.checkDomainRoutingGroups()
	if !b.hasRoute["2000000005"] {
		t.Fatal("lost route not put back")
	}
}

// Marking the packets matters as much as the blocking route: without it they
// never get to the table of the rule.
func TestDomainRoutingHeldBackWhileExitsStart(t *testing.T) {
	w, b := newDomainRoutingBench(t)
	b.answers["iptables -t mangle -C"] = "FAIL"
	w.holdBackDomainRoutingTraffic([]map[string]interface{}{{
		"id": 5, "exit_protocol": "wireguard", "exit_id": 7, "auto_resolve_enabled": true,
		"domains": []string{"example.com"}, "cidrs": []string{"203.0.113.0/24"}, "learned_ips": []string{"192.0.2.1"},
	}})
	for _, want := range []string{
		"ip route replace unreachable default metric 4294967295 table 2000000005",
		"--match-set dr-5 dst -j MARK",
		"ip rule add to 203.0.113.0/24 lookup domain_route_5",
	} {
		if !b.ran(want) {
			t.Errorf("missing %q in\n%s", want, strings.Join(b.commands, "\n"))
		}
	}
	if !strings.Contains(b.sets(), "192.0.2.1") {
		t.Error("learned address is not covered")
	}

	// A block that cannot be set must not be reported as one.
	b.answers["ip route replace unreachable"] = "FAIL"
	result := w.applyDomainRoutingGroup(DomainRoutingSyncGroupAgent{ID: 6, ExitProtocol: "wireguard", ExitID: 7})
	if result["blocked"] != nil || !strings.Contains(result["error"].(string), "could not be blocked") {
		t.Errorf("got %v", result)
	}
}

func TestDomainRoutingRemovedDomainLosesItsAddresses(t *testing.T) {
	w, b := newDomainRoutingBench(t)
	rule := DomainRoutingSyncGroupAgent{ID: 5, Domains: []string{"*.a.example", "b.example"}, RulesKey: "k1"}

	// First time after a start: unknown what the set holds.
	if err := w.refillDomainRoutingIpset(rule, []string{"192.0.2.1/32", "192.0.2.2", "junk", "2001:db8::1"}); err != nil {
		t.Fatal(err)
	}
	got := b.sets()
	want := "create dr-5-new hash:ip timeout 3600\nflush dr-5-new\nadd dr-5-new 192.0.2.1 timeout 3000\nadd dr-5-new 192.0.2.2 timeout 3000\nswap dr-5-new dr-5\ndestroy dr-5-new\n"
	if got != want {
		t.Fatalf("got:\n%s", got)
	}

	// One more domain: what is there stays.
	rule.Domains = append(rule.Domains, "c.example")
	_ = w.refillDomainRoutingIpset(rule, []string{"192.0.2.3"})
	if got := b.sets(); got != "add dr-5 192.0.2.3 timeout 3000\n" {
		t.Fatalf("got:\n%s", got)
	}

	// One less: only the addresses the gateway still knows remain.
	drState.ipsetBridgeIPs["dr-5"] = map[string]bool{"192.0.2.9": true}
	rule.Domains, rule.RulesKey = []string{"b.example"}, "k2"
	_ = w.refillDomainRoutingIpset(rule, nil)
	if got := b.sets(); !strings.Contains(got, "swap dr-5-new dr-5") || strings.Contains(got, "add ") {
		t.Fatalf("got:\n%s", got)
	}
	if len(drState.ipsetBridgeIPs["dr-5"]) != 0 || drState.rulesKeys["dr-5"] != "k2" {
		t.Fatal("old addresses would be reported for the new domains")
	}
}

func TestDomainRoutingLearnedAddressesReportedOnce(t *testing.T) {
	w, _ := newDomainRoutingBench(t)
	drState.ipsetBridgeIPs["dr-5"] = map[string]bool{"192.0.2.9": true}
	drState.rulesKeys["dr-5"] = "k"
	w.reportLearnedIPsToGateway()
	if n := len(uc5domrouteDrain(w)); n != 1 {
		t.Fatalf("%d messages, want 1", n)
	}
	w.reportLearnedIPsToGateway()
	if n := len(uc5domrouteDrain(w)); n != 0 {
		t.Fatalf("%d messages without news", n)
	}
	// Only restored, not in use: the gateway must not count it as seen.
	drState.ipsetBridgeIPs["dr-5"]["192.0.2.10"] = false
	w.reportLearnedIPsToGateway()
	if n := len(uc5domrouteDrain(w)); n != 0 {
		t.Fatalf("%d messages for an address that is not in use", n)
	}
	// Still in use half a day later: reported again.
	drState.reported["dr-5"]["192.0.2.9"] = time.Now().Add(-learnedIPReportInterval)
	w.reportLearnedIPsToGateway()
	if n := len(uc5domrouteDrain(w)); n != 1 {
		t.Fatalf("%d messages, want 1", n)
	}
	// Other domains: the gateway has forgotten the addresses.
	if err := w.refillDomainRoutingIpset(DomainRoutingSyncGroupAgent{ID: 5, Domains: []string{"a.example"}, RulesKey: "k2"}, nil); err != nil {
		t.Fatal(err)
	}
	uc5domrouteDrain(w)
	drState.ipsetBridgeIPs["dr-5"]["192.0.2.9"] = true
	w.reportLearnedIPsToGateway()
	if n := len(uc5domrouteDrain(w)); n != 1 {
		t.Fatalf("%d messages after a change of the domains, want 1", n)
	}
}

func TestDomainRoutingOlderSyncIgnored(t *testing.T) {
	w, _ := newDomainRoutingBench(t)
	uc5domrouteSwapRead(t, func(string) ([]byte, error) { return nil, os.ErrNotExist })
	uc5domrouteSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })
	now := time.Now().UnixMicro()
	send := func(revision int64) int {
		w.handleDomainRoutingSync(GatewayMessage{Data: map[string]interface{}{"groups": []interface{}{}, "revision": float64(revision)}})
		return len(uc5domrouteDrain(w))
	}
	if send(now) != 1 {
		t.Fatal("first sync not applied")
	}
	if send(now-1000) != 0 {
		t.Fatal("overtaken sync applied")
	}
	if send(now-time.Hour.Microseconds()) != 1 {
		t.Fatal("after the gateway's clock was set back, its syncs have to count again")
	}
}

func TestDomainRoutingTableNumberAndMark(t *testing.T) {
	_, b := newDomainRoutingBench(t)
	b.answers["cat /etc/iproute2/rt_tables"] = "254 main\n510 domain_route_10\n"
	if got := domainRoutingTableNumber(10); got != 510 {
		t.Fatalf("table in use not kept: %d", got)
	}
	if got := domainRoutingTableNumber(1); got != domainRoutingTableStart+1 {
		t.Fatalf("got %d", got)
	}
	groups := []DomainRoutingSyncGroupAgent{{ID: 1}, {ID: 2}, {ID: 257}}
	if other, shared := sharesFwmark(groups[2], groups); !shared || other != 1 {
		t.Fatalf("got %d %v", other, shared)
	}
	if _, shared := sharesFwmark(groups[0], groups); shared {
		t.Fatal("the older rule keeps the mark")
	}
}

func TestDomainRoutingDnsmasqLines(t *testing.T) {
	got := usableRoutingDomains([]string{"*.Example.com", "", "ok.example", "bad\nserver=/x/1.2.3.4", "192.0.2.1", "a..b", "x_y.example"})
	if strings.Join(got, " ") != "example.com ok.example x_y.example" {
		t.Fatalf("got %q", got)
	}
	if got := dnsmasqDomainLines("ipset", []string{"a.example", "b.example"}, "dr-1"); got != "ipset=/a.example/b.example/dr-1\n" {
		t.Fatalf("got %q", got)
	}
	var many []string
	for i := 0; i < 100; i++ {
		many = append(many, "a-rather-long-name.example.com")
	}
	lines := strings.Split(strings.TrimSpace(dnsmasqDomainLines("server", many, "192.0.2.53")), "\n")
	for _, line := range lines {
		if len(line) > 1000 {
			t.Fatalf("line of %d characters", len(line))
		}
	}
	if len(lines) < 4 || strings.Count(strings.Join(lines, ""), "/a-rather") != 100 {
		t.Fatalf("%d lines", len(lines))
	}
}

func TestDomainRoutingSingleAddressesStay(t *testing.T) {
	w, b := newDomainRoutingBench(t)
	b.answers["ip rule show priority 750"] = "750: from all to 192.0.2.7 lookup domain_route_5\n750: from all to 192.0.2.8 lookup domain_route_5\n"
	w.cleanupLegacyPerIPDomainRoutingRules([]DomainRoutingSyncGroupAgent{{ID: 5, CIDRs: []string{"192.0.2.7/32"}}})
	if b.ran("rule del to 192.0.2.7 ") || !b.ran("rule del to 192.0.2.8 ") {
		t.Fatalf("got:\n%s", strings.Join(b.commands, "\n"))
	}
}

func TestDomainRoutingRedirectsRemoved(t *testing.T) {
	w, b := newDomainRoutingBench(t)
	b.answers["ip -4 -o addr show eth1"] = "2: eth1 inet 10.1.0.2/24 scope global eth1\n"
	b.answers["ip -4 -o addr show"] = "2: eth1 inet 10.1.0.2/24 scope global eth1\n5: wg0 inet 10.8.0.1/24 scope global wg0\n"
	delete(b.answers, "ip -4 -o addr show eth1")
	b.answers["-t nat -S PREROUTING"] = "-P PREROUTING ACCEPT\n" +
		"-A PREROUTING -s 10.8.0.0/24 -p udp -m udp --dport 53 -j DNAT --to-destination 10.1.0.2:53\n" +
		"-A PREROUTING -s 192.0.2.0/24 -p udp -m udp --dport 53 -j DNAT --to-destination 10.1.0.2:53\n" +
		"-A PREROUTING -i eth0 -p udp -m udp --dport 53 -j DNAT --to-destination 10.1.0.2:53\n"
	w.removeDomainRoutingDNSRedirects()
	deleted := 0
	for _, c := range b.commands {
		if strings.Contains(c, "-D PREROUTING") {
			deleted++
		}
	}
	if deleted != 1 || !b.ran("-D PREROUTING -s 10.8.0.0/24") {
		t.Fatalf("%d removed:\n%s", deleted, strings.Join(b.commands, "\n"))
	}
}

func TestVPNSubnetsOutsideTenNet(t *testing.T) {
	w, b := newDomainRoutingBench(t)
	b.answers["ip -4 -o addr show"] = "5: wg0 inet 10.8.0.1/24 scope global wg0\n6: wg1 inet 192.168.77.1/24 scope global wg1\n7: tun0 inet 172.20.0.1/16 scope global tun0\n8: wg2 inet 203.0.113.1/24 scope global wg2\n"
	if got := strings.Join(w.vpnSubnetsOutsideTenNet(), " "); got != "172.20.0.0/16 192.168.77.0/24" {
		t.Fatalf("got %q", got)
	}
}

func TestDomainRoutingTestAsksForTheRoute(t *testing.T) {
	w, b := newDomainRoutingBench(t)
	check := func(isDomain bool) (bool, string) {
		r := w.testRouteThroughExit(5, 2000000005, "192.0.2.7", isDomain)
		ok, _ := r["passed"].(bool)
		return ok, r["detail"].(string)
	}
	if ok, detail := check(true); ok || !strings.Contains(detail, "no default route") {
		t.Fatalf("%v %s", ok, detail)
	}
	b.hasRoute["2000000005"] = true
	b.answers["route get"] = "192.0.2.7 via 10.200.0.2 dev v0-7 table domain_route_5 mark 0x80000005\n"
	if ok, detail := check(true); !ok || !b.ran("ip route get 192.0.2.7 mark 0x80000005") {
		t.Fatalf("%v %s", ok, detail)
	}
	b.answers["route get"] = "192.0.2.7 via 10.0.0.1 dev eth0\n"
	if ok, detail := check(false); ok || !strings.Contains(detail, "eth0") {
		t.Fatalf("%v %s", ok, detail)
	}
	b.answers["ipset test"] = "FAIL"
	if ok, detail := check(true); ok || !strings.Contains(detail, "not among") {
		t.Fatalf("%v %s", ok, detail)
	}
}

// After a restart of the agent the set keeps what it has, unless the rule has
// changed meanwhile: it can hold addresses the gateway has not heard of yet.
func TestDomainRoutingAgentRestartKeepsTheSet(t *testing.T) {
	w, b := newDomainRoutingBench(t)
	rule := DomainRoutingSyncGroupAgent{ID: 5, Domains: []string{"a.example", "b.example"}, RulesKey: "k1"}
	if err := w.refillDomainRoutingIpset(rule, nil); err != nil {
		t.Fatal(err)
	}
	b.sets()

	uc5domrouteResetState() // the agent starts again
	if err := w.refillDomainRoutingIpset(rule, []string{"192.0.2.3"}); err != nil {
		t.Fatal(err)
	}
	if got := b.sets(); got != "add dr-5 192.0.2.3 timeout 3000\n" {
		t.Fatalf("got:\n%s", got)
	}

	uc5domrouteResetState()
	rule.Domains, rule.RulesKey = []string{"b.example"}, "k2"
	if err := w.refillDomainRoutingIpset(rule, nil); err != nil {
		t.Fatal(err)
	}
	if got := b.sets(); !strings.Contains(got, "swap dr-5-new dr-5") {
		t.Fatalf("addresses of the removed domain stay:\n%s", got)
	}
}
