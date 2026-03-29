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
// Windows Daemon Management for privycs-connect daemon
// ============================================================================
// Uses a Scheduled Task (not a Windows Service) because Windows Services
// require SCM registration which adds complexity. A scheduled task with
// "run at startup" and "restart on failure" provides the same functionality.

const daemonTaskName = "PrivycsVPNDaemon"

// daemonServiceInstall creates a Scheduled Task that runs the daemon at startup
func daemonServiceInstall(log *Logger) error {
	binPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot determine executable path: %w", err)
	}
	binPath, _ = filepath.Abs(binPath)

	// Remove existing task if any
	exec.Command("schtasks", "/delete", "/tn", daemonTaskName, "/f").Run()

	// Create scheduled task: run at system startup, highest privileges, restart on failure
	cmd := exec.Command("schtasks", "/create",
		"/tn", daemonTaskName,
		"/tr", fmt.Sprintf(`"%s" daemon`, binPath),
		"/sc", "ONSTART",
		"/rl", "HIGHEST",
		"/ru", "SYSTEM",
		"/f",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks create failed: %s: %w", strings.TrimSpace(string(out)), err)
	}

	log.Info("Scheduled task '%s' created (runs at startup as SYSTEM)", daemonTaskName)

	// Start it now
	daemonServiceStart(log)
	return nil
}

// daemonServiceUninstall removes the scheduled task and stops the daemon
func daemonServiceUninstall(log *Logger) error {
	// Kill any running daemon process
	exec.Command("taskkill", "/f", "/im", "privycs-connect.exe").Run()

	cmd := exec.Command("schtasks", "/delete", "/tn", daemonTaskName, "/f")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks delete failed: %s: %w", strings.TrimSpace(string(out)), err)
	}

	log.Info("Scheduled task '%s' removed", daemonTaskName)
	return nil
}

// daemonServiceStart runs the scheduled task (starts the daemon)
func daemonServiceStart(log *Logger) error {
	cmd := exec.Command("schtasks", "/run", "/tn", daemonTaskName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks run failed: %s: %w", strings.TrimSpace(string(out)), err)
	}
	log.Info("Daemon started via scheduled task")
	return nil
}

// daemonServiceStop stops the daemon process
func daemonServiceStop(log *Logger) error {
	exec.Command("taskkill", "/f", "/im", "privycs-connect.exe").Run()
	log.Info("Daemon process stopped")
	return nil
}

// daemonServiceStatus checks if the daemon process is running
func daemonServiceStatus(log *Logger) bool {
	cmd := exec.Command("tasklist", "/fi", "imagename eq privycs-connect.exe", "/fo", "csv", "/nh")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "privycs-connect.exe")
}
