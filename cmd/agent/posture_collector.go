package main

import (
	"bufio"
	"context"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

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

func (c *PostureCollector) collectPosture() map[string]interface{} {
	report := make(map[string]interface{})

	// OS info - reuses pattern from system_metrics_collector.go
	report["os_name"] = c.getOSName()
	report["os_version"] = c.getOSVersion()
	report["kernel_version"] = c.getKernelVersion()
	report["hostname"] = c.getHostname()
	report["uptime"] = c.getUptime()
	report["client_version"] = version.Version

	// Firewall status
	report["firewall_enabled"] = c.isFirewallEnabled()
	report["firewall_rule_count"] = c.getFirewallRuleCount()

	// Disk encryption
	report["disk_encryption"] = c.isDiskEncrypted()

	// Antivirus status
	report["antivirus_active"] = c.isAntivirusActive()
	report["antivirus_name"] = c.getAntivirusName()

	// Individual security tool status
	report["crowdsec_enabled"] = c.isServiceActive("crowdsec")
	report["suricata_enabled"] = c.isServiceActive("suricata")
	report["wireguard_installed"] = c.isWireGuardInstalled()
	report["openvpn_installed"] = c.isCommandAvailable("openvpn")
	report["strongswan_installed"] = c.isCommandAvailable("swanctl")
	report["auto_updates_enabled"] = c.isAutoUpdatesEnabled()

	return report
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

func (c *PostureCollector) getHostname() string {
	cmd := execCommandWithoutSudo("hostname")
	out, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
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

func (c *PostureCollector) isFirewallEnabled() bool {
	// Check iptables rule count (> 0 means firewall is active)
	cmd := execCommand("iptables", "-S")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	// More than just default ACCEPT policies means firewall is configured
	return len(lines) > 3
}

func (c *PostureCollector) getFirewallRuleCount() int {
	cmd := execCommand("iptables", "-S")
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return len(lines)
}

func (c *PostureCollector) isDiskEncrypted() bool {
	// Check lsblk for CRYPT type devices
	cmd := execCommand("lsblk", "-o", "TYPE", "--noheadings")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "crypt")
}

func (c *PostureCollector) isAntivirusActive() bool {
	services := []string{"clamav-daemon", "clamav-freshclam", "crowdsec"}
	for _, svc := range services {
		cmd := execCommand("systemctl", "is-active", svc)
		out, err := cmd.Output()
		if err == nil && strings.TrimSpace(string(out)) == "active" {
			return true
		}
	}
	return false
}

func (c *PostureCollector) getAntivirusName() string {
	services := map[string]string{
		"clamav-daemon":    "ClamAV",
		"clamav-freshclam": "ClamAV",
		"crowdsec":         "CrowdSec",
	}
	var active []string
	for svc, name := range services {
		cmd := execCommand("systemctl", "is-active", svc)
		out, err := cmd.Output()
		if err == nil && strings.TrimSpace(string(out)) == "active" {
			// Deduplicate (ClamAV appears twice)
			found := false
			for _, a := range active {
				if a == name {
					found = true
					break
				}
			}
			if !found {
				active = append(active, name)
			}
		}
	}
	if len(active) == 0 {
		return "none"
	}
	return strings.Join(active, ", ")
}

func (c *PostureCollector) isServiceActive(serviceName string) bool {
	cmd := execCommand("systemctl", "is-active", serviceName)
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "active"
}

func (c *PostureCollector) isWireGuardInstalled() bool {
	return c.isCommandAvailable("wg")
}

func (c *PostureCollector) isCommandAvailable(name string) bool {
	// Try which first (works if binary is in user PATH)
	cmd := execCommandWithoutSudo("which", name)
	if err := cmd.Run(); err == nil {
		return true
	}
	// Fallback: check common sbin paths (not always in non-root PATH)
	for _, dir := range []string{"/usr/sbin/", "/usr/local/sbin/", "/sbin/"} {
		if _, err := os.Stat(dir + name); err == nil {
			return true
		}
	}
	return false
}

func (c *PostureCollector) isAutoUpdatesEnabled() bool {
	cmd := execCommand("systemctl", "is-active", "unattended-upgrades")
	out, err := cmd.Output()
	if err == nil && strings.TrimSpace(string(out)) == "active" {
		return true
	}
	// Also check apt-daily timer (alternative)
	cmd = execCommand("systemctl", "is-active", "apt-daily.timer")
	out, err = cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "active"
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
