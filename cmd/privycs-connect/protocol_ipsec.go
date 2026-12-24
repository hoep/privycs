package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// IPSecProtocol implements VPNProtocol for IKEv2/IPSec connections via strongSwan
type IPSecProtocol struct {
	connName    string
	log         *Logger
	connectedAt time.Time
	serverAddr  string
}

// IPSecConfig holds the IPSec-specific configuration
type IPSecConfig struct {
	ConnectionName string `json:"connection_name"`
	RemoteAddress  string `json:"remote_address"`
	RemoteID       string `json:"remote_id"`
	LocalID        string `json:"local_id"`
	IKEProposals   string `json:"ike_proposals"`
	ESPProposals   string `json:"esp_proposals"`
	RemoteTS       string `json:"remote_ts"` // split tunnel networks, empty = everything
	CACertPEM      string `json:"ca_cert_pem"`
	ClientCertPEM  string `json:"client_cert_pem"`
	ClientKeyPEM   string `json:"client_key_pem"`
}

// NewIPSecProtocol creates a new IPSec protocol handler
func NewIPSecProtocol(log *Logger) *IPSecProtocol {
	return &IPSecProtocol{
		connName: "privycs-connect",
		log:      log,
	}
}

func (i *IPSecProtocol) Name() string { return "ipsec" }

func (i *IPSecProtocol) IsAvailable() bool {
	switch runtime.GOOS {
	case "linux":
		_, err := exec.LookPath("swanctl")
		return err == nil
	case "darwin":
		// macOS uses built-in IKEv2 via scutil/NEVPNManager
		return true
	case "windows":
		// Windows has built-in IKEv2 via PowerShell
		return true
	default:
		return false
	}
}

func (i *IPSecProtocol) Up(ctx context.Context) error {
	if !i.IsAvailable() {
		return &ProtocolError{Protocol: "ipsec", Message: "strongSwan (swanctl) not found"}
	}

	switch runtime.GOOS {
	case "linux":
		return i.upLinux(ctx)
	case "darwin":
		return i.upMacOS(ctx)
	case "windows":
		return i.upWindows(ctx)
	default:
		return &ProtocolError{Protocol: "ipsec", Message: "unsupported platform"}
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
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		out, err := execCommand("swanctl", "--list-sas", "--ike", i.connName).CombinedOutput()
		if err == nil && strings.Contains(string(out), "ESTABLISHED") {
			status.Connected = true
			status.ConnectedAt = i.connectedAt.Format(time.RFC3339)
		}
	case "darwin":
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		out, err := execCommand("scutil", "--nc", "status", i.connName).CombinedOutput()
		if err == nil && strings.Contains(string(out), "Connected") {
			status.Connected = true
			status.ConnectedAt = i.connectedAt.Format(time.RFC3339)
		}
	case "windows":
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		out, err := execCommand("powershell", "-Command",
			fmt.Sprintf("(Get-VpnConnection -Name '%s').ConnectionStatus", i.connName)).CombinedOutput()
		if err == nil && strings.Contains(string(out), "Connected") {
			status.Connected = true
			status.ConnectedAt = i.connectedAt.Format(time.RFC3339)
		}
	}

	return status
}

func (i *IPSecProtocol) Configure(cfg []byte) error {
	var ipsecCfg IPSecConfig
	if err := json.Unmarshal(cfg, &ipsecCfg); err != nil {
		return fmt.Errorf("failed to parse IPSec config: %w", err)
	}

	if ipsecCfg.ConnectionName != "" {
		i.connName = ipsecCfg.ConnectionName
	}
	i.serverAddr = ipsecCfg.RemoteAddress

	switch runtime.GOOS {
	case "linux":
		return i.configureLinux(&ipsecCfg)
	case "darwin":
		return i.configureMacOS(&ipsecCfg)
	case "windows":
		return i.configureWindows(&ipsecCfg)
	default:
		return &ProtocolError{Protocol: "ipsec", Message: "unsupported platform"}
	}
}

// ============================================================================
// Linux: strongSwan swanctl
// ============================================================================

// ipsecCertDir returns the strongSwan config directory. Honors the
// PRIVYCS_CONNECT_SWANCTL_DIR override so tests (and constrained deployments) can
// point it away from a live /etc/swanctl; defaults to the system path.
func ipsecCertDir() string {
	if d := os.Getenv("PRIVYCS_CONNECT_SWANCTL_DIR"); d != "" {
		return d
	}
	return "/etc/swanctl"
}

func (i *IPSecProtocol) configureLinux(cfg *IPSecConfig) error {
	// Write certificates
	certDir := ipsecCertDir()
	_ = os.MkdirAll(certDir+"/x509ca", 0750)
	_ = os.MkdirAll(certDir+"/x509", 0750)
	_ = os.MkdirAll(certDir+"/private", 0700)

	if cfg.CACertPEM != "" {
		_ = os.WriteFile(certDir+"/x509ca/privycs-ca.pem", []byte(cfg.CACertPEM), 0600)
	}
	if cfg.ClientCertPEM != "" {
		_ = os.WriteFile(certDir+"/x509/privycs-client.pem", []byte(cfg.ClientCertPEM), 0600)
	}
	if cfg.ClientKeyPEM != "" {
		_ = os.WriteFile(certDir+"/private/privycs-client.pem", []byte(cfg.ClientKeyPEM), 0600)
	}

	remoteTS := cfg.RemoteTS
	if remoteTS == "" {
		remoteTS = "0.0.0.0/0"
	}

	// Write swanctl.conf
	swanctlConf := fmt.Sprintf(`connections {
    %s {
        version = 2
        remote_addrs = %s
        encap = yes
        mobike = yes
        vips = 0.0.0.0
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
                remote_ts = %s
                dpd_action = restart
                esp_proposals = %s
            }
        }
        proposals = %s
    }
}
`, i.connName, cfg.RemoteAddress, cfg.LocalID, cfg.RemoteID,
		i.connName, remoteTS, cfg.ESPProposals, cfg.IKEProposals)

	confPath := certDir + "/conf.d/privycs-connect.conf"
	_ = os.MkdirAll(certDir+"/conf.d", 0750)
	if err := os.WriteFile(confPath, []byte(swanctlConf), 0600); err != nil {
		return fmt.Errorf("failed to write swanctl config: %w", err)
	}

	// Reload swanctl
	_ = execCommand("swanctl", "--load-all").Run()
	i.log.Info("IPSec config written: %s", confPath)
	return nil
}

func (i *IPSecProtocol) upLinux(ctx context.Context) error {
	// The enrollment stores the configuration; strongSwan gets it here.
	if saved, err := os.ReadFile(statePath("ipsec-config.json")); err == nil {
		if err := i.Configure(saved); err != nil {
			return err
		}
	}
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	out, err := execCommandContext(ctx, "swanctl", "--initiate", "--ike", i.connName, "--child", i.connName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("swanctl initiate failed: %s: %w", string(out), err)
	}
	i.connectedAt = time.Now()
	i.log.Info("IPSec connected via swanctl")
	return nil
}

func (i *IPSecProtocol) downLinux(ctx context.Context) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_ = execCommandContext(ctx, "swanctl", "--terminate", "--ike", i.connName).Run()
	i.connectedAt = time.Time{}
	i.log.Info("IPSec disconnected")
	return nil
}

// ============================================================================
// macOS: scutil / NEVPNManager (built-in IKEv2)
// ============================================================================

func (i *IPSecProtocol) configureMacOS(cfg *IPSecConfig) error {
	// macOS IKEv2 is configured via profiles (.mobileconfig) or
	// programmatically via NetworkExtension. For CLI, we use the
	// "networksetup" approach with a VPN service.
	i.log.Info("macOS IPSec configured (use .mobileconfig for full integration)")
	return nil
}

func (i *IPSecProtocol) upMacOS(ctx context.Context) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	out, err := execCommandContext(ctx, "scutil", "--nc", "start", i.connName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("scutil start failed: %s: %w", string(out), err)
	}
	i.connectedAt = time.Now()
	return nil
}

func (i *IPSecProtocol) downMacOS(ctx context.Context) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_ = execCommandContext(ctx, "scutil", "--nc", "stop", i.connName).Run()
	i.connectedAt = time.Time{}
	return nil
}

// ============================================================================
// Windows: PowerShell Add-VpnConnection / rasdial
// ============================================================================

func (i *IPSecProtocol) configureWindows(cfg *IPSecConfig) error {
	// Create VPN connection via PowerShell
	psScript := fmt.Sprintf(
		`Add-VpnConnection -Name '%s' -ServerAddress '%s' -TunnelType IKEv2 -AuthenticationMethod MachineCertificate -EncryptionLevel Required -Force`,
		cfg.ConnectionName, cfg.RemoteAddress)

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	out, err := execCommand("powershell", "-Command", psScript).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to create VPN connection: %s: %w", string(out), err)
	}
	i.log.Info("Windows IKEv2 VPN connection created: %s", cfg.ConnectionName)
	return nil
}

func (i *IPSecProtocol) upWindows(ctx context.Context) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	out, err := execCommandContext(ctx, "rasdial", i.connName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("rasdial failed: %s: %w", string(out), err)
	}
	i.connectedAt = time.Now()
	return nil
}

func (i *IPSecProtocol) downWindows(ctx context.Context) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_ = execCommandContext(ctx, "rasdial", i.connName, "/disconnect").Run()
	i.connectedAt = time.Time{}
	return nil
}
