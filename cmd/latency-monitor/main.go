package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// ServerConfig holds server configuration
type ServerConfig struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

// MonitoringConfig holds monitoring settings
type MonitoringConfig struct {
	IntervalSeconds int `json:"interval_seconds"`
	PingCount       int `json:"ping_count"`
	PingTimeoutMs   int `json:"ping_timeout_ms"`
}

// Config represents the application configuration
type Config struct {
	Server          ServerConfig      `json:"server"`
	Providers       map[string]string `json:"providers"`
	Monitoring      MonitoringConfig  `json:"monitoring"`
	FrontendOrigins []string          `json:"frontend_origins"`
}

// LatencyData represents latency information for a provider
type LatencyData struct {
	Provider   string    `json:"provider"`
	Host       string    `json:"host"`
	Latency    float64   `json:"latency"` // in milliseconds
	Status     string    `json:"status"`  // "ok", "timeout", "error"
	LastUpdate time.Time `json:"lastUpdate"`
}

// LatencyMonitor manages latency monitoring for multiple providers
type LatencyMonitor struct {
	config *Config
	data   map[string]*LatencyData
	mutex  sync.RWMutex
}

// loadConfig loads configuration from JSON file
func loadConfig() (*Config, error) {
	configPath := os.Getenv("LATENCY_CONFIG_PATH")
	if configPath == "" {
		configPath = "config/latency-config.json"
	}

	data, err := ioutil.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// NewLatencyMonitor creates a new latency monitor
func NewLatencyMonitor(config *Config) *LatencyMonitor {
	return &LatencyMonitor{
		config: config,
		data:   make(map[string]*LatencyData),
	}
}

// pingHost performs a ping test to a host and returns latency in milliseconds
func (lm *LatencyMonitor) pingHost(host string) (float64, error) {
	// Use ping command with configured packets and timeout
	pingCount := fmt.Sprintf("%d", lm.config.Monitoring.PingCount)
	timeout := fmt.Sprintf("%d", lm.config.Monitoring.PingTimeoutMs)
	cmd := exec.Command("ping", "-c", pingCount, "-W", timeout, host)
	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ping failed: %w", err)
	}

	// Parse ping output to extract average latency
	// Look for line like: "rtt min/avg/max/mdev = 12.345/23.456/34.567/5.678 ms"
	re := regexp.MustCompile(`rtt min/avg/max/mdev = [\d.]+/([\d.]+)/[\d.]+/[\d.]+ ms`)
	matches := re.FindSubmatch(output)

	if len(matches) < 2 {
		return 0, fmt.Errorf("could not parse ping output")
	}

	latency, err := strconv.ParseFloat(string(matches[1]), 64)
	if err != nil {
		return 0, fmt.Errorf("could not parse latency value: %w", err)
	}

	return latency, nil
}

// updateProviderLatency updates latency data for a single provider
func (lm *LatencyMonitor) updateProviderLatency(provider string, host string) {
	latency, err := lm.pingHost(host)

	lm.mutex.Lock()
	defer lm.mutex.Unlock()

	data := &LatencyData{
		Provider:   provider,
		Host:       host,
		LastUpdate: time.Now(),
	}

	if err != nil {
		data.Status = "error"
		data.Latency = 0
		log.Printf("Failed to ping %s (%s): %v", provider, host, err)
	} else {
		data.Status = "ok"
		data.Latency = latency
		log.Printf("Latency to %s (%s): %.1fms", provider, host, latency)
	}

	lm.data[provider] = data
}

// startMonitoring starts the latency monitoring loop
func (lm *LatencyMonitor) startMonitoring() {
	// Initial measurement
	for provider, host := range lm.config.Providers {
		go lm.updateProviderLatency(provider, host)
	}

	// Periodic updates based on configured interval
	interval := time.Duration(lm.config.Monitoring.IntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			for provider, host := range lm.config.Providers {
				go lm.updateProviderLatency(provider, host)
			}
		}
	}()
}

// getLatencyData returns current latency data for all providers
func (lm *LatencyMonitor) getLatencyData() map[string]*LatencyData {
	lm.mutex.RLock()
	defer lm.mutex.RUnlock()

	// Create a copy to avoid concurrent access issues
	result := make(map[string]*LatencyData)
	for k, v := range lm.data {
		result[k] = v
	}
	return result
}

// HTTP Handlers

// handleLatencyAPI returns latency data as JSON
func (lm *LatencyMonitor) handleLatencyAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	data := lm.getLatencyData()
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
		return
	}
}

// handleHealthCheck returns service health status
func (lm *LatencyMonitor) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now(),
		"providers": len(lm.config.Providers),
		"config": map[string]interface{}{
			"interval":   lm.config.Monitoring.IntervalSeconds,
			"ping_count": lm.config.Monitoring.PingCount,
		},
	}

	json.NewEncoder(w).Encode(status)
}

func main() {
	// Load configuration
	config, err := loadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Create latency monitor
	monitor := NewLatencyMonitor(config)

	// Start monitoring
	providerNames := make([]string, 0, len(config.Providers))
	for name := range config.Providers {
		providerNames = append(providerNames, name)
	}
	log.Printf("Starting latency monitoring for providers: %v", providerNames)
	monitor.startMonitoring()

	// Setup HTTP routes
	router := mux.NewRouter()

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/latency", monitor.handleLatencyAPI).Methods("GET")
	api.HandleFunc("/health", monitor.handleHealthCheck).Methods("GET")

	// Setup CORS with configured origins
	c := cors.New(cors.Options{
		AllowedOrigins: config.FrontendOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	handler := c.Handler(router)

	// Start server with configured host and port
	serverAddr := config.Server.Host + ":" + config.Server.Port
	log.Printf("Latency Monitor API server starting on %s", serverAddr)
	log.Printf("Configuration loaded:")
	log.Printf("  Providers: %d", len(config.Providers))
	log.Printf("  Interval: %ds", config.Monitoring.IntervalSeconds)
	log.Printf("  Origins: %v", config.FrontendOrigins)
	log.Printf("Available endpoints:")
	log.Printf("  GET /api/v1/latency - Get current latency data")
	log.Printf("  GET /api/v1/health  - Health check")

	if err := http.ListenAndServe(serverAddr, handler); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
