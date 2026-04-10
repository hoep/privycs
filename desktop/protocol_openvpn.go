package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// OpenVPNProtocol implements VPNProtocol for OpenVPN connections
type OpenVPNProtocol struct {
	configPath  string
	cmd         *exec.Cmd
	connectedAt time.Time
	serverAddr  string
}

// NewOpenVPNProtocol creates a new OpenVPN protocol handler
func NewOpenVPNProtocol() *OpenVPNProtocol {
	return &OpenVPNProtocol{
		configPath: filepath.Join(appDataDir(), "privycs0.ovpn"),
	}
}

// SetTunnelName updates the config file path to match the connection name.
func (o *OpenVPNProtocol) SetTunnelName(name string) {
	if name == "" {
		return
	}
	o.configPath = filepath.Join(appDataDir(), name+".ovpn")
}

func (o *OpenVPNProtocol) Name() string { return "openvpn" }

func (o *OpenVPNProtocol) IsAvailable() bool {
	_, err := exec.LookPath("openvpn")
	return err == nil
}

func (o *OpenVPNProtocol) Up(ctx context.Context) error {
	if !o.IsAvailable() {
		return fmt.Errorf("openvpn binary not found in PATH")
	}

	if _, err := os.Stat(o.configPath); os.IsNotExist(err) {
		return fmt.Errorf("no OpenVPN config file found — import a .ovpn file first")
	}

	logPath := filepath.Join(appDataDir(), "openvpn.log")
	pidPath := filepath.Join(appDataDir(), "openvpn.pid")

	o.cmd = execHiddenContext(ctx, "sudo", "openvpn",
		"--config", o.configPath,
		"--daemon",
		"--log", logPath,
		"--writepid", pidPath,
		"--management", "127.0.0.1", "7505",
	)

	if err := o.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start openvpn: %w", err)
	}

	o.connectedAt = time.Now()
	log.Printf("OpenVPN started (pid: %d)", o.cmd.Process.Pid)
	return nil
}

func (o *OpenVPNProtocol) Down(ctx context.Context) error {
	pidPath := filepath.Join(appDataDir(), "openvpn.pid")

	// Try PID file first
	pidData, err := os.ReadFile(pidPath)
	if err == nil {
		var pid int
		if _, err := fmt.Sscan(strings.TrimSpace(string(pidData)), &pid); err == nil && pid > 0 {
			if proc, err := os.FindProcess(pid); err == nil {
				proc.Signal(os.Interrupt)
				time.Sleep(2 * time.Second)
				proc.Kill()
			}
		}
		os.Remove(pidPath)
	}

	// Also kill tracked process
	if o.cmd != nil && o.cmd.Process != nil {
		o.cmd.Process.Kill()
		o.cmd = nil
	}

	o.connectedAt = time.Time{}
	log.Println("OpenVPN stopped")
	return nil
}

func (o *OpenVPNProtocol) Status() ProtocolStatus {
	status := ProtocolStatus{
		Protocol:      "openvpn",
		ServerAddress: o.serverAddr,
	}

	// Check if OpenVPN process is running
	if runtime.GOOS == "windows" {
		// On Windows, proc.Signal(nil) doesn't work. Use tasklist instead.
		out, err := execHidden("tasklist", "/FI", "IMAGENAME eq openvpn.exe", "/NH").CombinedOutput()
		if err == nil && strings.Contains(string(out), "openvpn.exe") {
			status.Connected = true
			status.ConnectedAt = o.connectedAt.Format(time.RFC3339)
			// OpenVPN TAP/TUN adapter — search by common adapter names
			status.BytesRx, status.BytesTx = getWindowsTrafficStats("OpenVPN")
		}
	} else {
		// On Unix, check PID file + signal
		pidPath := filepath.Join(appDataDir(), "openvpn.pid")
		pidData, err := os.ReadFile(pidPath)
		if err == nil {
			var pid int
			if _, err := fmt.Sscan(strings.TrimSpace(string(pidData)), &pid); err == nil && pid > 0 {
				if proc, err := os.FindProcess(pid); err == nil {
					if proc.Signal(nil) == nil {
						status.Connected = true
						status.ConnectedAt = o.connectedAt.Format(time.RFC3339)
					}
				}
			}
		}
	}

	// Fallback: trust connectedAt if set
	if !status.Connected && !o.connectedAt.IsZero() {
		status.Connected = true
		status.ConnectedAt = o.connectedAt.Format(time.RFC3339)
	}

	return status
}

func (o *OpenVPNProtocol) Configure(cfg []byte) error {
	os.MkdirAll(filepath.Dir(o.configPath), 0700)

	if err := os.WriteFile(o.configPath, cfg, 0600); err != nil {
		return fmt.Errorf("failed to write OpenVPN config: %w", err)
	}

	// Extract server address for display
	for _, line := range strings.Split(string(cfg), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "remote ") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				o.serverAddr = parts[1] + ":" + parts[2]
			} else if len(parts) == 2 {
				o.serverAddr = parts[1]
			}
		}
	}

	log.Printf("OpenVPN config written to %s", o.configPath)
	return nil
}
