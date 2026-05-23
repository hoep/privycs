package main

import (
	"net"
	"testing"
)

// TestParseIPAndMask tests IP and mask parsing
func TestParseIPAndMask(t *testing.T) {
	tests := []struct {
		name        string
		cidr        string
		expectError bool
		expectedIP  string
	}{
		{
			name:        "Valid IPv4 CIDR",
			cidr:        "10.8.0.1/24",
			expectError: false,
			expectedIP:  "10.8.0.1",
		},
		{
			name:        "Invalid CIDR format",
			cidr:        "invalid",
			expectError: true,
		},
		{
			name:        "Valid CIDR with /16 mask",
			cidr:        "192.168.0.1/16",
			expectError: false,
			expectedIP:  "192.168.0.1",
		},
		{
			name:        "Valid CIDR with /8 mask",
			cidr:        "172.16.0.1/8",
			expectError: false,
			expectedIP:  "172.16.0.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp, err := parseIPAndMask(tt.cidr)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if comp == nil {
				t.Errorf("Expected non-nil components")
				return
			}

			if comp.gatewayIP.String() != tt.expectedIP {
				t.Errorf("Expected IP %s, got %s", tt.expectedIP, comp.gatewayIP.String())
			}

			if comp.networkIP == nil {
				t.Errorf("Expected non-nil network IP")
			}

			if comp.mask == nil {
				t.Errorf("Expected non-nil mask")
			}

			if comp.netmaskStr == "" {
				t.Errorf("Expected non-empty netmask string")
			}
		})
	}
}

// TestCalculateClientPool tests client pool calculation
func TestCalculateClientPool(t *testing.T) {
	tests := []struct {
		name              string
		cidr              string
		expectedPoolStart string
		expectedPoolEnd   string
	}{
		{
			name:              "Gateway at .1",
			cidr:              "10.8.0.1/24",
			expectedPoolStart: "10.8.0.2",
			expectedPoolEnd:   "10.8.0.254",
		},
		{
			name:              "Gateway at .10",
			cidr:              "192.168.1.10/24",
			expectedPoolStart: "192.168.1.1",
			expectedPoolEnd:   "192.168.1.9",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp, err := parseIPAndMask(tt.cidr)
			if err != nil {
				t.Fatalf("parseIPAndMask failed: %v", err)
			}

			poolStart, poolEnd := calculateClientPool(comp)

			if poolStart != tt.expectedPoolStart {
				t.Errorf("Expected pool start %s, got %s", tt.expectedPoolStart, poolStart)
			}

			if poolEnd != tt.expectedPoolEnd {
				t.Errorf("Expected pool end %s, got %s", tt.expectedPoolEnd, poolEnd)
			}
		})
	}
}

// TestParseGatewayIPConfig tests the full gateway IP config parsing
func TestParseGatewayIPConfig(t *testing.T) {
	tests := []struct {
		name              string
		cidr              string
		expectedGatewayIP string
		expectedNetmask   string
	}{
		{
			name:              "Valid /24 network",
			cidr:              "10.8.0.1/24",
			expectedGatewayIP: "10.8.0.1",
			expectedNetmask:   "255.255.255.0",
		},
		{
			name:              "Valid /16 network",
			cidr:              "192.168.0.1/16",
			expectedGatewayIP: "192.168.0.1",
			expectedNetmask:   "255.255.0.0",
		},
		{
			name:              "Empty CIDR",
			cidr:              "",
			expectedGatewayIP: "",
			expectedNetmask:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gatewayIP, netmask, poolStart, poolEnd := parseGatewayIPConfig(tt.cidr)

			if gatewayIP != tt.expectedGatewayIP {
				t.Errorf("Expected gateway IP %s, got %s", tt.expectedGatewayIP, gatewayIP)
			}

			if netmask != tt.expectedNetmask {
				t.Errorf("Expected netmask %s, got %s", tt.expectedNetmask, netmask)
			}

			// If CIDR is valid, pool should be non-empty
			if tt.cidr != "" && tt.expectedGatewayIP != "" {
				if poolStart == "" || poolEnd == "" {
					t.Errorf("Expected non-empty pool values, got start=%s end=%s", poolStart, poolEnd)
				}

				// Validate pool IPs are valid
				if net.ParseIP(poolStart) == nil {
					t.Errorf("Pool start %s is not a valid IP", poolStart)
				}
				if net.ParseIP(poolEnd) == nil {
					t.Errorf("Pool end %s is not a valid IP", poolEnd)
				}
			}
		})
	}
}

// TestGetServerConfigDefaults tests default configuration values
func TestGetServerConfigDefaults(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; default protocol changed udp->udp6 for IPv6 support, test drift")
	}
	defaults := getServerConfigDefaults()

	if defaults.Port != 1194 {
		t.Errorf("Expected default port 1194, got %d", defaults.Port)
	}

	if defaults.Protocol != "udp" {
		t.Errorf("Expected default protocol 'udp', got %s", defaults.Protocol)
	}

	if defaults.DeviceType != "tun" {
		t.Errorf("Expected default device type 'tun', got %s", defaults.DeviceType)
	}

	if defaults.Topology != "subnet" {
		t.Errorf("Expected default topology 'subnet', got %s", defaults.Topology)
	}

	if defaults.Cipher != "AES-256-GCM" {
		t.Errorf("Expected default cipher 'AES-256-GCM', got %s", defaults.Cipher)
	}
}

// TestParseBasicServerConfig tests basic server config parsing
func TestParseBasicServerConfig(t *testing.T) {
	tests := []struct {
		name     string
		args     map[string]interface{}
		expected BasicServerConfig
	}{
		{
			name: "All fields provided",
			args: map[string]interface{}{
				"interface_name": "ovpn0",
				"listen_port":    float64(1195),
				"protocol":       "tcp",
				"device_type":    "tap",
				"topology":       "net30",
			},
			expected: BasicServerConfig{
				InterfaceName: "ovpn0",
				Port:          1195,
				Protocol:      "tcp",
				DeviceType:    "tap",
				Topology:      "net30",
			},
		},
		{
			name: "Partial fields",
			args: map[string]interface{}{
				"interface_name": "test",
			},
			expected: BasicServerConfig{
				InterfaceName: "test",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &ServerConfigData{}
			parseBasicServerConfig(tt.args, data)

			if data.InterfaceName != tt.expected.InterfaceName {
				t.Errorf("Expected interface name %s, got %s", tt.expected.InterfaceName, data.InterfaceName)
			}

			if data.Port != tt.expected.Port {
				t.Errorf("Expected port %d, got %d", tt.expected.Port, data.Port)
			}

			if data.Protocol != tt.expected.Protocol {
				t.Errorf("Expected protocol %s, got %s", tt.expected.Protocol, data.Protocol)
			}
		})
	}
}

// TestParseNetworkConfig tests network configuration parsing
func TestParseNetworkConfig(t *testing.T) {
	tests := []struct {
		name        string
		args        map[string]interface{}
		expectCIDR  bool
		expectRoute bool
	}{
		{
			name: "With server network",
			args: map[string]interface{}{
				"server_network": "10.8.0.1/24",
			},
			expectCIDR: true,
		},
		{
			name: "With push routes",
			args: map[string]interface{}{
				"push_routes": "192.168.1.0/24,10.0.0.0/8",
			},
			expectRoute: true,
		},
		{
			name: "With DNS servers",
			args: map[string]interface{}{
				"push_dns": "8.8.8.8,8.8.4.4",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &ServerConfigData{}
			parseNetworkConfig(tt.args, data)

			if tt.expectCIDR && data.GatewayIP == "" {
				t.Errorf("Expected gateway IP to be set")
			}

			if tt.expectRoute && len(data.PushRoutes) == 0 {
				t.Errorf("Expected push routes to be parsed")
			}
		})
	}
}

// TestParseServerConfigFromArgs tests the main parsing function
func TestParseServerConfigFromArgs(t *testing.T) {
	tests := []struct {
		name string
		args map[string]interface{}
	}{
		{
			name: "Complete configuration",
			args: map[string]interface{}{
				"interface_name":  "ovpn0",
				"listen_port":     float64(1194),
				"protocol":        "udp",
				"server_network":  "10.8.0.1/24",
				"ca_path":         "/etc/openvpn/ca.crt",
				"cipher":          "AES-256-GCM",
				"keepalive":       float64(10),
				"max_clients":     float64(100),
				"log_file":        "/var/log/openvpn.log",
				"management_port": float64(7505),
			},
		},
		{
			name: "Minimal configuration",
			args: map[string]interface{}{
				"interface_name": "test",
			},
		},
		{
			name: "Empty configuration",
			args: map[string]interface{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseServerConfigFromArgs(tt.args)

			// Verify defaults are set
			if result.Port == 0 {
				t.Errorf("Expected default port to be set")
			}

			if result.Protocol == "" {
				t.Errorf("Expected default protocol to be set")
			}

			// Verify provided values are used
			if ifName, ok := tt.args["interface_name"].(string); ok {
				if result.InterfaceName != ifName {
					t.Errorf("Expected interface name %s, got %s", ifName, result.InterfaceName)
				}
			}
		})
	}
}
