package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// PrivycsConfig represents the main configuration structure
type PrivycsConfig struct {
	Environment  string       `json:"environment"`
	SystemConfig SystemConfig `json:"system_config"`
	Database     DatabaseConf `json:"database"`
	Agent        AgentConfig  `json:"agent"`
	Gateway      GatewayConf  `json:"gateway"`
	Frontend     FrontendConf `json:"frontend"`
	Logging      LoggingConf  `json:"logging"`
	Security     SecurityConf `json:"security"`
}

type SystemConfig struct {
	Hostname string `json:"hostname"`
	Domain   string `json:"domain"`
}

type DatabaseConf struct {
	Host              string `json:"host"`
	Port              int    `json:"port"`
	Name              string `json:"name"`
	Username          string `json:"username"`
	Password          string `json:"password"`
	SSLMode           string `json:"ssl_mode"`
	MaxConnections    int    `json:"max_connections"`
	ConnectionTimeout string `json:"connection_timeout"`
}

type AgentConfig struct {
	ServerID                   string `json:"server_id"`
	Location                   string `json:"location"`
	APIPort                    int    `json:"api_port"`
	MetricsPort                int    `json:"metrics_port"`
	MonitoringEnabled          bool   `json:"monitoring_enabled"`
	VPNMonitorInterval         string `json:"vpn_monitor_interval"` // Renamed from wireguard_monitor_interval - covers WG+OVPN
	MetricsCollectionInterval  string `json:"metrics_collection_interval"`
	LatencyMonitorInterval     string `json:"latency_monitor_interval"`
	OverlayHealthCheckInterval string `json:"overlay_health_check_interval"` // Initial fallback, runtime value from Gateway
	GatewayURL                 string `json:"gateway_url"`
	EnrollmentToken            string `json:"enrollment_token,omitempty"` // One-time enrollment token (cleared after enrollment)
	JWTToken                   string `json:"jwt_token,omitempty"`        // Permanent JWT token (set after enrollment)
	// SkipTLSVerify disables TLS certificate verification for the gateway connection.
	// SECURITY (P0-2): default false (verify) -- it was previously hardcoded true, which
	// opened a MITM channel. Set to true ONLY for gateways with a self-signed / internal
	// certificate that the agent host does not trust.
	SkipTLSVerify bool `json:"skip_tls_verify,omitempty"`
	// NOTE: Runtime intervals (CrowdSec, Firewall, OverlayHealth) are sent by Gateway via WebSocket
}

type GatewayConf struct {
	Host             string   `json:"host"`
	Port             int      `json:"port"`
	WebSocketEnabled bool     `json:"websocket_enabled"`
	TLSEnabled       bool     `json:"tls_enabled"`
	CertFile         string   `json:"cert_file"`
	KeyFile          string   `json:"key_file"`
	CORSOrigins      []string `json:"cors_origins"`
}

type FrontendConf struct {
	Port          int    `json:"port"`
	Host          string `json:"host"`
	APIBaseURL    string `json:"api_base_url"`
	WebSocketURL  string `json:"websocket_url"`
	LatencyAPIURL string `json:"latency_api_url"`
}

type LoggingConf struct {
	Level               string `json:"level"`
	Format              string `json:"format"`
	EnableDebug         bool   `json:"enable_debug"`
	RemoteLogLevel      string `json:"remote_log_level"`      // Log level for DB storage: DEBUG, INFO, WARNING, ERROR
	EnableRemoteLogging bool   `json:"enable_remote_logging"` // Enable/disable sending logs to Gateway/DB
}

type SecurityConf struct {
	JWTSecret   string `json:"jwt_secret"`
	CSRFEnabled bool   `json:"csrf_enabled"`
}

// Global config instance
var privycsConfig *PrivycsConfig

// loadPrivycsConfig loads configuration from JSON file
func loadPrivycsConfig() (*PrivycsConfig, error) {
	if privycsConfig != nil {
		return privycsConfig, nil
	}

	configPath := getConfigPath()

	// Validate path to prevent directory traversal
	if err := security.ValidatePath(configPath); err != nil {
		return nil, fmt.Errorf("config path validation failed for '%s': %w", configPath, err)
	}

	data, err := ioutil.ReadFile(configPath) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	var config PrivycsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	privycsConfig = &config
	return privycsConfig, nil
}

// getConfigPath returns the path to the configuration file
func getConfigPath() string {
	if configPath := os.Getenv("PRIVYCS_CONFIG_PATH"); configPath != "" {
		return configPath
	}

	// Try relative paths
	candidates := []string{
		"config/privycs.json",
		"../config/privycs.json",
		"../../config/privycs.json",
		"/etc/privycs/privycs.json",
		"/opt/privycs/config/privycs.json",
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			abs, _ := filepath.Abs(candidate)
			return abs
		}
	}

	// Default fallback
	return "config/privycs.json"
}

// getDatabaseConnectionStringFromConfig returns database connection string from config
func getDatabaseConnectionStringFromConfig() string {
	config, err := loadPrivycsConfig()
	if err != nil {
		// Fallback to environment/defaults
		return getDatabaseConnectionString()
	}

	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		config.Database.Username,
		config.Database.Password,
		config.Database.Host,
		config.Database.Port,
		config.Database.Name,
		config.Database.SSLMode)
}

// getAgentConfigFromJSON returns agent-specific configuration
func getAgentConfigFromJSON() (string, string, int) {
	config, err := loadPrivycsConfig()
	if err != nil {
		// Fallback to environment/defaults
		return getAgentConfiguration()
	}

	return config.Agent.ServerID, config.Agent.Location, config.Agent.APIPort
}

// NetworkConstants represents network configuration structure
type NetworkConstants struct {
	LatencyGateways []string `json:"latency_gateways"`
}

// loadNetworkConstants loads network constants from configuration file
func loadNetworkConstants() ([]string, error) {
	configPaths := []string{
		"config/network-constants.json",
		"../config/network-constants.json",
		"../../config/network-constants.json",
	}

	var data []byte
	var err error

	for _, path := range configPaths {
		if _, statErr := os.Stat(path); statErr == nil {
			// Validate path to prevent directory traversal
			if verr := security.ValidatePath(path); verr != nil {
				continue // Skip invalid paths
			}

			data, err = ioutil.ReadFile(path) // #nosec G304 -- path validated by security.ValidatePath above
			if err == nil {
				break
			}
		}
	}

	if err != nil {
		// Return fallback gateways if config file not found
		return []string{"10.30.10.254", "192.168.15.254", "10.40.10.254"}, nil
	}

	var networkConstants NetworkConstants
	if err := json.Unmarshal(data, &networkConstants); err != nil {
		// Return fallback gateways if parsing fails
		return []string{"10.30.10.254", "192.168.15.254", "10.40.10.254"}, nil
	}

	if len(networkConstants.LatencyGateways) == 0 {
		// Return fallback gateways if no gateways configured
		return []string{"10.30.10.254", "192.168.15.254", "10.40.10.254"}, nil
	}

	return networkConstants.LatencyGateways, nil
}

// getMetricsCollectionInterval returns the configured metrics collection interval
func getMetricsCollectionInterval() time.Duration {
	config, err := loadPrivycsConfig()
	if err != nil {
		// Fallback to 5 seconds if config cannot be loaded
		return 5 * time.Second
	}

	if config.Agent.MetricsCollectionInterval == "" {
		// Fallback to 5 seconds if not configured
		return 5 * time.Second
	}

	interval, err := time.ParseDuration(config.Agent.MetricsCollectionInterval)
	if err != nil {
		// Fallback to 5 seconds if parsing fails
		return 5 * time.Second
	}

	return interval
}

// getLatencyMonitorInterval returns the configured latency monitoring interval
func getLatencyMonitorInterval() time.Duration {
	config, err := loadPrivycsConfig()
	if err != nil {
		// Fallback to 5 minutes if config cannot be loaded
		return 5 * time.Minute
	}

	if config.Agent.LatencyMonitorInterval == "" {
		// Fallback to 5 minutes if not configured
		return 5 * time.Minute
	}

	interval, err := time.ParseDuration(config.Agent.LatencyMonitorInterval)
	if err != nil {
		// Fallback to 5 minutes if parsing fails
		return 5 * time.Minute
	}

	return interval
}

// getOverlayHealthCheckInterval returns the configured overlay health check interval from config file
// This is the initial fallback value before Gateway sends runtime config via WebSocket
func getOverlayHealthCheckInterval() time.Duration {
	config, err := loadPrivycsConfig()
	if err != nil {
		// Fallback to 1 minute if config cannot be loaded
		return 1 * time.Minute
	}

	if config.Agent.OverlayHealthCheckInterval == "" {
		// Fallback to 1 minute if not configured
		return 1 * time.Minute
	}

	interval, err := time.ParseDuration(config.Agent.OverlayHealthCheckInterval)
	if err != nil {
		// Fallback to 1 minute if parsing fails
		return 1 * time.Minute
	}

	return interval
}

// NOTE: Runtime intervals (CrowdSec, Firewall, OverlayHealth) are sent by Gateway via WebSocket
// See handleSystemConfig() in websocket_agent_handlers.go
// The config file values are only used as initial fallbacks before Gateway connection
