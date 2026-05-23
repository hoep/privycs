//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const serviceUnitName = "privycs-connect"
const serviceUnitPath = "/etc/systemd/system/privycs-connect.service"

// generateServiceUnit creates the systemd unit file content
func generateServiceUnit() string {
	confPath := statePath("privycs0.conf")
	binPath, err := os.Executable()
	if err != nil {
		binPath = "/usr/local/bin/privycs-connect"
	}
	// Resolve symlinks to get actual binary path
	if resolved, err := resolveExecutablePath(binPath); err == nil {
		binPath = resolved
	}

	return fmt.Sprintf(`[Unit]
Description=Privycs Connect VPN Client
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/bin/wg-quick up %s
ExecStop=/usr/bin/wg-quick down %s
Environment=WG_QUICK_USERSPACE_IMPLEMENTATION=

[Install]
WantedBy=multi-user.target
`, confPath, confPath)
}

// resolveExecutablePath resolves symlinks in the binary path
func resolveExecutablePath(path string) (string, error) {
	resolved, err := os.Readlink(path)
	if err != nil {
		return path, nil
	}
	return resolved, nil
}

// serviceInstall writes the systemd unit file
func serviceInstall(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	if !HasEnrollment() {
		return fmt.Errorf("not enrolled. Run 'sudo privycs-connect enroll' first")
	}

	// Check that wg-quick exists
	wgQuickPath, err := exec.LookPath("wg-quick")
	if err != nil {
		return fmt.Errorf("wg-quick not found: install wireguard-tools first")
	}
	_ = wgQuickPath

	// Ensure resolvconf is available (needed by wg-quick for DNS)
	ensureResolvconf(log)

	unit := generateServiceUnit()
	// #nosec G306 -- systemd unit file is non-secret and conventionally 0644
	if err := os.WriteFile(serviceUnitPath, []byte(unit), 0644); err != nil {
		return fmt.Errorf("failed to write service file: %w", err)
	}

	// Reload systemd
	cmd := exec.Command("systemctl", "daemon-reload")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl daemon-reload failed: %s", strings.TrimSpace(string(out)))
	}

	log.Info("Service installed: %s", serviceUnitPath)
	log.Info("Run 'sudo privycs-connect service enable' to start on boot")
	return nil
}

// serviceUninstall removes the systemd unit file
func serviceUninstall(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	// Stop and disable first
	_ = exec.Command("systemctl", "stop", serviceUnitName).Run()
	_ = exec.Command("systemctl", "disable", serviceUnitName).Run()

	if err := os.Remove(serviceUnitPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove service file: %w", err)
	}

	_ = exec.Command("systemctl", "daemon-reload").Run()

	log.Info("Service removed")
	return nil
}

// serviceEnable enables the service for auto-start on boot
func serviceEnable(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	if _, err := os.Stat(serviceUnitPath); os.IsNotExist(err) {
		return fmt.Errorf("service not installed. Run 'sudo privycs-connect service install' first")
	}

	cmd := exec.Command("systemctl", "enable", serviceUnitName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl enable failed: %s", strings.TrimSpace(string(out)))
	}

	log.Info("Service enabled: will start on boot")
	return nil
}

// serviceDisable disables the service from auto-starting on boot
func serviceDisable(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	cmd := exec.Command("systemctl", "disable", serviceUnitName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl disable failed: %s", strings.TrimSpace(string(out)))
	}

	log.Info("Service disabled: will not start on boot")
	return nil
}

// serviceStart starts the VPN via systemd
func serviceStart(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	if _, err := os.Stat(serviceUnitPath); os.IsNotExist(err) {
		return fmt.Errorf("service not installed. Run 'sudo privycs-connect service install' first")
	}

	cmd := exec.Command("systemctl", "start", serviceUnitName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl start failed: %s", strings.TrimSpace(string(out)))
	}

	log.Info("VPN service started")
	return nil
}

// serviceStop stops the VPN via systemd
func serviceStop(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	cmd := exec.Command("systemctl", "stop", serviceUnitName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl stop failed: %s", strings.TrimSpace(string(out)))
	}

	log.Info("VPN service stopped")
	return nil
}

// serviceStatus shows the systemd service status
func serviceStatus(log *Logger) {
	if _, err := os.Stat(serviceUnitPath); os.IsNotExist(err) {
		fmt.Println("Service: Not installed")
		fmt.Println("Run 'sudo privycs-connect service install' to create the systemd service")
		return
	}

	cmd := exec.Command("systemctl", "status", serviceUnitName, "--no-pager")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run() // Ignore exit code (systemctl status returns non-zero when stopped)
}

// ensureResolvconf checks for resolvconf and installs it if missing
func ensureResolvconf(log *Logger) {
	if _, err := exec.LookPath("resolvconf"); err == nil {
		return // Already installed
	}

	log.Warning("resolvconf not found (required by wg-quick for DNS)")

	if !isRoot() {
		log.Warning("Install it manually: sudo apt install openresolv (Debian/Ubuntu) or sudo dnf install systemd-resolved (RHEL/Fedora)")
		return
	}

	// Try to install automatically
	if _, err := exec.LookPath("apt-get"); err == nil {
		log.Info("Installing openresolv via apt...")
		cmd := exec.Command("apt-get", "install", "-y", "-qq", "openresolv")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Warning("Failed to install openresolv: %v", err)
			log.Warning("Install manually: sudo apt install openresolv")
		}
		return
	}

	if _, err := exec.LookPath("dnf"); err == nil {
		log.Info("Installing systemd-resolved via dnf...")
		cmd := exec.Command("dnf", "install", "-y", "-q", "systemd-resolved")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Warning("Failed to install systemd-resolved: %v", err)
		}
		return
	}

	if _, err := exec.LookPath("yum"); err == nil {
		log.Info("Installing systemd-resolved via yum...")
		cmd := exec.Command("yum", "install", "-y", "-q", "systemd-resolved")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Warning("Failed to install systemd-resolved: %v", err)
		}
		return
	}

	if _, err := exec.LookPath("pacman"); err == nil {
		log.Info("Installing openresolv via pacman...")
		cmd := exec.Command("pacman", "-S", "--noconfirm", "openresolv")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Warning("Failed to install openresolv: %v", err)
		}
		return
	}

	log.Warning("Cannot install resolvconf automatically. Install it manually for DNS support.")
}
