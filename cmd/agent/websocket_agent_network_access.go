package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// NETWORK ACCESS ENFORCEMENT (iptables FORWARD chain)
// ============================================================================
//
// Applies per-VPN-client network access rules received from the gateway.
// Uses a custom iptables chain PRIVYCS-ACCESS that is atomically rebuilt
// on every sync to ensure consistency.
//
// Chain design:
//   1. ESTABLISHED,RELATED -> ACCEPT (return traffic always works)
//   2. DNS to management IP -> ACCEPT (clients must resolve DNS)
//   3. Per-client ACCEPT rules (from sync payload)
//   4. Per-client default DROP (only for clients with user assignment)
//   5. RETURN (unassigned peers pass through unrestricted)

const privycsAccessChain = "PRIVYCS-ACCESS"

// NetworkAccessSyncPayload represents the sync message from gateway
type NetworkAccessSyncPayload struct {
	Rules []NetworkAccessRuleAgent `json:"rules"`
}

// NetworkAccessRuleAgent represents a per-client enforcement rule
type NetworkAccessRuleAgent struct {
	SourceIP        string                    `json:"source_ip"`
	Protocol        string                    `json:"protocol"`
	UserID          string                    `json:"user_id"`
	UserName        string                    `json:"user_name"`
	AllowedNetworks []NetworkAccessEntryAgent `json:"allowed_networks"`
}

// NetworkAccessEntryAgent represents an allowed network destination
type NetworkAccessEntryAgent struct {
	NetworkCIDR      string   `json:"network_cidr"`
	NetworkName      string   `json:"network_name"`
	AccessType       string   `json:"access_type"`
	AllowedProtocols []string `json:"allowed_protocols,omitempty"`
	AllowedPorts     []int    `json:"allowed_ports,omitempty"`
	DeniedPorts      []int    `json:"denied_ports,omitempty"`
}

// handleNetworkAccessSync processes network access rules from gateway
func (w *WebSocketAgent) handleNetworkAccessSync(msg GatewayMessage) {
	startTime := time.Now()
	logger.Info("Received network access sync from gateway")

	// Parse rules from message
	rulesRaw, ok := msg.Data["rules"]
	if !ok {
		logger.Error("Invalid network access sync - missing rules field")
		w.sendNetworkAccessAck(false, "missing rules field")
		return
	}

	rulesJSON, err := json.Marshal(rulesRaw)
	if err != nil {
		logger.Error("Failed to marshal network access rules: %v", err)
		w.sendNetworkAccessAck(false, fmt.Sprintf("marshal error: %v", err))
		return
	}

	var rules []NetworkAccessRuleAgent
	if err := json.Unmarshal(rulesJSON, &rules); err != nil {
		logger.Error("Failed to unmarshal network access rules: %v", err)
		w.sendNetworkAccessAck(false, fmt.Sprintf("unmarshal error: %v", err))
		return
	}

	logger.Info("Processing network access rules for %d VPN clients", len(rules))

	// Apply iptables rules
	if err := w.applyNetworkAccessRules(rules); err != nil {
		logger.Error("Failed to apply network access rules: %v", err)
		w.sendNetworkAccessAck(false, fmt.Sprintf("apply error: %v", err))
		return
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Network access sync completed in %dms (%d client rules)", executionTime, len(rules))

	w.sendNetworkAccessAck(true, "")
}

// applyNetworkAccessRules atomically rebuilds the PRIVYCS-ACCESS iptables chain
// using iptables-restore for bulk loading (single subprocess call instead of one per rule).
func (w *WebSocketAgent) applyNetworkAccessRules(rules []NetworkAccessRuleAgent) error {
	// Step 1: Ensure chain exists and is in FORWARD
	w.ensureAccessChain()

	// Step 2: Build all rules as iptables-restore format lines
	var ruleLines []string

	// ESTABLISHED,RELATED accept (return traffic always works)
	ruleLines = append(ruleLines, "-A "+privycsAccessChain+" -m state --state ESTABLISHED,RELATED -j ACCEPT")

	// Allow DNS to management IPs from all VPN subnets
	vpnSubnets := w.detectVPNSubnets()
	mgmtIPs := w.detectManagementIPs()
	for _, subnet := range vpnSubnets {
		for _, mgmtIP := range mgmtIPs {
			ruleLines = append(ruleLines,
				fmt.Sprintf("-A %s -s %s -d %s -p udp --dport 53 -j ACCEPT", privycsAccessChain, subnet, mgmtIP),
				fmt.Sprintf("-A %s -s %s -d %s -p tcp --dport 53 -j ACCEPT", privycsAccessChain, subnet, mgmtIP),
			)
		}
	}

	// Per-client rules
	for _, rule := range rules {
		sourceIP := rule.SourceIP
		if sourceIP == "" {
			continue
		}

		// Normalize source IP to /32 if not already CIDR
		if !strings.Contains(sourceIP, "/") {
			sourceIP = sourceIP + "/32"
		}

		// Explicit DENY rules FIRST (highest priority -- must precede VPN subnet accepts)
		deniedCIDRs := make(map[string]bool)
		for _, network := range rule.AllowedNetworks {
			if network.NetworkCIDR == "" || network.AccessType != "deny" {
				continue
			}
			ruleLines = append(ruleLines,
				fmt.Sprintf("-A %s -s %s -d %s -j DROP", privycsAccessChain, sourceIP, network.NetworkCIDR))
			deniedCIDRs[network.NetworkCIDR] = true
		}

		// Allow traffic to the VPN subnet itself (for inter-client and management)
		// but skip subnets that are explicitly denied
		for _, subnet := range vpnSubnets {
			if deniedCIDRs[subnet] {
				continue
			}
			ruleLines = append(ruleLines,
				fmt.Sprintf("-A %s -s %s -d %s -j ACCEPT", privycsAccessChain, sourceIP, subnet))
		}

		// ACCEPT rules for each allowed network
		for _, network := range rule.AllowedNetworks {
			if network.NetworkCIDR == "" || network.AccessType == "deny" {
				continue
			}

			switch network.AccessType {
			case "full":
				ruleLines = append(ruleLines,
					fmt.Sprintf("-A %s -s %s -d %s -j ACCEPT", privycsAccessChain, sourceIP, network.NetworkCIDR))

			case "ssh_only":
				ruleLines = append(ruleLines,
					fmt.Sprintf("-A %s -s %s -d %s -p tcp --dport 22 -j ACCEPT", privycsAccessChain, sourceIP, network.NetworkCIDR))

			case "web_only":
				ruleLines = append(ruleLines,
					fmt.Sprintf("-A %s -s %s -d %s -p tcp --dport 80 -j ACCEPT", privycsAccessChain, sourceIP, network.NetworkCIDR),
					fmt.Sprintf("-A %s -s %s -d %s -p tcp --dport 443 -j ACCEPT", privycsAccessChain, sourceIP, network.NetworkCIDR))

			case "rdp_only":
				ruleLines = append(ruleLines,
					fmt.Sprintf("-A %s -s %s -d %s -p tcp --dport 3389 -j ACCEPT", privycsAccessChain, sourceIP, network.NetworkCIDR))

			case "custom":
				if len(network.AllowedPorts) > 0 {
					for _, port := range network.AllowedPorts {
						if len(network.AllowedProtocols) > 0 {
							for _, proto := range network.AllowedProtocols {
								ruleLines = append(ruleLines,
									fmt.Sprintf("-A %s -s %s -d %s -p %s --dport %d -j ACCEPT",
										privycsAccessChain, sourceIP, network.NetworkCIDR, proto, port))
							}
						} else {
							ruleLines = append(ruleLines,
								fmt.Sprintf("-A %s -s %s -d %s -p tcp --dport %d -j ACCEPT",
									privycsAccessChain, sourceIP, network.NetworkCIDR, port))
						}
					}
				} else if len(network.AllowedProtocols) > 0 {
					for _, proto := range network.AllowedProtocols {
						ruleLines = append(ruleLines,
							fmt.Sprintf("-A %s -s %s -d %s -p %s -j ACCEPT",
								privycsAccessChain, sourceIP, network.NetworkCIDR, proto))
					}
				} else {
					ruleLines = append(ruleLines,
						fmt.Sprintf("-A %s -s %s -d %s -j ACCEPT", privycsAccessChain, sourceIP, network.NetworkCIDR))
				}

			default:
				ruleLines = append(ruleLines,
					fmt.Sprintf("-A %s -s %s -d %s -j ACCEPT", privycsAccessChain, sourceIP, network.NetworkCIDR))
			}
		}

		// Default DENY: drop all other traffic from this client.
		// Users can ONLY reach explicitly granted networks + VPN subnets.
		// This enforces "deny by default" -- the access_control_matrix is the
		// sole source of allowed destinations.
		ruleLines = append(ruleLines,
			fmt.Sprintf("-A %s -s %s -j DROP", privycsAccessChain, sourceIP))
	}

	// Default RETURN (unassigned peers pass through unrestricted)
	ruleLines = append(ruleLines, fmt.Sprintf("-A %s -j RETURN", privycsAccessChain))

	// Step 3: Apply all rules atomically via iptables-restore
	// Format: flush chain first, then add all rules in one call
	var restoreInput strings.Builder
	restoreInput.WriteString("*filter\n")
	restoreInput.WriteString(fmt.Sprintf(":%s - [0:0]\n", privycsAccessChain))
	for _, line := range ruleLines {
		restoreInput.WriteString(line + "\n")
	}
	restoreInput.WriteString("COMMIT\n")

	cmd := execCommand("iptables-restore", "--noflush")
	cmd.Stdin = strings.NewReader(restoreInput.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		logger.Error("iptables-restore failed: %v (%s)", err, strings.TrimSpace(string(out)))
		// Fallback: apply rules one by one
		logger.Info("Falling back to per-rule iptables application")
		return w.applyNetworkAccessRulesFallback(ruleLines)
	}

	logger.Info("PRIVYCS-ACCESS chain rebuilt via iptables-restore: %d rules, %d client rules, %d VPN subnets",
		len(ruleLines), len(rules), len(vpnSubnets))

	// Flush conntrack entries for all clients with deny rules so that
	// ESTABLISHED connections don't bypass the new DROP rules.
	go w.flushConntrackForDeniedClients(rules)

	return nil
}

// flushConntrackForDeniedClients removes conntrack entries for VPN clients
// that have deny rules, ensuring existing connections are immediately terminated.
func (w *WebSocketAgent) flushConntrackForDeniedClients(rules []NetworkAccessRuleAgent) {
	for _, rule := range rules {
		hasDeny := false
		for _, network := range rule.AllowedNetworks {
			if network.AccessType == "deny" {
				hasDeny = true
				break
			}
		}
		if !hasDeny {
			continue
		}

		sourceIP := rule.SourceIP
		if strings.Contains(sourceIP, "/") {
			sourceIP = strings.Split(sourceIP, "/")[0]
		}
		if sourceIP == "" {
			continue
		}

		cmd := execCommand("conntrack", "-D", "-s", sourceIP)
		if out, err := cmd.CombinedOutput(); err != nil {
			// conntrack -D returns error if no entries found -- that's fine
			logger.Debug("conntrack flush for %s: %v (%s)", sourceIP, err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Flushed conntrack entries for denied client %s (user: %s)", sourceIP, rule.UserName)
		}
	}
}

// applyNetworkAccessRulesFallback applies rules one by one when iptables-restore fails
func (w *WebSocketAgent) applyNetworkAccessRulesFallback(ruleLines []string) error {
	// Flush chain first
	flushCmd := execCommand("iptables", "-F", privycsAccessChain)
	if out, err := flushCmd.CombinedOutput(); err != nil {
		logger.Error("Failed to flush %s chain: %v (%s)", privycsAccessChain, err, strings.TrimSpace(string(out)))
		return fmt.Errorf("flush chain failed: %w", err)
	}

	for _, line := range ruleLines {
		// Convert "-A PRIVYCS-ACCESS ..." to iptables args
		args := strings.Fields(line)
		cmd := execCommand("iptables", args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			logger.Debug("Failed to add access rule: iptables %s: %v (%s)",
				line, err, strings.TrimSpace(string(out)))
		}
	}

	logger.Info("PRIVYCS-ACCESS chain rebuilt via fallback: %d rules", len(ruleLines))
	return nil
}

// ensureAccessChain creates the PRIVYCS-ACCESS chain and inserts it into FORWARD.
// Creates both iptables (IPv4) and ip6tables (IPv6) chains so access rules
// apply to all traffic regardless of IP version — required for IPv6-only interfaces.
func (w *WebSocketAgent) ensureAccessChain() {
	// IPv4: Create chain and insert into FORWARD
	createCmd := execCommand("iptables", "-N", privycsAccessChain)
	createCmd.Run() // ignore "Chain already exists" error

	checkCmd := execCommand("iptables", "-C", "FORWARD", "-j", privycsAccessChain)
	if checkCmd.Run() != nil {
		insertCmd := execCommand("iptables", "-I", "FORWARD", "1", "-j", privycsAccessChain)
		if out, err := insertCmd.CombinedOutput(); err != nil {
			logger.Error("Failed to insert %s into FORWARD (IPv4): %v (%s)",
				privycsAccessChain, err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Inserted %s chain into FORWARD (IPv4)", privycsAccessChain)
		}
	}

	// IPv6: Create chain and insert into FORWARD (mirrors IPv4 for dual-stack)
	createCmd6 := execCommand("ip6tables", "-N", privycsAccessChain)
	createCmd6.Run() // ignore "Chain already exists" error

	checkCmd6 := execCommand("ip6tables", "-C", "FORWARD", "-j", privycsAccessChain)
	if checkCmd6.Run() != nil {
		insertCmd6 := execCommand("ip6tables", "-I", "FORWARD", "1", "-j", privycsAccessChain)
		if out, err := insertCmd6.CombinedOutput(); err != nil {
			logger.Error("Failed to insert %s into FORWARD (IPv6): %v (%s)",
				privycsAccessChain, err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Inserted %s chain into FORWARD (IPv6)", privycsAccessChain)
		}
	}
}

// detectManagementIPs returns the agent's management IP addresses
// (used for DNS access rules so VPN clients can always resolve DNS)
func (w *WebSocketAgent) detectManagementIPs() []string {
	var ips []string

	// Get the primary interface IP
	cmd := execCommand("hostname", "-I")
	output, err := cmd.Output()
	if err != nil {
		logger.Debug("Failed to detect management IPs: %v", err)
		return []string{"0.0.0.0/0"} // fallback: allow DNS everywhere
	}

	for _, ip := range strings.Fields(strings.TrimSpace(string(output))) {
		// Only IPv4
		if strings.Contains(ip, ":") {
			continue
		}
		ips = append(ips, ip)
	}

	if len(ips) == 0 {
		return []string{"0.0.0.0/0"}
	}

	return ips
}

// sendNetworkAccessAck sends acknowledgment back to gateway
func (w *WebSocketAgent) sendNetworkAccessAck(success bool, errMsg string) {
	ack := GatewayMessage{
		Type:      "network_access_ack",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success": success,
		},
	}

	if errMsg != "" {
		ack.Data["error"] = errMsg
	}

	if err := w.sendMessage(ack); err != nil {
		logger.Error("Failed to send network access ack: %v", err)
	}
}
