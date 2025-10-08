package main

import (
	"os/exec"
	"strings"
)

// FirewallSystemInfo represents firewall system information
type FirewallSystemInfo struct {
	IptablesActive  bool `json:"iptables_active"`
	Ip6tablesActive bool `json:"ip6tables_active"`
}

// getFirewallSystemInfo collects firewall system information
func (w *WebSocketAgent) getFirewallSystemInfo() FirewallSystemInfo {
	info := FirewallSystemInfo{}

	// Check iptables (count rules in INPUT chain)
	info.IptablesActive = w.checkIptablesActive("iptables")
	info.Ip6tablesActive = w.checkIptablesActive("ip6tables")

	return info
}

// checkIptablesActive checks if iptables has any rules configured
func (w *WebSocketAgent) checkIptablesActive(command string) bool {
	cmd := exec.Command("sudo", command, "-L", "INPUT", "-n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}

	// Count non-header lines (more than 2 lines means there are rules)
	lines := strings.Split(string(output), "\n")
	return len(lines) > 2
}
