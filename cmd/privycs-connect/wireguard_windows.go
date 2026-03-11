//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// WireGuardUp installs and starts the WireGuard tunnel service on Windows.
// Uses wireguard.exe /installtunnelservice which runs the tunnel as a Windows service.
func WireGuardUp(confPath, interfaceName string, log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("administrator privileges required to manage WireGuard tunnels")
	}

	wgExe, err := findWireGuardExe()
	if err != nil {
		return err
	}

	log.Info("Installing WireGuard tunnel service: %s", interfaceName)

	cmd := exec.Command(wgExe, "/installtunnelservice", confPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("wireguard.exe /installtunnelservice failed: %w", err)
	}

	log.Info("WireGuard tunnel %s installed and started", interfaceName)
	return nil
}

// WireGuardDown stops and removes the WireGuard tunnel service on Windows
func WireGuardDown(confPath, interfaceName string, log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("administrator privileges required to manage WireGuard tunnels")
	}

	wgExe, err := findWireGuardExe()
	if err != nil {
		return err
	}

	log.Info("Removing WireGuard tunnel service: %s", interfaceName)

	cmd := exec.Command(wgExe, "/uninstalltunnelservice", interfaceName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Warning("wireguard.exe /uninstalltunnelservice: %v", err)
	}

	log.Info("WireGuard tunnel %s removed", interfaceName)
	return nil
}

// WireGuardStatus checks if the WireGuard tunnel service is running on Windows
func WireGuardStatus(interfaceName string) (bool, string, error) {
	cmd := exec.Command("sc", "query", "WireGuardTunnel$"+interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, "", nil
	}

	out := string(output)
	isRunning := strings.Contains(out, "RUNNING")
	return isRunning, out, nil
}

// findWireGuardExe locates wireguard.exe on the system
func findWireGuardExe() (string, error) {
	paths := []string{
		filepath.Join(os.Getenv("ProgramFiles"), "WireGuard", "wireguard.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "WireGuard", "wireguard.exe"),
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}

	if p, err := exec.LookPath("wireguard.exe"); err == nil {
		return p, nil
	}

	return "", fmt.Errorf("wireguard.exe not found: install WireGuard from https://www.wireguard.com/install/")
}

// isRoot checks if the process is running with administrator privileges.
// Uses "net session" which only succeeds when run as admin.
func isRoot() bool {
	cmd := exec.Command("net", "session")
	err := cmd.Run()
	return err == nil
}
