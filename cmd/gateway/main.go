package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"net/http"

	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// detectEnvironment determines if we're running in production or development
func detectEnvironment(jsonConfig map[string]interface{}) string {
	// Check if environment is explicitly set
	if env, ok := jsonConfig["environment"].(string); ok && env != "auto-detect" {
		return env
	}

	// Auto-detect based on file existence and hostname
	if _, err := os.Stat("/etc/nginx/sites-available/privycs.com"); err == nil {
		return "production"
	}

	// Check hostname
	hostname, _ := os.Hostname()
	if hostname == "privycs-dev" {
		return "production"
	}

	return "development"
}

// LoadConfig loads gateway configuration with environment detection
func LoadConfig() (*GatewayConfig, error) {
	// First try to load from config file
	configData, err := os.ReadFile("config/privycs.json")
	if err == nil {
		var jsonConfig map[string]interface{}
		if err := json.Unmarshal(configData, &jsonConfig); err == nil {
			// Detect environment
			environment := detectEnvironment(jsonConfig)
			_ = environment // Mark as intentionally unused for now

			// Parse gateway section
			if gwConfig, ok := jsonConfig["gateway"].(map[string]interface{}); ok {
				config := &GatewayConfig{
					Host:               "0.0.0.0", // Bind to all interfaces
					Port:               8090,      // Default to development port
					TLSEnabled:         false,     // Default to TLS disabled for development
					HeartbeatInterval:  60 * time.Second,
					MetricsWriteBuffer: 1,
					LogLevel:           "info", // Default log level
					EnableDebug:        true,   // Default debug enabled for development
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

				// Database configuration
				if dbConfig, ok := jsonConfig["database"].(map[string]interface{}); ok {
					host, _ := dbConfig["host"].(string)
					port, _ := dbConfig["port"].(float64)
					name, _ := dbConfig["name"].(string)
					user, _ := dbConfig["username"].(string)
					pass, _ := dbConfig["password"].(string)
					sslMode, _ := dbConfig["ssl_mode"].(string)

					// URL-encode the password to handle special characters like @, [, ], etc.
					escapedPass := url.QueryEscape(pass)
					config.DatabaseURL = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
						user, escapedPass, host, int(port), name, sslMode)
				}

				// Latency monitor configuration
				if latencyConfig, ok := jsonConfig["latency_monitor"].(map[string]interface{}); ok {
					if providers, ok := latencyConfig["providers"].(map[string]interface{}); ok {
						config.LatencyProviders = make(map[string]string)
						for key, value := range providers {
							if host, ok := value.(string); ok {
								config.LatencyProviders[key] = host
							}
						}
					}
				}

				// Logging configuration
				if loggingConfig, ok := jsonConfig["logging"].(map[string]interface{}); ok {
					if level, ok := loggingConfig["level"].(string); ok {
						config.LogLevel = level
					}
					if enableDebug, ok := loggingConfig["enable_debug"].(bool); ok {
						config.EnableDebug = enableDebug
					}
				}

				// Security configuration - read JWT secret from config
				if securityConfig, ok := jsonConfig["security"].(map[string]interface{}); ok {
					if jwtSecret, ok := securityConfig["jwt_secret"].(string); ok {
						config.JWTSecret = jwtSecret
					}
				}

				return config, nil
			}
		}
	}

	// Fallback to environment variables
	config := &GatewayConfig{
		Host:               "0.0.0.0",
		Port:               443,
		CertFile:           "./ssl/privycs.crt",
		KeyFile:            "./ssl/privycs.key",
		CAFile:             "./ssl/ca/privycs-root-ca.crt",
		DatabaseURL:        "postgres://privycs:privycs_dev_pass@localhost:5432/privycs?sslmode=disable",
		TLSEnabled:         true,
		EnableMTLS:         true,
		HeartbeatInterval:  60 * time.Second,
		MetricsWriteBuffer: 1,
		LogLevel:           "info",
		EnableDebug:        os.Getenv("DEBUG") == "true",
	}

	if port := os.Getenv("GATEWAY_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			config.Port = p
		}
	}

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		config.DatabaseURL = dbURL
	}

	return config, nil
}

func main() {
	// Print version information
	version.PrintVersion("Gateway")
	fmt.Println()

	// Load configuration first to get log level
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logging system with config-based log level
	logLevel := logger.ParseLogLevel(config.LogLevel)
	// Override with environment variable if set
	if envLevel := os.Getenv("PRIVYCS_LOG_LEVEL"); envLevel != "" {
		logLevel = logger.ParseLogLevel(envLevel)
	}

	logger.InitGlobalLogger("gateway", logLevel)
	logger.InitGlobalEventLogger("gateway", logLevel)
	logger.InitGlobalConfigManager()

	// Log gateway startup with version
	hostname, _ := os.Hostname()
	logger.LogGatewayStartup("privycs-gateway", version.GetShortVersion(), config.Port)
	logger.Info("Gateway v%s starting on hostname %s, port %d", version.GetShortVersion(), hostname, config.Port)

	// Create gateway
	gateway, err := NewGateway(config)
	if err != nil {
		logger.Error("Failed to create gateway: %v", err)
		log.Fatalf("Failed to create gateway: %v", err)
	}

	// Setup signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start gateway in goroutine
	go func() {
		if err := gateway.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Gateway failed: %v", err)
		}
	}()

	// Start storage snapshot worker (every 1 hour)
	snapshotWorker := NewStorageSnapshotWorker(gateway, 1*time.Hour)
	go snapshotWorker.Start()

	// Start aggregation worker (controlled via /settings/data-retention)
	aggregationWorker := NewAggregationWorker(gateway)
	go aggregationWorker.Start()

	// Start cleanup worker (controlled via /settings/data-retention)
	cleanupWorker := NewCleanupWorker(gateway)
	go cleanupWorker.Start()

	// Wait for shutdown signal
	<-sigChan

	// Stop workers
	snapshotWorker.Stop()
	aggregationWorker.Stop()
	cleanupWorker.Stop()

	// Log shutdown start
	startTime := time.Now()
	logger.Info("Received shutdown signal, starting graceful shutdown")

	// Log gateway stopped event
	gateway.LogGatewayStopped()

	// Graceful shutdown
	if err := gateway.Stop(); err != nil {
		logger.Error("Error during shutdown: %v", err)
		log.Printf("Error during shutdown: %v", err)
	} else {
		uptime := time.Since(startTime)
		logger.LogGatewayShutdown("privycs-gateway", "user_signal", uptime)
		logger.Info("Gateway shutdown completed successfully")
	}
}
