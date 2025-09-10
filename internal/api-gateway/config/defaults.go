package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// setDefaults sets default configuration values with enterprise security
func setDefaults(config *Config) {
	config.Environment = "development"

	setServerDefaults(config)
	setSecurityDefaults(config)
	setRateLimitDefaults(config)
	setDatabaseDefaults(config)
	setCacheDefaults(config)
	setMonitoringDefaults(config)
	setLoggingDefaults(config)
	setServicesDefaults(config)
}

// setServerDefaults configures server-specific defaults
func setServerDefaults(config *Config) {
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
}

// setSecurityDefaults configures security-specific defaults
func setSecurityDefaults(config *Config) {
	config.Security = SecurityConfig{
		JWT: JWTConfig{
			TokenExpiry:        15 * time.Minute,
			RefreshTokenExpiry: 24 * time.Hour,
			SessionTimeout:     30 * time.Minute,
		},
		PasswordPolicy: PasswordPolicyConfig{
			MinLength:     12,
			RequireUpper:  true,
			RequireLower:  true,
			RequireDigit:  true,
			RequireSymbol: true,
		},
		Authentication: AuthenticationConfig{
			MFARequired:      true,
			MaxLoginAttempts: 5,
			LockoutDuration:  15 * time.Minute,
			MaxTokensPerUser: 10,
		},
		HTTPSecurity: HTTPSecurityConfig{
			Headers: map[string]string{
				"X-Frame-Options":           "DENY",
				"X-Content-Type-Options":    "nosniff",
				"X-XSS-Protection":          "1; mode=block",
				"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
				"Content-Security-Policy":   "default-src 'self'",
				"Referrer-Policy":           "strict-origin-when-cross-origin",
			},
			CSRFEnabled: true,
		},
	}
}

// setRateLimitDefaults configures rate limiting defaults
func setRateLimitDefaults(config *Config) {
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
}

// setDatabaseDefaults configures database-specific defaults with dynamic host resolution
func setDatabaseDefaults(config *Config) {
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
}

// setCacheDefaults configures cache-specific defaults with dynamic host resolution
func setCacheDefaults(config *Config) {
	cacheHost := os.Getenv("REDIS_HOST")
	if cacheHost == "" {
		dbHost := os.Getenv("DB_HOST")
		if dbHost == "" {
			if hostname, err := os.Hostname(); err == nil {
				cacheHost = hostname
			} else {
				cacheHost = "privycs-dev"
			}
		} else {
			cacheHost = dbHost // Reuse database host for cache
		}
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
}

// setMonitoringDefaults configures monitoring-specific defaults
func setMonitoringDefaults(config *Config) {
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
}

// setLoggingDefaults configures logging-specific defaults
func setLoggingDefaults(config *Config) {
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
}

// setServicesDefaults configures service endpoint defaults
func setServicesDefaults(config *Config) {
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
		security.JWT.Secret = secret
	}
	if keyPath := os.Getenv("PRIVYCS_JWT_KEY_PATH"); keyPath != "" {
		security.JWT.KeyPath = keyPath
	}
	if mfa := os.Getenv("PRIVYCS_MFA_REQUIRED"); mfa != "" {
		security.Authentication.MFARequired = strings.ToLower(mfa) == "true"
	}
	if csrf := os.Getenv("PRIVYCS_CSRF_SECRET"); csrf != "" {
		security.HTTPSecurity.CSRFSecret = csrf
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
