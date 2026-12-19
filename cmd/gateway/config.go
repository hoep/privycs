package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// privycsConfigPath resolves the path to privycs.json WITHOUT a compiled-in,
// deployment-specific location. Resolution order:
//  1. PRIVYCS_CONFIG env override (operator can point anywhere),
//  2. the standard install location /etc/privycs/privycs.json (real installs),
//  3. the in-tree ./config/privycs.json (dev source-tree fallback).
//
// This lets one binary serve a production install (/opt/privycs) and a dev
// checkout alike; previously several call sites hardcoded the dev path
// "/home/privycs/projects/privycs/config/privycs.json", so a real install read
// a non-existent file and the settings UI (incl. the DB password) came up empty.
// standardConfigPath is the packaged location; a variable so tests can
// exercise the relative fallback on hosts that have the packaged file.
var standardConfigPath = "/etc/privycs/privycs.json"

func privycsConfigPath() string {
	// PRIVYCS_CONFIG_PATH is the pre-existing override honored by ssl_config.go;
	// accept both names so no deployment's env contract breaks.
	for _, env := range []string{"PRIVYCS_CONFIG", "PRIVYCS_CONFIG_PATH"} {
		if p := os.Getenv(env); p != "" {
			return p
		}
	}
	if _, err := os.Stat(standardConfigPath); err == nil {
		return standardConfigPath
	}
	return "config/privycs.json"
}

// privycsBasePath resolves the product install root WITHOUT a compiled-in dev
// path. Order: PRIVYCS_BASE_PATH env override, then derive from the running
// executable (the gateway binary lives at <base>/bin/gateway, so the root is two
// dirs up — correct on both a dev checkout and an /opt install), then the
// standard install root /opt/privycs. Replaces literals like
// "/home/privycs/projects/privycs" that broke cron/logrotate/SSL paths on real
// installs.
func privycsBasePath() string {
	if p := os.Getenv("PRIVYCS_BASE_PATH"); p != "" {
		return p
	}
	if exe, err := os.Executable(); err == nil {
		base := filepath.Dir(filepath.Dir(exe))
		if base != "" && base != "." && base != "/" {
			return base
		}
	}
	return "/opt/privycs"
}

// detectEnvironment determines if we're running in production or development
func detectEnvironment(jsonConfig map[string]interface{}) string {
	// Explicit config wins.
	if env, ok := jsonConfig["environment"].(string); ok && env != "auto-detect" {
		return env
	}

	// Deployment-agnostic override.
	if env := os.Getenv("PRIVYCS_ENV"); env != "" {
		return env
	}

	// Heuristic last resort: a real systemd install ships the gateway unit. No
	// brand-domain probe, no specific dev-box hostname.
	if _, err := os.Stat("/etc/systemd/system/privycs-gateway.service"); err == nil {
		return "production"
	}

	return "development"
}

// LoadConfig loads gateway configuration with environment detection
func LoadConfig() (*GatewayConfig, error) {
	// Try to load from config file
	config, err := loadConfigFromFile()
	if err != nil {
		// Fallback to environment variables only
		config = loadEnvFallbackConfig()
	}

	// Always apply environment variable overrides for secrets
	// (env vars take precedence over config file for sensitive values)
	applySecretOverrides(config)

	return config, nil
}

// applySecretOverrides reads sensitive values from environment variables.
// Environment variables always take precedence over config file values.
// This ensures secrets are never committed to Git.
func applySecretOverrides(config *GatewayConfig) {
	if v := os.Getenv("PRIVYCS_DB_PASSWORD"); v != "" {
		// Replace password in DATABASE_URL if present
		if config.DatabaseURL != "" {
			if u, err := url.Parse(config.DatabaseURL); err == nil {
				u.User = url.UserPassword(u.User.Username(), v)
				config.DatabaseURL = u.String()
			}
		}
	}
	if v := os.Getenv("PRIVYCS_JWT_SECRET"); v != "" {
		config.JWTSecret = v
	}
	if v := os.Getenv("PRIVYCS_MASTER_KEY"); v != "" {
		config.AgentEncryptionMasterKey = v
	}
}

// loadConfigFromFile loads configuration from JSON file
func loadConfigFromFile() (*GatewayConfig, error) {
	configData, err := os.ReadFile(privycsConfigPath())
	if err != nil {
		return nil, err
	}

	var jsonConfig map[string]interface{}
	if err := json.Unmarshal(configData, &jsonConfig); err != nil {
		return nil, err
	}

	// Detect environment (unused for now)
	environment := detectEnvironment(jsonConfig)
	_ = environment

	gwConfig, ok := jsonConfig["gateway"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("gateway section not found")
	}

	return buildConfigFromJSON(gwConfig, jsonConfig), nil
}

// buildConfigFromJSON constructs config from JSON sections
func buildConfigFromJSON(
	gwConfig map[string]interface{},
	jsonConfig map[string]interface{},
) *GatewayConfig {
	config := createDefaultConfig()
	parseGatewayConfig(config, gwConfig)
	parseDatabaseConfig(config, jsonConfig)
	parseLatencyConfig(config, jsonConfig)
	parseLoggingConfig(config, jsonConfig)
	parseSecurityConfig(config, jsonConfig)
	return config
}

// privycsConfigDir is the product config directory; PRIVYCS_CONFIG_DIR relocates
// it (install.sh's PRIVYCS_CONFIG). Single source for every /etc/privycs/* path
// (secrets, signing keys, certs, web-pki, backup creds, ...).
var privycsConfigDir = getEnvOrDefault("PRIVYCS_CONFIG_DIR", "/etc/privycs")

// signingCertDir holds the agent-update / profile signing cert material under the
// config dir. Single source for the gateway's signing-cert paths.
var signingCertDir = privycsConfigDir + "/signing-cert"

// defaultGatewayPort is the single source for the gateway's default listen port;
// the env-overridable fallbacks (SSL proxy backend, web-access nginx) reference
// this instead of re-literalling 8090.
const defaultGatewayPort = 8090

// createDefaultConfig creates default configuration
func createDefaultConfig() *GatewayConfig {
	return &GatewayConfig{
		Host:               "",
		Port:               defaultGatewayPort,
		TLSEnabled:         false,
		HeartbeatInterval:  60 * time.Second,
		MetricsWriteBuffer: 1,
		LogLevel:           "info",
		EnableDebug:        true,
	}
}

// parseGatewayConfig parses gateway section from JSON
func parseGatewayConfig(
	config *GatewayConfig,
	gwConfig map[string]interface{},
) {
	if host, ok := gwConfig["host"].(string); ok {
		config.Host = host
	}
	if port, ok := gwConfig["port"].(float64); ok {
		config.Port = int(port)
	}
	if certFile, ok := gwConfig["cert_file"].(string); ok {
		config.CertFile = certFile
	}
	if keyFile, ok := gwConfig["key_file"].(string); ok {
		config.KeyFile = keyFile
	}
	if tlsEnabled, ok := gwConfig["tls_enabled"].(bool); ok {
		config.TLSEnabled = tlsEnabled
	}
}

// parseDatabaseConfig parses database section from JSON
func parseDatabaseConfig(
	config *GatewayConfig,
	jsonConfig map[string]interface{},
) {
	dbConfig, ok := jsonConfig["database"].(map[string]interface{})
	if !ok {
		return
	}

	host, _ := dbConfig["host"].(string)
	port, _ := dbConfig["port"].(float64)
	name, _ := dbConfig["name"].(string)
	user, _ := dbConfig["username"].(string)
	pass, _ := dbConfig["password"].(string)
	sslMode, _ := dbConfig["ssl_mode"].(string)

	escapedPass := url.QueryEscape(pass)
	config.DatabaseURL = fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		user, escapedPass, host, int(port), name, sslMode,
	)
}

// parseLatencyConfig parses latency monitor section
func parseLatencyConfig(
	config *GatewayConfig,
	jsonConfig map[string]interface{},
) {
	latencyConfig, ok := jsonConfig["latency_monitor"].(map[string]interface{})
	if !ok {
		return
	}

	providers, ok := latencyConfig["providers"].(map[string]interface{})
	if !ok {
		return
	}

	config.LatencyProviders = make(map[string]string)
	for key, value := range providers {
		if host, ok := value.(string); ok {
			config.LatencyProviders[key] = host
		}
	}
}

// parseLoggingConfig parses logging section from JSON
func parseLoggingConfig(
	config *GatewayConfig,
	jsonConfig map[string]interface{},
) {
	loggingConfig, ok := jsonConfig["logging"].(map[string]interface{})
	if !ok {
		return
	}

	if level, ok := loggingConfig["level"].(string); ok {
		config.LogLevel = level
	}
	if enableDebug, ok := loggingConfig["enable_debug"].(bool); ok {
		config.EnableDebug = enableDebug
	}
}

// parseSecurityConfig parses security section from JSON
func parseSecurityConfig(
	config *GatewayConfig,
	jsonConfig map[string]interface{},
) {
	securityConfig, ok := jsonConfig["security"].(map[string]interface{})
	if !ok {
		return
	}

	if jwtSecret, ok := securityConfig["jwt_secret"].(string); ok {
		config.JWTSecret = jwtSecret
	}
}

// loadEnvFallbackConfig creates fallback config from env vars
func loadEnvFallbackConfig() *GatewayConfig {
	config := &GatewayConfig{
		Host:     "0.0.0.0",
		Port:     443,
		CertFile: "./ssl/privycs.crt",
		KeyFile:  "./ssl/privycs.key",
		CAFile:   "./ssl/ca/privycs-root-ca.crt",
		// Fallback URL carries no secret: the real password is injected at load
		// time by applySecretOverrides (PRIVYCS_DB_PASSWORD) or replaced wholesale
		// by applyEnvOverrides (DATABASE_URL). No credential in source — CLAUDE.md rule 2.
		DatabaseURL:        "postgres://privycs@localhost:5432/privycs?sslmode=disable",
		TLSEnabled:         true,
		EnableMTLS:         true,
		HeartbeatInterval:  60 * time.Second,
		MetricsWriteBuffer: 1,
		LogLevel:           "info",
		EnableDebug:        os.Getenv("DEBUG") == "true",
	}

	applyEnvOverrides(config)
	return config
}

// applyEnvOverrides applies environment variable overrides
func applyEnvOverrides(config *GatewayConfig) {
	if port := os.Getenv("GATEWAY_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			config.Port = p
		}
	}

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		config.DatabaseURL = dbURL
	}
}
