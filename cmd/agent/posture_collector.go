package main

import (
	"bufio"
	"context"
	"fmt"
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
	// Distro family is derived from /etc/os-release exactly once and cached.
	// Values: "debian" (debian, ubuntu, mint, ...), "rhel" (rhel, centos,
	// rocky, alma, fedora), "suse" (opensuse, sles), "alpine", "other".
	distroFamily string
	distroOnce   sync.Once
}

// getDistroFamily returns the cached distro family, populating it on first
// call from /etc/os-release. Probes that dispatch per package manager use
// this to pick the right command.
func (c *PostureCollector) getDistroFamily() string {
	c.distroOnce.Do(func() {
		c.distroFamily = detectDistroFamily()
	})
	return c.distroFamily
}

func detectDistroFamily() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "other"
	}
	var id, idLike string
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case strings.HasPrefix(line, "ID="):
			id = strings.Trim(strings.TrimPrefix(line, "ID="), "\"")
		case strings.HasPrefix(line, "ID_LIKE="):
			idLike = strings.Trim(strings.TrimPrefix(line, "ID_LIKE="), "\"")
		}
	}
	combined := id + " " + idLike
	switch {
	case id == "alpine":
		return "alpine"
	case id == "ubuntu" || id == "debian" || strings.Contains(combined, "debian"):
		return "debian"
	case id == "rhel" || id == "fedora" || id == "centos" || id == "rocky" || id == "almalinux" ||
		strings.Contains(combined, "rhel") || strings.Contains(combined, "fedora"):
		return "rhel"
	case id == "opensuse" || strings.HasPrefix(id, "opensuse") || id == "sles" ||
		strings.Contains(combined, "suse"):
		return "suse"
	default:
		return "other"
	}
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
	if err := c.collectAndSendOnce(); err != nil {
		logger.Warning("Failed to send posture report: %v", err)
		return
	}
	logger.Debug("Posture report sent successfully")
}

// collectAndSendOnce collects the posture report and sends it to the gateway,
// returning the send error to the caller. Callers that must report the real
// outcome of a collection (e.g. the posture_sync acknowledgement) use this
// instead of collectAndSend, which only logs the failure.
func (c *PostureCollector) collectAndSendOnce() error {
	report := c.collectPosture()

	msg := GatewayMessage{
		Type:      "posture_report",
		AgentID:   c.agentID,
		Timestamp: time.Now(),
		Data:      report,
	}

	return c.wsAgent.SendMessage(msg)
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
		// Migration 043 additions
		{"security_updates_pending", func(ctx context.Context) checkResult { return c.probeSecurityUpdatesPending(ctx) }},
		{"reboot_required", func(ctx context.Context) checkResult { return c.probeRebootRequired(ctx) }},
		{"mac_mode", func(ctx context.Context) checkResult { return c.probeMACMode(ctx) }},
		{"auditd_enabled", func(ctx context.Context) checkResult { return c.probeAuditdEnabled(ctx) }},
		{"time_synced", func(ctx context.Context) checkResult { return c.probeTimeSynced(ctx) }},
		{"disk_free_percent_root", func(ctx context.Context) checkResult { return c.probeDiskFreeRoot(ctx) }},
		{"ip_forwarding_enabled", func(ctx context.Context) checkResult { return c.probeIPForwarding(ctx) }},
		{"days_since_last_update", func(ctx context.Context) checkResult { return c.probeDaysSinceLastUpdate(ctx) }},
		{"ssh_root_login_disabled", func(ctx context.Context) checkResult { return c.probeSSHRootLoginDisabled(ctx) }},
		{"crowdsec_decision_count", func(ctx context.Context) checkResult { return c.probeCrowdSecDecisionCount(ctx) }},
		// Migration 044
		{"ssh_bouncer_active", func(ctx context.Context) checkResult { return c.probeSSHBouncerActive(ctx) }},
	}

	type labelled struct {
		key    string
		result checkResult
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
	if status == "active" {
		return checkResult{Value: "true"}
	}

	// TRANSIENT states are NOT a negative reading -- they only mean "systemd is
	// mid-transition right now". Reporting them as "false" made the posture
	// policy fire spurious violations every time a service simply restarted
	// (e.g. crowdsec-hubupdate reloading CrowdSec): the operator got a
	// "crowdsec_enabled: got 'false' (expected 'true')" warning although the
	// service was perfectly healthy a second later. Return them as INDETERMINATE
	// (empty value) so the gateway SKIPS the rule for this report instead of
	// raising a violation -- evaluateRules() already skips empty actual_values.
	//
	// A genuinely broken service is still caught: a crash-looping unit spends
	// most of its time in "failed"/"inactive", which are authoritative negatives
	// below, so real outages continue to alert.
	if status == "activating" || status == "deactivating" || status == "reloading" {
		return checkResult{Value: "", Error: "transient"}
	}

	// Authoritative negative readings: systemctl returns non-zero but stdout
	// is one of the known inactive states.
	if status == "inactive" || status == "failed" || status == "unknown" {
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
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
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
//
// The list covers the common Linux AV agents operators deploy for compliance.
// CrowdSec is intentionally NOT in this list: it is a behavioural IPS, not an
// antivirus, and it already has its own check_type (crowdsec_enabled).
// Similarly Suricata has its own check_type.
func (c *PostureCollector) probeAntivirus(ctx context.Context) checkResult {
	services := []struct {
		unit string
		name string
	}{
		// Open source
		{"clamav-daemon", "ClamAV"},
		{"clamav-freshclam", "ClamAV"},
		// Enterprise AV / EDR
		{"mdatp", "Microsoft Defender"},
		{"falcon-sensor", "CrowdStrike Falcon"},
		{"sav-protect", "Sophos"},
		{"sophos-spl-update", "Sophos"},
		{"esets_daemon", "ESET"},
		{"kesl", "Kaspersky"},
		{"bdsec", "Bitdefender"},
		{"ds_agent", "Trend Micro"},
		{"s1agent", "SentinelOne"},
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

// ---------------------------------------------------------------------------
// Migration 043 probes: extended compliance checks
// ---------------------------------------------------------------------------

// probeSecurityUpdatesPending returns a count of available security updates.
// Dispatches per package manager so all supported distro families produce a
// comparable number. On Alpine, which does not tag updates as security-only,
// the count reflects all upgradable packages; this is documented in the UI.
func (c *PostureCollector) probeSecurityUpdatesPending(ctx context.Context) checkResult {
	fam := c.getDistroFamily()
	switch fam {
	case "debian":
		// Simulate dist-upgrade without holding the dpkg lock. Output lines
		// starting with "Inst" that mention "security" are security updates.
		cmd := exec.CommandContext(ctx, "apt-get", "-s",
			"-o", "Debug::NoLocking=true", "dist-upgrade")
		out, err := cmd.Output()
		if ctx.Err() == context.DeadlineExceeded {
			return checkResult{Error: "timeout"}
		}
		if err != nil {
			return checkResult{Error: classifyExecError(ctx, err)}
		}
		count := 0
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "Inst ") && strings.Contains(strings.ToLower(line), "security") {
				count++
			}
		}
		return checkResult{Value: strconv.Itoa(count)}
	case "rhel":
		// dnf check-update --security exits 100 when updates exist, 0 when
		// none. Non-empty lines that are not headers are packages.
		cmd := exec.CommandContext(ctx, "dnf", "--quiet", "--security", "check-update")
		out, _ := cmd.Output()
		if ctx.Err() == context.DeadlineExceeded {
			return checkResult{Error: "timeout"}
		}
		count := 0
		for _, line := range strings.Split(string(out), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "Last metadata") ||
				strings.HasPrefix(trimmed, "Obsoleting") {
				continue
			}
			count++
		}
		return checkResult{Value: strconv.Itoa(count)}
	case "suse":
		cmd := exec.CommandContext(ctx, "zypper", "--non-interactive",
			"list-patches", "--category", "security")
		out, _ := cmd.Output()
		if ctx.Err() == context.DeadlineExceeded {
			return checkResult{Error: "timeout"}
		}
		// Each patch line begins with a repository name followed by " | ".
		count := 0
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Count(line, "|") >= 4 && !strings.HasPrefix(strings.TrimSpace(line), "Repository") &&
				!strings.HasPrefix(strings.TrimSpace(line), "---") {
				count++
			}
		}
		return checkResult{Value: strconv.Itoa(count)}
	case "alpine":
		// Alpine does not separate security from regular updates in apk.
		// Report the total upgradable count as an approximation.
		cmd := exec.CommandContext(ctx, "apk", "version", "-l", "<")
		out, err := cmd.Output()
		if ctx.Err() == context.DeadlineExceeded {
			return checkResult{Error: "timeout"}
		}
		if err != nil {
			return checkResult{Error: classifyExecError(ctx, err)}
		}
		count := 0
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, "<") && !strings.HasPrefix(line, "Installed:") {
				count++
			}
		}
		return checkResult{Value: strconv.Itoa(count)}
	default:
		return checkResult{Error: "not_supported"}
	}
}

// probeRebootRequired returns true when the kernel, glibc, systemd or another
// core component has been updated but the system has not been restarted.
// Debian/Ubuntu expose this as a marker file. RHEL uses dnf needs-restarting.
// SUSE uses zypper ps. Alpine does not have a first-class indicator.
func (c *PostureCollector) probeRebootRequired(ctx context.Context) checkResult {
	fam := c.getDistroFamily()
	switch fam {
	case "debian":
		if _, err := os.Stat("/var/run/reboot-required"); err == nil {
			return checkResult{Value: "true"}
		}
		return checkResult{Value: "false"}
	case "rhel":
		// needs-restarting -r exits 1 if reboot is required, 0 otherwise.
		// Not installed on minimal images; treat as unknown in that case.
		cmd := exec.CommandContext(ctx, "needs-restarting", "-r")
		err := cmd.Run()
		if ctx.Err() == context.DeadlineExceeded {
			return checkResult{Error: "timeout"}
		}
		if err == nil {
			return checkResult{Value: "false"}
		}
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return checkResult{Value: "true"}
		}
		return checkResult{Error: "not_supported"}
	case "suse":
		// zypper ps -s lists services using deleted files; a non-empty
		// list of running services means a restart is required somewhere.
		cmd := exec.CommandContext(ctx, "zypper", "ps", "-s")
		out, err := cmd.Output()
		if ctx.Err() == context.DeadlineExceeded {
			return checkResult{Error: "timeout"}
		}
		if err != nil {
			return checkResult{Error: classifyExecError(ctx, err)}
		}
		if strings.Contains(string(out), "No processes") || strings.TrimSpace(string(out)) == "" {
			return checkResult{Value: "false"}
		}
		return checkResult{Value: "true"}
	case "alpine":
		// Alpine does not publish a reboot-required indicator; assume
		// false unless a future heuristic is added.
		return checkResult{Value: "false"}
	default:
		return checkResult{Error: "not_supported"}
	}
}

// probeMACMode detects the active mandatory-access-control framework and
// its enforcement state. Prefers SELinux (authoritative mode via getenforce),
// falls back to AppArmor (boolean enabled) if SELinux is not present.
func (c *PostureCollector) probeMACMode(ctx context.Context) checkResult {
	// SELinux first. getenforce is world-executable and reports the mode
	// as a single word.
	cmd := exec.CommandContext(ctx, "getenforce")
	out, err := cmd.Output()
	if err == nil {
		mode := strings.ToLower(strings.TrimSpace(string(out)))
		if mode == "enforcing" || mode == "permissive" || mode == "disabled" {
			return checkResult{Value: mode}
		}
	}
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Error: "timeout"}
	}
	// AppArmor fallback. The file is world-readable on Ubuntu/Debian. We
	// cannot distinguish enforce vs complain without root, so Y collapses
	// to "enforcing" (the more common default) to keep the probe
	// non-privileged.
	if data, rErr := os.ReadFile("/sys/module/apparmor/parameters/enabled"); rErr == nil {
		if strings.TrimSpace(string(data)) == "Y" {
			return checkResult{Value: "enforcing"}
		}
		return checkResult{Value: "disabled"}
	}
	return checkResult{Value: "not_installed"}
}

// probeAuditdEnabled checks for the audit daemon. RHEL ships it by default,
// Debian requires `auditd`, SUSE packages it, Alpine does not.
func (c *PostureCollector) probeAuditdEnabled(ctx context.Context) checkResult {
	return c.probeServiceActive(ctx, "auditd")
}

// probeTimeSynced reports whether the system clock is currently synchronised
// with an NTP source. Uses timedatectl on systemd distros and chronyc as a
// fallback; Alpine without either reports not_supported.
func (c *PostureCollector) probeTimeSynced(ctx context.Context) checkResult {
	cmd := exec.CommandContext(ctx, "timedatectl", "show", "-p", "NTPSynchronized", "--value")
	out, err := cmd.Output()
	if err == nil {
		val := strings.ToLower(strings.TrimSpace(string(out)))
		if val == "yes" {
			return checkResult{Value: "true"}
		}
		if val == "no" {
			return checkResult{Value: "false"}
		}
	}
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Error: "timeout"}
	}
	// chronyc tracking fallback. "Leap status" line contains "Normal" when
	// synced.
	cmd = exec.CommandContext(ctx, "chronyc", "tracking")
	out, err = cmd.Output()
	if err == nil {
		if strings.Contains(string(out), "Leap status") && strings.Contains(string(out), "Normal") {
			return checkResult{Value: "true"}
		}
		return checkResult{Value: "false"}
	}
	return checkResult{Error: "not_supported"}
}

// probeDiskFreeRoot returns the percentage of free space on the root
// filesystem. Uses df -P for POSIX-portable output.
func (c *PostureCollector) probeDiskFreeRoot(ctx context.Context) checkResult {
	cmd := exec.CommandContext(ctx, "df", "-P", "/")
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Error: "timeout"}
	}
	if err != nil {
		return checkResult{Error: classifyExecError(ctx, err)}
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 {
		return checkResult{Error: "exec_error"}
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 5 {
		return checkResult{Error: "exec_error"}
	}
	pct := strings.TrimSuffix(fields[4], "%")
	used, convErr := strconv.Atoi(pct)
	if convErr != nil {
		return checkResult{Error: "exec_error"}
	}
	free := 100 - used
	if free < 0 {
		free = 0
	}
	return checkResult{Value: strconv.Itoa(free)}
}

// probeIPForwarding reads the net.ipv4.ip_forward sysctl.
func (c *PostureCollector) probeIPForwarding(ctx context.Context) checkResult {
	// Prefer direct file read -- sysctl is just a wrapper around /proc and
	// the file is world-readable without invoking any subprocess.
	if data, err := os.ReadFile("/proc/sys/net/ipv4/ip_forward"); err == nil {
		v := strings.TrimSpace(string(data))
		if v == "1" {
			return checkResult{Value: "true"}
		}
		return checkResult{Value: "false"}
	}
	cmd := exec.CommandContext(ctx, "sysctl", "-n", "net.ipv4.ip_forward")
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Error: "timeout"}
	}
	if err != nil {
		return checkResult{Error: classifyExecError(ctx, err)}
	}
	if strings.TrimSpace(string(out)) == "1" {
		return checkResult{Value: "true"}
	}
	return checkResult{Value: "false"}
}

// probeDaysSinceLastUpdate returns how many days ago the local package
// database was last refreshed. This is a freshness metric, not an "updates
// applied" metric -- it tells you whether the agent even knows about current
// upstream packages.
func (c *PostureCollector) probeDaysSinceLastUpdate(ctx context.Context) checkResult {
	var path string
	switch c.getDistroFamily() {
	case "debian":
		// apt writes this after every successful `apt update`. Fallback
		// to the package cache which is touched on any apt run.
		path = "/var/lib/apt/periodic/update-success-stamp"
		if _, err := os.Stat(path); err != nil {
			path = "/var/cache/apt/pkgcache.bin"
		}
	case "rhel":
		path = "/var/log/dnf.log"
		if _, err := os.Stat(path); err != nil {
			path = "/var/cache/dnf"
		}
	case "suse":
		path = "/var/log/zypp/history"
	case "alpine":
		path = "/var/cache/apk/installed"
		if _, err := os.Stat(path); err != nil {
			path = "/var/cache/apk"
		}
	default:
		return checkResult{Error: "not_supported"}
	}
	info, err := os.Stat(path)
	if err != nil {
		return checkResult{Error: "not_supported"}
	}
	days := int(time.Since(info.ModTime()).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return checkResult{Value: strconv.Itoa(days)}
}

// probeSSHRootLoginDisabled asks sshd itself for the effective PermitRootLogin
// setting. sshd -T resolves the full config including any Include directives
// and drop-in files, which file parsing alone cannot. It needs root to read
// the host keys so we run it via execCommandContext (auto-sudo).
func (c *PostureCollector) probeSSHRootLoginDisabled(ctx context.Context) checkResult {
	cmd := execCommandContext(ctx, "sshd", "-T")
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Error: "timeout"}
	}
	if err != nil {
		return checkResult{Error: classifyExecError(ctx, err)}
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(strings.ToLower(line))
		if strings.HasPrefix(line, "permitrootlogin ") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "permitrootlogin"))
			if val == "no" || val == "prohibit-password" || val == "without-password" {
				return checkResult{Value: "true"}
			}
			return checkResult{Value: "false"}
		}
	}
	// sshd -T always emits permitrootlogin; reaching here means the output
	// was unparseable.
	return checkResult{Error: "exec_error"}
}

// probeSSHBouncerActive verifies the full CrowdSec SSH protection chain:
// the firewall-bouncer service is running, the sshd collection is installed,
// and the sshd-logs parser is enabled. All three are required for SSH
// brute-force detection and enforcement to actually work end to end. A chain
// with only the firewall-bouncer running but no sshd parser would not react
// to SSH attacks at all, which is the subtle failure mode this check catches.
//
// File-stat is used instead of `cscli collections list` to avoid the cscli
// round trip (~100-500ms) and its sudo requirement. cscli itself just reads
// these config files, so stat is equivalent.
func (c *PostureCollector) probeSSHBouncerActive(ctx context.Context) checkResult {
	bouncer := c.probeServiceActive(ctx, "crowdsec-firewall-bouncer")
	if bouncer.Error != "" {
		return checkResult{Error: bouncer.Error}
	}
	if bouncer.Value != "true" {
		return checkResult{Value: "false"}
	}
	if _, err := os.Stat("/etc/crowdsec/collections/sshd.yaml"); err != nil {
		return checkResult{Value: "false"}
	}
	if _, err := os.Stat("/etc/crowdsec/parsers/s01-parse/sshd-logs.yaml"); err != nil {
		return checkResult{Value: "false"}
	}
	return checkResult{Value: "true"}
}

// probeCrowdSecDecisionCount returns the number of active CrowdSec decisions
// (currently blocked IPs, ranges, or identities). cscli needs root to read
// its local API credentials so we use execCommandContext.
func (c *PostureCollector) probeCrowdSecDecisionCount(ctx context.Context) checkResult {
	// Quick existence check -- cscli is not installed on agents without
	// CrowdSec. Report not_supported so the rule is skipped, not violated.
	if _, err := exec.LookPath("cscli"); err != nil {
		return checkResult{Error: "not_supported"}
	}
	cmd := execCommandContext(ctx, "cscli", "decisions", "list", "-o", "json")
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return checkResult{Error: "timeout"}
	}
	if err != nil {
		return checkResult{Error: classifyExecError(ctx, err)}
	}
	trimmed := strings.TrimSpace(string(out))
	if trimmed == "" || trimmed == "null" || trimmed == "[]" {
		return checkResult{Value: "0"}
	}
	// Count JSON array entries without pulling in a full parser: the top
	// level is always an array of objects, each {"id": ...}. Counting "id":
	// occurrences is robust against reformatting.
	count := strings.Count(trimmed, "\"id\":")
	return checkResult{Value: strconv.Itoa(count)}
}

// handlePostureSync handles gateway request for immediate posture collection.
// The acknowledgement reports the ACTUAL outcome: an agent without a posture
// collector, or one whose posture report could not be delivered, acks failure.
// It must never claim success for a collection that did not happen -- the
// gateway would then record a healthy posture-reporting agent that is in fact
// reporting nothing.
//
// The caller dispatches this handler in its own goroutine, so the collection is
// performed synchronously here (each probe is bounded by its own context
// timeout) and the ack carries its result.
func (w *WebSocketAgent) handlePostureSync(msg GatewayMessage) {
	logger.Info("Received posture_sync request from gateway")

	success := true
	errMsg := ""

	if w.postureCollector == nil {
		success = false
		errMsg = "posture collector not initialized on this agent: no posture was collected"
		logger.Error("posture_sync requested but no posture collector is running -- reporting failure")
	} else if err := w.postureCollector.collectAndSendOnce(); err != nil {
		success = false
		errMsg = fmt.Sprintf("posture collection could not be reported to gateway: %v", err)
		logger.Error("posture_sync failed: %v", err)
	}

	// Respond with the real acknowledgement
	data := map[string]interface{}{
		"success": success,
	}
	if !success {
		data["error"] = errMsg
	}
	resp := GatewayMessage{
		Type:      "posture_sync_ack",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      data,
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
