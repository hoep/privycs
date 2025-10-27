package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// handleConfigApplied handles config_applied message from gateway (baseline restoration on reconnect)
func (w *WebSocketAgent) handleConfigApplied(msg GatewayMessage) {
	moduleName, ok := msg.Data["module_name"].(string)
	if !ok {
		log.Printf("[ERROR] Config applied message missing module_name field")
		return
	}

	// Extract applied_config from message
	appliedConfigRaw, ok := msg.Data["applied_config"]
	if !ok {
		log.Printf("[ERROR] Config applied message missing applied_config field")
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
			log.Printf("[ERROR] Failed to marshal applied_config: %v", err)
			return
		}
		appliedConfigJSON = data
	default:
		log.Printf("[ERROR] Unexpected applied_config type: %T", v)
		return
	}

	// Store baseline in agent memory based on module type
	switch moduleName {
	case "firewall_config":
		w.lastFirewallAppliedState = appliedConfigJSON
		log.Printf("[SUCCESS] Baseline restored for firewall_config (%d bytes) - drift detection active", len(appliedConfigJSON))
	case "system_config":
		// System config baseline restoration (if needed in future)
		log.Printf("[INFO] Baseline received for system_config (%d bytes)", len(appliedConfigJSON))
	case "security_metrics_config":
		// Apply security metrics configuration from baseline
		var metricsConfig struct {
			Enabled     bool `json:"enabled"`
			IntervalSec int  `json:"interval_sec"`
		}
		if err := json.Unmarshal(appliedConfigJSON, &metricsConfig); err != nil {
			log.Printf("[ERROR] Failed to parse security metrics config baseline: %v", err)
		} else if metricsConfig.IntervalSec > 0 {
			w.UpdateSecurityMetricsInterval(metricsConfig.IntervalSec)
			log.Printf("[SUCCESS] Baseline restored for security_metrics_config: interval=%ds, enabled=%v", metricsConfig.IntervalSec, metricsConfig.Enabled)
		}
	default:
		log.Printf("[INFO] Baseline received for module %s (%d bytes)", moduleName, len(appliedConfigJSON))
	}
}

// handleConfigUpdated handles config_updated notification from gateway via WebSocket
func (w *WebSocketAgent) handleConfigUpdated(msg GatewayMessage) {
	moduleName, ok := msg.Data["module_name"].(string)
	if !ok {
		log.Printf("[ERROR] Config update notification missing module_name field")
		return
	}

	moduleVersion, _ := msg.Data["module_version"].(float64) // JSON numbers are float64
	autoApply, _ := msg.Data["auto_apply"].(bool)
	pendingID, _ := msg.Data["pending_id"].(string) // Two-Phase Commit tracking

	log.Printf("[INFO] Received config update via WebSocket for module: %s (version: %.0f, auto_apply: %v, pending_id: %s)", moduleName, moduleVersion, autoApply, pendingID)

	// Extract desired_state from WebSocket message
	desiredStateRaw, ok := msg.Data["desired_state"]
	if !ok {
		log.Printf("[ERROR] Config update notification missing desired_state field")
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
			log.Printf("[ERROR] Failed to marshal desired_state: %v", err)
			return
		}
		desiredState = data
	default:
		log.Printf("[ERROR] Unexpected desired_state type: %T", v)
		return
	}

	// Apply config directly (no HTTP fetch needed - pure WebSocket communication)
	if err := w.applyModuleConfig(moduleName, desiredState, pendingID); err != nil {
		log.Printf("[ERROR] Failed to apply config for module %s: %v", moduleName, err)
	}
}

// applyModuleConfig applies configuration based on module type
func (w *WebSocketAgent) applyModuleConfig(moduleName string, desiredState json.RawMessage, pendingID string) error {
	startTime := time.Now()

	log.Printf("[INFO] Applying configuration for module: %s (pending_id: %s)", moduleName, pendingID)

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
		log.Printf("[INFO] Endpoint config handled separately")
		return nil
	default:
		return fmt.Errorf("unknown module type: %s", moduleName)
	}

	applyDuration := int(time.Since(startTime).Milliseconds())

	// Report actual state back to gateway with pending_id for Two-Phase Commit
	if err != nil {
		w.reportActualState(moduleName, desiredState, "failed", applyDuration, nil, err.Error(), pendingID)
		return err
	}

	// For firewall_config, use actual applied state instead of desired state
	actualState := desiredState
	if moduleName == "firewall_config" && w.lastFirewallAppliedState != nil {
		actualState = w.lastFirewallAppliedState
		log.Printf("[INFO] Using actual firewall state (%d bytes) for reporting", len(actualState))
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
	log.Printf("[INFO] Security metrics interval updated to %d seconds", metricsConfig.IntervalSec)
	w.UpdateSecurityMetricsInterval(metricsConfig.IntervalSec)
	changesApplied["interval_sec"] = metricsConfig.IntervalSec
	changesApplied["enabled"] = metricsConfig.Enabled

	log.Printf("[SUCCESS] Security metrics configuration applied: enabled=%v, interval=%ds", metricsConfig.Enabled, metricsConfig.IntervalSec)

	return changesApplied, nil
}

// applySystemConfig applies system configuration (sysctl, packages, kernel modules)
func (w *WebSocketAgent) applySystemConfig(desiredState json.RawMessage) (map[string]interface{}, error) {
	var systemConfig struct {
		Sysctl        map[string]interface{} `json:"sysctl"`
		Packages      []interface{}          `json:"packages"`
		KernelModules []interface{}          `json:"kernel_modules"`
	}

	if err := json.Unmarshal(desiredState, &systemConfig); err != nil {
		return nil, fmt.Errorf("failed to parse system config: %w", err)
	}

	changesApplied := make(map[string]interface{})
	var errors []string

	// Apply sysctl parameters
	if len(systemConfig.Sysctl) > 0 {
		sysctlChanges, err := w.applySysctlParameters(systemConfig.Sysctl)
		if err != nil {
			errors = append(errors, fmt.Sprintf("sysctl: %v", err))
		} else {
			changesApplied["sysctl"] = sysctlChanges
			log.Printf("[SUCCESS] Applied %d sysctl parameters", len(sysctlChanges))
		}
	}

	// TODO: Apply packages (future implementation)
	if len(systemConfig.Packages) > 0 {
		log.Printf("[INFO] Package management not yet implemented (%d packages requested)", len(systemConfig.Packages))
	}

	// TODO: Apply kernel modules (future implementation)
	if len(systemConfig.KernelModules) > 0 {
		log.Printf("[INFO] Kernel module management not yet implemented (%d modules requested)", len(systemConfig.KernelModules))
	}

	if len(errors) > 0 {
		return changesApplied, fmt.Errorf("errors occurred: %s", strings.Join(errors, "; "))
	}

	return changesApplied, nil
}

// applySysctlParameters applies sysctl parameters and makes them persistent
func (w *WebSocketAgent) applySysctlParameters(params map[string]interface{}) (map[string]string, error) {
	applied := make(map[string]string)
	var errors []string

	log.Printf("[INFO] Applying %d sysctl parameters", len(params))

	// Apply each parameter via sysctl -w
	for key, value := range params {
		valueStr := fmt.Sprintf("%v", value)

		// Validate sudo command
		if err := security.ValidateCommand("sudo"); err != nil {
			errMsg := fmt.Sprintf("%s: command validation failed: %v", key, err)
			errors = append(errors, errMsg)
			log.Printf("[ERROR] Failed to validate sudo command for sysctl %s: %v", key, err)
			continue
		}

		// Build arguments
		cmdArgs := []string{"/sbin/sysctl", "-w", fmt.Sprintf("%s=%s", key, valueStr)}
		if err := security.ValidateArguments(cmdArgs); err != nil {
			errMsg := fmt.Sprintf("%s: argument validation failed: %v", key, err)
			errors = append(errors, errMsg)
			log.Printf("[ERROR] Failed to validate arguments for sysctl %s: %v", key, err)
			continue
		}

		// Apply parameter immediately - use sudo since agent runs as non-root user
		cmd := exec.Command("sudo", cmdArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
		output, err := cmd.CombinedOutput()
		if err != nil {
			errMsg := fmt.Sprintf("%s: %v (output: %s)", key, err, string(output))
			errors = append(errors, errMsg)
			log.Printf("[ERROR] Failed to apply sysctl %s: %v", key, err)
			continue
		}

		applied[key] = valueStr
		log.Printf("[SUCCESS] Applied sysctl parameter: %s = %s", key, valueStr)
	}

	// Make parameters persistent
	if len(applied) > 0 {
		if err := w.makeSysctlPersistent(applied); err != nil {
			errors = append(errors, fmt.Sprintf("persistence: %v", err))
		}
	}

	if len(errors) > 0 {
		return applied, fmt.Errorf("failed to apply some parameters: %s", strings.Join(errors, "; "))
	}

	return applied, nil
}

// makeSysctlPersistent writes sysctl parameters to /etc/sysctl.d/ for persistence
func (w *WebSocketAgent) makeSysctlPersistent(params map[string]string) error {
	// Use /etc/sysctl.d/99-privycs-agent.conf for persistence
	sysctlFile := "/etc/sysctl.d/99-privycs-agent.conf"

	// Build configuration file content
	var content bytes.Buffer
	content.WriteString("# Privycs Agent - System Configuration\n")
	content.WriteString(fmt.Sprintf("# Generated: %s\n", time.Now().Format(time.RFC3339)))
	content.WriteString("# DO NOT EDIT MANUALLY - Managed by Privycs Gateway\n\n")

	// Sort keys for consistent output
	for key, value := range params {
		content.WriteString(fmt.Sprintf("%s = %s\n", key, value))
	}

	// Write to temp file first
	tmpFile, err := os.CreateTemp("", "privycs-sysctl-*.conf")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.Write(content.Bytes()); err != nil {
		if err := tmpFile.Close(); err != nil {
			// Failed to close tmpFile
		}
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		// Failed to close tmpFile
	}

	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		return fmt.Errorf("sudo command validation failed: %w", err)
	}

	// Use sudo to copy temp file to /etc/sysctl.d/
	cpArgs := []string{"cp", tmpPath, sysctlFile}
	if err := security.ValidateArguments(cpArgs); err != nil {
		return fmt.Errorf("argument validation failed for cp: %w", err)
	}
	cmd := exec.Command("sudo", cpArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to copy sysctl config file: %v (output: %s)", err, string(output))
	}

	// Set correct permissions
	chmodArgs := []string{"chmod", "0644", sysctlFile}
	if err := security.ValidateArguments(chmodArgs); err != nil {
		log.Printf("[WARNING] Argument validation failed for chmod: %v", err)
	} else {
		cmd = exec.Command("sudo", chmodArgs...)
		if output, err := cmd.CombinedOutput(); err != nil {
			log.Printf("[WARNING] Failed to set permissions on sysctl config: %v (output: %s)", err, string(output))
		}
	}

	log.Printf("[SUCCESS] Sysctl parameters persisted to %s", sysctlFile)

	// Reload sysctl to verify persistence - use sudo
	sysctlArgs := []string{"/sbin/sysctl", "-p", sysctlFile}
	if err := security.ValidateArguments(sysctlArgs); err != nil {
		log.Printf("[WARNING] Argument validation failed for sysctl reload: %v", err)
	} else {
		cmd = exec.Command("sudo", sysctlArgs...)
		if output, err := cmd.CombinedOutput(); err != nil {
			log.Printf("[WARNING] Failed to reload sysctl config: %v (output: %s)", err, string(output))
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
		log.Printf("[INFO] Including pending_id %s in config_applied response", pendingID)
	}

	// Send via WebSocket (using sendMessage to avoid concurrent write panic)
	msg := GatewayMessage{
		Type:      "config_applied",
		Timestamp: time.Now(),
		Data:      payload,
	}

	if err := w.sendMessage(msg); err != nil {
		log.Printf("[ERROR] Failed to send actual state report via WebSocket: %v", err)
		return
	}

	log.Printf("[SUCCESS] Reported actual state to gateway via WebSocket - module: %s, status: %s, duration: %dms, pending_id: %s", moduleName, status, durationMS, pendingID)
}
