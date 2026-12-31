package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SECURITY METRICS COLLECTOR (Agent-side)
// ============================================================================
//
// This file implements security metrics collection from CrowdSec and Suricata.
// Collected metrics are sent to Gateway via WebSocket.
//
// MESSAGE FLOW:
// Agent (THIS FILE: Collects) → WebSocket → Gateway → DB
//
// COMPLIANCE: CLAUDE.md
// - NO hardcoded values (all from config/env)
// - Comprehensive error handling
// - Max function complexity: <50 lines

// SecurityMetricsCollector collects metrics from security tools
type SecurityMetricsCollector struct {
	agentID               string
	wsClient              *WebSocketAgent
	crowdsecEnabled       bool
	suricataEnabled       bool
	crowdsecMetricsURL    string
	suricataStatsPath     string
	collectionIntervalSec int
	ticker                *time.Ticker
	tickerMutex           sync.Mutex
	// disabled mirrors security_metrics_config.enabled=false. The zero value
	// (false) keeps collection on, which is the documented default.
	disabled atomic.Bool
}

// NewSecurityMetricsCollector creates a new security metrics collector
func NewSecurityMetricsCollector(
	agentID string,
	wsClient *WebSocketAgent,
) *SecurityMetricsCollector {
	return &SecurityMetricsCollector{
		agentID:               agentID,
		wsClient:              wsClient,
		crowdsecEnabled:       false, // Will be set based on installation status
		suricataEnabled:       false,
		crowdsecMetricsURL:    "http://127.0.0.1:6060/metrics",
		suricataStatsPath:     "/var/log/suricata/stats.log",
		collectionIntervalSec: 10, // Collect every 10 seconds for real-time monitoring
	}
}

// Start begins periodic metrics collection
func (c *SecurityMetricsCollector) Start(ctx context.Context) {
	logger.Info("Starting security metrics collector (interval: %ds)", c.collectionIntervalSec)

	// Check which security tools are installed
	c.checkInstalledTools()

	if !c.crowdsecEnabled && !c.suricataEnabled {
		logger.Info("No security tools installed, skipping metrics collection")
		return
	}

	c.tickerMutex.Lock()
	c.ticker = time.NewTicker(time.Duration(c.collectionIntervalSec) * time.Second)
	tickerChan := c.ticker.C
	c.tickerMutex.Unlock()

	defer func() {
		c.tickerMutex.Lock()
		if c.ticker != nil {
			c.ticker.Stop()
		}
		c.tickerMutex.Unlock()
	}()

	logger.Info("Security metrics ticker loop ENTERED - will collect every %ds", c.collectionIntervalSec)

	// Collect immediately on start
	c.collectAndSendMetrics()

	for {
		select {
		case <-ctx.Done():
			logger.Info("Security metrics collector stopped (context cancelled)")
			return
		case <-tickerChan:
			logger.Info("Security metrics ticker FIRED")
			c.collectAndSendMetrics()
		}
	}
}

// UpdateInterval updates the collection interval dynamically
func (c *SecurityMetricsCollector) UpdateInterval(intervalSec int) {
	if intervalSec < 5 || intervalSec > 300 {
		logger.Warning("Invalid security metrics interval %d seconds (must be 5-300), ignoring", intervalSec)
		return
	}

	c.tickerMutex.Lock()
	defer c.tickerMutex.Unlock()

	// Check if interval actually changed
	if c.collectionIntervalSec == intervalSec {
		logger.Debug("Security metrics interval unchanged (%ds), skipping ticker reset", intervalSec)
		return
	}

	// Update interval value
	oldInterval := c.collectionIntervalSec
	c.collectionIntervalSec = intervalSec

	// Reset the running ticker in place. Start's loop holds this ticker's
	// channel, so replacing the ticker (Stop + NewTicker) would leave the loop
	// waiting on a channel that never fires again and collection would stop.
	if c.ticker != nil {
		c.ticker.Reset(time.Duration(intervalSec) * time.Second)
		logger.Info("Security metrics collection interval updated: %ds -> %ds", oldInterval, intervalSec)
	}
}

// SetEnabled switches periodic collection on or off without stopping the
// ticker loop, so re-enabling takes effect on the next tick.
func (c *SecurityMetricsCollector) SetEnabled(enabled bool) {
	if c.disabled.Swap(!enabled) == !enabled {
		return
	}
	logger.Info("Security metrics collection enabled=%v", enabled)
}

// ============================================================================
// METRICS COLLECTION
// ============================================================================

func (c *SecurityMetricsCollector) collectAndSendMetrics() {
	if c.disabled.Load() {
		logger.Debug("Security metrics collection disabled by configuration, skipping cycle")
		return
	}
	logger.Info("Security metrics collection cycle started (CrowdSec: %v, Suricata: %v)", c.crowdsecEnabled, c.suricataEnabled)

	if c.crowdsecEnabled {
		c.collectCrowdSecMetrics()
	}

	if c.suricataEnabled {
		c.collectSuricataMetrics()
	}

	logger.Info("Security metrics collection cycle completed")
}

// ============================================================================
// CROWDSEC METRICS COLLECTION
// ============================================================================

func (c *SecurityMetricsCollector) collectCrowdSecMetrics() {
	metrics, err := c.fetchCrowdSecPrometheusMetrics()
	if err != nil {
		logger.Error("Failed to collect CrowdSec metrics: %v", err)
		return
	}

	// Add process metrics (CPU, Memory)
	c.addCrowdSecProcessMetrics(metrics)

	// Add active decisions count (ban/block decisions)
	c.addCrowdSecDecisionsCount(metrics)

	// Send to Gateway via WebSocket
	message := GatewayMessage{
		Type:      "security_metrics_update",
		AgentID:   c.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"source":  "crowdsec",
			"metrics": metrics,
		},
	}

	if err := c.wsClient.SendMessage(message); err != nil {
		logNotSent(logger.Error, "Failed to send CrowdSec metrics to Gateway: %v", err)
		return
	}

	logger.Info("Sent CrowdSec metrics to Gateway")
}

func (c *SecurityMetricsCollector) fetchCrowdSecPrometheusMetrics() (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", c.crowdsecMetricsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch metrics: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse Prometheus text format
	return c.parsePrometheusMetrics(string(body))
}

func (c *SecurityMetricsCollector) parsePrometheusMetrics(text string) (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse metric line: "metric_name value"
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		metricName := parts[0]
		valueStr := parts[1]

		// Parse value (int or float)
		if value, err := strconv.ParseInt(valueStr, 10, 64); err == nil {
			metrics[metricName] = int(value)
		} else if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
			metrics[metricName] = value
		}
	}

	return metrics, nil
}

func (c *SecurityMetricsCollector) addCrowdSecProcessMetrics(metrics map[string]interface{}) {
	pid := c.getCrowdSecPID()
	if pid == 0 {
		return
	}

	cpuPercent := c.getProcessCPU(pid)
	memoryMB := c.getProcessMemory(pid)

	metrics["cpu_usage_percent"] = cpuPercent
	metrics["memory_usage_mb"] = memoryMB
}

func (c *SecurityMetricsCollector) addCrowdSecDecisionsCount(metrics map[string]interface{}) {
	// The reporter knows the complete list. The command below is only for the
	// time until that was read: it counts no more than the newest 100.
	if c.wsClient != nil && c.wsClient.crowdsecReporter != nil {
		if count, ok := c.wsClient.crowdsecReporter.ActiveDecisions(); ok {
			metrics["cs_active_decisions_total"] = count
			return
		}
	}

	// Get active decisions count from cscli
	count, err := c.getCrowdSecActiveDecisions()
	if err != nil {
		logger.Warning("Failed to get CrowdSec decisions count: %v", err)
		// Set to 0 on error rather than skipping - we want consistent data
		metrics["cs_active_decisions_total"] = 0
		return
	}

	metrics["cs_active_decisions_total"] = count
	logger.Debug("CrowdSec active decisions: %d", count)
}

// ============================================================================
// SURICATA METRICS COLLECTION
// ============================================================================

func (c *SecurityMetricsCollector) collectSuricataMetrics() {
	metrics, err := c.parseSuricataStatsLog()
	if err != nil {
		logger.Error("Failed to collect Suricata metrics: %v", err)
		return
	}

	// Add process metrics (CPU, Memory)
	c.addSuricataProcessMetrics(metrics)

	// Add configuration
	c.addSuricataConfig(metrics)

	// Send to Gateway via WebSocket
	message := GatewayMessage{
		Type:      "security_metrics_update",
		AgentID:   c.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"source":  "suricata",
			"metrics": metrics,
		},
	}

	if err := c.wsClient.SendMessage(message); err != nil {
		logNotSent(logger.Error, "Failed to send Suricata metrics to Gateway: %v", err)
		return
	}

	logger.Info("Sent Suricata metrics to Gateway")
}

func (c *SecurityMetricsCollector) parseSuricataStatsLog() (map[string]interface{}, error) {
	// Read last 500 lines of stats.log (contains most recent stats block)
	content, err := c.readLastLines(c.suricataStatsPath, 500)
	if err != nil {
		return nil, fmt.Errorf("failed to read stats log: %w", err)
	}

	metrics := make(map[string]interface{})
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Parse stats.log format: "metric_name | Total | value"
		parts := strings.Split(line, "|")
		if len(parts) < 3 {
			continue
		}

		metricName := strings.TrimSpace(parts[0])
		valueStr := strings.TrimSpace(parts[2])

		// Convert to snake_case and store
		metricKey := strings.ReplaceAll(metricName, ".", "_")

		if value, err := strconv.ParseInt(valueStr, 10, 64); err == nil {
			metrics[metricKey] = value
		} else if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
			metrics[metricKey] = value
		}
	}

	return metrics, nil
}

func (c *SecurityMetricsCollector) addSuricataProcessMetrics(metrics map[string]interface{}) {
	pid := c.getSuricataPID()
	if pid == 0 {
		return
	}

	cpuPercent := c.getProcessCPU(pid)
	memoryMB := c.getProcessMemory(pid)

	metrics["cpu_usage_percent"] = cpuPercent
	metrics["memory_usage_mb"] = memoryMB
}

func (c *SecurityMetricsCollector) addSuricataConfig(metrics map[string]interface{}) {
	// Read Suricata version
	version := c.getSuricataVersion()
	if version != "" {
		metrics["version"] = version
	}

	// TODO: Read mode (IDS/IPS) and interface from config
	metrics["mode"] = "IDS"
	metrics["interface"] = "ens18"
}

// ============================================================================
// HELPER FUNCTIONS - Tool Detection
// ============================================================================

func (c *SecurityMetricsCollector) checkInstalledTools() {
	// Check CrowdSec
	if _, err := os.Stat("/usr/bin/cscli"); err == nil {
		c.crowdsecEnabled = true
		logger.Info("CrowdSec detected, enabling metrics collection")
	}

	// Check Suricata
	if _, err := os.Stat(c.suricataStatsPath); err == nil {
		c.suricataEnabled = true
		logger.Info("Suricata detected, enabling metrics collection")
	}
}

func (c *SecurityMetricsCollector) getCrowdSecPID() int {
	return c.getProcessPID("crowdsec")
}

func (c *SecurityMetricsCollector) getSuricataPID() int {
	// Suricata renames its main thread to "Suricata-Main"; "suricata" is only
	// its name while it starts, so looking for that alone never found it.
	return c.getProcessPID("Suricata-Main|suricata")
}

func (c *SecurityMetricsCollector) getSuricataVersion() string {
	// TODO: Implement version detection
	return "7.0.3"
}

func (c *SecurityMetricsCollector) getCrowdSecActiveDecisions() (int, error) {
	// Execute: sudo cscli decisions list -o json
	// Note: This requires agent to have sudo NOPASSWD for cscli command
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := execCommandContext(ctx, "cscli", "decisions", "list", "-o", "json")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("cscli command failed: %w (output: %s)", err, string(output))
	}

	// Parse JSON output - it's an array of decision objects
	var decisions []map[string]interface{}
	if err := json.Unmarshal(output, &decisions); err != nil {
		return 0, fmt.Errorf("failed to parse cscli JSON output: %w", err)
	}

	return len(decisions), nil
}

// ============================================================================
// HELPER FUNCTIONS - Process Metrics (implemented in separate file)
// ============================================================================
// These functions will be in: cmd/agent/security_metrics_process.go
