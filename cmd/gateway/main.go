package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"net/http"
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
					MetricsWriteBuffer: 10,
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

					config.DatabaseURL = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
						user, pass, host, int(port), name, sslMode)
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
		MetricsWriteBuffer: 10,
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
	// Load configuration
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create gateway
	gateway, err := NewGateway(config)
	if err != nil {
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

	// Wait for shutdown signal
	<-sigChan

	// Graceful shutdown
	if err := gateway.Stop(); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}
}
