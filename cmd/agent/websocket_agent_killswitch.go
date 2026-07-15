package main

import (
	"fmt"
	"net"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// KILL SWITCH ENFORCEMENT (iptables + ip6tables OUTPUT chain)
// ============================================================================
//
// When enabled, blocks all outbound traffic except:
//   1. VPN server IP (so reconnection works)
//   2. DNS (port 53 UDP/TCP - for name resolution)
//   3. DHCP (UDP 67-68 for IPv4, DHCPv6 UDP 546-547 for IPv6)
//   4. Loopback (localhost traffic always allowed)
//   5. ICMPv6 on IPv6 (neighbour discovery / RA / PMTU - without it IPv6 dies)
//
// Uses a custom chain PRIVYCS-KILLSWITCH inserted into OUTPUT, mirrored across
// BOTH iptables (IPv4) and ip6tables (IPv6). Enforcing only IPv4 -- as this did
// originally -- leaves every IPv6 packet leaving outside the tunnel on a
// dual-stack host, so "kill switch active" was a lie there.

const privycsKillSwitchChain = "PRIVYCS-KILLSWITCH"

// killSwitchIPTables selects the packet-filter variant for one address family.
type killSwitchIPTables struct {
	cmd     string // "iptables" | "ip6tables"
	restore string // "iptables-restore" | "ip6tables-restore"
	v6      bool
}

var (
	killSwitchV4 = killSwitchIPTables{cmd: "iptables", restore: "iptables-restore", v6: false}
	killSwitchV6 = killSwitchIPTables{cmd: "ip6tables", restore: "ip6tables-restore", v6: true}
)

// classifyKillSwitchIP normalizes an allowed-IP entry (bare IP, IP:port, [v6]:port,
// or CIDR) to the address to match on and its family (4 or 6); 0 means unparseable.
// The old single-stack code split on the first ":" to strip a port, which corrupted
// every IPv6 endpoint (they are full of colons) -- part of why v6 was never enforced.
func classifyKillSwitchIP(raw string) (string, int) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0
	}
	if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	}
	raw = strings.Trim(raw, "[]")
	base := raw
	if i := strings.IndexByte(base, '/'); i >= 0 {
		base = base[:i] // CIDR -> classify by the network address, keep the full form
	}
	ip := net.ParseIP(base)
	if ip == nil {
		return "", 0
	}
	if ip.To4() != nil {
		return raw, 4
	}
	return raw, 6
}

// splitAllowedIPsByFamily partitions allowed endpoints into IPv4 and IPv6 sets.
func splitAllowedIPsByFamily(allowedIPs []string) (v4, v6 []string) {
	for _, raw := range allowedIPs {
		switch addr, fam := classifyKillSwitchIP(raw); fam {
		case 4:
			v4 = append(v4, addr)
		case 6:
			v6 = append(v6, addr)
		}
	}
	return v4, v6
}

// handleKillSwitchEnable enables kill switch for a user/peer
func (w *WebSocketAgent) handleKillSwitchEnable(data map[string]interface{}) {
	logger.Info("[KillSwitch] Received enable command")

	// Extract allowed IPs (VPN server endpoints that must remain reachable)
	var allowedIPs []string
	if ips, ok := data["allowed_ips"].([]interface{}); ok {
		for _, ip := range ips {
			if ipStr, ok := ip.(string); ok && ipStr != "" {
				allowedIPs = append(allowedIPs, ipStr)
			}
		}
	}

	// Extract VPN server IP if provided directly
	if serverIP, ok := data["server_ip"].(string); ok && serverIP != "" {
		allowedIPs = append(allowedIPs, serverIP)
	}

	if err := w.applyKillSwitchRules(allowedIPs); err != nil {
		logger.Info("[KillSwitch] Failed to enable: %v", err)
		w.sendKillSwitchResponse("error", fmt.Sprintf("Failed to enable kill switch: %v", err))
		return
	}

	logger.Info("[KillSwitch] Enabled with %d allowed IPs", len(allowedIPs))
	w.sendKillSwitchResponse("enabled", "Kill switch enabled")
}

// handleKillSwitchDisable disables kill switch
func (w *WebSocketAgent) handleKillSwitchDisable(data map[string]interface{}) {
	logger.Info("[KillSwitch] Received disable command")

	if err := w.removeKillSwitchRules(); err != nil {
		logger.Info("[KillSwitch] Failed to disable: %v", err)
		w.sendKillSwitchResponse("error", fmt.Sprintf("Failed to disable kill switch: %v", err))
		return
	}

	logger.Info("[KillSwitch] Disabled")
	w.sendKillSwitchResponse("disabled", "Kill switch disabled")
}

// handleKillSwitchUpdate updates kill switch rules (e.g., new VPN server IP)
func (w *WebSocketAgent) handleKillSwitchUpdate(data map[string]interface{}) {
	logger.Info("[KillSwitch] Received update command")

	// Check if kill switch chain exists (i.e., is currently active)
	cmd := execCommand("iptables", "-L", privycsKillSwitchChain, "-n")
	if err := cmd.Run(); err != nil {
		logger.Debug("[KillSwitch] Chain does not exist, nothing to update")
		w.sendKillSwitchResponse("not_active", "Kill switch is not currently active")
		return
	}

	// Re-apply with new allowed IPs
	w.handleKillSwitchEnable(data)
}

// ip6tablesUsable reports whether the host has a working IPv6 packet filter. When it
// does, the kill switch MUST secure IPv6 too: otherwise every IPv6 packet leaves
// outside the tunnel while the switch reports "active". When it does not (no
// ip6tables binary, IPv6 disabled, module missing) there is no IPv6 path to leak, so
// skipping v6 is honest rather than a silent gap.
func (w *WebSocketAgent) ip6tablesUsable() bool {
	return execCommand("ip6tables", "-L", "OUTPUT", "-n").Run() == nil
}

// ensureKillSwitchChainFamily creates the chain for one family and links it into OUTPUT.
func (w *WebSocketAgent) ensureKillSwitchChainFamily(fam killSwitchIPTables) error {
	cmd := execCommand(fam.cmd, "-N", privycsKillSwitchChain)
	if output, err := cmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "Chain already exists") {
			return fmt.Errorf("failed to create %s chain: %v - %s", fam.cmd, err, output)
		}
	}

	cmd = execCommand(fam.cmd, "-C", "OUTPUT", "-j", privycsKillSwitchChain)
	if err := cmd.Run(); err != nil {
		cmd = execCommand(fam.cmd, "-I", "OUTPUT", "1", "-j", privycsKillSwitchChain)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to insert %s chain into OUTPUT: %v - %s", fam.cmd, err, output)
		}
	}
	return nil
}

// buildKillSwitchRules renders the *-restore program for one family. The v6 variant
// adds ICMPv6 (mandatory - neighbour discovery/RA/PMTU; without it IPv6 cannot
// function, so even the allowed endpoint is unreachable) and uses DHCPv6 ports.
func (w *WebSocketAgent) buildKillSwitchRules(fam killSwitchIPTables, allowedIPs []string) string {
	var b strings.Builder
	b.WriteString("*filter\n")
	b.WriteString(fmt.Sprintf(":%s - [0:0]\n", privycsKillSwitchChain))
	b.WriteString(fmt.Sprintf("-F %s\n", privycsKillSwitchChain))
	b.WriteString(fmt.Sprintf("-A %s -o lo -j RETURN\n", privycsKillSwitchChain))
	b.WriteString(fmt.Sprintf("-A %s -m conntrack --ctstate ESTABLISHED,RELATED -j RETURN\n", privycsKillSwitchChain))
	if fam.v6 {
		b.WriteString(fmt.Sprintf("-A %s -p ipv6-icmp -j RETURN\n", privycsKillSwitchChain))
	}
	b.WriteString(fmt.Sprintf("-A %s -p udp --dport 53 -j RETURN\n", privycsKillSwitchChain))
	b.WriteString(fmt.Sprintf("-A %s -p tcp --dport 53 -j RETURN\n", privycsKillSwitchChain))
	if fam.v6 {
		b.WriteString(fmt.Sprintf("-A %s -p udp --dport 546:547 -j RETURN\n", privycsKillSwitchChain))
	} else {
		b.WriteString(fmt.Sprintf("-A %s -p udp --dport 67:68 -j RETURN\n", privycsKillSwitchChain))
	}
	for _, ip := range allowedIPs {
		b.WriteString(fmt.Sprintf("-A %s -d %s -j RETURN\n", privycsKillSwitchChain, ip))
	}
	for _, iface := range []string{"wg+", "tun+", "xfrm+"} {
		b.WriteString(fmt.Sprintf("-A %s -o %s -j RETURN\n", privycsKillSwitchChain, iface))
	}
	b.WriteString(fmt.Sprintf("-A %s -j DROP\n", privycsKillSwitchChain))
	b.WriteString("COMMIT\n")
	return b.String()
}

// applyKillSwitchFamily rebuilds one family's chain atomically, with a per-rule fallback.
func (w *WebSocketAgent) applyKillSwitchFamily(fam killSwitchIPTables, allowedIPs []string) error {
	if err := w.ensureKillSwitchChainFamily(fam); err != nil {
		return err
	}
	cmd := execCommand(fam.restore, "--noflush")
	cmd.Stdin = strings.NewReader(w.buildKillSwitchRules(fam, allowedIPs))
	if output, err := cmd.CombinedOutput(); err != nil {
		logger.Info("[KillSwitch] %s failed, using fallback: %v - %s", fam.restore, err, output)
		return w.applyKillSwitchFamilyFallback(fam, allowedIPs)
	}
	return nil
}

// applyKillSwitchFamilyFallback applies one family's rules one by one.
func (w *WebSocketAgent) applyKillSwitchFamilyFallback(fam killSwitchIPTables, allowedIPs []string) error {
	_ = execCommand(fam.cmd, "-F", privycsKillSwitchChain).Run() // chain might be empty

	if output, err := execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-o", "lo", "-j", "RETURN").CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add %s loopback rule: %v - %s", fam.cmd, err, output)
	}
	if output, err := execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED", "-j", "RETURN").CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add %s conntrack rule: %v - %s", fam.cmd, err, output)
	}
	if fam.v6 {
		_ = execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-p", "ipv6-icmp", "-j", "RETURN").Run()
	}
	_ = execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-p", "udp", "--dport", "53", "-j", "RETURN").Run()
	_ = execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-p", "tcp", "--dport", "53", "-j", "RETURN").Run()
	if fam.v6 {
		_ = execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-p", "udp", "--dport", "546:547", "-j", "RETURN").Run()
	} else {
		_ = execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-p", "udp", "--dport", "67:68", "-j", "RETURN").Run()
	}
	for _, ip := range allowedIPs {
		_ = execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-d", ip, "-j", "RETURN").Run()
	}
	for _, iface := range []string{"wg+", "tun+", "xfrm+"} {
		_ = execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-o", iface, "-j", "RETURN").Run()
	}
	if output, err := execCommand(fam.cmd, "-A", privycsKillSwitchChain, "-j", "DROP").CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add %s DROP rule: %v - %s", fam.cmd, err, output)
	}
	return nil
}

// applyKillSwitchRules rebuilds the kill switch across both address families. IPv4 is
// always enforced; IPv6 is enforced whenever ip6tables is usable, and a failure to
// secure a present IPv6 stack is a hard error -- reporting the switch active while
// IPv6 leaks is exactly the lie this closes.
func (w *WebSocketAgent) applyKillSwitchRules(allowedIPs []string) error {
	v4, v6 := splitAllowedIPsByFamily(allowedIPs)

	if err := w.applyKillSwitchFamily(killSwitchV4, v4); err != nil {
		return err
	}

	if w.ip6tablesUsable() {
		if err := w.applyKillSwitchFamily(killSwitchV6, v6); err != nil {
			return fmt.Errorf("ipv6 kill switch: %w", err)
		}
	} else {
		logger.Info("[KillSwitch] ip6tables not usable; no IPv6 firewall path to secure, skipping v6")
	}
	return nil
}

// removeKillSwitchChainFamily tears down one family's chain. Best-effort: -D/-F/-X all
// fail benignly when the chain was never there (already-disabled = desired state).
func (w *WebSocketAgent) removeKillSwitchChainFamily(fam killSwitchIPTables) error {
	_ = execCommand(fam.cmd, "-D", "OUTPUT", "-j", privycsKillSwitchChain).Run()
	_ = execCommand(fam.cmd, "-F", privycsKillSwitchChain).Run()
	cmd := execCommand(fam.cmd, "-X", privycsKillSwitchChain)
	if output, err := cmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "No chain") &&
			!strings.Contains(string(output), "does a matching rule exist") {
			return fmt.Errorf("failed to delete %s chain: %v - %s", fam.cmd, err, output)
		}
	}
	return nil
}

// removeKillSwitchRules removes the kill switch chain from both families.
func (w *WebSocketAgent) removeKillSwitchRules() error {
	if err := w.removeKillSwitchChainFamily(killSwitchV4); err != nil {
		return err
	}
	if w.ip6tablesUsable() {
		if err := w.removeKillSwitchChainFamily(killSwitchV6); err != nil {
			return fmt.Errorf("ipv6 kill switch: %w", err)
		}
	}
	return nil
}

// sendKillSwitchResponse sends a kill switch status response to the gateway
func (w *WebSocketAgent) sendKillSwitchResponse(status, message string) {
	_ = w.sendMessage(GatewayMessage{
		Type: "killswitch_status",
		Data: map[string]interface{}{
			"status":  status,
			"message": message,
		},
	})
}
