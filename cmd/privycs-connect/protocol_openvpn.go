package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// OpenVPNProtocol implements VPNProtocol for OpenVPN connections
type OpenVPNProtocol struct {
	configPath  string
	log         *Logger
	cmd         *exec.Cmd
	connectedAt time.Time
	serverAddr  string
}

// NewOpenVPNProtocol creates a new OpenVPN protocol handler
func NewOpenVPNProtocol(log *Logger) *OpenVPNProtocol {
	return &OpenVPNProtocol{
		configPath: statePath("privycs0.ovpn"),
		log:        log,
	}
}

func (o *OpenVPNProtocol) Name() string { return "openvpn" }

func (o *OpenVPNProtocol) IsAvailable() bool {
	_, err := exec.LookPath("openvpn")
	return err == nil
}

func (o *OpenVPNProtocol) Up(ctx context.Context) error {
	if !o.IsAvailable() {
		return &ProtocolError{Protocol: "openvpn", Message: "openvpn binary not found in PATH"}
	}

	if _, err := os.Stat(o.configPath); os.IsNotExist(err) {
		return &ProtocolError{Protocol: "openvpn", Message: "no OpenVPN config file found; re-enroll with v2 API"}
	}

	// Start openvpn as a background process
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	o.cmd = exec.CommandContext(ctx, "openvpn",
		"--config", o.configPath,
		"--daemon",
		"--log", statePath("openvpn.log"),
		"--writepid", statePath("openvpn.pid"),
		"--management", "127.0.0.1", "7505",
	)
	o.cmd.Stdout = os.Stdout
	o.cmd.Stderr = os.Stderr

	if err := o.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start openvpn: %w", err)
	}

	o.connectedAt = time.Now()
	o.log.Info("OpenVPN started (pid: %d)", o.cmd.Process.Pid)
	return nil
}

func (o *OpenVPNProtocol) Down(ctx context.Context) error {
	// Try to read PID file first
	pidData, err := os.ReadFile(statePath("openvpn.pid"))
	if err == nil {
		var pid int
		if _, err := fmt.Sscan(strings.TrimSpace(string(pidData)), &pid); err == nil && pid > 0 {
			proc, err := os.FindProcess(pid)
			if err == nil {
				_ = proc.Signal(os.Interrupt)
				time.Sleep(2 * time.Second)
				_ = proc.Kill()
			}
		}
		_ = os.Remove(statePath("openvpn.pid"))
	}

	// Also kill by process command if pid file missing
	if o.cmd != nil && o.cmd.Process != nil {
		_ = o.cmd.Process.Kill()
		o.cmd = nil
	}

	o.connectedAt = time.Time{}
	o.log.Info("OpenVPN stopped")
	return nil
}

func (o *OpenVPNProtocol) Status() ProtocolStatus {
	status := ProtocolStatus{
		Protocol: "openvpn",
	}

	// Check if OpenVPN process is running
	pidData, err := os.ReadFile(statePath("openvpn.pid"))
	if err == nil {
		var pid int
		if _, err := fmt.Sscan(strings.TrimSpace(string(pidData)), &pid); err == nil && pid > 0 {
			proc, err := os.FindProcess(pid)
			if err == nil {
				// On Unix, FindProcess always succeeds. Signal(0) checks if process exists.
				if proc.Signal(nil) == nil {
					status.Connected = true
					status.ConnectedAt = o.connectedAt.Format(time.RFC3339)
				}
			}
		}
	}

	status.ServerAddress = o.serverAddr
	return status
}

func (o *OpenVPNProtocol) Configure(cfg []byte) error {
	// Write the .ovpn config file
	if err := os.WriteFile(o.configPath, cfg, 0600); err != nil {
		return fmt.Errorf("failed to write OpenVPN config: %w", err)
	}

	// Extract server address from config for status display
	for _, line := range strings.Split(string(cfg), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "remote ") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				o.serverAddr = parts[1] + ":" + parts[2]
			}
		}
	}

	o.log.Info("OpenVPN config written to %s", o.configPath)
	return nil
}
