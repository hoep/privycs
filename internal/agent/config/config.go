package config

import (
	"crypto/tls"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/hoep/privycs/pkg/security"
)

// Config represents the agent configuration
type Config struct {
	Agent        AgentConfig        `yaml:"agent"`
	ControlPlane ControlPlaneConfig `yaml:"control_plane"`
	Metrics      MetricsConfig      `yaml:"metrics"`
	Security     SecurityConfig     `yaml:"security"`
	Commands     CommandsConfig     `yaml:"commands"`
	Cache        CacheConfig        `yaml:"cache"`
}

// AgentConfig contains agent-specific configuration
type AgentConfig struct {
	ID          string       `yaml:"id"`
	Name        string       `yaml:"name"`
	Environment string       `yaml:"environment"`
	LogLevel    string       `yaml:"log_level"`
	WorkDir     string       `yaml:"work_dir"`
	PidFile     string       `yaml:"pid_file"`
	MaxMemoryMB int          `yaml:"max_memory_mb"`
	HealthCheck HealthConfig `yaml:"health_check"`
}

// ControlPlaneConfig contains control plane connection settings
type ControlPlaneConfig struct {
	URL               string        `yaml:"url"`
	Token             string        `yaml:"token"`
	ReconnectDelay    time.Duration `yaml:"reconnect_delay"`
	HeartbeatInterval time.Duration `yaml:"heartbeat_interval"`
	TimeoutSeconds    int           `yaml:"timeout_seconds"`
	MaxRetries        int           `yaml:"max_retries"`
}

// MetricsConfig contains metrics collection settings
type MetricsConfig struct {
	Enabled         bool `yaml:"enabled"`
	IntervalSeconds int  `yaml:"interval_seconds"`
	BufferSize      int  `yaml:"buffer_size"`
	CPUEnabled      bool `yaml:"cpu_enabled"`
	MemoryEnabled   bool `yaml:"memory_enabled"`
	NetworkEnabled  bool `yaml:"network_enabled"`
	DiskEnabled     bool `yaml:"disk_enabled"`
}

// SecurityConfig contains security settings
type SecurityConfig struct {
	TLSConfig    *tls.Config `yaml:"-"`
	CertFile     string      `yaml:"cert_file"`
	KeyFile      string      `yaml:"key_file"`
	CAFile       string      `yaml:"ca_file"`
	SandboxMode  bool        `yaml:"sandbox_mode"`
	AllowedPaths []string    `yaml:"allowed_paths"`
}

// CommandsConfig contains command execution settings
type CommandsConfig struct {
	TimeoutSeconds int       `yaml:"timeout_seconds"`
	WireGuard      CmdConfig `yaml:"wireguard"`
	IPTables       CmdConfig `yaml:"iptables"`
	SystemCtl      CmdConfig `yaml:"systemctl"`
}

// CmdConfig contains configuration for specific commands
type CmdConfig struct {
	Enabled bool     `yaml:"enabled"`
	Path    string   `yaml:"path"`
	Args    []string `yaml:"args"`
}

// CacheConfig contains configuration cache settings
type CacheConfig struct {
	Enabled      bool          `yaml:"enabled"`
	Size         int           `yaml:"size"`
	TTL          time.Duration `yaml:"ttl"`
	SyncInterval time.Duration `yaml:"sync_interval"`
	FilePath     string        `yaml:"file_path"`
}

// HealthConfig contains health check configuration
type HealthConfig struct {
	Enabled         bool   `yaml:"enabled"`
	Port            int    `yaml:"port"`
	Path            string `yaml:"path"`
	IntervalSeconds int    `yaml:"interval_seconds"`
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		Agent:        defaultAgentConfig(),
		ControlPlane: defaultControlPlaneConfig(),
		Metrics:      defaultMetricsConfig(),
		Security:     defaultSecurityConfig(),
		Commands:     defaultCommandsConfig(),
		Cache:        defaultCacheConfig(),
	}
}

// defaultAgentConfig returns default agent configuration
func defaultAgentConfig() AgentConfig {
	return AgentConfig{
		Environment: "production",
		LogLevel:    "info",
		WorkDir:     "/var/lib/privycs-agent",
		PidFile:     "/var/run/privycs-agent.pid",
		MaxMemoryMB: 50,
		HealthCheck: HealthConfig{
			Enabled:         true,
			Port:            8080,
			Path:            "/health",
			IntervalSeconds: 30,
		},
	}
}

// defaultControlPlaneConfig returns default control plane configuration
func defaultControlPlaneConfig() ControlPlaneConfig {
	return ControlPlaneConfig{
		ReconnectDelay:    5 * time.Second,
		HeartbeatInterval: 30 * time.Second,
		TimeoutSeconds:    10,
		MaxRetries:        5,
	}
}

// defaultMetricsConfig returns default metrics configuration
func defaultMetricsConfig() MetricsConfig {
	return MetricsConfig{
		Enabled:         true,
		IntervalSeconds: 5,
		BufferSize:      1000,
		CPUEnabled:      true,
		MemoryEnabled:   true,
		NetworkEnabled:  true,
		DiskEnabled:     true,
	}
}

// defaultSecurityConfig returns default security configuration
func defaultSecurityConfig() SecurityConfig {
	return SecurityConfig{
		SandboxMode:  true,
		AllowedPaths: []string{"/etc/wireguard", "/var/log/privycs"},
	}
}

// defaultCommandsConfig returns default commands configuration
func defaultCommandsConfig() CommandsConfig {
	return CommandsConfig{
		TimeoutSeconds: 30,
		WireGuard: CmdConfig{
			Enabled: true,
			Path:    "/usr/bin/wg",
		},
		IPTables: CmdConfig{
			Enabled: true,
			Path:    "/usr/sbin/iptables",
		},
		SystemCtl: CmdConfig{
			Enabled: true,
			Path:    "/usr/bin/systemctl",
		},
	}
}

// defaultCacheConfig returns default cache configuration
func defaultCacheConfig() CacheConfig {
	return CacheConfig{
		Enabled:      true,
		Size:         100,
		TTL:          1 * time.Hour,
		SyncInterval: 5 * time.Minute,
		FilePath:     "/var/lib/privycs-agent/cache.json",
	}
}

// Load loads configuration from file
func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	if configPath == "" {
		return cfg, nil
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return cfg, nil
	}

	// Validate path to prevent directory traversal
	if err := security.ValidatePath(configPath); err != nil {
		return nil, fmt.Errorf("config path validation failed for '%s': %w", configPath, err)
	}

	data, err := os.ReadFile(configPath) // #nosec G304 -- path validated by security.ValidatePath above
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", configPath, err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	if err := cfg.setupTLS(); err != nil {
		return nil, fmt.Errorf("TLS setup failed: %w", err)
	}

	return cfg, nil
}

// Save saves configuration to file
func (c *Config) Save(configPath string) error {
	// Agent config directory - owner + group access
	if err := os.MkdirAll(filepath.Dir(configPath), 0750); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// validate validates the configuration
func (c *Config) validate() error {
	if c.ControlPlane.URL == "" {
		return fmt.Errorf("control_plane.url is required")
	}

	if c.Agent.WorkDir == "" {
		return fmt.Errorf("agent.work_dir is required")
	}

	if c.Metrics.IntervalSeconds < 1 {
		return fmt.Errorf("metrics.interval_seconds must be >= 1")
	}

	if c.Commands.TimeoutSeconds < 1 {
		return fmt.Errorf("commands.timeout_seconds must be >= 1")
	}

	return nil
}

// setupTLS configures TLS settings
func (c *Config) setupTLS() error {
	if c.Security.CertFile == "" || c.Security.KeyFile == "" {
		// WARNING: InsecureSkipVerify should only be used in development
		// Production environments MUST provide valid certificates
		c.Security.TLSConfig = &tls.Config{
			InsecureSkipVerify: true, // #nosec G402 - Development/testing only
			MinVersion:         tls.VersionTLS13,
		}
		return nil
	}

	cert, err := tls.LoadX509KeyPair(c.Security.CertFile, c.Security.KeyFile)
	if err != nil {
		return fmt.Errorf("failed to load certificate: %w", err)
	}

	c.Security.TLSConfig = &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_AES_128_GCM_SHA256,
			tls.TLS_CHACHA20_POLY1305_SHA256,
		},
	}

	return nil
}
