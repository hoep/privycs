package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SYSTEM UPDATES COMMANDS - APT Package Management
// ============================================================================
//
// This file implements commands for checking and performing system updates
// on the agent host. Supports Debian/Ubuntu systems with apt package manager.
//
// Commands:
// - system_check_updates: Check for available package updates
// - system_upgrade: Perform system upgrade with real-time output streaming

// PackageInfo represents information about an upgradable package
type PackageInfo struct {
	Name           string `json:"name"`
	CurrentVersion string `json:"currentVersion"`
	NewVersion     string `json:"newVersion"`
	Arch           string `json:"arch"`
	Source         string `json:"source,omitempty"`
}

// systemCheckUpdates checks for available system updates
func (w *WebSocketAgent) systemCheckUpdates(args map[string]interface{}) *CommandResult {
	logger.Info("Checking for system updates")

	// Get OS info
	osInfo := getAgentOSInfo()

	// Update package lists first
	updateCmd := exec.Command("apt-get", "update")
	updateCmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	if err := updateCmd.Run(); err != nil {
		logger.Warning("apt-get update failed: %v", err)
		// Continue anyway to show cached results
	}

	// Get upgradable packages
	packages, err := getAgentUpgradablePackages()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to check updates: %v", err),
		}
	}

	// Send result back to gateway
	w.sendUpdateResult("update_check_result", map[string]interface{}{
		"packages": packages,
		"os_info":  osInfo,
		"count":    len(packages),
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"packages": packages,
			"os_info":  osInfo,
			"count":    len(packages),
		},
	}
}

// systemUpgrade performs a full system upgrade with real-time output streaming
func (w *WebSocketAgent) systemUpgrade(args map[string]interface{}) *CommandResult {
	logger.Info("Starting system upgrade")

	// Send initial status
	w.sendUpgradeOutput("info", "Starting system upgrade...")

	// Run apt-get upgrade with real-time output
	cmd := exec.Command("apt-get", "upgrade", "-y")
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		errMsg := fmt.Sprintf("Failed to create stdout pipe: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		errMsg := fmt.Sprintf("Failed to create stderr pipe: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	if err := cmd.Start(); err != nil {
		errMsg := fmt.Sprintf("Failed to start upgrade: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	// Stream stdout
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			lineType := classifyAgentOutputLine(line)
			w.sendUpgradeOutput(lineType, line)
		}
	}()

	// Stream stderr
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			w.sendUpgradeOutput("warning", line)
		}
	}()

	// Wait for completion
	if err := cmd.Wait(); err != nil {
		errMsg := fmt.Sprintf("Upgrade failed: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	w.sendUpgradeOutput("success", "System upgrade completed successfully!")
	w.sendUpgradeComplete(true, "")

	return &CommandResult{
		Success: true,
		Result:  "System upgrade completed successfully",
	}
}

// sendUpdateResult sends an update result message to the gateway
func (w *WebSocketAgent) sendUpdateResult(resultType string, data map[string]interface{}) {
	msg := GatewayMessage{
		Type:      resultType,
		Timestamp: time.Now(),
		Data:      data,
	}
	w.sendMessage(msg)
}

// sendUpgradeOutput sends an upgrade output line to the gateway
func (w *WebSocketAgent) sendUpgradeOutput(lineType, text string) {
	msg := GatewayMessage{
		Type:      "upgrade_output",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"line":      text,
			"line_type": lineType,
		},
	}
	w.sendMessage(msg)
}

// sendUpgradeComplete sends an upgrade completion message to the gateway
func (w *WebSocketAgent) sendUpgradeComplete(success bool, errorMsg string) {
	msg := GatewayMessage{
		Type:      "upgrade_complete",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success": success,
			"error":   errorMsg,
		},
	}
	w.sendMessage(msg)
}

// Helper functions

func classifyAgentOutputLine(line string) string {
	lowerLine := strings.ToLower(line)
	if strings.Contains(lowerLine, "error") || strings.Contains(lowerLine, "failed") {
		return "error"
	}
	if strings.Contains(lowerLine, "warning") || strings.Contains(lowerLine, "warn") {
		return "warning"
	}
	if strings.Contains(lowerLine, "done") || strings.Contains(lowerLine, "complete") ||
		strings.Contains(lowerLine, "unpacking") || strings.Contains(lowerLine, "setting up") {
		return "success"
	}
	return "info"
}

func getAgentOSInfo() string {
	// Try to read from /etc/os-release
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Unknown"
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			value := strings.TrimPrefix(line, "PRETTY_NAME=")
			value = strings.Trim(value, "\"")
			return value
		}
	}

	return "Linux"
}

func getAgentUpgradablePackages() ([]PackageInfo, error) {
	cmd := exec.Command("apt", "list", "--upgradable")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list upgradable packages: %w", err)
	}

	var packages []PackageInfo
	lines := strings.Split(string(output), "\n")

	// Pattern: package/source version arch [upgradable from: old_version]
	pattern := regexp.MustCompile(`^([^/]+)/([^\s]+)\s+([^\s]+)\s+([^\s]+)\s+\[upgradable from:\s+([^\]]+)\]`)

	for _, line := range lines {
		if strings.HasPrefix(line, "Listing...") || line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 6 {
			packages = append(packages, PackageInfo{
				Name:           matches[1],
				Source:         matches[2],
				NewVersion:     matches[3],
				Arch:           matches[4],
				CurrentVersion: matches[5],
			})
		}
	}

	return packages, nil
}
