package openvpn

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"github.com/hoep/privycs/pkg/security"
)

// isProcessRunning checks if a process with given PID is running
func (sm *ServerManager) isProcessRunning(pid int) bool {
	if pid <= 0 {
		return false
	}

	// Check /proc/PID directory
	if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); err == nil {
		return true
	}

	return false
}

// stopProcessByPID stops a process by PID
func (sm *ServerManager) stopProcessByPID(pid int) error {
	if pid <= 0 {
		return fmt.Errorf("invalid PID: %d", pid)
	}

	// Validate kill command
	if err := security.ValidateCommand("kill"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Send SIGTERM first
	pidStr := strconv.Itoa(pid)
	args := []string{"kill", pidStr}

	// Validate arguments
	if err := security.ValidateArguments(args); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := exec.Command("kill", pidStr) // #nosec G204 -- PID validated
	if err := cmd.Run(); err != nil {
		// If SIGTERM fails, try SIGKILL
		argsKill := []string{"kill", "-9", pidStr}
		if err := security.ValidateArguments(argsKill); err != nil {
			return fmt.Errorf("argument validation failed for SIGKILL: %w", err)
		}

		cmd = exec.Command("kill", "-9", pidStr) // #nosec G204 -- PID validated
		return cmd.Run()
	}

	return nil
}
