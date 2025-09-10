package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the complete API Gateway configuration with ULTRATHINK security
type Config struct {
	Environment string           `yaml:"environment" env:"PRIVYCS_ENV"`
	Server      ServerConfig     `yaml:"server"`
	Security    SecurityConfig   `yaml:"security"`
	RateLimit   RateLimitConfig  `yaml:"rate_limit"`
	Database    DatabaseConfig   `yaml:"database"`
	Cache       CacheConfig      `yaml:"cache"`
	Monitoring  MonitoringConfig `yaml:"monitoring"`
	Logging     LoggingConfig    `yaml:"logging"`
	Services    ServicesConfig   `yaml:"services"`
}

// ServerConfig represents HTTP server configuration
type ServerConfig struct {
	ListenAddress     string        `yaml:"listen_address" env:"PRIVYCS_LISTEN_ADDRESS"`
	Port              int           `yaml:"port" env:"PRIVYCS_PORT"`
	TLSEnabled        bool          `yaml:"tls_enabled" env:"PRIVYCS_TLS_ENABLED"`
	CertFile          string        `yaml:"cert_file" env:"PRIVYCS_CERT_FILE"`
	KeyFile           string        `yaml:"key_file" env:"PRIVYCS_KEY_FILE"`
	ReadTimeout       time.Duration `yaml:"read_timeout"`
	WriteTimeout      time.Duration `yaml:"write_timeout"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout"`
	MaxHeaderBytes    int           `yaml:"max_header_bytes"`
	EnableCompression bool          `yaml:"enable_compression"`
	CORSEnabled       bool          `yaml:"cors_enabled"`
	CORSOrigins       []string      `yaml:"cors_origins"`
}

// SecurityConfig represents security configuration with ULTRATHINK standards
type SecurityConfig struct {
	JWTSecret             string            `yaml:"jwt_secret" env:"PRIVYCS_JWT_SECRET"`
	JWTKeyPath            string            `yaml:"jwt_key_path" env:"PRIVYCS_JWT_KEY_PATH"`
	TokenExpiry           time.Duration     `yaml:"token_expiry"`
	RefreshTokenExpiry    time.Duration     `yaml:"refresh_token_expiry"`
	SessionTimeout        time.Duration     `yaml:"session_timeout"`
	MFARequired           bool              `yaml:"mfa_required" env:"PRIVYCS_MFA_REQUIRED"`
	PasswordMinLength     int               `yaml:"password_min_length"`
	PasswordRequireUpper  bool              `yaml:"password_require_upper"`
	PasswordRequireLower  bool              `yaml:"password_require_lower"`
	PasswordRequireDigit  bool              `yaml:"password_require_digit"`
	PasswordRequireSymbol bool              `yaml:"password_require_symbol"`
	MaxLoginAttempts      int               `yaml:"max_login_attempts"`
	LockoutDuration       time.Duration     `yaml:"lockout_duration"`
	Headers               map[string]string `yaml:"headers"`
	TrustedProxies        []string          `yaml:"trusted_proxies"`
	CSRFEnabled           bool              `yaml:"csrf_enabled"`
	CSRFSecret            string            `yaml:"csrf_secret" env:"PRIVYCS_CSRF_SECRET"`
	MaxTokensPerUser      int               `yaml:"max_tokens_per_user"`
}

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	Enabled         bool          `yaml:"enabled"`
	GlobalLimit     int64         `yaml:"global_limit"`
	GlobalWindow    time.Duration `yaml:"global_window"`
	PerUserLimit    int64         `yaml:"per_user_limit"`
	PerUserWindow   time.Duration `yaml:"per_user_window"`
	PerIPLimit      int64         `yaml:"per_ip_limit"`
	PerIPWindow     time.Duration `yaml:"per_ip_window"`
	Strategy        string        `yaml:"strategy"` // fixed_window, sliding_window, token_bucket, leaky_bucket
	BurstSize       int64         `yaml:"burst_size"`
	CleanupInterval time.Duration `yaml:"cleanup_interval"`
	BlockDuration   time.Duration `yaml:"block_duration"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Host              string        `yaml:"host" env:"PRIVYCS_DB_HOST"`
	Port              int           `yaml:"port" env:"PRIVYCS_DB_PORT"`
	Database          string        `yaml:"database" env:"PRIVYCS_DB_NAME"`
	Username          string        `yaml:"username" env:"PRIVYCS_DB_USER"`
	Password          string        `yaml:"password" env:"PRIVYCS_DB_PASSWORD"`
	SSLMode           string        `yaml:"ssl_mode" env:"PRIVYCS_DB_SSLMODE"`
	MaxConnections    int           `yaml:"max_connections"`
	MaxIdleConns      int           `yaml:"max_idle_conns"`
	ConnMaxLifetime   time.Duration `yaml:"conn_max_lifetime"`
	ConnMaxIdleTime   time.Duration `yaml:"conn_max_idle_time"`
	Timeout           time.Duration `yaml:"timeout"`
	MigrationsPath    string        `yaml:"migrations_path"`
	EncryptionKeyPath string        `yaml:"encryption_key_path" env:"PRIVYCS_DB_ENCRYPTION_KEY_PATH"`
}

// CacheConfig represents caching configuration
type CacheConfig struct {
	Enabled         bool          `yaml:"enabled"`
	Type            string        `yaml:"type"` // memory, redis
	Host            string        `yaml:"host" env:"PRIVYCS_CACHE_HOST"`
	Port            int           `yaml:"port" env:"PRIVYCS_CACHE_PORT"`
	Password        string        `yaml:"password" env:"PRIVYCS_CACHE_PASSWORD"`
	Database        int           `yaml:"database"`
	PoolSize        int           `yaml:"pool_size"`
	DefaultExpiry   time.Duration `yaml:"default_expiry"`
	CleanupInterval time.Duration `yaml:"cleanup_interval"`
	MaxEntries      int           `yaml:"max_entries"`
	EvictionPolicy  string        `yaml:"eviction_policy"` // lru, lfu, random
}

// MonitoringConfig represents monitoring configuration
type MonitoringConfig struct {
	Enabled         bool    `yaml:"enabled"`
	PrometheusPath  string  `yaml:"prometheus_path"`
	MetricsPort     int     `yaml:"metrics_port"`
	HealthPath      string  `yaml:"health_path"`
	ReadinessPath   string  `yaml:"readiness_path"`
	LivenessPath    string  `yaml:"liveness_path"`
	TracingEnabled  bool    `yaml:"tracing_enabled"`
	TracingEndpoint string  `yaml:"tracing_endpoint" env:"PRIVYCS_TRACING_ENDPOINT"`
	TracingRatio    float64 `yaml:"tracing_ratio"`
	ProfilerEnabled bool    `yaml:"profiler_enabled"`
	ProfilerPath    string  `yaml:"profiler_path"`
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level            string `yaml:"level" env:"PRIVYCS_LOG_LEVEL"`
	Format           string `yaml:"format"` // json, text
	Output           string `yaml:"output"` // stdout, stderr, file
	File             string `yaml:"file"`
	MaxSize          int    `yaml:"max_size"`
	MaxBackups       int    `yaml:"max_backups"`
	MaxAge           int    `yaml:"max_age"`
	Compress         bool   `yaml:"compress"`
	EnableCaller     bool   `yaml:"enable_caller"`
	EnableStacktrace bool   `yaml:"enable_stacktrace"`
	SamplingEnabled  bool   `yaml:"sampling_enabled"`
	SamplingRate     int    `yaml:"sampling_rate"`
}

// ServicesConfig represents backend services configuration
type ServicesConfig struct {
	UserService         ServiceEndpoint `yaml:"user_service"`
	VPNService          ServiceEndpoint `yaml:"vpn_service"`
	SecurityService     ServiceEndpoint `yaml:"security_service"`
	MonitoringService   ServiceEndpoint `yaml:"monitoring_service"`
	AnalyticsService    ServiceEndpoint `yaml:"analytics_service"`
	NotificationService ServiceEndpoint `yaml:"notification_service"`
	WorkerService       ServiceEndpoint `yaml:"worker_service"`
}

// ServiceEndpoint represents a backend service endpoint
type ServiceEndpoint struct {
	URL             string               `yaml:"url" env:"PRIVYCS_{SERVICE}_URL"`
	Timeout         time.Duration        `yaml:"timeout"`
	MaxRetries      int                  `yaml:"max_retries"`
	RetryDelay      time.Duration        `yaml:"retry_delay"`
	CircuitBreaker  CircuitBreakerConfig `yaml:"circuit_breaker"`
	HealthCheckPath string               `yaml:"health_check_path"`
	TLSEnabled      bool                 `yaml:"tls_enabled"`
	TLSSkipVerify   bool                 `yaml:"tls_skip_verify"`
}

// CircuitBreakerConfig represents circuit breaker configuration
type CircuitBreakerConfig struct {
	Enabled          bool                                                                `yaml:"enabled"`
	MaxRequests      uint32                                                              `yaml:"max_requests"`
	Interval         time.Duration                                                       `yaml:"interval"`
	Timeout          time.Duration                                                       `yaml:"timeout"`
	ReadyToTrip      func(counts CircuitBreakerCounts) bool                              `yaml:"-"`
	OnStateChange    func(name string, from CircuitBreakerState, to CircuitBreakerState) `yaml:"-"`
	FailureThreshold int                                                                 `yaml:"failure_threshold"`
	RecoveryTimeout  time.Duration                                                       `yaml:"recovery_timeout"`
}

// CircuitBreakerCounts represents circuit breaker statistics
type CircuitBreakerCounts struct {
	Requests             uint32
	TotalSuccesses       uint32
	TotalFailures        uint32
	ConsecutiveSuccesses uint32
	ConsecutiveFailures  uint32
}

// CircuitBreakerState represents circuit breaker states
type CircuitBreakerState int

const (
	StateClosed CircuitBreakerState = iota
	StateHalfOpen
	StateOpen
)

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	config := &Config{}

	// Set default values
	setDefaults(config)

	// Load from YAML file
	configPath := getConfigPath()
	if configPath != "" {
		if err := loadFromFile(config, configPath); err != nil {
			return nil, fmt.Errorf("failed to load config from file: %w", err)
		}
	}

	// Override with environment variables
	if err := loadFromEnvironment(config); err != nil {
		return nil, fmt.Errorf("failed to load config from environment: %w", err)
	}

	// Validate configuration
	if err := validate(config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}

// setDefaults sets default configuration values with ULTRATHINK security
func setDefaults(config *Config) {
	config.Environment = "development"

	// Server defaults
	config.Server = ServerConfig{
		ListenAddress:     "0.0.0.0:8080",
		Port:              8080,
		TLSEnabled:        false,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		ShutdownTimeout:   30 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1MB
		EnableCompression: true,
		CORSEnabled:       false,
		CORSOrigins:       []string{"*"},
	}

	// Security defaults - ULTRATHINK
	config.Security = SecurityConfig{
		TokenExpiry:           15 * time.Minute,
		RefreshTokenExpiry:    24 * time.Hour,
		SessionTimeout:        30 * time.Minute,
		MFARequired:           true,
		PasswordMinLength:     12,
		PasswordRequireUpper:  true,
		PasswordRequireLower:  true,
		PasswordRequireDigit:  true,
		PasswordRequireSymbol: true,
		MaxLoginAttempts:      5,
		LockoutDuration:       15 * time.Minute,
		Headers: map[string]string{
			"X-Frame-Options":           "DENY",
			"X-Content-Type-Options":    "nosniff",
			"X-XSS-Protection":          "1; mode=block",
			"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
			"Content-Security-Policy":   "default-src 'self'",
			"Referrer-Policy":           "strict-origin-when-cross-origin",
		},
		CSRFEnabled:      true,
		MaxTokensPerUser: 10,
	}

	// Rate limiting defaults - ULTRATHINK
	config.RateLimit = RateLimitConfig{
		Enabled:         true,
		GlobalLimit:     10000,
		GlobalWindow:    time.Minute,
		PerUserLimit:    100,
		PerUserWindow:   time.Minute,
		PerIPLimit:      50,
		PerIPWindow:     time.Minute,
		Strategy:        "token_bucket",
		BurstSize:       200,
		CleanupInterval: 5 * time.Minute,
		BlockDuration:   15 * time.Minute,
	}

	// Database defaults - dynamic host resolution
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		if hostname, err := os.Hostname(); err == nil {
			dbHost = hostname
		} else {
			dbHost = "privycs-dev" // Enterprise fallback
		}
	}

	config.Database = DatabaseConfig{
		Host:              dbHost,
		Port:              5432,
		Database:          "privycs_api_gateway",
		Username:          "privycs",
		SSLMode:           "disable",
		MaxConnections:    25,
		MaxIdleConns:      5,
		ConnMaxLifetime:   time.Hour,
		ConnMaxIdleTime:   30 * time.Minute,
		Timeout:           30 * time.Second,
		MigrationsPath:    "./migrations",
		EncryptionKeyPath: "/etc/privycs/keys/field_encryption.key",
	}

	// Cache defaults - dynamic host resolution
	cacheHost := os.Getenv("REDIS_HOST")
	if cacheHost == "" {
		cacheHost = dbHost // Reuse database host for cache
	}

	config.Cache = CacheConfig{
		Enabled:         true,
		Type:            "memory",
		Host:            cacheHost,
		Port:            6379,
		Database:        0,
		PoolSize:        10,
		DefaultExpiry:   10 * time.Minute,
		CleanupInterval: 5 * time.Minute,
		MaxEntries:      10000,
		EvictionPolicy:  "lru",
	}

	// Monitoring defaults
	config.Monitoring = MonitoringConfig{
		Enabled:         true,
		PrometheusPath:  "/metrics",
		MetricsPort:     9090,
		HealthPath:      "/health",
		ReadinessPath:   "/ready",
		LivenessPath:    "/alive",
		TracingEnabled:  false,
		TracingRatio:    0.1,
		ProfilerEnabled: false,
		ProfilerPath:    "/debug/pprof",
	}

	// Logging defaults
	config.Logging = LoggingConfig{
		Level:            "info",
		Format:           "json",
		Output:           "stdout",
		MaxSize:          100, // MB
		MaxBackups:       3,
		MaxAge:           7, // days
		Compress:         true,
		EnableCaller:     true,
		EnableStacktrace: false,
		SamplingEnabled:  false,
		SamplingRate:     100,
	}

	// Service defaults
	defaultService := ServiceEndpoint{
		Timeout:    30 * time.Second,
		MaxRetries: 3,
		RetryDelay: time.Second,
		CircuitBreaker: CircuitBreakerConfig{
			Enabled:          true,
			MaxRequests:      100,
			Interval:         30 * time.Second,
			Timeout:          60 * time.Second,
			FailureThreshold: 5,
			RecoveryTimeout:  30 * time.Second,
		},
		HealthCheckPath: "/health",
		TLSEnabled:      false,
		TLSSkipVerify:   false,
	}

	config.Services = ServicesConfig{
		UserService:         defaultService,
		VPNService:          defaultService,
		SecurityService:     defaultService,
		MonitoringService:   defaultService,
		AnalyticsService:    defaultService,
		NotificationService: defaultService,
		WorkerService:       defaultService,
	}
}

// getConfigPath returns the configuration file path
func getConfigPath() string {
	// Check environment variable first
	if path := os.Getenv("PRIVYCS_CONFIG_PATH"); path != "" {
		return path
	}

	// Check common locations
	locations := []string{
		"./config.yaml",
		"./config.yml",
		"./configs/config.yaml",
		"./configs/config.yml",
		"/etc/privycs/config.yaml",
		"/etc/privycs/config.yml",
	}

	for _, location := range locations {
		if _, err := os.Stat(location); err == nil {
			return location
		}
	}

	return ""
}

// loadFromFile loads configuration from YAML file
func loadFromFile(config *Config, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(config); err != nil {
		return fmt.Errorf("failed to decode YAML: %w", err)
	}

	return nil
}

// loadFromEnvironment loads configuration from environment variables
func loadFromEnvironment(config *Config) error {
	loadEnvironmentConfig(config)
	loadServerEnvironment(&config.Server)
	loadSecurityEnvironment(&config.Security)
	loadDatabaseEnvironment(&config.Database)
	loadCacheEnvironment(&config.Cache)
	loadLoggingEnvironment(&config.Logging)
	loadMonitoringEnvironment(&config.Monitoring)
	return nil
}

// loadEnvironmentConfig loads general environment settings
func loadEnvironmentConfig(config *Config) {
	if env := os.Getenv("PRIVYCS_ENV"); env != "" {
		config.Environment = env
	}
}

// loadServerEnvironment loads server configuration from environment
func loadServerEnvironment(server *ServerConfig) {
	if addr := os.Getenv("PRIVYCS_LISTEN_ADDRESS"); addr != "" {
		server.ListenAddress = addr
	}
	if port := os.Getenv("PRIVYCS_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			server.Port = p
		}
	}
	if tls := os.Getenv("PRIVYCS_TLS_ENABLED"); tls != "" {
		server.TLSEnabled = strings.ToLower(tls) == "true"
	}
	if cert := os.Getenv("PRIVYCS_CERT_FILE"); cert != "" {
		server.CertFile = cert
	}
	if key := os.Getenv("PRIVYCS_KEY_FILE"); key != "" {
		server.KeyFile = key
	}
}

// loadSecurityEnvironment loads security configuration from environment
func loadSecurityEnvironment(security *SecurityConfig) {
	if secret := os.Getenv("PRIVYCS_JWT_SECRET"); secret != "" {
		security.JWTSecret = secret
	}
	if keyPath := os.Getenv("PRIVYCS_JWT_KEY_PATH"); keyPath != "" {
		security.JWTKeyPath = keyPath
	}
	if mfa := os.Getenv("PRIVYCS_MFA_REQUIRED"); mfa != "" {
		security.MFARequired = strings.ToLower(mfa) == "true"
	}
	if csrf := os.Getenv("PRIVYCS_CSRF_SECRET"); csrf != "" {
		security.CSRFSecret = csrf
	}
}

// loadDatabaseEnvironment loads database configuration from environment
func loadDatabaseEnvironment(db *DatabaseConfig) {
	if host := os.Getenv("PRIVYCS_DB_HOST"); host != "" {
		db.Host = host
	}
	if port := os.Getenv("PRIVYCS_DB_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			db.Port = p
		}
	}
	if name := os.Getenv("PRIVYCS_DB_NAME"); name != "" {
		db.Database = name
	}
	if user := os.Getenv("PRIVYCS_DB_USER"); user != "" {
		db.Username = user
	}
	if password := os.Getenv("PRIVYCS_DB_PASSWORD"); password != "" {
		db.Password = password
	}
	if sslmode := os.Getenv("PRIVYCS_DB_SSLMODE"); sslmode != "" {
		db.SSLMode = sslmode
	}
	if encKeyPath := os.Getenv("PRIVYCS_DB_ENCRYPTION_KEY_PATH"); encKeyPath != "" {
		db.EncryptionKeyPath = encKeyPath
	}
}

// loadCacheEnvironment loads cache configuration from environment
func loadCacheEnvironment(cache *CacheConfig) {
	if host := os.Getenv("PRIVYCS_CACHE_HOST"); host != "" {
		cache.Host = host
	}
	if port := os.Getenv("PRIVYCS_CACHE_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cache.Port = p
		}
	}
	if password := os.Getenv("PRIVYCS_CACHE_PASSWORD"); password != "" {
		cache.Password = password
	}
}

// loadLoggingEnvironment loads logging configuration from environment
func loadLoggingEnvironment(logging *LoggingConfig) {
	if level := os.Getenv("PRIVYCS_LOG_LEVEL"); level != "" {
		logging.Level = level
	}
}

// loadMonitoringEnvironment loads monitoring configuration from environment
func loadMonitoringEnvironment(monitoring *MonitoringConfig) {
	if endpoint := os.Getenv("PRIVYCS_TRACING_ENDPOINT"); endpoint != "" {
		monitoring.TracingEndpoint = endpoint
	}
}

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
	if security.JWTSecret == "" && security.JWTKeyPath == "" {
		return fmt.Errorf("JWT secret or key path must be configured")
	}

	if security.JWTKeyPath != "" && !fileExists(security.JWTKeyPath) {
		return fmt.Errorf("JWT key file not found: %s", security.JWTKeyPath)
	}

	if security.TokenExpiry < time.Minute {
		return fmt.Errorf("token expiry too short: %v (minimum 1 minute)", security.TokenExpiry)
	}

	if security.TokenExpiry > 24*time.Hour {
		return fmt.Errorf("token expiry too long: %v (maximum 24 hours)", security.TokenExpiry)
	}

	return validateProductionSecurity(security, environment)
}

// validateProductionSecurity validates production-specific security requirements
func validateProductionSecurity(security *SecurityConfig, environment string) error {
	if environment != "production" {
		return nil
	}

	if security.TokenExpiry > time.Hour {
		return fmt.Errorf("token expiry too long for production: %v (maximum 1 hour)", security.TokenExpiry)
	}
	if security.CSRFSecret == "" {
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

// GetDatabaseURL returns the database connection URL
func (c *Config) GetDatabaseURL() string {
	if c.Database.Password != "" {
		return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
			c.Database.Username, c.Database.Password, c.Database.Host,
			c.Database.Port, c.Database.Database, c.Database.SSLMode)
	}
	return fmt.Sprintf("postgres://%s@%s:%d/%s?sslmode=%s",
		c.Database.Username, c.Database.Host, c.Database.Port,
		c.Database.Database, c.Database.SSLMode)
}

// GetCacheURL returns the cache connection URL
func (c *Config) GetCacheURL() string {
	if c.Cache.Password != "" {
		return fmt.Sprintf("redis://:%s@%s:%d/%d", c.Cache.Password, c.Cache.Host, c.Cache.Port, c.Cache.Database)
	}
	return fmt.Sprintf("redis://%s:%d/%d", c.Cache.Host, c.Cache.Port, c.Cache.Database)
}

// IsProduction returns true if environment is production
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// IsDevelopment returns true if environment is development
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// GetListenAddress returns the complete listen address
func (c *Config) GetListenAddress() string {
	if c.Server.ListenAddress != "" {
		return c.Server.ListenAddress
	}
	return fmt.Sprintf(":%d", c.Server.Port)
}
