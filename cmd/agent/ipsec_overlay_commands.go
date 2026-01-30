package main

import (
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT COMMANDS - IPSEC OVERLAY NAMESPACE
// ============================================================================
//
// This file implements IPSec overlay namespace commands for isolated VPN exits.
// Each IPSec overlay exit runs in its own network namespace with:
// - Isolated network stack
// - Veth pair connection to host
// - charon daemon for IPSec tunnel
// - Policy routing for client traffic
//
// Commands:
// - ipsec_overlay_create: Create namespace with veth pair
// - ipsec_overlay_setup_routing: Configure routing and firewall
// - ipsec_overlay_start: Start IPSec tunnel in namespace
// - ipsec_overlay_stop: Stop IPSec tunnel
// - ipsec_overlay_delete: Delete namespace and cleanup
// - ipsec_overlay_status: Get namespace status
// - ipsec_overlay_activate: Full activation (create + setup + start)
// - ipsec_overlay_deactivate: Full deactivation (stop tunnel, keep namespace)
// - ipsec_overlay_health_check: Health check with external IP verification
// ============================================================================

// ipsecOverlayCreateCommand creates an IPSec overlay namespace
func (w *WebSocketAgent) ipsecOverlayCreateCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	exitName, _ := args["exit_name"].(string)
	exitID := getIntArg(args, "exit_id", 0)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}

	logger.Info("IPSec Overlay: Creating namespace for exit %s (ID: %d)", exitName, exitID)

	manager := NewIPSecNamespaceManager()
	info, err := manager.CreateNamespace(exitName, exitID)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create namespace: %v", err),
		}
	}

	executionTime := time.Since(startTime).Milliseconds()

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespace":         info.Name,
			"exit_name":         info.ExitName,
			"exit_id":           info.ExitID,
			"veth_host":         info.VethHost,
			"veth_ns":           info.VethNS,
			"host_ip":           info.HostIP,
			"namespace_ip":      info.NamespaceIP,
			"subnet":            info.Subnet,
			"execution_time_ms": executionTime,
		},
	}
}

// ipsecOverlaySetupRoutingCommand configures routing and firewall for namespace
func (w *WebSocketAgent) ipsecOverlaySetupRoutingCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID := getIntArg(args, "exit_id", 0)
	vpnEndpoint, _ := args["vpn_endpoint"].(string)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}

	logger.Info("IPSec Overlay: Setting up routing for %s", exitName)

	manager := NewIPSecNamespaceManager()

	// Setup firewall rules for IPSec (ESP, IKE)
	if err := manager.SetupFirewallRules(exitName, exitID); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to setup firewall rules: %v", err),
		}
	}

	// Add route to VPN endpoint if specified (bypass VPN for endpoint itself)
	if vpnEndpoint != "" {
		// Get host IP for routing
		hostIP, _, _ := manager.calculateVethIPs(exitID)
		// Add route to endpoint via default gateway (not through VPN)
		output, err := manager.ExecInNamespace(exitName, []string{
			"ip", "route", "add", vpnEndpoint + "/32", "via", hostIP,
		})
		if err != nil {
			logger.Warning("IPSec Overlay: Failed to add endpoint route: %v, output: %s", err, string(output))
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name":    exitName,
			"vpn_endpoint": vpnEndpoint,
			"message":      "routing and firewall configured",
		},
	}
}

// ipsecOverlayStartCommand starts the IPSec tunnel in the namespace
func (w *WebSocketAgent) ipsecOverlayStartCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	connectionName, _ := args["connection_name"].(string)
	timeout := getIntArg(args, "timeout", 30)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if connectionName == "" {
		connectionName = "overlay-" + exitName
	}

	logger.Info("IPSec Overlay: Starting tunnel for %s (connection: %s)", exitName, connectionName)

	// Check if we need to start charon in namespace
	// For simplicity, we'll use host charon with swanctl
	// The config file specifies the namespace connection details

	// Load the overlay configuration
	configPath := fmt.Sprintf("/etc/swanctl/conf.d/overlay-%s.conf", exitName)
	// #nosec G204
	loadCmd := execCommand("swanctl", "--load-all", "--file", configPath)
	if output, err := loadCmd.CombinedOutput(); err != nil {
		logger.Warning("IPSec Overlay: Config load warning: %v, output: %s", err, string(output))
	}

	// Initiate the connection
	// #nosec G204
	initArgs := []string{"--initiate", "--ike", connectionName}
	if timeout > 0 {
		initArgs = append(initArgs, "--timeout", fmt.Sprintf("%d", timeout))
	}
	initCmd := execCommand("swanctl", initArgs...)
	output, err := initCmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to initiate connection: %v, output: %s", err, string(output)),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name":       exitName,
			"connection_name": connectionName,
			"output":          string(output),
			"message":         "tunnel started",
		},
	}
}

// ipsecOverlayStopCommand stops the IPSec tunnel
func (w *WebSocketAgent) ipsecOverlayStopCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	connectionName, _ := args["connection_name"].(string)
	force := getBoolArg(args, "force", false)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if connectionName == "" {
		connectionName = "overlay-" + exitName
	}

	logger.Info("IPSec Overlay: Stopping tunnel for %s", exitName)

	// Terminate the connection
	termArgs := []string{"--terminate", "--ike", connectionName}
	if force {
		termArgs = append(termArgs, "--force")
	}
	// #nosec G204
	termCmd := execCommand("swanctl", termArgs...)
	output, err := termCmd.CombinedOutput()
	if err != nil {
		logger.Warning("IPSec Overlay: Terminate warning: %v, output: %s", err, string(output))
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name":       exitName,
			"connection_name": connectionName,
			"output":          string(output),
			"message":         "tunnel stopped",
		},
	}
}

// ipsecOverlayDeleteCommand deletes the IPSec overlay namespace
func (w *WebSocketAgent) ipsecOverlayDeleteCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID := getIntArg(args, "exit_id", 0)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}

	logger.Info("IPSec Overlay: Deleting namespace for %s", exitName)

	manager := NewIPSecNamespaceManager()

	// Stop tunnel first
	w.ipsecOverlayStopCommand(args)

	// Delete config file
	if err := manager.DeleteConfigInNamespace(exitName); err != nil {
		logger.Warning("IPSec Overlay: Failed to delete config: %v", err)
	}

	// Delete namespace
	if err := manager.DeleteNamespace(exitName, exitID); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to delete namespace: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name": exitName,
			"message":   "namespace deleted",
		},
	}
}

// ipsecOverlayStatusCommand returns the status of an IPSec overlay
func (w *WebSocketAgent) ipsecOverlayStatusCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID := getIntArg(args, "exit_id", 0)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}

	logger.Info("IPSec Overlay: Getting status for %s", exitName)

	manager := NewIPSecNamespaceManager()

	// Check if namespace exists
	if !manager.NamespaceExists(exitName) {
		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"exit_name":  exitName,
				"exists":     false,
				"status":     "not_created",
				"healthy":    false,
			},
		}
	}

	// Get namespace info
	info, err := manager.GetNamespaceInfo(exitName, exitID)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to get namespace info: %v", err),
		}
	}

	// Get SA status
	connectionName := "overlay-" + exitName
	// #nosec G204
	saCmd := execCommand("swanctl", "--list-sas", "--ike", connectionName)
	saOutput, _ := saCmd.CombinedOutput()

	// Check health
	healthy, healthMsg := manager.CheckNamespaceHealth(exitName)

	// Try to get external IP
	var externalIP string
	if healthy {
		externalIP, _ = manager.GetExternalIP(exitName)
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name":     exitName,
			"exists":        true,
			"namespace":     info.Name,
			"veth_host":     info.VethHost,
			"veth_ns":       info.VethNS,
			"host_ip":       info.HostIP,
			"namespace_ip":  info.NamespaceIP,
			"tunnel_active": info.TunnelActive,
			"healthy":       healthy,
			"health_msg":    healthMsg,
			"external_ip":   externalIP,
			"sa_status":     string(saOutput),
		},
	}
}

// ipsecOverlayActivateCommand performs full activation: create + setup + start
func (w *WebSocketAgent) ipsecOverlayActivateCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	exitID := getIntArg(args, "exit_id", 0)
	serverHostname, _ := args["server_hostname"].(string)
	serverPort := getIntArg(args, "server_port", 500)
	authMethod, _ := args["auth_method"].(string)
	localID, _ := args["local_id"].(string)
	remoteID, _ := args["remote_id"].(string)
	psk, _ := args["psk"].(string)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: "exit_id required"}
	}
	if serverHostname == "" {
		return &CommandResult{Success: false, Error: "server_hostname required"}
	}
	if authMethod == "" {
		authMethod = "psk"
	}
	if localID == "" {
		localID = fmt.Sprintf("client@%s", serverHostname)
	}

	logger.Info("IPSec Overlay: Activating exit %s -> %s:%d", exitName, serverHostname, serverPort)

	startTime := time.Now()
	manager := NewIPSecNamespaceManager()

	// Step 1: Create namespace
	info, err := manager.CreateNamespace(exitName, exitID)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create namespace: %v", err),
		}
	}

	// Step 2: Setup firewall rules
	if err := manager.SetupFirewallRules(exitName, exitID); err != nil {
		logger.Warning("IPSec Overlay: Firewall setup warning: %v", err)
	}

	// Step 3: Generate and write swanctl config
	connectionName := "overlay-" + exitName
	config := BuildOverlayExitConfig(connectionName, serverHostname, serverPort, localID, remoteID, authMethod, psk)

	configPath, err := manager.WriteConfigInNamespace(exitName, exitName, config)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}

	// Step 4: Load configuration and initiate
	// #nosec G204
	loadCmd := execCommand("swanctl", "--load-all")
	if output, err := loadCmd.CombinedOutput(); err != nil {
		logger.Warning("IPSec Overlay: Config load warning: %v, output: %s", err, string(output))
	}

	// Step 5: Initiate connection
	// #nosec G204
	initCmd := execCommand("swanctl", "--initiate", "--ike", connectionName, "--timeout", "30")
	initOutput, initErr := initCmd.CombinedOutput()
	if initErr != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to initiate connection: %v, output: %s", initErr, string(initOutput)),
		}
	}

	executionTime := time.Since(startTime).Milliseconds()

	// Try to get external IP
	var externalIP string
	time.Sleep(2 * time.Second) // Wait for tunnel to establish
	externalIP, _ = manager.GetExternalIP(exitName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name":         exitName,
			"exit_id":           exitID,
			"namespace":         info.Name,
			"connection_name":   connectionName,
			"config_path":       configPath,
			"server_hostname":   serverHostname,
			"server_port":       serverPort,
			"external_ip":       externalIP,
			"host_ip":           info.HostIP,
			"namespace_ip":      info.NamespaceIP,
			"execution_time_ms": executionTime,
			"status":            "activated",
		},
	}
}

// ipsecOverlayDeactivateCommand stops the tunnel but keeps the namespace
func (w *WebSocketAgent) ipsecOverlayDeactivateCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)
	deleteNamespace := getBoolArg(args, "delete_namespace", false)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}

	logger.Info("IPSec Overlay: Deactivating exit %s (delete_namespace: %v)", exitName, deleteNamespace)

	// Stop the tunnel
	stopResult := w.ipsecOverlayStopCommand(args)
	if !stopResult.Success {
		logger.Warning("IPSec Overlay: Stop warning: %s", stopResult.Error)
	}

	// Optionally delete namespace
	if deleteNamespace {
		return w.ipsecOverlayDeleteCommand(args)
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name": exitName,
			"status":    "deactivated",
			"message":   "tunnel stopped, namespace preserved",
		},
	}
}

// ipsecOverlayHealthCheckCommand performs health check on overlay
func (w *WebSocketAgent) ipsecOverlayHealthCheckCommand(args map[string]interface{}) *CommandResult {
	exitName, _ := args["exit_name"].(string)

	if exitName == "" {
		return &CommandResult{Success: false, Error: "exit_name required"}
	}

	manager := NewIPSecNamespaceManager()

	healthy, healthMsg := manager.CheckNamespaceHealth(exitName)

	var externalIP string
	if healthy {
		externalIP, _ = manager.GetExternalIP(exitName)
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"exit_name":   exitName,
			"healthy":     healthy,
			"health_msg":  healthMsg,
			"external_ip": externalIP,
		},
	}
}

// ipsecOverlayListCommand lists all IPSec overlay namespaces
func (w *WebSocketAgent) ipsecOverlayListCommand(args map[string]interface{}) *CommandResult {
	manager := NewIPSecNamespaceManager()

	namespaces, err := manager.ListNamespaces()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to list namespaces: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespaces": namespaces,
			"count":      len(namespaces),
		},
	}
}
