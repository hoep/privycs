package config

import (
	"os"
	"testing"
	"time"
)

func TestSetDefaults(t *testing.T) {
	config := &Config{}
	setDefaults(config)

	// Test environment default
	if config.Environment != "development" {
		t.Errorf("Environment: expected 'development', got %s", config.Environment)
	}

	// Test server defaults
	if config.Server.Port != 8080 {
		t.Errorf("Server.Port: expected 8080, got %d", config.Server.Port)
	}
	if config.Server.ListenAddress != "0.0.0.0:8080" {
		t.Errorf("Server.ListenAddress: expected '0.0.0.0:8080', got %s", config.Server.ListenAddress)
	}
	if config.Server.TLSEnabled != false {
		t.Errorf("Server.TLSEnabled: expected false, got %t", config.Server.TLSEnabled)
	}
	if config.Server.ReadTimeout != 30*time.Second {
		t.Errorf("Server.ReadTimeout: expected 30s, got %v", config.Server.ReadTimeout)
	}

	// Test security defaults
	if config.Security.JWT.TokenExpiry != 15*time.Minute {
		t.Errorf("Security.JWT.TokenExpiry: expected 15m, got %v", config.Security.JWT.TokenExpiry)
	}
	if config.Security.PasswordPolicy.MinLength != 12 {
		t.Errorf("Security.PasswordPolicy.MinLength: expected 12, got %d", config.Security.PasswordPolicy.MinLength)
	}
	if !config.Security.Authentication.MFARequired {
		t.Error("Security.Authentication.MFARequired: expected true, got false")
	}

	// Test rate limit defaults
	if !config.RateLimit.Enabled {
		t.Error("RateLimit.Enabled: expected true, got false")
	}
	if config.RateLimit.Strategy != "token_bucket" {
		t.Errorf("RateLimit.Strategy: expected 'token_bucket', got %s", config.RateLimit.Strategy)
	}

	// Test database defaults
	if config.Database.Port != 5432 {
		t.Errorf("Database.Port: expected 5432, got %d", config.Database.Port)
	}
	if config.Database.Database != "privycs_api_gateway" {
		t.Errorf("Database.Database: expected 'privycs_api_gateway', got %s", config.Database.Database)
	}

	// Test cache defaults
	if !config.Cache.Enabled {
		t.Error("Cache.Enabled: expected true, got false")
	}
	if config.Cache.Type != "memory" {
		t.Errorf("Cache.Type: expected 'memory', got %s", config.Cache.Type)
	}

	// Test monitoring defaults
	if !config.Monitoring.Enabled {
		t.Error("Monitoring.Enabled: expected true, got false")
	}
	if config.Monitoring.PrometheusPath != "/metrics" {
		t.Errorf("Monitoring.PrometheusPath: expected '/metrics', got %s", config.Monitoring.PrometheusPath)
	}

	// Test logging defaults
	if config.Logging.Level != "info" {
		t.Errorf("Logging.Level: expected 'info', got %s", config.Logging.Level)
	}
	if config.Logging.Format != "json" {
		t.Errorf("Logging.Format: expected 'json', got %s", config.Logging.Format)
	}
}

func TestSetServerDefaults(t *testing.T) {
	config := &Config{}
	setServerDefaults(config)

	// Test individual fields since slice comparison doesn't work
	if config.Server.ListenAddress != "0.0.0.0:8080" {
		t.Errorf("ListenAddress: expected '0.0.0.0:8080', got %s", config.Server.ListenAddress)
	}
	if config.Server.Port != 8080 {
		t.Errorf("Port: expected 8080, got %d", config.Server.Port)
	}
	if config.Server.TLSEnabled != false {
		t.Errorf("TLSEnabled: expected false, got %t", config.Server.TLSEnabled)
	}
	if config.Server.ReadTimeout != 30*time.Second {
		t.Errorf("ReadTimeout: expected 30s, got %v", config.Server.ReadTimeout)
	}
	if !config.Server.EnableCompression {
		t.Error("EnableCompression: expected true, got false")
	}
	if len(config.Server.CORSOrigins) != 1 || config.Server.CORSOrigins[0] != "*" {
		t.Errorf("CORSOrigins: expected ['*'], got %v", config.Server.CORSOrigins)
	}
}

func TestSetSecurityDefaults(t *testing.T) {
	config := &Config{}
	setSecurityDefaults(config)

	// Test JWT defaults
	if config.Security.JWT.TokenExpiry != 15*time.Minute {
		t.Errorf("JWT.TokenExpiry: expected 15m, got %v", config.Security.JWT.TokenExpiry)
	}
	if config.Security.JWT.RefreshTokenExpiry != 24*time.Hour {
		t.Errorf("JWT.RefreshTokenExpiry: expected 24h, got %v", config.Security.JWT.RefreshTokenExpiry)
	}

	// Test password policy defaults
	if config.Security.PasswordPolicy.MinLength != 12 {
		t.Errorf("PasswordPolicy.MinLength: expected 12, got %d", config.Security.PasswordPolicy.MinLength)
	}
	if !config.Security.PasswordPolicy.RequireUpper {
		t.Error("PasswordPolicy.RequireUpper: expected true")
	}

	// Test authentication defaults
	if !config.Security.Authentication.MFARequired {
		t.Error("Authentication.MFARequired: expected true")
	}
	if config.Security.Authentication.MaxLoginAttempts != 5 {
		t.Errorf("Authentication.MaxLoginAttempts: expected 5, got %d", config.Security.Authentication.MaxLoginAttempts)
	}

	// Test HTTP security defaults
	if !config.Security.HTTPSecurity.CSRFEnabled {
		t.Error("HTTPSecurity.CSRFEnabled: expected true")
	}
	if config.Security.HTTPSecurity.Headers["X-Frame-Options"] != "DENY" {
		t.Error("HTTPSecurity.Headers X-Frame-Options should be DENY")
	}
}

func TestSetDatabaseDefaults(t *testing.T) {
	// Test with DB_HOST environment variable
	os.Setenv("DB_HOST", "custom-db-host")
	defer os.Unsetenv("DB_HOST")

	config := &Config{}
	setDatabaseDefaults(config)

	if config.Database.Host != "custom-db-host" {
		t.Errorf("Database.Host: expected 'custom-db-host', got %s", config.Database.Host)
	}
	if config.Database.Port != 5432 {
		t.Errorf("Database.Port: expected 5432, got %d", config.Database.Port)
	}
	if config.Database.Database != "privycs_api_gateway" {
		t.Errorf("Database.Database: expected 'privycs_api_gateway', got %s", config.Database.Database)
	}
}

func TestSetDatabaseDefaultsWithoutEnv(t *testing.T) {
	// Ensure no DB_HOST is set
	os.Unsetenv("DB_HOST")

	config := &Config{}
	setDatabaseDefaults(config)

	// Should use hostname or fallback
	if config.Database.Host == "" {
		t.Error("Database.Host should not be empty")
	}
}

func TestSetCacheDefaults(t *testing.T) {
	// Test with REDIS_HOST environment variable
	os.Setenv("REDIS_HOST", "custom-redis-host")
	defer os.Unsetenv("REDIS_HOST")

	config := &Config{}
	setCacheDefaults(config)

	if config.Cache.Host != "custom-redis-host" {
		t.Errorf("Cache.Host: expected 'custom-redis-host', got %s", config.Cache.Host)
	}
	if config.Cache.Port != 6379 {
		t.Errorf("Cache.Port: expected 6379, got %d", config.Cache.Port)
	}
	if config.Cache.Type != "memory" {
		t.Errorf("Cache.Type: expected 'memory', got %s", config.Cache.Type)
	}
}

func TestLoadEnvironmentConfig(t *testing.T) {
	os.Setenv("PRIVYCS_ENV", "staging")
	defer os.Unsetenv("PRIVYCS_ENV")

	config := &Config{}
	setDefaults(config)
	loadEnvironmentConfig(config)

	if config.Environment != "staging" {
		t.Errorf("Environment: expected 'staging', got %s", config.Environment)
	}
}

func TestLoadServerEnvironment(t *testing.T) {
	os.Setenv("PRIVYCS_LISTEN_ADDRESS", "127.0.0.1:9000")
	os.Setenv("PRIVYCS_PORT", "9000")
	os.Setenv("PRIVYCS_TLS_ENABLED", "true")
	defer func() {
		os.Unsetenv("PRIVYCS_LISTEN_ADDRESS")
		os.Unsetenv("PRIVYCS_PORT")
		os.Unsetenv("PRIVYCS_TLS_ENABLED")
	}()

	server := &ServerConfig{}
	setServerDefaults(&Config{Server: *server})
	loadServerEnvironment(server)

	if server.ListenAddress != "127.0.0.1:9000" {
		t.Errorf("ListenAddress: expected '127.0.0.1:9000', got %s", server.ListenAddress)
	}
	if server.Port != 9000 {
		t.Errorf("Port: expected 9000, got %d", server.Port)
	}
	if !server.TLSEnabled {
		t.Error("TLSEnabled: expected true")
	}
}

func TestLoadSecurityEnvironment(t *testing.T) {
	os.Setenv("PRIVYCS_JWT_SECRET", "env-jwt-secret")
	os.Setenv("PRIVYCS_MFA_REQUIRED", "false")
	defer func() {
		os.Unsetenv("PRIVYCS_JWT_SECRET")
		os.Unsetenv("PRIVYCS_MFA_REQUIRED")
	}()

	security := &SecurityConfig{}
	setSecurityDefaults(&Config{Security: *security})
	loadSecurityEnvironment(security)

	if security.JWT.Secret != "env-jwt-secret" {
		t.Errorf("JWT.Secret: expected 'env-jwt-secret', got %s", security.JWT.Secret)
	}
	if security.Authentication.MFARequired {
		t.Error("Authentication.MFARequired: expected false")
	}
}

func TestLoadDatabaseEnvironment(t *testing.T) {
	os.Setenv("PRIVYCS_DB_HOST", "env-db-host")
	os.Setenv("PRIVYCS_DB_PORT", "3306")
	os.Setenv("PRIVYCS_DB_NAME", "env-db-name")
	defer func() {
		os.Unsetenv("PRIVYCS_DB_HOST")
		os.Unsetenv("PRIVYCS_DB_PORT")
		os.Unsetenv("PRIVYCS_DB_NAME")
	}()

	db := &DatabaseConfig{}
	setDatabaseDefaults(&Config{Database: *db})
	loadDatabaseEnvironment(db)

	if db.Host != "env-db-host" {
		t.Errorf("Host: expected 'env-db-host', got %s", db.Host)
	}
	if db.Port != 3306 {
		t.Errorf("Port: expected 3306, got %d", db.Port)
	}
	if db.Database != "env-db-name" {
		t.Errorf("Database: expected 'env-db-name', got %s", db.Database)
	}
}

func TestLoadCacheEnvironment(t *testing.T) {
	os.Setenv("PRIVYCS_CACHE_HOST", "env-cache-host")
	os.Setenv("PRIVYCS_CACHE_PORT", "6380")
	defer func() {
		os.Unsetenv("PRIVYCS_CACHE_HOST")
		os.Unsetenv("PRIVYCS_CACHE_PORT")
	}()

	cache := &CacheConfig{}
	setCacheDefaults(&Config{Cache: *cache})
	loadCacheEnvironment(cache)

	if cache.Host != "env-cache-host" {
		t.Errorf("Host: expected 'env-cache-host', got %s", cache.Host)
	}
	if cache.Port != 6380 {
		t.Errorf("Port: expected 6380, got %d", cache.Port)
	}
}

func TestLoadLoggingEnvironment(t *testing.T) {
	os.Setenv("PRIVYCS_LOG_LEVEL", "debug")
	defer os.Unsetenv("PRIVYCS_LOG_LEVEL")

	logging := &LoggingConfig{}
	setLoggingDefaults(&Config{Logging: *logging})
	loadLoggingEnvironment(logging)

	if logging.Level != "debug" {
		t.Errorf("Level: expected 'debug', got %s", logging.Level)
	}
}

func TestLoadMonitoringEnvironment(t *testing.T) {
	os.Setenv("PRIVYCS_TRACING_ENDPOINT", "http://jaeger:14268/api/traces")
	defer os.Unsetenv("PRIVYCS_TRACING_ENDPOINT")

	monitoring := &MonitoringConfig{}
	setMonitoringDefaults(&Config{Monitoring: *monitoring})
	loadMonitoringEnvironment(monitoring)

	if monitoring.TracingEndpoint != "http://jaeger:14268/api/traces" {
		t.Errorf("TracingEndpoint: expected 'http://jaeger:14268/api/traces', got %s", monitoring.TracingEndpoint)
	}
}
