//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ============================================================================
// Windows Service Management for privycs-connect daemon
// ============================================================================
// Installs the daemon as a Windows Service that starts automatically on boot.
// The service runs "privycs-connect.exe daemon" with SYSTEM privileges.

const daemonServiceName = "PrivycsVPN"
const daemonServiceDisplayName = "Privycs VPN Daemon"
const daemonServiceDescription = "Privycs VPN client daemon - manages VPN tunnels and provides IPC for the GUI application"

// daemonServiceInstall creates a Windows Service for the daemon
func daemonServiceInstall(log *Logger) error {
	binPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot determine executable path: %w", err)
	}
	// Resolve to absolute path
	binPath, _ = filepath.Abs(binPath)

	// Check if service already exists
	checkCmd := exec.Command("sc", "query", daemonServiceName)
	if checkCmd.Run() == nil {
		log.Info("Service %s already exists, updating...", daemonServiceName)
		// Stop existing service before updating
		exec.Command("sc", "stop", daemonServiceName).Run()
		exec.Command("sc", "delete", daemonServiceName).Run()
		// Brief wait for service deletion
		exec.Command("timeout", "/t", "2", "/nobreak").Run()
	}

	// Create the service
	// binPath= must include "daemon" argument
	serviceBin := fmt.Sprintf(`"%s" daemon`, binPath)
	cmd := exec.Command("sc", "create", daemonServiceName,
		"binPath=", serviceBin,
		"start=", "auto",
		"DisplayName=", daemonServiceDisplayName,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sc create failed: %s: %w", strings.TrimSpace(string(out)), err)
	}

	// Set description
	exec.Command("sc", "description", daemonServiceName, daemonServiceDescription).Run()

	// Configure recovery: restart on failure
	exec.Command("sc", "failure", daemonServiceName,
		"reset=", "86400",
		"actions=", "restart/5000/restart/10000/restart/30000",
	).Run()

	log.Info("Windows Service '%s' installed (auto-start)", daemonServiceName)
	return nil
}

// daemonServiceUninstall removes the Windows Service
func daemonServiceUninstall(log *Logger) error {
	exec.Command("sc", "stop", daemonServiceName).Run()

	cmd := exec.Command("sc", "delete", daemonServiceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sc delete failed: %s: %w", strings.TrimSpace(string(out)), err)
	}

	log.Info("Windows Service '%s' removed", daemonServiceName)
	return nil
}

// daemonServiceStart starts the daemon Windows Service
func daemonServiceStart(log *Logger) error {
	cmd := exec.Command("sc", "start", daemonServiceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sc start failed: %s: %w", strings.TrimSpace(string(out)), err)
	}
	log.Info("Daemon service started")
	return nil
}

// daemonServiceStop stops the daemon Windows Service
func daemonServiceStop(log *Logger) error {
	cmd := exec.Command("sc", "stop", daemonServiceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sc stop failed: %s: %w", strings.TrimSpace(string(out)), err)
	}
	log.Info("Daemon service stopped")
	return nil
}

// daemonServiceStatus checks if the daemon service is running
func daemonServiceStatus(log *Logger) bool {
	cmd := exec.Command("sc", "query", daemonServiceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "RUNNING")
}
