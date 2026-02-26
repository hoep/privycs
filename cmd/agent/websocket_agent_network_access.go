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
	SourceIP        string                        `json:"source_ip"`
	Protocol        string                        `json:"protocol"`
	UserID          string                        `json:"user_id"`
	UserName        string                        `json:"user_name"`
	AllowedNetworks []NetworkAccessEntryAgent      `json:"allowed_networks"`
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
func (w *WebSocketAgent) applyNetworkAccessRules(rules []NetworkAccessRuleAgent) error {
	// Step 1: Ensure chain exists
	w.ensureAccessChain()

	// Step 2: Flush the chain (atomic rebuild)
	flushCmd := execCommand("iptables", "-F", privycsAccessChain)
	if out, err := flushCmd.CombinedOutput(); err != nil {
		logger.Error("Failed to flush %s chain: %v (%s)", privycsAccessChain, err, strings.TrimSpace(string(out)))
		return fmt.Errorf("flush chain failed: %w", err)
	}

	// Step 3: Add ESTABLISHED,RELATED accept (return traffic always works)
	w.addAccessRule("-m", "state", "--state", "ESTABLISHED,RELATED", "-j", "ACCEPT")

	// Step 4: Allow DNS to management IPs from all VPN subnets
	vpnSubnets := w.detectVPNSubnets()
	mgmtIPs := w.detectManagementIPs()
	for _, subnet := range vpnSubnets {
		for _, mgmtIP := range mgmtIPs {
			w.addAccessRule("-s", subnet, "-d", mgmtIP, "-p", "udp", "--dport", "53", "-j", "ACCEPT")
			w.addAccessRule("-s", subnet, "-d", mgmtIP, "-p", "tcp", "--dport", "53", "-j", "ACCEPT")
		}
	}

	// Step 5: Per-client rules
	for _, rule := range rules {
		sourceIP := rule.SourceIP
		if sourceIP == "" {
			continue
		}

		// Normalize source IP to /32 if not already CIDR
		if !strings.Contains(sourceIP, "/") {
			sourceIP = sourceIP + "/32"
		}

		// Allow traffic to the VPN subnet itself (for inter-client and management)
		for _, subnet := range vpnSubnets {
			w.addAccessRule("-s", sourceIP, "-d", subnet, "-j", "ACCEPT")
		}

		// Add explicit DENY rules first (iptables is first-match, deny must precede accept)
		for _, network := range rule.AllowedNetworks {
			if network.NetworkCIDR == "" || network.AccessType != "deny" {
				continue
			}
			w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR, "-j", "DROP")
		}

		// Add ACCEPT rules for each allowed network
		for _, network := range rule.AllowedNetworks {
			if network.NetworkCIDR == "" || network.AccessType == "deny" {
				continue
			}

			switch network.AccessType {
			case "full":
				// Full access - allow all traffic to this network
				w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR, "-j", "ACCEPT")

			case "ssh_only":
				// SSH only - TCP port 22
				w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR, "-p", "tcp", "--dport", "22", "-j", "ACCEPT")

			case "web_only":
				// Web only - TCP ports 80 and 443
				w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR, "-p", "tcp", "--dport", "80", "-j", "ACCEPT")
				w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR, "-p", "tcp", "--dport", "443", "-j", "ACCEPT")

			case "rdp_only":
				// RDP only - TCP port 3389
				w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR, "-p", "tcp", "--dport", "3389", "-j", "ACCEPT")

			case "custom":
				// Custom access with specific protocols/ports
				if len(network.AllowedPorts) > 0 {
					for _, port := range network.AllowedPorts {
						portStr := fmt.Sprintf("%d", port)
						if len(network.AllowedProtocols) > 0 {
							for _, proto := range network.AllowedProtocols {
								w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR,
									"-p", proto, "--dport", portStr, "-j", "ACCEPT")
							}
						} else {
							// Default to TCP if no protocol specified
							w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR,
								"-p", "tcp", "--dport", portStr, "-j", "ACCEPT")
						}
					}
				} else if len(network.AllowedProtocols) > 0 {
					// Protocol-level access without port restriction
					for _, proto := range network.AllowedProtocols {
						w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR,
							"-p", proto, "-j", "ACCEPT")
					}
				} else {
					// Custom with no restrictions = full access
					w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR, "-j", "ACCEPT")
				}

			default:
				// Unknown access type - treat as full
				w.addAccessRule("-s", sourceIP, "-d", network.NetworkCIDR, "-j", "ACCEPT")
			}
		}

		// Default DROP for private/internal networks only (not internet)
		// VPN access control restricts which internal networks a user can reach.
		// Public internet traffic (cloud services, IoT apps, etc.) must always pass.
		w.addAccessRule("-s", sourceIP, "-d", "10.0.0.0/8", "-j", "DROP")
		w.addAccessRule("-s", sourceIP, "-d", "172.16.0.0/12", "-j", "DROP")
		w.addAccessRule("-s", sourceIP, "-d", "192.168.0.0/16", "-j", "DROP")

		logger.Info("Access rules applied for %s (%s): %d allowed networks",
			rule.UserName, sourceIP, len(rule.AllowedNetworks))
	}

	// Step 6: Default RETURN (unassigned peers pass through unrestricted)
	w.addAccessRule("-j", "RETURN")

	logger.Info("PRIVYCS-ACCESS chain rebuilt: %d client rules, %d VPN subnets", len(rules), len(vpnSubnets))
	return nil
}

// ensureAccessChain creates the PRIVYCS-ACCESS chain and inserts it into FORWARD
func (w *WebSocketAgent) ensureAccessChain() {
	// Create chain (ignore error if it exists)
	createCmd := execCommand("iptables", "-N", privycsAccessChain)
	createCmd.Run() // ignore "Chain already exists" error

	// Check if chain is referenced in FORWARD
	checkCmd := execCommand("iptables", "-C", "FORWARD", "-j", privycsAccessChain)
	if checkCmd.Run() != nil {
		// Insert at position 1 in FORWARD chain
		insertCmd := execCommand("iptables", "-I", "FORWARD", "1", "-j", privycsAccessChain)
		if out, err := insertCmd.CombinedOutput(); err != nil {
			logger.Error("Failed to insert %s into FORWARD: %v (%s)",
				privycsAccessChain, err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Inserted %s chain into FORWARD", privycsAccessChain)
		}
	}
}

// addAccessRule adds a single rule to the PRIVYCS-ACCESS chain
func (w *WebSocketAgent) addAccessRule(args ...string) {
	fullArgs := append([]string{"-A", privycsAccessChain}, args...)
	cmd := execCommand("iptables", fullArgs...)
	if out, err := cmd.CombinedOutput(); err != nil {
		logger.Debug("Failed to add access rule: iptables %s: %v (%s)",
			strings.Join(fullArgs, " "), err, strings.TrimSpace(string(out)))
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
