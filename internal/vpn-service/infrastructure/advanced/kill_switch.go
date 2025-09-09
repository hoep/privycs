package advanced

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// KillSwitch provides network kill switch functionality for VPN connections
type KillSwitch struct {
	enabled        bool
	vpnInterface   string
	mode           string // strict, relaxed, custom
	allowedSubnets []string
	blockedSubnets []string
	allowedPorts   []int
	blockedPorts   []int
	dnsServers     []string
	rules          []FirewallRule
	backupRules    []FirewallRule
	mutex          sync.RWMutex
	monitoring     bool
	leakProtection bool
}

// FirewallRule represents an iptables/nftables rule
type FirewallRule struct {
	Table    string `json:"table"`
	Chain    string `json:"chain"`
	Rule     string `json:"rule"`
	Priority int    `json:"priority"`
	Type     string `json:"type"` // block, allow, nat, mangle
	Enabled  bool   `json:"enabled"`
}

// KillSwitchConfig represents kill switch configuration
type KillSwitchConfig struct {
	Mode              string   `json:"mode"`
	VPNInterface      string   `json:"vpn_interface"`
	AllowLAN          bool     `json:"allow_lan"`
	AllowLoopback     bool     `json:"allow_loopback"`
	AllowedSubnets    []string `json:"allowed_subnets"`
	BlockedSubnets    []string `json:"blocked_subnets"`
	AllowedPorts      []int    `json:"allowed_ports"`
	BlockedPorts      []int    `json:"blocked_ports"`
	DNSServers        []string `json:"dns_servers"`
	LeakProtection    bool     `json:"leak_protection"`
	IPv6Protection    bool     `json:"ipv6_protection"`
	DNSLeakProtection bool     `json:"dns_leak_protection"`
	WebRTCProtection  bool     `json:"webrtc_protection"`
	AutoReconnect     bool     `json:"auto_reconnect"`
	ReconnectInterval int      `json:"reconnect_interval"`
}

// LeakTest represents results of a leak test
type LeakTest struct {
	Timestamp    time.Time     `json:"timestamp"`
	DNSLeak      bool          `json:"dns_leak"`
	IPv4Leak     bool          `json:"ipv4_leak"`
	IPv6Leak     bool          `json:"ipv6_leak"`
	WebRTCLeak   bool          `json:"webrtc_leak"`
	TorrentLeak  bool          `json:"torrent_leak"`
	LeakedIPs    []string      `json:"leaked_ips"`
	LeakedDNS    []string      `json:"leaked_dns"`
	TestDuration time.Duration `json:"test_duration"`
	Passed       bool          `json:"passed"`
}

// NewKillSwitch creates a new kill switch instance
func NewKillSwitch() *KillSwitch {
	return &KillSwitch{
		enabled:        false,
		mode:           "strict",
		allowedSubnets: make([]string, 0),
		blockedSubnets: make([]string, 0),
		allowedPorts:   make([]int, 0),
		blockedPorts:   make([]int, 0),
		dnsServers:     make([]string, 0),
		rules:          make([]FirewallRule, 0),
		backupRules:    make([]FirewallRule, 0),
		leakProtection: true,
	}
}

// Enable enables the kill switch with the specified configuration
func (ks *KillSwitch) Enable(ctx context.Context, config *KillSwitchConfig) error {
	if config == nil {
		return fmt.Errorf("kill switch configuration cannot be nil")
	}

	if config.VPNInterface == "" {
		return fmt.Errorf("VPN interface must be specified")
	}

	// Validate mode early to avoid unnecessary operations
	validModes := []string{"strict", "relaxed", "custom"}
	validMode := false
	for _, mode := range validModes {
		if config.Mode == mode {
			validMode = true
			break
		}
	}
	if !validMode {
		return fmt.Errorf("unsupported kill switch mode: %s", config.Mode)
	}

	ks.mutex.Lock()
	defer ks.mutex.Unlock()

	if ks.enabled {
		return fmt.Errorf("kill switch is already enabled")
	}

	// Backup current firewall rules
	if err := ks.backupFirewallRules(ctx); err != nil {
		return fmt.Errorf("failed to backup firewall rules: %w", err)
	}

	// Apply configuration
	ks.vpnInterface = config.VPNInterface
	ks.mode = config.Mode
	ks.allowedSubnets = config.AllowedSubnets
	ks.blockedSubnets = config.BlockedSubnets
	ks.allowedPorts = config.AllowedPorts
	ks.blockedPorts = config.BlockedPorts
	ks.dnsServers = config.DNSServers
	ks.leakProtection = config.LeakProtection

	// Apply firewall rules based on mode
	switch config.Mode {
	case "strict":
		if err := ks.applyStrictMode(ctx, config); err != nil {
			ks.restoreFirewallRules(ctx)
			return fmt.Errorf("failed to apply strict mode: %w", err)
		}
	case "relaxed":
		if err := ks.applyRelaxedMode(ctx, config); err != nil {
			ks.restoreFirewallRules(ctx)
			return fmt.Errorf("failed to apply relaxed mode: %w", err)
		}
	case "custom":
		if err := ks.applyCustomMode(ctx, config); err != nil {
			ks.restoreFirewallRules(ctx)
			return fmt.Errorf("failed to apply custom mode: %w", err)
		}
	default:
		return fmt.Errorf("unsupported kill switch mode: %s", config.Mode)
	}

	// Apply additional protections
	if config.IPv6Protection {
		if err := ks.blockIPv6(ctx); err != nil {
			return fmt.Errorf("failed to block IPv6: %w", err)
		}
	}

	if config.DNSLeakProtection {
		if err := ks.protectDNS(ctx, config); err != nil {
			return fmt.Errorf("failed to protect DNS: %w", err)
		}
	}

	if config.WebRTCProtection {
		if err := ks.protectWebRTC(ctx); err != nil {
			return fmt.Errorf("failed to protect WebRTC: %w", err)
		}
	}

	// Start monitoring if auto-reconnect is enabled
	if config.AutoReconnect {
		go ks.monitorConnection(ctx, config.ReconnectInterval)
	}

	ks.enabled = true
	return nil
}

// Disable disables the kill switch and restores normal network connectivity
func (ks *KillSwitch) Disable(ctx context.Context) error {
	ks.mutex.Lock()
	defer ks.mutex.Unlock()

	if !ks.enabled {
		return fmt.Errorf("kill switch is not enabled")
	}

	// Stop monitoring
	ks.monitoring = false

	// Remove all firewall rules
	if err := ks.removeFirewallRules(ctx); err != nil {
		return fmt.Errorf("failed to remove firewall rules: %w", err)
	}

	// Restore original firewall rules
	if err := ks.restoreFirewallRules(ctx); err != nil {
		return fmt.Errorf("failed to restore firewall rules: %w", err)
	}

	ks.enabled = false
	ks.rules = []FirewallRule{}

	return nil
}

// applyStrictMode applies strict kill switch rules (blocks all traffic except through VPN)
func (ks *KillSwitch) applyStrictMode(ctx context.Context, config *KillSwitchConfig) error {
	// Drop all traffic by default
	defaultDropRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-j DROP", Priority: 1000, Type: "block"},
		{Table: "filter", Chain: "INPUT", Rule: "-j DROP", Priority: 1000, Type: "block"},
		{Table: "filter", Chain: "FORWARD", Rule: "-j DROP", Priority: 1000, Type: "block"},
	}

	// Allow loopback
	if config.AllowLoopback {
		loopbackRules := []FirewallRule{
			{Table: "filter", Chain: "OUTPUT", Rule: "-o lo -j ACCEPT", Priority: 1, Type: "allow"},
			{Table: "filter", Chain: "INPUT", Rule: "-i lo -j ACCEPT", Priority: 1, Type: "allow"},
		}
		ks.rules = append(ks.rules, loopbackRules...)
	}

	// Allow VPN interface
	vpnRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: fmt.Sprintf("-o %s -j ACCEPT", config.VPNInterface), Priority: 10, Type: "allow"},
		{Table: "filter", Chain: "INPUT", Rule: fmt.Sprintf("-i %s -j ACCEPT", config.VPNInterface), Priority: 10, Type: "allow"},
	}
	ks.rules = append(ks.rules, vpnRules...)

	// Allow VPN connection establishment (usually UDP/1194 or TCP/443)
	for _, port := range config.AllowedPorts {
		portRules := []FirewallRule{
			{Table: "filter", Chain: "OUTPUT", Rule: fmt.Sprintf("-p udp --dport %d -j ACCEPT", port), Priority: 20, Type: "allow"},
			{Table: "filter", Chain: "INPUT", Rule: fmt.Sprintf("-p udp --sport %d -j ACCEPT", port), Priority: 20, Type: "allow"},
		}
		ks.rules = append(ks.rules, portRules...)
	}

	// Allow LAN if configured
	if config.AllowLAN {
		lanSubnets := GetPrivateSubnets()
		for _, subnet := range lanSubnets {
			lanRules := []FirewallRule{
				{Table: "filter", Chain: "OUTPUT", Rule: fmt.Sprintf("-d %s -j ACCEPT", subnet), Priority: 30, Type: "allow"},
				{Table: "filter", Chain: "INPUT", Rule: fmt.Sprintf("-s %s -j ACCEPT", subnet), Priority: 30, Type: "allow"},
			}
			ks.rules = append(ks.rules, lanRules...)
		}
	}

	// Add default drop rules at the end
	ks.rules = append(ks.rules, defaultDropRules...)

	// Apply all rules
	return ks.applyFirewallRules(ctx)
}

// applyRelaxedMode applies relaxed kill switch rules (allows some traffic)
func (ks *KillSwitch) applyRelaxedMode(ctx context.Context, config *KillSwitchConfig) error {
	// Allow all LAN traffic
	var lanRules []FirewallRule
	for _, subnet := range GetPrivateSubnets() {
		lanRules = append(lanRules, FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -j ACCEPT", subnet),
			Priority: 10,
			Type:     "allow",
		})
	}
	ks.rules = append(ks.rules, lanRules...)

	// Block only specified subnets
	for _, subnet := range config.BlockedSubnets {
		blockRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -j DROP", subnet),
			Priority: 50,
			Type:     "block",
		}
		ks.rules = append(ks.rules, blockRule)
	}

	// Allow VPN traffic
	vpnRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: fmt.Sprintf("-o %s -j ACCEPT", config.VPNInterface), Priority: 1, Type: "allow"},
		{Table: "filter", Chain: "INPUT", Rule: fmt.Sprintf("-i %s -j ACCEPT", config.VPNInterface), Priority: 1, Type: "allow"},
	}
	ks.rules = append(ks.rules, vpnRules...)

	return ks.applyFirewallRules(ctx)
}

// applyCustomMode applies custom kill switch rules
func (ks *KillSwitch) applyCustomMode(ctx context.Context, config *KillSwitchConfig) error {
	// Allow specified subnets
	for _, subnet := range config.AllowedSubnets {
		allowRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -j ACCEPT", subnet),
			Priority: 10,
			Type:     "allow",
		}
		ks.rules = append(ks.rules, allowRule)
	}

	// Block specified subnets
	for _, subnet := range config.BlockedSubnets {
		blockRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -j DROP", subnet),
			Priority: 20,
			Type:     "block",
		}
		ks.rules = append(ks.rules, blockRule)
	}

	// Allow specified ports
	for _, port := range config.AllowedPorts {
		portRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-p tcp --dport %d -j ACCEPT", port),
			Priority: 30,
			Type:     "allow",
		}
		ks.rules = append(ks.rules, portRule)
	}

	// Block specified ports
	for _, port := range config.BlockedPorts {
		portRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-p tcp --dport %d -j DROP", port),
			Priority: 40,
			Type:     "block",
		}
		ks.rules = append(ks.rules, portRule)
	}

	return ks.applyFirewallRules(ctx)
}

// blockIPv6 blocks all IPv6 traffic
func (ks *KillSwitch) blockIPv6(ctx context.Context) error {
	ipv6Rules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-p ipv6 -j DROP", Priority: 100, Type: "block"},
		{Table: "filter", Chain: "INPUT", Rule: "-p ipv6 -j DROP", Priority: 100, Type: "block"},
		{Table: "filter", Chain: "FORWARD", Rule: "-p ipv6 -j DROP", Priority: 100, Type: "block"},
	}

	// Use ip6tables for IPv6
	for _, rule := range ipv6Rules {
		args := append([]string{"-t", rule.Table, "-I", rule.Chain, "1"}, strings.Split(rule.Rule, " ")...)
		cmd := exec.CommandContext(ctx, "ip6tables", args...)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to block IPv6: %w", err)
		}
	}

	ks.rules = append(ks.rules, ipv6Rules...)
	return nil
}

// protectDNS prevents DNS leaks
func (ks *KillSwitch) protectDNS(ctx context.Context, config *KillSwitchConfig) error {
	// Block all DNS except through VPN
	dnsRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-p udp --dport 53 -j DROP", Priority: 200, Type: "block"},
		{Table: "filter", Chain: "OUTPUT", Rule: "-p tcp --dport 53 -j DROP", Priority: 200, Type: "block"},
	}

	// Allow specified DNS servers
	for _, dns := range config.DNSServers {
		allowDNS := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -p udp --dport 53 -j ACCEPT", dns),
			Priority: 190,
			Type:     "allow",
		}
		ks.rules = append(ks.rules, allowDNS)
	}

	// Allow DNS through VPN interface
	vpnDNS := FirewallRule{
		Table:    "filter",
		Chain:    "OUTPUT",
		Rule:     fmt.Sprintf("-o %s -p udp --dport 53 -j ACCEPT", config.VPNInterface),
		Priority: 180,
		Type:     "allow",
	}
	ks.rules = append(ks.rules, vpnDNS)

	ks.rules = append(ks.rules, dnsRules...)
	return ks.applyFirewallRules(ctx)
}

// protectWebRTC prevents WebRTC leaks
func (ks *KillSwitch) protectWebRTC(ctx context.Context) error {
	// Block STUN/TURN protocols commonly used by WebRTC
	webrtcPorts := []int{3478, 3479, 5349, 5350} // Common STUN/TURN ports

	for _, port := range webrtcPorts {
		blockRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-p udp --dport %d -j DROP", port),
			Priority: 300,
			Type:     "block",
		}
		ks.rules = append(ks.rules, blockRule)
	}

	return ks.applyFirewallRules(ctx)
}

// applyFirewallRules applies all firewall rules
func (ks *KillSwitch) applyFirewallRules(ctx context.Context) error {
	// Sort rules by priority
	// Apply rules using iptables
	for _, rule := range ks.rules {
		args := append([]string{"-t", rule.Table, "-I", rule.Chain, "1"}, strings.Split(rule.Rule, " ")...)
		cmd := exec.CommandContext(ctx, "iptables", args...)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to apply firewall rule: %w", err)
		}
	}

	return nil
}

// removeFirewallRules removes all kill switch firewall rules
func (ks *KillSwitch) removeFirewallRules(ctx context.Context) error {
	for _, rule := range ks.rules {
		// Convert -I to -D for deletion
		args := append([]string{"-t", rule.Table, "-D", rule.Chain}, strings.Split(rule.Rule, " ")...)
		cmd := exec.CommandContext(ctx, "iptables", args...)
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to remove firewall rule: %v\n", err)
		}
	}

	return nil
}

// backupFirewallRules backs up current firewall rules
func (ks *KillSwitch) backupFirewallRules(ctx context.Context) error {
	// Save current iptables rules
	cmd := exec.CommandContext(ctx, "iptables-save")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to backup firewall rules: %w", err)
	}

	// Store backup (in production, this would be saved to a file)
	ks.backupRules = []FirewallRule{
		{Table: "backup", Chain: "all", Rule: string(output), Priority: 0, Type: "backup"},
	}

	return nil
}

// restoreFirewallRules restores backed up firewall rules
func (ks *KillSwitch) restoreFirewallRules(ctx context.Context) error {
	if len(ks.backupRules) == 0 {
		return nil
	}

	// Restore from backup (in production, this would restore from file)
	for _, backup := range ks.backupRules {
		if backup.Type == "backup" {
			cmd := exec.CommandContext(ctx, "iptables-restore")
			cmd.Stdin = strings.NewReader(backup.Rule)
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to restore firewall rules: %w", err)
			}
		}
	}

	return nil
}

// monitorConnection monitors VPN connection and re-enables kill switch if needed
func (ks *KillSwitch) monitorConnection(ctx context.Context, interval int) {
	ks.monitoring = true
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for ks.monitoring {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !ks.isVPNConnected() {
				fmt.Println("VPN connection lost, enforcing kill switch")
				// Re-apply strict rules
				ks.enforceEmergencyBlock(ctx)
			}
		}
	}
}

// isVPNConnected checks if VPN interface is up and connected
func (ks *KillSwitch) isVPNConnected() bool {
	// Check if interface exists and is up
	cmd := exec.Command("ip", "link", "show", ks.vpnInterface)
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return strings.Contains(string(output), "state UP")
}

// enforceEmergencyBlock blocks all network traffic in emergency
func (ks *KillSwitch) enforceEmergencyBlock(ctx context.Context) error {
	// Drop all traffic immediately
	emergencyRules := []string{
		"iptables -I OUTPUT 1 -j DROP",
		"iptables -I INPUT 1 -j DROP",
		"iptables -I FORWARD 1 -j DROP",
		"ip6tables -I OUTPUT 1 -j DROP",
		"ip6tables -I INPUT 1 -j DROP",
		"ip6tables -I FORWARD 1 -j DROP",
	}

	for _, rule := range emergencyRules {
		cmd := exec.CommandContext(ctx, "sh", "-c", rule)
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to apply emergency rule: %v\n", err)
		}
	}

	return nil
}

// TestForLeaks performs comprehensive leak testing
func (ks *KillSwitch) TestForLeaks(ctx context.Context) (*LeakTest, error) {
	test := &LeakTest{
		Timestamp: time.Now(),
		Passed:    true,
	}

	start := time.Now()

	// Test DNS leaks
	if leaked := ks.testDNSLeak(ctx); leaked {
		test.DNSLeak = true
		test.Passed = false
	}

	// Test IPv4 leaks
	if leakedIPs := ks.testIPv4Leak(ctx); len(leakedIPs) > 0 {
		test.IPv4Leak = true
		test.LeakedIPs = append(test.LeakedIPs, leakedIPs...)
		test.Passed = false
	}

	// Test IPv6 leaks
	if leakedIPs := ks.testIPv6Leak(ctx); len(leakedIPs) > 0 {
		test.IPv6Leak = true
		test.LeakedIPs = append(test.LeakedIPs, leakedIPs...)
		test.Passed = false
	}

	// Test WebRTC leaks
	if leaked := ks.testWebRTCLeak(ctx); leaked {
		test.WebRTCLeak = true
		test.Passed = false
	}

	test.TestDuration = time.Since(start)
	return test, nil
}

// testDNSLeak tests for DNS leaks
func (ks *KillSwitch) testDNSLeak(ctx context.Context) bool {
	// Check if DNS queries go through VPN
	cmd := exec.CommandContext(ctx, "dig", "+short", "whoami.akamai.net", "@resolver1.opendns.com")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	// Check if returned IP matches VPN IP
	publicIP := strings.TrimSpace(string(output))
	vpnIP := ks.getVPNIP()

	return publicIP != vpnIP
}

// testIPv4Leak tests for IPv4 leaks
func (ks *KillSwitch) testIPv4Leak(ctx context.Context) []string {
	var leakedIPs []string

	// Try to connect to external service without VPN
	cmd := exec.CommandContext(ctx, "curl", "-4", "--interface", "eth0", "ifconfig.me", "--max-time", "5")
	output, err := cmd.Output()
	if err == nil {
		// If successful, we have a leak
		leakedIPs = append(leakedIPs, strings.TrimSpace(string(output)))
	}

	return leakedIPs
}

// testIPv6Leak tests for IPv6 leaks
func (ks *KillSwitch) testIPv6Leak(ctx context.Context) []string {
	var leakedIPs []string

	// Try to connect via IPv6
	cmd := exec.CommandContext(ctx, "curl", "-6", "ifconfig.me", "--max-time", "5")
	output, err := cmd.Output()
	if err == nil {
		// If successful, we have an IPv6 leak
		leakedIPs = append(leakedIPs, strings.TrimSpace(string(output)))
	}

	return leakedIPs
}

// testWebRTCLeak tests for WebRTC leaks
func (ks *KillSwitch) testWebRTCLeak(ctx context.Context) bool {
	// Check if STUN servers are accessible
	stunServers := []string{"stun.l.google.com:19302", "stun1.l.google.com:19302"}

	for _, server := range stunServers {
		parts := strings.Split(server, ":")
		if len(parts) != 2 {
			continue
		}

		cmd := exec.CommandContext(ctx, "nc", "-zvu", parts[0], parts[1], "-w", "1")
		if err := cmd.Run(); err == nil {
			// STUN server is accessible - potential leak
			return true
		}
	}

	return false
}

// getVPNIP gets the current VPN IP address
func (ks *KillSwitch) getVPNIP() string {
	cmd := exec.Command("ip", "addr", "show", ks.vpnInterface)
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "inet ") && !strings.Contains(line, "inet6") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				ip := strings.Split(parts[1], "/")[0]
				return ip
			}
		}
	}

	return ""
}

// GetStatus returns the current kill switch status
func (ks *KillSwitch) GetStatus() map[string]interface{} {
	ks.mutex.RLock()
	defer ks.mutex.RUnlock()

	return map[string]interface{}{
		"enabled":         ks.enabled,
		"mode":            ks.mode,
		"vpn_interface":   ks.vpnInterface,
		"vpn_connected":   ks.isVPNConnected(),
		"rules_count":     len(ks.rules),
		"leak_protection": ks.leakProtection,
		"monitoring":      ks.monitoring,
	}
}

// SaveConfig saves the kill switch configuration to file
func (ks *KillSwitch) SaveConfig(path string) error {
	// Save current configuration to file
	// Implementation would serialize config to JSON/YAML
	return nil
}

// LoadConfig loads kill switch configuration from file
func (ks *KillSwitch) LoadConfig(path string) error {
	// Load configuration from file
	// Implementation would deserialize config from JSON/YAML
	return nil
}
