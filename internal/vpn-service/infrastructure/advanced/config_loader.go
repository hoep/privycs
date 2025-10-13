package advanced

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/hoep/privycs/pkg/security"
)

// NetworkConfig holds network configuration loaded from JSON
type NetworkConfig struct {
	PrivateSubnets map[string]string `json:"private_subnets"`
	PublicDNS      map[string]string `json:"public_dns"`
	TestNetworks   map[string]string `json:"test_networks"`
}

var (
	networkConfig *NetworkConfig
	configMutex   sync.RWMutex
	configLoaded  bool
)

// LoadNetworkConfig loads network configuration from JSON file
func LoadNetworkConfig() (*NetworkConfig, error) {
	configMutex.Lock()
	defer configMutex.Unlock()

	if configLoaded && networkConfig != nil {
		return networkConfig, nil
	}

	// Find config file
	configPath := findConfigFile()
	if configPath == "" {
		return nil, fmt.Errorf("network configuration file not found")
	}

	// Validate path to prevent directory traversal
	if err := security.ValidatePath(configPath); err != nil {
		return nil, fmt.Errorf("config path validation failed for '%s': %w", configPath, err)
	}

	data, err := os.ReadFile(configPath) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		return nil, fmt.Errorf("failed to read network config: %w", err)
	}

	var config NetworkConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse network config: %w", err)
	}

	networkConfig = &config
	configLoaded = true
	return networkConfig, nil
}

// findConfigFile searches for network-constants.json in common locations
func findConfigFile() string {
	// Try relative to current working directory first
	if wd, err := os.Getwd(); err == nil {
		// Look for config in project root
		for i := 0; i < 5; i++ { // Search up to 5 levels up
			configPath := filepath.Join(wd, "config", "network-constants.json")
			if _, err := os.Stat(configPath); err == nil {
				return configPath
			}
			wd = filepath.Dir(wd)
			if wd == "/" || wd == "." {
				break
			}
		}
	}

	// Fallback paths
	fallbackPaths := []string{
		"config/network-constants.json",
		"../../../config/network-constants.json",
		"../../../../config/network-constants.json",
		"../../../../../config/network-constants.json",
	}

	for _, path := range fallbackPaths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return ""
}

// GetPrivateSubnets returns RFC 1918 private network subnets from config
func GetPrivateSubnets() []string {
	config, err := LoadNetworkConfig()
	if err != nil {
		// Fallback to empty slice if config unavailable
		return []string{}
	}

	return []string{
		config.PrivateSubnets["class_a"],
		config.PrivateSubnets["class_b"],
		config.PrivateSubnets["class_c"],
	}
}

// GetLocalNetworks returns all local networks including link-local
func GetLocalNetworks() []string {
	config, err := LoadNetworkConfig()
	if err != nil {
		return []string{}
	}

	return []string{
		config.PrivateSubnets["class_a"],
		config.PrivateSubnets["class_b"],
		config.PrivateSubnets["class_c"],
		config.PrivateSubnets["link_local"],
	}
}

// GetPublicDNSServers returns configured public DNS servers
func GetPublicDNSServers() []string {
	config, err := LoadNetworkConfig()
	if err != nil {
		return []string{}
	}

	return []string{
		config.PublicDNS["google_primary"],
		config.PublicDNS["cloudflare_primary"],
		config.PublicDNS["quad9"],
	}
}

// GetTestNetworkConfig returns test network configuration
func GetTestNetworkConfig() map[string]string {
	config, err := LoadNetworkConfig()
	if err != nil {
		return map[string]string{}
	}

	return config.TestNetworks
}
