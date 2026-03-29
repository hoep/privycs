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

// WireGuardStatus checks the WireGuard tunnel and returns transfer stats
func WireGuardStatus(interfaceName string) (bool, string, error) {
	// First check if the tunnel service is running
	scCmd := exec.Command("sc", "query", "WireGuardTunnel$"+interfaceName)
	scOut, err := scCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(scOut), "RUNNING") {
		return false, "", nil
	}

	// Try to get detailed stats via wg.exe show
	wgExe := findWgExe()
	if wgExe == "" {
		return true, "running (no wg.exe for stats)", nil
	}

	cmd := exec.Command(wgExe, "show", interfaceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// wg.exe might not have access or interface name differs
		return true, "running", nil
	}

	return true, string(out), nil
}

// findWireGuardExe locates wireguard.exe (the GUI/service manager)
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

// findWgExe locates wg.exe (the CLI tool for stats)
func findWgExe() string {
	paths := []string{
		filepath.Join(os.Getenv("ProgramFiles"), "WireGuard", "wg.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "WireGuard", "wg.exe"),
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if p, err := exec.LookPath("wg.exe"); err == nil {
		return p
	}
	return ""
}

// isRoot checks if the process is running with administrator privileges.
func isRoot() bool {
	cmd := exec.Command("net", "session")
	err := cmd.Run()
	return err == nil
}
