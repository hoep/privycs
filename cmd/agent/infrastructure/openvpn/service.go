package openvpn

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ============================================================================
// OpenVPN Service Control - Start/Stop/Restart Operations
// ============================================================================

// StartInstance starts an OpenVPN instance
func (m *OpenVPNManager) StartInstance(name string) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[name]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", name)}
	}

	if instance.Status == "active" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s is already running", name)}
	}

	// Try systemd first if enabled
	if instance.SystemdUnit != "" {
		return m.startViaSystemd(instance)
	}

	// Direct start via openvpn command
	return m.startDirect(instance)
}

// StopInstance stops an OpenVPN instance
func (m *OpenVPNManager) StopInstance(name string) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[name]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", name)}
	}

	// Try systemd first if enabled
	if instance.SystemdUnit != "" {
		return m.stopViaSystemd(instance)
	}

	// Direct stop via kill
	return m.stopDirect(instance)
}

// RestartInstance restarts an OpenVPN instance
func (m *OpenVPNManager) RestartInstance(name string) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[name]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", name)}
	}

	// Try systemd first if enabled
	if instance.SystemdUnit != "" {
		return m.restartViaSystemd(instance)
	}

	// Manual stop then start
	m.mu.Unlock()
	stopResult := m.StopInstance(name)
	if !stopResult.Success {
		m.mu.Lock()
		return stopResult
	}

	// Wait for clean shutdown
	time.Sleep(2 * time.Second)

	startResult := m.StartInstance(name)
	m.mu.Lock()
	return startResult
}

// ReloadInstance sends SIGHUP to reload configuration (if supported)
func (m *OpenVPNManager) ReloadInstance(name string) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[name]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", name)}
	}

	if instance.ProcessID <= 0 {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s is not running", name)}
	}

	// Send SIGHUP
	// #nosec G204 -- PID is internal tracking value, not user input
	cmd := exec.Command("kill", "-HUP", strconv.Itoa(instance.ProcessID))
	if err := cmd.Run(); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to send SIGHUP: %v", err)}
	}

	return &CommandResult{Success: true}
}

// EnableAutostart enables systemd autostart for an instance
func (m *OpenVPNManager) EnableAutostart(name string) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[name]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", name)}
	}

	unit := m.getSystemdUnit(instance)

	// #nosec G204 -- unit name is generated from validated instance name
	cmd := exec.Command("systemctl", "enable", unit)
	if err := cmd.Run(); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to enable systemd unit: %v", err)}
	}

	instance.SystemdEnabled = true
	instance.SystemdUnit = unit

	return &CommandResult{Success: true}
}

// DisableAutostart disables systemd autostart for an instance
func (m *OpenVPNManager) DisableAutostart(name string) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[name]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", name)}
	}

	if instance.SystemdUnit == "" {
		return &CommandResult{Success: true} // Already disabled
	}

	// #nosec G204 -- unit name is from tracked instance
	cmd := exec.Command("systemctl", "disable", instance.SystemdUnit)
	if err := cmd.Run(); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to disable systemd unit: %v", err)}
	}

	instance.SystemdEnabled = false

	return &CommandResult{Success: true}
}

// ============================================================================
// Internal Service Control Methods
// ============================================================================

func (m *OpenVPNManager) startViaSystemd(instance *Instance) *CommandResult {
	unit := instance.SystemdUnit
	if unit == "" {
		unit = m.getSystemdUnit(instance)
	}

	// #nosec G204 -- unit name is generated from validated instance name
	cmd := exec.Command("systemctl", "start", unit)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("systemctl start failed: %v - %s", err, string(output)),
		}
	}

	// Get PID
	instance.ProcessID = m.getSystemdPID(unit)
	instance.Status = "active"
	now := time.Now()
	instance.StartedAt = &now

	return &CommandResult{
		Success: true,
		Data: map[string]interface{}{
			"pid":  instance.ProcessID,
			"unit": unit,
		},
	}
}

func (m *OpenVPNManager) stopViaSystemd(instance *Instance) *CommandResult {
	unit := instance.SystemdUnit
	if unit == "" {
		unit = m.getSystemdUnit(instance)
	}

	// #nosec G204 -- unit name is generated from validated instance name
	cmd := exec.Command("systemctl", "stop", unit)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("systemctl stop failed: %v - %s", err, string(output)),
		}
	}

	instance.ProcessID = 0
	instance.Status = "inactive"
	instance.StartedAt = nil

	return &CommandResult{Success: true}
}

func (m *OpenVPNManager) restartViaSystemd(instance *Instance) *CommandResult {
	unit := instance.SystemdUnit
	if unit == "" {
		unit = m.getSystemdUnit(instance)
	}

	// #nosec G204 -- unit name is generated from validated instance name
	cmd := exec.Command("systemctl", "restart", unit)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("systemctl restart failed: %v - %s", err, string(output)),
		}
	}

	// Get new PID
	instance.ProcessID = m.getSystemdPID(unit)
	instance.Status = "active"
	now := time.Now()
	instance.StartedAt = &now

	return &CommandResult{
		Success: true,
		Data: map[string]interface{}{
			"pid":  instance.ProcessID,
			"unit": unit,
		},
	}
}

func (m *OpenVPNManager) startDirect(instance *Instance) *CommandResult {
	if instance.ConfigFilePath == "" {
		return &CommandResult{Success: false, Error: "no config file path"}
	}

	// Verify config file exists
	if _, err := os.Stat(instance.ConfigFilePath); os.IsNotExist(err) {
		return &CommandResult{Success: false, Error: fmt.Sprintf("config file not found: %s", instance.ConfigFilePath)}
	}

	// Build command arguments
	args := []string{
		"--config", instance.ConfigFilePath,
		"--daemon",
	}

	// Add PID file for tracking
	pidFile := filepath.Join("/var/run/openvpn", fmt.Sprintf("%s.pid", instance.Name))
	args = append(args, "--writepid", pidFile)

	// Start openvpn
	// #nosec G204 -- config path is from managed instance, arguments are hardcoded
	cmd := exec.Command("openvpn", args...)
	if err := cmd.Start(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start openvpn: %v", err),
		}
	}

	// Wait a moment and check PID file
	time.Sleep(1 * time.Second)
	pid := m.readPIDFile(pidFile)
	if pid > 0 {
		instance.ProcessID = pid
		instance.Status = "active"
		now := time.Now()
		instance.StartedAt = &now
	}

	return &CommandResult{
		Success: true,
		Data: map[string]interface{}{
			"pid": instance.ProcessID,
		},
	}
}

func (m *OpenVPNManager) stopDirect(instance *Instance) *CommandResult {
	if instance.ProcessID <= 0 {
		// Try to find PID from PID file
		pidFile := filepath.Join("/var/run/openvpn", fmt.Sprintf("%s.pid", instance.Name))
		instance.ProcessID = m.readPIDFile(pidFile)
	}

	if instance.ProcessID <= 0 {
		instance.Status = "inactive"
		return &CommandResult{Success: true} // Already stopped
	}

	// Send SIGTERM first for graceful shutdown
	// #nosec G204 -- PID is internal tracking value
	cmd := exec.Command("kill", "-TERM", strconv.Itoa(instance.ProcessID))
	_ = cmd.Run()

	// Wait for shutdown
	time.Sleep(2 * time.Second)

	// Check if still running, send SIGKILL if needed
	if m.isProcessRunning(instance.ProcessID) {
		// #nosec G204 -- PID is internal tracking value
		cmd = exec.Command("kill", "-9", strconv.Itoa(instance.ProcessID))
		_ = cmd.Run()
		time.Sleep(500 * time.Millisecond)
	}

	instance.ProcessID = 0
	instance.Status = "inactive"
	instance.StartedAt = nil

	// Clean up PID file
	pidFile := filepath.Join("/var/run/openvpn", fmt.Sprintf("%s.pid", instance.Name))
	_ = os.Remove(pidFile)

	return &CommandResult{Success: true}
}

func (m *OpenVPNManager) getSystemdUnit(instance *Instance) string {
	// OpenVPN uses openvpn-server@<name> or openvpn-client@<name>
	if instance.Type == "client" {
		return fmt.Sprintf("openvpn-client@%s", instance.Name)
	}
	return fmt.Sprintf("openvpn-server@%s", instance.Name)
}

func (m *OpenVPNManager) getSystemdPID(unit string) int {
	// #nosec G204 -- unit name is generated from validated instance name
	cmd := exec.Command("systemctl", "show", "--property=MainPID", "--value", unit)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	pidStr := strings.TrimSpace(string(output))
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		return 0
	}

	return pid
}

func (m *OpenVPNManager) readPIDFile(path string) int {
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}

	pidStr := strings.TrimSpace(string(data))
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		return 0
	}

	return pid
}

// ============================================================================
// Client Control Methods
// ============================================================================

// KillClient disconnects a specific client from an OpenVPN instance
func (m *OpenVPNManager) KillClient(cmd *KillClientCommand) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[cmd.InterfaceName]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", cmd.InterfaceName)}
	}

	if instance.ManagementPort <= 0 {
		return &CommandResult{Success: false, Error: "management interface not configured"}
	}

	// Send kill command via management interface
	mgmt := &ManagementClient{
		Address:  instance.ManagementAddress,
		Port:     instance.ManagementPort,
		Password: instance.ManagementPassword,
	}

	response := mgmt.Send(&ManagementCommand{
		Command: "kill",
		Args:    []string{cmd.CommonName},
	})

	if !response.Success {
		return &CommandResult{Success: false, Error: response.Error}
	}

	return &CommandResult{
		Success: true,
		Data: map[string]interface{}{
			"common_name": cmd.CommonName,
			"killed":      true,
		},
	}
}

// Send sends a command to the management interface
func (mc *ManagementClient) Send(cmd *ManagementCommand) *ManagementResponse {
	// TODO: Implement TCP connection to management interface
	// This is a placeholder - full implementation in management.go
	return &ManagementResponse{
		Success: false,
		Error:   "management interface not implemented yet",
	}
}

// ============================================================================
// Status Query Methods
// ============================================================================

// GetStatus returns the current status of all instances
func (m *OpenVPNManager) GetStatus() map[string]*InstanceStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*InstanceStatus)
	for name, status := range m.instanceStatuses {
		result[name] = status
	}
	return result
}

// GetClients returns all connected clients across all instances
func (m *OpenVPNManager) GetClients() map[string][]*ClientStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string][]*ClientStatus)
	for name, status := range m.instanceStatuses {
		clients := make([]*ClientStatus, 0, len(status.Clients))
		for _, client := range status.Clients {
			clients = append(clients, client)
		}
		result[name] = clients
	}
	return result
}

// CheckSystemdStatus checks the systemd status of an instance
func (m *OpenVPNManager) CheckSystemdStatus(name string) (string, error) {
	m.mu.RLock()
	instance, exists := m.instances[name]
	m.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("instance %s not found", name)
	}

	unit := instance.SystemdUnit
	if unit == "" {
		unit = m.getSystemdUnit(instance)
	}

	// #nosec G204 -- unit name is generated from validated instance name
	cmd := exec.Command("systemctl", "is-active", unit)
	output, _ := cmd.Output()

	return strings.TrimSpace(string(output)), nil
}
