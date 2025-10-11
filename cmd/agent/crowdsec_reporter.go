package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// CrowdSecReporter handles periodic reporting of CrowdSec metrics and alerts
type CrowdSecReporter struct {
	agent          *WebSocketAgent
	gatewayBaseURL string // e.g., "https://gateway.privycs.local:8090"
	agentID        string
	token          string
	stopCh         chan bool
	reportInterval time.Duration
}

// NewCrowdSecReporter creates a new CrowdSec reporter
func NewCrowdSecReporter(agent *WebSocketAgent, gatewayBaseURL, agentID, token string, reportInterval time.Duration) *CrowdSecReporter {
	return &CrowdSecReporter{
		agent:          agent,
		gatewayBaseURL: strings.TrimSuffix(gatewayBaseURL, "/"),
		agentID:        agentID,
		token:          token,
		stopCh:         make(chan bool),
		reportInterval: reportInterval,
	}
}

// Start starts the CrowdSec reporter
func (r *CrowdSecReporter) Start() {
	log.Printf("[INFO] CrowdSec Reporter: Starting (interval: %v)", r.reportInterval)

	// Report immediately on startup
	go r.reportMetrics()
	go r.reportRecentAlerts()

	// Then report periodically
	ticker := time.NewTicker(r.reportInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			go r.reportMetrics()
			go r.reportRecentAlerts()
		case <-r.stopCh:
			log.Printf("[INFO] CrowdSec Reporter: Stopped")
			return
		}
	}
}

// Stop stops the CrowdSec reporter
func (r *CrowdSecReporter) Stop() {
	r.stopCh <- true
}

// reportMetrics collects and reports CrowdSec metrics to gateway
func (r *CrowdSecReporter) reportMetrics() {
	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		log.Printf("[DEBUG] CrowdSec Reporter: CrowdSec not installed, skipping metrics")
		return
	}

	log.Printf("[DEBUG] CrowdSec Reporter: Collecting metrics...")

	// Collect metrics
	metrics := r.collectMetrics()

	// Send metrics to gateway via HTTP POST
	url := fmt.Sprintf("%s/api/v1/agent/%s/crowdsec/metrics", r.gatewayBaseURL, r.agentID)

	jsonData, err := json.Marshal(metrics)
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to marshal metrics: %v", err)
		return
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to create request: %v", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", r.token))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to send metrics: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("[ERROR] CrowdSec Reporter: Gateway returned status %d", resp.StatusCode)
		return
	}

	log.Printf("[SUCCESS] CrowdSec Reporter: Metrics sent successfully")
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
	metrics["collections_count"] = r.getCollectionsCount()
	metrics["scenarios_count"] = r.getScenariosCount()

	// Get collections and scenarios full lists
	metrics["collections_list"] = r.getCollectionsList()
	metrics["scenarios_list"] = r.getScenariosList()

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

	// Get decisions from cscli
	cmd := exec.Command("sudo", "cscli", "decisions", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[DEBUG] CrowdSec Reporter: Failed to get decisions: %v", err)
		return counts
	}

	// Parse raw output
	// Format: id,source,ip,reason,action,country,as,events_count,expiration,alert_id,simulated,created_at
	lines := strings.Split(string(output), "\n")

	totalCount := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "id,") {
			continue // Skip header and empty lines
		}

		totalCount++

		fields := strings.Split(line, ",")
		if len(fields) < 5 {
			continue
		}

		// Parse fields
		// source := fields[1]
		// ip := fields[2]
		reason := ""
		if len(fields) > 3 {
			reason = fields[3]
		}
		action := ""
		if len(fields) > 4 {
			action = fields[4]
		}

		// Count by action type
		switch action {
		case "ban":
			counts["active_bans"] = counts["active_bans"].(int) + 1
		case "captcha":
			counts["active_captchas"] = counts["active_captchas"].(int) + 1
		case "throttle":
			counts["active_throttles"] = counts["active_throttles"].(int) + 1
		}

		// Count by scenario
		reasonLower := strings.ToLower(reason)
		if strings.Contains(reasonLower, "ssh") || strings.Contains(reasonLower, "bruteforce") {
			counts["ssh_bruteforce"] = counts["ssh_bruteforce"].(int) + 1
		} else if strings.Contains(reasonLower, "http") && strings.Contains(reasonLower, "scan") {
			counts["http_scan"] = counts["http_scan"].(int) + 1
		} else if strings.Contains(reasonLower, "exploit") || strings.Contains(reasonLower, "cve") {
			counts["http_exploit"] = counts["http_exploit"].(int) + 1
		} else if reason != "" && reason != "manual" {
			counts["other_scenarios"] = counts["other_scenarios"].(int) + 1
		}

		// Count by origin (this is a heuristic based on reason field)
		if strings.Contains(reasonLower, "manual") {
			counts["manual_decisions"] = counts["manual_decisions"].(int) + 1
		} else if strings.Contains(reasonLower, "capi") || strings.Contains(reasonLower, "community") {
			counts["capi_decisions"] = counts["capi_decisions"].(int) + 1
		} else if strings.Contains(reasonLower, "list") {
			counts["list_decisions"] = counts["list_decisions"].(int) + 1
		} else {
			counts["crowdsec_decisions"] = counts["crowdsec_decisions"].(int) + 1
		}
	}

	counts["total_decisions"] = totalCount

	return counts
}

// reportAlert reports a CrowdSec alert to gateway
func (r *CrowdSecReporter) reportAlert(alert map[string]interface{}) {
	// Send alert to gateway via HTTP POST
	url := fmt.Sprintf("%s/api/v1/agent/%s/crowdsec/alert", r.gatewayBaseURL, r.agentID)

	jsonData, err := json.Marshal(alert)
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to marshal alert: %v", err)
		return
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to create alert request: %v", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", r.token))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to send alert: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("[ERROR] CrowdSec Reporter: Gateway returned status %d for alert", resp.StatusCode)
		return
	}

	log.Printf("[SUCCESS] CrowdSec Reporter: Alert sent successfully")
}

// reportDecision reports a CrowdSec decision to gateway
func (r *CrowdSecReporter) reportDecision(decision map[string]interface{}) {
	// Send decision to gateway via HTTP POST
	url := fmt.Sprintf("%s/api/v1/agent/%s/crowdsec/decision", r.gatewayBaseURL, r.agentID)

	jsonData, err := json.Marshal(decision)
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to marshal decision: %v", err)
		return
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to create decision request: %v", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", r.token))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to send decision: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("[ERROR] CrowdSec Reporter: Gateway returned status %d for decision", resp.StatusCode)
		return
	}

	log.Printf("[SUCCESS] CrowdSec Reporter: Decision sent successfully")
}

// reportRecentAlerts collects recent CrowdSec alerts and reports them to gateway
func (r *CrowdSecReporter) reportRecentAlerts() {
	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		log.Printf("[DEBUG] CrowdSec Reporter: CrowdSec not installed, skipping alerts")
		return
	}

	log.Printf("[DEBUG] CrowdSec Reporter: Collecting recent alerts...")

	// Get alerts from last hour in JSON format
	cmd := exec.Command("sudo", "cscli", "alerts", "list", "-o", "json", "--limit", "100")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[DEBUG] CrowdSec Reporter: Failed to get alerts: %v", err)
		return
	}

	// Parse JSON output
	var alerts []map[string]interface{}
	if err := json.Unmarshal(output, &alerts); err != nil {
		log.Printf("[ERROR] CrowdSec Reporter: Failed to parse alerts JSON: %v", err)
		return
	}

	log.Printf("[INFO] CrowdSec Reporter: Found %d alerts", len(alerts))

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
		log.Printf("[SUCCESS] CrowdSec Reporter: Reported %d alerts to gateway", alertCount)
	}
}

// monitorNewDecisions monitors for new CrowdSec decisions and reports them
func (r *CrowdSecReporter) monitorNewDecisions() {
	// This is a placeholder for future implementation
	// Would need to poll cscli decisions list and compare with previous state
	// Or use CrowdSec's webhook feature to get real-time notifications

	log.Printf("[INFO] CrowdSec Reporter: Decision monitoring not yet implemented")
}

// getCollectionsCount counts installed CrowdSec collections
func (r *CrowdSecReporter) getCollectionsCount() int {
	cmd := exec.Command("sudo", "cscli", "collections", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[DEBUG] CrowdSec Reporter: Failed to get collections: %v", err)
		return 0
	}

	lines := strings.Split(string(output), "\n")
	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and header
		if line == "" || strings.HasPrefix(line, "name,") {
			continue
		}
		count++
	}
	return count
}

// getCollectionsList returns full list of installed CrowdSec collections
func (r *CrowdSecReporter) getCollectionsList() []map[string]interface{} {
	cmd := exec.Command("sudo", "cscli", "collections", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[DEBUG] CrowdSec Reporter: Failed to get collections list: %v", err)
		return []map[string]interface{}{}
	}

	lines := strings.Split(string(output), "\n")
	var collections []map[string]interface{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and header
		if line == "" || strings.HasPrefix(line, "name,") {
			continue
		}

		// Parse CSV format: name,status,version,description
		fields := strings.SplitN(line, ",", 4)
		if len(fields) >= 4 {
			collection := map[string]interface{}{
				"name":        fields[0],
				"status":      fields[1],
				"version":     fields[2],
				"description": fields[3],
			}
			collections = append(collections, collection)
		}
	}

	return collections
}

// getScenariosCount counts installed CrowdSec scenarios
func (r *CrowdSecReporter) getScenariosCount() int {
	cmd := exec.Command("sudo", "cscli", "scenarios", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[DEBUG] CrowdSec Reporter: Failed to get scenarios: %v", err)
		return 0
	}

	lines := strings.Split(string(output), "\n")
	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and header
		if line == "" || strings.HasPrefix(line, "name,") {
			continue
		}
		count++
	}
	return count
}

// getScenariosList returns full list of installed CrowdSec scenarios
func (r *CrowdSecReporter) getScenariosList() []map[string]interface{} {
	cmd := exec.Command("sudo", "cscli", "scenarios", "list", "-o", "raw")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[DEBUG] CrowdSec Reporter: Failed to get scenarios list: %v", err)
		return []map[string]interface{}{}
	}

	lines := strings.Split(string(output), "\n")
	var scenarios []map[string]interface{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and header
		if line == "" || strings.HasPrefix(line, "name,") {
			continue
		}

		// Parse CSV format: name,status,version,description
		fields := strings.SplitN(line, ",", 4)
		if len(fields) >= 4 {
			scenario := map[string]interface{}{
				"name":        fields[0],
				"status":      fields[1],
				"version":     fields[2],
				"description": fields[3],
			}
			scenarios = append(scenarios, scenario)
		}
	}

	return scenarios
}

// parseInt safely parses an integer from interface{}
func parseInt(val interface{}) int {
	switch v := val.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		i, _ := strconv.Atoi(v)
		return i
	default:
		return 0
	}
}
