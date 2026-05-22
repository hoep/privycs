//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// WireGuardUp brings up the WireGuard interface using wg-quick
func WireGuardUp(confPath, interfaceName string, log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required to manage WireGuard interfaces")
	}

	// Check wg-quick is available
	if _, err := exec.LookPath("wg-quick"); err != nil {
		return fmt.Errorf("wg-quick not found: install wireguard-tools (apt install wireguard-tools / brew install wireguard-tools)")
	}

	log.Info("Bringing up WireGuard interface %s", interfaceName)

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("wg-quick", "up", confPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("wg-quick up failed: %w", err)
	}

	log.Info("WireGuard interface %s is up", interfaceName)
	return nil
}

// WireGuardDown tears down the WireGuard interface using wg-quick
func WireGuardDown(confPath, interfaceName string, log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required to manage WireGuard interfaces")
	}

	log.Info("Bringing down WireGuard interface %s", interfaceName)

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("wg-quick", "down", confPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		// Not fatal - interface might already be down
		log.Warning("wg-quick down: %v", err)
	}

	log.Info("WireGuard interface %s is down", interfaceName)
	return nil
}

// WireGuardStatus returns the status of the WireGuard interface
func WireGuardStatus(interfaceName string) (bool, string, error) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("wg", "show", interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, "", nil // Not running
	}

	out := string(output)
	isUp := strings.Contains(out, "public key:")
	return isUp, out, nil
}

func isRoot() bool {
	return os.Geteuid() == 0
}
