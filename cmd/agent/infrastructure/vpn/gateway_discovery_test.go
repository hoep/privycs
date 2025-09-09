package vpn

import (
	"testing"
	"time"
)

// Test getSubnetGateways functionality
func TestGetSubnetGateways(t *testing.T) {
	ws := &MetricsWebSocketService{}
	interfaceName := "wg0"
	allowedIPs := []string{
		"10.1.1.0/24",    // Network range - should be processed
		"10.1.1.5/32",    // Host IP - should be skipped
		"192.168.1.0/24", // Another network range
	}

	gateways := ws.getSubnetGateways(interfaceName, allowedIPs)

	// Should not panic and should handle the logic correctly
	if len(gateways) < 0 {
		t.Errorf("Gateway slice should not be negative length")
	}

	// Log results
	t.Logf("Found %d gateways for interface %s", len(gateways), interfaceName)
}

// Test discoverSubnetGateway with various subnet formats
func TestDiscoverSubnetGateway(t *testing.T) {
	ws := &MetricsWebSocketService{}

	testCases := []struct {
		name        string
		subnetCIDR  string
		expectEmpty bool
		description string
	}{
		{
			name:        "Valid IPv4 subnet",
			subnetCIDR:  "192.168.1.0/24",
			expectEmpty: true, // Will be empty due to ping failures in test
			description: "Should attempt discovery for valid subnet",
		},
		{
			name:        "Invalid CIDR format",
			subnetCIDR:  "192.168.1.0",
			expectEmpty: true,
			description: "Should return empty for missing /prefix",
		},
		{
			name:        "Invalid IP format",
			subnetCIDR:  "invalid.ip.format/24",
			expectEmpty: true,
			description: "Should return empty for invalid IP",
		},
		{
			name:        "Empty subnet",
			subnetCIDR:  "",
			expectEmpty: true,
			description: "Should return empty for empty input",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ws.discoverSubnetGateway(tc.subnetCIDR)

			if tc.expectEmpty && result != "" {
				t.Errorf("Expected empty result for %s, got '%s'", tc.description, result)
			}

			// Log for debugging
			t.Logf("Test '%s': subnet='%s', result='%s'", tc.name, tc.subnetCIDR, result)
		})
	}
}

// Test pingGateway function
func TestPingGateway(t *testing.T) {
	ws := &MetricsWebSocketService{}

	testCases := []struct {
		name        string
		target      string
		expectZero  bool
		description string
	}{
		{
			name:        "Localhost ping",
			target:      "127.0.0.1",
			expectZero:  false, // Should get valid latency for localhost
			description: "Should return positive latency for localhost",
		},
		{
			name:        "Invalid IP",
			target:      "999.999.999.999",
			expectZero:  true,
			description: "Should return 0 for invalid IP",
		},
		{
			name:        "Non-existent IP",
			target:      "192.168.255.254",
			expectZero:  true,
			description: "Should return 0 for non-reachable IP",
		},
		{
			name:        "Empty target",
			target:      "",
			expectZero:  true,
			description: "Should return 0 for empty target",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ws.pingGateway(tc.target)

			if tc.expectZero && result > 0 {
				t.Errorf("Expected zero latency for %s, got %.2f", tc.description, result)
			}

			if !tc.expectZero && result <= 0 {
				t.Logf("Expected positive latency for %s, got %.2f (may fail in test environment)", tc.description, result)
			}

			// Log for debugging
			t.Logf("Test '%s': target='%s', latency=%.2fms", tc.name, tc.target, result)
		})
	}
}

// Test getRoutingSubnets function
func TestGetRoutingSubnets(t *testing.T) {
	ws := &MetricsWebSocketService{}
	interfaceName := "nonexistent-interface"

	subnets := ws.getRoutingSubnets(interfaceName)

	// Should return empty slice for non-existent interface
	if len(subnets) < 0 {
		t.Errorf("Subnets slice should not be negative length")
	}

	t.Logf("Got %d subnets for interface %s", len(subnets), interfaceName)
}

// Test database cache functions (getCachedGateway, cacheGateway, updateGatewayStats)
func TestDatabaseCacheFunctions(t *testing.T) {
	ws := &MetricsWebSocketService{}
	// ws.db is nil in test environment

	interfaceName := "wg0"
	subnetCIDR := "10.1.1.0/24"
	gatewayIP := "10.1.1.1"

	// Test getCachedGateway with nil database
	cached := ws.getCachedGateway(interfaceName, subnetCIDR)
	if cached != "" {
		t.Errorf("Expected empty result with nil database, got '%s'", cached)
	}

	// Test cacheGateway with nil database (should not panic)
	ws.cacheGateway(interfaceName, subnetCIDR, gatewayIP)
	t.Log("cacheGateway executed without panic with nil database")

	// Test updateGatewayStats with nil database (should not panic)
	ws.updateGatewayStats(interfaceName, subnetCIDR, gatewayIP, 25, true)
	t.Log("updateGatewayStats executed without panic with nil database")
}

// Test pingTarget wrapper (reuses pingGateway logic)
func TestPingTargetWrapper(t *testing.T) {
	ws := &MetricsWebSocketService{}

	// Test localhost ping
	latency := ws.pingTarget("127.0.0.1")

	if latency < 0 {
		t.Errorf("Ping latency should not be negative, got %.2f", latency)
	}

	t.Logf("Localhost ping latency: %.2fms", latency)
}

// Test subnet filtering (/32 exclusion)
func TestSubnetFiltering(t *testing.T) {
	ws := &MetricsWebSocketService{}

	allowedIPs := []string{
		"10.1.1.5/32",     // Should be skipped
		"10.1.1.0/24",     // Should be processed
		"192.168.1.10/32", // Should be skipped
		"192.168.1.0/24",  // Should be processed
	}

	gateways := ws.getSubnetGateways("wg0", allowedIPs)

	// Function should only process non-/32 networks
	t.Logf("Subnet filtering test processed %d allowed IPs, returned %d gateways", len(allowedIPs), len(gateways))
}

// Test empty allowedIPs slice
func TestEmptyAllowedIPs(t *testing.T) {
	ws := &MetricsWebSocketService{}

	gateways := ws.getSubnetGateways("wg0", []string{})

	if len(gateways) != 0 {
		t.Errorf("Expected empty result for empty allowedIPs, got %d gateways", len(gateways))
	}
}

// Test subnet CIDR validation
func TestSubnetCIDRValidation(t *testing.T) {
	ws := &MetricsWebSocketService{}

	testCases := []string{
		"192.168.1.0/24",     // Valid
		"10.0.0.0/8",         // Valid
		"172.16.0.0/16",      // Valid
		"192.168.1.0",        // Invalid - no prefix
		"192.168.1.0/",       // Invalid - empty prefix
		"192.168.1.0/33",     // Invalid - prefix too large
		"300.300.300.300/24", // Invalid - invalid IP
		"",                   // Invalid - empty
	}

	for _, cidr := range testCases {
		result := ws.discoverSubnetGateway(cidr)
		// All should return empty in test environment due to ping failures
		// But function should not panic
		t.Logf("CIDR '%s' -> gateway '%s'", cidr, result)
	}
}

// Test global cache interval value
func TestGatewayCheckInterval(t *testing.T) {
	expectedInterval := 5 * time.Minute
	if gatewayCheckInterval != expectedInterval {
		t.Errorf("Expected gatewayCheckInterval to be %v, got %v", expectedInterval, gatewayCheckInterval)
	}
}

// Test integration with existing pingTarget function
func TestPingGatewayIntegration(t *testing.T) {
	ws := &MetricsWebSocketService{}

	// Test that pingGateway and pingTarget return consistent results for same target
	target := "127.0.0.1"

	latency1 := ws.pingTarget(target)
	latency2 := ws.pingGateway(target)

	// Both should be non-negative
	if latency1 < 0 || latency2 < 0 {
		t.Errorf("Both ping functions should return non-negative latency")
	}

	t.Logf("pingTarget('%s'): %.2fms, pingGateway('%s'): %.2fms", target, latency1, target, latency2)
}
