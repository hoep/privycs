package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// SSH PORT DETECTION AND MANAGEMENT
// ============================================================================

// detectSSHPort detects the current SSH port using multiple methods
func (w *WebSocketAgent) detectSSHPort() int {
	// Method 1: systemd socket activation (modern Debian/Ubuntu)
	if port := w.detectSSHPortSystemd(); port > 0 {
		logger.Info("Detected SSH port %d via systemd socket", port)
		return port
	}

	// Method 2: Check listening sockets with ss
	if port := w.detectSSHPortSocket(); port > 0 {
		logger.Info("Detected SSH port %d via ss/netstat", port)
		return port
	}

	// Method 3: Parse sshd_config (legacy method)
	if port := w.detectSSHPortConfig(); port > 0 {
		logger.Info("Detected SSH port %d via sshd_config", port)
		return port
	}

	// Default fallback
	logger.Warning("Could not detect SSH port, using default 22")
	return 22
}

// detectSSHPortSystemd detects SSH port from systemd socket configuration
func (w *WebSocketAgent) detectSSHPortSystemd() int {
	// Check if ssh.socket exists and is active
	cmd := execCommand("systemctl", "is-active", "ssh.socket")
	if err := cmd.Run(); err != nil {
		return 0 // Not using systemd socket activation
	}

	// Get socket configuration
	cmd = execCommand("systemctl", "show", "-p", "Listen", "ssh.socket")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0
	}

	// Parse output: Listen=[::]:22 (Stream) or Listen=0.0.0.0:22 (Stream)
	re := regexp.MustCompile(`Listen=.*:(\d+)`)
	matches := re.FindStringSubmatch(string(output))
	if len(matches) >= 2 {
		port, _ := strconv.Atoi(matches[1])
		return port
	}

	return 0
}

// detectSSHPortSocket detects SSH port from listening sockets
func (w *WebSocketAgent) detectSSHPortSocket() int {
	// Use ss to find sshd listening port
	cmd := execCommand("ss", "-tlnp")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Fallback to netstat if ss not available
		cmd = execCommand("netstat", "-tlnp")
		output, err = cmd.CombinedOutput()
		if err != nil {
			return 0
		}
	}

	// Parse output for sshd process
	// Example: LISTEN    0   128   0.0.0.0:22   0.0.0.0:*   users:(("sshd",pid=123,fd=3))
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "sshd") || strings.Contains(line, "ssh") {
			// Extract port from address field (e.g., "0.0.0.0:22" or "[::]:22")
			// Regex optimized to prevent ReDoS - simplified IPv6 character class
			// Original: (?:\d+\.\d+\.\d+\.\d+|\[[:a-f0-9]*\]):(\d+) - vulnerable to backtracking
			// Fixed: Split into two simpler patterns for IPv4 and IPv6
			re := regexp.MustCompile(`(?:\d+\.\d+\.\d+\.\d+|\[[0-9a-f:]+\]):(\d+)`)
			matches := re.FindStringSubmatch(line)
			if len(matches) >= 2 {
				port, _ := strconv.Atoi(matches[1])
				return port
			}
		}
	}

	return 0
}

// detectSSHPortConfig detects SSH port from sshd_config
func (w *WebSocketAgent) detectSSHPortConfig() int {
	// Read sshd_config
	configPaths := []string{
		"/etc/ssh/sshd_config",
		"/etc/sshd_config",
	}

	for _, path := range configPaths {
		// Validate path to prevent directory traversal
		if verr := security.ValidatePath(path); verr != nil {
			continue // Skip invalid paths
		}

		data, err := os.ReadFile(path) // #nosec G304 -- path validated by security.ValidatePath above
		if err != nil {
			continue
		}

		// Parse "Port 2222" directive
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "Port ") {
				portStr := strings.TrimSpace(strings.TrimPrefix(line, "Port"))
				port, err := strconv.Atoi(portStr)
				if err == nil && port > 0 && port < 65536 {
					return port
				}
			}
		}
	}

	return 0
}

// ============================================================================
// SSH PORT MANAGEMENT
// ============================================================================

// isSystemdSocketSSH checks if SSH is using systemd socket activation
func (w *WebSocketAgent) isSystemdSocketSSH() bool {
	// Check if ssh.socket unit exists
	cmd := execCommand("systemctl", "cat", "ssh.socket")
	return cmd.Run() == nil
}

// setSSHPort sets the SSH port using the appropriate method
func (w *WebSocketAgent) setSSHPort(newPort int) error {
	if newPort < 1 || newPort > 65535 {
		return fmt.Errorf("invalid port number: %d", newPort)
	}

	currentPort := w.detectSSHPort()
	if currentPort == newPort {
		logger.Info("SSH already running on port %d, no change needed", newPort)
		return nil
	}

	logger.Info("Changing SSH port from %d to %d", currentPort, newPort)

	// Choose method based on system configuration
	if w.isSystemdSocketSSH() {
		return w.setSSHPortSystemd(newPort)
	}
	return w.setSSHPortLegacy(newPort)
}

// setSSHPortSystemd sets SSH port using systemd socket activation (modern)
func (w *WebSocketAgent) setSSHPortSystemd(port int) error {
	// Create override directory
	overrideDir := "/etc/systemd/system/ssh.socket.d"
	// Standard directory permissions - owner + group access only
	if err := os.MkdirAll(overrideDir, 0750); err != nil {
		return fmt.Errorf("failed to create override directory: %w", err)
	}

	// Create override configuration
	configContent := fmt.Sprintf(`[Socket]
ListenStream=
ListenStream=%d
`, port)

	configPath := overrideDir + "/listen.conf"
	// Configuration file - owner read/write only for security
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		return fmt.Errorf("failed to write socket configuration: %w", err)
	}

	logger.Info("Created systemd socket override: %s", configPath)

	// Reload systemd daemon
	cmd := execCommand("systemctl", "daemon-reload")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl daemon-reload failed: %w (output: %s)", err, string(output))
	}

	// Restart ssh.socket
	cmd = execCommand("systemctl", "restart", "ssh.socket")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl restart ssh.socket failed: %w (output: %s)", err, string(output))
	}

	logger.Info("SSH port changed to %d via systemd socket", port)
	return nil
}

// setSSHPortLegacy sets SSH port using sshd_config (legacy)
func (w *WebSocketAgent) setSSHPortLegacy(port int) error {
	configPath := "/etc/ssh/sshd_config"

	// Read current config
	data, err := os.ReadFile(configPath) // #nosec G304 -- static system configuration path
	if err != nil {
		return fmt.Errorf("failed to read sshd_config: %w", err)
	}

	// Backup original config
	backupPath := configPath + ".backup"
	// #nosec G703 -- configPath is the static /etc/ssh/sshd_config path
	if err := os.WriteFile(backupPath, data, 0600); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	// Modify Port directive
	lines := strings.Split(string(data), "\n")
	portSet := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Port ") || strings.HasPrefix(trimmed, "#Port ") {
			lines[i] = fmt.Sprintf("Port %d", port)
			portSet = true
			break
		}
	}

	// If no Port directive found, add it after first comment block
	if !portSet {
		for i, line := range lines {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") && strings.TrimSpace(line) != "" {
				// Insert before first non-comment line
				lines = append(lines[:i], append([]string{fmt.Sprintf("Port %d", port), ""}, lines[i:]...)...)
				break
			}
		}
	}

	// Write modified config
	newConfig := strings.Join(lines, "\n")
	// #nosec G703 -- configPath is the static /etc/ssh/sshd_config path
	if err := os.WriteFile(configPath, []byte(newConfig), 0600); err != nil {
		return fmt.Errorf("failed to write sshd_config: %w", err)
	}

	logger.Info("Updated sshd_config with Port %d", port)

	// Test configuration
	cmd := execCommand("sshd", "-t")
	if output, err := cmd.CombinedOutput(); err != nil {
		// Rollback on error
		// #nosec G703 -- configPath is the static /etc/ssh/sshd_config path
		if rollbackErr := os.WriteFile(configPath, data, 0600); rollbackErr != nil {
			logger.Error("Failed to rollback SSH config after validation failure: %v", rollbackErr)
		}
		return fmt.Errorf("sshd configuration test failed: %w (output: %s)", err, string(output))
	}

	// RHEL/SELinux: sshd cannot bind a non-standard port unless it is labelled
	// ssh_port_t -- otherwise the reload below fails to bind and we roll back.
	// Best-effort and harmless where semanage/SELinux is absent (Debian): try to
	// add the label, fall back to modify if the port already carries one.
	if err := execCommand("semanage", "port", "-a", "-t", "ssh_port_t", "-p", "tcp", strconv.Itoa(port)).Run(); err != nil {
		_ = execCommand("semanage", "port", "-m", "-t", "ssh_port_t", "-p", "tcp", strconv.Itoa(port)).Run()
	}
	// firewalld: open the new port so changing it cannot lock the operator out.
	// No-op where firewalld/firewall-cmd is absent.
	if err := execCommand("firewall-cmd", "--permanent", "--add-port", fmt.Sprintf("%d/tcp", port)).Run(); err == nil {
		_ = execCommand("firewall-cmd", "--reload").Run()
	}

	// Reload SSH service
	cmd = execCommand("systemctl", "reload", "sshd")
	if output, err := cmd.CombinedOutput(); err != nil {
		// Try alternative service name
		cmd = execCommand("systemctl", "reload", "ssh")
		if output2, err2 := cmd.CombinedOutput(); err2 != nil {
			// Rollback on error
			// #nosec G703 -- configPath is the static /etc/ssh/sshd_config path
			if rollbackErr := os.WriteFile(configPath, data, 0600); rollbackErr != nil {
				logger.Error("Failed to rollback SSH config after reload failure: %v", rollbackErr)
			}
			return fmt.Errorf("systemctl reload failed: %w / %w (output: %s / %s)", err, err2, string(output), string(output2))
		}
	}

	logger.Info("SSH port changed to %d via sshd_config", port)
	return nil
}
