package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN COMMAND HANDLERS - PHASE 4.1
// ============================================================================
//
// This file implements OpenVPN interface management commands for the Agent.
// These commands are received via WebSocket from the Gateway and execute
// system-level OpenVPN operations.
//
// Architecture Compliance:
// - ALL database operations happen in Gateway ONLY
// - ALL system commands happen in Agent ONLY
// - Communication via WebSocket commands and responses
//
// Supported Commands:
// - openvpn_create_interface: Create new OpenVPN server interface
// - openvpn_update_interface: Update existing interface configuration
// - openvpn_delete_interface: Remove interface and cleanup
// - openvpn_start: Start OpenVPN service instance
// - openvpn_stop: Stop OpenVPN service instance
// - openvpn_restart: Restart OpenVPN service instance
// - openvpn_reload: Reload configuration (SIGHUP)
// - openvpn_status: Get interface status via management interface

const (
	openVPNServerConfigDir = "/etc/openvpn/server"
	openVPNLogDir          = "/var/log/openvpn"
	openVPNRunDir          = "/run/openvpn"
)

// ============================================================================
// TODO-4.1.1: Create OpenVPN Interface
// ============================================================================

// createOpenVPNInterfaceCommand creates a new OpenVPN server interface
func (w *WebSocketAgent) createOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	// DEBUG: Log all received args for troubleshooting server_network issues
	logger.Info("[DEBUG] Creating OpenVPN interface: %s with args:", interfaceName)
	if sn, ok := args["server_network"]; ok {
		logger.Info("[DEBUG] Received server_network = '%v' (type: %T)", sn, sn)
	} else {
		logger.Warning("[DEBUG] No server_network in args!")
	}
	logger.Info("Creating OpenVPN interface: %s", interfaceName)

	// Validate interface name (alphanumeric + underscore/hyphen only)
	if !isValidInterfaceName(interfaceName) {
		return &CommandResult{
			Success: false,
			Error:   "invalid interface name - use alphanumeric characters, underscore, or hyphen only",
		}
	}

	// Validate interface_role and interface_mode
	interfaceRole, _ := args["interface_role"].(string)
	interfaceMode, _ := args["interface_mode"].(string)

	if interfaceRole == "" {
		interfaceRole = "server" // default to server role for backward compatibility
		args["interface_role"] = interfaceRole
	}
	if interfaceMode == "" {
		interfaceMode = "server" // default to server mode for backward compatibility
		args["interface_mode"] = interfaceMode
	}

	// Validate role+mode combination
	if err := validateOpenVPNRoleMode(interfaceRole, interfaceMode, args); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid role/mode combination: %v", err),
		}
	}

	logger.Info("Creating OpenVPN interface with role=%s mode=%s", interfaceRole, interfaceMode)

	// Create server config directory if needed (with sudo)
	cmd := execCommand("mkdir", "-p", openVPNServerConfigDir)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create config directory: %v", err),
		}
	}

	// Create CCD directory for client-specific configs (with sudo)
	ccdDir := filepath.Join(openVPNServerConfigDir, interfaceName, "ccd")
	cmd = execCommand("mkdir", "-p", ccdDir)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create ccd directory: %v", err),
		}
	}

	// Check if we should use existing CA (sent by gateway when reusing CA)
	useExistingCA, _ := args["use_existing_ca"].(bool)

	var pkiPaths *PKIPaths
	if useExistingCA {
		// Use existing PKI files - do NOT regenerate!
		logger.Info("Using existing PKI for interface: %s (use_existing_ca=true)", interfaceName)
		paths := GetPKIPaths(interfaceName)
		pkiPaths = &paths

		// Verify PKI files exist
		if _, err := os.Stat(paths.CACertPath); os.IsNotExist(err) {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("existing CA not found at %s - cannot use existing CA", paths.CACertPath),
			}
		}
	} else {
		// Generate PKI (CA, server cert, DH params, TLS-Auth key, CRL)
		logger.Info("Generating new PKI for interface: %s", interfaceName)
		var err error
		pkiPaths, err = GeneratePKI(interfaceName)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to generate PKI: %v", err),
			}
		}
	}

	// Add PKI paths to args for config generation
	args["ca_path"] = pkiPaths.CACertPath
	args["server_cert_path"] = pkiPaths.ServerCertPath
	args["server_key_path"] = pkiPaths.ServerKeyPath
	args["dh_params_path"] = pkiPaths.DHParamsPath
	args["tls_auth_key_path"] = pkiPaths.TLSAuthKeyPath
	args["crl_path"] = pkiPaths.CRLPath

	// TLS-Crypt-v2: the server key is generated separately by the gateway and
	// sent here so it can be written to disk and referenced by the server
	// config. Mutual exclusivity with tls-auth/tls-crypt is enforced in
	// parsePKIConfig via the tls_mode value.
	if tlsMode, _ := args["tls_mode"].(string); tlsMode == "tls-crypt-v2" {
		if serverKey, _ := args["tls_crypt_v2_server_key"].(string); serverKey != "" {
			if err := writeFileWithSudo(pkiPaths.TLSCryptV2ServerKeyPath, []byte(serverKey), 0600); err != nil {
				return &CommandResult{
					Success: false,
					Error:   fmt.Sprintf("failed to write TLS-Crypt-v2 server key: %v", err),
				}
			}
			args["tls_crypt_v2_server_key_path"] = pkiPaths.TLSCryptV2ServerKeyPath
		}
	}

	// Generate server configuration file
	configPath := filepath.Join(openVPNServerConfigDir, fmt.Sprintf("%s.conf", interfaceName))
	if err := generateOpenVPNServerConfig(configPath, args); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate config: %v", err),
		}
	}

	// Set secure permissions (root only) with sudo
	cmd = execCommand("chmod", "0600", configPath)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to set config permissions: %v", err)
	}

	// Generate NAT scripts if role is 'server'
	if interfaceRole == "server" {
		serverNetwork, _ := args["server_network"].(string)
		if serverNetwork == "" {
			logger.Error("Cannot generate NAT scripts: server_network is required but not provided")
		} else if err := generateNATScripts(interfaceName, serverNetwork); err != nil {
			logger.Warning("Failed to generate NAT scripts: %v", err)
		}
	}

	logger.Info("OpenVPN interface created: %s", interfaceName)

	// Read PKI files to return to gateway for DB storage
	result := map[string]interface{}{
		"interface_name": interfaceName,
		"config_path":    configPath,
		"ccd_dir":        ccdDir,
	}

	// Read CA cert
	if caCert, err := readFileWithSudo(pkiPaths.CACertPath); err == nil {
		result["ca_cert"] = string(caCert)
		logger.Info("CA cert read successfully for interface: %s", interfaceName)
	} else {
		logger.Warning("Failed to read CA cert: %v", err)
	}

	// Read CA key - CRITICAL for client certificate signing!
	if caKey, err := readFileWithSudo(pkiPaths.CAKeyPath); err == nil {
		result["ca_key"] = string(caKey)
		logger.Info("CA key read successfully for interface: %s", interfaceName)
	} else {
		logger.Warning("Failed to read CA key: %v", err)
	}

	// Read TLS Auth key - critical for client configs!
	if tlsAuthKey, err := readFileWithSudo(pkiPaths.TLSAuthKeyPath); err == nil {
		result["tls_auth_key"] = string(tlsAuthKey)
		logger.Info("TLS Auth key read successfully for interface: %s", interfaceName)
	} else {
		logger.Warning("Failed to read TLS Auth key: %v", err)
	}

	// Read DH params
	if dhParams, err := readFileWithSudo(pkiPaths.DHParamsPath); err == nil {
		result["dh_params"] = string(dhParams)
	} else {
		logger.Warning("Failed to read DH params: %v", err)
	}

	// Read server cert
	if serverCert, err := readFileWithSudo(pkiPaths.ServerCertPath); err == nil {
		result["server_cert"] = string(serverCert)
	} else {
		logger.Warning("Failed to read server cert: %v", err)
	}

	// Read server key (for gateway encryption/storage)
	if serverKey, err := readFileWithSudo(pkiPaths.ServerKeyPath); err == nil {
		result["server_key"] = string(serverKey)
	} else {
		logger.Warning("Failed to read server key: %v", err)
	}

	return &CommandResult{
		Success: true,
		Result:  result,
	}
}

// ============================================================================
// TODO-4.1.2: Update OpenVPN Interface
// ============================================================================

// updateOpenVPNInterfaceCommand updates an existing OpenVPN interface
func (w *WebSocketAgent) updateOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Updating OpenVPN interface: %s", interfaceName)

	// Preserve PKI paths from existing config -- the gateway doesn't send these
	// because they are local agent filesystem paths, not stored in the gateway DB.
	configPath := filepath.Join(openVPNServerConfigDir, fmt.Sprintf("%s.conf", interfaceName))
	preservePKIFromExistingConfig(configPath, args)

	// TLS-Crypt-v2: if the gateway sent a server key (mode active and key
	// present, e.g. switching INTO tls-crypt-v2), (re)write it to disk and set
	// the path so the regenerated config references it. parsePKIConfig enforces
	// mutual exclusivity via tls_mode.
	if tlsMode, _ := args["tls_mode"].(string); tlsMode == "tls-crypt-v2" {
		if serverKey, _ := args["tls_crypt_v2_server_key"].(string); serverKey != "" {
			paths := GetPKIPaths(interfaceName)
			if err := writeFileWithSudo(paths.TLSCryptV2ServerKeyPath, []byte(serverKey), 0600); err != nil {
				return &CommandResult{
					Success: false,
					Error:   fmt.Sprintf("failed to write TLS-Crypt-v2 server key: %v", err),
				}
			}
			args["tls_crypt_v2_server_key_path"] = paths.TLSCryptV2ServerKeyPath
		}
	}

	// Check if interface is running
	wasRunning := isOpenVPNServiceRunning(interfaceName)

	// Stop interface if running
	if wasRunning {
		if err := stopOpenVPNService(interfaceName); err != nil {
			logger.Warning("Failed to stop interface before update: %v", err)
		}
	}

	// Update configuration file
	if err := generateOpenVPNServerConfig(configPath, args); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to update config: %v", err),
		}
	}

	// The scripts carry the server's network; they stayed on the former one.
	if role, _ := args["interface_role"].(string); role == "server" {
		if network, _ := args["server_network"].(string); network != "" {
			if err := generateNATScripts(interfaceName, network); err != nil {
				logger.Warning("Failed to update NAT scripts: %v", err)
			}
		}
	}

	// Restart if was running
	if wasRunning {
		if err := startOpenVPNService(interfaceName); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("config updated but failed to restart: %v", err),
			}
		}
	}

	logger.Info("OpenVPN interface updated: %s", interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"config_path":    configPath,
			"restarted":      wasRunning,
		},
	}
}

// ============================================================================
// TODO-4.1.3: Delete OpenVPN Interface
// ============================================================================

// deleteOpenVPNInterfaceCommand deletes an OpenVPN interface
func (w *WebSocketAgent) deleteOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Deleting OpenVPN interface: %s", interfaceName)

	// Stop service if running
	if isOpenVPNServiceRunning(interfaceName) {
		if err := stopOpenVPNService(interfaceName); err != nil {
			logger.Warning("Failed to stop service: %v", err)
		}
	}

	// Disable systemd service
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := execCommand("systemctl", "disable", serviceName)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to disable service: %v", err)
	}

	// Remove config file (with sudo)
	configPath := filepath.Join(openVPNServerConfigDir, fmt.Sprintf("%s.conf", interfaceName))
	cmd = execCommand("rm", "-f", configPath)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to remove config: %v", err)
	}

	// Remove CCD directory (with sudo)
	ccdDir := filepath.Join(openVPNServerConfigDir, interfaceName)
	cmd = execCommand("rm", "-rf", ccdDir)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to remove ccd directory: %v", err)
	}

	removeNATRules(interfaceName)

	logger.Info("OpenVPN interface deleted: %s", interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
		},
	}
}

// ============================================================================
// TODO-4.1.4: Start OpenVPN Interface
// ============================================================================

// startOpenVPNInterfaceCommand starts an OpenVPN interface
func (w *WebSocketAgent) startOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Starting OpenVPN interface: %s", interfaceName)

	if err := startOpenVPNService(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start: %v", err),
		}
	}

	// Give the tun device time to appear so ensureVPNSubnetRoutesInTable100
	// can detect it. Without this delay, the function runs before systemd
	// has finished bringing up the interface and the new subnet is missed.
	time.Sleep(2 * time.Second)

	// Pin the client-subnet route to the tun device that actually carries this
	// server's IP. `dev tun` hands out tun0/tun1/... in start order, so starting
	// (or restarting) one OpenVPN interface can leave another one's subnet route
	// pointing at a swapped tunN -- every reply then lands in the wrong tun and
	// IPv4 dies for that interface's clients. Cheap, idempotent, only rewrites on
	// genuine drift. See openvpn_server_subnet_route.go.
	w.ensureAllOpenVPNServerSubnetRoutes()

	// Install pool-wide ip6tables MASQUERADE for the OpenVPN IPv6 pool
	// the moment the interface is up. Without this, freshly-deployed
	// twins had v6 forwarded but un-NAT'd -- ULA source addresses
	// reached the wider internet and no replies came back, exactly the
	// "tunnel up, whatismyip shows home IPv6" symptom observed on the
	// new ovnShield2 twin. Reads the v6 pool from the generated server
	// config (server-ipv6 or ifconfig-ipv6 directive). No-op when the
	// interface has no v6 pool configured.
	configPath := filepath.Join("/etc/openvpn/server", interfaceName+".conf")
	if info := parseOpenVPNConfigNetworks(configPath); info.ServerNetworkIPv6 != "" {
		// info.ServerNetworkIPv6 is "<gw>/<prefix>" form; ip6tables -s
		// accepts that too, but the network form is semantically the
		// right shape for a pool source-match. Strip the host bits.
		poolV6 := info.ServerNetworkIPv6
		if _, ipNet, perr := net.ParseCIDR(poolV6); perr == nil {
			poolV6 = ipNet.String()
		}
		if merr := w.ensureVPNPoolMasqueradeIPv6(poolV6); merr != nil {
			logger.Warning("OpenVPN: pool-wide v6 MASQUERADE for %s failed: %v (continuing)", poolV6, merr)
		}
	}

	// Table 100 routing fix: add the new tun interface's subnet to the
	// DNS-response routing table so replies from dnsmasq at the server's
	// local IP don't escape via the default route. Without this call,
	// OpenVPN clients see DNS/ICMP replies to their VIPs vanish (see
	// `ensureVPNSubnetRoutesInTable100` for the full explanation). This
	// used to fire only during DNS/domain/network-sync events, which
	// missed the OpenVPN-server-restart path entirely.
	w.ensureVPNSubnetRoutesInTable100()

	// Get PID
	pid := getOpenVPNServicePID(interfaceName)

	logger.Info("OpenVPN interface started: %s (PID: %d)", interfaceName, pid)

	// Send activity event
	w.sendOpenVPNActivityEvent("openvpn_started", interfaceName, map[string]interface{}{
		"pid":            pid,
		"protocol":       "openvpn",
		"interface_type": "openvpn",
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"status":         "active",
			"pid":            pid,
		},
	}
}

// ============================================================================
// TODO-4.1.5: Stop OpenVPN Interface
// ============================================================================

// stopOpenVPNInterfaceCommand stops an OpenVPN interface
func (w *WebSocketAgent) stopOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Stopping OpenVPN interface: %s", interfaceName)

	if err := stopOpenVPNService(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to stop: %v", err),
		}
	}

	logger.Info("OpenVPN interface stopped: %s", interfaceName)

	// Send activity event
	w.sendOpenVPNActivityEvent("openvpn_stopped", interfaceName, map[string]interface{}{
		"protocol":       "openvpn",
		"interface_type": "openvpn",
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"status":         "inactive",
		},
	}
}

// ============================================================================
// TODO-4.1.6: Restart OpenVPN Interface
// ============================================================================

// restartOpenVPNInterfaceCommand restarts an OpenVPN interface
func (w *WebSocketAgent) restartOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Restarting OpenVPN interface: %s", interfaceName)

	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := execCommand("systemctl", "restart", serviceName)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to restart: %v", err),
		}
	}

	// Wait for service to start
	time.Sleep(2 * time.Second)

	// Table 100 routing fix: re-ensure the tun interface's subnet is in the
	// DNS-response routing table. A restart can recreate tun<N> with a new
	// ifindex, and without this call the old stale route pointing at the
	// now-gone interface would leave DNS/ICMP replies escaping via eth0
	// (see ensureVPNSubnetRoutesInTable100 for context).
	w.ensureVPNSubnetRoutesInTable100()

	// Same hazard for the MAIN table: a restart can not only give this interface
	// a new tunN, it can swap the numbering with another OpenVPN interface. The
	// client-subnet route then points at the wrong tun device and every reply is
	// delivered to the wrong interface -- IPv4 dead, IPv6 unaffected. Re-pin all
	// server-subnet routes to the device that actually holds each server IP.
	w.ensureAllOpenVPNServerSubnetRoutes()

	// Get new PID
	pid := getOpenVPNServicePID(interfaceName)

	logger.Info("OpenVPN interface restarted: %s (PID: %d)", interfaceName, pid)

	// Send activity event
	w.sendOpenVPNActivityEvent("openvpn_restarted", interfaceName, map[string]interface{}{
		"pid":            pid,
		"protocol":       "openvpn",
		"interface_type": "openvpn",
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"status":         "active",
			"pid":            pid,
		},
	}
}

// ============================================================================
// TODO-4.1.7: Reload OpenVPN Interface
// ============================================================================

// reloadOpenVPNInterfaceCommand reloads OpenVPN configuration (SIGHUP)
func (w *WebSocketAgent) reloadOpenVPNInterfaceCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Reloading OpenVPN interface: %s", interfaceName)

	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := execCommand("systemctl", "reload", serviceName)
	if err := cmd.Run(); err != nil {
		// If reload not supported, try kill -SIGHUP
		pid := getOpenVPNServicePID(interfaceName)
		if pid > 0 {
			killCmd := execCommand("kill", "-SIGHUP", strconv.Itoa(pid))
			if err := killCmd.Run(); err != nil {
				return &CommandResult{
					Success: false,
					Error:   fmt.Sprintf("failed to reload: %v", err),
				}
			}
		} else {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to reload: %v", err),
			}
		}
	}

	logger.Info("OpenVPN interface reloaded: %s", interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
		},
	}
}

// ============================================================================
// TODO-4.1.8: Get OpenVPN Status
// ============================================================================

// getOpenVPNStatusCommand gets OpenVPN interface status
func (w *WebSocketAgent) getOpenVPNStatusCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Debug("Getting OpenVPN status: %s", interfaceName)

	isRunning := isOpenVPNServiceRunning(interfaceName)
	isEnabled := isOpenVPNServiceEnabled(interfaceName)
	pid := getOpenVPNServicePID(interfaceName)

	status := "inactive"
	if isRunning {
		status = "active"
	}

	// TODO Phase 4.5: Connect to management interface and get detailed status
	// For now, return basic systemd status

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":  interfaceName,
			"status":          status,
			"pid":             pid,
			"running":         isRunning,
			"autostart":       isEnabled,
			"systemd_enabled": isEnabled,
		},
	}
}

// ============================================================================
// TODO-4.1.9: Set OpenVPN Autostart
// ============================================================================

// setOpenVPNAutostartCommand enables or disables autostart for OpenVPN interface
func (w *WebSocketAgent) setOpenVPNAutostartCommand(args map[string]interface{}) *CommandResult {
	logger.Info("[AUTOSTART] Command received with args: %+v", args)

	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		logger.Error("[AUTOSTART] Missing interface_name in args")
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	autostart, ok := args["autostart"].(bool)
	if !ok {
		logger.Error("[AUTOSTART] Invalid or missing autostart boolean in args")
		return &CommandResult{
			Success: false,
			Error:   "autostart (boolean) is required",
		}
	}

	logger.Info("[AUTOSTART] Setting OpenVPN autostart for %s: %v", interfaceName, autostart)

	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	logger.Info("[AUTOSTART] Service name: %s", serviceName)

	var cmd *exec.Cmd
	if autostart {
		// Enable autostart
		cmd = execCommand("systemctl", "enable", serviceName)
		logger.Info("[AUTOSTART] Executing: sudo systemctl enable %s", serviceName)
	} else {
		// Disable autostart
		cmd = execCommand("systemctl", "disable", serviceName)
		logger.Info("[AUTOSTART] Executing: sudo systemctl disable %s", serviceName)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("[AUTOSTART] systemctl command failed: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to set autostart: %v (output: %s)", err, string(output)),
		}
	}
	logger.Info("[AUTOSTART] systemctl command succeeded, output: %s", string(output))

	// Verify the change
	isEnabled := isOpenVPNServiceEnabled(interfaceName)
	logger.Info("[AUTOSTART] Verification: isEnabled=%v, expected=%v", isEnabled, autostart)

	if isEnabled != autostart {
		logger.Error("[AUTOSTART] Verification failed! isEnabled=%v but expected=%v", isEnabled, autostart)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("autostart setting verification failed: isEnabled=%v but expected=%v", isEnabled, autostart),
		}
	}

	logger.Info("[AUTOSTART] Successfully updated autostart for %s to %v", interfaceName, autostart)

	// Send activity event
	w.sendOpenVPNActivityEvent("openvpn_autostart_changed", interfaceName, map[string]interface{}{
		"autostart":       autostart,
		"systemd_enabled": isEnabled,
		"protocol":        "openvpn",
		"interface_type":  "openvpn",
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":  interfaceName,
			"autostart":       autostart,
			"systemd_enabled": isEnabled,
		},
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// isValidInterfaceName validates interface name format
func isValidInterfaceName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// isOpenVPNServiceRunning checks if OpenVPN service is active
func isOpenVPNServiceRunning(interfaceName string) bool {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := execCommand("systemctl", "is-active", serviceName)
	output, _ := cmd.Output()
	return strings.TrimSpace(string(output)) == "active"
}

// isOpenVPNServiceEnabled checks if OpenVPN service is enabled (autostart)
func isOpenVPNServiceEnabled(interfaceName string) bool {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := execCommand("systemctl", "is-enabled", serviceName)
	output, _ := cmd.Output()
	return strings.TrimSpace(string(output)) == "enabled"
}

// startOpenVPNService starts OpenVPN service
func startOpenVPNService(interfaceName string) error {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	logSize := openVPNLogSize()
	cmd := execCommand("systemctl", "start", serviceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("systemctl start failed: %v", err)
	}

	// Wait for service to initialize
	time.Sleep(1 * time.Second)

	// Verify it started
	if !isOpenVPNServiceRunning(interfaceName) {
		if reason := openVPNStartFailure(logSize); reason != "" {
			return fmt.Errorf("service failed to start: %s", reason)
		}
		return fmt.Errorf("service failed to start")
	}

	return nil
}

// stopOpenVPNService stops OpenVPN service
func stopOpenVPNService(interfaceName string) error {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := execCommand("systemctl", "stop", serviceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("systemctl stop failed: %v", err)
	}

	// Wait for clean shutdown
	time.Sleep(1 * time.Second)

	return nil
}

// getOpenVPNServicePID gets the PID of OpenVPN service
func getOpenVPNServicePID(interfaceName string) int {
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := execCommand("systemctl", "show", "--property=MainPID", serviceName)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// Parse "MainPID=12345"
	parts := strings.Split(strings.TrimSpace(string(output)), "=")
	if len(parts) != 2 {
		return 0
	}

	pid, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0
	}

	return pid
}

// generateOpenVPNServerConfig generates OpenVPN server configuration file
func generateOpenVPNServerConfig(configPath string, args map[string]interface{}) error {
	// Parse args into ServerConfigData struct
	configData := ParseServerConfigFromArgs(args)

	// Set default paths if not provided
	if configData.LogFile == "" {
		configData.LogFile = "/var/log/openvpn/openvpn.log"
	}
	if configData.StatusFile == "" {
		// Per-interface status file. Using the shared /var/log/openvpn/status.log
		// causes all running OpenVPN server instances to clobber each other's
		// state every 10 s (status-interval) because they all open the same
		// file -- status sync to the gateway then reports "0 clients" at random
		// whenever another server's update writes last, which surfaces as
		// connected clients flapping to "disconnected" in the Privycs UI.
		// The per-interface filename matches the glob "/var/log/openvpn/status-*.log"
		// that OpenVPNLogMonitor (cmd/agent/openvpn_log_monitor.go) already scans.
		configData.StatusFile = "/var/log/openvpn/status-" + configData.InterfaceName + ".log"
	}
	if configData.CCDDir == "" {
		configData.CCDDir = filepath.Join(openVPNServerConfigDir, configData.InterfaceName, "ccd")
	}

	// Generate config from template
	config, err := GenerateServerConfig(configData)
	if err != nil {
		return fmt.Errorf("failed to generate config: %v", err)
	}

	// Write config file with sudo (no shell interpolation of configPath)
	cmd := execCommand("tee", configPath)
	cmd.Stdin = strings.NewReader(config)
	cmd.Stdout = nil // Discard tee stdout echo
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}
	return nil
}

// preservePKIFromExistingConfig ensures PKI paths are present in args for
// config regeneration. First tries to extract them from the existing config
// file, then falls back to conventional PKI directory paths.
// These are local agent filesystem paths that the gateway doesn't know about,
// so they must be preserved when the gateway sends an update command.
// Note: uses readFileWithSudo because config files are root-owned (600 perms).
func preservePKIFromExistingConfig(configPath string, args map[string]interface{}) {
	interfaceName, _ := args["interface_name"].(string)

	// Map of OpenVPN directive -> args key
	directives := map[string]string{
		"ca":           "ca_path",
		"cert":         "server_cert_path",
		"key":          "server_key_path",
		"dh":           "dh_params_path",
		"tls-auth":     "tls_auth_key_path",
		"tls-crypt":    "tls_crypt_key_path",
		"tls-crypt-v2": "tls_crypt_v2_server_key_path",
	}

	// Try to extract from existing config file (needs sudo - root-owned)
	data, err := readFileWithSudo(configPath)
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			for directive, argsKey := range directives {
				if strings.HasPrefix(line, directive+" ") {
					parts := strings.Fields(line)
					if len(parts) >= 2 {
						if _, exists := args[argsKey]; !exists {
							args[argsKey] = parts[1]
							logger.Info("Preserved PKI path from existing config: %s = %s", argsKey, parts[1])
						}
					}
				}
			}
			// CRL verify path. Stored under crl_path, the key the config
			// generator reads: it used to be crl_verify_path, which nothing
			// read, so every regeneration dropped crl-verify.
			if strings.HasPrefix(line, "crl-verify ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					if _, exists := args["crl_path"]; !exists {
						args["crl_path"] = parts[1]
					}
				}
			}
		}
	} else {
		logger.Warning("Cannot read existing config for PKI preservation: %v", err)
	}

	// Fall back to conventional PKI directory paths if still missing
	if interfaceName != "" {
		pkiDir := filepath.Join("/etc/openvpn/pki", interfaceName)
		fallbacks := map[string]string{
			"ca_path":           filepath.Join(pkiDir, "ca.crt"),
			"server_cert_path":  filepath.Join(pkiDir, "server.crt"),
			"server_key_path":   filepath.Join(pkiDir, "server.key"),
			"dh_params_path":    filepath.Join(pkiDir, "dh.pem"),
			"tls_auth_key_path": filepath.Join(pkiDir, "ta.key"),
		}

		for argsKey, fallbackPath := range fallbacks {
			if _, exists := args[argsKey]; !exists {
				// Use sudo to check existence (PKI dir is root-owned 700)
				if fileExistsWithSudo(fallbackPath) {
					args[argsKey] = fallbackPath
					logger.Info("Using conventional PKI path: %s = %s", argsKey, fallbackPath)
				}
			}
		}

		// CRL path: a server whose PKI has a usable CRL starts checking it
		// (servers created before crl-verify existed get it on their next
		// regeneration). Only a CRL signed by the server's CA and valid for
		// at least another day: with crl-verify, an expired or foreign CRL
		// makes OpenVPN reject every client.
		if _, exists := args["crl_path"]; !exists {
			crlPath := filepath.Join(pkiDir, "crl.pem")
			if fileExistsWithSudo(crlPath) {
				if err := openvpnCRLUsable(interfaceName, crlPath, time.Now().Add(24*time.Hour)); err == nil {
					args["crl_path"] = crlPath
				} else {
					logger.Warning("OpenVPN %s: not enabling crl-verify, its CRL is not usable: %v", interfaceName, err)
				}
			}
		}
	}
}

// fileExistsWithSudo checks if a file exists using sudo (for root-owned dirs).
func fileExistsWithSudo(path string) bool {
	cmd := execCommand("test", "-f", path)
	return cmd.Run() == nil
}

// ============================================================================
// ACTIVITY EVENT LOGGING
// ============================================================================

// sendOpenVPNActivityEvent sends an activity event to the gateway for logging
func (w *WebSocketAgent) sendOpenVPNActivityEvent(eventType, interfaceName string, metadata map[string]interface{}) {
	w.mutex.RLock()
	connected := w.conn != nil
	w.mutex.RUnlock()
	if !connected {
		logger.Warning("Cannot send activity event: no WebSocket connection")
		return
	}

	eventData := map[string]interface{}{
		"event_id":        uuid.New().String(),
		"event_type":      eventType,
		"event_category":  "vpn",
		"event_timestamp": time.Now().UTC().Format(time.RFC3339),
		"actor_type":      "agent",
		"actor_id":        w.config.AgentID,
		"target_type":     "interface",
		"target_id":       interfaceName,
		"target_name":     interfaceName,
		"severity":        "info",
		"success":         true,
	}

	// Add metadata if provided
	if metadata != nil {
		eventData["metadata"] = metadata
	}

	msg := GatewayMessage{
		Type:      "system_activity_event",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      eventData,
	}

	// Through the queue: a second writer on the connection ends the agent with
	// "concurrent write to websocket connection".
	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send OpenVPN activity event: %v", err)
	} else {
		logger.Debug("Sent OpenVPN activity event: %s for %s", eventType, interfaceName)
	}
}

// ============================================================================
// NAT SCRIPT GENERATION
// ============================================================================

// getNetworkFromCIDR extracts network address from gateway CIDR
// Example: "10.100.120.254/24" -> "10.100.120.0/24"
// Returns empty string on error - caller MUST handle this
func getNetworkFromCIDR(cidr string) (string, error) {
	if cidr == "" {
		return "", fmt.Errorf("server_network is empty - MUST be provided")
	}
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", fmt.Errorf("invalid CIDR %s: %v", cidr, err)
	}
	ones, _ := ipNet.Mask.Size()
	return fmt.Sprintf("%s/%d", ipNet.IP.String(), ones), nil
}

// generateNATScripts creates NAT up/down scripts for server role
func generateNATScripts(interfaceName string, serverNetwork string) error {
	scriptsDir := openVPNScriptsDir

	// Get the actual network CIDR from the gateway IP/CIDR
	networkCIDR, err := getNetworkFromCIDR(serverNetwork)
	if err != nil {
		return fmt.Errorf("cannot generate NAT scripts: %v", err)
	}
	logger.Info("Generating NAT scripts for interface %s with network %s", interfaceName, networkCIDR)
	if old := natNetworkOfScript(interfaceName); old != "" && old != networkCIDR {
		if err := trimRules("iptables", "nat", isNATRuleOf(old), 0); err != nil {
			logger.Warning("NAT rule of the former network %s not removed: %v", old, err)
		}
	}

	// Create scripts directory with sudo
	cmd := execCommand("mkdir", "-p", scriptsDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create scripts directory: %v", err)
	}

	// Detect default interface for NAT (using ip route as args, parsing in Go)
	defaultIface := "eth0" // fallback
	cmd = execCommand("ip", "route", "show", "default")
	if output, err := cmd.Output(); err == nil {
		// Parse "default via X.X.X.X dev ethN ..." — extract field after "dev"
		fields := strings.Fields(strings.TrimSpace(string(output)))
		for i, f := range fields {
			if f == "dev" && i+1 < len(fields) {
				defaultIface = fields[i+1]
				break
			}
		}
	}

	// NAT UP script - uses dynamic network CIDR, dual-stack IPv4 + IPv6
	natUpScript := fmt.Sprintf(`#!/bin/bash
# OpenVPN NAT UP script for %s
# Generated by Privycs Agent
# Network: %s

# Enable IP forwarding (IPv4 + IPv6)
echo 1 > /proc/sys/net/ipv4/ip_forward
echo 1 > /proc/sys/net/ipv6/conf/all/forwarding

# Add NAT rule for Internet access (IPv4)
iptables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE

# Allow forwarding for tun interface (IPv4 + IPv6)
iptables -A FORWARD -i tun+ -o %s -j ACCEPT
iptables -A FORWARD -i %s -o tun+ -m state --state RELATED,ESTABLISHED -j ACCEPT
ip6tables -A FORWARD -i tun+ -o %s -j ACCEPT
ip6tables -A FORWARD -i %s -o tun+ -m state --state RELATED,ESTABLISHED -j ACCEPT

exit 0
`, interfaceName, networkCIDR, networkCIDR, defaultIface, defaultIface, defaultIface, defaultIface, defaultIface)

	// NAT DOWN script - uses dynamic network CIDR, dual-stack cleanup
	natDownScript := fmt.Sprintf(`#!/bin/bash
# OpenVPN NAT DOWN script for %s
# Generated by Privycs Agent
# Network: %s

# Remove NAT rule (IPv4)
iptables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE 2>/dev/null || true

# Remove forwarding rules (IPv4 + IPv6)
iptables -D FORWARD -i tun+ -o %s -j ACCEPT 2>/dev/null || true
iptables -D FORWARD -i %s -o tun+ -m state --state RELATED,ESTABLISHED -j ACCEPT 2>/dev/null || true
ip6tables -D FORWARD -i tun+ -o %s -j ACCEPT 2>/dev/null || true
ip6tables -D FORWARD -i %s -o tun+ -m state --state RELATED,ESTABLISHED -j ACCEPT 2>/dev/null || true

exit 0
`, interfaceName, networkCIDR, networkCIDR, defaultIface, defaultIface, defaultIface, defaultIface, defaultIface)

	// Write NAT UP script (interface-specific filename, no shell interpolation)
	natUpPath := filepath.Join(scriptsDir, fmt.Sprintf("%s-nat-up.sh", interfaceName))
	cmd = execCommand("tee", natUpPath)
	cmd.Stdin = strings.NewReader(onlyOnceScript(natUpScript))
	cmd.Stdout = nil
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to write nat-up script: %v", err)
	}

	// Write NAT DOWN script (interface-specific filename, no shell interpolation)
	natDownPath := filepath.Join(scriptsDir, fmt.Sprintf("%s-nat-down.sh", interfaceName))
	cmd = execCommand("tee", natDownPath)
	cmd.Stdin = strings.NewReader(natDownScript)
	cmd.Stdout = nil
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to write nat-down script: %v", err)
	}

	// Make scripts executable
	cmd = execCommand("chmod", "0755", natUpPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set nat-up permissions: %v", err)
	}

	cmd = execCommand("chmod", "0755", natDownPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set nat-down permissions: %v", err)
	}

	// Set ownership to root:root
	cmd = execCommand("chown", "root:root", natUpPath, natDownPath)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to set script ownership: %v", err)
	}

	logger.Info("NAT scripts generated for %s", interfaceName)
	return nil
}

// ============================================================================
// ROLE+MODE VALIDATION
// ============================================================================

// validateOpenVPNRoleMode validates interface_role and interface_mode combinations
func validateOpenVPNRoleMode(role, mode string, args map[string]interface{}) error {
	// Validate role
	validRoles := map[string]bool{
		"server":            true,
		"routing":           true,
		"overlay":           true,
		"overlay_providers": true,
		"overlay_clients":   true,
	}
	if !validRoles[role] {
		return fmt.Errorf("invalid interface_role '%s' - must be one of: server, routing, overlay, overlay_providers, overlay_clients", role)
	}

	// Validate mode
	validModes := map[string]bool{
		"server": true,
		"client": true,
		"hybrid": true,
	}
	if !validModes[mode] {
		return fmt.Errorf("invalid interface_mode '%s' - must be one of: server, client, hybrid", mode)
	}

	// Validate mode-specific requirements
	port, hasPort := args["port"].(float64)
	listenPort, hasListenPort := args["listen_port"].(float64)
	if hasListenPort {
		port = listenPort
		hasPort = true
	}

	// Mode validation
	if mode == "server" || mode == "hybrid" {
		if !hasPort || int(port) == 0 {
			return fmt.Errorf("interface_mode '%s' requires listen_port", mode)
		}
	}

	// Client mode should not have listen port
	if mode == "client" {
		if hasPort && int(port) > 0 {
			return fmt.Errorf("interface_mode 'client' should not have listen_port set")
		}
	}

	// Validate role+mode combinations
	// All 9 combinations are valid, but log warnings for unusual cases
	switch {
	case role == "server" && mode == "client":
		logger.Info("Creating server+client interface (cascaded VPN client)")
	case role == "routing" && mode == "client":
		logger.Info("Creating routing+client interface (site spoke)")
	case role == "overlay" && mode == "server":
		logger.Info("Creating overlay+server interface (chain entry)")
	case role == "overlay" && mode == "client":
		logger.Info("Creating overlay+client interface (chain exit)")
	case mode == "hybrid":
		logger.Info("Creating hybrid mode interface (accepts connections AND connects to endpoints)")
	}

	return nil
}

// ============================================================================
// PKI DATA IMPORT - Read existing PKI files from filesystem
// ============================================================================

// getOpenVPNPKIDataCommand reads existing PKI data from filesystem for import
// This allows importing interfaces that were created before database sync was working
func (w *WebSocketAgent) getOpenVPNPKIDataCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	logger.Info("Reading PKI data for interface: %s", interfaceName)

	// PKI directory path
	pkiDir := filepath.Join("/etc/openvpn/pki", interfaceName)

	// Check if PKI directory exists
	if _, err := os.Stat(pkiDir); os.IsNotExist(err) {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("PKI directory not found: %s", pkiDir),
		}
	}

	result := make(map[string]interface{})
	result["interface_name"] = interfaceName

	// Read CA certificate
	caCertPath := filepath.Join(pkiDir, "ca.crt")
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	if caCert, err := os.ReadFile(caCertPath); err == nil {
		result["ca_cert"] = string(caCert)
		logger.Info("Read CA certificate from %s", caCertPath)
	} else {
		logger.Warning("Failed to read CA certificate: %v", err)
	}

	// Read CA key (requires sudo)
	caKeyPath := filepath.Join(pkiDir, "ca.key")
	if caKey, err := readFileWithSudo(caKeyPath); err == nil {
		result["ca_key"] = caKey
		logger.Info("Read CA key from %s", caKeyPath)
	} else {
		logger.Warning("Failed to read CA key: %v", err)
	}

	// Read server certificate
	serverCertPath := filepath.Join(pkiDir, "server.crt")
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	if serverCert, err := os.ReadFile(serverCertPath); err == nil {
		result["server_cert"] = string(serverCert)
		logger.Info("Read server certificate from %s", serverCertPath)
	} else {
		logger.Warning("Failed to read server certificate: %v", err)
	}

	// Read server key (requires sudo)
	serverKeyPath := filepath.Join(pkiDir, "server.key")
	if serverKey, err := readFileWithSudo(serverKeyPath); err == nil {
		result["server_key"] = serverKey
		logger.Info("Read server key from %s", serverKeyPath)
	} else {
		logger.Warning("Failed to read server key: %v", err)
	}

	// Read DH parameters
	dhPath := filepath.Join(pkiDir, "dh.pem")
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	if dh, err := os.ReadFile(dhPath); err == nil {
		result["dh_params"] = string(dh)
		logger.Info("Read DH parameters from %s", dhPath)
	} else {
		logger.Warning("Failed to read DH parameters: %v", err)
	}

	// Read TLS auth key
	taKeyPath := filepath.Join(pkiDir, "ta.key")
	if taKey, err := readFileWithSudo(taKeyPath); err == nil {
		result["tls_auth_key"] = taKey
		logger.Info("Read TLS auth key from %s", taKeyPath)
	} else {
		logger.Warning("Failed to read TLS auth key: %v", err)
	}

	// Read server config to extract settings
	configPath := filepath.Join("/etc/openvpn/server", interfaceName+".conf")
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	if configData, err := os.ReadFile(configPath); err == nil {
		config := string(configData)
		result["config_file"] = config

		// Parse config for network info
		for _, line := range strings.Split(config, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "server ") {
				parts := strings.Fields(line)
				if len(parts) >= 3 {
					result["server_network"] = parts[1] + "/24" // Convert to CIDR
				}
			}
			if strings.HasPrefix(line, "port ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					if port, err := strconv.Atoi(parts[1]); err == nil {
						result["listen_port"] = port
					}
				}
			}
			if strings.HasPrefix(line, "proto ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					result["protocol"] = parts[1]
				}
			}
			if strings.HasPrefix(line, "cipher ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					result["cipher"] = parts[1]
				}
			}
		}
		logger.Info("Read and parsed config from %s", configPath)
	} else {
		logger.Warning("Failed to read config file: %v", err)
	}

	// Check systemd service status
	serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
	cmd := execCommand("systemctl", "is-enabled", serviceName)
	if output, err := cmd.Output(); err == nil {
		result["systemd_enabled"] = strings.TrimSpace(string(output)) == "enabled"
	}

	cmd = execCommand("systemctl", "is-active", serviceName)
	if output, err := cmd.Output(); err == nil {
		result["is_running"] = strings.TrimSpace(string(output)) == "active"
	}

	logger.Info("Successfully read PKI data for interface %s", interfaceName)

	return &CommandResult{
		Success: true,
		Result:  result,
	}
}
