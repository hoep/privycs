package main

import (
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// decisionFullSyncInterval is how often the complete decision list is read. It
// takes CrowdSec many seconds of CPU with tens of thousands of bans, so in
// between only what is new gets reported.
const decisionFullSyncInterval = 10 * time.Minute

const (
	recentAlertsLimit = "100"  // cheap: CrowdSec returns the newest alerts first
	manyAlertsLimit   = "1000" // when all of the recent ones are new
)

// CrowdSecReporter handles periodic reporting of CrowdSec metrics and alerts via WebSocket
type CrowdSecReporter struct {
	agent            *WebSocketAgent
	agentID          string
	stopCh           chan bool
	configChangeCh   chan time.Duration // Notifies when config interval changes
	reportInterval   time.Duration
	lastDecisionSync time.Time

	cycleMu     sync.Mutex             // one report at a time; guards the fields below
	lastAlertID int64                  // newest alert already reported
	counts      map[string]interface{} // decision counts of the last full list plus what came after

	activeDecisions atomic.Int64 // decisions on this host, -1 until a full list was read
}

// NewCrowdSecReporter creates a new CrowdSec reporter
func NewCrowdSecReporter(agent *WebSocketAgent, agentID string, reportInterval time.Duration) *CrowdSecReporter {
	r := &CrowdSecReporter{
		agent:            agent,
		agentID:          agentID,
		stopCh:           make(chan bool),
		configChangeCh:   make(chan time.Duration, 1), // Buffered channel for config changes
		reportInterval:   reportInterval,
		lastDecisionSync: time.Time{}, // Zero time
	}
	r.activeDecisions.Store(-1)
	return r
}

// Start starts the CrowdSec reporter
func (r *CrowdSecReporter) Start() {
	logger.Info("CrowdSec Reporter: Starting (interval: %v)", r.reportInterval)

	// Report immediately on startup
	go r.report(r.reportInterval)

	// Create ticker with current interval
	ticker := time.NewTicker(r.reportInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			go r.report(r.reportInterval)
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

// report sends what is new and, when due, the complete decision list. A report
// that is still running makes the next one skip its turn. interval is passed in
// because a configuration change can replace it meanwhile.
func (r *CrowdSecReporter) report(interval time.Duration) {
	if !r.cycleMu.TryLock() {
		logger.Debug("CrowdSec Reporter: Previous report still running, skipping this one")
		return
	}
	defer r.cycleMu.Unlock()

	if !r.agent.IsConnected() {
		// Nothing can be sent; the gateway gets the full state after a reconnect.
		r.lastDecisionSync = time.Time{}
		return
	}
	if !isCrowdSecInstalled() {
		r.sendNotInstalled()
		return
	}

	// Half an interval of slack, so that a tick that comes a moment early counts.
	full := time.Since(r.lastDecisionSync) >= decisionFullSyncInterval-interval/2
	r.reportRecentAlerts(full)
	if full {
		r.syncDecisions()
	}
	r.reportMetrics()
}

// ActiveDecisions returns the number of decisions on this host, false as long
// as the list has not been read.
func (r *CrowdSecReporter) ActiveDecisions() (int, bool) {
	n := r.activeDecisions.Load()
	return int(n), n >= 0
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

// sendNotInstalled tells the gateway that this host has no CrowdSec, so its
// status stays current.
func (r *CrowdSecReporter) sendNotInstalled() {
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
}

// reportMetrics collects and reports CrowdSec metrics to gateway via WebSocket.
func (r *CrowdSecReporter) reportMetrics() {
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
		logNotSent(logger.Error, "CrowdSec Reporter: Failed to send metrics via WebSocket: %v", err)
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
	if r.counts == nil {
		r.counts = newDecisionCounts()
	}
	for key, value := range r.counts {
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

// newDecisionCounts returns the counters of the metrics message, all zero.
func newDecisionCounts() map[string]interface{} {
	return map[string]interface{}{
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
}

// countDecision adds one decision to counts. Bans that Suricata caused are
// left out: they are counted in the Suricata metrics.
func countDecision(counts map[string]interface{}, source, reason, action string) {
	add := func(key string) { counts[key] = counts[key].(int) + 1 }
	source = strings.ToLower(source)
	reasonLower := strings.ToLower(reason)
	if strings.Contains(reasonLower, "suricata") {
		return
	}

	switch source {
	case "cscli":
		// Bans made by hand on the command line; not part of the total
		add("manual_decisions")
	case "capi":
		add("capi_decisions")
		add("total_decisions")
	case "list", "lists":
		add("list_decisions")
		add("total_decisions")
	default:
		add("crowdsec_decisions")
		add("total_decisions")
	}

	if source != "crowdsec" && source != "capi" && source != "list" && source != "lists" {
		return
	}
	switch action {
	case "ban":
		add("active_bans")
	case "captcha":
		add("active_captchas")
	case "throttle":
		add("active_throttles")
	}
	switch {
	case strings.Contains(reasonLower, "ssh") || strings.Contains(reasonLower, "bruteforce"):
		add("ssh_bruteforce")
	case strings.Contains(reasonLower, "http") && strings.Contains(reasonLower, "scan"):
		add("http_scan")
	case strings.Contains(reasonLower, "exploit") || strings.Contains(reasonLower, "cve"):
		add("http_exploit")
	case reason != "" && reason != "manual":
		add("other_scenarios")
	}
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
		logNotSent(logger.Error, "CrowdSec Reporter: Failed to send alert via WebSocket: %v", err)
		return
	}

	logger.Debug("CrowdSec Reporter: Alert sent successfully via WebSocket")
}

// listAlerts returns the newest alerts of CrowdSec, each with its decisions.
func listAlerts(limit string) ([]map[string]interface{}, error) {
	output, err := execCommand("cscli", "alerts", "list", "-o", "json", "--limit", limit).Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts: %w", err)
	}
	var alerts []map[string]interface{}
	if err := json.Unmarshal(output, &alerts); err != nil {
		return nil, fmt.Errorf("failed to parse alerts JSON: %w", err)
	}
	return alerts, nil
}

// newestAndOldestAlert returns the highest and the lowest alert id.
func newestAndOldestAlert(alerts []map[string]interface{}) (newest, oldest int64) {
	for _, alert := range alerts {
		id := alertID(alert)
		if id > newest {
			newest = id
		}
		if oldest == 0 || id < oldest {
			oldest = id
		}
	}
	return newest, oldest
}

func alertID(alert map[string]interface{}) int64 {
	id, _ := alert["id"].(float64)
	return int64(id)
}

// reportRecentAlerts sends the alerts CrowdSec raised since the last report,
// and the bans that came with them. With all set, the known ones of the last
// alerts go out again: a message can be lost with the connection, and the
// gateway ignores what it has.
func (r *CrowdSecReporter) reportRecentAlerts(all bool) {
	alerts, err := listAlerts(recentAlertsLimit)
	if err != nil {
		logger.Warning("CrowdSec Reporter: %v", err)
		return
	}
	newest, oldest := newestAndOldestAlert(alerts)
	if newest < r.lastAlertID {
		r.lastAlertID = 0 // the CrowdSec database was set up anew
	}
	if r.lastAlertID > 0 && oldest > r.lastAlertID+1 && strconv.Itoa(len(alerts)) == recentAlertsLimit {
		if more, err := listAlerts(manyAlertsLimit); err == nil {
			alerts = more
			newest, _ = newestAndOldestAlert(alerts)
		}
	}

	sent := 0
	for _, alert := range alerts {
		isNew := alertID(alert) > r.lastAlertID
		if !isNew && !all {
			continue
		}
		alert["agent_id"] = r.agentID
		r.reportAlert(alert)
		sent++
		// Before the first full list there is nothing to add to.
		if isNew && r.lastAlertID > 0 {
			r.reportNewDecisions(alert)
		}
	}
	if newest > r.lastAlertID {
		r.lastAlertID = newest
	}
	if sent > 0 {
		logger.Info("CrowdSec Reporter: Reported %d alerts to gateway", sent)
	}
}

// reportNewDecisions sends the bans CrowdSec itself decided on for an alert.
// Bans of the gateway (Suricata, by hand) are known there already.
func (r *CrowdSecReporter) reportNewDecisions(alert map[string]interface{}) {
	for _, payload := range decisionPayloads(alert) {
		if n := r.activeDecisions.Load(); n >= 0 {
			r.activeDecisions.Store(n + 1)
		}
		if r.counts != nil {
			countDecision(r.counts, payload["origin"].(string), payload["scenario"].(string), payload["decision_type"].(string))
		}
		// Bans of a country or an AS have no address to show.
		scope := strings.ToLower(payload["scope"].(string))
		if payload["origin"] != "crowdsec" || (scope != "ip" && scope != "range") {
			continue
		}
		msg := GatewayMessage{
			Type:      "crowdsec_decision",
			AgentID:   r.agentID,
			Timestamp: time.Now(),
			Data:      payload,
		}
		if err := r.agent.SendMessage(msg); err != nil {
			logger.Error("CrowdSec Reporter: Failed to send decision via WebSocket: %v", err)
			return
		}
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

// decisionPayloads returns the decisions of an alert the way the gateway
// expects them.
func decisionPayloads(alert map[string]interface{}) []map[string]interface{} {
	decisions, _ := alert["decisions"].([]interface{})
	payloads := make([]map[string]interface{}, 0, len(decisions))
	text := func(decision map[string]interface{}, key, fallback string) string {
		if val, ok := decision[key].(string); ok {
			return val
		}
		return fallback
	}
	for _, d := range decisions {
		decision, ok := d.(map[string]interface{})
		if !ok {
			continue
		}
		id, ok := decision["id"].(float64)
		if !ok {
			continue
		}
		ip := canonicalDecisionIP(text(decision, "value", ""))
		duration := text(decision, "duration", "")
		payload := map[string]interface{}{
			"decision_id":   fmt.Sprintf("%d", int64(id)),
			"ip_address":    ip,
			"decision_type": text(decision, "type", "ban"),
			"origin":        text(decision, "origin", "crowdsec"),
			"scenario":      text(decision, "scenario", ""),
			"scope":         text(decision, "scope", "Ip"),
			"value":         ip,
			"duration":      duration,
			"is_active":     true,
		}
		if parsed, err := time.ParseDuration(duration); err == nil && parsed != 0 {
			payload["expires_at"] = time.Now().Add(parsed).Format(time.RFC3339)
		}
		payloads = append(payloads, payload)
	}
	return payloads
}

// syncDecisions sends the complete list of active decisions to the gateway.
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

	counts := newDecisionCounts()
	for _, entry := range decisionsData {
		for _, payload := range decisionPayloads(entry) {
			if ip := payload["ip_address"].(string); ip != "" {
				currentDecisionIPs[ip] = true
			}
			countDecision(counts, payload["origin"].(string), payload["scenario"].(string), payload["decision_type"].(string))
			allDecisions = append(allDecisions, payload)
		}
	}
	r.counts = counts
	r.activeDecisions.Store(int64(len(allDecisions)))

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
		logNotSent(logger.Error, "CrowdSec Reporter: Failed to send full sync via WebSocket: %v", err)
		return
	}

	logger.Info("CrowdSec Reporter: Full sync sent to gateway (%d total decisions: %d from API + %d community blocklist)",
		len(allDecisions), apiDecisionCount, ipsetOnlyCount)
	r.lastDecisionSync = time.Now()
}

// Helper functions in crowdsec_helpers.go
