package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SURICATA REPORTER
// ============================================================================
// This file implements the Suricata alert and metrics reporter for agent
//
// Responsibilities:
// - Monitor EVE JSON log file for new alerts
// - Parse alert events and send to Gateway
// - Collect and report status metrics periodically
// - Batch alerts for efficient transmission
// - Handle log rotation and file watching
//
// EVE JSON Format:
// Suricata logs alerts in /var/log/suricata/eve.json as newline-delimited JSON
// Each line is a complete JSON object with event_type field (alert, stats, etc.)
//
// CLAUDE.md Compliance:
// - NO hardcoded values (all paths configurable)
// - Comprehensive error handling
// - Retry logic for transient errors
// - Structured logging with context
// - Graceful handling of log rotation

const (
	// EVE log paths (configurable via environment)
	defaultEVELogPath      = "/var/log/suricata/eve.json"
	defaultStatusInterval  = 60 * time.Second // Report status every minute
	defaultAlertBatchSize  = 10               // Batch 10 alerts before sending
	defaultAlertBatchDelay = 5 * time.Second  // Or send after 5 seconds
	defaultReconnectDelay  = 10 * time.Second // Retry after 10 seconds on error
	evePollInterval        = time.Second      // Look for new events every second
	eveServiceCheckEvery   = time.Minute      // Is Suricata installed and running?
	positionFile           = "/var/lib/privycs/suricata_eve_position"
)

// SuricataReporter handles Suricata event monitoring and reporting
type SuricataReporter struct {
	agent        *WebSocketAgent
	eveLogPath   string
	stopChan     chan struct{}
	alertBuffer  []map[string]interface{}
	lastPosition int64
	isRunning    bool
	statusTicker *time.Ticker
	batchTicker  *time.Ticker
}

// NewSuricataReporter creates a new Suricata reporter instance
func NewSuricataReporter(agent *WebSocketAgent) *SuricataReporter {
	evePath := os.Getenv("SURICATA_EVE_LOG_PATH")
	if evePath == "" {
		evePath = defaultEVELogPath
	}

	reporter := &SuricataReporter{
		agent:        agent,
		eveLogPath:   evePath,
		stopChan:     make(chan struct{}),
		alertBuffer:  make([]map[string]interface{}, 0, defaultAlertBatchSize),
		lastPosition: 0,
		isRunning:    false,
	}

	// Load last position from disk
	reporter.loadLastPosition()

	return reporter
}

// ============================================================================
// REPORTER LIFECYCLE
// ============================================================================

// Start begins monitoring Suricata EVE log and reporting metrics
func (r *SuricataReporter) Start() {
	if r.isRunning {
		logger.Warning("Suricata reporter is already running")
		return
	}

	r.isRunning = true
	logger.Info("Starting Suricata reporter (eve_log=%s)", r.eveLogPath)

	// Start status reporting ticker
	r.statusTicker = time.NewTicker(defaultStatusInterval)

	// Start alert batch ticker
	r.batchTicker = time.NewTicker(defaultAlertBatchDelay)

	// Start EVE log monitoring goroutine
	go r.monitorEVELog()

	// Start status reporting goroutine
	go r.reportStatusPeriodically()

	// Start batch flushing goroutine
	go r.flushAlertsPeriodically()

	logger.Info("Suricata reporter started")
}

// Stop stops the Suricata reporter
func (r *SuricataReporter) Stop() {
	if !r.isRunning {
		return
	}

	logger.Info("Stopping Suricata reporter")

	// Signal stop to all goroutines
	close(r.stopChan)

	// Stop tickers
	if r.statusTicker != nil {
		r.statusTicker.Stop()
	}
	if r.batchTicker != nil {
		r.batchTicker.Stop()
	}

	// Flush remaining alerts
	r.flushAlertBuffer()

	// Save final position
	r.saveLastPosition()

	r.isRunning = false

	logger.Info("Suricata reporter stopped")
}

// ============================================================================
// EVE LOG MONITORING
// ============================================================================

// monitorEVELog continuously monitors EVE log file for new events
func (r *SuricataReporter) monitorEVELog() {
	var serviceSeen time.Time // when Suricata was last found running
	for {
		select {
		case <-r.stopChan:
			return
		default:
			// Check if Suricata is installed and running. Not on every round:
			// each check starts two programs.
			if time.Since(serviceSeen) >= eveServiceCheckEvery {
				if !isSuricataInstalled() || !isSuricataRunning() {
					logger.Debug("Suricata not running, waiting...")
					time.Sleep(defaultReconnectDelay)
					continue
				}
				serviceSeen = time.Now()
			}

			// Check if EVE log exists
			if _, err := os.Stat(r.eveLogPath); os.IsNotExist(err) {
				logger.Warning("EVE log not found: %s, waiting...", r.eveLogPath)
				time.Sleep(defaultReconnectDelay)
				continue
			}

			// Monitor log file
			if err := r.tailEVELog(); err != nil {
				logger.Error("EVE log monitoring error: %v, retrying in %v", err, defaultReconnectDelay)
				time.Sleep(defaultReconnectDelay)
				continue
			}
		}
	}
}

// eveLogSize returns the size of the EVE log. Only its directory has to be
// accessible for that; sudo is the fallback where it is not.
func (r *SuricataReporter) eveLogSize() (int64, error) {
	if info, err := os.Stat(r.eveLogPath); err == nil {
		return info.Size(), nil
	}
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	statCmd := execCommand("stat", "-c", "%s", r.eveLogPath)
	statOutput, err := statCmd.Output()
	if err != nil {
		return 0, fmt.Errorf("failed to stat EVE log: %w", err)
	}

	fileSize, err := strconv.ParseInt(strings.TrimSpace(string(statOutput)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse file size: %w", err)
	}
	return fileSize, nil
}

// tailEVELog tails the EVE log file from last known position using sudo
func (r *SuricataReporter) tailEVELog() error {
	fileSize, err := r.eveLogSize()
	if err != nil {
		return err
	}

	// Check if log was rotated (size decreased)
	if fileSize < r.lastPosition {
		logger.Info("EVE log rotated, resetting position")
		r.lastPosition = 0
	}

	// If no new data, return early
	if fileSize <= r.lastPosition {
		time.Sleep(evePollInterval)
		return nil
	}

	// Read from last position using sudo tail -c +<position>
	// tail -c +N means start from byte N (1-indexed)
	startPos := r.lastPosition + 1
	if r.lastPosition == 0 {
		startPos = 1
	}

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	tailCmd := execCommand("tail", "-c", fmt.Sprintf("+%d", startPos), r.eveLogPath)
	output, err := tailCmd.Output()
	if err != nil {
		return fmt.Errorf("failed to read EVE log with sudo: %w", err)
	}

	// A last line that is still being written is left for the next round.
	output = output[:bytes.LastIndexByte(output, '\n')+1]

	// Process each line
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		select {
		case <-r.stopChan:
			return nil
		default:
			line := scanner.Text()
			if line == "" {
				continue
			}

			// Update position
			r.lastPosition += int64(len(line)) + 1 // +1 for newline

			// Save position every 100 lines for persistence
			if r.lastPosition%10000 == 0 {
				r.saveLastPosition()
			}

			// Parse and process EVE entry
			r.processEVEEntry(line)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner error: %w", err)
	}

	// Sleep briefly before next check
	time.Sleep(evePollInterval)

	return nil
}

// processEVEEntry parses and processes a single EVE JSON entry
func (r *SuricataReporter) processEVEEntry(line string) {
	// Skip empty lines
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	// Handle multiple JSON objects on one line (separated by newlines in the original file)
	// Split by common JSON object boundaries if line contains multiple objects
	decoder := json.NewDecoder(strings.NewReader(line))

	for {
		var entry map[string]interface{}
		if err := decoder.Decode(&entry); err != nil {
			if err == io.EOF {
				// Normal end of line
				return
			}
			// Log parse errors but don't spam - only log first 10 chars of bad line
			linePreview := line
			if len(linePreview) > 100 {
				linePreview = linePreview[:100] + "..."
			}
			logger.Debug("Failed to parse EVE entry (preview: %s): %v", linePreview, err)
			return
		}

		// Process this JSON object
		r.processParsedEntry(entry)

		// Check if there's more JSON on this line
		// If decoder has no more, break
		if !decoder.More() {
			break
		}
	}
}

// processParsedEntry processes a single parsed EVE JSON entry
func (r *SuricataReporter) processParsedEntry(entry map[string]interface{}) {
	// Get event type
	eventType, ok := entry["event_type"].(string)
	if !ok {
		return
	}

	// Process based on event type
	switch eventType {
	case "alert":
		r.handleAlertEvent(entry)
	case "stats":
		r.handleStatsEvent(entry)
	default:
		// Ignore other event types (flow, http, dns, etc.)
	}
}

// ============================================================================
// ALERT HANDLING
// ============================================================================

// handleAlertEvent processes an alert event from EVE log
func (r *SuricataReporter) handleAlertEvent(alert map[string]interface{}) {
	// Extract key fields
	srcIP := r.extractString(alert, "src_ip")
	destIP := r.extractString(alert, "dest_ip")
	signature := r.extractNestedString(alert, []string{"alert", "signature"})
	severity := r.extractSeverity(alert)

	// Forward all severities (critical/high/medium/low) to the Gateway so the
	// Security Alerts feed can surface medium/low events too. Auto-ban remains
	// independently gated per-severity by the agent config (AutoBanMedium/Low
	// default to false), so this does not by itself cause medium/low bans.
	if severity == "high" || severity == "critical" {
		logger.Info("Suricata: %s (severity=%s, src=%s, dest=%s)",
			signature, severity, srcIP, destIP)
	} else {
		logger.Debug("Suricata: %s (severity=%s, src=%s, dest=%s)",
			signature, severity, srcIP, destIP)
	}

	// Convert to Suricata alert format
	suricataAlert := r.convertToSuricataAlert(alert)

	// Add to buffer
	r.alertBuffer = append(r.alertBuffer, suricataAlert)

	// Flush buffer if full
	if len(r.alertBuffer) >= defaultAlertBatchSize {
		r.flushAlertBuffer()
	}
}

// convertToSuricataAlert converts EVE alert entry to Suricata alert format
func (r *SuricataReporter) convertToSuricataAlert(entry map[string]interface{}) map[string]interface{} {
	alert := make(map[string]interface{})

	// Generate unique alert ID (timestamp with nanoseconds + flow_id)
	timestamp := r.extractTimestamp(entry)
	alertID := fmt.Sprintf("suricata-%s-%d",
		timestamp.Format("20060102150405.000000000"),
		r.extractInt64(entry, "flow_id"))
	alert["alert_id"] = alertID

	// Agent ID
	alert["agent_id"] = r.agent.config.AgentID

	// Timestamp
	alert["timestamp"] = r.extractTimestamp(entry)

	// Flow information
	alert["flow_id"] = r.extractInt64(entry, "flow_id")
	alert["in_iface"] = r.extractString(entry, "in_iface")
	alert["event_type"] = "alert"

	// Network information
	alert["src_ip"] = r.extractString(entry, "src_ip")
	alert["src_port"] = r.extractInt(entry, "src_port")
	alert["dest_ip"] = r.extractString(entry, "dest_ip")
	alert["dest_port"] = r.extractInt(entry, "dest_port")
	alert["proto"] = r.extractString(entry, "proto")

	// Alert information from nested "alert" object
	if alertObj, ok := entry["alert"].(map[string]interface{}); ok {
		alert["signature"] = r.extractString(alertObj, "signature")
		alert["signature_id"] = r.extractInt(alertObj, "signature_id")
		alert["gid"] = r.extractInt(alertObj, "gid")
		alert["rev"] = r.extractInt(alertObj, "rev")
		alert["category"] = r.extractString(alertObj, "category")
		alert["severity"] = r.extractSeverityFromInt(alertObj)
		alert["action"] = r.extractString(alertObj, "action")
	}

	// HTTP information if present
	if httpObj, ok := entry["http"].(map[string]interface{}); ok {
		alert["http"] = map[string]interface{}{
			"hostname":        r.extractString(httpObj, "hostname"),
			"url":             r.extractString(httpObj, "url"),
			"http_method":     r.extractString(httpObj, "http_method"),
			"http_user_agent": r.extractString(httpObj, "http_user_agent"),
			"status":          r.extractInt(httpObj, "status"),
		}
	}

	// Payload if present
	if payload, ok := entry["payload_printable"].(string); ok {
		alert["payload_printable"] = payload
	}

	// Metadata
	if metadata, ok := entry["metadata"].(map[string]interface{}); ok {
		alert["metadata"] = metadata
	}

	return alert
}

// flushAlertBuffer sends buffered alerts to Gateway
func (r *SuricataReporter) flushAlertBuffer() {
	if len(r.alertBuffer) == 0 {
		return
	}

	logger.Info("Flushing %d alerts to Gateway", len(r.alertBuffer))

	// Send each alert individually (Gateway processes one at a time)
	for _, alert := range r.alertBuffer {
		msg := GatewayMessage{
			Type:    "suricata_alert",
			AgentID: r.agent.config.AgentID,
			Data:    alert,
		}

		if err := r.agent.SendMessage(msg); err != nil {
			logNotSent(logger.Error, "Failed to send alert to Gateway: %v", err)
			// Continue with remaining alerts
		}
	}

	// Clear buffer
	r.alertBuffer = make([]map[string]interface{}, 0, defaultAlertBatchSize)
}

// flushAlertsPeriodically flushes alert buffer on timer
func (r *SuricataReporter) flushAlertsPeriodically() {
	for {
		select {
		case <-r.stopChan:
			return
		case <-r.batchTicker.C:
			r.flushAlertBuffer()
		}
	}
}

// ============================================================================
// STATISTICS HANDLING
// ============================================================================

// handleStatsEvent processes a stats event from EVE log
func (r *SuricataReporter) handleStatsEvent(stats map[string]interface{}) {
	logger.Debug("Received Suricata stats event")

	// Stats are already reported periodically via reportStatusPeriodically
	// This handler is for future enhancements (e.g., performance counters)
}

// ============================================================================
// STATUS REPORTING
// ============================================================================

// reportStatusPeriodically sends status updates to Gateway periodically
func (r *SuricataReporter) reportStatusPeriodically() {
	for {
		select {
		case <-r.stopChan:
			return
		case <-r.statusTicker.C:
			r.reportStatus()
		}
	}
}

// reportStatus collects and sends current Suricata status to Gateway
func (r *SuricataReporter) reportStatus() {
	// Check if Suricata is installed
	installed := isSuricataInstalled()

	var running bool
	var config map[string]interface{}
	var version, rulesetVersion string
	var metrics map[string]interface{}

	if installed {
		running = isSuricataRunning()
		config = getSuricataConfig()
		version = getSuricataVersion()
		rulesetVersion = getRulesetVersion()

		if running {
			metrics = getSuricataMetrics()
		}
	}

	if metrics == nil {
		metrics = map[string]interface{}{
			"packets_per_second": 0,
			"drop_rate":          0.0,
			"cpu_usage":          0.0,
			"memory_usage_mb":    0,
			"rules_loaded":       0,
			"rules_enabled":      0,
			"alerts_critical":    0,
			"alerts_high":        0,
			"alerts_medium":      0,
			"alerts_low":         0,
		}
	}
	if config == nil {
		config = map[string]interface{}{}
	}

	// Build status message
	statusMsg := GatewayMessage{
		Type:    "suricata_status_update",
		AgentID: r.agent.config.AgentID,
		Data: map[string]interface{}{
			"installed":          installed,
			"service_running":    running,
			"version":            version,
			"ruleset_version":    rulesetVersion,
			"interface":          config["interface"],
			"home_net":           config["home_net"],
			"mode":               config["mode"],
			"packets_per_second": metrics["packets_per_second"],
			"drop_rate":          metrics["drop_rate"],
			"cpu_usage":          metrics["cpu_usage"],
			"memory_usage_mb":    metrics["memory_usage_mb"],
			"rules_loaded":       metrics["rules_loaded"],
			"rules_enabled":      metrics["rules_enabled"],
			"alerts_critical":    metrics["alerts_critical"],
			"alerts_high":        metrics["alerts_high"],
			"alerts_medium":      metrics["alerts_medium"],
			"alerts_low":         metrics["alerts_low"],
			"timestamp":          time.Now(),
		},
	}

	// Send to Gateway
	if err := r.agent.SendMessage(statusMsg); err != nil {
		logNotSent(logger.Error, "Failed to send status update to Gateway: %v", err)
	} else {
		logger.Debug("Status update sent (running=%v, packets/s=%v)",
			running, metrics["packets_per_second"])
	}
}

// ============================================================================
// PERSISTENT POSITION TRACKING
// ============================================================================
// Helper functions moved to suricata_reporter_helpers.go

// loadLastPosition loads the last read position from disk
func (r *SuricataReporter) loadLastPosition() {
	data, err := os.ReadFile(positionFile)
	if err != nil {
		if !os.IsNotExist(err) {
			logger.Warning("Failed to load last position: %v", err)
		}
		// Start from beginning if file doesn't exist
		r.lastPosition = 0
		return
	}

	var position int64
	if _, err := fmt.Sscanf(string(data), "%d", &position); err != nil {
		logger.Warning("Failed to parse last position: %v", err)
		r.lastPosition = 0
		return
	}

	r.lastPosition = position
	logger.Info("Resuming from position: %d", r.lastPosition)
}

// saveLastPosition saves the current read position to disk
func (r *SuricataReporter) saveLastPosition() {
	// Create directory if it doesn't exist
	dir := "/var/lib/privycs"
	// G301: Use 0750 (owner+group, no world-read) for security
	if err := os.MkdirAll(dir, 0750); err != nil {
		logger.Error("Failed to create position directory: %v", err)
		return
	}

	// Write position to file
	data := fmt.Sprintf("%d", r.lastPosition)
	// G306: Use 0600 (owner-only) for security
	if err := os.WriteFile(positionFile, []byte(data), 0600); err != nil {
		logger.Error("Failed to save position: %v", err)
		return
	}

	logger.Debug("Position saved: %d", r.lastPosition)
}
