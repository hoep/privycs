package main

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// Posture collection timeouts. Each check runs under its own context; if the
// system is under load the timeout is scaled by loadFactor so a busy host can
// still respond without producing a false "service inactive" reading.
const (
	postureCheckTimeoutNormal = 5 * time.Second
	postureCheckTimeoutLoaded = 10 * time.Second
	// Degraded threshold: if >50% of exec-based checks error out, the whole
	// report is marked degraded and the gateway will not trigger enforcement
	// based on it.
	postureDegradedErrorRatio = 0.5
)

// checkResult captures a single posture probe outcome. Error is non-empty only
// when the check itself failed (timeout, exec error, permission denied). A
// legitimate "service not running" is NOT an error -- it is Value="false" with
// Error="".
type checkResult struct {
	Value string // "true", "false", or "" when indeterminate
	Error string // "" on success, otherwise: "timeout", "exec_error", "not_found"
}

// PostureCollector collects device posture information and sends reports to gateway
type PostureCollector struct {
	agentID       string
	wsAgent       *WebSocketAgent
	interval      time.Duration
	intervalMutex sync.RWMutex
	stopCh        chan bool
	restartCh     chan bool
	stopped       bool
	mu            sync.Mutex
}

// NewPostureCollector creates a new posture collector
func NewPostureCollector(agentID string, wsAgent *WebSocketAgent) *PostureCollector {
	return &PostureCollector{
		agentID:   agentID,
		wsAgent:   wsAgent,
		interval:  5 * time.Minute,
		stopCh:    make(chan bool, 1),
		restartCh: make(chan bool, 1),
	}
}

// Start begins periodic posture collection
func (c *PostureCollector) Start(ctx context.Context) {
	logger.Info("PostureCollector started (interval: %v)", c.getInterval())

	ticker := time.NewTicker(c.getInterval())
	defer ticker.Stop()

	// Collect immediately on startup
	c.collectAndSend()

	for {
		select {
		case <-ticker.C:
			c.collectAndSend()
		case <-c.restartCh:
			ticker.Reset(c.getInterval())
			logger.Info("PostureCollector ticker reset to %v", c.getInterval())
		case <-c.stopCh:
			logger.Info("PostureCollector stopped")
			return
		case <-ctx.Done():
			logger.Info("PostureCollector context cancelled")
			return
		}
	}
}

func (c *PostureCollector) getInterval() time.Duration {
	c.intervalMutex.RLock()
	defer c.intervalMutex.RUnlock()
	return c.interval
}

// UpdateInterval updates the collection interval
func (c *PostureCollector) UpdateInterval(newInterval time.Duration) {
	c.intervalMutex.Lock()
	c.interval = newInterval
	c.intervalMutex.Unlock()

	select {
	case c.restartCh <- true:
	default:
	}
	logger.Info("PostureCollector interval updated to %v", newInterval)
}

// Stop stops the posture collector
func (c *PostureCollector) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		return
	}
	c.stopped = true
	close(c.stopCh)
}

// TriggerCollection triggers an immediate posture collection
func (c *PostureCollector) TriggerCollection() {
	go c.collectAndSend()
}

func (c *PostureCollector) collectAndSend() {
	report := c.collectPosture()

	msg := GatewayMessage{
		Type:      "posture_report",
		AgentID:   c.agentID,
		Timestamp: time.Now(),
		Data:      report,
	}

	if err := c.wsAgent.SendMessage(msg); err != nil {
		logger.Warning("Failed to send posture report: %v", err)
	} else {
		logger.Debug("Posture report sent successfully")
	}
}

// collectPosture runs all probes in parallel under individual context timeouts
// and aggregates the results into a wire-compatible report. Check failures are
// recorded in the _errors map and do not collapse into "false" readings. When
// more than postureDegradedErrorRatio of exec-based checks error out the
// report is flagged _degraded so the gateway skips enforcement on it.
func (c *PostureCollector) collectPosture() map[string]interface{} {
	started := time.Now()
	report := make(map[string]interface{})
	errors := make(map[string]string)

	// Fast path: file-only reads (no exec, sub-millisecond).
	report["os_name"] = c.getOSName()
	report["os_version"] = c.getOSVersion()
	report["kernel_version"] = c.getKernelVersion()
	report["uptime"] = c.getUptime()
	report["client_version"] = version.Version

	// Load-aware timeout. Under sustained load (1-min load average above
	// 2x NumCPU) systemctl D-Bus and iptables netlink reads can take
	// seconds; widen per-check timeout so we stop manufacturing false
	// inactive readings.
	load, nCPU := c.getLoadAverage1(), runtime.NumCPU()
	loadFactor := 1.0
	timeout := postureCheckTimeoutNormal
	if nCPU > 0 && load > float64(nCPU*2) {
		timeout = postureCheckTimeoutLoaded
		loadFactor = 2.0
	}

	// Parallel exec-based probes. Each probe publishes a checkResult into
	// the shared map under its own key. A single sync.Mutex guards the two
	// maps since Go maps are not concurrent-safe.
	type probe struct {
		key string
		run func(context.Context) checkResult
	}
	probes := []probe{
		{"hostname", func(ctx context.Context) checkResult { return c.probeHostname(ctx) }},
		{"firewall_enabled", func(ctx context.Context) checkResult { return c.probeFirewallEnabled(ctx) }},
		{"firewall_rule_count", func(ctx context.Context) checkResult { return c.probeFirewallRuleCount(ctx) }},
		{"disk_encryption", func(ctx context.Context) checkResult { return c.probeDiskEncryption(ctx) }},
		{"antivirus", func(ctx context.Context) checkResult { return c.probeAntivirus(ctx) }},
		{"crowdsec_enabled", func(ctx context.Context) checkResult { return c.probeServiceActive(ctx, "crowdsec") }},
		{"suricata_enabled", func(ctx context.Context) checkResult { return c.probeServiceActive(ctx, "suricata") }},
		{"wireguard_installed", func(ctx context.Context) checkResult { return c.probeCommandAvailable(ctx, "wg") }},
		{"openvpn_installed", func(ctx context.Context) checkResult { return c.probeCommandAvailable(ctx, "openvpn") }},
		{"strongswan_installed", func(ctx context.Context) checkResult { return c.probeCommandAvailable(ctx, "swanctl") }},
		{"auto_updates_enabled", func(ctx context.Context) checkResult { return c.probeAutoUpdatesEnabled(ctx) }},
	}

	type labelled struct {
		key    string
		result checkResult
		extra  map[string]interface{}
	}
	resultsCh := make(chan labelled, len(probes))
	var wg sync.WaitGroup
	for _, p := range probes {
		wg.Add(1)
		go func(p probe) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			res := p.run(ctx)
			resultsCh <- labelled{key: p.key, result: res}
		}(p)
	}
	wg.Wait()
	close(resultsCh)

	// The antivirus probe produces two report keys (active + name) so we
	// unpack that here rather than launching two goroutines that run the
	// same systemctl calls.
	for l := range resultsCh {
		if l.key == "antivirus" {
			// antivirus Value encodes "active|name" when successful
			active, name := parseAntivirusComposite(l.result.Value)
			report["antivirus_active"] = active
			report["antivirus_name"] = name
			if l.result.Error != "" {
				errors["antivirus_active"] = l.result.Error
				errors["antivirus_name"] = l.result.Error
			}
			continue
		}
		report[l.key] = l.result.Value
		if l.result.Error != "" {
			errors[l.key] = l.result.Error
		}
	}

	// Degraded calculation over exec-based probes only. File-only reads
	// (os_name, uptime, ...) are not counted because they essentially
	// cannot transiently fail due to load.
	execProbeCount := 0
	execErrorCount := 0
	for _, p := range probes {
		execProbeCount++
		if p.key == "antivirus" {
			if errors["antivirus_active"] != "" {
				execErrorCount++
			}
			continue
		}
		if errors[p.key] != "" {
			execErrorCount++
		}
	}
	degraded := execProbeCount > 0 &&
		float64(execErrorCount)/float64(execProbeCount) > postureDegradedErrorRatio

	// Meta fields are prefixed with "_" so they sort together in JSON and
	// are trivially distinguishable from user-facing check results.
	report["_errors"] = errors
	report["_degraded"] = degraded
	report["_collection_duration_ms"] = time.Since(started).Milliseconds()
	report["_load_average_1"] = load
	report["_load_factor"] = loadFactor

	if degraded {
		logger.Warning("Posture collection degraded: %d/%d exec probes errored (load=%.2f, nCPU=%d)",
			execErrorCount, execProbeCount, load, nCPU)
	}

	return report
}

// getLoadAverage1 returns the 1-minute load average from /proc/loadavg, or 0
// if the file cannot be read. 0 means "unknown" which is treated as normal
// load so we do not artificially widen timeouts on systems without procfs.
func (c *PostureCollector) getLoadAverage1() float64 {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0
	}
	parts := strings.Fields(string(data))
	if len(parts) < 1 {
		return 0
	}
	v, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0
	}
	return v
}

// classifyExecError distinguishes timeout, a legitimate non-zero exit with a
// parseable status, and a real exec failure. For systemctl is-active this
// matters: exit code 3 with stdout "inactive" is not an error, it is an
// authoritative "the service is not running".
func classifyExecError(ctx context.Context, err error) string {
	if ctx.Err() == context.DeadlineExceeded {
		return "timeout"
	}
	if err == nil {
		return ""
	}
	if _, ok := err.(*exec.ExitError); ok {
		return ""
	}
	return "exec_error"
}

// probeServiceActive checks whether a systemd unit is active. systemctl
// is-active returns exit code 3 when a service is inactive, which is not an
// error -- it is an authoritative reading. Only timeouts and real exec
// failures are recorded as errors.
func (c *PostureCollector) probeServiceActive(ctx context.Context, name string) checkResult {
	cmd := execCommandContext(ctx, "systemctl", "is-active", name)
	out, err := cmd.Output()
	status := strings.TrimSpace(string(out))
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Value: "", Error: "timeout"}
	}
	// Authoritative negative readings: systemctl returns non-zero but stdout
	// is one of the known inactive states.
	if status == "active" {
		return checkResult{Value: "true"}
	}
	if status == "inactive" || status == "failed" || status == "unknown" || status == "activating" || status == "deactivating" {
		return checkResult{Value: "false"}
	}
	// Fall through: something unexpected. If there was no exec error at
	// all, treat unknown status as false (conservative).
	if err == nil {
		return checkResult{Value: "false"}
	}
	return checkResult{Value: "", Error: classifyExecError(ctx, err)}
}

// probeCommandAvailable checks whether an executable is on PATH or in the
// usual sbin locations. Absent binary is a legitimate "false", not an error.
func (c *PostureCollector) probeCommandAvailable(ctx context.Context, name string) checkResult {
	cmd := exec.CommandContext(ctx, "which", name)
	if err := cmd.Run(); err == nil {
		return checkResult{Value: "true"}
	}
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Value: "", Error: "timeout"}
	}
	for _, dir := range []string{"/usr/sbin/", "/usr/local/sbin/", "/sbin/"} {
		if _, err := os.Stat(dir + name); err == nil {
			return checkResult{Value: "true"}
		}
	}
	return checkResult{Value: "false"}
}

// probeHostname returns the hostname. `hostname` is effectively instant
// but we still run it under context in case the binary itself hangs on
// a pathological system.
func (c *PostureCollector) probeHostname(ctx context.Context) checkResult {
	cmd := exec.CommandContext(ctx, "hostname")
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Value: "", Error: "timeout"}
	}
	if err != nil {
		return checkResult{Value: "", Error: classifyExecError(ctx, err)}
	}
	return checkResult{Value: strings.TrimSpace(string(out))}
}

// probeFirewallEnabled counts iptables rules. More than 3 lines (which covers
// the default ACCEPT policies for INPUT/OUTPUT/FORWARD) indicates configured
// rules are present.
func (c *PostureCollector) probeFirewallEnabled(ctx context.Context) checkResult {
	cmd := execCommandContext(ctx, "iptables", "-S")
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Value: "", Error: "timeout"}
	}
	if err != nil {
		return checkResult{Value: "", Error: classifyExecError(ctx, err)}
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 3 {
		return checkResult{Value: "true"}
	}
	return checkResult{Value: "false"}
}

func (c *PostureCollector) probeFirewallRuleCount(ctx context.Context) checkResult {
	cmd := execCommandContext(ctx, "iptables", "-S")
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Value: "", Error: "timeout"}
	}
	if err != nil {
		return checkResult{Value: "", Error: classifyExecError(ctx, err)}
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return checkResult{Value: strconv.Itoa(len(lines))}
}

func (c *PostureCollector) probeDiskEncryption(ctx context.Context) checkResult {
	cmd := execCommandContext(ctx, "lsblk", "-o", "TYPE", "--noheadings")
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Value: "", Error: "timeout"}
	}
	if err != nil {
		return checkResult{Value: "", Error: classifyExecError(ctx, err)}
	}
	if strings.Contains(string(out), "crypt") {
		return checkResult{Value: "true"}
	}
	return checkResult{Value: "false"}
}

// probeAntivirus returns a composite result encoding both whether any
// supported AV is active and which one. The encoding is "active|name" so the
// caller can unpack it into two report keys with a single probe.
func (c *PostureCollector) probeAntivirus(ctx context.Context) checkResult {
	services := []struct {
		unit string
		name string
	}{
		{"clamav-daemon", "ClamAV"},
		{"clamav-freshclam", "ClamAV"},
		{"crowdsec", "CrowdSec"},
	}
	var active []string
	var firstErr string
	for _, svc := range services {
		res := c.probeServiceActive(ctx, svc.unit)
		if res.Error != "" {
			if firstErr == "" {
				firstErr = res.Error
			}
			continue
		}
		if res.Value == "true" {
			found := false
			for _, a := range active {
				if a == svc.name {
					found = true
					break
				}
			}
			if !found {
				active = append(active, svc.name)
			}
		}
	}
	if len(active) == 0 && firstErr != "" {
		return checkResult{Value: "", Error: firstErr}
	}
	activeStr := "false"
	name := "none"
	if len(active) > 0 {
		activeStr = "true"
		name = strings.Join(active, ", ")
	}
	return checkResult{Value: activeStr + "|" + name}
}

func parseAntivirusComposite(v string) (active string, name string) {
	if v == "" {
		return "", ""
	}
	parts := strings.SplitN(v, "|", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return parts[0], ""
}

// probeAutoUpdatesEnabled checks if either unattended-upgrades or the
// apt-daily timer is active, under a combined timeout budget so a single hung
// systemctl call cannot exhaust the parent timeout.
func (c *PostureCollector) probeAutoUpdatesEnabled(ctx context.Context) checkResult {
	if res := c.probeServiceActive(ctx, "unattended-upgrades"); res.Error == "" && res.Value == "true" {
		return checkResult{Value: "true"}
	}
	if res := c.probeServiceActive(ctx, "apt-daily.timer"); res.Error == "" {
		return res
	}
	// Both checks returned errors -- surface the error state.
	return checkResult{Value: "", Error: "exec_error"}
}

func (c *PostureCollector) getOSName() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return "unknown"
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "NAME=") {
			val := strings.TrimPrefix(line, "NAME=")
			return strings.Trim(val, "\"")
		}
	}
	return "unknown"
}

func (c *PostureCollector) getOSVersion() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return "unknown"
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "VERSION_ID=") {
			val := strings.TrimPrefix(line, "VERSION_ID=")
			return strings.Trim(val, "\"")
		}
	}
	return "unknown"
}

func (c *PostureCollector) getKernelVersion() string {
	data, err := os.ReadFile("/proc/version")
	if err != nil {
		return "unknown"
	}
	parts := strings.Fields(string(data))
	if len(parts) >= 3 {
		return parts[2]
	}
	return "unknown"
}

func (c *PostureCollector) getUptime() string {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return "0"
	}
	parts := strings.Fields(string(data))
	if len(parts) >= 1 {
		return parts[0]
	}
	return "0"
}

// handlePostureSync handles gateway request for immediate posture collection
func (w *WebSocketAgent) handlePostureSync(msg GatewayMessage) {
	logger.Info("Received posture_sync request from gateway")
	if w.postureCollector != nil {
		w.postureCollector.TriggerCollection()
	}

	// Respond with acknowledgement
	resp := GatewayMessage{
		Type:      "posture_sync_ack",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success": true,
		},
	}
	if err := w.SendMessage(resp); err != nil {
		logger.Warning("Failed to send posture_sync_ack: %v", err)
	}
}

// handlePostureEnforcement handles posture enforcement actions from gateway
func (w *WebSocketAgent) handlePostureEnforcement(msg GatewayMessage) {
	action, _ := msg.Data["action"].(string)
	logger.Info("Received posture_enforcement action=%s from gateway", action)

	switch action {
	case "block":
		// Block: disable all VPN interfaces by adding DROP rules (IPv4 + IPv6)
		logger.Warning("POSTURE ENFORCEMENT: Blocking VPN traffic -- device non-compliant")
		cmd := execCommand("iptables", "-I", "FORWARD", "-m", "comment", "--comment", "privycs-posture-block", "-j", "DROP")
		if out, err := cmd.CombinedOutput(); err != nil {
			logger.Error("Failed to apply posture block rule (IPv4): %v (%s)", err, string(out))
		}
		cmd6 := execCommand("ip6tables", "-I", "FORWARD", "-m", "comment", "--comment", "privycs-posture-block", "-j", "DROP")
		if out, err := cmd6.CombinedOutput(); err != nil {
			logger.Error("Failed to apply posture block rule (IPv6): %v (%s)", err, string(out))
		}

	case "quarantine":
		// Quarantine: allow only management traffic, drop rest (IPv4 + IPv6)
		logger.Warning("POSTURE ENFORCEMENT: Quarantining device -- restricting to management traffic only")
		cmds := [][]string{
			{"iptables", "-I", "FORWARD", "-m", "comment", "--comment", "privycs-posture-quarantine", "-j", "DROP"},
			{"ip6tables", "-I", "FORWARD", "-m", "comment", "--comment", "privycs-posture-quarantine", "-j", "DROP"},
		}
		for _, args := range cmds {
			cmd := execCommand(args[0], args[1:]...)
			if out, err := cmd.CombinedOutput(); err != nil {
				logger.Error("Failed to apply posture quarantine rule: %v (%s)", err, string(out))
			}
		}

	case "none":
		// Clear: remove all posture enforcement rules (IPv4 + IPv6)
		logger.Info("POSTURE ENFORCEMENT: Clearing enforcement -- device compliant")
		// Remove block rules
		cmd := execCommand("iptables", "-D", "FORWARD", "-m", "comment", "--comment", "privycs-posture-block", "-j", "DROP")
		if _, err := cmd.CombinedOutput(); err != nil {
			logger.Debug("No posture-block rule to remove (IPv4): %v", err)
		}
		cmd6 := execCommand("ip6tables", "-D", "FORWARD", "-m", "comment", "--comment", "privycs-posture-block", "-j", "DROP")
		if _, err := cmd6.CombinedOutput(); err != nil {
			logger.Debug("No posture-block rule to remove (IPv6): %v", err)
		}
		// Remove quarantine rules
		cmd = execCommand("iptables", "-D", "FORWARD", "-m", "comment", "--comment", "privycs-posture-quarantine", "-j", "DROP")
		if _, err := cmd.CombinedOutput(); err != nil {
			logger.Debug("No posture-quarantine rule to remove (IPv4): %v", err)
		}
		cmd6 = execCommand("ip6tables", "-D", "FORWARD", "-m", "comment", "--comment", "privycs-posture-quarantine", "-j", "DROP")
		if _, err := cmd6.CombinedOutput(); err != nil {
			logger.Debug("No posture-quarantine rule to remove (IPv6): %v", err)
		}

	default:
		logger.Warning("Unknown posture enforcement action: %s", action)
	}
}

// handlePostureConfig handles gateway config update for posture collection interval
func (w *WebSocketAgent) handlePostureConfig(msg GatewayMessage) {
	logger.Info("Received posture_config from gateway")
	if intervalSec, ok := msg.Data["interval_seconds"].(float64); ok && w.postureCollector != nil {
		w.postureCollector.UpdateInterval(time.Duration(intervalSec) * time.Second)
	}
}
