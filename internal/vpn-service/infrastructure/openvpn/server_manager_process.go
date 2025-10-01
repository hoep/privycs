package openvpn

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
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

	// Send SIGTERM first
	cmd := exec.Command("kill", strconv.Itoa(pid))
	if err := cmd.Run(); err != nil {
		// If SIGTERM fails, try SIGKILL
		cmd = exec.Command("kill", "-9", strconv.Itoa(pid))
		return cmd.Run()
	}

	return nil
}
