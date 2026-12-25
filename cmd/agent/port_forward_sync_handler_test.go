package main

import (
	"os/exec"
	"strings"
	"testing"
)

// portForwardBench is a small iptables in memory plus answers for the other
// commands the port-forward code runs.
type portForwardBench struct {
	rules     map[string][]string // "bin table chain" -> rule specs without "-A chain"
	listeners string
	routeDev  string
	ended     []string // conntrack -D calls
	ip        []string // what "ip" was called with
	ipRules   string   // of priority 90, IPv4
	links     string
	saved     int
}

func newPortForwardBench(t *testing.T) (*WebSocketAgent, *portForwardBench) {
	t.Helper()
	pfRuntime.mu.Lock()
	pfRuntime.revision, pfRuntime.desired, pfRuntime.report = 0, nil, nil
	pfRuntime.mu.Unlock()
	b := &portForwardBench{rules: map[string][]string{}, routeDev: "wg0"}
	uc5domrouteSwapExec(t, func(name string, args []string) *exec.Cmd {
		line := strings.Join(args, " ")
		say := func(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }
		if name == "ip" {
			b.ip = append(b.ip, line)
		}
		switch {
		case name == "ip" && line == "-4 rule show priority 90":
			return say(b.ipRules)
		case name == "ip" && strings.Contains(line, "link show"):
			if b.links == "" {
				return exec.Command("false")
			}
			return say(b.links)
		case name == "iptables" || name == "ip6tables":
			return b.iptables(name, args)
		case strings.Contains(name+line, "-save"):
			b.saved++
		case name == "ss":
			return say(b.listeners)
		case name == "conntrack":
			b.ended = append(b.ended, line)
		case name == "ipset":
			return exec.Command("false")
		case name == "ip" && strings.Contains(line, "route get"):
			if b.routeDev == "" {
				return exec.Command("false")
			}
			return say("10.0.0.5 dev " + b.routeDev + " src 10.0.0.1 uid 0\n")
		case name == "ip" && strings.Contains(line, "route show default"):
			return say("default via 192.0.2.1 dev eth0 \n")
		}
		return say("")
	})
	return uc5domrouteAgent(), b
}

func (b *portForwardBench) iptables(bin string, args []string) *exec.Cmd {
	ok, no := exec.Command("true"), exec.Command("false")
	op, chain := args[2], args[3]
	key := bin + " " + args[1] + " " + chain
	rest := args[4:]
	if op == "-I" {
		rest = args[5:]
	}
	spec := strings.Join(rest, " ")
	at := -1
	for i, rule := range b.rules[key] {
		if rule == spec {
			at = i
		}
	}
	switch op {
	case "-A":
		b.rules[key] = append(b.rules[key], spec)
	case "-I":
		b.rules[key] = append([]string{spec}, b.rules[key]...)
	case "-C":
		if at < 0 {
			return no
		}
	case "-D":
		if at < 0 {
			return no
		}
		b.rules[key] = append(b.rules[key][:at:at], b.rules[key][at+1:]...)
	case "-S":
		var out strings.Builder
		for _, rule := range b.rules[key] {
			out.WriteString("-A " + chain + " " + rule + "\n")
		}
		return exec.Command("printf", "%s", out.String())
	}
	return ok
}

func (b *portForwardBench) sync(w *WebSocketAgent, revision float64, forwards ...map[string]interface{}) *portForwardApplyReport {
	list := []interface{}{}
	for _, fw := range forwards {
		all := map[string]interface{}{"id": 7, "protocol": "tcp", "listen_port": 8443, "listen_family": "both",
			"dest_ip": "10.0.0.5", "dest_port": 443, "wg_interface": "wg0", "enabled": true}
		for k, v := range fw {
			all[k] = v
		}
		list = append(list, all)
	}
	w.handlePortForwardSync(GatewayMessage{Data: map[string]interface{}{"forwards": list, "revision": revision}})
	return pfRuntime.report
}

const (
	pfNat4  = "iptables nat " + portForwardNatChain
	pfNat6  = "ip6tables nat " + portForwardNatChain
	pfFwd4  = "iptables filter " + portForwardFilterChain
	pfPost4 = "iptables nat POSTROUTING"
)

func TestPortForwardRulesOnlyCoverWhatIsPublished(t *testing.T) {
	w, b := newPortForwardBench(t)
	report := b.sync(w, 1, map[string]interface{}{})
	if !report.hasApplied(7) || len(report.notes) != 0 {
		t.Fatalf("not applied cleanly: %+v", report)
	}
	if rule := strings.Join(b.rules[pfNat4], "\n"); !strings.Contains(rule, "-i eth0") || !strings.Contains(rule, "--dst-type LOCAL") {
		t.Errorf("the DNAT rule takes transit traffic too: %s", rule)
	}
	for _, key := range []string{pfFwd4, pfPost4} {
		for _, rule := range b.rules[key] {
			if strings.Contains(rule, "-d 10.0.0.5") && !strings.Contains(rule, "--ctstate DNAT --ctorigdstport 8443") {
				t.Errorf("%s covers direct connections to the target too: %s", key, rule)
			}
		}
	}
	if len(b.rules[pfNat6]) != 0 {
		t.Errorf("published on IPv6 without a target there: %v", b.rules[pfNat6])
	}
}

func TestPortForwardFamiliesAndAllowlist(t *testing.T) {
	w, b := newPortForwardBench(t)
	both := map[string]interface{}{"dest_ipv6": "fd00::5"}
	b.sync(w, 0, both)
	if len(b.rules[pfNat4]) != 1 || len(b.rules[pfNat6]) != 1 {
		t.Fatalf("dual-stack: %v / %v", b.rules[pfNat4], b.rules[pfNat6])
	}
	report := b.sync(w, 0, map[string]interface{}{"dest_ipv6": "fd00::5", "listen_family": "v4"})
	if len(b.rules[pfNat6]) != 0 || !report.hasApplied(7) {
		t.Errorf("IPv4 only still publishes on IPv6: %v %+v", b.rules[pfNat6], report)
	}
	report = b.sync(w, 0, map[string]interface{}{"dest_ipv6": "fd00::5", "source_cidr": "192.0.2.0/24, 198.51.100.7,2001:db8::/32"})
	if len(b.rules[pfNat4]) != 2 || len(b.rules[pfNat6]) != 1 || !report.hasApplied(7) {
		t.Errorf("allowlist per family: %v / %v", b.rules[pfNat4], b.rules[pfNat6])
	}
	report = b.sync(w, 0, map[string]interface{}{"dest_ipv6": "fd00::5", "source_cidr": "192.0.2.0/24"})
	if !report.hasFailed(7) || len(b.rules[pfNat6]) != 0 {
		t.Errorf("an allowlist without IPv6 opened or silently dropped IPv6: %+v %v", report, b.rules[pfNat6])
	}
	report = b.sync(w, 0, map[string]interface{}{"listen_family": "v6"})
	if report.hasApplied(7) || len(report.skipped) != 1 || len(b.rules[pfNat4]) != 0 {
		t.Errorf("IPv6 only with an IPv4 target: %+v", report)
	}
}

func TestPortForwardEndsConnectionsOnlyWhenSomethingChanged(t *testing.T) {
	w, b := newPortForwardBench(t)
	b.sync(w, 0, map[string]interface{}{})
	b.sync(w, 0, map[string]interface{}{})
	if len(b.ended) != 0 {
		t.Fatalf("an unchanged sync ended connections: %v", b.ended)
	}
	b.sync(w, 0, map[string]interface{}{"source_cidr": "192.0.2.0/24"})
	want := "-D -p tcp --orig-port-dst 8443 --reply-src 10.0.0.5"
	if len(b.ended) != 1 || b.ended[0] != want {
		t.Fatalf("tightened allowlist: %v", b.ended)
	}
	b.sync(w, 0)
	if len(b.ended) != 2 || len(b.rules[pfNat4])+len(b.rules[pfFwd4])+len(b.rules[pfPost4]) != 0 {
		t.Errorf("removal: %v %v", b.ended, b.rules)
	}
}

func TestPortForwardIgnoresOvertakenSync(t *testing.T) {
	w, b := newPortForwardBench(t)
	b.sync(w, 5)
	b.sync(w, 4, map[string]interface{}{})
	if len(b.rules[pfNat4]) != 0 {
		t.Errorf("an older sync brought the forward back: %v", b.rules[pfNat4])
	}
}

func TestPortForwardGuardsAndNotes(t *testing.T) {
	w, b := newPortForwardBench(t)
	b.listeners = "LISTEN 0 128 0.0.0.0:8443 0.0.0.0:* users:((\"sshd\",pid=1,fd=3))\n"
	if report := b.sync(w, 0, map[string]interface{}{}); !report.hasFailed(7) || len(b.rules[pfNat4]) != 0 {
		t.Errorf("the SSH port was redirected: %+v", report)
	}
	note := func() string {
		if len(pfRuntime.report.notes) != 1 {
			return ""
		}
		return pfRuntime.report.notes[0]["reason"].(string)
	}
	b.listeners = "LISTEN 0 128 127.0.0.1:8443 0.0.0.0:* users:((\"sshd\",pid=1,fd=3))\n"
	b.routeDev = "wg1"
	w.recheckPortForwards() // the SSH server is gone from that port
	if !pfRuntime.report.hasApplied(7) || !strings.Contains(note(), "reached through wg1, not through wg0") {
		t.Errorf("wrong egress interface: %+v", pfRuntime.report)
	}
	b.routeDev = ""
	w.recheckPortForwards()
	if !strings.Contains(note(), "no route to 10.0.0.5") {
		t.Errorf("missing route: %q", note())
	}
	b.routeDev = "wg0"
	b.listeners = "LISTEN 0 511 *:8443 *:* users:((\"nginx\",pid=1,fd=3))\n"
	w.recheckPortForwards()
	if !strings.HasPrefix(note(), "nginx on this host uses port 8443") {
		t.Errorf("hidden local service: %q", note())
	}
	b.listeners = ""
	w.recheckPortForwards()
	if len(pfRuntime.report.notes) != 0 || !pfRuntime.report.hasApplied(7) {
		t.Errorf("the note stayed: %+v", pfRuntime.report)
	}
}

func TestPortForwardPreserveSourceOnTheRelayItself(t *testing.T) {
	w, b := newPortForwardBench(t)
	report := b.sync(w, 0, map[string]interface{}{"dest_ip": "127.0.0.1", "preserve_source": true})
	if !report.hasApplied(7) || len(b.rules[pfNat4]) != 1 {
		t.Errorf("a target on the relay itself got no DNAT rule: %+v", report)
	}
}

func TestPortForwardTunnelToTheSiteOfTheTarget(t *testing.T) {
	w, b := newPortForwardBench(t)
	near := map[string]interface{}{"id": 5, "interface": "wg0", "local": "10.99.0.1", "remote": "10.99.0.0"}
	forward := map[string]interface{}{"dest_ip": "192.168.50.10", "preserve_source": true,
		"tunnels": map[string]interface{}{"192.168.50.10": near}}

	report := b.sync(w, 0, forward)
	if !report.hasApplied(7) {
		t.Fatalf("not applied: %+v", report)
	}
	ran := func(want string) bool {
		for _, line := range b.ip {
			if strings.Contains(line, want) {
				return true
			}
		}
		return false
	}
	for _, want := range []string{
		"link add pfgre5 type gre local 10.99.0.1 remote 10.99.0.0",
		"addr replace 169.254.244.1/32 dev pfgre5",
		"route replace default dev pfgre5 table 60005",
		"rule add priority 90 from all to 192.168.50.10 iif eth0 ipproto tcp dport 443 lookup 60005",
	} {
		if !ran(want) {
			t.Errorf("missing: ip %s\n%s", want, strings.Join(b.ip, "\n"))
		}
	}
	if ran("fwmark") || len(b.rules["iptables nat POSTROUTING"]) != 0 {
		t.Error("the publishing site marks connections or hides the visitor")
	}

	// No longer kept: tunnel rules and routing rule go.
	b.ipRules = "90:\tfrom all to 192.168.50.10 iif eth0 ipproto tcp dport 443 lookup 60005\n90:\tfrom all to 192.168.50.10 iif ppp0 [detached] ipproto tcp dport 443 lookup 60005\n90:\tfrom all lookup 77\n"
	b.links, b.ip = "9: pfgre5@NONE: <UP> mtu 1392\n10: gre1@NONE: <UP> mtu 1392\n", nil
	forward["preserve_source"] = false
	b.sync(w, 0, forward)
	if !ran("rule del priority 90 from all to 192.168.50.10 iif eth0") || !ran("rule del priority 90 from all to 192.168.50.10 iif ppp0 ipproto") || ran("lookup 77") || !ran("link del pfgre5") || ran("link del gre1") {
		t.Errorf("ran:\n%s", strings.Join(b.ip, "\n"))
	}
	for key, rules := range b.rules {
		if strings.Contains(strings.Join(rules, " "), "tunnel-") {
			t.Errorf("%s keeps %v", key, rules)
		}
	}
}

func TestPortForwardWayBackAtTheSiteOfTheTarget(t *testing.T) {
	w, b := newPortForwardBench(t)
	target := func(remote string) map[string]interface{} {
		return map[string]interface{}{"id": 9, "protocol": "tcp", "dest_ip": "192.168.50.10", "dest_port": 443,
			"tunnel": map[string]interface{}{"id": 6, "interface": "wg0", "local": "10.99.0.0", "remote": remote}}
	}
	sync := func(returns ...interface{}) *portForwardApplyReport {
		w.handlePortForwardSync(GatewayMessage{Data: map[string]interface{}{"forwards": []interface{}{}, "returns": returns}})
		uc5domrouteDrain(w)
		return pfRuntime.report
	}
	all := func() string {
		var out []string
		for key, rules := range b.rules {
			for _, rule := range rules {
				out = append(out, key+" "+rule)
			}
		}
		return strings.Join(out, "\n")
	}

	if report := sync(target("10.99.0.1")); !report.hasApplied(9) {
		t.Fatalf("not applied: %+v", report)
	}
	for _, want := range []string{
		"iptables mangle PREROUTING -i pfgre6 -m comment --comment privycs-portfwd:tunnel-6-1-wg0-10.99.0.0-10.99.0.1-v2 -j CONNMARK --set-xmark 0x41000000/0x7f000000",
		"iptables mangle PREROUTING ! -i pfgre6 -m conntrack --ctdir REPLY -m connmark --mark 0x41000000/0x7f000000",
		"iptables mangle OUTPUT -m conntrack --ctdir REPLY -m connmark",
		"iptables nat POSTROUTING -m connmark --mark 0x41000000/0x7f000000",
		"iptables filter INPUT -i wg0 -s 10.99.0.1 -d 10.99.0.0 -p gre",
		"iptables filter PRIVYCS-PORTFWD-FWD -i pfgre6 -d 192.168.50.10 -p tcp --dport 443",
	} {
		if !strings.Contains(all(), want) {
			t.Errorf("missing: %s\nin\n%s", want, all())
		}
	}

	// Rules of an earlier version are replaced.
	b.rules["iptables mangle OUTPUT"] = []string{"-m connmark --mark 0x41000000/0x7f000000 -m comment --comment privycs-portfwd:tunnel-6-1-wg0-10.99.0.0-10.99.0.1 -j CONNMARK --restore-mark"}
	sync(target("10.99.0.1"))
	if rules := b.rules["iptables mangle OUTPUT"]; len(rules) != 1 || !strings.Contains(rules[0], "--ctdir REPLY") {
		t.Errorf("OUTPUT: %v", rules)
	}

	// A service on this host over IPv6 gets a route for its answers.
	local := target("10.99.0.1")
	local["dest_ip"] = "::1"
	b.ip = nil
	sync(local)
	if ran := strings.Join(b.ip, "\n"); !strings.Contains(ran, "-6 rule add priority 33001 from ::1 ipproto tcp sport 443 lookup 60006") ||
		strings.Contains(ran, "-4 rule add priority 33001") {
		t.Errorf("no route for the answers:\n%s", ran)
	}

	// The other site has a new address: nothing of the old one stays.
	b.links = "9: pfgre6@NONE: link/gre 10.99.0.0 peer 10.99.0.1 gre remote 10.99.0.1 local 10.99.0.0 ttl 64\n"
	b.ip = nil
	sync(target("10.99.0.3"))
	if rules := all(); strings.Contains(rules, "10.99.0.1 ") || !strings.Contains(rules, "-s 10.99.0.3") {
		t.Errorf("rules:\n%s", rules)
	}
	if ran := strings.Join(b.ip, "\n"); !strings.Contains(ran, "link del pfgre6") || !strings.Contains(ran, "remote 10.99.0.3") {
		t.Errorf("tunnel not replaced:\n%s", ran)
	}

	if report := sync(target("fd00::1")); !report.hasFailed(9) {
		t.Errorf("a tunnel without IPv4 was reported as applied: %+v", report)
	}

	sync()
	if rules := all(); strings.Contains(rules, "pfgre") || strings.Contains(rules, "portfwd:9") {
		t.Errorf("left over:\n%s", rules)
	}
}
