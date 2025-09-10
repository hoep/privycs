package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// validate validates the configuration with enterprise security requirements
func validate(config *Config) error {
	if err := validateEnvironment(config.Environment); err != nil {
		return err
	}
	if err := validateServerConfig(&config.Server); err != nil {
		return err
	}
	if err := validateSecurityConfig(&config.Security, config.Environment); err != nil {
		return err
	}
	if err := validateRateLimitConfig(&config.RateLimit); err != nil {
		return err
	}
	if err := validateDatabaseConfig(&config.Database); err != nil {
		return err
	}
	if err := validateCacheConfig(&config.Cache); err != nil {
		return err
	}
	return validateLoggingConfig(&config.Logging)
}

// validateEnvironment validates the environment setting
func validateEnvironment(env string) error {
	validEnvs := []string{"development", "testing", "staging", "production"}
	if !contains(validEnvs, env) {
		return fmt.Errorf("invalid environment: %s (must be one of %v)", env, validEnvs)
	}
	return nil
}

// validateServerConfig validates server configuration
func validateServerConfig(server *ServerConfig) error {
	if server.Port < 1 || server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d (must be between 1 and 65535)", server.Port)
	}

	if server.TLSEnabled {
		if server.CertFile == "" {
			return fmt.Errorf("TLS enabled but cert file not specified")
		}
		if server.KeyFile == "" {
			return fmt.Errorf("TLS enabled but key file not specified")
		}
		if !fileExists(server.CertFile) {
			return fmt.Errorf("TLS cert file not found: %s", server.CertFile)
		}
		if !fileExists(server.KeyFile) {
			return fmt.Errorf("TLS key file not found: %s", server.KeyFile)
		}
	}
	return nil
}

// validateSecurityConfig validates security configuration
func validateSecurityConfig(security *SecurityConfig, environment string) error {
	if security.JWT.Secret == "" && security.JWT.KeyPath == "" {
		return fmt.Errorf("JWT secret or key path must be configured")
	}

	if security.JWT.KeyPath != "" && !fileExists(security.JWT.KeyPath) {
		return fmt.Errorf("JWT key file not found: %s", security.JWT.KeyPath)
	}

	if security.JWT.TokenExpiry < time.Minute {
		return fmt.Errorf("token expiry too short: %v (minimum 1 minute)", security.JWT.TokenExpiry)
	}

	if security.JWT.TokenExpiry > 24*time.Hour {
		return fmt.Errorf("token expiry too long: %v (maximum 24 hours)", security.JWT.TokenExpiry)
	}

	return validateProductionSecurity(security, environment)
}

// validateProductionSecurity validates production-specific security requirements
func validateProductionSecurity(security *SecurityConfig, environment string) error {
	if environment != "production" {
		return nil
	}

	if security.JWT.TokenExpiry > time.Hour {
		return fmt.Errorf("token expiry too long for production: %v (maximum 1 hour)", security.JWT.TokenExpiry)
	}
	if security.HTTPSecurity.CSRFSecret == "" {
		return fmt.Errorf("CSRF secret must be configured in production")
	}
	return nil
}

// validateRateLimitConfig validates rate limiting configuration
func validateRateLimitConfig(rateLimit *RateLimitConfig) error {
	if !rateLimit.Enabled {
		return nil
	}

	if rateLimit.GlobalLimit <= 0 {
		return fmt.Errorf("invalid global rate limit: %d (must be positive)", rateLimit.GlobalLimit)
	}
	if rateLimit.PerUserLimit <= 0 {
		return fmt.Errorf("invalid per-user rate limit: %d (must be positive)", rateLimit.PerUserLimit)
	}
	if rateLimit.PerIPLimit <= 0 {
		return fmt.Errorf("invalid per-IP rate limit: %d (must be positive)", rateLimit.PerIPLimit)
	}

	validStrategies := []string{"fixed_window", "sliding_window", "token_bucket", "leaky_bucket"}
	if !contains(validStrategies, rateLimit.Strategy) {
		return fmt.Errorf("invalid rate limit strategy: %s (must be one of %v)", rateLimit.Strategy, validStrategies)
	}
	return nil
}

// validateDatabaseConfig validates database configuration
func validateDatabaseConfig(db *DatabaseConfig) error {
	if db.Host == "" {
		return fmt.Errorf("database host not configured")
	}
	if db.Database == "" {
		return fmt.Errorf("database name not configured")
	}
	if db.Username == "" {
		return fmt.Errorf("database username not configured")
	}
	if db.MaxConnections <= 0 {
		return fmt.Errorf("invalid max connections: %d (must be positive)", db.MaxConnections)
	}
	return validateEncryptionKeyPath(db.EncryptionKeyPath)
}

// validateEncryptionKeyPath validates database encryption key path
func validateEncryptionKeyPath(keyPath string) error {
	if keyPath == "" {
		return nil
	}
	keyDir := filepath.Dir(keyPath)
	if err := os.MkdirAll(keyDir, 0700); err != nil {
		return fmt.Errorf("failed to create encryption key directory: %w", err)
	}
	return nil
}

// validateCacheConfig validates cache configuration
func validateCacheConfig(cache *CacheConfig) error {
	if !cache.Enabled || cache.Type != "redis" {
		return nil
	}
	if cache.Host == "" {
		return fmt.Errorf("redis host not configured")
	}
	if cache.Port <= 0 || cache.Port > 65535 {
		return fmt.Errorf("invalid redis port: %d", cache.Port)
	}
	return nil
}

// validateLoggingConfig validates logging configuration
func validateLoggingConfig(logging *LoggingConfig) error {
	validLogLevels := []string{"debug", "info", "warn", "error", "fatal"}
	if !contains(validLogLevels, logging.Level) {
		return fmt.Errorf("invalid log level: %s (must be one of %v)", logging.Level, validLogLevels)
	}

	validLogFormats := []string{"json", "text"}
	if !contains(validLogFormats, logging.Format) {
		return fmt.Errorf("invalid log format: %s (must be one of %v)", logging.Format, validLogFormats)
	}
	return nil
}

// Helper functions
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
