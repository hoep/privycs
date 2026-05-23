//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// ============================================================================
// Unix Service Management for privycs-connect daemon
// ============================================================================
// Linux: systemd service
// macOS: launchd LaunchDaemon

const daemonSystemdPath = "/etc/systemd/system/privycs-connect-daemon.service"
const daemonLaunchdPath = "/Library/LaunchDaemons/com.privycs.vpn-daemon.plist"

// daemonServiceInstall creates a system service for the daemon
func daemonServiceInstall(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	switch runtime.GOOS {
	case "linux":
		return daemonInstallLinux(log)
	case "darwin":
		return daemonInstallMacOS(log)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// daemonServiceUninstall removes the system service
func daemonServiceUninstall(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	switch runtime.GOOS {
	case "linux":
		return daemonUninstallLinux(log)
	case "darwin":
		return daemonUninstallMacOS(log)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// daemonServiceStart starts the daemon service
func daemonServiceStart(log *Logger) error {
	if !isRoot() {
		return fmt.Errorf("root/sudo privileges required")
	}

	switch runtime.GOOS {
	case "linux":
		cmd := exec.Command("systemctl", "start", "privycs-connect-daemon")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("systemctl start failed: %s", strings.TrimSpace(string(out)))
		}
	case "darwin":
		cmd := exec.Command("launchctl", "load", daemonLaunchdPath)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("launchctl load failed: %s", strings.TrimSpace(string(out)))
		}
	}
	log.Info("Daemon service started")
	return nil
}

// daemonServiceStop stops the daemon service
func daemonServiceStop(log *Logger) error {
	switch runtime.GOOS {
	case "linux":
		_ = exec.Command("systemctl", "stop", "privycs-connect-daemon").Run()
	case "darwin":
		_ = exec.Command("launchctl", "unload", daemonLaunchdPath).Run()
	}
	log.Info("Daemon service stopped")
	return nil
}

// daemonServiceStatus checks if the daemon is running
func daemonServiceStatus(log *Logger) bool {
	switch runtime.GOOS {
	case "linux":
		cmd := exec.Command("systemctl", "is-active", "--quiet", "privycs-connect-daemon")
		return cmd.Run() == nil
	case "darwin":
		cmd := exec.Command("launchctl", "list", "com.privycs.vpn-daemon")
		return cmd.Run() == nil
	}
	return false
}

// ============================================================================
// Linux: systemd
// ============================================================================

func daemonInstallLinux(log *Logger) error {
	binPath, err := os.Executable()
	if err != nil {
		binPath = "/usr/local/bin/privycs-connect"
	}

	unit := fmt.Sprintf(`[Unit]
Description=Privycs VPN Daemon
Documentation=https://www.privycs.com/docs
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=%s daemon
Restart=always
RestartSec=5
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
`, binPath)

	// #nosec G306 -- systemd unit file is non-secret and conventionally 0644
	if err := os.WriteFile(daemonSystemdPath, []byte(unit), 0644); err != nil {
		return fmt.Errorf("failed to write service file: %w", err)
	}

	_ = exec.Command("systemctl", "daemon-reload").Run()
	_ = exec.Command("systemctl", "enable", "privycs-connect-daemon").Run()

	log.Info("Daemon service installed and enabled: %s", daemonSystemdPath)
	log.Info("Start with: sudo systemctl start privycs-connect-daemon")
	return nil
}

func daemonUninstallLinux(log *Logger) error {
	_ = exec.Command("systemctl", "stop", "privycs-connect-daemon").Run()
	_ = exec.Command("systemctl", "disable", "privycs-connect-daemon").Run()
	_ = os.Remove(daemonSystemdPath)
	_ = exec.Command("systemctl", "daemon-reload").Run()
	log.Info("Daemon service removed")
	return nil
}

// ============================================================================
// macOS: launchd
// ============================================================================

func daemonInstallMacOS(log *Logger) error {
	binPath, err := os.Executable()
	if err != nil {
		binPath = "/usr/local/bin/privycs-connect"
	}

	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.privycs.vpn-daemon</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
        <string>daemon</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>/var/log/privycs-vpn-daemon.log</string>
    <key>StandardErrorPath</key>
    <string>/var/log/privycs-vpn-daemon.log</string>
</dict>
</plist>
`, binPath)

	// #nosec G306 -- launchd plist is non-secret and conventionally 0644
	if err := os.WriteFile(daemonLaunchdPath, []byte(plist), 0644); err != nil {
		return fmt.Errorf("failed to write plist: %w", err)
	}

	_ = exec.Command("launchctl", "load", daemonLaunchdPath).Run()

	log.Info("Daemon LaunchDaemon installed: %s", daemonLaunchdPath)
	log.Info("Daemon will start automatically on boot")
	return nil
}

func daemonUninstallMacOS(log *Logger) error {
	_ = exec.Command("launchctl", "unload", daemonLaunchdPath).Run()
	_ = os.Remove(daemonLaunchdPath)
	log.Info("Daemon LaunchDaemon removed")
	return nil
}
