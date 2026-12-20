package main

import (
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/hoep/privycs/pkg/logger"
)

// CoreDNS port as seen by everything that has to reach it: the overlay
// namespaces' PREROUTING REDIRECT :53 -> CoreDNS and the dnsmasq forwarding of
// the internal suffixes. Before v0.9.6.16 both were fixed to 5353, so any other
// configured port left shielded clients and *.vpn names without DNS.

// activeCoreDNSPort is the port of the last Corefile generated; overlays that
// start before the first DNS config sync use the default.
var activeCoreDNSPort atomic.Int64

func init() { activeCoreDNSPort.Store(int64(coreDNSDefaultPort)) }

// effectiveCoreDNSPort returns the port CoreDNS really listens on for a
// configured value: unset and 53 (dnsmasq's port) fall back to the default.
func effectiveCoreDNSPort(configured int) int {
	if configured <= 0 || configured == 53 || configured > 65535 {
		return coreDNSDefaultPort
	}
	return configured
}

// currentCoreDNSPort is the port DNS redirects and forwarding point at now.
func currentCoreDNSPort() int { return int(activeCoreDNSPort.Load()) }

// ensureNamespaceDNSRedirect installs the four REDIRECT rules (IPv4/IPv6,
// UDP/TCP) that send DNS from an overlay veth to CoreDNS on the current port.
// The returned error is from the IPv4 UDP rule, the one callers log.
func ensureNamespaceDNSRedirect(veth string) (added bool, output string, err error) {
	port := strconv.Itoa(currentCoreDNSPort())
	for _, ipt := range []string{"iptables", "ip6tables"} {
		for _, proto := range []string{"udp", "tcp"} {
			rule := []string{"PREROUTING", "-i", veth, "-p", proto, "--dport", "53", "-j", "REDIRECT", "--to-port", port}
			// #nosec G204 -- veth name is derived from a validated peer/exit ID
			if execCommand(ipt, append([]string{"-t", "nat", "-C"}, rule...)...).Run() == nil {
				continue
			}
			// #nosec G204 -- veth name is derived from a validated peer/exit ID
			out, addErr := execCommand(ipt, append([]string{"-t", "nat", "-A"}, rule...)...).CombinedOutput()
			if ipt == "iptables" && proto == "udp" {
				added, output, err = addErr == nil, string(out), addErr
			}
		}
	}
	return added, output, err
}

// reconcileDNSRedirectPort rewrites existing overlay DNS redirects that still
// point at another CoreDNS port (after the port was changed) to the current
// one. Only "-i <if> ... --dport 53 -j REDIRECT --to-ports N" rules with
// N != 53 are touched: a redirect to 53 goes to dnsmasq, not CoreDNS.
func reconcileDNSRedirectPort() {
	port := currentCoreDNSPort()
	want := strconv.Itoa(port)
	for _, ipt := range []string{"iptables", "ip6tables"} {
		out, err := execCommand(ipt, "-t", "nat", "-S", "PREROUTING").Output()
		if err != nil {
			continue
		}
		moved := 0
		for _, line := range strings.Split(string(out), "\n") {
			iface, proto, to, ok := parseDNSRedirectRule(line)
			if !ok || to == "53" || to == want {
				continue
			}
			del := append([]string{"-t", "nat", "-D"}, strings.Fields(strings.TrimPrefix(line, "-A "))...)
			// #nosec G204 -- rule spec read back from iptables -S
			if delErr := execCommand(ipt, del...).Run(); delErr != nil {
				logger.Warning("Removing DNS redirect %q failed: %v", line, delErr)
				continue
			}
			// #nosec G204 -- interface name read back from iptables -S
			if addErr := execAppendOnce(ipt, "-t", "nat", "-A", "PREROUTING", "-i", iface, "-p", proto,
				"--dport", "53", "-j", "REDIRECT", "--to-port", want).Run(); addErr != nil {
				logger.Warning("Re-adding DNS redirect for %s/%s to :%s failed: %v", iface, proto, want, addErr)
				continue
			}
			moved++
		}
		if moved > 0 {
			logger.Info("%s: moved %d overlay DNS redirect(s) to CoreDNS :%d", ipt, moved, port)
		}
	}
}

// parseDNSRedirectRule recognises an "iptables -S" line of an interface DNS
// redirect and returns its interface, protocol and target port.
func parseDNSRedirectRule(line string) (iface, proto, to string, ok bool) {
	f := strings.Fields(line)
	if len(f) < 2 || f[0] != "-A" || f[1] != "PREROUTING" {
		return "", "", "", false
	}
	var dport, target string
	for i := 2; i+1 < len(f); i++ {
		switch f[i] {
		case "-i":
			iface = f[i+1]
		case "-p":
			proto = f[i+1]
		case "--dport":
			dport = f[i+1]
		case "-j":
			target = f[i+1]
		case "--to-ports", "--to-port":
			to = f[i+1]
		}
	}
	if iface == "" || proto == "" || dport != "53" || target != "REDIRECT" || to == "" {
		return "", "", "", false
	}
	return iface, proto, to, true
}
