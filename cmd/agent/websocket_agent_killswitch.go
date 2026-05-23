package main

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// KILL SWITCH ENFORCEMENT (iptables OUTPUT chain)
// ============================================================================
//
// When enabled, blocks all outbound traffic except:
//   1. VPN server IP (so reconnection works)
//   2. DNS (port 53 UDP/TCP - for name resolution)
//   3. DHCP (ports 67-68 UDP - for network configuration)
//   4. Loopback (localhost traffic always allowed)
//
// Uses a custom iptables chain PRIVYCS-KILLSWITCH inserted into OUTPUT.
// Rules are applied atomically via iptables-restore --noflush.

const privycsKillSwitchChain = "PRIVYCS-KILLSWITCH"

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

// ensureKillSwitchChain creates the kill switch chain and inserts it into OUTPUT if needed
func (w *WebSocketAgent) ensureKillSwitchChain() error {
	// Create chain if it doesn't exist
	cmd := execCommand("iptables", "-N", privycsKillSwitchChain)
	if output, err := cmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "Chain already exists") {
			return fmt.Errorf("failed to create chain: %v - %s", err, output)
		}
	}

	// Check if chain is already referenced in OUTPUT
	cmd = execCommand("iptables", "-C", "OUTPUT", "-j", privycsKillSwitchChain)
	if err := cmd.Run(); err != nil {
		// Not yet inserted, add it
		cmd = execCommand("iptables", "-I", "OUTPUT", "1", "-j", privycsKillSwitchChain)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to insert chain into OUTPUT: %v - %s", err, output)
		}
	}

	return nil
}

// applyKillSwitchRules atomically rebuilds the kill switch chain
func (w *WebSocketAgent) applyKillSwitchRules(allowedIPs []string) error {
	if err := w.ensureKillSwitchChain(); err != nil {
		return err
	}

	// Build iptables-restore rules for atomic application
	var rules strings.Builder
	rules.WriteString("*filter\n")
	rules.WriteString(fmt.Sprintf(":%s - [0:0]\n", privycsKillSwitchChain))

	// Flush existing rules in our chain
	rules.WriteString(fmt.Sprintf("-F %s\n", privycsKillSwitchChain))

	// Rule 1: Allow loopback
	rules.WriteString(fmt.Sprintf("-A %s -o lo -j RETURN\n", privycsKillSwitchChain))

	// Rule 2: Allow established/related connections
	rules.WriteString(fmt.Sprintf("-A %s -m conntrack --ctstate ESTABLISHED,RELATED -j RETURN\n", privycsKillSwitchChain))

	// Rule 3: Allow DNS (UDP and TCP port 53)
	rules.WriteString(fmt.Sprintf("-A %s -p udp --dport 53 -j RETURN\n", privycsKillSwitchChain))
	rules.WriteString(fmt.Sprintf("-A %s -p tcp --dport 53 -j RETURN\n", privycsKillSwitchChain))

	// Rule 4: Allow DHCP (UDP ports 67-68)
	rules.WriteString(fmt.Sprintf("-A %s -p udp --dport 67:68 -j RETURN\n", privycsKillSwitchChain))

	// Rule 5: Allow traffic to VPN server IPs
	for _, ip := range allowedIPs {
		ip = strings.TrimSpace(ip)
		if ip == "" {
			continue
		}
		// Handle IP:port format - extract just the IP
		if strings.Contains(ip, ":") {
			parts := strings.SplitN(ip, ":", 2)
			ip = parts[0]
		}
		rules.WriteString(fmt.Sprintf("-A %s -d %s -j RETURN\n", privycsKillSwitchChain, ip))
	}

	// Rule 6: Allow traffic through VPN tunnel interfaces (wg*, tun*, xfrm*)
	rules.WriteString(fmt.Sprintf("-A %s -o wg+ -j RETURN\n", privycsKillSwitchChain))
	rules.WriteString(fmt.Sprintf("-A %s -o tun+ -j RETURN\n", privycsKillSwitchChain))
	rules.WriteString(fmt.Sprintf("-A %s -o xfrm+ -j RETURN\n", privycsKillSwitchChain))

	// Rule 7: DROP everything else
	rules.WriteString(fmt.Sprintf("-A %s -j DROP\n", privycsKillSwitchChain))

	rules.WriteString("COMMIT\n")

	// Apply atomically using iptables-restore --noflush
	cmd := execCommand("iptables-restore", "--noflush")
	cmd.Stdin = strings.NewReader(rules.String())

	if output, err := cmd.CombinedOutput(); err != nil {
		// Fallback: apply rules one by one
		logger.Info("[KillSwitch] iptables-restore failed, using fallback: %v - %s", err, output)
		return w.applyKillSwitchRulesFallback(allowedIPs)
	}

	return nil
}

// applyKillSwitchRulesFallback applies rules one by one if iptables-restore fails
func (w *WebSocketAgent) applyKillSwitchRulesFallback(allowedIPs []string) error {
	// Flush existing rules
	cmd := execCommand("iptables", "-F", privycsKillSwitchChain)
	_ = cmd.Run() // Ignore error - chain might be empty

	// Allow loopback
	cmd = execCommand("iptables", "-A", privycsKillSwitchChain, "-o", "lo", "-j", "RETURN")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add loopback rule: %v - %s", err, output)
	}

	// Allow established/related
	cmd = execCommand("iptables", "-A", privycsKillSwitchChain, "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED", "-j", "RETURN")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add conntrack rule: %v - %s", err, output)
	}

	// Allow DNS
	cmd = execCommand("iptables", "-A", privycsKillSwitchChain, "-p", "udp", "--dport", "53", "-j", "RETURN")
	_ = cmd.Run()
	cmd = execCommand("iptables", "-A", privycsKillSwitchChain, "-p", "tcp", "--dport", "53", "-j", "RETURN")
	_ = cmd.Run()

	// Allow DHCP
	cmd = execCommand("iptables", "-A", privycsKillSwitchChain, "-p", "udp", "--dport", "67:68", "-j", "RETURN")
	_ = cmd.Run()

	// Allow VPN server IPs
	for _, ip := range allowedIPs {
		ip = strings.TrimSpace(ip)
		if ip == "" {
			continue
		}
		if strings.Contains(ip, ":") {
			parts := strings.SplitN(ip, ":", 2)
			ip = parts[0]
		}
		cmd = execCommand("iptables", "-A", privycsKillSwitchChain, "-d", ip, "-j", "RETURN")
		_ = cmd.Run()
	}

	// Allow VPN tunnel interfaces
	for _, iface := range []string{"wg+", "tun+", "xfrm+"} {
		cmd = execCommand("iptables", "-A", privycsKillSwitchChain, "-o", iface, "-j", "RETURN")
		_ = cmd.Run()
	}

	// DROP everything else
	cmd = execCommand("iptables", "-A", privycsKillSwitchChain, "-j", "DROP")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add DROP rule: %v - %s", err, output)
	}

	return nil
}

// removeKillSwitchRules removes the kill switch chain and all its rules
func (w *WebSocketAgent) removeKillSwitchRules() error {
	// Remove reference from OUTPUT chain
	cmd := execCommand("iptables", "-D", "OUTPUT", "-j", privycsKillSwitchChain)
	_ = cmd.Run() // Ignore error - might not exist

	// Flush chain rules
	cmd = execCommand("iptables", "-F", privycsKillSwitchChain)
	_ = cmd.Run()

	// Delete chain
	cmd = execCommand("iptables", "-X", privycsKillSwitchChain)
	if output, err := cmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "No chain") &&
			!strings.Contains(string(output), "does a matching rule exist") {
			return fmt.Errorf("failed to delete chain: %v - %s", err, output)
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
