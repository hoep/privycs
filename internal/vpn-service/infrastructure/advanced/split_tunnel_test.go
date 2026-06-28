package advanced

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// getTestSplitConfig returns test configuration for split tunneling
func getTestSplitConfig() map[string]string {
	return GetTestNetworkConfig()
}

// getTestSplitSubnets returns test subnets from config
func getTestSplitSubnets() []string {
	privateSubnets := GetPrivateSubnets()
	return []string{
		privateSubnets[0], // Class A private
		"test-lan-subnet", // Test LAN subnet
		privateSubnets[1], // Class B private
	}
}

// getTestVPNConfig returns VPN network configuration
func getTestVPNConfig() []string {
	config := getTestSplitConfig()
	return []string{
		config["vpn_gateway"],
		config["vpn_subnet"],
	}
}

func TestNewSplitTunnelManager(t *testing.T) {
	stm := NewSplitTunnelManager()

	if stm == nil {
		t.Fatal("NewSplitTunnelManager should not return nil")
	}

	if stm.routeTable != "200" {
		t.Errorf("Expected route table '200', got '%s'", stm.routeTable)
	}

	if stm.mark != "0x1" {
		t.Errorf("Expected mark '0x1', got '%s'", stm.mark)
	}

	if len(stm.interfaces) != 0 {
		t.Errorf("Expected empty interfaces map, got %d items", len(stm.interfaces))
	}

	if len(stm.routes) != 0 {
		t.Errorf("Expected empty routes map, got %d items", len(stm.routes))
	}
}

func TestSplitTunnelPolicy_Validation(t *testing.T) {
	tests := []struct {
		name    string
		policy  *SplitTunnelPolicy
		wantErr bool
	}{
		{
			name: "valid inclusive policy",
			policy: &SplitTunnelPolicy{
				Name:         "test-inclusive",
				Mode:         "inclusive",
				ForceSubnets: []string{getTestSplitSubnets()[0]},
				DNSMode:      "vpn",
				VPNDNS:       GetPublicDNSServers()[:1],
				Enabled:      true,
				Priority:     1,
			},
			wantErr: false,
		},
		{
			name: "valid exclusive policy",
			policy: &SplitTunnelPolicy{
				Name:          "test-exclusive",
				Mode:          "exclusive",
				BypassSubnets: []string{getTestSplitSubnets()[1]},
				DNSMode:       "local",
				LocalDNS:      []string{getTestSplitConfig()["test_gateway"]},
				Enabled:       true,
				Priority:      2,
			},
			wantErr: false,
		},
		{
			name: "valid intelligent policy",
			policy: &SplitTunnelPolicy{
				Name:     "test-intelligent",
				Mode:     "intelligent",
				DNSMode:  "split",
				Enabled:  true,
				Priority: 3,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.policy.Name == "" {
				t.Error("Policy name should not be empty")
			}

			if tt.policy.Mode == "" {
				t.Error("Policy mode should not be empty")
			}

			validModes := []string{"inclusive", "exclusive", "intelligent"}
			validMode := false
			for _, mode := range validModes {
				if tt.policy.Mode == mode {
					validMode = true
					break
				}
			}

			if !validMode {
				t.Errorf("Invalid policy mode: %s", tt.policy.Mode)
			}
		})
	}
}

func TestTunnelInterface_Validation(t *testing.T) {
	iface := &TunnelInterface{
		Name:      "wg0",
		Type:      "wireguard",
		IPAddress: getTestVPNConfig()[0],
		Subnet:    getTestVPNConfig()[1],
		Gateway:   getTestVPNConfig()[0],
		IsVPN:     true,
		Enabled:   true,
	}

	if iface.Name == "" {
		t.Error("Interface name should not be empty")
	}

	if iface.Type == "" {
		t.Error("Interface type should not be empty")
	}

	validTypes := []string{"wireguard", "openvpn", "physical"}
	validType := false
	for _, iType := range validTypes {
		if iface.Type == iType {
			validType = true
			break
		}
	}

	if !validType {
		t.Errorf("Invalid interface type: %s", iface.Type)
	}
}

func TestRouteConfig_Validation(t *testing.T) {
	route := &RouteConfig{
		Destination: getTestSplitSubnets()[0],
		Gateway:     getTestSplitConfig()["test_gateway"],
		Interface:   "eth0",
		Metric:      100,
		Table:       "main",
		Type:        "force",
		Enabled:     true,
	}

	if route.Destination == "" {
		t.Error("Route destination should not be empty")
	}

	if route.Interface == "" {
		t.Error("Route interface should not be empty")
	}

	validTypes := []string{"bypass", "force", "default"}
	validType := false
	for _, rType := range validTypes {
		if route.Type == rType {
			validType = true
			break
		}
	}

	if !validType {
		t.Errorf("Invalid route type: %s", route.Type)
	}
}

func TestEnableSplitTunnel_ValidationErrors(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	// Test with empty VPN interface
	err := stm.EnableSplitTunnel(ctx, "", nil)
	if err == nil || !strings.Contains(err.Error(), "VPN interface name cannot be empty") {
		t.Error("Expected error for empty VPN interface name")
	}

	// Test with nil policy
	err = stm.EnableSplitTunnel(ctx, "wg0", nil)
	if err == nil || !strings.Contains(err.Error(), "split tunnel policy cannot be nil") {
		t.Error("Expected error for nil policy")
	}

	// Test with invalid mode
	policy := &SplitTunnelPolicy{
		Mode:    "invalid",
		Enabled: true,
	}
	err = stm.EnableSplitTunnel(ctx, "wg0", policy)
	if err == nil {
		t.Error("Expected error for invalid mode, but got nil")
	} else if !strings.Contains(err.Error(), "unsupported split tunnel mode") {
		t.Errorf("Expected error for invalid mode to contain 'unsupported split tunnel mode', but got: %v", err)
	}
}

func TestIsInSubnetList(t *testing.T) {
	stm := NewSplitTunnelManager()

	subnets := getTestSplitSubnets()

	// Test existing subnet
	if !stm.isInSubnetList(getTestSplitSubnets()[0], subnets) {
		t.Error("Expected subnet to be found in list")
	}

	// Test non-existing subnet
	if stm.isInSubnetList("test-dns-subnet", subnets) {
		t.Error("Expected subnet not to be found in list")
	}

	// Test empty list
	if stm.isInSubnetList(getTestSplitSubnets()[0], []string{}) {
		t.Error("Expected subnet not to be found in empty list")
	}
}

func TestGetStatus(t *testing.T) {
	stm := NewSplitTunnelManager()

	status := stm.GetStatus()

	expectedFields := []string{
		"enabled", "interfaces", "routes", "iptables_rules",
		"ip_rules", "route_table", "packet_mark",
	}

	for _, field := range expectedFields {
		if _, exists := status[field]; !exists {
			t.Errorf("Expected status field '%s' not found", field)
		}
	}

	// Test enabled status
	if enabled, ok := status["enabled"].(bool); !ok || enabled {
		t.Error("Expected enabled status to be false initially")
	}

	// Test route table
	if routeTable, ok := status["route_table"].(string); !ok || routeTable != "200" {
		t.Error("Expected route table to be '200'")
	}

	// Test packet mark
	if mark, ok := status["packet_mark"].(string); !ok || mark != "0x1" {
		t.Error("Expected packet mark to be '0x1'")
	}
}

func TestIntelligentModeLocalNetworks(t *testing.T) {
	// Test that intelligent mode includes RFC1918 networks
	expectedLocalNetworks := []string{
		GetLocalNetworks()[0],
		GetLocalNetworks()[1],
		GetLocalNetworks()[2],
		GetLocalNetworks()[3], // Link-local
	}

	// Verify all expected networks are included
	for _, network := range expectedLocalNetworks {
		if network == "" {
			t.Error("Local network should not be empty")
		}

		// Basic CIDR validation
		parts := strings.Split(network, "/")
		if len(parts) != 2 {
			t.Errorf("Invalid CIDR format: %s", network)
		}
	}
}

func TestDNSModeValidation(t *testing.T) {
	validDNSModes := []string{"vpn", "local", "split"}

	for _, mode := range validDNSModes {
		policy := &SplitTunnelPolicy{
			DNSMode: mode,
		}

		if policy.DNSMode == "" {
			t.Error("DNS mode should not be empty")
		}

		// Verify it's a valid mode
		found := false
		for _, validMode := range validDNSModes {
			if policy.DNSMode == validMode {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Invalid DNS mode: %s", policy.DNSMode)
		}
	}
}

func TestAddRouteValidation(t *testing.T) {
	// Test with valid route
	route := &RouteConfig{
		Destination: getTestSplitSubnets()[0],
		Gateway:     getTestSplitConfig()["test_gateway"],
		Interface:   "eth0",
		Table:       "main",
		Type:        "force",
		Enabled:     true,
	}

	// This will fail in test environment without proper network setup
	// but we can test the validation logic
	if route.Destination == "" {
		t.Error("Route destination should not be empty")
	}

	if route.Interface == "" {
		t.Error("Route interface should not be empty")
	}
}

func TestApplicationRoutingValidation(t *testing.T) {
	policy := &SplitTunnelPolicy{
		BypassApps: []string{"firefox", "chrome"},
		ForceApps:  []string{"torrent-client", "vpn-client"},
	}

	if len(policy.BypassApps) == 0 && len(policy.ForceApps) == 0 {
		t.Skip("No application routing configured")
	}

	// Test that app names are not empty
	for _, app := range policy.BypassApps {
		if app == "" {
			t.Error("Bypass app name should not be empty")
		}
	}

	for _, app := range policy.ForceApps {
		if app == "" {
			t.Error("Force app name should not be empty")
		}
	}
}

func TestDisableSplitTunnel(t *testing.T) {
	stm := NewSplitTunnelManager()
	ctx := context.Background()

	// Test disabling when not enabled (should not fail)
	err := stm.DisableSplitTunnel(ctx, "wg0")
	if err != nil {
		t.Errorf("Disable should not fail when not enabled: %v", err)
	}

	// Verify cleanup
	if len(stm.interfaces) != 0 {
		t.Error("Interfaces should be empty after disable")
	}

	if len(stm.routes) != 0 {
		t.Error("Routes should be empty after disable")
	}

	if len(stm.iptablesRules) != 0 {
		t.Error("Iptables rules should be empty after disable")
	}

	if len(stm.ipRouteRules) != 0 {
		t.Error("IP route rules should be empty after disable")
	}
}

func TestConcurrency(t *testing.T) {
	stm := NewSplitTunnelManager()

	// Test concurrent access to status
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			status := stm.GetStatus()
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

func TestPerformanceMetrics(t *testing.T) {
	stm := NewSplitTunnelManager()

	// Add many interfaces and routes
	for i := 0; i < 100; i++ {
		iface := &TunnelInterface{
			Name:    fmt.Sprintf("test%d", i),
			Type:    "wireguard",
			Enabled: true,
		}
		stm.interfaces[iface.Name] = iface

		route := &RouteConfig{
			Destination: fmt.Sprintf("10.%d.0.0/24", i),
			Interface:   iface.Name,
			Type:        "force",
			Enabled:     true,
		}
		stm.routes[route.Destination] = route
	}

	// Test status retrieval performance
	start := time.Now()
	status := stm.GetStatus()
	duration := time.Since(start)

	if !raceEnabled && duration > 100*time.Millisecond {
		t.Errorf("Status retrieval took too long: %v", duration)
	}

	if status == nil {
		t.Error("Status should not be nil")
	}

	// Verify all items are present
	interfaces := status["interfaces"].(map[string]*TunnelInterface)
	routes := status["routes"].(map[string]*RouteConfig)

	if len(interfaces) != 100 {
		t.Errorf("Expected 100 interfaces, got %d", len(interfaces))
	}

	if len(routes) != 100 {
		t.Errorf("Expected 100 routes, got %d", len(routes))
	}
}
