package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/pkg/security"
)

// sysctlHostApplyEnabled gates every host mutation of the system_config module
// (sysctl -w, /etc/sysctl.d, systemd FD-limit overrides, prlimit). It is false
// under `go test`, so a test that does not explicitly mock execCommand and opt
// in can never change the kernel or systemd of the machine running the tests.
var sysctlHostApplyEnabled = !testing.Testing()

var errSysctlHostApplyDisabled = errors.New("system config host apply disabled under go test")

// partialApplyError marks an apply that changed the host but not completely:
// the module is reported as success (the applied part is real and persisted)
// and the message carries the parameters that did not apply.
type partialApplyError struct{ msg string }

func (e *partialApplyError) Error() string { return e.msg }

// handleConfigApplied handles config_applied message from gateway (baseline restoration on reconnect)
func (w *WebSocketAgent) handleConfigApplied(msg GatewayMessage) {
	moduleName, ok := msg.Data["module_name"].(string)
	if !ok {
		logger.Error("Config applied message missing module_name field")
		return
	}

	// Extract applied_config from message
	appliedConfigRaw, ok := msg.Data["applied_config"]
	if !ok {
		logger.Error("Config applied message missing applied_config field")
		return
	}

	// Convert to JSON for storage
	var appliedConfigJSON json.RawMessage
	switch v := appliedConfigRaw.(type) {
	case json.RawMessage:
		appliedConfigJSON = v
	case string:
		appliedConfigJSON = json.RawMessage(v)
	case map[string]interface{}:
		data, err := json.Marshal(v)
		if err != nil {
			logger.Error("Failed to marshal applied_config: %v", err)
			return
		}
		appliedConfigJSON = data
	default:
		logger.Error("Unexpected applied_config type: %T", v)
		return
	}

	// Store baseline in agent memory based on module type
	switch moduleName {
	case "firewall_config":
		w.lastFirewallAppliedState = appliedConfigJSON
		logger.Info("Baseline restored for firewall_config (%d bytes) - drift detection active", len(appliedConfigJSON))
	case "system_config":
		// System config baseline restoration (if needed in future)
		logger.Info("Baseline received for system_config (%d bytes)", len(appliedConfigJSON))
	case "security_metrics_config":
		// Apply security metrics configuration from baseline
		var metricsConfig struct {
			Enabled     bool `json:"enabled"`
			IntervalSec int  `json:"interval_sec"`
		}
		if err := json.Unmarshal(appliedConfigJSON, &metricsConfig); err != nil {
			logger.Error("Failed to parse security metrics config baseline: %v", err)
		} else if metricsConfig.IntervalSec > 0 {
			w.UpdateSecurityMetricsInterval(metricsConfig.IntervalSec)
			w.UpdateSecurityMetricsEnabled(metricsConfig.Enabled)
			logger.Info("Baseline restored for security_metrics_config: interval=%ds, enabled=%v", metricsConfig.IntervalSec, metricsConfig.Enabled)
		}
	default:
		logger.Info("Baseline received for module %s (%d bytes)", moduleName, len(appliedConfigJSON))
	}
}

// handleConfigUpdated handles config_updated notification from gateway via WebSocket
func (w *WebSocketAgent) handleConfigUpdated(msg GatewayMessage) {
	moduleName, ok := msg.Data["module_name"].(string)
	if !ok {
		logger.Error("Config update notification missing module_name field")
		return
	}

	moduleVersion, _ := msg.Data["module_version"].(float64) // JSON numbers are float64
	autoApply, _ := msg.Data["auto_apply"].(bool)
	pendingID, _ := msg.Data["pending_id"].(string) // Two-Phase Commit tracking

	logger.Info("Received config update via WebSocket for module: %s (version: %.0f, auto_apply: %v, pending_id: %s)", moduleName, moduleVersion, autoApply, pendingID)

	// Extract desired_state from WebSocket message
	desiredStateRaw, ok := msg.Data["desired_state"]
	if !ok {
		logger.Error("Config update notification missing desired_state field")
		return
	}

	// Convert to json.RawMessage
	var desiredState json.RawMessage
	switch v := desiredStateRaw.(type) {
	case json.RawMessage:
		desiredState = v
	case string:
		desiredState = json.RawMessage(v)
	case map[string]interface{}:
		// Marshal the map to JSON
		data, err := json.Marshal(v)
		if err != nil {
			logger.Error("Failed to marshal desired_state: %v", err)
			return
		}
		desiredState = data
	default:
		logger.Error("Unexpected desired_state type: %T", v)
		return
	}

	// Apply config directly (no HTTP fetch needed - pure WebSocket communication)
	if err := w.applyModuleConfig(moduleName, desiredState, pendingID); err != nil {
		logger.Error("Failed to apply config for module %s: %v", moduleName, err)
	}
}

// applyModuleConfig applies configuration based on module type
func (w *WebSocketAgent) applyModuleConfig(moduleName string, desiredState json.RawMessage, pendingID string) error {
	startTime := time.Now()

	logger.Info("Applying configuration for module: %s (pending_id: %s)", moduleName, pendingID)

	var err error
	var changesApplied map[string]interface{}

	switch moduleName {
	case "system_config":
		changesApplied, err = w.applySystemConfig(desiredState)
	case "security_metrics_config":
		changesApplied, err = w.applySecurityMetricsConfig(desiredState)
	case "firewall_config":
		changesApplied, err = w.applyFirewallConfig(desiredState)
	case "endpoint":
		// Endpoint config is handled via handleConfigUpdate
		logger.Info("Endpoint config handled separately")
		return nil
	default:
		return fmt.Errorf("unknown module type: %s", moduleName)
	}

	applyDuration := int(time.Since(startTime).Milliseconds())

	// Report actual state back to gateway with pending_id for Two-Phase Commit
	var partial *partialApplyError
	if errors.As(err, &partial) {
		w.reportActualState(moduleName, desiredState, "success", applyDuration, changesApplied, partial.msg, pendingID)
		return nil
	}
	if err != nil {
		w.reportActualState(moduleName, desiredState, "failed", applyDuration, nil, err.Error(), pendingID)
		return err
	}

	// For firewall_config, use actual applied state instead of desired state
	actualState := desiredState
	if moduleName == "firewall_config" && w.lastFirewallAppliedState != nil {
		actualState = w.lastFirewallAppliedState
		logger.Info("Using actual firewall state (%d bytes) for reporting", len(actualState))
	}

	w.reportActualState(moduleName, actualState, "success", applyDuration, changesApplied, "", pendingID)
	return nil
}

// applySecurityMetricsConfig applies security metrics collection configuration (separate module)
func (w *WebSocketAgent) applySecurityMetricsConfig(desiredState json.RawMessage) (map[string]interface{}, error) {
	var metricsConfig struct {
		Enabled     bool `json:"enabled"`
		IntervalSec int  `json:"interval_sec"`
	}

	if err := json.Unmarshal(desiredState, &metricsConfig); err != nil {
		return nil, fmt.Errorf("failed to parse security metrics config: %w", err)
	}

	changesApplied := make(map[string]interface{})

	// Validate interval range (5-300 seconds)
	if metricsConfig.IntervalSec < 5 || metricsConfig.IntervalSec > 300 {
		return nil, fmt.Errorf("invalid interval_sec: %d (must be 5-300)", metricsConfig.IntervalSec)
	}

	// Apply interval change
	logger.Info("Security metrics interval updated to %d seconds", metricsConfig.IntervalSec)
	w.UpdateSecurityMetricsInterval(metricsConfig.IntervalSec)
	w.UpdateSecurityMetricsEnabled(metricsConfig.Enabled)
	changesApplied["interval_sec"] = metricsConfig.IntervalSec
	changesApplied["enabled"] = metricsConfig.Enabled

	logger.Info("Security metrics configuration applied: enabled=%v, interval=%ds", metricsConfig.Enabled, metricsConfig.IntervalSec)

	return changesApplied, nil
}

// applySystemConfig applies system configuration (sysctl parameters and systemd resource limits)
func (w *WebSocketAgent) applySystemConfig(desiredState json.RawMessage) (map[string]interface{}, error) {
	var systemConfig struct {
		Sysctl   map[string]interface{} `json:"sysctl"`
		Metadata map[string]interface{} `json:"_metadata"`
	}

	if err := json.Unmarshal(desiredState, &systemConfig); err != nil {
		return nil, fmt.Errorf("failed to parse system config: %w", err)
	}

	changesApplied := make(map[string]interface{})
	var errs []string
	var partialMsg string

	// Apply sysctl parameters
	if len(systemConfig.Sysctl) > 0 {
		sysctlChanges, err := w.applySysctlParameters(systemConfig.Sysctl)
		var partial *partialApplyError
		switch {
		case errors.As(err, &partial):
			changesApplied["sysctl"] = sysctlChanges
			partialMsg = partial.msg
			logger.Warning("Applied %d of %d sysctl parameters", len(sysctlChanges), len(systemConfig.Sysctl))
		case err != nil:
			errs = append(errs, fmt.Sprintf("sysctl: %v", err))
		default:
			changesApplied["sysctl"] = sysctlChanges
			logger.Info("Applied %d sysctl parameters", len(sysctlChanges))
		}

		// Sync systemd LimitNOFILE with fs.file-max from the profile
		if fileMax, ok := systemConfig.Sysctl["fs.file-max"]; ok {
			if err := ensureServiceFDLimits(fmt.Sprintf("%v", fileMax)); err != nil {
				logger.Warning("Failed to update systemd FD limits: %v", err)
			} else {
				changesApplied["systemd_fd_limit"] = fmt.Sprintf("%v", fileMax)
			}
		}
	}

	if len(errs) > 0 {
		return changesApplied, fmt.Errorf("errors occurred: %s", strings.Join(errs, "; "))
	}
	if partialMsg != "" {
		return changesApplied, &partialApplyError{msg: partialMsg}
	}

	return changesApplied, nil
}

// ensureServiceFDLimits creates systemd overrides for privycs services to match the profile's fs.file-max.
// Without this, the kernel-wide fs.file-max is high but per-process LimitNOFILE stays at systemd default.
func ensureServiceFDLimits(fileMax string) error {
	// The value goes into a systemd unit file: a newline would add any
	// directive, ExecStartPre= included, run as root.
	if !validLimitNOFILE(fileMax) {
		return fmt.Errorf("invalid fs.file-max for LimitNOFILE: %q", fileMax)
	}
	if !sysctlHostApplyEnabled {
		return errSysctlHostApplyDisabled
	}
	services := []string{"privycs-gateway", "privycs-agent", "privycs"}
	desiredContent := fmt.Sprintf("[Service]\nLimitNOFILE=%s\n", fileMax)
	updated := false

	for _, svc := range services {
		// Only create override if the service unit exists
		unitPath := fmt.Sprintf("/etc/systemd/system/%s.service", svc)
		if _, err := os.Stat(unitPath); os.IsNotExist(err) {
			continue
		}

		overrideDir := fmt.Sprintf("/etc/systemd/system/%s.service.d", svc)
		overridePath := overrideDir + "/fd-limit.conf"

		// Check if already configured correctly
		existing, err := readFileWithSudo(overridePath)
		if err == nil && strings.TrimSpace(string(existing)) == strings.TrimSpace(desiredContent) {
			continue
		}

		// Create override directory
		if err := mkdirWithSudo(overrideDir, 0755); err != nil {
			logger.Warning("Failed to create systemd override dir for %s: %v", svc, err)
			continue
		}

		// Write override
		if err := writeFileWithSudo(overridePath, []byte(desiredContent), 0644); err != nil {
			logger.Warning("Failed to write systemd override for %s: %v", svc, err)
			continue
		}

		logger.Info("Updated LimitNOFILE=%s for %s.service", fileMax, svc)
		updated = true
	}

	if updated {
		// Reload systemd daemon to pick up overrides
		cmd := execCommand("systemctl", "daemon-reload")
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("systemctl daemon-reload failed: %v (%s)", err, strings.TrimSpace(string(output)))
		}
		logger.Info("systemd daemon-reload completed after FD limit update")

		// Apply to running processes immediately via prlimit (no restart needed)
		applyPrlimitToRunningServices(fileMax)
	}

	return nil
}

// applyPrlimitToRunningServices uses prlimit to update the NOFILE limit of running
// privycs processes without requiring a service restart.
func applyPrlimitToRunningServices(fileMax string) {
	if !sysctlHostApplyEnabled {
		return
	}
	// Find PIDs of running gateway and agent processes
	binaries := []string{"gateway", "agent"}
	for _, bin := range binaries {
		cmd := execCommand("pgrep", "-f", fmt.Sprintf("bin/%s", bin))
		output, err := cmd.Output()
		if err != nil {
			continue // Process not running
		}
		for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
			pid := strings.TrimSpace(line)
			if pid == "" {
				continue
			}
			prlimitCmd := execCommand("prlimit", "--pid", pid, fmt.Sprintf("--nofile=%s:%s", fileMax, fileMax))
			if out, err := prlimitCmd.CombinedOutput(); err != nil {
				logger.Warning("Failed to apply prlimit to PID %s: %v (%s)", pid, err, strings.TrimSpace(string(out)))
			} else {
				logger.Info("Applied LimitNOFILE=%s to running process PID %s (%s)", fileMax, pid, bin)
			}
		}
	}
}

// syncFDLimitsFromSystem reads the current fs.file-max from /proc/sys/fs/file-max
// and aligns systemd LimitNOFILE overrides for privycs services.
// This ensures that after a reboot or fresh start, systemd limits match the kernel
// setting configured by performance profiles (small/medium/large).
func syncFDLimitsFromSystem() {
	data, err := os.ReadFile("/proc/sys/fs/file-max")
	if err != nil {
		logger.Warning("Failed to read /proc/sys/fs/file-max for startup FD sync: %v", err)
		return
	}

	fileMax := strings.TrimSpace(string(data))
	if fileMax == "" {
		logger.Warning("Empty fs.file-max value from /proc/sys/fs/file-max, skipping FD sync")
		return
	}

	logger.Info("Startup FD limit sync: current fs.file-max=%s, aligning systemd LimitNOFILE", fileMax)
	if err := ensureServiceFDLimits(fileMax); err != nil {
		logger.Warning("Startup FD limit sync failed: %v", err)
	} else {
		logger.Info("Startup FD limit sync completed successfully")
	}
}

// applySysctlParameters applies sysctl parameters and makes them persistent
func (w *WebSocketAgent) applySysctlParameters(params map[string]interface{}) (map[string]string, error) {
	if !sysctlHostApplyEnabled {
		return nil, errSysctlHostApplyDisabled
	}
	applied := make(map[string]string)
	var errors []string

	logger.Info("Applying %d sysctl parameters", len(params))

	// The keys the page managed until now, and the value each had before the
	// page first changed it. A key the page takes over now gets its current
	// value recorded, so removing it later can put that value back.
	prevValues, originals := parseAgentSysctlFile()
	for key := range params {
		if _, managed := prevValues[key]; managed {
			continue
		}
		if _, known := originals[key]; known || !validSysctlKey(key) {
			continue
		}
		if cur, err := readSysctlValue(key); err == nil {
			originals[key] = cur
		}
	}

	// Apply each parameter via sysctl -w
	for key, value := range params {
		valueStr := fmt.Sprintf("%v", value)
		// Key and value end up as a line in /etc/sysctl.d: refuse anything
		// that could add a line or is not a sysctl name.
		if !validSysctlKey(key) || !validSysctlValue(valueStr) {
			errors = append(errors, fmt.Sprintf("%s: invalid sysctl name or value", key))
			logger.Error("Refusing sysctl %q: invalid name or value", key)
			continue
		}

		// Validate sudo command
		if err := security.ValidateCommand("sudo"); err != nil {
			errMsg := fmt.Sprintf("%s: command validation failed: %v", key, err)
			errors = append(errors, errMsg)
			logger.Error("Failed to validate sudo command for sysctl %s: %v", key, err)
			continue
		}

		// Build arguments
		cmdArgs := []string{"/sbin/sysctl", "-w", fmt.Sprintf("%s=%s", key, valueStr)}
		if err := security.ValidateArguments(cmdArgs); err != nil {
			errMsg := fmt.Sprintf("%s: argument validation failed: %v", key, err)
			errors = append(errors, errMsg)
			logger.Error("Failed to validate arguments for sysctl %s: %v", key, err)
			continue
		}

		// Apply parameter immediately - use sudo since agent runs as non-root user
		cmd := execCommand(cmdArgs[0], cmdArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
		output, err := cmd.CombinedOutput()
		if err != nil {
			errMsg := fmt.Sprintf("%s: %v (output: %s)", key, err, string(output))
			errors = append(errors, errMsg)
			logger.Error("Failed to apply sysctl %s: %v", key, err)
			continue
		}

		applied[key] = valueStr
		logger.Info("Applied sysctl parameter: %s = %s", key, valueStr)
	}

	// Keys removed from the page: put back the value they had before the page
	// changed them. Without a recorded value (set by an agent before this was
	// kept) the current value stays until the next reboot.
	for key := range prevValues {
		if _, still := params[key]; still {
			continue
		}
		orig, ok := originals[key]
		if !ok {
			logger.Info("Sysctl %s removed from the page; no earlier value is known, it keeps its current value until reboot", key)
			continue
		}
		if !validSysctlKey(key) || !validSysctlValue(orig) {
			continue
		}
		if out, err := execCommand("/sbin/sysctl", "-w", key+"="+orig).CombinedOutput(); err != nil { // #nosec G204 -- key and value validated above
			errors = append(errors, fmt.Sprintf("%s: restoring %s failed: %v (output: %s)", key, orig, err, strings.TrimSpace(string(out))))
			continue
		}
		logger.Info("Sysctl %s removed from the page; restored its earlier value %s", key, orig)
	}
	kept := make(map[string]string, len(originals))
	for key, v := range originals {
		if _, still := params[key]; still {
			kept[key] = v
		}
	}

	// Make parameters persistent. When nothing applied, the file keeps its
	// keys except the removed ones (so they do not come back at boot).
	toWrite := applied
	if len(applied) == 0 {
		toWrite = map[string]string{}
		for key, v := range prevValues {
			if _, still := params[key]; still {
				toWrite[key] = v
			}
		}
	}
	if len(applied) > 0 || len(toWrite) < len(prevValues) {
		if err := w.writeAgentSysctlFile(toWrite, kept); err != nil {
			errors = append(errors, fmt.Sprintf("persistence: %v", err))
		}
	}

	if len(errors) > 0 {
		logger.Warning("Some sysctl parameters failed (%d/%d): %s", len(errors), len(params), strings.Join(errors, "; "))
		if len(applied) == 0 {
			return applied, fmt.Errorf("all parameters failed: %s", strings.Join(errors, "; "))
		}
		// Partial success: the applied parameters are live and persisted, the
		// rest is reported per key. The UI parses this exact prefix and the
		// "key: error (output: ...)" entries to mark each failed parameter.
		return applied, &partialApplyError{msg: "failed to apply some parameters: " + strings.Join(errors, "; ")}
	}

	return applied, nil
}

// agentSysctlFile holds the System Config page's sysctl values. systemd-sysctl
// reads /etc/sysctl.d in file-name order and the last value wins. The old name
// 99-privycs-agent.conf sorts before the installer's 99-privycs.conf ('-'
// before '.'), so after a reboot the installer's values replaced the page's
// (rp_filter 2 instead of the saved 1). "zz" sorts after every 99-privycs*.
const (
	agentSysctlFile       = "/etc/sysctl.d/99-zz-privycs-agent.conf"
	legacyAgentSysctlFile = "/etc/sysctl.d/99-privycs-agent.conf"
)

// migrateAgentSysctlFileName renames the page's sysctl file written by older
// agents, so its values win at the next boot without another save.
func migrateAgentSysctlFileName() {
	if !sysctlHostApplyEnabled {
		return
	}
	if _, err := os.Stat(legacyAgentSysctlFile); err != nil {
		return
	}
	if _, err := os.Stat(agentSysctlFile); err == nil {
		// Both exist: the new one is current; the old one would still be
		// read first and is overridden, but remove it to avoid confusion.
		_ = execCommand("rm", "-f", legacyAgentSysctlFile).Run()
		return
	}
	if out, err := execCommand("mv", legacyAgentSysctlFile, agentSysctlFile).CombinedOutput(); err != nil {
		logger.Warning("Could not rename %s to %s: %v (%s)", legacyAgentSysctlFile, agentSysctlFile, err, strings.TrimSpace(string(out)))
		return
	}
	logger.Info("Renamed %s to %s so the System Config values win at boot", legacyAgentSysctlFile, agentSysctlFile)
}

// makeSysctlPersistent writes sysctl parameters to /etc/sysctl.d/ for persistence
func (w *WebSocketAgent) makeSysctlPersistent(params map[string]string) error {
	return w.writeAgentSysctlFile(params, nil)
}

// sysctlOriginalPrefix marks the comment lines that keep the value a key had
// before the page changed it (sysctl ignores comments).
const sysctlOriginalPrefix = "# original: "

// readSysctlFile reads the page's sysctl file (a variable for tests).
var readSysctlFile = func() ([]byte, error) { return os.ReadFile(agentSysctlFile) }

// readSysctlValue reads a key's current value (a variable for tests). Multi-
// value keys come back with single spaces. Reading needs no root, and the
// agent's sudo rules allow only "sysctl -w" and "-p": through sudo the read
// failed and no earlier value was ever recorded.
var readSysctlValue = func(key string) (string, error) {
	out, err := execCommandWithoutSudo("/sbin/sysctl", "-n", key).Output() // #nosec G204 -- key validated by the caller
	if err != nil {
		return "", err
	}
	v := strings.Join(strings.Fields(string(out)), " ")
	if !validSysctlValue(v) {
		return "", fmt.Errorf("unusable value for %s", key)
	}
	return v, nil
}

// parseAgentSysctlFile returns the keys the page's file sets and the
// recorded earlier values. A missing file has neither.
func parseAgentSysctlFile() (values, originals map[string]string) {
	values, originals = map[string]string{}, map[string]string{}
	data, err := readSysctlFile()
	if err != nil {
		return values, originals
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		target := values
		if strings.HasPrefix(line, sysctlOriginalPrefix) {
			line = strings.TrimPrefix(line, sysctlOriginalPrefix)
			target = originals
		} else if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if k, v = strings.TrimSpace(k), strings.TrimSpace(v); k != "" {
			target[k] = v
		}
	}
	return values, originals
}

// writeAgentSysctlFile writes the page's sysctl file with the earlier values
// of its keys as comments.
func (w *WebSocketAgent) writeAgentSysctlFile(params, originals map[string]string) error {
	if !sysctlHostApplyEnabled {
		return errSysctlHostApplyDisabled
	}
	sysctlFile := agentSysctlFile

	// Build configuration file content
	var content bytes.Buffer
	content.WriteString("# Privycs Agent - System Configuration\n")
	content.WriteString(fmt.Sprintf("# Generated: %s\n", time.Now().Format(time.RFC3339)))
	content.WriteString("# DO NOT EDIT MANUALLY - Managed by Privycs Gateway\n\n")

	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		content.WriteString(fmt.Sprintf("%s = %s\n", key, params[key]))
	}
	origKeys := make([]string, 0, len(originals))
	for key := range originals {
		origKeys = append(origKeys, key)
	}
	sort.Strings(origKeys)
	if len(origKeys) > 0 {
		content.WriteString("\n# Values before Privycs changed them (restored when a key is removed)\n")
	}
	for _, key := range origKeys {
		content.WriteString(fmt.Sprintf("%s%s = %s\n", sysctlOriginalPrefix, key, originals[key]))
	}

	// Write to temp file first
	tmpFile, err := os.CreateTemp("", "privycs-sysctl-*.conf")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmpFile.Write(content.Bytes()); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	_ = tmpFile.Close()

	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		return fmt.Errorf("sudo command validation failed: %w", err)
	}

	// Use sudo to copy temp file to /etc/sysctl.d/
	cpArgs := []string{"cp", tmpPath, sysctlFile}
	if err := security.ValidateArguments(cpArgs); err != nil {
		return fmt.Errorf("argument validation failed for cp: %w", err)
	}
	cmd := execCommand(cpArgs[0], cpArgs[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to copy sysctl config file: %v (output: %s)", err, string(output))
	}

	// Set correct permissions
	chmodArgs := []string{"chmod", "0644", sysctlFile}
	if err := security.ValidateArguments(chmodArgs); err != nil {
		logger.Warning("Argument validation failed for chmod: %v", err)
	} else {
		cmd = execCommand(chmodArgs[0], chmodArgs[1:]...)
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to set permissions on sysctl config: %v (output: %s)", err, string(output))
		}
	}

	logger.Info("Sysctl parameters persisted to %s", sysctlFile)
	_ = execCommand("rm", "-f", legacyAgentSysctlFile).Run()

	// Reload sysctl to verify persistence - use sudo
	sysctlArgs := []string{"/sbin/sysctl", "-p", sysctlFile}
	if err := security.ValidateArguments(sysctlArgs); err != nil {
		logger.Warning("Argument validation failed for sysctl reload: %v", err)
	} else {
		cmd = execCommand(sysctlArgs[0], sysctlArgs[1:]...)
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to reload sysctl config: %v (output: %s)", err, string(output))
			// Don't fail here - parameters are already applied
		}
	}

	return nil
}

// reportActualState reports the actual state back to gateway after applying config via WebSocket
// pendingID is used for Two-Phase Commit tracking
func (w *WebSocketAgent) reportActualState(moduleName string, actualState json.RawMessage, status string, durationMS int, changes map[string]interface{}, errorMsg string, pendingID string) {
	changesJSON, _ := json.Marshal(changes)

	payload := map[string]interface{}{
		"module_name":       moduleName,
		"actual_state":      actualState,
		"apply_status":      status,
		"apply_duration_ms": durationMS,
		"changes_made":      string(changesJSON),
	}

	if errorMsg != "" {
		payload["error_message"] = errorMsg
	}

	// Two-Phase Commit: include pending_id if present
	if pendingID != "" {
		payload["pending_id"] = pendingID
		logger.Info("Including pending_id %s in config_applied response", pendingID)
	}

	// Send via WebSocket (using sendMessage to avoid concurrent write panic)
	msg := GatewayMessage{
		Type:      "config_applied",
		Timestamp: time.Now(),
		Data:      payload,
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send actual state report via WebSocket: %v", err)
		return
	}

	logger.Info("Reported actual state to gateway via WebSocket - module: %s, status: %s, duration: %dms, pending_id: %s", moduleName, status, durationMS, pendingID)
}

var (
	sysctlKeyPattern   = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]{0,254}$`)
	limitNOFILEPattern = regexp.MustCompile(`^([0-9]{1,20}|infinity)$`)
)

func validSysctlKey(k string) bool {
	return sysctlKeyPattern.MatchString(k) && !strings.Contains(k, "..")
}

// validSysctlValue accepts printable values without line breaks or control
// characters (multi-value sysctls use spaces or tabs).
func validSysctlValue(v string) bool {
	if v == "" || len(v) > 4096 {
		return false
	}
	for _, r := range v {
		if r == '\t' {
			continue
		}
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func validLimitNOFILE(v string) bool { return limitNOFILEPattern.MatchString(v) }
