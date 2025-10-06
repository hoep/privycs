package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

// convertWebSocketToHTTPURL converts WebSocket URL to HTTP URL
// wss://gateway.privycs.com/ws/agent → https://gateway.privycs.com
// ws://localhost:8090/ws/agent → http://localhost:8090
func (w *WebSocketAgent) convertWebSocketToHTTPURL(wsURL string) string {
	if wsURL == "" {
		return "http://localhost:8090"
	}

	parsedURL, err := url.Parse(wsURL)
	if err != nil {
		log.Printf("[WARNING] Failed to parse WebSocket URL %s: %v, using default", wsURL, err)
		return "http://localhost:8090"
	}

	// Convert scheme: wss → https, ws → http
	httpScheme := "http"
	if parsedURL.Scheme == "wss" {
		httpScheme = "https"
	}

	// Build HTTP URL without the WebSocket path
	httpURL := fmt.Sprintf("%s://%s", httpScheme, parsedURL.Host)

	log.Printf("[DEBUG] Converted WebSocket URL %s to HTTP URL %s", wsURL, httpURL)
	return httpURL
}

// handleConfigUpdated handles config_updated notification from gateway
func (w *WebSocketAgent) handleConfigUpdated(msg GatewayMessage) {
	module, ok := msg.Data["module"].(string)
	if !ok {
		log.Printf("[ERROR] Config update notification missing module field")
		return
	}

	log.Printf("[INFO] Received config update notification for module: %s", module)

	// Fetch full config from gateway
	if err := w.fetchAndApplyConfig(module); err != nil {
		log.Printf("[ERROR] Failed to fetch and apply config for module %s: %v", module, err)
	}
}

// fetchAndApplyConfig fetches the latest config from gateway and applies it
func (w *WebSocketAgent) fetchAndApplyConfig(moduleName string) error {
	// Convert WebSocket URL to HTTP URL for API access
	gatewayURL := w.convertWebSocketToHTTPURL(w.config.GatewayURL)

	// Use agent-specific endpoint for config fetch
	url := fmt.Sprintf("%s/api/v1/agent/%s/desired-state/%s", gatewayURL, w.config.AgentID, moduleName)

	// Create request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Add agent token for authentication
	if w.config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+w.config.Token)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch config from gateway: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gateway returned status %d", resp.StatusCode)
	}

	// Gateway returns AgentConfigModule struct directly
	var configResp struct {
		ModuleName   string          `json:"module_name"`
		DesiredState json.RawMessage `json:"desired_state"`
		Status       string          `json:"status"`
		AutoApply    bool            `json:"auto_apply"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&configResp); err != nil {
		return fmt.Errorf("failed to decode config response: %w", err)
	}

	log.Printf("[INFO] Fetched config for module %s: status=%s, auto_apply=%v", configResp.ModuleName, configResp.Status, configResp.AutoApply)
	return w.applyModuleConfig(moduleName, configResp.DesiredState)
}

// applyModuleConfig applies configuration based on module type
func (w *WebSocketAgent) applyModuleConfig(moduleName string, desiredState json.RawMessage) error {
	startTime := time.Now()

	log.Printf("[INFO] Applying configuration for module: %s", moduleName)

	var err error
	var changesApplied map[string]interface{}

	switch moduleName {
	case "system_config":
		changesApplied, err = w.applySystemConfig(desiredState)
	case "endpoint":
		// Endpoint config is handled via handleConfigUpdate
		log.Printf("[INFO] Endpoint config handled separately")
		return nil
	default:
		return fmt.Errorf("unknown module type: %s", moduleName)
	}

	applyDuration := int(time.Since(startTime).Milliseconds())

	// Report actual state back to gateway
	if err != nil {
		w.reportActualState(moduleName, desiredState, "failed", applyDuration, nil, err.Error())
		return err
	}

	w.reportActualState(moduleName, desiredState, "success", applyDuration, changesApplied, "")
	return nil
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

		// Apply parameter immediately - use sudo since agent runs as non-root user
		cmd := exec.Command("sudo", "/sbin/sysctl", "-w", fmt.Sprintf("%s=%s", key, valueStr))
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
		tmpFile.Close()
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	tmpFile.Close()

	// Use sudo to copy temp file to /etc/sysctl.d/
	cmd := exec.Command("sudo", "cp", tmpPath, sysctlFile)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to copy sysctl config file: %v (output: %s)", err, string(output))
	}

	// Set correct permissions
	cmd = exec.Command("sudo", "chmod", "0644", sysctlFile)
	if output, err := cmd.CombinedOutput(); err != nil {
		log.Printf("[WARNING] Failed to set permissions on sysctl config: %v (output: %s)", err, string(output))
	}

	log.Printf("[SUCCESS] Sysctl parameters persisted to %s", sysctlFile)

	// Reload sysctl to verify persistence - use sudo
	cmd = exec.Command("sudo", "/sbin/sysctl", "-p", sysctlFile)
	if output, err := cmd.CombinedOutput(); err != nil {
		log.Printf("[WARNING] Failed to reload sysctl config: %v (output: %s)", err, string(output))
		// Don't fail here - parameters are already applied
	}

	return nil
}

// reportActualState reports the actual state back to gateway after applying config via WebSocket
func (w *WebSocketAgent) reportActualState(moduleName string, actualState json.RawMessage, status string, durationMS int, changes map[string]interface{}, errorMsg string) {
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

	// Send via WebSocket
	msg := GatewayMessage{
		Type:      "config_applied",
		Timestamp: time.Now(),
		Data:      payload,
	}

	if err := w.conn.WriteJSON(msg); err != nil {
		log.Printf("[ERROR] Failed to send actual state report via WebSocket: %v", err)
		return
	}

	log.Printf("[SUCCESS] Reported actual state to gateway via WebSocket - module: %s, status: %s, duration: %dms", moduleName, status, durationMS)
}
