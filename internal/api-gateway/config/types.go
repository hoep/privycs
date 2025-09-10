package config

import (
	"time"
)

// Config represents the complete API Gateway configuration with enterprise security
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

// SecurityConfig represents security configuration with enterprise standards
type SecurityConfig struct {
	JWT            JWTConfig            `yaml:"jwt"`
	PasswordPolicy PasswordPolicyConfig `yaml:"password_policy"`
	Authentication AuthenticationConfig `yaml:"authentication"`
	HTTPSecurity   HTTPSecurityConfig   `yaml:"http_security"`
}

// JWTConfig represents JWT token configuration
type JWTConfig struct {
	Secret             string        `yaml:"secret" env:"PRIVYCS_JWT_SECRET"`
	KeyPath            string        `yaml:"key_path" env:"PRIVYCS_JWT_KEY_PATH"`
	TokenExpiry        time.Duration `yaml:"token_expiry"`
	RefreshTokenExpiry time.Duration `yaml:"refresh_token_expiry"`
	SessionTimeout     time.Duration `yaml:"session_timeout"`
}

// PasswordPolicyConfig represents password policy configuration
type PasswordPolicyConfig struct {
	MinLength     int  `yaml:"min_length"`
	RequireUpper  bool `yaml:"require_upper"`
	RequireLower  bool `yaml:"require_lower"`
	RequireDigit  bool `yaml:"require_digit"`
	RequireSymbol bool `yaml:"require_symbol"`
}

// AuthenticationConfig represents authentication configuration
type AuthenticationConfig struct {
	MFARequired      bool          `yaml:"mfa_required" env:"PRIVYCS_MFA_REQUIRED"`
	MaxLoginAttempts int           `yaml:"max_login_attempts"`
	LockoutDuration  time.Duration `yaml:"lockout_duration"`
	MaxTokensPerUser int           `yaml:"max_tokens_per_user"`
}

// HTTPSecurityConfig represents HTTP security configuration
type HTTPSecurityConfig struct {
	Headers        map[string]string `yaml:"headers"`
	TrustedProxies []string          `yaml:"trusted_proxies"`
	CSRFEnabled    bool              `yaml:"csrf_enabled"`
	CSRFSecret     string            `yaml:"csrf_secret" env:"PRIVYCS_CSRF_SECRET"`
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
