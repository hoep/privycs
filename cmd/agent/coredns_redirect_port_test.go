package main

import (
	"os/exec"
	"strings"
	"sync"
	"testing"
)

func TestEffectiveCoreDNSPort(t *testing.T) {
	for in, want := range map[int]int{0: 5353, 53: 5353, -1: 5353, 70000: 5353, 5300: 5300, 5353: 5353} {
		if got := effectiveCoreDNSPort(in); got != want {
			t.Errorf("effectiveCoreDNSPort(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestParseDNSRedirectRule(t *testing.T) {
	iface, proto, to, ok := parseDNSRedirectRule("-A PREROUTING -i v0-33811 -p udp -m udp --dport 53 -j REDIRECT --to-ports 5353")
	if !ok || iface != "v0-33811" || proto != "udp" || to != "5353" {
		t.Fatalf("got %q %q %q %v", iface, proto, to, ok)
	}
	for _, line := range []string{
		"-A PREROUTING -d 10.0.0.1/32 -p udp -m udp --dport 53 -j REDIRECT --to-ports 5353", // no -i
		"-A PREROUTING -i v0-1 -p udp -m udp --dport 853 -j REDIRECT --to-ports 5353",       // not DNS
		"-A PREROUTING -i v0-1 -p udp -m udp --dport 53 -j DNAT --to-destination 1.2.3.4",   // not REDIRECT
		"-A POSTROUTING -s 10.0.0.0/24 -j MASQUERADE",
		"",
	} {
		if _, _, _, ok := parseDNSRedirectRule(line); ok {
			t.Errorf("unexpected match: %q", line)
		}
	}
}

// recordExec stubs execCommand; -S returns listing, every command is recorded.
func recordExec(t *testing.T, listing string, checkExists bool) *[]string {
	t.Helper()
	var mu sync.Mutex
	calls := []string{}
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		mu.Lock()
		calls = append(calls, name+" "+strings.Join(args, " "))
		mu.Unlock()
		for _, a := range args {
			if a == "-S" {
				return exec.Command("printf", "%s", listing)
			}
			if a == "-C" && !checkExists {
				return exec.Command("false")
			}
		}
		return exec.Command("true")
	}
	return &calls
}

// A port change moves the interface redirects to the new port and leaves
// redirects to dnsmasq (:53) and non-interface rules alone.
func TestReconcileDNSRedirectPortMovesOldRules(t *testing.T) {
	t.Cleanup(func() { activeCoreDNSPort.Store(coreDNSDefaultPort) })
	activeCoreDNSPort.Store(5300)
	listing := strings.Join([]string{
		"-P PREROUTING ACCEPT",
		"-A PREROUTING -i v0-1 -p udp -m udp --dport 53 -j REDIRECT --to-ports 5353",
		"-A PREROUTING -i v0-1 -p tcp -m tcp --dport 53 -j REDIRECT --to-ports 5300",
		"-A PREROUTING -i wg0 -p udp -m udp --dport 53 -j REDIRECT --to-ports 53",
		"-A PREROUTING -d 10.0.0.1/32 -p udp -m udp --dport 53 -j REDIRECT --to-ports 5353",
	}, "\n")
	// The moved rule does not exist at the new port yet (-C fails), so it is appended.
	calls := recordExec(t, listing, false)

	reconcileDNSRedirectPort()

	joined := strings.Join(*calls, "\n")
	for _, want := range []string{
		"iptables -t nat -D PREROUTING -i v0-1 -p udp -m udp --dport 53 -j REDIRECT --to-ports 5353",
		"iptables -t nat -A PREROUTING -i v0-1 -p udp --dport 53 -j REDIRECT --to-port 5300",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in:\n%s", want, joined)
		}
	}
	for _, bad := range []string{"-D PREROUTING -i v0-1 -p tcp", "-D PREROUTING -i wg0", "-D PREROUTING -d 10.0.0.1"} {
		if strings.Contains(joined, bad) {
			t.Errorf("unexpected %q in:\n%s", bad, joined)
		}
	}
}

// New overlays get redirects to the current CoreDNS port for all four
// iptables/ip6tables x udp/tcp combinations.
func TestEnsureNamespaceDNSRedirectUsesCurrentPort(t *testing.T) {
	t.Cleanup(func() { activeCoreDNSPort.Store(coreDNSDefaultPort) })
	activeCoreDNSPort.Store(5300)
	calls := recordExec(t, "", false)

	added, _, err := ensureNamespaceDNSRedirect("v0-9")
	if err != nil || !added {
		t.Fatalf("added=%v err=%v", added, err)
	}
	adds := 0
	for _, c := range *calls {
		if strings.Contains(c, " -A PREROUTING -i v0-9 ") {
			adds++
			if !strings.HasSuffix(c, "--to-port 5300") {
				t.Errorf("wrong port: %s", c)
			}
		}
	}
	if adds != 4 {
		t.Errorf("expected 4 rules, got %d:\n%s", adds, strings.Join(*calls, "\n"))
	}
}

// The DNS firewall covers the CoreDNS port as well as :53: external sources
// are dropped, the VPN range, localhost and (IPv6) link-local and provider
// ULA used by the overlay namespaces are accepted.
func TestDNSFirewallCoversCoreDNSPort(t *testing.T) {
	calls := recordExec(t, "", false)
	(&WebSocketAgent{}).ensureDNSFirewallProtection()

	joined := strings.Join(*calls, "\n")
	for _, want := range []string{
		"iptables -I INPUT -p udp --dport 53 -j DROP",
		"iptables -I INPUT -p udp --dport 5353 -j DROP",
		"iptables -I INPUT -p tcp --dport 5353 -s 10.0.0.0/8 -j ACCEPT",
		"iptables -I INPUT -p udp --dport 5353 -s 127.0.0.0/8 -j ACCEPT",
		"ip6tables -I INPUT -p udp --dport 5353 -j DROP",
		"ip6tables -I INPUT -p udp --dport 5353 -s fe80::/10 -j ACCEPT",
		"ip6tables -I INPUT -p udp --dport 5353 -s fc00::/7 -j ACCEPT",
		"ip6tables -I INPUT -p udp --dport 53 -s fd00::/8 -j ACCEPT",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q", want)
		}
	}
	// :53 accepts link-local (overlay namespaces reach dnsmasq through the
	// IPv6 DNS DNAT from their veth link-local address) but not provider ULA.
	if !strings.Contains(joined, "ip6tables -I INPUT -p udp --dport 53 -s fe80::/10 -j ACCEPT") {
		t.Error(":53 must accept link-local sources")
	}
	if strings.Contains(joined, "--dport 53 -s fc00::/7") {
		t.Error(":53 must not accept fc00::/7")
	}
}
