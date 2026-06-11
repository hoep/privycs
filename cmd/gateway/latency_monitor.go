package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/pkg/security"
)

// LatencyMonitor handles latency monitoring functionality
type LatencyMonitor struct {
	providers   map[string]string
	pingCount   int
	pingTimeout int
	interval    time.Duration
	lastResults map[string]LatencyResult
	mutex       sync.RWMutex
	running     bool
	stopCh      chan bool
}

// LatencyResult represents a latency measurement result
type LatencyResult struct {
	Provider   string    `json:"provider"`
	Host       string    `json:"host"`
	LatencyMs  float64   `json:"latency_ms"`
	PacketLoss float64   `json:"packet_loss"`
	Success    bool      `json:"success"`
	Timestamp  time.Time `json:"timestamp"`
	Error      string    `json:"error,omitempty"`
}

// LatencyResponse represents the API response format
type LatencyResponse struct {
	Results   []LatencyResult `json:"results"`
	Timestamp time.Time       `json:"timestamp"`
	Status    string          `json:"status"`
}

// NewLatencyMonitor creates a new latency monitor instance
func NewLatencyMonitor(config *GatewayConfig) *LatencyMonitor {
	// Default providers if not configured
	providers := map[string]string{
		"microsoft":  "www.microsoft.com",
		"google":     "www.google.com",
		"cloudflare": "1.1.1.1",
	}

	// Use config values if available
	if config != nil && len(config.LatencyProviders) > 0 {
		providers = config.LatencyProviders
	}

	return &LatencyMonitor{
		providers:   providers,
		pingCount:   3,
		pingTimeout: 2000,              // 2 seconds
		interval:    300 * time.Second, // 5 minutes as requested
		lastResults: make(map[string]LatencyResult),
		stopCh:      make(chan bool),
	}
}

// Start begins the latency monitoring
// respondJSON encodes and sends JSON response, logging any encoding errors
func (lm *LatencyMonitor) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (lm *LatencyMonitor) Start() error {
	if lm.running {
		return nil
	}

	lm.running = true
	logger.Info("Starting Latency Monitor with %d providers (5-minute intervals)", len(lm.providers))

	// Run initial measurement
	go lm.measureLatencies()

	// Start periodic measurements
	go lm.monitoringLoop()

	return nil
}

// Stop stops the latency monitoring
func (lm *LatencyMonitor) Stop() {
	if !lm.running {
		return
	}

	lm.running = false
	close(lm.stopCh)
	logger.Info("Latency Monitor stopped")
}

// monitoringLoop runs the periodic latency measurements
func (lm *LatencyMonitor) monitoringLoop() {
	ticker := time.NewTicker(lm.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			lm.measureLatencies()
		case <-lm.stopCh:
			return
		}
	}
}

// measureLatencies performs latency measurements for all providers
func (lm *LatencyMonitor) measureLatencies() {
	logger.Info("Starting latency measurements for all providers...")

	var wg sync.WaitGroup
	results := make([]LatencyResult, 0, len(lm.providers))
	resultsCh := make(chan LatencyResult, len(lm.providers))

	// Measure latency for each provider concurrently
	for name, host := range lm.providers {
		wg.Add(1)
		go func(providerName, hostAddr string) {
			defer wg.Done()
			result := lm.pingHost(providerName, hostAddr)
			resultsCh <- result
		}(name, host)
	}

	// Wait for all measurements to complete
	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	// Collect results
	for result := range resultsCh {
		results = append(results, result)
	}

	// Update stored results
	lm.mutex.Lock()
	for _, result := range results {
		lm.lastResults[result.Provider] = result
		if result.Success {
			logger.Info("Latency to %s (%s): %.1f ms", result.Provider, result.Host, result.LatencyMs)
		} else {
			logger.Info("Latency to %s (%s): FAILED - %s", result.Provider, result.Host, result.Error)
		}
	}
	lm.mutex.Unlock()

	logger.Info("Latency measurement completed for %d providers", len(results))
}

// pingHost performs a ping test to a specific host
func (lm *LatencyMonitor) pingHost(provider, host string) LatencyResult {
	result := LatencyResult{
		Provider:  provider,
		Host:      host,
		Timestamp: time.Now(),
		Success:   false,
	}

	// Build ping command (Linux/Unix style)
	// Validate command
	if err := security.ValidateCommand("ping"); err != nil {
		result.Error = fmt.Sprintf("Command validation failed: %v", err)
		return result
	}

	// Validate host (ensure no command injection)
	if err := security.ValidateArgument(host); err != nil {
		result.Error = fmt.Sprintf("Invalid host: %v", err)
		return result
	}

	// Validate ping command
	if err := security.ValidateCommand("ping"); err != nil {
		result.Error = fmt.Sprintf("Command validation failed: %v", err)
		return result
	}

	args := []string{"-c", strconv.Itoa(lm.pingCount), "-W", "2", host}
	if err := security.ValidateArguments(args); err != nil {
		result.Error = fmt.Sprintf("Argument validation failed: %v", err)
		return result
	}

	cmd := exec.Command("ping", args...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.Output()
	if err != nil {
		result.Error = err.Error()
		return result
	}

	// Parse ping output
	outputStr := string(output)
	if strings.Contains(outputStr, "100% packet loss") {
		result.Error = "100% packet loss"
		result.PacketLoss = 100.0
		return result
	}

	// Extract latency from ping output
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		// Look for average latency line (format: "rtt min/avg/max/mdev = 1.234/5.678/9.012/1.234 ms")
		if strings.Contains(line, "rtt min/avg/max") {
			parts := strings.Split(line, "=")
			if len(parts) >= 2 {
				values := strings.Split(strings.TrimSpace(parts[1]), "/")
				if len(values) >= 2 {
					if avgLatency, err := strconv.ParseFloat(values[1], 64); err == nil {
						result.LatencyMs = avgLatency
						result.Success = true
					}
				}
			}
			break
		}
	}

	// Extract packet loss percentage
	for _, line := range lines {
		if strings.Contains(line, "% packet loss") {
			parts := strings.Split(line, ",")
			for _, part := range parts {
				if strings.Contains(part, "% packet loss") {
					lossStr := strings.TrimSpace(strings.Replace(part, "% packet loss", "", 1))
					if loss, err := strconv.ParseFloat(lossStr, 64); err == nil {
						result.PacketLoss = loss
					}
					break
				}
			}
			break
		}
	}

	if !result.Success {
		result.Error = "Could not parse ping output"
	}

	return result
}

// GetLatestResults returns the latest latency results
func (lm *LatencyMonitor) GetLatestResults() []LatencyResult {
	lm.mutex.RLock()
	defer lm.mutex.RUnlock()

	results := make([]LatencyResult, 0, len(lm.lastResults))
	for _, result := range lm.lastResults {
		results = append(results, result)
	}

	return results
}

// HandleLatencyAPI handles HTTP requests for latency data
func (lm *LatencyMonitor) HandleLatencyAPI(w http.ResponseWriter, r *http.Request) {
	// CORS headers are handled by nginx reverse proxy
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Vary", "Origin")

	// Handle preflight OPTIONS request
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	results := lm.GetLatestResults()

	response := LatencyResponse{
		Results:   results,
		Timestamp: time.Now(),
		Status:    "success",
	}

	// If no results available yet, return empty results with appropriate status
	if len(results) == 0 {
		response.Status = "no_data"
		response.Results = []LatencyResult{}
	}

	lm.respondJSON(w, response)

	logger.Info("Served latency data: %d results", len(results))
}

// GetLatencyData returns latency data in format expected by browser client
func (lm *LatencyMonitor) GetLatencyData() []map[string]interface{} {
	lm.mutex.RLock()
	defer lm.mutex.RUnlock()

	// Convert LatencyResult format to map format for compatibility
	providers := make([]map[string]interface{}, 0, len(lm.lastResults))

	// Map provider names to their configured hosts and icons
	providerIcons := map[string]string{
		"microsoft":  "microsoft",
		"google":     "google",
		"cloudflare": "cloudflare",
	}

	for providerName, result := range lm.lastResults {
		icon := providerIcons[providerName]
		if icon == "" {
			icon = "server" // Default icon
		}

		provider := map[string]interface{}{
			"name":    result.Provider,
			"host":    result.Host,
			"icon":    icon,
			"latency": result.LatencyMs,
		}

		providers = append(providers, provider)
	}

	return providers
}
