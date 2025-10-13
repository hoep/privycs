package vpn

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// FallbackTargets represents fallback DNS servers configuration
type FallbackTargets struct {
	DNSServers      []string `json:"dns_servers"`
	LatencyGateways []string `json:"latency_gateways"`
	Description     string   `json:"description"`
}

// GatewayConfig represents gateway discovery configuration
type GatewayConfig struct {
	GatewayCandidates struct {
		StandardIPs       []string `json:"standard_ips"`
		TimeoutSeconds    int      `json:"timeout_seconds"`
		CacheIntervalMins int      `json:"cache_interval_minutes"`
	} `json:"gateway_candidates"`
	PingConfig struct {
		Count          int    `json:"count"`
		TimeoutSeconds int    `json:"timeout_seconds"`
		Command        string `json:"command"`
	} `json:"ping_config"`
	DiscoveryConfig struct {
		MaxConcurrentPings int `json:"max_concurrent_pings"`
		RetryAttempts      int `json:"retry_attempts"`
	} `json:"discovery_config"`
}

// ConfigLoader handles loading configuration from JSON files
type ConfigLoader struct {
	configPath string
}

// NewConfigLoader creates a new configuration loader
func NewConfigLoader() *ConfigLoader {
	return &ConfigLoader{
		configPath: "config",
	}
}

// LoadFallbackTargets loads fallback DNS servers from JSON
func (cl *ConfigLoader) LoadFallbackTargets() ([]string, error) {
	file := filepath.Join(cl.configPath, "fallback_targets.json")

	// Validate path to prevent directory traversal
	if err := security.ValidatePath(file); err != nil {
		return []string{"8.8.8.8", "1.1.1.1"}, nil
	}

	data, err := os.ReadFile(file) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		// Return default values if file doesn't exist
		return []string{"8.8.8.8", "1.1.1.1"}, nil
	}

	var config FallbackTargets
	if err := json.Unmarshal(data, &config); err != nil {
		return []string{"8.8.8.8", "1.1.1.1"}, nil
	}

	return config.DNSServers, nil
}

// LoadGatewayConfig loads gateway discovery configuration from JSON
func (cl *ConfigLoader) LoadGatewayConfig() (*GatewayConfig, error) {
	file := filepath.Join(cl.configPath, "gateway_config.json")

	// Validate path to prevent directory traversal
	if err := security.ValidatePath(file); err != nil {
		return cl.getDefaultGatewayConfig(), nil
	}

	data, err := os.ReadFile(file) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		// Return default configuration
		return cl.getDefaultGatewayConfig(), nil
	}

	var config GatewayConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return cl.getDefaultGatewayConfig(), nil
	}

	return &config, nil
}

// getDefaultGatewayConfig provides fallback configuration
func (cl *ConfigLoader) getDefaultGatewayConfig() *GatewayConfig {
	config := &GatewayConfig{}
	config.GatewayCandidates.StandardIPs = []string{".1", ".254", ".253", ".100", ".10", ".2"}
	config.GatewayCandidates.TimeoutSeconds = 2
	config.GatewayCandidates.CacheIntervalMins = 5
	config.PingConfig.Count = 1
	config.PingConfig.TimeoutSeconds = 2
	config.PingConfig.Command = "ping"
	return config
}

// GetCacheInterval returns cache interval as time.Duration
func (gc *GatewayConfig) GetCacheInterval() time.Duration {
	return time.Duration(gc.GatewayCandidates.CacheIntervalMins) * time.Minute
}
