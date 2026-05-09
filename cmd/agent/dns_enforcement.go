package main

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DNS BYPASS ENFORCEMENT
// ============================================================================
//
// Per-agent enforcement that blocks shielded clients from circumventing the
// gateway-pushed DNS server via DoT (port 853) or DoH (port 443 to known
// public resolvers). When the agent runs without this, an Android with
// "Private DNS = Cloudflare", an iOS with iCloud Private Relay, or a Chrome
// with Secure-DNS enabled bypasses the local AdGuard / DNS filtering
// silently — operator sees "VPN ad-block doesn't work on Mac/Android" and
// has no obvious lever to fix it.
//
// Three modes, controlled per-agent via agent_configurations.dns_enforcement_mode:
//
//   off
//     No enforcement. Behaviour as before this feature shipped.
//
//   block_bypass
//     iptables/ip6tables PRIVYCS_DNS_ENFORCE chain inserted into FORWARD.
//     Drops:
//       - TCP/UDP 853 from any forwarded source (DoT — port is essentially
//         single-purpose, a blanket block is safe)
//       - TCP/UDP 443 to any IP in ipset PRIVYCS_PUBLIC_DOH_IPS — a curated
//         hardcoded list of well-known public DoH resolver IPs (Cloudflare,
//         Google, Quad9, AdGuard public, AliDNS, NextDNS, OpenDNS, etc.)
//     Effect: clients can still freely reach the agent's pushed DNS or any
//     plain-DNS server they like, but cannot tunnel DNS over TLS/HTTPS to
//     the curated public-resolver set. ~95% of practical bypass attempts
//     fall in this set.
//
//   force_via_redirect
//     Currently equivalent to block_bypass for the v0.8.3.0 cut; the broader
//     "every UDP/TCP 53 from client subnets DNATs to <agent dns>" rule is
//     deferred because each VPN client subnet already gets its own per-pool
//     DNAT rule installed by the existing routing layer (see iptables -t nat
//     PREROUTING — every pool has "src=<pool> dpt:53 -> <agent_dns>:53").
//     Treated as a synonym today; future agent revs may add a broader catch-
//     all DNAT for client subnets that don't have explicit per-pool rules.
//
// Why FORWARD chain (not OUTPUT): we want to enforce on traffic from VPN
// CLIENTS (forwarded through the gateway), NOT on traffic the gateway
// itself emits. Local services like crowdsec talking to its hub via DoH or
// systemd-resolved on the gateway machine itself remain free to use any
// resolver they wish. Only forwarded packets get inspected.

const (
	dnsEnforceChain   = "PRIVYCS_DNS_ENFORCE"
	dnsEnforceIPSetV4 = "PRIVYCS_PUBLIC_DOH_IPS"
	dnsEnforceIPSetV6 = "PRIVYCS_PUBLIC_DOH_IPS_V6"
)

// publicDoHIPv4s is the curated v4 list — IPs of public DNS resolvers that
// almost-exclusively serve DoH/DoT and very little else. Hardcoded rather
// than DB-driven on purpose: the IPs are extremely stable (years), the list
// is operator-policy not user-data, and a misedited row in a table could
// silently break the gateway's own outbound. Update via code review when a
// new well-known resolver enters circulation. Curated 2026-05-09.
var publicDoHIPv4s = []string{
	// Cloudflare
	"1.1.1.1", "1.0.0.1",
	// Google Public DNS
	"8.8.8.8", "8.8.4.4",
	// Quad9
	"9.9.9.9", "149.112.112.112",
	// OpenDNS / Cisco Umbrella consumer
	"208.67.222.222", "208.67.220.220",
	// AdGuard public DNS (note: blocking AdGuard's own resolver is intentional —
	// we want clients to use the LOCAL agent's AdGuard, not the public one,
	// otherwise admin can't change blocklists)
	"94.140.14.14", "94.140.15.15",
	// AliDNS
	"223.5.5.5", "223.6.6.6",
	// NextDNS anycast block (multiple /24s — listed individually to keep ipset hash:ip)
	"45.90.28.0", "45.90.30.0",
	// ControlD
	"76.76.2.0", "76.76.10.0",
	// CleanBrowsing
	"185.228.168.9", "185.228.169.9",
	// Comodo Secure DNS
	"8.26.56.26", "8.20.247.20",
	// Verisign Public DNS
	"64.6.64.6", "64.6.65.6",
}

// publicDoHIPv6s — same curation, v6 side. Cloudflare/Google/Quad9 publish
// their resolver IPs across both families.
var publicDoHIPv6s = []string{
	// Cloudflare
	"2606:4700:4700::1111", "2606:4700:4700::1001",
	// Google
	"2001:4860:4860::8888", "2001:4860:4860::8844",
	// Quad9
	"2620:fe::fe", "2620:fe::9",
	// OpenDNS
	"2620:119:35::35", "2620:119:53::53",
	// AdGuard
	"2a10:50c0::ad1:ff", "2a10:50c0::ad2:ff",
}

// applyDNSEnforcement sets the agent's iptables enforcement state from the
// gateway-supplied mode. Idempotent: callable repeatedly with the same
// arguments to no effect after the first run, and safe to call with a
// different mode to switch atomically. Returns nil on success or a
// non-fatal error (the caller logs and continues — the gateway re-syncs
// every config interval and will retry).
//
// dnsV4 / dnsV6 are reserved for the eventual force_via_redirect broader
// DNAT path; currently unused (per-pool DNAT in the existing routing layer
// covers what force_via_redirect would do).
func (w *WebSocketAgent) applyDNSEnforcement(mode, dnsV4, dnsV6 string) error {
	mode = strings.ToLower(strings.TrimSpace(mode))
	switch mode {
	case "", "off":
		return w.tearDownDNSEnforcement()
	case "block_bypass", "force_via_redirect":
		// Continue below.
	default:
		return fmt.Errorf("applyDNSEnforcement: unknown mode %q", mode)
	}

	if err := w.ensureDoHIPSet(false); err != nil {
		logger.Warning("DNS enforcement: ipset v4 setup failed: %v (continuing — rule install may also fail cleanly)", err)
	}
	if err := w.ensureDoHIPSet(true); err != nil {
		logger.Warning("DNS enforcement: ipset v6 setup failed: %v", err)
	}

	if err := w.rebuildDNSEnforceChain(false); err != nil {
		return fmt.Errorf("DNS enforcement v4: %w", err)
	}
	if err := w.rebuildDNSEnforceChain(true); err != nil {
		// v6 failure is non-fatal: dual-stack-less hosts still benefit from v4.
		logger.Warning("DNS enforcement v6 chain rebuild failed: %v (v4 enforcement remains active)", err)
	}

	if err := w.ensureDNSEnforceJump(false); err != nil {
		return fmt.Errorf("DNS enforcement v4 jump: %w", err)
	}
	if err := w.ensureDNSEnforceJump(true); err != nil {
		logger.Warning("DNS enforcement v6 jump failed: %v", err)
	}

	logger.Info("DNS enforcement mode = %q applied (v4 ipset: %d entries, v6 ipset: %d entries)",
		mode, len(publicDoHIPv4s), len(publicDoHIPv6s))
	return nil
}

// tearDownDNSEnforcement removes the FORWARD jump and flushes the chain so
// no enforcement is active. Leaves the ipsets in place so subsequent
// re-enable doesn't have to repopulate. Used when mode flips to 'off'.
func (w *WebSocketAgent) tearDownDNSEnforcement() error {
	for _, ipt := range []string{"iptables", "ip6tables"} {
		_ = execCommand(ipt, "-D", "FORWARD", "-j", dnsEnforceChain).Run()
		_ = execCommand(ipt, "-F", dnsEnforceChain).Run()
	}
	logger.Info("DNS enforcement: torn down (mode=off)")
	return nil
}

// ensureDoHIPSet (re)populates one of the ipsets with the curated public
// DoH-IP list. Uses `ipset restore` for atomic reload — each invocation
// flushes and refills the set in one transaction so a partial rebuild
// can't leave half the list missing.
func (w *WebSocketAgent) ensureDoHIPSet(v6 bool) error {
	setName := dnsEnforceIPSetV4
	family := "inet"
	ips := publicDoHIPv4s
	if v6 {
		setName = dnsEnforceIPSetV6
		family = "inet6"
		ips = publicDoHIPv6s
	}

	// `ipset restore` script: idempotent create + flush + addfill in one shot.
	var script strings.Builder
	script.WriteString(fmt.Sprintf("create %s hash:ip family %s -exist\n", setName, family))
	script.WriteString(fmt.Sprintf("flush %s\n", setName))
	for _, ip := range ips {
		script.WriteString(fmt.Sprintf("add %s %s\n", setName, ip))
	}

	cmd := execCommand("ipset", "restore")
	cmd.Stdin = strings.NewReader(script.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ipset restore for %s: %w (%s)", setName, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// rebuildDNSEnforceChain creates (if missing), flushes, and re-fills the
// PRIVYCS_DNS_ENFORCE chain with the four DROP rules. Safe to call
// repeatedly — `iptables -N` returns success or a "Chain already exists"
// stderr that we ignore, then `-F` flushes any prior content cleanly.
func (w *WebSocketAgent) rebuildDNSEnforceChain(v6 bool) error {
	ipt := "iptables"
	setName := dnsEnforceIPSetV4
	if v6 {
		ipt = "ip6tables"
		setName = dnsEnforceIPSetV6
	}

	// Create chain (ignore "exists" error)
	_ = execCommand(ipt, "-N", dnsEnforceChain).Run()

	// Flush so a mode-change starts from a clean slate
	if out, err := execCommand(ipt, "-F", dnsEnforceChain).CombinedOutput(); err != nil {
		return fmt.Errorf("flush %s: %w (%s)", dnsEnforceChain, err, strings.TrimSpace(string(out)))
	}

	// Rule 1+2: DoT outright — port 853 is single-purpose
	if out, err := execCommand(ipt, "-A", dnsEnforceChain, "-p", "tcp", "--dport", "853",
		"-m", "comment", "--comment", "PRIVYCS DNS enforcement: block DoT (TCP/853)",
		"-j", "DROP").CombinedOutput(); err != nil {
		return fmt.Errorf("add DoT-tcp rule: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if out, err := execCommand(ipt, "-A", dnsEnforceChain, "-p", "udp", "--dport", "853",
		"-m", "comment", "--comment", "PRIVYCS DNS enforcement: block DoT (UDP/853)",
		"-j", "DROP").CombinedOutput(); err != nil {
		return fmt.Errorf("add DoT-udp rule: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	// Rule 3+4: DoH only when destined for a known public DoH-resolver IP.
	// We do NOT block all 443 — that would kill HTTPS entirely. ipset match
	// keeps the rule narrow.
	if out, err := execCommand(ipt, "-A", dnsEnforceChain, "-p", "tcp", "--dport", "443",
		"-m", "set", "--match-set", setName, "dst",
		"-m", "comment", "--comment", "PRIVYCS DNS enforcement: block DoH to public resolvers (TCP/443)",
		"-j", "DROP").CombinedOutput(); err != nil {
		return fmt.Errorf("add DoH-tcp rule: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if out, err := execCommand(ipt, "-A", dnsEnforceChain, "-p", "udp", "--dport", "443",
		"-m", "set", "--match-set", setName, "dst",
		"-m", "comment", "--comment", "PRIVYCS DNS enforcement: block DoH3/QUIC to public resolvers (UDP/443)",
		"-j", "DROP").CombinedOutput(); err != nil {
		return fmt.Errorf("add DoH-udp rule: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	return nil
}

// ensureDNSEnforceJump inserts a single jump from FORWARD to
// PRIVYCS_DNS_ENFORCE at the top of the chain so enforcement runs before
// the access/policy rules below. Idempotent — checks for existing jump
// first, only inserts if missing.
func (w *WebSocketAgent) ensureDNSEnforceJump(v6 bool) error {
	ipt := "iptables"
	if v6 {
		ipt = "ip6tables"
	}

	// Already present?
	if execCommand(ipt, "-C", "FORWARD", "-j", dnsEnforceChain).Run() == nil {
		return nil
	}
	// Insert at position 1 so we run before the access control / overlay
	// routing rules that may otherwise ACCEPT a packet we want to drop.
	if out, err := execCommand(ipt, "-I", "FORWARD", "1", "-j", dnsEnforceChain).CombinedOutput(); err != nil {
		return fmt.Errorf("insert FORWARD->%s jump: %w (%s)", dnsEnforceChain, err, strings.TrimSpace(string(out)))
	}
	logger.Info("DNS enforcement (%s): inserted FORWARD jump to %s", ipt, dnsEnforceChain)
	return nil
}
