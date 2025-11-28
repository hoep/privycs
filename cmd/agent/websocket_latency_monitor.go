package main

import (
	"github.com/hoep/privycs/pkg/logger"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// LatencyMonitor measures network latency to gateway server
type LatencyMonitor struct {
	agent             *WebSocketAgent
	ticker            *time.Ticker
	stopCh            chan bool
	measurementTicker *time.Ticker
	interval          time.Duration
	gatewayID         string
	serverHostname    string
	gatewayEndpoint   string
}

// LatencyMeasurement represents a single latency measurement result
type LatencyMeasurement struct {
	GatewayID             string
	Hostname              string
	LatencyMS             float64
	MinLatencyMS          float64
	MaxLatencyMS          float64
	AvgLatencyMS          float64
	JitterMS              float64
	PacketLossPercent     float64
	PacketsSent           int
	PacketsReceived       int
	MeasurementType       string
	MeasurementDurationMS int
	MeasurementSuccess    bool
	ErrorMessage          string
	GatewayEndpoint       string
	Protocol              string
}

// NewLatencyMonitor creates a new latency monitor for the agent
func NewLatencyMonitor(agent *WebSocketAgent, interval time.Duration) *LatencyMonitor {
	// Extract server information from gateway URL
	gatewayID, hostname, endpoint := extractServerInfoFromURL(agent.config.GatewayURL)

	return &LatencyMonitor{
		agent:           agent,
		interval:        interval,
		stopCh:          make(chan bool),
		gatewayID:       gatewayID,
		serverHostname:  hostname,
		gatewayEndpoint: endpoint,
	}
}

// extractServerInfoFromURL extracts server ID, hostname, and endpoint from gateway URL
func extractServerInfoFromURL(gatewayURL string) (gatewayID, hostname, endpoint string) {
	parsedURL, err := url.Parse(gatewayURL)
	if err != nil {
		logger.Warning("Failed to parse gateway URL: %v", err)
		return "unknown", "unknown", "unknown"
	}

	// Extract hostname (remove port if present)
	hostname = parsedURL.Hostname()
	port := parsedURL.Port()

	// Create server ID from hostname (use as-is for consistency)
	gatewayID = hostname

	// Create endpoint (hostname:port)
	if port != "" {
		endpoint = hostname + ":" + port
	} else {
		endpoint = hostname
	}

	return gatewayID, hostname, endpoint
}

// Start begins periodic latency measurements
func (lm *LatencyMonitor) Start() {
	logger.Info("Starting latency monitor: server=%s, hostname=%s, interval=%v",
		lm.gatewayID, lm.serverHostname, lm.interval)

	lm.measurementTicker = time.NewTicker(lm.interval)

	go func() {
		// Perform initial measurement after 5 seconds (allow agent to connect first)
		time.Sleep(5 * time.Second)
		lm.performMeasurement()

		for {
			select {
			case <-lm.measurementTicker.C:
				lm.performMeasurement()
			case <-lm.stopCh:
				logger.Info("Latency monitor stopped for server %s", lm.gatewayID)
				return
			}
		}
	}()
}

// Stop halts the latency monitor
func (lm *LatencyMonitor) Stop() {
	if lm.measurementTicker != nil {
		lm.measurementTicker.Stop()
	}
	close(lm.stopCh)
}

// performMeasurement executes a latency measurement and sends results to gateway
func (lm *LatencyMonitor) performMeasurement() {
	// Check if stopped before starting measurement
	select {
	case <-lm.stopCh:
		logger.Debug("Latency monitor stopped, skipping measurement")
		return
	default:
		// Not stopped, proceed with measurement
	}

	startTime := time.Now()

	// Try ICMP ping first (most accurate)
	measurement := lm.measureICMPPing()

	// If ICMP fails, fallback to TCP connect
	if !measurement.MeasurementSuccess {
		logger.Debug("ICMP ping failed, falling back to TCP connect")
		measurement = lm.measureTCPConnect()
	}

	measurement.MeasurementDurationMS = int(time.Since(startTime).Milliseconds())

	// Check if stopped before sending (measurement can take several seconds)
	select {
	case <-lm.stopCh:
		logger.Debug("Latency monitor stopped during measurement, skipping send")
		return
	default:
		// Not stopped, proceed with send
	}

	// Send measurement to gateway via WebSocket
	lm.sendMeasurementToGateway(measurement)

	// Log measurement results
	if measurement.MeasurementSuccess {
		logger.Debug("Latency measurement: Server=%s, Latency=%.2fms, Loss=%.2f%%, Type=%s",
			measurement.GatewayID, measurement.LatencyMS, measurement.PacketLossPercent, measurement.MeasurementType)
	} else {
		logger.Warning("Latency measurement failed: Server=%s, Error=%s",
			measurement.GatewayID, measurement.ErrorMessage)
	}
}

// measureICMPPing performs ICMP ping measurement
func (lm *LatencyMonitor) measureICMPPing() *LatencyMeasurement {
	measurement := &LatencyMeasurement{
		GatewayID:       lm.gatewayID,
		Hostname:        lm.serverHostname,
		GatewayEndpoint: lm.gatewayEndpoint,
		MeasurementType: "icmp_ping",
		Protocol:        "icmp",
		PacketsSent:     4, // Send 4 ICMP packets
	}

	// Execute ping command (works on both Linux and Windows)
	var cmd *exec.Cmd
	if strings.Contains(strings.ToLower(os.Getenv("OS")), "windows") {
		// Windows: ping -n 4 hostname
		// #nosec G204 -- serverHostname extracted from validated gateway URL configuration
		cmd = exec.Command("ping", "-n", "4", lm.serverHostname)
	} else {
		// Linux/Unix: ping -c 4 -W 2 hostname
		// #nosec G204 -- serverHostname extracted from validated gateway URL configuration
		cmd = exec.Command("ping", "-c", "4", "-W", "2", lm.serverHostname)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		measurement.MeasurementSuccess = false
		measurement.ErrorMessage = "ping command failed: " + err.Error()
		return measurement
	}

	// Parse ping output
	parsed := parsePingOutput(string(output))
	if !parsed.Success {
		measurement.MeasurementSuccess = false
		measurement.ErrorMessage = parsed.ErrorMessage
		return measurement
	}

	// Populate measurement with parsed data
	measurement.MeasurementSuccess = true
	measurement.LatencyMS = parsed.Avg
	measurement.MinLatencyMS = parsed.Min
	measurement.MaxLatencyMS = parsed.Max
	measurement.AvgLatencyMS = parsed.Avg
	measurement.JitterMS = parsed.Max - parsed.Min // Simple jitter calculation
	measurement.PacketsReceived = parsed.Received
	measurement.PacketLossPercent = parsed.PacketLoss

	return measurement
}

// measureTCPConnect performs TCP connection latency measurement
func (lm *LatencyMonitor) measureTCPConnect() *LatencyMeasurement {
	measurement := &LatencyMeasurement{
		GatewayID:       lm.gatewayID,
		Hostname:        lm.serverHostname,
		GatewayEndpoint: lm.gatewayEndpoint,
		MeasurementType: "tcp_connect",
		Protocol:        "tcp",
		PacketsSent:     3, // Try 3 connections
	}

	var latencies []float64
	successCount := 0

	// Perform 3 TCP connection attempts
	for i := 0; i < 3; i++ {
		startTime := time.Now()
		conn, err := net.DialTimeout("tcp", lm.gatewayEndpoint, 2*time.Second)
		latency := time.Since(startTime).Seconds() * 1000 // Convert to milliseconds

		if err == nil {
			_ = conn.Close()
			latencies = append(latencies, latency)
			successCount++
		}

		time.Sleep(100 * time.Millisecond) // Small delay between attempts
	}

	measurement.PacketsReceived = successCount

	if successCount == 0 {
		measurement.MeasurementSuccess = false
		measurement.ErrorMessage = "all TCP connection attempts failed"
		return measurement
	}

	// Calculate statistics
	measurement.MeasurementSuccess = true
	measurement.LatencyMS = averageFloat64(latencies)
	measurement.MinLatencyMS = minFloat64(latencies)
	measurement.MaxLatencyMS = maxFloat64(latencies)
	measurement.AvgLatencyMS = averageFloat64(latencies)
	measurement.JitterMS = maxFloat64(latencies) - minFloat64(latencies)
	measurement.PacketLossPercent = float64(3-successCount) / 3.0 * 100.0

	return measurement
}

// sendMeasurementToGateway sends latency measurement to gateway via WebSocket
func (lm *LatencyMonitor) sendMeasurementToGateway(measurement *LatencyMeasurement) {
	msg := GatewayMessage{
		Type:      "site_latency",
		AgentID:   lm.agent.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"server_id":               measurement.GatewayID,
			"hostname":                measurement.Hostname,
			"latency_ms":              measurement.LatencyMS,
			"min_latency_ms":          measurement.MinLatencyMS,
			"max_latency_ms":          measurement.MaxLatencyMS,
			"avg_latency_ms":          measurement.AvgLatencyMS,
			"jitter_ms":               measurement.JitterMS,
			"packet_loss_percent":     measurement.PacketLossPercent,
			"packets_sent":            measurement.PacketsSent,
			"packets_received":        measurement.PacketsReceived,
			"measurement_type":        measurement.MeasurementType,
			"measurement_duration_ms": measurement.MeasurementDurationMS,
			"measurement_success":     measurement.MeasurementSuccess,
			"error_message":           measurement.ErrorMessage,
			"server_endpoint":         measurement.GatewayEndpoint,
			"protocol":                measurement.Protocol,
		},
	}

	// Send via agent's SendMessage method
	if err := lm.agent.SendMessage(msg); err != nil {
		logger.Error("Failed to send latency measurement to gateway: %v", err)
	}
}

// PingResult represents parsed ping output
type PingResult struct {
	Success      bool
	Min          float64
	Avg          float64
	Max          float64
	Received     int
	PacketLoss   float64
	ErrorMessage string
}

// parsePingOutput parses ping command output (Linux format)
func parsePingOutput(output string) *PingResult {
	result := &PingResult{Success: false}

	lines := strings.Split(output, "\n")

	// Find statistics line
	for _, line := range lines {
		// Parse packet statistics: "4 packets transmitted, 4 received, 0% packet loss"
		if strings.Contains(line, "packets transmitted") || strings.Contains(line, "Packets: Sent") {
			fields := strings.Fields(line)
			for i, field := range fields {
				if field == "transmitted," && i+1 < len(fields) {
					// Linux format: "4 packets transmitted, 4 received"
					// fields[i+1] is the number of received packets (e.g., "4")
					result.Received, _ = strconv.Atoi(strings.TrimSuffix(fields[i+1], ","))
				}
				if field == "Sent" && i+3 < len(fields) {
					// Windows format: "Packets: Sent = 4, Received = 4"
					result.Received, _ = strconv.Atoi(strings.TrimSuffix(fields[i+3], ","))
				}
				if strings.Contains(field, "%") {
					// Parse packet loss percentage
					lossStr := strings.TrimSuffix(field, "%")
					result.PacketLoss, _ = strconv.ParseFloat(lossStr, 64)
				}
			}
		}

		// Parse RTT statistics: "rtt min/avg/max/mdev = 1.234/2.345/3.456/0.123 ms"
		if strings.Contains(line, "rtt") || strings.Contains(line, "min/avg/max") || strings.Contains(line, "Minimum") {
			if strings.Contains(line, "=") {
				// Linux format: "rtt min/avg/max/mdev = 1.234/2.345/3.456/0.123 ms"
				parts := strings.Split(line, "=")
				if len(parts) >= 2 {
					times := strings.TrimSpace(strings.Split(parts[1], "ms")[0])
					timeParts := strings.Split(times, "/")
					if len(timeParts) >= 3 {
						result.Min, _ = strconv.ParseFloat(timeParts[0], 64)
						result.Avg, _ = strconv.ParseFloat(timeParts[1], 64)
						result.Max, _ = strconv.ParseFloat(timeParts[2], 64)
						result.Success = true
					}
				}
			} else if strings.Contains(line, "Minimum") {
				// Windows format: Parse multiple lines for min/avg/max
				for j, l := range lines {
					if strings.Contains(l, "Minimum") && j+2 < len(lines) {
						// Extract values using regex-like parsing
						result.Min = extractLatencyValue(l, "Minimum")
						result.Max = extractLatencyValue(lines[j+1], "Maximum")
						result.Avg = extractLatencyValue(lines[j+2], "Average")
						result.Success = true
						break
					}
				}
			}
		}
	}

	if !result.Success {
		result.ErrorMessage = "failed to parse ping output"
	}

	return result
}

// extractLatencyValue extracts latency value from Windows ping output line
func extractLatencyValue(line string, keyword string) float64 {
	if strings.Contains(line, keyword) {
		parts := strings.Split(line, "=")
		if len(parts) >= 2 {
			valueStr := strings.TrimSpace(strings.Split(parts[1], "ms")[0])
			value, _ := strconv.ParseFloat(valueStr, 64)
			return value
		}
	}
	return 0
}

// Helper functions for slice operations
func averageFloat64(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func minFloat64(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	minVal := values[0]
	for _, v := range values {
		if v < minVal {
			minVal = v
		}
	}
	return minVal
}

func maxFloat64(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	maxVal := values[0]
	for _, v := range values {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}
