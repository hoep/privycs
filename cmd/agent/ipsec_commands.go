package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WEBSOCKET AGENT COMMANDS - IPSEC INTERFACE MANAGEMENT
// ============================================================================
//
// This file implements IPSec/IKEv2-specific interface management commands
// received from the gateway via WebSocket.
//
// Supported operations:
// - ipsec_create_interface: Create new IPSec interface configuration
// - ipsec_update_interface: Update existing IPSec interface configuration
// - ipsec_delete_interface: Remove IPSec interface
// - ipsec_start_interface: Initiate IKE/Child SA
// - ipsec_stop_interface: Terminate IKE/Child SA
// - ipsec_restart_interface: Full interface restart
// - ipsec_get_status: Get IPSec connection status
// - ipsec_get_stats: Get strongSwan daemon statistics
// - ipsec_list_sas: List all active Security Associations
// - ipsec_list_conns: List all loaded connections
// - ipsec_add_connection: Add child SA to existing interface
// - ipsec_remove_connection: Remove child SA from interface
// - ipsec_initiate: Initiate specific child SA
// - ipsec_terminate: Terminate specific child SA
// - ipsec_load_cert: Load certificate into charon
// - ipsec_load_key: Load private key into charon
// - ipsec_load_shared: Load shared secret (PSK)
//
// Security:
// - All commands validated via security.ValidateCommand()
// - All arguments validated via security.ValidateArguments()
// - Interface names validated via security.ValidateInterface()
// - Config files written with secure permissions (0600)
//
// Dependencies:
// - ipsec_vici_client.go: VICI protocol client for charon communication
// - ipsec_config_generator.go: swanctl.conf configuration generator
//
// Core command routing is in websocket_agent_commands.go
// ============================================================================

// IPSecCommandRequest represents a request to create/update an IPSec interface
type IPSecCommandRequest struct {
	// Interface identification
	InterfaceName string `json:"interface_name"`
	InterfaceID   int    `json:"interface_id"`
	InterfaceType string `json:"interface_type"` // roadwarrior, overlay_clients, site_to_site, etc.

	// IKE settings
	Version      int      `json:"version"`       // IKE version (1 or 2)
	LocalAddrs   []string `json:"local_addrs"`   // Local addresses
	RemoteAddrs  []string `json:"remote_addrs"`  // Remote addresses
	LocalPort    int      `json:"local_port"`    // IKE local port (default 500)
	RemotePort   int      `json:"remote_port"`   // IKE remote port (default 500)
	IKEProposals []string `json:"ike_proposals"` // IKE cryptographic proposals
	Encap        bool     `json:"encap"`         // Force UDP encapsulation
	MobIke       bool     `json:"mobike"`        // Enable MOBIKE
	MobIkeOff    bool     `json:"mobike_off"`    // Explicitly disable MOBIKE (default is on)

	// Lifetime settings
	IKELifetime string `json:"ike_lifetime"` // IKE SA lifetime
	ESPLifetime string `json:"esp_lifetime"` // Child SA lifetime

	// DPD settings
	DPDDelay   string `json:"dpd_delay"`
	DPDTimeout string `json:"dpd_timeout"`

	// Authentication
	AuthMethod    string   `json:"auth_method"` // psk, pubkey, eap-mschapv2, eap-tls
	LocalID       string   `json:"local_id"`
	RemoteID      string   `json:"remote_id"`
	LocalCerts    []string `json:"local_certs"`     // Certificate files (local block certs =)
	CACerts       []string `json:"ca_certs"`        // CA certs in local block (cacerts =)
	RemoteCACerts []string `json:"remote_ca_certs"` // CA certs in remote block — restricts
	// peer-config matching to clients signed by these CAs. See buildSwanctlConfigFromRequest.
	SendCert string `json:"send_cert"` // server send_cert mode; "always" for public-cert (ACME) iOS trust
	PSK      string `json:"psk"`       // Pre-shared key (encrypted)

	// Traffic selectors
	LocalTS  []string `json:"local_ts"`
	RemoteTS []string `json:"remote_ts"`

	// ESP settings
	ESPProposals []string `json:"esp_proposals"`
	Mode         string   `json:"mode"` // tunnel, transport

	// Actions
	StartAction string `json:"start_action"` // none, trap, start
	CloseAction string `json:"close_action"` // none, restart, trap
	DPDAction   string `json:"dpd_action"`   // none, restart, clear

	// Virtual IP pool (for roadwarrior) - dual-stack: IPv4 + IPv6
	PoolName      string   `json:"pool_name"`
	PoolAddrs     string   `json:"pool_addrs"`
	PoolAddrsIPv6 string   `json:"pool_addrs_ipv6"`
	ServerAddress string   `json:"server_address"` // the server's own address in PoolAddrs
	PoolDNS       []string `json:"pool_dns"`

	// EAP support (for Windows IKEv2 clients)
	EAPEnabled bool           `json:"eap_enabled"`
	EAPUsers   []IPSecEAPUser `json:"eap_users"`

	// IKEv2 INTERNAL_DNS_DOMAIN (attribute 25) - pushed to VPN clients so their
	// system resolver (getaddrinfo on iOS/macOS) routes matching domains via VPN DNS.
	// Without this, iOS ignores VPN DNS for ping/Safari even with IncludeAllNetworks=true.
	PoolDNSDomains []string `json:"pool_dns_domains"`

	// Per-connection traffic selector overrides for bypass network support.
	// When a connection has bypass networks, the server narrows local_ts to the
	// CIDR complement (everything EXCEPT bypass networks). This creates per-identity
	// connection blocks in swanctl.conf so strongSwan responds with narrowed TS
	// during IKEv2 negotiation. Works across ALL platforms (Windows, iOS, Android, Linux).
	ConnectionOverrides []IPSecConnectionOverride `json:"connection_overrides"`

	// Post-quantum safe (RFC 8784): one PPK per client. As responder,
	// strongSwan looks the PPK up by the PPK_IDENTITY the client sends, so
	// the connection carries no ppk_id and any loaded PPK is accepted.
	// PPKRequired refuses clients that do not use one; without it a client
	// that has no PPK still connects (classical only). Empty PPKs means
	// classical-only.
	PPKRequired bool       `json:"ppk_required,omitempty"`
	PPKs        []IPSecPPK `json:"ppks,omitempty"`
}

// IPSecPPK is one client's RFC 8784 post-quantum preshared key. Secret is
// 256-bit hex, with or without a 0x prefix.
type IPSecPPK struct {
	ID     string `json:"id"`
	Secret string `json:"secret"`
}

// IPSecEAPUser represents an EAP-MSCHAPv2 credential for Windows IKEv2 clients
type IPSecEAPUser struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// IPSecConnectionOverride defines per-identity traffic selector overrides.
// Each override generates a separate connection block in swanctl.conf with
// the specified remote_id and narrowed local_ts (CIDR complement of bypass networks).
type IPSecConnectionOverride struct {
	RemoteID string   `json:"remote_id"`
	LocalTS  []string `json:"local_ts"`
}

// IPSecConnectionRequest represents a request to add/manage a child SA
type IPSecConnectionRequest struct {
	InterfaceName string   `json:"interface_name"`
	ChildName     string   `json:"child_name"`
	LocalTS       []string `json:"local_ts"`
	RemoteTS      []string `json:"remote_ts"`
	ESPProposals  []string `json:"esp_proposals"`
	Mode          string   `json:"mode"`
	StartAction   string   `json:"start_action"`
	CloseAction   string   `json:"close_action"`
	DPDAction     string   `json:"dpd_action"`
}

// IPSecStatusResult represents the status of an IPSec connection
type IPSecStatusResult struct {
	InterfaceName string               `json:"interface_name"`
	State         string               `json:"state"`
	IKEVersion    int                  `json:"ike_version"`
	LocalHost     string               `json:"local_host"`
	LocalPort     int                  `json:"local_port"`
	LocalID       string               `json:"local_id"`
	RemoteHost    string               `json:"remote_host"`
	RemotePort    int                  `json:"remote_port"`
	RemoteID      string               `json:"remote_id"`
	Initiator     bool                 `json:"initiator"`
	NATLocal      bool                 `json:"nat_local"`
	NATRemote     bool                 `json:"nat_remote"`
	Encap         bool                 `json:"encap"`
	Established   int64                `json:"established"`
	RekeyTime     int64                `json:"rekey_time"`
	ChildSAs      []IPSecChildSAStatus `json:"child_sas"`
}

// IPSecChildSAStatus represents the status of a child SA
type IPSecChildSAStatus struct {
	Name        string   `json:"name"`
	Reqid       int      `json:"reqid"`
	State       string   `json:"state"`
	Mode        string   `json:"mode"`
	Protocol    string   `json:"protocol"`
	Encap       bool     `json:"encap"`
	SPIIn       string   `json:"spi_in"`
	SPIOut      string   `json:"spi_out"`
	BytesIn     int64    `json:"bytes_in"`
	BytesOut    int64    `json:"bytes_out"`
	PacketsIn   int64    `json:"packets_in"`
	PacketsOut  int64    `json:"packets_out"`
	LocalTS     []string `json:"local_ts"`
	RemoteTS    []string `json:"remote_ts"`
	InstallTime int64    `json:"install_time"`
	RekeyTime   int64    `json:"rekey_time"`
	LifeTime    int64    `json:"life_time"`
}

// ============================================================================
// INTERFACE MANAGEMENT COMMANDS
// ============================================================================

// ipsecCreateInterfaceCommand creates a new IPSec interface
func (w *WebSocketAgent) ipsecCreateInterfaceCommand(args map[string]interface{}) *CommandResult {
	logger.Info("IPSec: Creating interface")

	// Parse request
	req, err := parseIPSecRequest(args)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to parse request: %v", err),
		}
	}

	// Validate interface name
	if req.InterfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name is required",
		}
	}

	// Build swanctl configuration
	config := buildSwanctlConfigFromRequest(req)

	// Validate configuration
	generator := NewIPSecConfigGenerator()
	if err := generator.ValidateConfig(config); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("configuration validation failed: %v", err),
		}
	}

	// Write configuration file
	configPath, err := generator.WriteConfig(req.InterfaceName, config)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}
	logger.Info("IPSec: Configuration written to %s", configPath)

	// Load configuration into strongSwan via swanctl
	if err := loadSwanctlConfig(); err != nil {
		// Clean up config file on failure
		_ = generator.DeleteConfig(req.InterfaceName)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to load configuration: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": req.InterfaceName,
			"config_path":    configPath,
			"message":        fmt.Sprintf("IPSec interface %s created successfully", req.InterfaceName),
		},
	}
}

// ipsecUpdateInterfaceCommand updates an existing IPSec interface
// When identity fields (local_id, remote_id) change, performs full stop-update-start cycle
func (w *WebSocketAgent) ipsecUpdateInterfaceCommand(args map[string]interface{}) *CommandResult {
	logger.Info("IPSec: Updating interface")

	// Parse request
	req, err := parseIPSecRequest(args)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to parse request: %v", err),
		}
	}

	if req.InterfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name is required",
		}
	}

	// Check if restart is required (identity fields changed)
	restartRequired := false
	if v, ok := args["restart_required"].(bool); ok && v {
		restartRequired = true
	}
	identityChanged := false
	if v, ok := args["identity_changed"].(bool); ok && v {
		identityChanged = true
		restartRequired = true // Identity changes always require restart
	}

	if restartRequired || identityChanged {
		logger.Info("IPSec: Identity changed for %s, performing full stop-update-start cycle", req.InterfaceName)

		// Step 1: Terminate all active SAs (full stop)
		if err := terminateConnection(req.InterfaceName, "", true); err != nil {
			logger.Warning("IPSec: Failed to terminate connection %s: %v", req.InterfaceName, err)
			// Continue - connection might not be active
		}
		endCompanionSessions(req.InterfaceName)

		// Small delay to ensure clean termination
		time.Sleep(500 * time.Millisecond)
	}

	// Unload existing connection configuration
	if err := unloadConnection(req.InterfaceName); err != nil {
		logger.Warning("IPSec: Failed to unload existing connection: %v", err)
		// Continue anyway - connection might not exist
	}

	// Build and write new configuration
	config := buildSwanctlConfigFromRequest(req)
	generator := NewIPSecConfigGenerator()

	if err := generator.ValidateConfig(config); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("configuration validation failed: %v", err),
		}
	}

	configPath, err := generator.WriteConfig(req.InterfaceName, config)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}

	// Reload configuration
	if err := loadSwanctlConfig(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to reload configuration: %v", err),
		}
	}

	// If restart was required, re-initiate the connection
	if restartRequired {
		logger.Info("IPSec: Re-initiating connection %s after identity update", req.InterfaceName)

		// Small delay to ensure config is fully loaded
		time.Sleep(300 * time.Millisecond)

		if err := initiateConnection(req.InterfaceName, ""); err != nil {
			logger.Warning("IPSec: Failed to re-initiate connection %s: %v", req.InterfaceName, err)
			// Return success anyway - config is updated, connection can be started manually
			return &CommandResult{
				Success: true,
				Result: map[string]interface{}{
					"interface_name":   req.InterfaceName,
					"config_path":      configPath,
					"identity_changed": identityChanged,
					"restart_required": restartRequired,
					"connection_state": "config_updated_start_failed",
					"message":          fmt.Sprintf("IPSec interface %s config updated, but auto-start failed: %v", req.InterfaceName, err),
				},
			}
		}

		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"interface_name":   req.InterfaceName,
				"config_path":      configPath,
				"identity_changed": identityChanged,
				"restart_required": restartRequired,
				"connection_state": "restarted",
				"message":          fmt.Sprintf("IPSec interface %s updated and restarted successfully", req.InterfaceName),
			},
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": req.InterfaceName,
			"config_path":    configPath,
			"message":        fmt.Sprintf("IPSec interface %s updated successfully", req.InterfaceName),
		},
	}
}

// ipsecDeleteInterfaceCommand deletes an IPSec interface
func (w *WebSocketAgent) ipsecDeleteInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		// Try alternate field name
		interfaceName, _ = args["name"].(string)
	}

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name is required",
		}
	}

	logger.Info("IPSec: Deleting interface %s", interfaceName)

	// Terminate any active connections first
	if err := terminateConnection(interfaceName, "", true); err != nil {
		logger.Warning("IPSec: Failed to terminate connections: %v", err)
		// Continue anyway
	}
	endCompanionSessions(interfaceName)

	// Delete configuration file
	generator := NewIPSecConfigGenerator()
	if err := generator.DeleteConfig(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to delete config file: %v", err),
		}
	}

	// Reload so strongSwan drops the connection that is no longer in conf.d.
	// This used to call swanctl --unload-conn, which swanctl does not have:
	// the deleted interface stayed loaded and kept accepting clients until
	// some later reload.
	// A stopped interface's config is parked as .conf.off; remove it too, and
	// drop the name from the autostart off-list. Both used to survive the
	// delete, so a new interface of the same name stayed off at boot.
	if err := removeFilesWithSudo(ipsecOffPath(interfaceName)); err != nil {
		logger.Warning("IPSec: %s: parked config not removed: %v", interfaceName, err)
	}
	if ipsecOffListHas(interfaceName) {
		if err := setIPSecAutostart(interfaceName, true); err != nil {
			logger.Warning("IPSec: %s: not removed from the autostart off-list: %v", interfaceName, err)
		}
	}

	if err := loadSwanctlConfig(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("config of %s deleted, but strongSwan did not reload and may still serve it: %v", interfaceName, err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"message":        fmt.Sprintf("IPSec interface %s deleted successfully", interfaceName),
		},
	}
}

// ipsecStartInterfaceCommand initiates an IPSec connection
func (w *WebSocketAgent) ipsecStartInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	childName, _ := args["child_name"].(string)
	timeout := getIntArg(args, "timeout", 30)
	createConfig := getBoolArg(args, "create_config", false)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name is required",
		}
	}

	logger.Info("IPSec: Starting interface %s (create_config=%v)", interfaceName, createConfig)

	// A stopped interface's config is parked; make it loadable again.
	wasParked := ipsecInterfaceStopped(interfaceName)
	if err := activateIPSecConfig(interfaceName); err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	// Check if configuration exists, create if needed
	configPath := filepath.Join(SwanctlConfigDir, sanitizeConfigName(interfaceName)+".conf")
	if _, statErr := os.Stat(configPath); statErr == nil && wasParked && !createConfig {
		// Moving the parked file back does not load it. Without this a restart
		// by name (stop + start) reported "ready for connections" while charon
		// had nothing loaded for the interface.
		if err := loadSwanctlConfig(); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to load configuration: %v", err)}
		}
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) || createConfig {
		logger.Info("IPSec: Configuration file not found or create_config set, creating configuration")

		// Build swanctl configuration from provided args (JSON round-trip to pick up all fields including EAP)
		req, parseErr := parseIPSecRequest(args)
		if parseErr != nil {
			logger.Warning("IPSec: Failed to parse request via JSON, falling back to manual: %v", parseErr)
			req = &IPSecCommandRequest{
				InterfaceName: interfaceName,
				Version:       getIntArg(args, "version", 2),
				LocalAddrs:    getStringSliceArg(args, "local_addrs", nil),
				RemoteAddrs:   getStringSliceArg(args, "remote_addrs", nil),
				LocalPort:     getIntArg(args, "local_port", 500),
				IKEProposals:  getStringSliceArg(args, "ike_proposals", nil),
				ESPProposals:  getStringSliceArg(args, "esp_proposals", nil),
				IKELifetime:   getStringArg(args, "ike_lifetime", ""),
				ESPLifetime:   getStringArg(args, "esp_lifetime", ""),
				DPDDelay:      getStringArg(args, "dpd_delay", ""),
				DPDTimeout:    getStringArg(args, "dpd_timeout", ""),
				AuthMethod:    getStringArg(args, "auth_method", "pubkey"),
				LocalID:       getStringArg(args, "local_id", ""),
				RemoteID:      getStringArg(args, "remote_id", ""),
				LocalCerts:    getStringSliceArg(args, "local_certs", nil),
				CACerts:       getStringSliceArg(args, "ca_certs", nil),
				RemoteCACerts: getStringSliceArg(args, "remote_ca_certs", nil),
				SendCert:      getStringArg(args, "send_cert", ""),
				LocalTS:       getStringSliceArg(args, "local_ts", nil),
				RemoteTS:      getStringSliceArg(args, "remote_ts", nil),
				Mode:          getStringArg(args, "mode", "tunnel"),
				StartAction:   getStringArg(args, "start_action", "trap"),
				PoolName:      getStringArg(args, "pool_name", ""),
				PoolAddrs:     getStringArg(args, "pool_addrs", ""),
				PoolAddrsIPv6: getStringArg(args, "pool_addrs_ipv6", ""),
				ServerAddress: getStringArg(args, "server_address", ""),
				PoolDNS:       getStringSliceArg(args, "pool_dns", nil),
			}
		}
		config := buildSwanctlConfigFromRequest(req)

		generator := NewIPSecConfigGenerator()
		if _, err := generator.WriteConfig(interfaceName, config); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to write config: %v", err),
			}
		}
		logger.Info("IPSec: Configuration written to %s", configPath)

		// Load configuration into strongSwan
		if err := loadSwanctlConfig(); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to load configuration: %v", err),
			}
		}
		logger.Info("IPSec: Configuration loaded into strongSwan")
	}

	// For server-type configurations (roadwarrior + overlay_clients), we don't initiate - we wait for clients
	// Just return success after ensuring config is loaded
	interfaceType := getStringArg(args, "interface_type", "roadwarrior")
	if interfaceType == "roadwarrior" || interfaceType == "overlay_clients" {
		// Install pool-wide ip6tables MASQUERADE for the IPv6 pool BEFORE
		// the first client connects. Without this the per-client lazy
		// rule (ensureVIPSubnetMasqueradeIPv6, called from the overlay-
		// client routing handler) was the only thing setting v6 NAT --
		// and a freshly-deployed twin then had no v6 egress at all
		// until the first lucky client triggered the lazy installer.
		// This is the v6 mirror of what ensureNAT() does for IPv4 in
		// the existing server-routing setup. No-op when no v6 pool.
		if poolV6 := strings.TrimSpace(getStringArg(args, "pool_addrs_ipv6", "")); poolV6 != "" {
			if merr := w.ensureVPNPoolMasqueradeIPv6(poolV6); merr != nil {
				logger.Warning("IPSec: pool-wide v6 MASQUERADE for %s failed: %v (continuing)", poolV6, merr)
			}
		}
		// Cross-agent DNS DNAT — install PREROUTING -d <push_dns> -p udp/tcp
		// --dport 53 -j DNAT --to 127.0.0.1:53 if push_dns is NOT a local IP.
		// Necessary when the IPSec interface lives on a twin/clone agent that
		// doesn't own the gateway's internal DNS IP (e.g. ipsShield2 on
		// a remote peer pushes a DNS IP that lives on the gateway host). Without
		// this the client's DNS queries leave via eth0 toward the public
		// internet and die on the RFC1918 destination. Installed once at
		// interface-start (idempotent) so DNS works from the very first
		// client connect, not lazily after the first per-client setup.
		// `pool_dns` is the field the gateway puts the interface's push_dns into
		// (it ends up as `dns = ...` in the strongSwan pool block). Empty list
		// (no DNS configured) → helper iterates 0 times, no-op.
		poolDNS := getStringSliceArg(args, "pool_dns", nil)
		if len(poolDNS) > 0 {
			logger.Info("IPSec: ensuring cross-agent DNS DNAT for %d server(s): %v", len(poolDNS), poolDNS)
			w.ensureCrossAgentDNSDNAT(poolDNS)
		}
		logger.Info("IPSec: Server interface %s (%s) is ready for incoming connections", interfaceName, interfaceType)
		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"interface_name": interfaceName,
				"message":        fmt.Sprintf("IPSec server interface %s is ready for connections", interfaceName),
				"status":         "listening",
			},
		}
	}

	// For client/site-to-site, initiate the connection
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	cmdArgs := []string{"--initiate", "--ike", interfaceName}
	if childName != "" {
		cmdArgs = append(cmdArgs, "--child", childName)
	}
	cmdArgs = append(cmdArgs, "--timeout", fmt.Sprintf("%d", timeout))

	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to initiate connection: %v - %s", err, string(output)),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"message":        fmt.Sprintf("IPSec interface %s initiated successfully", interfaceName),
			"output":         string(output),
		},
	}
}

// ipsecStopInterfaceCommand terminates an IPSec connection
func (w *WebSocketAgent) ipsecStopInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	childName, _ := args["child_name"].(string)
	force := getBoolArg(args, "force", false)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name is required",
		}
	}

	logger.Info("IPSec: Stopping interface %s", interfaceName)

	// Use swanctl to terminate active connections (if any)
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	cmdArgs := []string{"--terminate", "--ike", interfaceName}
	if childName != "" {
		cmdArgs = append(cmdArgs, "--child", childName)
	}
	if force {
		cmdArgs = append(cmdArgs, "--force")
	}

	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	// Try to terminate, but don't fail if there's nothing to terminate
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	outputStr := string(output)
	if err != nil {
		// Check if error is because there's no SA to terminate (expected for server mode)
		if !strings.Contains(outputStr, "no matching") && !strings.Contains(outputStr, "not found") {
			logger.Warning("IPSec: Terminate returned error (may be OK): %v - %s", err, outputStr)
		}
		// Continue anyway - we still want to unload the connection
	}
	if childName == "" {
		endCompanionSessions(interfaceName)
	}

	// Unload the interface: park its config (.conf.off) and reload, which
	// makes strongSwan drop every connection that is no longer in conf.d.
	// swanctl has no --unload-conn (strongSwan 6.0 answers "unrecognized
	// option"); the call that used to be here failed with only a warning, so
	// a stopped server kept its connection loaded and accepted new clients.
	// Parking also keeps the interface stopped across later --load-all runs
	// (DNS sync, overlay recovery, PPK changes) and reboots. A single child
	// stop only terminates that child above.
	if childName == "" {
		if err := deactivateIPSecConfig(interfaceName); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("interface %s: SAs terminated, but its config could not be parked: %v", interfaceName, err)}
		}
		if err := loadSwanctlConfig(); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("interface %s: config parked, but strongSwan did not reload: %v", interfaceName, err)}
		}
	}

	logger.Info("IPSec: Interface %s stopped successfully", interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"message":        fmt.Sprintf("IPSec interface %s stopped successfully", interfaceName),
			"output":         string(output),
		},
	}
}

// ipsecRestartInterfaceCommand restarts an IPSec connection
func (w *WebSocketAgent) ipsecRestartInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name is required",
		}
	}

	logger.Info("IPSec: Restarting interface %s", interfaceName)

	// Stop the interface first
	stopResult := w.ipsecStopInterfaceCommand(args)
	if !stopResult.Success {
		logger.Warning("IPSec: Stop failed (continuing): %s", stopResult.Error)
		// Continue anyway - might not be running
	}

	// Brief delay to ensure cleanup
	time.Sleep(500 * time.Millisecond)

	// Start the interface
	return w.ipsecStartInterfaceCommand(args)
}

// ============================================================================
// STATUS AND METRICS COMMANDS
// ============================================================================

// ipsecGetStatusCommand returns the status of an IPSec connection
func (w *WebSocketAgent) ipsecGetStatusCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)

	logger.Info("IPSec: Getting status for %s", interfaceName)

	// Use swanctl to list SAs
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	cmdArgs := []string{"--list-sas"}
	if interfaceName != "" {
		cmdArgs = append(cmdArgs, "--ike", interfaceName)
	}

	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to get status: %v - %s", err, string(output)),
		}
	}

	// Parse the output and return structured status
	statuses := parseSwanctlSAOutput(string(output))

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"connections": statuses,
			"raw_output":  string(output),
		},
	}
}

// ipsecGetStatsCommand returns strongSwan daemon statistics
func (w *WebSocketAgent) ipsecGetStatsCommand(args map[string]interface{}) *CommandResult {
	logger.Info("IPSec: Getting daemon statistics")

	// Use swanctl to get stats
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	cmdArgs := []string{"--stats"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to get stats: %v - %s", err, string(output)),
		}
	}

	// Parse stats output
	stats := parseSwanctlStatsOutput(string(output))

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"stats":      stats,
			"raw_output": string(output),
		},
	}
}

// ipsecListSAsCommand lists all active Security Associations
func (w *WebSocketAgent) ipsecListSAsCommand(args map[string]interface{}) *CommandResult {
	logger.Info("IPSec: Listing Security Associations")

	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	cmdArgs := []string{"--list-sas", "--raw"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to list SAs: %v - %s", err, string(output)),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"sas":        parseSwanctlSAOutput(string(output)),
			"raw_output": string(output),
		},
	}
}

// ipsecListConnsCommand lists all loaded connection configurations
func (w *WebSocketAgent) ipsecListConnsCommand(args map[string]interface{}) *CommandResult {
	logger.Info("IPSec: Listing connections")

	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	cmdArgs := []string{"--list-conns"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to list connections: %v - %s", err, string(output)),
		}
	}

	// Parse connections output
	connections := parseSwanctlConnsOutput(string(output))

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"connections": connections,
			"raw_output":  string(output),
		},
	}
}

// ============================================================================
// CHILD SA MANAGEMENT COMMANDS
// ============================================================================

// ipsecAddConnectionCommand adds (or replaces) a child SA in the swanctl config
// of an already-deployed interface and reloads strongSwan.
//
// The gateway sends only child-level fields (child_name, local_ts, remote_ts,
// esp_proposals, ...) and never the interface's IKE settings, certificates or
// pools, so the agent cannot regenerate the whole config from the command
// payload. The on-disk config written by ipsecCreateInterfaceCommand IS the
// desired state for everything except this child, so the child block is spliced
// into it with the config generator's own writer (no second config format) and
// the result is loaded via swanctl. Re-adding the same child name replaces its
// block, which makes the command idempotent.
//
// Every failure - unreadable config, missing connection block, failed write,
// failed reload - is returned to the gateway. Nothing here reports success for
// work it did not do.
func (w *WebSocketAgent) ipsecAddConnectionCommand(args map[string]interface{}) *CommandResult {
	interfaceName := getStringArg(args, "interface_name", "")
	childName := ipsecChildNameFromArgs(args)

	if interfaceName == "" || childName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name and child_name (or connection_name) are required",
		}
	}

	logger.Info("IPSec: Adding child SA %s to interface %s", childName, interfaceName)

	configPath := ipsecInterfaceConfigPath(interfaceName)
	original, err := readFileWithSudo(configPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error: fmt.Sprintf("failed to read %s: %v (the interface must be deployed before a connection can be added)",
				configPath, err),
		}
	}

	child := buildSwanctlChildFromArgs(args, childName, string(original), interfaceName)

	updated, err := upsertSwanctlChild(string(original), interfaceName, child)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to add child SA %s to %s: %v", childName, configPath, err),
		}
	}

	if err := writeSwanctlConfigAndReload(configPath, updated, original); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to apply child SA %s: %v", childName, err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"child_name":     childName,
			"config_path":    configPath,
			"config_changed": true,
			"child_config":   child,
			"message": fmt.Sprintf("Child SA %s written to %s and loaded into strongSwan",
				childName, configPath),
		},
	}
}

// ipsecRemoveConnectionCommand terminates a child SA AND removes it from the
// swanctl config, then reloads strongSwan.
//
// Terminating alone is not a removal: a child left in the config comes back on
// the next `swanctl --load-all`, strongSwan restart or reboot, so a revoked
// connection would silently keep working. A failed termination means the SA is
// still up and is reported as a failure instead of a log line.
func (w *WebSocketAgent) ipsecRemoveConnectionCommand(args map[string]interface{}) *CommandResult {
	interfaceName := getStringArg(args, "interface_name", "")
	childName := ipsecChildNameFromArgs(args)

	if interfaceName == "" || childName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name and child_name (or connection_name) are required",
		}
	}

	logger.Info("IPSec: Removing child SA %s from interface %s", childName, interfaceName)

	// terminateConnection already treats "no matching SAs to terminate found" as
	// success, so a real error here means the SA could not be torn down.
	if err := terminateChildSA(interfaceName, childName, false); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to terminate child SA %s on %s: %v", childName, interfaceName, err),
		}
	}
	// A road-warrior client's session carries the interface's name, not its own.
	if client := ipsecClientMatchFromArgs(args); !client.empty() {
		if _, err := w.terminateIPSecClientSessions(interfaceName, client); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to end the client's session on %s: %v", interfaceName, err),
			}
		}
	}

	configPath := ipsecInterfaceConfigPath(interfaceName)

	// No config file means the child SA is verifiably not configured: the SA was
	// terminated and there is nothing to rewrite. Report the absence explicitly
	// rather than claiming a config change.
	if !swanctlConfigExists(interfaceName) {
		logger.Warning("IPSec: no swanctl config at %s - child SA %s terminated, nothing to remove from the config",
			configPath, childName)
		return &CommandResult{
			Success: true,
			Result: ipsecRemoveResult(interfaceName, childName, configPath, false,
				fmt.Sprintf("Child SA %s terminated; no swanctl config at %s", childName, configPath)),
		}
	}

	original, err := readFileWithSudo(configPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read %s: %v", configPath, err),
		}
	}

	updated, removed := removeSwanctlChild(string(original), interfaceName, childName)
	if !removed {
		logger.Warning("IPSec: child SA %s is not present in %s - nothing to remove from the config",
			childName, configPath)
		return &CommandResult{
			Success: true,
			Result: ipsecRemoveResult(interfaceName, childName, configPath, false,
				fmt.Sprintf("Child SA %s terminated; it was not present in %s", childName, configPath)),
		}
	}

	if err := writeSwanctlConfigAndReload(configPath, updated, original); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to remove child SA %s from the config: %v", childName, err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: ipsecRemoveResult(interfaceName, childName, configPath, true,
			fmt.Sprintf("Child SA %s terminated and removed from %s", childName, configPath)),
	}
}

// ipsecRemoveResult builds the result payload of ipsecRemoveConnectionCommand.
// config_changed tells the gateway whether the swanctl config was actually
// rewritten, so "already gone" is never indistinguishable from "removed".
func ipsecRemoveResult(interfaceName, childName, configPath string, changed bool, message string) map[string]interface{} {
	return map[string]interface{}{
		"interface_name": interfaceName,
		"child_name":     childName,
		"config_path":    configPath,
		"config_changed": changed,
		"message":        message,
	}
}

// ============================================================================
// CHILD SA CONFIG SPLICING
// ============================================================================
//
// swanctl config files under /etc/swanctl/conf.d are written exclusively by
// IPSecConfigGenerator (they carry its "Do not edit manually" header), so their
// shape is known: one block header per line ending in "{", one closing "}" per
// line, nesting connections > <connection> > children > <child>. The helpers
// below locate a block by that structure and splice a single child block in or
// out. The child block itself is rendered by the generator's own writeChild, so
// there is exactly one place that knows the swanctl syntax.
// ============================================================================

// swanctlChildIndent is the nesting depth at which a child SA block is written:
// connections(0) > <connection>(1) > children(2) > <child>(3). Matches the
// indentation IPSecConfigGenerator.writeConnection uses for its own children.
const swanctlChildIndent = 3

// swanctlConfigExists reports whether an interface has a swanctl config file on
// disk. It is a var for the same reason execCommand / readFileWithSudo are: it
// touches a privileged system path, so tests substitute it.
var swanctlConfigExists = func(interfaceName string) bool {
	return NewIPSecConfigGenerator().ConfigExists(interfaceName)
}

// ipsecChildNameFromArgs resolves the child SA name. child_name in swanctl.conf
// is what the gateway stores as connection_name, and some callers send only the
// latter (see cmd/gateway/connect_enrollment_v2_api.go).
//
// Clients are named freely ("My iPhone"); a swanctl section name takes no
// spaces or special characters, quoted or not, so the config would not load.
func ipsecChildNameFromArgs(args map[string]interface{}) string {
	name := getStringArg(args, "child_name", "")
	if name == "" {
		name = getStringArg(args, "connection_name", "")
	}
	return swanctlNameInvalid.ReplaceAllString(name, "-")
}

var swanctlNameInvalid = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// buildSwanctlChildFromArgs builds the child SA from the command arguments.
// Selectors the gateway does not send are those of the interface's own child.
func buildSwanctlChildFromArgs(args map[string]interface{}, childName, content, connName string) *SwanctlChild {
	interfaceLocalTS, interfaceRemoteTS, handsOutAddresses := interfaceSelectors(content, connName)
	localTS := getStringSliceArg(args, "local_ts", nil)
	if len(localTS) == 0 {
		localTS = interfaceLocalTS
	}
	if len(localTS) == 0 {
		localTS = []string{"0.0.0.0/0"}
	}
	return &SwanctlChild{
		Name:         childName,
		LocalTS:      localTS,
		RemoteTS:     clientRemoteTS(getStringSliceArg(args, "remote_ts", nil), interfaceRemoteTS, handsOutAddresses),
		ESPProposals: getStringSliceArg(args, "esp_proposals", strings.Split(DefaultESPProposals, ",")),
		Mode:         getStringArg(args, "mode", "tunnel"),
		StartAction:  getStringArg(args, "start_action", "trap"),
		CloseAction:  getStringArg(args, "close_action", "none"),
		DPDAction:    getStringArg(args, "dpd_action", "restart"),
		RekeyTime:    getStringArg(args, "rekey_time", ""),
		// set_mark_in forces a fresh FIB lookup after xfrm decapsulation and is an
		// interface-wide property (see buildSwanctlConfigFromRequest). A child added
		// to an interface that uses it must carry the same mark, otherwise its
		// decapsulated traffic is never rerouted. Inherit the interface's own value
		// unless the gateway sends an explicit one.
		SetMarkIn: getStringArg(args, "set_mark_in", inheritedSetMarkIn(content, connName)),
	}
}

// renderSwanctlChildBlock renders one child SA block using the config
// generator's writer, so the spliced block is byte-identical to the blocks a
// full interface deploy writes.
func renderSwanctlChildBlock(child *SwanctlChild) string {
	var buf bytes.Buffer
	NewIPSecConfigGenerator().writeChild(&buf, child.Name, child, swanctlChildIndent)
	return buf.String()
}

// findSwanctlBlockLines walks a block path (e.g. "connections", "ipsec0",
// "children") and returns the line index of the innermost block's opening line
// and of its closing brace line.
func findSwanctlBlockLines(lines []string, path ...string) (open, closeLine int, ok bool) {
	from, until := 0, len(lines)
	open, closeLine = -1, -1

	for _, name := range path {
		o, c, found := findSwanctlBlockInRange(lines, from, until, name)
		if !found {
			return 0, 0, false
		}
		open, closeLine = o, c
		from, until = o+1, c
	}

	if open < 0 {
		return 0, 0, false
	}
	return open, closeLine, true
}

// findSwanctlBlockInRange finds a block named `name` at the top nesting level of
// lines[from:until] and returns its opening and closing line indices.
func findSwanctlBlockInRange(lines []string, from, until int, name string) (open, closeLine int, ok bool) {
	depth := 0
	open = -1

	for i := from; i < until && i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		switch {
		case strings.HasSuffix(trimmed, "{"):
			if depth == 0 && open < 0 && strings.TrimSpace(strings.TrimSuffix(trimmed, "{")) == name {
				open = i
			}
			depth++
		case strings.HasPrefix(trimmed, "}"):
			depth--
			if open >= 0 && depth == 0 {
				return open, i, true
			}
		}
	}

	return 0, 0, false
}

// upsertSwanctlChild writes the child block into the children block of the named
// connection, replacing any existing block of the same name (idempotent re-add).
func upsertSwanctlChild(content, connName string, child *SwanctlChild) (string, error) {
	stripped, _ := removeSwanctlChild(content, connName, child.Name)

	lines := strings.Split(stripped, "\n")
	_, childrenClose, ok := findSwanctlBlockLines(lines, "connections", connName, "children")
	if !ok {
		return "", fmt.Errorf("connection %q has no children block in the swanctl config", connName)
	}

	block := strings.Split(strings.TrimRight(renderSwanctlChildBlock(child), "\n"), "\n")

	out := make([]string, 0, len(lines)+len(block))
	out = append(out, lines[:childrenClose]...)
	out = append(out, block...)
	out = append(out, lines[childrenClose:]...)

	return strings.Join(out, "\n"), nil
}

// removeSwanctlChild removes the named child block from the named connection.
// The second return value reports whether the config actually changed: a child
// that is not in the config is not an error, but it must not be reported as a
// removal either.
func removeSwanctlChild(content, connName, childName string) (string, bool) {
	lines := strings.Split(content, "\n")

	childrenOpen, childrenClose, ok := findSwanctlBlockLines(lines, "connections", connName, "children")
	if !ok {
		return content, false
	}

	open, closeLine, ok := findSwanctlBlockInRange(lines, childrenOpen+1, childrenClose, childName)
	if !ok {
		return content, false
	}

	out := make([]string, 0, len(lines))
	out = append(out, lines[:open]...)
	out = append(out, lines[closeLine+1:]...)

	return strings.Join(out, "\n"), true
}

// inheritedSetMarkIn returns the set_mark_in value configured on the named
// connection, or "" when the interface does not use one.
func inheritedSetMarkIn(content, connName string) string {
	lines := strings.Split(content, "\n")

	open, closeLine, ok := findSwanctlBlockLines(lines, "connections", connName)
	if !ok {
		return ""
	}

	for _, line := range lines[open+1 : closeLine] {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if found && strings.TrimSpace(key) == "set_mark_in" {
			return strings.TrimSpace(value)
		}
	}

	return ""
}

// writeSwanctlConfigAndReload persists a rewritten swanctl config and loads it
// into strongSwan. A reload failure restores the previous file (and reloads it
// back) so the on-disk config never disagrees with what charon has loaded, and
// the error is returned: a config that does not load is a failed command, not a
// warning.
func writeSwanctlConfigAndReload(configPath, updated string, original []byte) error {
	if err := writeFileWithSudo(configPath, []byte(updated), 0600); err != nil {
		return fmt.Errorf("failed to write %s: %w", configPath, err)
	}

	if err := loadSwanctlConfig(); err != nil {
		if restoreErr := writeFileWithSudo(configPath, original, 0600); restoreErr != nil {
			logger.Error("IPSec: failed to restore %s after reload failure: %v", configPath, restoreErr)
		} else if reloadErr := loadSwanctlConfig(); reloadErr != nil {
			logger.Error("IPSec: reload after restoring %s also failed: %v", configPath, reloadErr)
		}
		return fmt.Errorf("swanctl reload of %s failed: %w", configPath, err)
	}

	logger.Info("IPSec: %s rewritten and loaded into strongSwan", configPath)
	return nil
}

// ipsecInitiateCommand initiates a specific child SA
func (w *WebSocketAgent) ipsecInitiateCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	childName, _ := args["child_name"].(string)
	timeout := getIntArg(args, "timeout", 30)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("IPSec: Initiating child SA %s on interface %s", childName, interfaceName)

	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	cmdArgs := []string{"--initiate", "--ike", interfaceName}
	if childName != "" {
		cmdArgs = append(cmdArgs, "--child", childName)
	}
	cmdArgs = append(cmdArgs, "--timeout", fmt.Sprintf("%d", timeout))

	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to initiate: %v - %s", err, string(output)),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"child_name":     childName,
			"output":         string(output),
		},
	}
}

// ipsecTerminateCommand ends the sessions of one client (identities,
// common_name, virtual_ips) or one named child SA (child_name).
//
// It needs one of them: with the interface name alone swanctl ends the
// sessions of every client on the interface.
func (w *WebSocketAgent) ipsecTerminateCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	childName, _ := args["child_name"].(string)
	client := ipsecClientMatchFromArgs(args)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}
	if client.empty() && childName == "" {
		return &CommandResult{
			Success: false,
			Error:   "the client's identity (identities, common_name or virtual_ips) or child_name is required",
		}
	}

	ended := 0
	var err error
	if client.empty() {
		logger.Info("IPSec: Terminating child SA %s on interface %s", childName, interfaceName)
		err = terminateChildSA(interfaceName, childName, getBoolArg(args, "force", false))
	} else {
		ended, err = w.terminateIPSecClientSessions(interfaceName, client)
	}
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to terminate: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"child_name":     childName,
			"sessions_ended": ended,
			"message":        "Connection terminated successfully",
		},
	}
}

// ============================================================================
// CERTIFICATE AND KEY MANAGEMENT COMMANDS
// ============================================================================

// ipsecLoadCertCommand loads a certificate into charon.
// Supports type=x509 (end-entity certs) and type=x509ca (CA certs).
// Supports name parameter for clean filenames (e.g., "my-ca" -> "my-ca.pem").
func (w *WebSocketAgent) ipsecLoadCertCommand(args map[string]interface{}) *CommandResult {
	certType, _ := args["type"].(string)
	certData, _ := args["data"].(string)
	certFile, _ := args["file"].(string)
	certName, _ := args["name"].(string)

	if certType == "" {
		certType = "x509" // Default to X.509
	}

	logger.Info("IPSec: Loading certificate (type: %s, name: %s)", certType, certName)

	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	// Determine target directory based on certificate type
	certDir := "/etc/swanctl/x509"
	if certType == "x509ca" {
		certDir = "/etc/swanctl/x509ca"
	}

	// If file path provided, load from file
	// If data provided, write to appropriate swanctl directory
	var targetFile string
	switch {
	case certFile != "":
		targetFile = certFile
	case certData != "":
		// Build filename: prefer name parameter, fall back to timestamp
		fileName := fmt.Sprintf("cert_%d.pem", time.Now().UnixNano())
		if certName != "" {
			fileName = certName + ".pem"
		}

		targetFile = filepath.Join(certDir, fileName)
		if err := mkdirWithSudo(certDir, 0755); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to create certificate directory: %v", err),
			}
		}
		if err := writeFileWithSudo(targetFile, []byte(certData), 0644); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to write certificate: %v", err),
			}
		}
	default:
		return &CommandResult{
			Success: false,
			Error:   "either 'file' or 'data' must be provided",
		}
	}

	// Reload credentials
	cmdArgs := []string{"--load-creds"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to load credentials: %v - %s", err, string(output)),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"type":    certType,
			"file":    targetFile,
			"message": "Certificate loaded successfully",
		},
	}
}

// ipsecLoadKeyCommand loads a private key into charon.
// Supports name parameter for clean filenames (e.g., "my-cert" -> "my-cert.pem").
func (w *WebSocketAgent) ipsecLoadKeyCommand(args map[string]interface{}) *CommandResult {
	keyType, _ := args["type"].(string)
	keyData, _ := args["data"].(string)
	keyFile, _ := args["file"].(string)
	keyName, _ := args["name"].(string)

	if keyType == "" {
		keyType = "rsa" // Default to RSA
	}

	logger.Info("IPSec: Loading private key (type: %s, name: %s)", keyType, keyName)

	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	// If file path provided, use it
	// If data provided, write to swanctl/private directory
	var targetFile string
	switch {
	case keyFile != "":
		targetFile = keyFile
	case keyData != "":
		// Build filename: prefer name parameter, fall back to timestamp
		fileName := fmt.Sprintf("key_%d.pem", time.Now().UnixNano())
		if keyName != "" {
			fileName = keyName + ".pem"
		}

		keyDir := "/etc/swanctl/private"
		targetFile = filepath.Join(keyDir, fileName)
		if err := mkdirWithSudo(keyDir, 0700); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to create private key directory: %v", err),
			}
		}
		if err := writeFileWithSudo(targetFile, []byte(keyData), 0600); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to write private key: %v", err),
			}
		}
	default:
		return &CommandResult{
			Success: false,
			Error:   "either 'file' or 'data' must be provided",
		}
	}

	// Reload credentials
	cmdArgs := []string{"--load-creds"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to load credentials: %v - %s", err, string(output)),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"type":    keyType,
			"file":    targetFile,
			"message": "Private key loaded successfully",
		},
	}
}

// ipsecLoadSharedCommand loads a shared secret (PSK)
func (w *WebSocketAgent) ipsecLoadSharedCommand(args map[string]interface{}) *CommandResult {
	secretID, _ := args["id"].(string)
	secretData, _ := args["secret"].(string)
	owners := getStringSliceArg(args, "owners", nil)

	if secretID == "" || secretData == "" {
		return &CommandResult{
			Success: false,
			Error:   "id and secret are required",
		}
	}

	logger.Info("IPSec: Loading shared secret (id: %s)", secretID)

	// Write to swanctl.conf secrets section or use swanctl --load-creds
	// For now, we'll write to a secrets file
	secretsFile := filepath.Join(SwanctlConfigDir, fmt.Sprintf("secrets_%s.conf", sanitizeConfigName(secretID)))

	secretsContent := fmt.Sprintf(`# Auto-generated secrets configuration
# Managed by Privycs - do not edit manually

secrets {
    ike-%s {
        id = %s
        secret = "%s"
`, secretID, secretID, secretData)

	if len(owners) > 0 {
		for _, owner := range owners {
			secretsContent += fmt.Sprintf("        id = %s\n", owner)
		}
	}
	secretsContent += "    }\n}\n"

	if err := writeFileWithSudo(secretsFile, []byte(secretsContent), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write secrets file: %v", err),
		}
	}

	// Reload secrets
	if err := loadSwanctlSecrets(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to load secrets: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"id":      secretID,
			"message": "Shared secret loaded successfully",
		},
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// parseIPSecRequest parses the command arguments into an IPSecCommandRequest
func parseIPSecRequest(args map[string]interface{}) (*IPSecCommandRequest, error) {
	// Convert to JSON and back for easy parsing
	data, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal args: %w", err)
	}

	var req IPSecCommandRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal request: %w", err)
	}

	return &req, nil
}

// publicCertSendCertReq returns "no" for public-cert (ACME/LE) interfaces so the
// server does not advertise its trusted CAs in a certreq. The gateway flags a
// public-cert interface by setting send_cert to "always"; for those, suppressing
// the certreq stops clients (notably the Android strongSwan client) from
// validating the public server certificate against the private client CA. Empty
// for self-signed interfaces preserves strongSwan's default behaviour.
func publicCertSendCertReq(sendCert string) string {
	if sendCert == "always" {
		return "no"
	}
	return ""
}

// buildSwanctlConfigFromRequest builds a SwanctlConfig from the request
func buildSwanctlConfigFromRequest(req *IPSecCommandRequest) *SwanctlConfig {
	// Set defaults
	if req.Version == 0 {
		req.Version = 2 // Default to IKEv2
	}
	if len(req.IKEProposals) == 0 {
		req.IKEProposals = strings.Split(DefaultIKEProposals, ",")
	}
	if len(req.ESPProposals) == 0 {
		req.ESPProposals = strings.Split(DefaultESPProposals, ",")
	}
	if req.IKELifetime == "" {
		req.IKELifetime = DefaultIKELifetime
	}
	if req.ESPLifetime == "" {
		req.ESPLifetime = DefaultESPLifetime
	}
	if req.DPDDelay == "" {
		req.DPDDelay = DefaultDPDDelay
	}
	if req.DPDTimeout == "" {
		req.DPDTimeout = DefaultDPDTimeout
	}
	if req.AuthMethod == "" {
		req.AuthMethod = "pubkey"
	}
	if req.Mode == "" {
		req.Mode = "tunnel"
	}
	if req.StartAction == "" {
		req.StartAction = "trap"
	}
	if req.CloseAction == "" {
		// Default to "none" for roadwarrior clients. When a remote client deletes
		// its CHILD_SA, the server must NOT try to re-establish it via
		// CREATE_CHILD_SA -- Windows IKEv2 rejects server-initiated CHILD_SA
		// creation with MS_NOTIFY_STATUS(87) and then tears down the entire IKE_SA.
		// For site-to-site tunnels, set close_action explicitly to "restart".
		req.CloseAction = "none"
	}
	if req.DPDAction == "" {
		req.DPDAction = "restart"
	}
	if len(req.LocalTS) == 0 {
		// Include both IPv4 and IPv6 catch-all traffic selectors. Without ::/0,
		// dual-stack clients (especially Windows 11) leak IPv6 traffic outside
		// the tunnel -- the VPN shows "connected" but IPv6-preferred apps like
		// curl resolve via AAAA records and bypass the tunnel entirely.
		req.LocalTS = []string{"0.0.0.0/0", "::/0"}
	}
	if len(req.RemoteTS) == 0 {
		req.RemoteTS = []string{"dynamic"}
	}

	// Determine Child SA rekey_time. For roadwarrior/overlay_clients interfaces,
	// Windows clients behind NAT reject server-initiated CHILD_SA rekeying with
	// Microsoft notify #12345 (ERROR_IPSEC_IKE_INVALID_SITUATION).
	// Setting rekey_time=0 disables server-initiated rekeying; only the client rekeys.
	// See: docs.strongswan.org/docs/latest/interop/windowsClients.html
	childRekeyTime := req.ESPLifetime
	if req.EAPEnabled {
		childRekeyTime = "0"
	}

	// Build connection
	// unique=replace: When a client reconnects with a new IKE_SA, strongSwan immediately
	// terminates the old SA. This prevents dual-VIP scenarios where pool assigns a different
	// VIP to the new SA while the old VIP lease hasn't expired. Critical for mobile clients
	// that frequently disconnect/reconnect (WiFi/cellular handoffs, sleep/wake).
	conn := &SwanctlConnection{
		Name:          req.InterfaceName,
		Version:       req.Version,
		LocalAddrs:    req.LocalAddrs,
		RemoteAddrs:   req.RemoteAddrs,
		LocalPort:     req.LocalPort,
		RemotePort:    req.RemotePort,
		Proposals:     req.IKEProposals,
		Encap:         req.Encap,
		Fragmentation: "yes",
		MobIke:        req.MobIke,
		MobIkeOff:     req.MobIkeOff && !req.MobIke,
		Unique:        "replace",
		RekeyTime:     req.IKELifetime,
		DPDDelay:      req.DPDDelay,
		DPDTimeout:    req.DPDTimeout,
		// send_cert: the gateway sets this to "always" for public-cert (ACME/LE)
		// interfaces because Apple's native IKEv2 client does not always send a
		// certreq and would otherwise never receive the server cert. Empty (the
		// default) preserves strongSwan's "ifasked" behaviour byte-for-byte.
		SendCert: req.SendCert,
		// send_certreq: suppress the server's certreq on public-cert interfaces.
		// Advertising the trusted CAs (which include the private client CA) makes
		// some clients (Android strongSwan) validate the PUBLIC server cert
		// against the wrong anchor and reject it. With no certreq, clients
		// validate against the embedded/system root instead. Self-signed
		// interfaces keep the default (empty) so behaviour is byte-identical.
		SendCertReq: publicCertSendCertReq(req.SendCert),
		Local: &SwanctlAuth{
			Auth:    ipsecServerAuth(req.AuthMethod),
			ID:      req.LocalID,
			Certs:   req.LocalCerts,
			CACerts: req.CACerts,
		},
		Remote: &SwanctlAuth{
			Auth: ipsecClientAuth(req.AuthMethod),
			ID:   req.RemoteID,
			// cacerts on the remote block restricts peer-config selection to
			// clients signed by these CAs. Without it, multiple connections
			// with remote_addrs=%any compete and strongSwan picks the first
			// match alphabetically — leading to the wrong server cert being
			// presented to Windows IKEv2 (error 13801 "IKE-Auth credentials
			// not acceptable"). With it, only clients from our CA match and
			// strongSwan deterministically picks the right connection.
			CACerts: req.RemoteCACerts,
		},
		Children: map[string]*SwanctlChild{
			req.InterfaceName + "-child": {
				Name:         req.InterfaceName + "-child",
				LocalTS:      req.LocalTS,
				RemoteTS:     req.RemoteTS,
				ESPProposals: req.ESPProposals,
				RekeyTime:    childRekeyTime,
				Mode:         req.Mode,
				StartAction:  req.StartAction,
				CloseAction:  req.CloseAction,
				DPDAction:    req.DPDAction,
			},
		},
	}

	// set_mark_in on ALL child SAs to force kernel reroute after xfrm decapsulation.
	// xfrm-decapsulated packets carry a cached route (skb->dst) from decapsulation,
	// causing ip_rcv_finish_core() to skip the FIB lookup entirely. set_mark_in maps
	// to XFRMA_OUTPUT_MARK in the kernel: when the mask is non-zero, skb_dst_drop()
	// is called after decapsulation, forcing a fresh FIB lookup.
	{
		childName := req.InterfaceName + "-child"
		if child, ok := conn.Children[childName]; ok {
			child.SetMarkIn = "0x1/0xffffffff"
		}
	}

	// Add pool if specified
	if req.PoolName != "" {
		conn.Pools = []string{req.PoolName}
	}

	config := &SwanctlConfig{
		Connections: map[string]*SwanctlConnection{
			req.InterfaceName: conn,
		},
	}

	// Add pool configuration (dual-stack: separate IPv4 and IPv6 pools).
	// strongSwan requires one subnet per pool, so for dual-stack VIP assignment
	// we create two pools and reference both from the connection.
	if req.PoolName != "" && req.PoolAddrs != "" {
		addrs, serverAddr := poolWithoutServer(req.PoolAddrs, req.ServerAddress)
		config.Pools = map[string]*SwanctlPool{
			req.PoolName: {
				Name:       req.PoolName,
				Addrs:      addrs,
				ServerAddr: serverAddr,
				DNS:        req.PoolDNS,
				DNSDomains: req.PoolDNSDomains,
			},
		}
		if req.PoolAddrsIPv6 != "" {
			ipv6PoolName := req.PoolName + "-v6"
			// IPv6 pool gets the same DNS domains as IPv4 pool.
			// DNS servers: use the IPv6 address of dnsmasq so DNS works over IPv6 too.
			ipv6DNS := []string{}
			if len(req.PoolDNS) > 0 {
				// Convert IPv4 DNS addresses to the server's global IPv6 address
				// so clients can reach DNS over IPv6 tunnel
				ipv6DNS = append(ipv6DNS, req.PoolDNS...)
			}
			config.Pools[ipv6PoolName] = &SwanctlPool{
				Name:       ipv6PoolName,
				Addrs:      req.PoolAddrsIPv6,
				DNS:        ipv6DNS,
				DNSDomains: req.PoolDNSDomains,
			}
			conn.Pools = append(conn.Pools, ipv6PoolName)
		}
	}

	// Add PSK secret if provided
	if req.PSK != "" && (req.AuthMethod == "psk" || req.AuthMethod == "PSK") {
		config.Secrets = []*SwanctlSecret{
			{
				Type:   "ike",
				ID:     req.LocalID,
				Secret: req.PSK,
			},
		}
	}

	// Post-quantum safe (RFC 8784): one secret block per client PPK, plus
	// ppk_required on the connection (a connection-level option in swanctl;
	// strongSwan discards a connection that carries it in an auth block).
	addClientPPKs(config, conn, req)

	// Add EAP companion connection for Windows IKEv2 clients
	if req.EAPEnabled && len(req.EAPUsers) > 0 {
		addEAPCompanionConnection(config, req, "eap-mschapv2")
	} else if req.AuthMethod == "eap-tls" {
		addEAPCompanionConnection(config, req, "eap-tls")
	}

	// Add per-identity connection blocks for bypass network TS narrowing.
	// Each override creates a separate connection block that matches a specific
	// client identity (remote_id) and uses narrowed local_ts (CIDR complement).
	// strongSwan selects the most specific matching connection block, so clients
	// with bypass networks get narrowed TS while others get the default full tunnel.
	if len(req.ConnectionOverrides) > 0 {
		addBypassTSOverrideConnections(config, req, conn, childRekeyTime)
	}

	return config
}

// ipsecServerAuth is how this side proves itself: EAP is for the client only
// (RFC 7296, 2.16), the server uses its certificate.
func ipsecServerAuth(authMethod string) string {
	if strings.HasPrefix(authMethod, "eap") {
		return "pubkey"
	}
	return authMethod
}

// ipsecClientAuth is how clients prove themselves on the main connection. With
// EAP-TLS they hold a certificate, which they may also present without EAP, as
// all profiles Privycs hands out do. EAP-TLS itself is the companion connection.
func ipsecClientAuth(authMethod string) string {
	if authMethod == "eap-tls" {
		return "pubkey"
	}
	return authMethod
}

// addEAPCompanionConnection adds a companion connection for EAP clients (e.g.
// Windows native IKEv2) alongside the existing pubkey connection. The server
// still authenticates with its certificate; the client uses clientAuth:
// eap-mschapv2 (user name and password) or eap-tls (its certificate).
func addEAPCompanionConnection(config *SwanctlConfig, req *IPSecCommandRequest, clientAuth string) {
	// Find the primary connection to clone settings from
	primaryConn, ok := config.Connections[req.InterfaceName]
	if !ok {
		return
	}

	// Clone the primary connection for EAP
	eapName := req.InterfaceName + "-eap"
	eapConn := &SwanctlConnection{
		Name:          eapName,
		Version:       primaryConn.Version,
		LocalAddrs:    primaryConn.LocalAddrs,
		RemoteAddrs:   primaryConn.RemoteAddrs,
		LocalPort:     primaryConn.LocalPort,
		RemotePort:    primaryConn.RemotePort,
		Proposals:     primaryConn.Proposals,
		Encap:         primaryConn.Encap,
		Fragmentation: "yes",
		MobIke:        primaryConn.MobIke,
		MobIkeOff:     primaryConn.MobIkeOff,
		Unique:        primaryConn.Unique,
		RekeyTime:     primaryConn.RekeyTime,
		DPDDelay:      primaryConn.DPDDelay,
		DPDTimeout:    primaryConn.DPDTimeout,
		Pools:         primaryConn.Pools,
		SendCertReq:   "no",
		// Server still authenticates with pubkey (certificate)
		Local: &SwanctlAuth{
			Auth:    "pubkey",
			ID:      primaryConn.Local.ID,
			Certs:   primaryConn.Local.Certs,
			CACerts: primaryConn.Local.CACerts,
		},
		Remote: &SwanctlAuth{
			Auth:    clientAuth,
			EAPType: "%any",
		},
	}
	if clientAuth == "eap-tls" {
		// Only certificates of this interface's CA, as on the main connection.
		eapConn.Remote.CACerts = req.RemoteCACerts
	}

	// Clone children -- EAP connections are always Windows/mobile clients behind NAT,
	// so disable server-initiated CHILD_SA rekeying (rekey_time = 0) to avoid
	// Microsoft notify #12345 failures.
	eapConn.Children = make(map[string]*SwanctlChild)
	for childName, child := range primaryConn.Children {
		eapChildName := strings.Replace(childName, req.InterfaceName, eapName, 1)
		eapConn.Children[eapChildName] = &SwanctlChild{
			Name:         eapChildName,
			LocalTS:      child.LocalTS,
			RemoteTS:     child.RemoteTS,
			ESPProposals: child.ESPProposals,
			RekeyTime:    "0",
			Mode:         child.Mode,
			StartAction:  child.StartAction,
			CloseAction:  child.CloseAction,
			DPDAction:    child.DPDAction,
			SetMarkIn:    child.SetMarkIn,
		}
	}

	config.Connections[eapName] = eapConn

	if clientAuth != "eap-mschapv2" {
		return
	}
	// Add EAP secrets
	for _, user := range req.EAPUsers {
		config.Secrets = append(config.Secrets, &SwanctlSecret{
			Type:   "eap",
			ID:     user.Username,
			Secret: user.Password,
		})
	}
}

// addBypassTSOverrideConnections creates per-identity connection blocks for clients
// with bypass networks. Each override generates a separate swanctl connection that
// matches a specific client identity and uses narrowed local_ts (CIDR complement of
// bypass networks). This is the server-side mechanism that makes split tunneling work
// across ALL platforms -- the IKEv2 TS negotiation responds with narrowed TS, so the
// client (Windows, iOS, macOS, Android, Linux) only installs routes for non-bypass traffic.
func addBypassTSOverrideConnections(config *SwanctlConfig, req *IPSecCommandRequest, baseConn *SwanctlConnection, childRekeyTime string) {
	for _, override := range req.ConnectionOverrides {
		if override.RemoteID == "" || len(override.LocalTS) == 0 {
			continue
		}

		// Create a sanitized connection name from the identity
		// e.g., "privycs-shield-bypass-user@example.com" -> "privycs-shield-bypass-user-example-com"
		safeName := sanitizeConnName(override.RemoteID)
		connName := req.InterfaceName + "-bypass-" + safeName
		childName := connName + "-child"

		overrideConn := &SwanctlConnection{
			Name:          connName,
			Version:       baseConn.Version,
			LocalAddrs:    baseConn.LocalAddrs,
			RemoteAddrs:   baseConn.RemoteAddrs,
			LocalPort:     baseConn.LocalPort,
			RemotePort:    baseConn.RemotePort,
			Proposals:     baseConn.Proposals,
			Encap:         baseConn.Encap,
			Fragmentation: "yes",
			MobIke:        baseConn.MobIke,
			MobIkeOff:     baseConn.MobIkeOff,
			Unique:        baseConn.Unique,
			RekeyTime:     baseConn.RekeyTime,
			DPDDelay:      baseConn.DPDDelay,
			DPDTimeout:    baseConn.DPDTimeout,
			Pools:         baseConn.Pools,
			// A client matching its bypass block must face the same PPK
			// policy as on the base connection.
			PPKRequired: baseConn.PPKRequired,
			// Server authenticates with same credentials as base connection
			Local: &SwanctlAuth{
				Auth:    baseConn.Local.Auth,
				ID:      baseConn.Local.ID,
				Certs:   baseConn.Local.Certs,
				CACerts: baseConn.Local.CACerts,
			},
			// Client identity must match this specific remote_id
			Remote: &SwanctlAuth{
				Auth: baseConn.Remote.Auth,
				ID:   override.RemoteID,
			},
			Children: map[string]*SwanctlChild{
				childName: {
					Name:         childName,
					LocalTS:      override.LocalTS, // Narrowed: CIDR complement of bypass networks
					RemoteTS:     req.RemoteTS,
					ESPProposals: req.ESPProposals,
					RekeyTime:    childRekeyTime,
					Mode:         req.Mode,
					StartAction:  req.StartAction,
					CloseAction:  req.CloseAction,
					DPDAction:    req.DPDAction,
				},
			},
		}

		// Propagate set_mark_in from base connection's child SA to bypass overrides.
		// All connections on an overlay_clients interface need xfrm reroute support.
		baseChildName := req.InterfaceName + "-child"
		if baseChild, ok := baseConn.Children[baseChildName]; ok && baseChild.SetMarkIn != "" {
			if overrideChild, ok := overrideConn.Children[childName]; ok {
				overrideChild.SetMarkIn = baseChild.SetMarkIn
			}
		}

		config.Connections[connName] = overrideConn
		logger.Info("IPSec: Added bypass TS override connection '%s' for identity '%s' (%d local_ts entries)",
			connName, override.RemoteID, len(override.LocalTS))
	}
}

// sanitizeConnName converts an identity string to a safe swanctl connection name.
// Replaces non-alphanumeric characters with hyphens and collapses multiple hyphens.
func sanitizeConnName(identity string) string {
	var result strings.Builder
	lastWasHyphen := false
	for _, r := range identity {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
			lastWasHyphen = (r == '-')
		} else if !lastWasHyphen {
			result.WriteRune('-')
			lastWasHyphen = true
		}
	}
	s := result.String()
	// Trim trailing hyphen
	if len(s) > 0 && s[len(s)-1] == '-' {
		s = s[:len(s)-1]
	}
	return s
}

// ensureSingleStrongSwanDaemon disables the legacy strongswan-starter
// service. Debian ships both strongswan-starter (the ipsec.conf charon)
// and strongswan (the swanctl charon-systemd). If both run, the
// swanctl-loaded connections land in one charon while the UDP 500/4500
// sockets are held by the other — a split brain where every IKE_SA_INIT
// is answered with NO_PROPOSAL_CHOSEN and no client can connect. The
// agent drives IPSec purely via swanctl, so the starter daemon must
// never run. Best-effort: the unit is often absent or already disabled.
func ensureSingleStrongSwanDaemon() {
	if output, err := execCommand("systemctl", "disable", "--now", "strongswan-starter").CombinedOutput(); err != nil {
		logger.Debug("IPSec: strongswan-starter disable (best-effort): %v - %s", err, string(output))
	} else {
		logger.Info("IPSec: disabled legacy strongswan-starter (swanctl charon is authoritative)")
	}
}

func loadSwanctlConfig() error {
	if err := security.ValidateCommand("sudo"); err != nil {
		return err
	}

	// A second strongSwan daemon would split-brain the vici socket and
	// the UDP listeners — keep only the swanctl charon.
	ensureSingleStrongSwanDaemon()

	cmdArgs := []string{"--load-all"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return err
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	// execCommand auto-prepends sudo for charon VICI socket access
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sudo swanctl --load-all failed: %v - %s", err, string(output))
	}

	logger.Info("IPSec: Configuration loaded: %s", string(output))
	syncIPSecServerAddresses()
	return nil
}

// loadSwanctlSecrets loads swanctl secrets
func loadSwanctlSecrets() error {
	if err := security.ValidateCommand("sudo"); err != nil {
		return err
	}

	cmdArgs := []string{"--load-creds"}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return err
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("swanctl --load-creds failed: %v - %s", err, string(output))
	}

	logger.Info("IPSec: Secrets loaded: %s", string(output))
	return nil
}

// unloadConnection unloads a connection from strongSwan
func unloadConnection(name string) error {
	if err := security.ValidateCommand("sudo"); err != nil {
		return err
	}

	cmdArgs := []string{"--unload-conn", "--ike", name}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		return err
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("swanctl --unload-conn failed: %v - %s", err, string(output))
	}

	return nil
}

// terminateConnection terminates a connection
func terminateConnection(ike string, child string, force bool) error {
	if err := security.ValidateCommand("sudo"); err != nil {
		return err
	}

	cmdArgs := []string{"--terminate"}
	if ike != "" {
		cmdArgs = append(cmdArgs, "--ike", ike)
	}
	if child != "" {
		cmdArgs = append(cmdArgs, "--child", child)
	}
	if force {
		cmdArgs = append(cmdArgs, "--force")
	}

	if err := security.ValidateArguments(cmdArgs); err != nil {
		return err
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// "no matching SAs to terminate found" is harmless: the SA isn't
		// up so the terminate goal is already achieved. Pre-fix this
		// returned a 500 to the gateway and blocked the subsequent delete
		// for any IPSec client that wasn't currently connected (Issue #4).
		// strings.Contains-match is the right shape because swanctl's
		// stderr formatting varies across versions and the substring is
		// stable.
		out := string(output)
		if strings.Contains(out, "no matching SAs to terminate found") {
			return nil
		}
		return fmt.Errorf("swanctl --terminate failed: %v - %s", err, out)
	}

	return nil
}

// terminateChildSA terminates a specific child SA
func terminateChildSA(ike string, child string, force bool) error {
	return terminateConnection(ike, child, force)
}

// initiateConnection initiates an IKE/Child SA using swanctl --initiate
func initiateConnection(ike string, child string) error {
	if err := security.ValidateCommand("sudo"); err != nil {
		return err
	}

	cmdArgs := []string{"--initiate"}
	if ike != "" {
		cmdArgs = append(cmdArgs, "--ike", ike)
	}
	if child != "" {
		cmdArgs = append(cmdArgs, "--child", child)
	}
	cmdArgs = append(cmdArgs, "--timeout", "30")

	if err := security.ValidateArguments(cmdArgs); err != nil {
		return err
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("swanctl", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("swanctl --initiate failed: %v - %s", err, string(output))
	}

	logger.Info("IPSec: Connection initiated successfully: %s", string(output))
	return nil
}

// parseSwanctlSAOutput parses swanctl --list-sas output
func parseSwanctlSAOutput(output string) []map[string]interface{} {
	var results []map[string]interface{}

	lines := strings.Split(output, "\n")
	var currentSA map[string]interface{}
	var currentChild map[string]interface{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Connection name line (not indented)
		if !strings.HasPrefix(line, " ") && strings.Contains(line, ":") {
			if currentSA != nil {
				results = append(results, currentSA)
			}
			parts := strings.SplitN(line, ":", 2)
			currentSA = map[string]interface{}{
				"name":      strings.TrimSpace(parts[0]),
				"state":     strings.TrimSpace(parts[1]),
				"child_sas": []map[string]interface{}{},
			}
			currentChild = nil
		} else if currentSA != nil {
			// Parse key-value pairs
			if strings.Contains(line, ":") {
				parts := strings.SplitN(line, ":", 2)
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])

				// Check if this is a child SA line
				switch {
				case strings.HasPrefix(key, "  ") && !strings.HasPrefix(key, "    "):
					// This is a child SA
					if currentChild != nil {
						currentSA["child_sas"] = append(currentSA["child_sas"].([]map[string]interface{}), currentChild)
					}
					currentChild = map[string]interface{}{
						"name":  strings.TrimSpace(key),
						"state": value,
					}
				case currentChild != nil && strings.HasPrefix(line, "    "):
					// Child SA property
					currentChild[key] = value
				default:
					// IKE SA property
					currentSA[strings.ReplaceAll(key, " ", "_")] = value
				}
			}
		}
	}

	// Add last SA
	if currentSA != nil {
		if currentChild != nil {
			currentSA["child_sas"] = append(currentSA["child_sas"].([]map[string]interface{}), currentChild)
		}
		results = append(results, currentSA)
	}

	return results
}

// parseSwanctlStatsOutput parses swanctl --stats output
func parseSwanctlStatsOutput(output string) map[string]interface{} {
	stats := make(map[string]interface{})

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, ":") {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Convert key to snake_case
		key = strings.ReplaceAll(key, " ", "_")
		key = strings.ToLower(key)

		stats[key] = value
	}

	return stats
}

// parseSwanctlConnsOutput parses swanctl --list-conns output
func parseSwanctlConnsOutput(output string) []map[string]interface{} {
	var results []map[string]interface{}

	lines := strings.Split(output, "\n")
	var currentConn map[string]interface{}

	for _, line := range lines {
		if line == "" {
			continue
		}

		// Connection name line (not indented)
		if !strings.HasPrefix(line, " ") && strings.Contains(line, ":") {
			if currentConn != nil {
				results = append(results, currentConn)
			}
			parts := strings.SplitN(line, ":", 2)
			currentConn = map[string]interface{}{
				"name": strings.TrimSpace(parts[0]),
			}
			if len(parts) > 1 && strings.TrimSpace(parts[1]) != "" {
				currentConn["version"] = strings.TrimSpace(parts[1])
			}
		} else if currentConn != nil && strings.Contains(line, ":") {
			// Parse key-value pairs
			parts := strings.SplitN(strings.TrimSpace(line), ":", 2)
			key := strings.TrimSpace(parts[0])
			value := ""
			if len(parts) > 1 {
				value = strings.TrimSpace(parts[1])
			}
			key = strings.ReplaceAll(key, " ", "_")
			currentConn[key] = value
		}
	}

	// Add last connection
	if currentConn != nil {
		results = append(results, currentConn)
	}

	return results
}

// Argument helper functions
func getStringArg(args map[string]interface{}, key string, defaultVal string) string {
	if val, ok := args[key].(string); ok {
		return val
	}
	return defaultVal
}

func getIntArg(args map[string]interface{}, key string, defaultVal int) int {
	if val, ok := args[key].(float64); ok {
		return int(val)
	}
	if val, ok := args[key].(int); ok {
		return val
	}
	return defaultVal
}

func getBoolArg(args map[string]interface{}, key string, defaultVal bool) bool {
	if val, ok := args[key].(bool); ok {
		return val
	}
	return defaultVal
}

func getStringSliceArg(args map[string]interface{}, key string, defaultVal []string) []string {
	if val, ok := args[key].([]interface{}); ok {
		result := make([]string, 0, len(val))
		for _, v := range val {
			if s, ok := v.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	if val, ok := args[key].([]string); ok {
		return val
	}
	return defaultVal
}
