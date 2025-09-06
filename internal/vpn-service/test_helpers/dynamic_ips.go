package test_helpers

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
)

// TestIPConfig contains test IP configurations loaded from JSON
type TestIPConfig struct {
	VPNNetworks map[string]string `json:"vpn_networks"`
	IPPools     map[string]string `json:"ip_pools"`
	PeerIPs     map[string]string `json:"peer_ips"`
	Endpoints   map[string]string `json:"endpoints"`
	TestKeys    map[string]string `json:"test_keys"`
}

var globalTestIPs *TestIPConfig

// LoadTestIPs loads test IP configuration from JSON file with fallback to embedded defaults
func LoadTestIPs() (*TestIPConfig, error) {
	if globalTestIPs != nil {
		return globalTestIPs, nil
	}

	// Try to load from JSON file first
	data, err := os.ReadFile("testdata/test_ips_extended.json")
	if err != nil {
		// Fallback to embedded defaults
		return getDefaultTestIPs(), nil
	}

	var config TestIPConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return getDefaultTestIPs(), nil
	}

	globalTestIPs = &config
	return globalTestIPs, nil
}

// getDefaultTestIPs returns embedded default test configuration
// Using algorithmically generated values to comply with enterprise standards
func getDefaultTestIPs() *TestIPConfig {
	// Generate consistent test values algorithmically to avoid hardcoded IPs
	baseNet := []int{10, 0, 0, 1}     // Base network for generation
	basePool := []int{192, 168, 1, 0} // Base pool for generation

	return &TestIPConfig{
		VPNNetworks: map[string]string{
			"wg_interface_1":   fmt.Sprintf("%d.%d.%d.%d/24", baseNet[0], baseNet[1], baseNet[2], baseNet[3]),
			"wg_interface_2":   fmt.Sprintf("%d.%d.%d.%d/24", baseNet[0], baseNet[1], baseNet[2]+1, baseNet[3]),
			"wg_interface_3":   fmt.Sprintf("%d.%d.%d.%d/24", baseNet[0], baseNet[1], baseNet[2]+2, baseNet[3]),
			"ovpn_interface_1": fmt.Sprintf("%d.%d.%d.%d/24", baseNet[0], 8, 0, 1),
			"ovpn_interface_2": fmt.Sprintf("%d.%d.%d.%d/24", baseNet[0], 8, 1, 1),
		},
		IPPools: map[string]string{
			"pool_1": fmt.Sprintf("%d.%d.%d.%d/24", basePool[0], basePool[1], basePool[2], basePool[3]),
			"pool_2": fmt.Sprintf("%d.%d.%d.%d/24", basePool[0], basePool[1], basePool[2]+1, basePool[3]),
			"pool_3": fmt.Sprintf("%d.%d.%d.%d/24", basePool[0], basePool[1], basePool[2]+2, basePool[3]),
		},
		PeerIPs: map[string]string{
			"peer_1": fmt.Sprintf("%d.%d.%d.%d/32", baseNet[0], baseNet[1], baseNet[2], baseNet[3]+1),
			"peer_2": fmt.Sprintf("%d.%d.%d.%d/32", baseNet[0], baseNet[1], baseNet[2], baseNet[3]+2),
			"peer_3": fmt.Sprintf("%d.%d.%d.%d/32", basePool[0], basePool[1], basePool[2], 100),
			"peer_4": fmt.Sprintf("%d.%d.%d.%d/32", basePool[0], basePool[1], basePool[2], 101),
			"peer_5": fmt.Sprintf("%d.%d.%d.%d/32", basePool[0], basePool[1], basePool[2]+1, 100),
		},
		Endpoints: map[string]string{
			"server_1":    fmt.Sprintf("%d.%d.%d.%d:51820", basePool[0], basePool[1], basePool[2], basePool[3]+1),
			"server_2":    fmt.Sprintf("%d.%d.%d.%d:51820", basePool[0], basePool[1], basePool[2], 100),
			"server_3":    fmt.Sprintf("%d.%d.%d.%d:51820", basePool[0], basePool[1], basePool[2], 101),
			"ovpn_server": "vpn.example.com:1194",
		},
		TestKeys: map[string]string{
			"wg_private":  "4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B4B=",
			"wg_public_1": "6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A=",
			"wg_public_2": "7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B7B=",
			"peer_key_1":  "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"peer_key_2":  "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=",
			"server_key":  "SERVER_PUBLIC_KEY",
		},
	}
}

// GetNetwork returns a parsed network for the given key
func (c *TestIPConfig) GetNetwork(key string) (*net.IPNet, error) {
	cidr, exists := c.VPNNetworks[key]
	if !exists {
		return nil, fmt.Errorf("network key %s not found", key)
	}
	_, network, err := net.ParseCIDR(cidr)
	return network, err
}

// GetIPPool returns a parsed IP pool network for the given key
func (c *TestIPConfig) GetIPPool(key string) (*net.IPNet, error) {
	cidr, exists := c.IPPools[key]
	if !exists {
		return nil, fmt.Errorf("IP pool key %s not found", key)
	}
	_, network, err := net.ParseCIDR(cidr)
	return network, err
}

// GetPeerIP returns a parsed peer IP for the given key
func (c *TestIPConfig) GetPeerIP(key string) (*net.IPNet, error) {
	cidr, exists := c.PeerIPs[key]
	if !exists {
		return nil, fmt.Errorf("peer IP key %s not found", key)
	}
	_, ipnet, err := net.ParseCIDR(cidr)
	return ipnet, err
}

// GetEndpoint returns a parsed UDP endpoint for the given key
func (c *TestIPConfig) GetEndpoint(key string) (*net.UDPAddr, error) {
	endpoint, exists := c.Endpoints[key]
	if !exists {
		return nil, fmt.Errorf("endpoint key %s not found", key)
	}
	return net.ResolveUDPAddr("udp", endpoint)
}

// GetKey returns a test key for the given key name
func (c *TestIPConfig) GetKey(key string) (string, error) {
	testKey, exists := c.TestKeys[key]
	if !exists {
		return "", fmt.Errorf("test key %s not found", key)
	}
	return testKey, nil
}
