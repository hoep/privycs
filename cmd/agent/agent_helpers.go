package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/timeseries"
	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
	"github.com/hoep/privycs/pkg/logger"
)

// createMetricsService creates and initializes the metrics service
func createMetricsService(vpnManager *vpn.AgentVPNManager, serverID string, port int) *vpn.MetricsWebSocketService {
	service, err := vpn.NewMetricsWebSocketService(vpnManager, "", serverID, port)
	if err != nil {
		logger.Error("Failed to create metrics service: %v", err)
		os.Exit(1)
	}
	return service
}

// initMetricsCollector initializes the metrics collector
func initMetricsCollector(dbConnString, serverID string) *timeseries.MetricsCollector {
	interval := getMetricsCollectionInterval()
	collector, err := timeseries.NewMetricsCollector(dbConnString, serverID, interval)
	if err != nil {
		logger.Warning("Failed to initialize metrics collector: %v", err)
		logger.Info("Time-series metrics will not be stored in database")
		return nil
	}
	logger.Info("Time-series metrics collector initialized successfully")
	return collector
}

// getAgentConfiguration loads configuration from environment variables
func getAgentConfiguration() (string, string, int) {
	serverID := os.Getenv("PRIVYCS_SERVER_ID")
	if serverID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			serverID = fmt.Sprintf("agent-%d", time.Now().Unix())
		} else {
			serverID = fmt.Sprintf("agent-%s", hostname)
		}
	}

	location := os.Getenv("PRIVYCS_LOCATION")
	if location == "" {
		if hostname, err := os.Hostname(); err == nil {
			location = hostname
		} else {
			location = fmt.Sprintf("host-%d", time.Now().Unix())
		}
	}

	apiPort := 8080
	if port := os.Getenv("PRIVYCS_API_PORT"); port != "" {
		if parsedPort, err := strconv.Atoi(port); err == nil {
			apiPort = parsedPort
		}
	}

	return serverID, location, apiPort
}

// initializeLogging initializes the logging system with config-based log level
func initializeLogging() {
	logLevel := logger.INFO // Default to INFO level

	// Try to read log level from config file
	if configData, err := os.ReadFile("config/privycs.json"); err == nil { // #nosec G304 -- static configuration path
		var config map[string]interface{}
		if err := json.Unmarshal(configData, &config); err == nil {
			if loggingConfig, ok := config["logging"].(map[string]interface{}); ok {
				if level, ok := loggingConfig["level"].(string); ok {
					logLevel = logger.ParseLogLevel(level)
				}
			}
		}
	}

	// Override with environment variable if set
	if envLevel := os.Getenv("PRIVYCS_LOG_LEVEL"); envLevel != "" {
		logLevel = logger.ParseLogLevel(envLevel)
	}

	// Initialize global logger
	logger.InitGlobalLogger("agent", logLevel)
	logger.InitGlobalEventLogger("agent", logLevel)
	logger.InitGlobalConfigManager()
}
