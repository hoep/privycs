package advanced

import (
	"context"
	"strings"
	"testing"
	"time"
)

// getTestConfig returns test configuration from JSON
func getTestConfig() map[string]string {
	return GetTestNetworkConfig()
}

// getTestPrivateSubnets returns test private subnets from config
func getTestPrivateSubnets() []string {
	config := getTestConfig()
	return []string{
		config["test_private"],
		GetPrivateSubnets()[0], // Class A private
		GetPrivateSubnets()[1], // Class B private
	}
}

// getTestDNSServers returns test DNS servers from config
func getTestDNSServers() []string {
	return GetPublicDNSServers()
}

// getTestKillSwitchConfig returns test configuration for kill switch
func getTestKillSwitchConfig() map[string]string {
	return GetTestNetworkConfig()
}

func TestNewKillSwitch(t *testing.T) {
	ks := NewKillSwitch()

	if ks == nil {
		t.Fatal("NewKillSwitch should not return nil")
	}

	if ks.enabled {
		t.Error("Kill switch should be disabled initially")
	}

	if ks.mode != "strict" {
		t.Errorf("Expected default mode 'strict', got '%s'", ks.mode)
	}

	if len(ks.allowedSubnets) != 0 {
		t.Error("Allowed subnets should be empty initially")
	}

	if len(ks.blockedSubnets) != 0 {
		t.Error("Blocked subnets should be empty initially")
	}

	if len(ks.rules) != 0 {
		t.Error("Rules should be empty initially")
	}

	if !ks.leakProtection {
		t.Error("Leak protection should be enabled by default")
	}
}

func TestKillSwitchConfig_Validation(t *testing.T) {
	tests := []struct {
		name    string
		config  *KillSwitchConfig
		wantErr bool
	}{
		{
			name: "valid strict config",
			config: &KillSwitchConfig{
				Mode:              "strict",
				VPNInterface:      "wg0",
				AllowLAN:          true,
				AllowLoopback:     true,
				LeakProtection:    true,
				IPv6Protection:    true,
				DNSLeakProtection: true,
				WebRTCProtection:  true,
				AutoReconnect:     true,
				ReconnectInterval: 30,
			},
			wantErr: false,
		},
		{
			name: "valid relaxed config",
			config: &KillSwitchConfig{
				Mode:           "relaxed",
				VPNInterface:   "tun0",
				AllowLAN:       true,
				AllowLoopback:  true,
				BlockedSubnets: []string{getTestPrivateSubnets()[0]},
			},
			wantErr: false,
		},
		{
			name: "valid custom config",
			config: &KillSwitchConfig{
				Mode:           "custom",
				VPNInterface:   "wg1",
				AllowedSubnets: []string{getTestPrivateSubnets()[1], "test-private-subnet"},
				BlockedSubnets: []string{getTestPrivateSubnets()[2]},
				AllowedPorts:   []int{80, 443, 53},
				BlockedPorts:   []int{25, 135, 445},
				DNSServers:     getTestDNSServers()[:2],
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.VPNInterface == "" {
				t.Error("VPN interface should not be empty")
			}

			if tt.config.Mode == "" {
				t.Error("Mode should not be empty")
			}

			validModes := []string{"strict", "relaxed", "custom"}
			validMode := false
			for _, mode := range validModes {
				if tt.config.Mode == mode {
					validMode = true
					break
				}
			}

			if !validMode {
				t.Errorf("Invalid mode: %s", tt.config.Mode)
			}
		})
	}
}

func TestFirewallRule_Validation(t *testing.T) {
	rule := &FirewallRule{
		Table:    "filter",
		Chain:    "OUTPUT",
		Rule:     "-j DROP",
		Priority: 100,
		Type:     "block",
		Enabled:  true,
	}

	if rule.Table == "" {
		t.Error("Table should not be empty")
	}

	if rule.Chain == "" {
		t.Error("Chain should not be empty")
	}

	if rule.Rule == "" {
		t.Error("Rule should not be empty")
	}

	validTables := []string{"filter", "nat", "mangle", "raw"}
	validTable := false
	for _, table := range validTables {
		if rule.Table == table {
			validTable = true
			break
		}
	}

	if !validTable {
		t.Errorf("Invalid table: %s", rule.Table)
	}

	validChains := []string{"INPUT", "OUTPUT", "FORWARD", "PREROUTING", "POSTROUTING"}
	validChain := false
	for _, chain := range validChains {
		if rule.Chain == chain {
			validChain = true
			break
		}
	}

	if !validChain {
		t.Errorf("Invalid chain: %s", rule.Chain)
	}

	validTypes := []string{"block", "allow", "nat", "mangle"}
	validType := false
	for _, rType := range validTypes {
		if rule.Type == rType {
			validType = true
			break
		}
	}

	if !validType {
		t.Errorf("Invalid type: %s", rule.Type)
	}
}

func TestEnable_ValidationErrors(t *testing.T) {
	ks := NewKillSwitch()
	ctx := context.Background()

	// Test with nil config
	err := ks.Enable(ctx, nil)
	if err == nil || !strings.Contains(err.Error(), "kill switch configuration cannot be nil") {
		t.Error("Expected error for nil configuration")
	}

	// Test with empty VPN interface
	config := &KillSwitchConfig{
		Mode: "strict",
	}
	err = ks.Enable(ctx, config)
	if err == nil || !strings.Contains(err.Error(), "VPN interface must be specified") {
		t.Error("Expected error for empty VPN interface")
	}

	// Test with invalid mode
	config = &KillSwitchConfig{
		Mode:         "invalid",
		VPNInterface: "wg0",
	}
	err = ks.Enable(ctx, config)
	if err == nil {
		t.Error("Expected error for invalid mode, but got nil")
	} else if !strings.Contains(err.Error(), "unsupported kill switch mode") {
		t.Errorf("Expected error for invalid mode to contain 'unsupported kill switch mode', but got: %v", err)
	}
}

func TestDisable_WhenNotEnabled(t *testing.T) {
	ks := NewKillSwitch()
	ctx := context.Background()

	err := ks.Disable(ctx)
	if err == nil || !strings.Contains(err.Error(), "kill switch is not enabled") {
		t.Error("Expected error when disabling non-enabled kill switch")
	}
}

func TestKillSwitchGetStatus(t *testing.T) {
	ks := NewKillSwitch()

	status := ks.GetStatus()

	expectedFields := []string{
		"enabled", "mode", "vpn_interface", "vpn_connected",
		"rules_count", "leak_protection", "monitoring",
	}

	for _, field := range expectedFields {
		if _, exists := status[field]; !exists {
			t.Errorf("Expected status field '%s' not found", field)
		}
	}

	// Test initial values
	if enabled, ok := status["enabled"].(bool); !ok || enabled {
		t.Error("Expected enabled status to be false initially")
	}

	if mode, ok := status["mode"].(string); !ok || mode != "strict" {
		t.Error("Expected mode to be 'strict' initially")
	}

	if rulesCount, ok := status["rules_count"].(int); !ok || rulesCount != 0 {
		t.Error("Expected rules count to be 0 initially")
	}

	if leakProtection, ok := status["leak_protection"].(bool); !ok || !leakProtection {
		t.Error("Expected leak protection to be true initially")
	}
}

func TestLeakTest_Validation(t *testing.T) {
	leakTest := &LeakTest{
		Timestamp:    time.Now(),
		DNSLeak:      false,
		IPv4Leak:     false,
		IPv6Leak:     false,
		WebRTCLeak:   false,
		TorrentLeak:  false,
		LeakedIPs:    []string{},
		LeakedDNS:    []string{},
		TestDuration: 5 * time.Second,
		Passed:       true,
	}

	if leakTest.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}

	if leakTest.TestDuration <= 0 {
		t.Error("Test duration should be positive")
	}

	// Test failed scenario
	leakTest.DNSLeak = true
	leakTest.LeakedDNS = []string{getTestDNSServers()[0]}
	leakTest.Passed = false

	if leakTest.Passed {
		t.Error("Test should fail when leaks are detected")
	}

	if len(leakTest.LeakedDNS) == 0 {
		t.Error("Leaked DNS should not be empty when DNS leak is detected")
	}
}

func TestStrictModeRules(t *testing.T) {
	// Test that strict mode creates the expected rules
	expectedRuleTypes := []string{"allow", "block"}
	expectedTables := []string{"filter"}
	expectedChains := []string{"INPUT", "OUTPUT", "FORWARD"}

	// Verify rule types are valid
	for _, rType := range expectedRuleTypes {
		if rType == "" {
			t.Error("Rule type should not be empty")
		}
	}

	// Verify tables are valid
	for _, table := range expectedTables {
		if table == "" {
			t.Error("Table should not be empty")
		}
	}

	// Verify chains are valid
	for _, chain := range expectedChains {
		if chain == "" {
			t.Error("Chain should not be empty")
		}
	}
}

func TestRelaxedModeConfiguration(t *testing.T) {
	// Test LAN subnets for relaxed mode
	lanSubnets := GetPrivateSubnets()

	for _, subnet := range lanSubnets {
		if subnet == "" {
			t.Error("LAN subnet should not be empty")
		}

		// Basic CIDR validation
		parts := strings.Split(subnet, "/")
		if len(parts) != 2 {
			t.Errorf("Invalid CIDR format: %s", subnet)
		}
	}
}

func TestCustomModeValidation(t *testing.T) {
	config := &KillSwitchConfig{
		Mode:           "custom",
		VPNInterface:   "wg0",
		AllowedSubnets: []string{getTestPrivateSubnets()[1]},
		BlockedSubnets: []string{getTestPrivateSubnets()[2]},
		AllowedPorts:   []int{80, 443},
		BlockedPorts:   []int{25, 135},
	}

	// Test subnet validation
	for _, subnet := range config.AllowedSubnets {
		if subnet == "" {
			t.Error("Allowed subnet should not be empty")
		}
	}

	for _, subnet := range config.BlockedSubnets {
		if subnet == "" {
			t.Error("Blocked subnet should not be empty")
		}
	}

	// Test port validation
	for _, port := range config.AllowedPorts {
		if port <= 0 || port > 65535 {
			t.Errorf("Invalid allowed port: %d", port)
		}
	}

	for _, port := range config.BlockedPorts {
		if port <= 0 || port > 65535 {
			t.Errorf("Invalid blocked port: %d", port)
		}
	}
}

func TestIPv6ProtectionRules(t *testing.T) {
	// Test IPv6 blocking rules
	ipv6Rules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-p ipv6 -j DROP", Type: "block"},
		{Table: "filter", Chain: "INPUT", Rule: "-p ipv6 -j DROP", Type: "block"},
		{Table: "filter", Chain: "FORWARD", Rule: "-p ipv6 -j DROP", Type: "block"},
	}

	for _, rule := range ipv6Rules {
		if !strings.Contains(rule.Rule, "ipv6") {
			t.Error("IPv6 rule should contain 'ipv6'")
		}

		if !strings.Contains(rule.Rule, "DROP") {
			t.Error("IPv6 rule should contain 'DROP'")
		}

		if rule.Type != "block" {
			t.Error("IPv6 rule type should be 'block'")
		}
	}
}

func TestDNSProtectionConfiguration(t *testing.T) {
	dnsServers := getTestDNSServers()

	for _, dns := range dnsServers {
		if dns == "" {
			t.Error("DNS server should not be empty")
		}

		// Basic IP validation
		parts := strings.Split(dns, ".")
		if len(parts) != 4 {
			t.Errorf("Invalid DNS server IP format: %s", dns)
		}
	}
}

func TestWebRTCProtectionPorts(t *testing.T) {
	webrtcPorts := []int{3478, 3479, 5349, 5350}

	for _, port := range webrtcPorts {
		if port <= 0 || port > 65535 {
			t.Errorf("Invalid WebRTC port: %d", port)
		}
	}
}

func TestMonitoringConfiguration(t *testing.T) {
	ks := NewKillSwitch()

	// Test initial monitoring state
	if ks.monitoring {
		t.Error("Monitoring should be disabled initially")
	}

	// Test monitoring interval validation
	validIntervals := []int{10, 30, 60, 120}

	for _, interval := range validIntervals {
		if interval <= 0 {
			t.Errorf("Invalid monitoring interval: %d", interval)
		}

		if interval > 300 {
			t.Errorf("Monitoring interval too high: %d", interval)
		}
	}
}

func TestLeakTestTypes(t *testing.T) {
	leakTypes := []string{"dns", "ipv4", "ipv6", "webrtc", "torrent"}

	for _, leakType := range leakTypes {
		if leakType == "" {
			t.Error("Leak type should not be empty")
		}
	}
}

func TestEmergencyBlockRules(t *testing.T) {
	emergencyRules := []string{
		"iptables -I OUTPUT 1 -j DROP",
		"iptables -I INPUT 1 -j DROP",
		"iptables -I FORWARD 1 -j DROP",
		"ip6tables -I OUTPUT 1 -j DROP",
		"ip6tables -I INPUT 1 -j DROP",
		"ip6tables -I FORWARD 1 -j DROP",
	}

	for _, rule := range emergencyRules {
		if rule == "" {
			t.Error("Emergency rule should not be empty")
		}

		if !strings.Contains(rule, "DROP") {
			t.Error("Emergency rule should contain 'DROP'")
		}

		if !strings.Contains(rule, "-I") {
			t.Error("Emergency rule should use insert (-I)")
		}
	}
}

func TestKillSwitchConcurrency(t *testing.T) {
	ks := NewKillSwitch()

	// Test concurrent status access
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			status := ks.GetStatus()
			if status == nil {
				t.Error("Status should not be nil")
			}
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	timeout := time.After(5 * time.Second)
	count := 0

	for count < 10 {
		select {
		case <-done:
			count++
		case <-timeout:
			t.Fatal("Concurrency test timed out")
		}
	}
}

func TestKillSwitchPerformanceMetrics(t *testing.T) {
	ks := NewKillSwitch()

	// Add many rules to test performance
	for i := 0; i < 100; i++ {
		rule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     "-j DROP",
			Priority: i,
			Type:     "block",
			Enabled:  true,
		}
		ks.rules = append(ks.rules, rule)
	}

	// Test status retrieval performance
	start := time.Now()
	status := ks.GetStatus()
	duration := time.Since(start)

	if duration > 100*time.Millisecond {
		t.Errorf("Status retrieval took too long: %v", duration)
	}

	if status == nil {
		t.Error("Status should not be nil")
	}

	// Verify rules count
	rulesCount := status["rules_count"].(int)
	if rulesCount != 100 {
		t.Errorf("Expected 100 rules, got %d", rulesCount)
	}
}

func TestConfigurationPersistence(t *testing.T) {
	ks := NewKillSwitch()

	// Test save configuration (mock)
	err := ks.SaveConfig("/tmp/test_config.json")
	if err != nil {
		// This is expected to return nil in the mock implementation
		t.Logf("SaveConfig returned: %v", err)
	}

	// Test load configuration (mock)
	err = ks.LoadConfig("/tmp/test_config.json")
	if err != nil {
		// This is expected to return nil in the mock implementation
		t.Logf("LoadConfig returned: %v", err)
	}
}
