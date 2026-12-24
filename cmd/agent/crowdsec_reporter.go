package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// CrowdSecReporter handles periodic reporting of CrowdSec metrics and alerts via WebSocket
type CrowdSecReporter struct {
	agent            *WebSocketAgent
	agentID          string
	stopCh           chan bool
	configChangeCh   chan time.Duration // Notifies when config interval changes
	reportInterval   time.Duration
	lastDecisionSync time.Time
	knownDecisions   map[string]bool // Track decision IDs we've already reported
}

// NewCrowdSecReporter creates a new CrowdSec reporter
func NewCrowdSecReporter(agent *WebSocketAgent, agentID string, reportInterval time.Duration) *CrowdSecReporter {
	return &CrowdSecReporter{
		agent:            agent,
		agentID:          agentID,
		stopCh:           make(chan bool),
		configChangeCh:   make(chan time.Duration, 1), // Buffered channel for config changes
		reportInterval:   reportInterval,
		lastDecisionSync: time.Time{}, // Zero time
		knownDecisions:   make(map[string]bool),
	}
}

// Start starts the CrowdSec reporter
func (r *CrowdSecReporter) Start() {
	logger.Info("CrowdSec Reporter: Starting (interval: %v)", r.reportInterval)

	// Report immediately on startup
	go r.reportMetrics()
	go r.reportRecentAlerts()
	go r.syncDecisions()

	// Create ticker with current interval
	ticker := time.NewTicker(r.reportInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			go r.reportMetrics()
			go r.reportRecentAlerts()
			go r.syncDecisions()
		case newInterval := <-r.configChangeCh:
			// Runtime config changed - restart ticker with new interval
			logger.Info("CrowdSec Reporter: Config changed - updating interval from %v to %v", r.reportInterval, newInterval)
			r.reportInterval = newInterval
			ticker.Stop()
			ticker = time.NewTicker(newInterval)
			logger.Info("CrowdSec Reporter: Now using %v interval", newInterval)
		case <-r.stopCh:
			logger.Info("CrowdSec Reporter: Stopped")
			return
		}
	}
}

// Stop stops the CrowdSec reporter
func (r *CrowdSecReporter) Stop() {
	r.stopCh <- true
}

// UpdateInterval notifies the reporter that the reporting interval has changed
func (r *CrowdSecReporter) UpdateInterval(newInterval time.Duration) {
	select {
	case r.configChangeCh <- newInterval:
		logger.Debug("CrowdSec Reporter: Sent interval update notification (%v)", newInterval)
	default:
		// Channel buffer full, config change already pending
		logger.Debug("CrowdSec Reporter: Config change already pending")
	}
}

// reportMetrics collects and reports CrowdSec metrics to gateway via WebSocket.
// Always sends a status update even if not installed, so the gateway DB stays current.
func (r *CrowdSecReporter) reportMetrics() {
	installed := isCrowdSecInstalled()
	if !installed {
		// Send not-installed status so gateway knows
		msg := GatewayMessage{
			Type:      "crowdsec_metrics",
			AgentID:   r.agentID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"installed":    false,
				"collections":  0,
				"scenarios":    0,
				"bouncers":     0,
				"active_bans":  0,
				"total_alerts": 0,
			},
		}
		if err := r.agent.SendMessage(msg); err != nil {
			logger.Debug("CrowdSec Reporter: Failed to send not-installed status: %v", err)
		}
		return
	}

	logger.Debug("CrowdSec Reporter: Collecting metrics...")

	// Collect metrics
	metrics := r.collectMetrics()
	metrics["installed"] = true

	// Send metrics to gateway via WebSocket
	msg := GatewayMessage{
		Type:      "crowdsec_metrics",
		AgentID:   r.agentID,
		Timestamp: time.Now(),
		Data:      metrics,
	}

	if err := r.agent.SendMessage(msg); err != nil {
		logger.Error("CrowdSec Reporter: Failed to send metrics via WebSocket: %v", err)
		return
	}

	logger.Info("CrowdSec Reporter: Metrics sent successfully via WebSocket")
}

// collectMetrics collects current CrowdSec metrics
func (r *CrowdSecReporter) collectMetrics() map[string]interface{} {
	metrics := map[string]interface{}{
		"agent_id":          r.agentID,
		"time":              time.Now().Format(time.RFC3339),
		"service_running":   getCrowdSecServiceStatus(),
		"bouncer_installed": isCrowdSecInstalled(),
		"bouncer_mode":      getCrowdSecBouncerMode(),
	}

	// Get decision counts
	decisionCounts := r.getDecisionCounts()
	for key, value := range decisionCounts {
		metrics[key] = value
	}

	// Get ipset sizes (only if in ipset mode)
	if getCrowdSecBouncerMode() == "ipset" {
		metrics["ipset_size_v4"] = getIPSetSize("crowdsec-blacklists")
		metrics["ipset_size_v6"] = getIPSetSize("crowdsec6-blacklists")
	} else {
		metrics["ipset_size_v4"] = 0
		metrics["ipset_size_v6"] = 0
	}

	// Get collections and scenarios counts
	metrics["collections_count"] = getCollectionsCount()
	metrics["scenarios_count"] = getScenariosCount()

	// Get collections and scenarios full lists
	metrics["collections_list"] = getCollectionsList()
	metrics["scenarios_list"] = getScenariosList()

	return metrics
}

// getDecisionCounts gets counts of different decision types and scenarios
func (r *CrowdSecReporter) getDecisionCounts() map[string]interface{} {
	counts := map[string]interface{}{
		"total_decisions":    0,
		"active_bans":        0,
		"active_captchas":    0,
		"active_throttles":   0,
		"crowdsec_decisions": 0,
		"manual_decisions":   0,
		"capi_decisions":     0,
		"list_decisions":     0,
		"ssh_bruteforce":     0,
		"http_scan":          0,
		"http_exploit":       0,
		"other_scenarios":    0,
	}

	// Get decisions from cscli (--limit 0 removes the 100 decision default limit)
	cmd := execCommand("cscli", "decisions", "list", "-o", "raw", "--limit", "0")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Debug("CrowdSec Reporter: Failed to get decisions: %v", err)
		return counts
	}

	// Parse CSV output using proper CSV parser (handles quoted fields with commas)
	// Format: id,source,ip,reason,action,country,as,events_count,expiration,simulated,alert_id
	reader := csv.NewReader(strings.NewReader(string(output)))
	records, err := reader.ReadAll()
	if err != nil {
		logger.Error("CrowdSec Reporter: Failed to parse CSV output: %v", err)
		return counts
	}

	totalCount := 0
	crowdsecOnlyCount := 0 // Count only decisions from CrowdSec (not Suricata/manual)

	for i, record := range records {
		// Skip header row
		if i == 0 {
			continue
		}

		// Validate record has enough fields
		// Expected fields: id,source,ip,reason,action,country,as,events_count,expiration,simulated,alert_id
		if len(record) < 5 {
			continue
		}

		totalCount++

		// Extract fields using correct indices
		source := record[1] // Field 1: source (crowdsec, cscli, capi, etc.)
		reason := record[3] // Field 3: reason
		action := record[4] // Field 4: action (ban/captcha/throttle)

		// Determine if this is a CrowdSec-only decision (exclude Suricata and manual bans)
		reasonLower := strings.ToLower(reason)
		isCrowdSecOnly := (source == "crowdsec") ||
			(source == "capi") ||
			(source == "list" && !strings.Contains(reasonLower, "suricata"))

		// Skip Suricata bans from CrowdSec-specific counts
		isSuricataBan := strings.Contains(reasonLower, "suricata")

		// Count by action type (only for CrowdSec decisions, not Suricata)
		if isCrowdSecOnly && !isSuricataBan {
			switch action {
			case "ban":
				counts["active_bans"] = counts["active_bans"].(int) + 1
			case "captcha":
				counts["active_captchas"] = counts["active_captchas"].(int) + 1
			case "throttle":
				counts["active_throttles"] = counts["active_throttles"].(int) + 1
			}
		}

		// Count by scenario (only for CrowdSec decisions, not Suricata)
		if isCrowdSecOnly && !isSuricataBan {
			switch {
			case strings.Contains(reasonLower, "ssh") || strings.Contains(reasonLower, "bruteforce"):
				counts["ssh_bruteforce"] = counts["ssh_bruteforce"].(int) + 1
			case strings.Contains(reasonLower, "http") && strings.Contains(reasonLower, "scan"):
				counts["http_scan"] = counts["http_scan"].(int) + 1
			case strings.Contains(reasonLower, "exploit") || strings.Contains(reasonLower, "cve"):
				counts["http_exploit"] = counts["http_exploit"].(int) + 1
			case reason != "" && reason != "manual":
				counts["other_scenarios"] = counts["other_scenarios"].(int) + 1
			}
		}

		// Count by origin (use actual source field, not heuristics)
		// Skip Suricata bans - they're counted in suricata_metrics
		if isSuricataBan {
			continue
		}

		// Count decisions by source
		switch source {
		case "crowdsec":
			counts["crowdsec_decisions"] = counts["crowdsec_decisions"].(int) + 1
			crowdsecOnlyCount++
		case "cscli":
			// Manual bans via cscli (Suricata bans already filtered out above)
			counts["manual_decisions"] = counts["manual_decisions"].(int) + 1
		case "capi":
			counts["capi_decisions"] = counts["capi_decisions"].(int) + 1
			crowdsecOnlyCount++
		case "list":
			counts["list_decisions"] = counts["list_decisions"].(int) + 1
			crowdsecOnlyCount++
		default:
			// Unknown source - count as other CrowdSec decision
			counts["crowdsec_decisions"] = counts["crowdsec_decisions"].(int) + 1
			crowdsecOnlyCount++
		}
	}

	// Use CrowdSec-only count for total_decisions (exclude Suricata bans)
	// Suricata bans are counted separately in suricata_metrics
	counts["total_decisions"] = crowdsecOnlyCount

	logger.Debug("CrowdSec Reporter: Decision counts - total_all=%d, crowdsec_only=%d, active_bans=%d, ssh=%d, http_exploit=%d",
		totalCount, crowdsecOnlyCount, counts["active_bans"], counts["ssh_bruteforce"], counts["http_exploit"])

	return counts
}

// reportAlert reports a CrowdSec alert to gateway
func (r *CrowdSecReporter) reportAlert(alert map[string]interface{}) {
	// Send alert to gateway via WebSocket
	msg := GatewayMessage{
		Type:      "crowdsec_alert",
		AgentID:   r.agentID,
		Timestamp: time.Now(),
		Data:      alert,
	}

	if err := r.agent.SendMessage(msg); err != nil {
		logger.Error("CrowdSec Reporter: Failed to send alert via WebSocket: %v", err)
		return
	}

	logger.Info("CrowdSec Reporter: Alert sent successfully via WebSocket")
}

// reportRecentAlerts collects recent CrowdSec alerts and reports them to gateway
func (r *CrowdSecReporter) reportRecentAlerts() {
	if !isCrowdSecInstalled() {
		return // No alerts to report if not installed (metrics handler sends installed=false)
	}

	logger.Debug("CrowdSec Reporter: Collecting recent alerts...")

	// Get alerts from last hour in JSON format
	cmd := execCommand("cscli", "alerts", "list", "-o", "json", "--limit", "100")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Debug("CrowdSec Reporter: Failed to get alerts: %v", err)
		return
	}

	// Parse JSON output
	var alerts []map[string]interface{}
	if err := json.Unmarshal(output, &alerts); err != nil {
		logger.Error("CrowdSec Reporter: Failed to parse alerts JSON: %v", err)
		return
	}

	logger.Info("CrowdSec Reporter: Found %d alerts", len(alerts))

	// Report each alert to gateway
	alertCount := 0
	for _, alert := range alerts {
		// Add agent_id to alert
		alert["agent_id"] = r.agentID

		// Report to gateway
		r.reportAlert(alert)
		alertCount++
	}

	if alertCount > 0 {
		logger.Info("CrowdSec Reporter: Reported %d alerts to gateway", alertCount)
	}
}

// canonicalDecisionIP returns an IP in its canonical text form. cscli
// reports IPv6 decisions fully expanded (2001:0470:0001:...) while ipset
// lists them compressed (2001:470:1:...): with two forms the ipset pass did
// not recognise a decision's IP, reported it a second time as a
// community-blocklist entry without decision id, and that copy overwrote the
// real decision on the gateway. The same goes for ranges. Other values (a
// country, an AS) are returned unchanged.
func canonicalDecisionIP(v string) string {
	if ip := net.ParseIP(v); ip != nil {
		return ip.String()
	}
	if _, network, err := net.ParseCIDR(v); err == nil {
		return network.String()
	}
	return v
}

// getIPsFromIPSet reads all IPs from ipset (both IPv4 and IPv6)
// Returns map of IP -> timeout (seconds remaining)
func (r *CrowdSecReporter) getIPsFromIPSet() map[string]int {
	ipsFromIPSet := make(map[string]int)

	// Read IPv4 ipset
	cmd := execCommand("ipset", "list", "crowdsec-blacklists")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Warning("CrowdSec Reporter: Failed to read ipset crowdsec-blacklists: %v", err)
	} else {
		// Parse ipset output: "IP timeout SECONDS"
		lines := strings.Split(string(output), "\n")
		inMembers := false
		for _, line := range lines {
			if strings.HasPrefix(line, "Members:") {
				inMembers = true
				continue
			}
			if !inMembers || line == "" {
				continue
			}
			// Parse line: "1.2.3.4 timeout 12345"
			parts := strings.Fields(line)
			if len(parts) >= 3 && parts[1] == "timeout" {
				ip := canonicalDecisionIP(parts[0])
				timeout, _ := strconv.Atoi(parts[2])
				ipsFromIPSet[ip] = timeout
			}
		}
	}

	// Read IPv6 ipset
	cmd = execCommand("ipset", "list", "crowdsec6-blacklists")
	output, err = cmd.CombinedOutput()
	if err != nil {
		logger.Warning("CrowdSec Reporter: Failed to read ipset crowdsec6-blacklists: %v", err)
	} else {
		// Parse ipset output
		lines := strings.Split(string(output), "\n")
		inMembers := false
		for _, line := range lines {
			if strings.HasPrefix(line, "Members:") {
				inMembers = true
				continue
			}
			if !inMembers || line == "" {
				continue
			}
			// Parse line: "2001:db8::1 timeout 12345"
			parts := strings.Fields(line)
			if len(parts) >= 3 && parts[1] == "timeout" {
				ip := canonicalDecisionIP(parts[0])
				timeout, _ := strconv.Atoi(parts[2])
				ipsFromIPSet[ip] = timeout
			}
		}
	}

	logger.Debug("CrowdSec Reporter: Read %d IPs from ipset", len(ipsFromIPSet))
	return ipsFromIPSet
}

func (r *CrowdSecReporter) syncDecisions() {
	logger.Debug("CrowdSec Reporter: Starting full sync of decisions with gateway")

	// Get all IPs from ipset (community blocklists + decisions)
	ipsetIPs := r.getIPsFromIPSet()

	// Get all active decisions from CrowdSec (--limit 0 removes the 100 decision default limit)
	cmd := execCommand("cscli", "decisions", "list", "-o", "json", "--limit", "0")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("CrowdSec Reporter: Failed to get decisions: %v", err)
		return
	}

	// Parse JSON output
	var decisionsData []map[string]interface{}
	if err := json.Unmarshal(output, &decisionsData); err != nil {
		logger.Error("CrowdSec Reporter: Failed to parse decisions JSON: %v", err)
		return
	}

	logger.Debug("CrowdSec Reporter: Found %d decision entries from cscli", len(decisionsData))

	// Collect ALL active decisions for full sync
	allDecisions := []map[string]interface{}{}
	currentDecisionIPs := make(map[string]bool)

	// Process each decision entry (each can contain multiple sub-decisions)
	for _, entry := range decisionsData {
		// Each entry has a "decisions" array
		decisions, ok := entry["decisions"].([]interface{})
		if !ok || len(decisions) == 0 {
			continue
		}

		// Process each sub-decision
		for _, decisionInterface := range decisions {
			decision, ok := decisionInterface.(map[string]interface{})
			if !ok {
				continue
			}

			// Extract decision data
			decisionIDFloat, ok := decision["id"].(float64)
			if !ok {
				continue
			}
			decisionID := fmt.Sprintf("%d", int64(decisionIDFloat))

			ipAddress := ""
			if val, ok := decision["value"].(string); ok {
				ipAddress = canonicalDecisionIP(val)
				currentDecisionIPs[ipAddress] = true
			}

			decisionType := "ban"
			if val, ok := decision["type"].(string); ok {
				decisionType = val
			}

			origin := "crowdsec"
			if val, ok := decision["origin"].(string); ok {
				origin = val
			}

			scenario := ""
			if val, ok := decision["scenario"].(string); ok {
				scenario = val
			}

			scope := "Ip"
			if val, ok := decision["scope"].(string); ok {
				scope = val
			}

			duration := ""
			if val, ok := decision["duration"].(string); ok {
				duration = val
			}

			// Calculate expiry time
			var expiresAt *time.Time
			if duration != "" && duration != "0s" {
				parsedDuration, err := time.ParseDuration(duration)
				if err == nil {
					expiry := time.Now().Add(parsedDuration)
					expiresAt = &expiry
				}
			}

			// Create decision payload
			payload := map[string]interface{}{
				"decision_id":   decisionID,
				"ip_address":    ipAddress,
				"decision_type": decisionType,
				"origin":        origin,
				"scenario":      scenario,
				"scope":         scope,
				"value":         ipAddress,
				"duration":      duration,
				"is_active":     true,
			}

			if expiresAt != nil {
				payload["expires_at"] = expiresAt.Format(time.RFC3339)
			}

			allDecisions = append(allDecisions, payload)
		}
	}

	// Count decisions from CrowdSec API
	apiDecisionCount := len(allDecisions)

	// Now add IPs that are ONLY in ipset (community blocklists that bypass the decisions API)
	ipsetOnlyCount := 0
	for ip, timeout := range ipsetIPs {
		// Skip if already processed from CrowdSec API
		if currentDecisionIPs[ip] {
			continue
		}

		// Calculate expires_at from timeout
		var expiresAt *time.Time
		if timeout > 0 {
			expiry := time.Now().Add(time.Duration(timeout) * time.Second)
			expiresAt = &expiry
		}

		// Create decision payload for community blocklist IP
		// These IPs are from CrowdSec community blocklists, not from local detections
		payload := map[string]interface{}{
			"decision_id":   "", // No decision_id for community blocklists
			"ip_address":    ip,
			"decision_type": "ban",
			"origin":        "crowdsec",                     // Community blocklist = crowdsec origin
			"scenario":      "crowdsec/community-blocklist", // Generic scenario for community IPs
			"scope":         "Ip",
			"value":         ip,
			"duration":      fmt.Sprintf("%ds", timeout),
			"is_active":     true,
		}

		if expiresAt != nil {
			payload["expires_at"] = expiresAt.Format(time.RFC3339)
		}

		allDecisions = append(allDecisions, payload)
		ipsetOnlyCount++
	}

	logger.Debug("CrowdSec Reporter: Total decisions for sync: %d (API: %d, ipset-only: %d)",
		len(allDecisions), apiDecisionCount, ipsetOnlyCount)

	// Send full sync message to gateway (gateway will do reconciliation)
	fullSyncMsg := GatewayMessage{
		Type:      "crowdsec_decisions_full_sync",
		AgentID:   r.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"decisions": allDecisions,
			"total":     len(allDecisions),
		},
	}

	if err := r.agent.SendMessage(fullSyncMsg); err != nil {
		logger.Error("CrowdSec Reporter: Failed to send full sync via WebSocket: %v", err)
		return
	}

	logger.Info("CrowdSec Reporter: Full sync sent to gateway (%d total decisions: %d from API + %d community blocklist)",
		len(allDecisions), apiDecisionCount, ipsetOnlyCount)
	r.lastDecisionSync = time.Now()
}

// Helper functions in crowdsec_helpers.go
