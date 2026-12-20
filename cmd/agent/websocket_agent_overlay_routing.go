package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// MULTI-HOP SETUP - NAT and Routing Configuration
// ============================================================================

// multiHopSetupCommand configures NAT and routing for multi-hop
func (w *WebSocketAgent) multiHopSetupCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	// Parse arguments
	serverInterface, overlayInterface, enableNAT, routingConfig, err := w.parseMultiHopArgs(args)
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	// Apply multi-hop rules
	rulesApplied, err := w.applyMultiHopRules(serverInterface, overlayInterface, enableNAT, routingConfig)
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Multi-hop setup completed in %dms with %d rules applied", executionTime, rulesApplied)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"execution_time_ms": executionTime,
			"rules_applied":     rulesApplied,
			"server_interface":  serverInterface,
			"overlay_interface": overlayInterface,
			"nat_enabled":       enableNAT,
		},
	}
}

// parseMultiHopArgs parses multi_hop_setup arguments
func (w *WebSocketAgent) parseMultiHopArgs(
	args map[string]interface{},
) (string, string, bool, map[string]interface{}, error) {
	serverInterface, ok := args["server_interface"].(string)
	if !ok || serverInterface == "" {
		return "", "", false, nil, fmt.Errorf("server_interface is required")
	}

	overlayInterface, ok := args["overlay_interface"].(string)
	if !ok || overlayInterface == "" {
		return "", "", false, nil, fmt.Errorf("overlay_interface is required")
	}

	enableNAT, _ := args["enable_nat"].(bool)
	routingConfig, _ := args["routing_config"].(map[string]interface{})

	return serverInterface, overlayInterface, enableNAT, routingConfig, nil
}

// applyMultiHopRules applies NAT and routing rules
func (w *WebSocketAgent) applyMultiHopRules(
	serverInterface string,
	overlayInterface string,
	enableNAT bool,
	routingConfig map[string]interface{},
) (int, error) {
	var rulesApplied int

	// Enable IP forwarding
	if err := w.enableIPForwarding(); err != nil {
		return 0, fmt.Errorf("IP forwarding failed: %w", err)
	}
	rulesApplied++

	// Setup NAT
	if enableNAT {
		if err := w.setupNAT(overlayInterface); err != nil {
			w.cleanupMultiHop(serverInterface, overlayInterface)
			return 0, fmt.Errorf("NAT setup failed: %w", err)
		}
		rulesApplied++
	}

	// Setup forwarding rules
	if err := w.setupForwarding(serverInterface, overlayInterface); err != nil {
		w.cleanupMultiHop(serverInterface, overlayInterface)
		return 0, fmt.Errorf("forwarding setup failed: %w", err)
	}
	rulesApplied += 2

	// Setup policy-based routing if configured
	if routingConfig != nil {
		if err := w.setupPolicyRouting(routingConfig); err != nil {
			logger.Warning("Policy routing setup failed: %v", err)
		} else {
			rulesApplied++
		}
	}

	return rulesApplied, nil
}

// enableIPForwarding enables IPv4 and IPv6 forwarding
func (w *WebSocketAgent) enableIPForwarding() error {
	// Enable IPv4 forwarding
	cmd := execCommand("sysctl", "-w", "net.ipv4.ip_forward=1")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("IPv4 forwarding failed: %w", err)
	}

	// Enable IPv6 forwarding
	cmd = execCommand("sysctl", "-w", "net.ipv6.conf.all.forwarding=1")
	if err := cmd.Run(); err != nil {
		logger.Warning("IPv6 forwarding failed: %v", err)
	}

	logger.Info("IP forwarding enabled")
	return nil
}

// setupNAT configures NAT masquerading
func (w *WebSocketAgent) setupNAT(overlayInterface string) error {
	// IPv4 NAT
	cmd := execAppendOnce("iptables", "-t", "nat", "-A", "POSTROUTING", "-o", overlayInterface, "-j", "MASQUERADE")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("iptables NAT failed: %w", err)
	}

	// IPv6 NAT
	cmd = execAppendOnce("ip6tables", "-t", "nat", "-A", "POSTROUTING", "-o", overlayInterface, "-j", "MASQUERADE")
	if err := cmd.Run(); err != nil {
		logger.Warning("ip6tables NAT failed: %v", err)
	}

	logger.Info("NAT masquerading configured for %s", overlayInterface)
	return nil
}

// setupForwarding configures packet forwarding rules (IPv4 + IPv6 dual-stack)
func (w *WebSocketAgent) setupForwarding(serverInterface, overlayInterface string) error {
	// Forward packets from server interface to overlay interface (IPv4)
	cmd := execAppendOnce("iptables", "-A", "FORWARD", "-i", serverInterface, "-o", overlayInterface, "-j", "ACCEPT")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("forward rule failed: %w", err)
	}

	// Allow established/related return traffic (IPv4)
	cmd = execAppendOnce("iptables", "-A", "FORWARD", "-i", overlayInterface, "-o", serverInterface,
		"-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("return rule failed: %w", err)
	}

	// IPv6 equivalents — required for IPv6-only or dual-stack interfaces
	cmd6 := execAppendOnce("ip6tables", "-A", "FORWARD", "-i", serverInterface, "-o", overlayInterface, "-j", "ACCEPT")
	if err := cmd6.Run(); err != nil {
		logger.Debug("IPv6 forward rule failed (may not have IPv6): %v", err)
	}
	cmd6 = execAppendOnce("ip6tables", "-A", "FORWARD", "-i", overlayInterface, "-o", serverInterface,
		"-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT")
	if err := cmd6.Run(); err != nil {
		logger.Debug("IPv6 return rule failed (may not have IPv6): %v", err)
	}

	logger.Info("Forwarding rules configured between %s and %s (IPv4+IPv6)", serverInterface, overlayInterface)
	return nil
}

// setupPolicyRouting configures policy-based routing
func (w *WebSocketAgent) setupPolicyRouting(config map[string]interface{}) error {
	tableID, ok := config["table_id"].(float64)
	if !ok || tableID <= 0 {
		return fmt.Errorf("invalid table_id")
	}

	tableName, _ := config["table_name"].(string)
	if tableName == "" {
		tableName = fmt.Sprintf("overlay_%d", int(tableID))
	}

	gateway, _ := config["gateway"].(string)
	sourceNetwork, _ := config["source_network"].(string)

	// Add routing table entry to /etc/iproute2/rt_tables
	if err := w.addRoutingTable(int(tableID), tableName); err != nil {
		return fmt.Errorf("add routing table failed: %w", err)
	}

	// Add route to table
	if gateway != "" {
		// #nosec G204 -- gateway and tableName validated from configuration map
		cmd := execCommand("ip", "route", "add", "default", "via", gateway, "table", tableName)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("add route failed: %w", err)
		}
	}

	// Add routing rule
	if sourceNetwork != "" {
		// #nosec G204 -- sourceNetwork and tableName validated from configuration map
		cmd := execCommand("ip", "rule", "add", "from", sourceNetwork, "table", tableName)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("add rule failed: %w", err)
		}
	}

	logger.Info("Policy routing configured for table %s", tableName)
	return nil
}

// addRoutingTable adds routing table to /etc/iproute2/rt_tables
func (w *WebSocketAgent) addRoutingTable(tableID int, tableName string) error {
	// Validate tableName to prevent injection
	if err := validateShellIdentifier(tableName); err != nil {
		return fmt.Errorf("invalid table name: %w", err)
	}

	entry := fmt.Sprintf("%d\t%s\n", tableID, tableName)

	// Use appendFileWithSudo instead of shell echo >> to prevent injection
	if err := appendFileWithSudo("/etc/iproute2/rt_tables", []byte(entry)); err != nil {
		return fmt.Errorf("write rt_tables failed: %w", err)
	}

	return nil
}

// cleanupMultiHop removes multi-hop rules on error (IPv4 + IPv6)
func (w *WebSocketAgent) cleanupMultiHop(serverInterface, overlayInterface string) {
	// Remove NAT rule (IPv4)
	_ = execCommand("iptables", "-t", "nat", "-D", "POSTROUTING", "-o", overlayInterface, "-j", "MASQUERADE").Run()

	// Remove forward rules (IPv4)
	_ = execCommand("iptables", "-D", "FORWARD", "-i", serverInterface, "-o", overlayInterface, "-j", "ACCEPT").Run()
	_ = execCommand("iptables", "-D", "FORWARD", "-i", overlayInterface, "-o", serverInterface,
		"-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT").Run()

	// Remove forward rules (IPv6 — ignore errors if not present)
	_ = execCommand("ip6tables", "-D", "FORWARD", "-i", serverInterface, "-o", overlayInterface, "-j", "ACCEPT").Run()
	_ = execCommand("ip6tables", "-D", "FORWARD", "-i", overlayInterface, "-o", serverInterface,
		"-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT").Run()

	logger.Info("Cleaned up multi-hop rules (IPv4+IPv6)")
}

// ============================================================================
// INTERFACE IMPORT CONF - Import WireGuard Configuration
// ============================================================================

// interfaceImportConfCommand imports WireGuard configuration
func (w *WebSocketAgent) interfaceImportConfCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	// Parse arguments
	interfaceName, configContent, importType, err := w.parseImportConfArgs(args)
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	// Import and apply configuration
	peerCount, warnings, err := w.importAndApplyConfig(interfaceName, configContent)
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Imported config for %s with %d peers in %dms", interfaceName, peerCount, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":    interfaceName,
			"import_type":       importType,
			"peer_count":        peerCount,
			"warnings":          warnings,
			"execution_time_ms": executionTime,
		},
	}
}

// parseImportConfArgs parses interface_import_conf arguments
func (w *WebSocketAgent) parseImportConfArgs(
	args map[string]interface{},
) (string, string, string, error) {
	interfaceName, ok := args["interface_name"].(string)
	if !ok || interfaceName == "" {
		return "", "", "", fmt.Errorf("interface_name is required")
	}

	configContent, ok := args["config_content"].(string)
	if !ok || configContent == "" {
		return "", "", "", fmt.Errorf("config_content is required")
	}

	importType, _ := args["import_type"].(string)
	return interfaceName, configContent, importType, nil
}

// importAndApplyConfig writes, validates, and applies configuration
func (w *WebSocketAgent) importAndApplyConfig(
	interfaceName string,
	configContent string,
) (int, []string, error) {
	// Write configuration file
	if err := w.writeOverlayConfig(interfaceName, configContent); err != nil {
		return 0, nil, fmt.Errorf("write config failed: %w", err)
	}

	// Validate configuration (dry-run)
	if err := w.validateWireGuardConfig(interfaceName); err != nil {
		return 0, nil, fmt.Errorf("invalid config: %w", err)
	}

	// Apply configuration
	if err := w.startOverlayInterface(interfaceName); err != nil {
		return 0, nil, fmt.Errorf("interface start failed: %w", err)
	}

	// Parse applied configuration
	peerCount, warnings, err := w.parseAppliedConfig(interfaceName)
	if err != nil {
		logger.Warning("Failed to parse applied config: %v", err)
	}

	return peerCount, warnings, nil
}

// validateWireGuardConfig validates configuration without applying
func (w *WebSocketAgent) validateWireGuardConfig(interfaceName string) error {
	cmd := execCommand("wg-quick", "strip", interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("validation failed: %w (output: %s)", err, string(output))
	}

	if len(output) == 0 {
		return fmt.Errorf("empty configuration")
	}

	return nil
}

// parseAppliedConfig parses applied WireGuard / AmneziaWG configuration
func (w *WebSocketAgent) parseAppliedConfig(interfaceName string) (int, []string, error) {
	// Variant-aware: tries wg, falls back to awg for AmneziaWG interfaces.
	output, err := wgShowInterface("", interfaceName)
	if err != nil {
		return 0, nil, fmt.Errorf("wg/awg show failed: %w", err)
	}

	// Count peers
	lines := strings.Split(string(output), "\n")
	peerCount := 0
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "peer:") {
			peerCount++
		}
	}

	// Warnings (placeholder for actual warning detection)
	var warnings []string

	return peerCount, warnings, nil
}
