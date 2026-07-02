package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tests for the pure configuration helpers in ssl_config.go. Prefix: sslcfg.
// These exercise env-var override paths and default construction only; no
// shelling out, network, or real file writes outside of t.TempDir().

func TestSslcfgGetHostnameEnvOverride(t *testing.T) {
	t.Setenv("PRIVYCS_HOSTNAME", "custom-host.example")
	// With the env var set, getHostname returns before any exec call.
	if got := getHostname(); got != "custom-host.example" {
		t.Errorf("getHostname() = %q, want %q", got, "custom-host.example")
	}
}

func TestSslcfgGetEnvOrDefault(t *testing.T) {
	t.Setenv("SSLCFG_TEST_KEY", "from-env")
	if got := getEnvOrDefault("SSLCFG_TEST_KEY", "fallback"); got != "from-env" {
		t.Errorf("getEnvOrDefault env path = %q, want %q", got, "from-env")
	}

	if err := os.Unsetenv("SSLCFG_TEST_UNSET"); err != nil {
		t.Fatalf("unsetenv: %v", err)
	}
	if got := getEnvOrDefault("SSLCFG_TEST_UNSET", "fallback"); got != "fallback" {
		t.Errorf("getEnvOrDefault default path = %q, want %q", got, "fallback")
	}

	// Empty env var must still fall back to the default.
	t.Setenv("SSLCFG_TEST_EMPTY", "")
	if got := getEnvOrDefault("SSLCFG_TEST_EMPTY", "fallback"); got != "fallback" {
		t.Errorf("getEnvOrDefault empty-env = %q, want %q", got, "fallback")
	}
}

func TestSslcfgGetEnvOrDefaultPath(t *testing.T) {
	// Env override wins verbatim.
	t.Setenv("SSLCFG_PATH_KEY", "/explicit/path")
	if got := getEnvOrDefaultPath("SSLCFG_PATH_KEY", "/base", "rel/dir"); got != "/explicit/path" {
		t.Errorf("getEnvOrDefaultPath env path = %q, want %q", got, "/explicit/path")
	}

	if err := os.Unsetenv("SSLCFG_PATH_UNSET"); err != nil {
		t.Fatalf("unsetenv: %v", err)
	}
	want := filepath.Join("/base", "rel/dir")
	if got := getEnvOrDefaultPath("SSLCFG_PATH_UNSET", "/base", "rel/dir"); got != want {
		t.Errorf("getEnvOrDefaultPath join path = %q, want %q", got, want)
	}
}

func TestSslcfgGetDefaultSSLConfigDefaults(t *testing.T) {
	// Clear all env vars that influence the defaults.
	for _, k := range []string{
		"PRIVYCS_BASE_PATH", "PRIVYCS_SSL_SCRIPTS_PATH", "PRIVYCS_SSL_CONFIG_PATH",
		"PRIVYCS_CERTBOT_WORK_DIR", "PRIVYCS_CERTBOT_CONFIG_DIR", "PRIVYCS_CERTBOT_LOGS_DIR",
		"PRIVYCS_CERTBOT_LIVE_DIR", "PRIVYCS_NGINX_SITES_AVAILABLE", "PRIVYCS_NGINX_SITES_ENABLED",
		"PRIVYCS_NGINX_CONFIG_DIR", "PRIVYCS_FRONTEND_DIST_PATH", "PRIVYCS_HEALTH_MONITOR_SCRIPT",
		"PRIVYCS_RENEW_CERTIFICATES_SCRIPT", "PRIVYCS_DEPLOY_CERTIFICATES_SCRIPT",
	} {
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unsetenv %s: %v", k, err)
		}
	}

	// Pin the install root so the assertion is deterministic: without an env
	// override, privycsBasePath() derives the base from os.Executable(), which
	// under `go test` is the build temp dir (e.g. /tmp/go-build...). The old
	// compiled-in "/home/privycs/projects/privycs" literal was removed by the
	// no-dev-tree hardcoding sweep; the default sub-paths below are what this
	// test actually pins, relative to the resolved base.
	t.Setenv("PRIVYCS_BASE_PATH", "/opt/privycs")

	cfg := getDefaultSSLConfig()

	if cfg.BasePath != "/opt/privycs" {
		t.Errorf("BasePath = %q", cfg.BasePath)
	}
	wantScripts := filepath.Join(cfg.BasePath, "scripts/ssl")
	if cfg.ScriptsPath != wantScripts {
		t.Errorf("ScriptsPath = %q, want %q", cfg.ScriptsPath, wantScripts)
	}
	if cfg.ConfigPath != filepath.Join(wantScripts, "config") {
		t.Errorf("ConfigPath = %q", cfg.ConfigPath)
	}
	if cfg.Certbot.ConfigDir != "/etc/letsencrypt" {
		t.Errorf("Certbot.ConfigDir = %q", cfg.Certbot.ConfigDir)
	}
	if cfg.Certbot.LiveDir != "/etc/letsencrypt/live" {
		t.Errorf("Certbot.LiveDir = %q", cfg.Certbot.LiveDir)
	}
	if cfg.Nginx.SitesAvailable != "/etc/nginx/sites-available" {
		t.Errorf("Nginx.SitesAvailable = %q", cfg.Nginx.SitesAvailable)
	}
	if cfg.Frontend.DistPath != filepath.Join(cfg.BasePath, "frontend/dist") {
		t.Errorf("Frontend.DistPath = %q", cfg.Frontend.DistPath)
	}
	if !strings.HasSuffix(cfg.Scripts.HealthMonitor, "health-monitor.sh") {
		t.Errorf("Scripts.HealthMonitor = %q", cfg.Scripts.HealthMonitor)
	}
}

func TestSslcfgGetDefaultSSLConfigEnvOverride(t *testing.T) {
	t.Setenv("PRIVYCS_BASE_PATH", "/opt/privycs")
	t.Setenv("PRIVYCS_CERTBOT_CONFIG_DIR", "/custom/le")

	cfg := getDefaultSSLConfig()

	if cfg.BasePath != "/opt/privycs" {
		t.Errorf("BasePath = %q, want /opt/privycs", cfg.BasePath)
	}
	// ScriptsPath derives from the overridden base path.
	if cfg.ScriptsPath != filepath.Join("/opt/privycs", "scripts/ssl") {
		t.Errorf("ScriptsPath = %q", cfg.ScriptsPath)
	}
	if cfg.Certbot.ConfigDir != "/custom/le" {
		t.Errorf("Certbot.ConfigDir = %q, want /custom/le", cfg.Certbot.ConfigDir)
	}
}

func TestSslcfgGetDefaultServicesConfigDefault(t *testing.T) {
	for _, k := range []string{"PRIVYCS_BACKEND_HOST", "PRIVYCS_BACKEND_PORT"} {
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unsetenv %s: %v", k, err)
		}
	}
	cfg := getDefaultServicesConfig()
	if cfg.Proxy.BackendHost != "localhost" {
		t.Errorf("BackendHost = %q, want localhost", cfg.Proxy.BackendHost)
	}
	if cfg.Proxy.BackendPort != 8090 {
		t.Errorf("BackendPort = %d, want 8090", cfg.Proxy.BackendPort)
	}
}

func TestSslcfgGetDefaultServicesConfigValidPort(t *testing.T) {
	t.Setenv("PRIVYCS_BACKEND_HOST", "10.0.0.5")
	t.Setenv("PRIVYCS_BACKEND_PORT", "9000")
	cfg := getDefaultServicesConfig()
	if cfg.Proxy.BackendHost != "10.0.0.5" {
		t.Errorf("BackendHost = %q", cfg.Proxy.BackendHost)
	}
	if cfg.Proxy.BackendPort != 9000 {
		t.Errorf("BackendPort = %d, want 9000", cfg.Proxy.BackendPort)
	}
}

func TestSslcfgGetDefaultServicesConfigInvalidPort(t *testing.T) {
	t.Setenv("PRIVYCS_BACKEND_PORT", "not-a-number")
	cfg := getDefaultServicesConfig()
	// Parse failure falls back to 8090.
	if cfg.Proxy.BackendPort != 8090 {
		t.Errorf("BackendPort = %d, want 8090 on parse error", cfg.Proxy.BackendPort)
	}
}

func TestSslcfgGetDefaultServicesConfigNegativePort(t *testing.T) {
	t.Setenv("PRIVYCS_BACKEND_PORT", "-1")
	cfg := getDefaultServicesConfig()
	// Non-positive port is rejected, falls back to 8090.
	if cfg.Proxy.BackendPort != 8090 {
		t.Errorf("BackendPort = %d, want 8090 for non-positive port", cfg.Proxy.BackendPort)
	}
}

func TestSslcfgLoadPrivycsConfigMissingFile(t *testing.T) {
	// Point at a nonexistent file inside a temp dir; loader must fall back to
	// defaults and return no error.
	missing := filepath.Join(t.TempDir(), "does-not-exist.json")
	t.Setenv("PRIVYCS_CONFIG_PATH", missing)
	t.Setenv("PRIVYCS_ENVIRONMENT", "staging")
	t.Setenv("PRIVYCS_DOMAIN", "test.local")

	cfg, err := loadPrivycsConfig()
	if err != nil {
		t.Fatalf("loadPrivycsConfig returned error: %v", err)
	}
	if cfg.Environment != "staging" {
		t.Errorf("Environment = %q, want staging", cfg.Environment)
	}
	if cfg.SystemConfig.Domain != "test.local" {
		t.Errorf("Domain = %q, want test.local", cfg.SystemConfig.Domain)
	}
	if cfg.SSL.BasePath == "" {
		t.Errorf("SSL config should be populated with defaults")
	}
	if cfg.Services.Proxy.BackendPort == 0 {
		t.Errorf("Services config should be populated with defaults")
	}
}

func TestSslcfgLoadPrivycsConfigValidFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")
	content := `{
		"environment": "production",
		"system_config": {
			"hostname": "filehost",
			"domain": "file.example",
			"production_domain": "prod.example",
			"subdomains": {"app": "myapp", "gateway": "gw"}
		},
		"ssl": {"base_path": "/srv/privycs"},
		"services": {"proxy": {"backend_host": "backend.local", "backend_port": 7000}}
	}`
	if err := os.WriteFile(cfgPath, []byte(content), 0600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	t.Setenv("PRIVYCS_CONFIG_PATH", cfgPath)
	// Clear overrides so file values survive.
	for _, k := range []string{"PRIVYCS_DOMAIN", "PRIVYCS_PRODUCTION_DOMAIN", "PRIVYCS_HOSTNAME"} {
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unsetenv %s: %v", k, err)
		}
	}

	cfg, err := loadPrivycsConfig()
	if err != nil {
		t.Fatalf("loadPrivycsConfig returned error: %v", err)
	}
	if cfg.Environment != "production" {
		t.Errorf("Environment = %q, want production", cfg.Environment)
	}
	if cfg.SystemConfig.Domain != "file.example" {
		t.Errorf("Domain = %q, want file.example", cfg.SystemConfig.Domain)
	}
	if cfg.SSL.BasePath != "/srv/privycs" {
		t.Errorf("SSL.BasePath = %q, want /srv/privycs", cfg.SSL.BasePath)
	}
	if cfg.Services.Proxy.BackendHost != "backend.local" {
		t.Errorf("BackendHost = %q, want backend.local", cfg.Services.Proxy.BackendHost)
	}
	if cfg.Services.Proxy.BackendPort != 7000 {
		t.Errorf("BackendPort = %d, want 7000", cfg.Services.Proxy.BackendPort)
	}
}

func TestSslcfgLoadPrivycsConfigInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(cfgPath, []byte("{ this is not json"), 0600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG_PATH", cfgPath)

	cfg, err := loadPrivycsConfig()
	if err != nil {
		t.Fatalf("loadPrivycsConfig must not error on bad JSON: %v", err)
	}
	// Falls back to defaults on parse failure.
	if cfg.SSL.BasePath == "" {
		t.Errorf("expected default SSL config on JSON parse failure")
	}
}
