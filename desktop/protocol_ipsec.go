package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// IPSecProtocol implements VPNProtocol for IKEv2/IPSec connections
type IPSecProtocol struct {
	connName    string
	connectedAt time.Time
	serverAddr  string
}

// IPSecConfig holds IPSec-specific configuration
type IPSecConfig struct {
	ConnectionName string `json:"connection_name"`
	RemoteAddress  string `json:"remote_address"`
	RemoteID       string `json:"remote_id"`
	LocalID        string `json:"local_id"`
	IKEProposals   string `json:"ike_proposals"`
	ESPProposals   string `json:"esp_proposals"`
	CACertPEM      string `json:"ca_cert_pem"`
	ClientCertPEM  string `json:"client_cert_pem"`
	ClientKeyPEM   string `json:"client_key_pem"`
}

// NewIPSecProtocol creates a new IPSec protocol handler
func NewIPSecProtocol() *IPSecProtocol {
	return &IPSecProtocol{
		connName: "privycs-vpn",
	}
}

func (i *IPSecProtocol) Name() string { return "ipsec" }

func (i *IPSecProtocol) IsAvailable() bool {
	switch runtime.GOOS {
	case "linux":
		_, err := exec.LookPath("swanctl")
		return err == nil
	case "darwin":
		return true // macOS has built-in IKEv2
	case "windows":
		return true // Windows has built-in IKEv2
	default:
		return false
	}
}

func (i *IPSecProtocol) Up(ctx context.Context) error {
	if !i.IsAvailable() {
		return fmt.Errorf("IPSec not available on this system")
	}

	switch runtime.GOOS {
	case "linux":
		return i.upLinux(ctx)
	case "darwin":
		return i.upMacOS(ctx)
	case "windows":
		return i.upWindows(ctx)
	default:
		return fmt.Errorf("unsupported platform for IPSec")
	}
}

func (i *IPSecProtocol) Down(ctx context.Context) error {
	switch runtime.GOOS {
	case "linux":
		return i.downLinux(ctx)
	case "darwin":
		return i.downMacOS(ctx)
	case "windows":
		return i.downWindows(ctx)
	default:
		return nil
	}
}

func (i *IPSecProtocol) Status() ProtocolStatus {
	status := ProtocolStatus{
		Protocol:      "ipsec",
		ServerAddress: i.serverAddr,
	}

	switch runtime.GOOS {
	case "linux":
		out, err := exec.Command("swanctl", "--list-sas", "--ike", i.connName).CombinedOutput()
		if err == nil && strings.Contains(string(out), "ESTABLISHED") {
			status.Connected = true
			status.ConnectedAt = i.connectedAt.Format(time.RFC3339)
		}
	case "darwin":
		out, err := exec.Command("scutil", "--nc", "status", i.connName).CombinedOutput()
		if err == nil && strings.Contains(string(out), "Connected") {
			status.Connected = true
			status.ConnectedAt = i.connectedAt.Format(time.RFC3339)
		}
	case "windows":
		out, err := exec.Command("powershell", "-Command",
			fmt.Sprintf("(Get-VpnConnection -Name '%s').ConnectionStatus", i.connName)).CombinedOutput()
		if err == nil && strings.Contains(string(out), "Connected") {
			status.Connected = true
			status.ConnectedAt = i.connectedAt.Format(time.RFC3339)
		}
	}

	return status
}

func (i *IPSecProtocol) Configure(cfg []byte) error {
	// Try parsing as JSON (structured IPSec config)
	var ipsecCfg IPSecConfig
	if err := json.Unmarshal(cfg, &ipsecCfg); err == nil && ipsecCfg.RemoteAddress != "" {
		return i.configureFromStruct(&ipsecCfg)
	}

	// Try parsing as strongSwan .sswan profile
	content := string(cfg)
	if strings.Contains(content, "\"remote\"") || strings.Contains(content, "remote_addrs") {
		return i.configureFromSSwan(cfg)
	}

	return fmt.Errorf("unrecognized IPSec config format")
}

func (i *IPSecProtocol) configureFromStruct(cfg *IPSecConfig) error {
	if cfg.ConnectionName != "" {
		i.connName = cfg.ConnectionName
	}
	i.serverAddr = cfg.RemoteAddress

	switch runtime.GOOS {
	case "linux":
		return i.configureLinux(cfg)
	case "darwin":
		log.Println("macOS IPSec: use .mobileconfig for full integration")
		return nil
	case "windows":
		return i.configureWindows(cfg)
	default:
		return fmt.Errorf("unsupported platform for IPSec configuration")
	}
}

func (i *IPSecProtocol) configureFromSSwan(cfg []byte) error {
	// Save raw .sswan profile to app data
	sswanPath := filepath.Join(appDataDir(), "privycs.sswan")
	if err := os.WriteFile(sswanPath, cfg, 0600); err != nil {
		return fmt.Errorf("failed to save .sswan profile: %w", err)
	}
	log.Printf("IPSec .sswan profile saved to %s", sswanPath)
	return nil
}

// ============================================================================
// Linux: strongSwan swanctl
// ============================================================================

func (i *IPSecProtocol) configureLinux(cfg *IPSecConfig) error {
	certDir := "/etc/swanctl"

	// Write certificates with sudo
	if cfg.CACertPEM != "" {
		writeSudoFile(certDir+"/x509ca/privycs-ca.pem", cfg.CACertPEM, 0644)
	}
	if cfg.ClientCertPEM != "" {
		writeSudoFile(certDir+"/x509/privycs-client.pem", cfg.ClientCertPEM, 0644)
	}
	if cfg.ClientKeyPEM != "" {
		writeSudoFile(certDir+"/private/privycs-client.pem", cfg.ClientKeyPEM, 0600)
	}

	// Write swanctl.conf
	ikeProposals := cfg.IKEProposals
	if ikeProposals == "" {
		ikeProposals = "aes256-sha256-modp2048"
	}
	espProposals := cfg.ESPProposals
	if espProposals == "" {
		espProposals = "aes256-sha256-modp2048"
	}

	swanctlConf := fmt.Sprintf(`connections {
    %s {
        version = 2
        remote_addrs = %s
        encap = yes
        mobike = yes
        dpd_delay = 60s
        local {
            auth = pubkey
            id = %s
            certs = privycs-client.pem
        }
        remote {
            auth = pubkey
            id = %s
        }
        children {
            %s {
                remote_ts = 0.0.0.0/0
                start_action = trap
                dpd_action = restart
                esp_proposals = %s
            }
        }
        proposals = %s
    }
}
`, cfg.ConnectionName, cfg.RemoteAddress, cfg.LocalID, cfg.RemoteID,
		cfg.ConnectionName, espProposals, ikeProposals)

	confPath := certDir + "/conf.d/privycs-vpn.conf"
	writeSudoFile(confPath, swanctlConf, 0644)

	// Reload swanctl
	exec.Command("sudo", "swanctl", "--load-all").Run()
	log.Printf("IPSec config written: %s", confPath)
	return nil
}

func (i *IPSecProtocol) upLinux(ctx context.Context) error {
	out, err := exec.CommandContext(ctx, "sudo", "swanctl", "--initiate", "--ike", i.connName, "--child", i.connName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("swanctl initiate failed: %s: %w", string(out), err)
	}
	i.connectedAt = time.Now()
	log.Println("IPSec connected via swanctl")
	return nil
}

func (i *IPSecProtocol) downLinux(ctx context.Context) error {
	exec.CommandContext(ctx, "sudo", "swanctl", "--terminate", "--ike", i.connName).Run()
	i.connectedAt = time.Time{}
	log.Println("IPSec disconnected")
	return nil
}

// ============================================================================
// macOS: scutil (built-in IKEv2)
// ============================================================================

func (i *IPSecProtocol) upMacOS(ctx context.Context) error {
	out, err := exec.CommandContext(ctx, "scutil", "--nc", "start", i.connName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("scutil start failed: %s: %w", string(out), err)
	}
	i.connectedAt = time.Now()
	return nil
}

func (i *IPSecProtocol) downMacOS(ctx context.Context) error {
	exec.CommandContext(ctx, "scutil", "--nc", "stop", i.connName).Run()
	i.connectedAt = time.Time{}
	return nil
}

// ============================================================================
// Windows: PowerShell Add-VpnConnection / rasdial
// ============================================================================

func (i *IPSecProtocol) configureWindows(cfg *IPSecConfig) error {
	psScript := fmt.Sprintf(
		`Add-VpnConnection -Name '%s' -ServerAddress '%s' -TunnelType IKEv2 -AuthenticationMethod MachineCertificate -EncryptionLevel Required -Force`,
		cfg.ConnectionName, cfg.RemoteAddress)

	out, err := exec.Command("powershell", "-Command", psScript).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to create VPN connection: %s: %w", string(out), err)
	}
	log.Printf("Windows IKEv2 connection created: %s", cfg.ConnectionName)
	return nil
}

func (i *IPSecProtocol) upWindows(ctx context.Context) error {
	out, err := exec.CommandContext(ctx, "rasdial", i.connName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("rasdial failed: %s: %w", string(out), err)
	}
	i.connectedAt = time.Now()
	return nil
}

func (i *IPSecProtocol) downWindows(ctx context.Context) error {
	exec.CommandContext(ctx, "rasdial", i.connName, "/disconnect").Run()
	i.connectedAt = time.Time{}
	return nil
}

// ============================================================================
// Helpers
// ============================================================================

// writeSudoFile writes content to a path using sudo tee
func writeSudoFile(path string, content string, mode os.FileMode) error {
	// Ensure parent directory exists
	dir := filepath.Dir(path)
	exec.Command("sudo", "mkdir", "-p", dir).Run()

	cmd := exec.Command("sudo", "tee", path)
	cmd.Stdin = strings.NewReader(content)
	cmd.Stdout = nil
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write %s: %v - %s", path, err, string(output))
	}

	// Set permissions
	exec.Command("sudo", "chmod", fmt.Sprintf("%o", mode), path).Run()
	return nil
}

// ProtocolError represents a protocol-specific error
type ProtocolError struct {
	Protocol string
	Message  string
}

func (e *ProtocolError) Error() string {
	return e.Protocol + ": " + e.Message
}
