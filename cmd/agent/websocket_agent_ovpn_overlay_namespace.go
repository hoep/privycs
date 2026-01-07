package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WEBSOCKET AGENT OPENVPN OVERLAY NAMESPACE COMMANDS
// ============================================================================
//
// This file implements namespace-based OpenVPN overlay exit management.
// Gateway sends exit configurations via WebSocket, agent creates namespaces
// and starts OpenVPN tunnels isolated from host routing.
//
// Architecture:
//   Frontend → Gateway (API/DB) → WebSocket → Agent (System Commands)
//
// Supported commands:
// - ovpn_overlay_namespace_create: Create network namespace with veth pair
// - ovpn_overlay_setup_routing: Configure veth IPs and endpoint routing
// - ovpn_overlay_start: Start OpenVPN inside namespace (with DCO if available)
// - ovpn_overlay_stop: Stop OpenVPN inside namespace
// - ovpn_overlay_namespace_delete: Delete namespace and cleanup resources
// - ovpn_overlay_status: Get namespace and OpenVPN status
//
// Key differences from WireGuard overlay:
// - Uses 10.201.x.x subnet (vs 10.200.x.x for WireGuard)
// - Namespace naming: ns-{exit_name} (same as WireGuard)
// - Veth naming: v0-ovpn-{exit_id}, v1-ovpn-{exit_id}
// - OpenVPN runs as daemon with PID file
// - Supports DCO (Data Channel Offload) kernel module for performance

// ============================================================================
// NAMESPACE CREATION
// ============================================================================

// ovpnOverlayNamespaceCreateCommand creates a network namespace for OpenVPN overlay exit
// Naming convention: namespace = ns-{exit_name}, veth = v0-ovpn-{exit_id}, v1-ovpn-{exit_id}
func (w *WebSocketAgent) ovpnOverlayNamespaceCreateCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	exitName, _ := args["exit_name"].(string)
	exitID, _ := args["exit_id"].(float64) // JSON numbers come as float64

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}

	// Validate exit name (alphanumeric, hyphen, underscore only)
	if !isValidNamespaceName(exitName) {
		return &CommandResult{Success: false, Error: "invalid exit_name (use alphanumeric, hyphen, underscore only)"}
	}

	// Generate namespace name for OpenVPN overlay
	namespace := GetOvpnNamespaceName(exitName)
	exitIDInt := int(exitID)

	// Step 1: Create namespace
	if err := w.createOvpnNetworkNamespace(namespace); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("create namespace failed: %v", err)}
	}

	// Step 2: Create veth pair using exit_id
	if err := w.createOvpnVethPairByID(namespace, exitIDInt); err != nil {
		// Cleanup namespace on failure
		_ = w.deleteOvpnNetworkNamespace(namespace)
		return &CommandResult{Success: false, Error: fmt.Sprintf("create veth pair failed: %v", err)}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Created OpenVPN overlay namespace %s with veth pair for exit %s (ID:%d) in %dms", namespace, exitName, exitIDInt, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespace":         namespace,
			"exit_name":         exitName,
			"exit_id":           exitIDInt,
			"execution_time_ms": executionTime,
		},
	}
}

// createOvpnNetworkNamespace creates a network namespace for OpenVPN overlay
func (w *WebSocketAgent) createOvpnNetworkNamespace(namespace string) error {
	// Check if namespace already exists - requires sudo
	checkCmd := execCommand("ip", "netns", "list") // #nosec G204
	output, err := checkCmd.Output()
	if err == nil && strings.Contains(string(output), namespace) {
		logger.Info("OpenVPN overlay namespace already exists: %s", namespace)
		return nil
	}

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return fmt.Errorf("sudo validation failed: %w", err)
	}
	if err := security.ValidateCommand("ip"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Create namespace (requires sudo)
	createArgs := []string{"ip", "netns", "add", namespace}
	if err := security.ValidateArguments(createArgs); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := execCommand(createArgs[0], createArgs[1:]...) // #nosec G204 -- validated
	cmdOutput, cmdErr := cmd.CombinedOutput()
	if cmdErr != nil {
		return fmt.Errorf("ip netns add failed: %w, output: %s", cmdErr, string(cmdOutput))
	}

	// Enable loopback in namespace (requires sudo)
	loArgs := []string{"ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up"}
	loCmd := execCommand(loArgs[0], loArgs[1:]...) // #nosec G204 -- validated
	if err := loCmd.Run(); err != nil {
		logger.Warning("Failed to enable loopback in %s: %v", namespace, err)
	}

	logger.Info("Created OpenVPN overlay network namespace: %s", namespace)
	return nil
}

// createOvpnVethPairByID creates a veth pair for OpenVPN overlay using exit ID
// v0-ovpn-{exit_id} (host) <-> v1-ovpn-{exit_id} (namespace)
func (w *WebSocketAgent) createOvpnVethPairByID(namespace string, exitID int) error {
	veth0, veth1 := GetOvpnVethNames(exitID)

	// Check if veth pair already exists
	checkCmd := execCommand("ip", "link", "show", veth0) // #nosec G204
	if err := checkCmd.Run(); err == nil {
		logger.Info("OpenVPN overlay veth pair %s already exists", veth0)
		// Ensure interfaces are up
		_ = execCommand("ip", "link", "set", veth0, "up").Run()                                   // #nosec G204
		_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "up").Run() // #nosec G204
		return nil
	}

	// Create veth pair (requires sudo)
	createCmd := execCommand("ip", "link", "add", veth0, "type", "veth", "peer", "name", veth1) // #nosec G204
	if output, err := createCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("create veth pair failed: %w, output: %s", err, string(output))
	}

	// Move veth1 into namespace (requires sudo)
	moveCmd := execCommand("ip", "link", "set", veth1, "netns", namespace) // #nosec G204
	if output, err := moveCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("move veth to namespace failed: %w, output: %s", err, string(output))
	}

	// Bring up veth0 in host (requires sudo)
	upCmd0 := execCommand("ip", "link", "set", veth0, "up") // #nosec G204
	if output, err := upCmd0.CombinedOutput(); err != nil {
		return fmt.Errorf("bring up veth0 failed: %w, output: %s", err, string(output))
	}

	// Bring up veth1 in namespace (requires sudo)
	upCmd1 := execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "up") // #nosec G204
	if output, err := upCmd1.CombinedOutput(); err != nil {
		return fmt.Errorf("bring up veth1 failed: %w, output: %s", err, string(output))
	}

	logger.Info("Created OpenVPN overlay veth pair: %s (host) <-> %s (%s)", veth0, veth1, namespace)
	return nil
}

// ============================================================================
// ROUTING SETUP
// ============================================================================

// ovpnOverlaySetupRoutingCommand configures veth IPs and endpoint routing for OpenVPN
func (w *WebSocketAgent) ovpnOverlaySetupRoutingCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID, _ := args["exit_id"].(float64)
	vpnEndpoint, _ := args["vpn_endpoint"].(string)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}

	namespace := GetOvpnNamespaceName(exitName)
	exitIDInt := int(exitID)

	if err := w.setupOvpnVethRoutingByID(namespace, exitIDInt, vpnEndpoint); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("setup routing failed: %v", err)}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespace":    namespace,
			"exit_name":    exitName,
			"exit_id":      exitIDInt,
			"vpn_endpoint": vpnEndpoint,
		},
	}
}

// setupOvpnVethRoutingByID configures IP addresses and routes for OpenVPN overlay veth pair
func (w *WebSocketAgent) setupOvpnVethRoutingByID(namespace string, exitID int, vpnEndpoint string) error {
	veth0, veth1 := GetOvpnVethNames(exitID)

	// Use OpenVPN overlay subnet (10.201.x.x)
	hostIPWithMask, nsIPWithMask, hostIPNoMask, subnet := CalculateOvpnVethSubnet(exitID)
	nsIPNoMask := strings.Split(nsIPWithMask, "/")[0]

	// Add IP to veth0 in host (ignore if already set) - requires sudo
	_ = execCommand("ip", "addr", "add", hostIPWithMask, "dev", veth0).Run() // #nosec G204

	// Add IP to veth1 in namespace - requires sudo
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "addr", "add", nsIPWithMask, "dev", veth1).Run() // #nosec G204

	// Add default route in namespace via veth
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", hostIPNoMask).Run() // #nosec G204

	// Extract endpoint IP (remove port)
	endpointIP := vpnEndpoint
	if colonIdx := strings.Index(vpnEndpoint, ":"); colonIdx != -1 {
		endpointIP = vpnEndpoint[:colonIdx]
	}

	// Add route to VPN endpoint via veth in namespace - requires sudo
	if endpointIP != "" {
		routeCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route", "add", endpointIP, "via", hostIPNoMask) // #nosec G204
		if err := routeCmd.Run(); err != nil {
			logger.Info("OpenVPN endpoint route to %s might already exist: %v", endpointIP, err)
		}
	}

	// Add NAT for namespace traffic - requires sudo
	natCmd := execCommand("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", subnet, "-o", "eth0", "-j", "MASQUERADE") // #nosec G204
	_ = natCmd.Run()                                                                                                             // Ignore if already exists

	// Enable IP forwarding
	_ = execCommand("sysctl", "-w", "net.ipv4.ip_forward=1").Run() // #nosec G204

	logger.Info("Setup OpenVPN overlay veth routing: %s (%s) <-> %s (%s), endpoint: %s", veth0, hostIPNoMask, veth1, nsIPNoMask, endpointIP)
	return nil
}

// ============================================================================
// OPENVPN IN NAMESPACE
// ============================================================================

// ovpnOverlayStartCommand starts OpenVPN inside namespace
// Config file: /etc/openvpn/overlays/{exit_name}.conf
// Supports DCO (Data Channel Offload) for high performance
func (w *WebSocketAgent) ovpnOverlayStartCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID, _ := args["exit_id"].(float64)
	configContent, _ := args["config_content"].(string)
	authContent, _ := args["auth_content"].(string)     // username\npassword for auth-user-pass
	useDCO, _ := args["use_dco"].(bool)                 // Enable DCO kernel offload

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}

	namespace := GetOvpnNamespaceName(exitName)
	configPath := GetOvpnConfigPath(exitName)
	authPath := GetOvpnAuthPath(exitName)
	pidPath := GetOvpnPidPath(exitName)
	logPath := GetOvpnLogPath(exitName)

	// Ensure config directory exists (use sudo via execCommand)
	configDir := GetOvpnOverlayConfigDir()
	mkdirCmd := execCommand("mkdir", "-p", configDir)
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to create config directory: %v, output: %s", err, string(output))}
	}

	// Write config file (via sudo)
	if configContent != "" {
		if err := writeFileWithSudo(configPath, []byte(configContent), 0600); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("write config failed: %v", err)}
		}
		logger.Info("Wrote OpenVPN overlay config to %s", configPath)
	}

	// Write auth file if provided (via sudo)
	if authContent != "" {
		if err := writeFileWithSudo(authPath, []byte(authContent), 0600); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("write auth file failed: %v", err)}
		}
		logger.Info("Wrote OpenVPN auth file to %s", authPath)
	}

	// Start OpenVPN in namespace
	if err := w.startOpenVPNInNamespace(namespace, exitName, configPath, pidPath, logPath, useDCO); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("start openvpn failed: %v", err)}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespace":   namespace,
			"exit_name":   exitName,
			"exit_id":     int(exitID),
			"config_path": configPath,
			"pid_path":    pidPath,
			"log_path":    logPath,
			"use_dco":     useDCO,
		},
	}
}

// startOpenVPNInNamespace starts OpenVPN daemon inside the namespace
func (w *WebSocketAgent) startOpenVPNInNamespace(namespace, exitName, configPath, pidPath, logPath string, useDCO bool) error {
	// Check if already running
	if _, err := os.Stat(pidPath); err == nil {
		// PID file exists, check if process is running
		pidBytes, _ := os.ReadFile(pidPath)
		if len(pidBytes) > 0 {
			pid := strings.TrimSpace(string(pidBytes))
			checkCmd := execCommand("kill", "-0", pid) // #nosec G204
			if checkCmd.Run() == nil {
				logger.Info("OpenVPN %s already running in namespace %s (PID: %s)", exitName, namespace, pid)
				return nil
			}
			// Process not running, remove stale PID file
			_ = os.Remove(pidPath)
		}
	}

	// Build OpenVPN command
	var cmdArgs []string
	cmdArgs = append(cmdArgs, "ip", "netns", "exec", namespace, "openvpn")
	cmdArgs = append(cmdArgs, "--config", configPath)
	cmdArgs = append(cmdArgs, "--daemon", fmt.Sprintf("ovpn-%s", exitName))
	cmdArgs = append(cmdArgs, "--writepid", pidPath)
	cmdArgs = append(cmdArgs, "--log", logPath)

	// DCO (Data Channel Offload) - only disable if explicitly not wanted
	// Modern OpenVPN auto-detects and uses DCO if available
	if !useDCO {
		cmdArgs = append(cmdArgs, "--disable-dco")
	}

	// Start OpenVPN - requires sudo
	cmd := execCommand(cmdArgs[0], cmdArgs[1:]...) // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("openvpn start failed: %w (output: %s)", err, string(output))
	}

	// Wait for daemon to start and create PID file
	time.Sleep(2 * time.Second)

	// Verify PID file exists
	if _, err := os.Stat(pidPath); os.IsNotExist(err) {
		// Check log file for errors
		logContent, _ := os.ReadFile(logPath)
		return fmt.Errorf("openvpn failed to start, check log: %s", string(logContent))
	}

	logger.Info("Started OpenVPN %s in namespace %s (DCO: %v)", exitName, namespace, useDCO)

	// Add NAT MASQUERADE for OpenVPN traffic inside namespace
	// #nosec G204 -- namespace and tun interface are derived from validated exit name
	natCmd := execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", "tun0", "-j", "MASQUERADE")
	_ = natCmd.Run() // Ignore error if rule already exists

	return nil
}

// ovpnOverlayStopCommand stops OpenVPN inside namespace
func (w *WebSocketAgent) ovpnOverlayStopCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}

	namespace := GetOvpnNamespaceName(exitName)
	pidPath := GetOvpnPidPath(exitName)

	if err := w.stopOpenVPNInNamespace(namespace, exitName, pidPath); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("stop openvpn failed: %v", err)}
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Stopped OpenVPN %s in namespace %s", exitName, namespace),
	}
}

// stopOpenVPNInNamespace stops OpenVPN daemon inside the namespace
func (w *WebSocketAgent) stopOpenVPNInNamespace(namespace, exitName, pidPath string) error {
	// Check PID file
	pidBytes, err := os.ReadFile(pidPath)
	if err != nil {
		if os.IsNotExist(err) {
			logger.Info("OpenVPN %s PID file not found, assuming not running", exitName)
			return nil
		}
		return fmt.Errorf("read pid file: %w", err)
	}

	pid := strings.TrimSpace(string(pidBytes))
	if pid == "" {
		_ = os.Remove(pidPath)
		return nil
	}

	// Send SIGTERM
	killCmd := execCommand("kill", pid) // #nosec G204
	if err := killCmd.Run(); err != nil {
		// Process might already be dead
		_ = os.Remove(pidPath)
		return nil
	}

	// Wait for graceful shutdown
	time.Sleep(2 * time.Second)

	// Check if still running, force kill if necessary
	checkCmd := execCommand("kill", "-0", pid) // #nosec G204
	if checkCmd.Run() == nil {
		// Still running, force kill
		forceKillCmd := execCommand("kill", "-9", pid) // #nosec G204
		_ = forceKillCmd.Run()
	}

	// Remove PID file
	_ = os.Remove(pidPath)

	logger.Info("Stopped OpenVPN %s in namespace %s", exitName, namespace)
	return nil
}

// ============================================================================
// NAMESPACE DELETION
// ============================================================================

// ovpnOverlayNamespaceDeleteCommand deletes namespace and cleans up resources
func (w *WebSocketAgent) ovpnOverlayNamespaceDeleteCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID, _ := args["exit_id"].(float64)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}

	namespace := GetOvpnNamespaceName(exitName)
	configPath := GetOvpnConfigPath(exitName)
	authPath := GetOvpnAuthPath(exitName)
	pidPath := GetOvpnPidPath(exitName)
	logPath := GetOvpnLogPath(exitName)
	exitIDInt := int(exitID)

	// Stop OpenVPN if running
	_ = w.stopOpenVPNInNamespace(namespace, exitName, pidPath)

	// Delete config, auth, and log files
	_ = execCommand("rm", "-f", configPath).Run() // #nosec G204
	_ = execCommand("rm", "-f", authPath).Run()   // #nosec G204
	_ = execCommand("rm", "-f", logPath).Run()    // #nosec G204

	// Delete veth pair using exit_id - requires sudo
	veth0, _ := GetOvpnVethNames(exitIDInt)
	_ = execCommand("ip", "link", "del", veth0).Run() // #nosec G204

	// Delete namespace
	if err := w.deleteOvpnNetworkNamespace(namespace); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("delete namespace failed: %v", err)}
	}

	logger.Info("Deleted OpenVPN overlay namespace %s and resources for exit %s", namespace, exitName)
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Deleted namespace %s and cleaned up resources for exit %s", namespace, exitName),
	}
}

// deleteOvpnNetworkNamespace deletes an OpenVPN overlay network namespace
func (w *WebSocketAgent) deleteOvpnNetworkNamespace(namespace string) error {
	// requires sudo
	cmd := execCommand("ip", "netns", "del", namespace) // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Namespace might not exist
		if strings.Contains(string(output), "No such file") || strings.Contains(string(output), "does not exist") {
			logger.Info("OpenVPN overlay namespace %s does not exist", namespace)
			return nil
		}
		return fmt.Errorf("ip netns del failed: %w, output: %s", err, string(output))
	}
	logger.Info("Deleted OpenVPN overlay network namespace: %s", namespace)
	return nil
}

// ============================================================================
// STATUS
// ============================================================================

// ovpnOverlayStatusCommand returns namespace and OpenVPN status
func (w *WebSocketAgent) ovpnOverlayStatusCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID, _ := args["exit_id"].(float64)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}

	namespace := GetOvpnNamespaceName(exitName)
	pidPath := GetOvpnPidPath(exitName)
	logPath := GetOvpnLogPath(exitName)
	exitIDInt := int(exitID)

	status := make(map[string]interface{})
	status["exit_name"] = exitName
	status["exit_id"] = exitIDInt
	status["namespace"] = namespace

	// Check if namespace exists - requires sudo
	checkCmd := execCommand("ip", "netns", "list") // #nosec G204
	output, err := checkCmd.Output()
	status["namespace_exists"] = err == nil && strings.Contains(string(output), namespace)

	if status["namespace_exists"].(bool) {
		// Check OpenVPN process status
		openvpnUp := false
		if pidBytes, err := os.ReadFile(pidPath); err == nil {
			pid := strings.TrimSpace(string(pidBytes))
			if pid != "" {
				checkPidCmd := execCommand("kill", "-0", pid) // #nosec G204
				openvpnUp = checkPidCmd.Run() == nil
			}
		}
		status["openvpn_up"] = openvpnUp

		// Check for tun interface in namespace
		tunCmd := execCommand("ip", "netns", "exec", namespace, "ip", "link", "show", "tun0") // #nosec G204
		status["tun_exists"] = tunCmd.Run() == nil

		// Get last log lines if available
		if logContent, err := os.ReadFile(logPath); err == nil {
			lines := strings.Split(string(logContent), "\n")
			if len(lines) > 10 {
				lines = lines[len(lines)-10:]
			}
			status["last_log_lines"] = strings.Join(lines, "\n")
		}

		// Check interfaces in namespace - requires sudo
		ifCmd := execCommand("ip", "netns", "exec", namespace, "ip", "addr") // #nosec G204
		ifOutput, _ := ifCmd.Output()
		status["interfaces"] = string(ifOutput)

		// Check veth
		veth0, veth1 := GetOvpnVethNames(exitIDInt)
		vethHostCmd := execCommand("ip", "link", "show", veth0) // #nosec G204
		status["veth_host_up"] = vethHostCmd.Run() == nil

		vethNsCmd := execCommand("ip", "netns", "exec", namespace, "ip", "link", "show", veth1) // #nosec G204
		status["veth_ns_up"] = vethNsCmd.Run() == nil
	}

	return &CommandResult{
		Success: true,
		Result:  status,
	}
}

// ============================================================================
// ACTIVATE/DEACTIVATE WITH AUTOSTART
// ============================================================================

// ovpnOverlayActivateCommand activates OpenVPN overlay exit with autostart support
func (w *WebSocketAgent) ovpnOverlayActivateCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID, _ := args["exit_id"].(float64)
	providerID, _ := args["provider_id"].(float64)
	configContent, _ := args["config_content"].(string)
	authContent, _ := args["auth_content"].(string)
	autostart, _ := args["autostart"].(bool)
	useDCO, _ := args["use_dco"].(bool)
	vpnEndpoint, _ := args["vpn_endpoint"].(string)

	if exitName == "" || configContent == "" {
		return &CommandResult{Success: false, Error: "exit_name and config_content required"}
	}

	if !isValidNamespaceName(exitName) {
		return &CommandResult{Success: false, Error: "invalid exit_name"}
	}

	exitIDInt := int(exitID)
	providerIDInt := int(providerID)

	// Use OpenVPN startup manager if available
	if w.ovpnOverlayStartup != nil {
		ctx := w.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		err := w.ovpnOverlayStartup.ActivateExit(ctx, exitName, exitIDInt, providerIDInt, configContent, authContent, autostart, useDCO)
		if err != nil {
			return &CommandResult{Success: false, Error: err.Error()}
		}
	} else {
		// Fallback: manual activation without state management
		namespace := GetOvpnNamespaceName(exitName)
		configPath := GetOvpnConfigPath(exitName)
		authPath := GetOvpnAuthPath(exitName)
		pidPath := GetOvpnPidPath(exitName)
		logPath := GetOvpnLogPath(exitName)

		// Ensure config directory exists (use sudo via execCommand)
		configDir := GetOvpnOverlayConfigDir()
		mkdirCmd := execCommand("mkdir", "-p", configDir)
		if output, err := mkdirCmd.CombinedOutput(); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to create config directory: %v, output: %s", err, string(output))}
		}

		// Prepare config content - replace placeholder auth path with actual path
		finalConfig := configContent
		if authContent != "" {
			finalConfig = strings.Replace(configContent, "auth-user-pass /tmp/ovpn-auth.txt", "auth-user-pass "+authPath, 1)
		}

		// Write config using sudo (via writeFileWithSudo from openvpn_pki.go)
		if err := writeFileWithSudo(configPath, []byte(finalConfig), 0600); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("write config failed: %v", err)}
		}

		// Write auth file if provided (via sudo)
		if authContent != "" {
			if err := writeFileWithSudo(authPath, []byte(authContent), 0600); err != nil {
				return &CommandResult{Success: false, Error: fmt.Sprintf("write auth failed: %v", err)}
			}
		}

		// Create namespace
		if err := w.createOvpnNetworkNamespace(namespace); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("create namespace failed: %v", err)}
		}

		// Create veth pair
		if err := w.createOvpnVethPairByID(namespace, exitIDInt); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("create veth failed: %v", err)}
		}

		// Setup routing
		_ = w.setupOvpnVethRoutingByID(namespace, exitIDInt, vpnEndpoint)

		// Start OpenVPN
		if err := w.startOpenVPNInNamespace(namespace, exitName, configPath, pidPath, logPath, useDCO); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("start openvpn failed: %v", err)}
		}
	}

	// Calculate config hash for response
	configHash := CalculateConfigHash(configContent)

	logger.Info("Activated OpenVPN overlay exit %s (autostart=%v, dco=%v)", exitName, autostart, useDCO)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name":   exitName,
			"exit_id":     exitIDInt,
			"namespace":   GetOvpnNamespaceName(exitName),
			"autostart":   autostart,
			"use_dco":     useDCO,
			"config_hash": configHash,
			"status":      "active",
		},
	}
}

// ovpnOverlayDeactivateCommand deactivates OpenVPN overlay exit
func (w *WebSocketAgent) ovpnOverlayDeactivateCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID, _ := args["exit_id"].(float64)
	removeAutostart, _ := args["remove_autostart"].(bool)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}

	exitIDInt := int(exitID)

	// Use startup manager if available
	if w.ovpnOverlayStartup != nil {
		err := w.ovpnOverlayStartup.DeactivateExit(exitName, exitIDInt, removeAutostart)
		if err != nil {
			return &CommandResult{Success: false, Error: err.Error()}
		}
	} else {
		// Fallback: manual cleanup
		_ = CleanupOvpnOverlayNamespace(exitName, exitIDInt)
	}

	logger.Info("Deactivated OpenVPN overlay exit %s (remove_autostart=%v)", exitName, removeAutostart)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name":        exitName,
			"status":           "inactive",
			"remove_autostart": removeAutostart,
		},
	}
}

// ============================================================================
// SYNC AND LIST
// ============================================================================

// ovpnOverlayListCommand lists all OpenVPN overlay namespaces with status
func (w *WebSocketAgent) ovpnOverlayListCommand(args map[string]interface{}) *CommandResult {
	// Get running OpenVPN overlay namespaces from system
	running, err := GetRunningOvpnOverlayNamespaces()
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to list namespaces: %v", err)}
	}

	// Get detailed status for each
	var namespaces []map[string]interface{}
	for _, exitName := range running {
		status := GetOvpnOverlayStatus(exitName)

		// Add state info if available
		if w.ovpnOverlayState != nil {
			if entry, ok := w.ovpnOverlayState.GetExit(exitName); ok {
				status["autostart"] = entry.Autostart
				status["config_hash"] = entry.ConfigHash
				status["exit_id"] = entry.ExitID
				status["provider_id"] = entry.ProviderID
				status["use_dco"] = entry.UseDCO
			}
		}

		namespaces = append(namespaces, status)
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespaces": namespaces,
			"count":      len(namespaces),
		},
	}
}

// ovpnOverlayConfigSyncCommand syncs exit configuration from Gateway to agent state
// This is called when the agent connects to Gateway to rebuild state for health checks
func (w *WebSocketAgent) ovpnOverlayConfigSyncCommand(args map[string]interface{}) *CommandResult {
	logger.Info("OpenVPN overlay config sync: received command with args: %v", args)

	exitsRaw, ok := args["exits"]
	if !ok {
		logger.Error("OpenVPN overlay config sync: exits array not found in args")
		return &CommandResult{Success: false, Error: "exits array required"}
	}

	exitsList, ok := exitsRaw.([]interface{})
	if !ok {
		logger.Error("OpenVPN overlay config sync: exits is not an array, type: %T", exitsRaw)
		return &CommandResult{Success: false, Error: "exits must be an array"}
	}

	logger.Info("OpenVPN overlay config sync: received %d exits to sync", len(exitsList))

	if w.ovpnOverlayState == nil {
		logger.Error("OpenVPN overlay config sync: state is nil")
		return &CommandResult{Success: false, Error: "OpenVPN overlay state not initialized"}
	}

	var syncedCount int
	for _, exitRaw := range exitsList {
		exitMap, ok := exitRaw.(map[string]interface{})
		if !ok {
			continue
		}

		exitName, _ := exitMap["exit_name"].(string)
		exitID, _ := exitMap["exit_id"].(float64) // JSON numbers come as float64
		providerID, _ := exitMap["provider_id"].(float64)
		autostart, _ := exitMap["autostart"].(bool)
		useDCO, _ := exitMap["use_dco"].(bool)
		configHash, _ := exitMap["config_hash"].(string)

		if exitName == "" || exitID == 0 {
			continue
		}

		// Create or update state entry
		entry := &OvpnOverlayExitEntry{
			ExitName:   exitName,
			ExitID:     int(exitID),
			ProviderID: int(providerID),
			Autostart:  autostart,
			UseDCO:     useDCO,
			ConfigHash: configHash,
		}

		// Check if namespace is already running
		if IsOvpnOverlayNamespaceRunning(exitName) && IsOpenVPNRunningInNamespace(exitName) {
			entry.Status = "active"
		} else if IsOvpnOverlayNamespaceRunning(exitName) {
			entry.Status = "partial"
		} else {
			entry.Status = "inactive"
		}

		w.ovpnOverlayState.SetExit(entry)
		syncedCount++
		logger.Debug("Synced OpenVPN overlay exit %s (ID: %d) to state, status: %s", exitName, int(exitID), entry.Status)
	}

	// Save state
	if err := w.ovpnOverlayState.Save(); err != nil {
		logger.Warning("Failed to save OpenVPN overlay state after sync: %v", err)
	}

	logger.Info("OpenVPN overlay config sync completed: %d exits synced to state", syncedCount)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"synced_count": syncedCount,
		},
	}
}

// ============================================================================
// HELPERS
// ============================================================================

// GetRunningOvpnOverlayNamespaces returns list of currently running OpenVPN overlay namespaces
// Since we use the same naming convention as WireGuard (ns-{exit_name}), we identify
// OpenVPN namespaces by checking for the presence of an OpenVPN PID file.
func GetRunningOvpnOverlayNamespaces() ([]string, error) {
	cmd := execCommand("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %w", err)
	}

	var namespaces []string
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) > 0 && strings.HasPrefix(parts[0], "ns-") {
			// Extract exit name from namespace name
			exitName := strings.TrimPrefix(parts[0], "ns-")
			// Check if this is an OpenVPN namespace by looking for the PID file
			pidPath := GetOvpnPidPath(exitName)
			if _, err := os.Stat(pidPath); err == nil {
				namespaces = append(namespaces, exitName)
			}
		}
	}
	return namespaces, nil
}

// IsOvpnOverlayNamespaceRunning checks if a specific OpenVPN overlay namespace is running
func IsOvpnOverlayNamespaceRunning(exitName string) bool {
	namespace := GetOvpnNamespaceName(exitName)
	cmd := execCommand("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), namespace)
}

// IsOpenVPNRunningInNamespace checks if OpenVPN is running inside namespace
func IsOpenVPNRunningInNamespace(exitName string) bool {
	pidPath := GetOvpnPidPath(exitName)
	pidBytes, err := os.ReadFile(pidPath)
	if err != nil {
		return false
	}
	pid := strings.TrimSpace(string(pidBytes))
	if pid == "" {
		return false
	}
	// #nosec G204 -- pid is read from trusted PID file
	checkCmd := execCommand("kill", "-0", pid)
	return checkCmd.Run() == nil
}

// GetOvpnOverlayStatus returns detailed status of an OpenVPN overlay namespace
func GetOvpnOverlayStatus(exitName string) map[string]interface{} {
	namespace := GetOvpnNamespaceName(exitName)
	status := map[string]interface{}{
		"exit_name":        exitName,
		"namespace":        namespace,
		"namespace_exists": false,
		"openvpn_up":       false,
		"tun_exists":       false,
		"veth_host_up":     false,
		"veth_ns_up":       false,
	}

	// Check namespace exists
	if !IsOvpnOverlayNamespaceRunning(exitName) {
		return status
	}
	status["namespace_exists"] = true

	// Check OpenVPN process
	status["openvpn_up"] = IsOpenVPNRunningInNamespace(exitName)

	// Check tun interface
	tunCmd := execCommand("ip", "netns", "exec", namespace, "ip", "link", "show", "tun0") // #nosec G204
	status["tun_exists"] = tunCmd.Run() == nil

	return status
}

// CleanupOvpnOverlayNamespace removes all resources for an OpenVPN overlay namespace
func CleanupOvpnOverlayNamespace(exitName string, exitID int) error {
	namespace := GetOvpnNamespaceName(exitName)
	configPath := GetOvpnConfigPath(exitName)
	authPath := GetOvpnAuthPath(exitName)
	pidPath := GetOvpnPidPath(exitName)
	logPath := GetOvpnLogPath(exitName)

	logger.Info("Cleaning up OpenVPN overlay namespace resources for %s", exitName)

	// Step 1: Stop OpenVPN if running
	if pidBytes, err := os.ReadFile(pidPath); err == nil {
		pid := strings.TrimSpace(string(pidBytes))
		if pid != "" {
			// #nosec G204 -- pid is read from trusted PID file
			_ = execCommand("kill", pid).Run()
			time.Sleep(time.Second)
			// #nosec G204 -- pid is read from trusted PID file
			_ = execCommand("kill", "-9", pid).Run()
		}
	}

	// Step 2: Delete namespace
	// #nosec G204 -- namespace is validated internal identifier with fixed prefix
	cmd := execCommand("ip", "netns", "delete", namespace)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to delete namespace %s: %v", namespace, err)
	}

	// Step 3: Delete host-side veth
	veth0, _ := GetOvpnVethNames(exitID)
	// #nosec G204 -- veth0 is constructed from validated integer exitID with fixed format
	cmd = execCommand("ip", "link", "delete", veth0)
	_ = cmd.Run()

	// Step 4: Delete config, auth, pid, and log files
	_ = os.Remove(configPath)
	_ = os.Remove(authPath)
	_ = os.Remove(pidPath)
	_ = os.Remove(logPath)

	logger.Info("Cleanup completed for OpenVPN overlay namespace %s", exitName)
	return nil
}
