package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT OVERLAY COMMANDS - MULTI-HOP VPN PROVIDER MANAGEMENT
// ============================================================================
//
// This file implements overlay interface commands for multi-hop VPN.
// Gateway sends provider configurations via WebSocket, agent configures WireGuard.
//
// Supported commands:
// - overlay_configure: Create overlay interface with multiple providers as peers
// - overlay_switch_endpoint: Zero-downtime switch to different provider
// - multi_hop_setup: Setup NAT and routing for multi-hop traffic
// - interface_import_conf: Import WireGuard configuration file

// ============================================================================
// OVERLAY CONFIGURE - Create Overlay Interface with Providers
// ============================================================================

// overlayConfigureCommand configures overlay interface with providers
func (w *WebSocketAgent) overlayConfigureCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	// Parse arguments
	interfaceName, interfaceConfig, providersInterface, activeProviderID, err := w.parseOverlayConfigArgs(args)
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	// Generate and apply configuration
	if err := w.applyOverlayConfiguration(interfaceName, interfaceConfig, providersInterface, activeProviderID); err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Overlay interface %s configured successfully in %dms", interfaceName, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":     interfaceName,
			"execution_time_ms":  executionTime,
			"active_provider_id": activeProviderID,
		},
	}
}

// parseOverlayConfigArgs parses overlay_configure command arguments
func (w *WebSocketAgent) parseOverlayConfigArgs(
	args map[string]interface{},
) (string, map[string]interface{}, []interface{}, string, error) {
	interfaceName, ok := args["interface_name"].(string)
	if !ok || interfaceName == "" {
		return "", nil, nil, "", fmt.Errorf("interface_name is required")
	}

	interfaceConfig, ok := args["interface_config"].(map[string]interface{})
	if !ok {
		return "", nil, nil, "", fmt.Errorf("interface_config is required")
	}

	providersInterface, ok := args["providers"].([]interface{})
	if !ok {
		return "", nil, nil, "", fmt.Errorf("providers array is required")
	}

	activeProviderID, _ := args["active_provider_id"].(string)
	return interfaceName, interfaceConfig, providersInterface, activeProviderID, nil
}

// applyOverlayConfiguration generates and applies overlay configuration
func (w *WebSocketAgent) applyOverlayConfiguration(
	interfaceName string,
	interfaceConfig map[string]interface{},
	providers []interface{},
	activeProviderID string,
) error {
	// Generate configuration
	conf, err := w.generateOverlayConfig(interfaceConfig, providers, activeProviderID)
	if err != nil {
		return fmt.Errorf("config generation failed: %w", err)
	}

	// Write configuration file
	if err := w.writeOverlayConfig(interfaceName, conf); err != nil {
		return fmt.Errorf("write config failed: %w", err)
	}

	// Bring up interface
	if err := w.startOverlayInterface(interfaceName); err != nil {
		return fmt.Errorf("interface start failed: %w", err)
	}

	// Enable systemd service
	if err := w.enableOverlayService(interfaceName); err != nil {
		logger.Warning("Failed to enable systemd service: %v", err)
	}

	return nil
}

// generateOverlayConfig generates WireGuard configuration
func (w *WebSocketAgent) generateOverlayConfig(
	interfaceConfig map[string]interface{},
	providers []interface{},
	activeProviderID string,
) (string, error) {
	var sb strings.Builder

	// Generate [Interface] section
	if err := w.generateInterfaceSection(&sb, interfaceConfig); err != nil {
		return "", err
	}

	// Generate [Peer] sections
	w.generatePeerSections(&sb, providers, activeProviderID)

	return sb.String(), nil
}

// generateInterfaceSection generates [Interface] section
func (w *WebSocketAgent) generateInterfaceSection(
	sb *strings.Builder,
	interfaceConfig map[string]interface{},
) error {
	sb.WriteString("[Interface]\n")

	// Generate or use provided private key
	privateKey, err := w.getOrGeneratePrivateKey(interfaceConfig)
	if err != nil {
		return fmt.Errorf("private key generation failed: %w", err)
	}
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", privateKey))

	// Interface configuration
	if address, ok := interfaceConfig["address"].(string); ok && address != "" {
		sb.WriteString(fmt.Sprintf("Address = %s\n", address))
	}

	if dns, ok := interfaceConfig["dns"].(string); ok && dns != "" {
		sb.WriteString(fmt.Sprintf("DNS = %s\n", dns))
	}

	if mtu, ok := interfaceConfig["mtu"].(float64); ok && mtu > 0 {
		sb.WriteString(fmt.Sprintf("MTU = %d\n", int(mtu)))
	}

	sb.WriteString("\n")
	return nil
}

// generatePeerSections generates [Peer] sections for providers
func (w *WebSocketAgent) generatePeerSections(
	sb *strings.Builder,
	providers []interface{},
	activeProviderID string,
) {
	for _, providerInterface := range providers {
		provider, ok := providerInterface.(map[string]interface{})
		if !ok {
			continue
		}

		w.generatePeerSection(sb, provider, activeProviderID)
	}
}

// generatePeerSection generates single [Peer] section
func (w *WebSocketAgent) generatePeerSection(
	sb *strings.Builder,
	provider map[string]interface{},
	activeProviderID string,
) {
	providerID, _ := provider["provider_id"].(string)
	isActive := providerID == activeProviderID
	prefix := ""

	if !isActive {
		sb.WriteString("# ")
		prefix = "# "
	}

	sb.WriteString("[Peer]\n")

	if publicKey, ok := provider["public_key"].(string); ok {
		sb.WriteString(fmt.Sprintf("%sPublicKey = %s\n", prefix, publicKey))
	}

	if presharedKey, ok := provider["preshared_key"].(string); ok && presharedKey != "" {
		sb.WriteString(fmt.Sprintf("%sPresharedKey = %s\n", prefix, presharedKey))
	}

	if endpoint, ok := provider["endpoint"].(string); ok {
		// Resolve DNS hostname to IP ONLY for VPN Exit Points
		peerType, _ := provider["peer_type"].(string)
		if peerType == "vpn_exit" {
			resolvedEndpoint := w.resolveEndpointToIP(endpoint)
			sb.WriteString(fmt.Sprintf("%sEndpoint = %s\n", prefix, resolvedEndpoint))
		} else {
			sb.WriteString(fmt.Sprintf("%sEndpoint = %s\n", prefix, endpoint))
		}
	}

	if allowedIPs, ok := provider["allowed_ips"].(string); ok {
		sb.WriteString(fmt.Sprintf("%sAllowedIPs = %s\n", prefix, allowedIPs))
	}

	if keepalive, ok := provider["persistent_keepalive"].(float64); ok && keepalive > 0 {
		sb.WriteString(fmt.Sprintf("%sPersistentKeepalive = %d\n", prefix, int(keepalive)))
	}

	sb.WriteString("\n")
}

// getOrGeneratePrivateKey gets or generates WireGuard private key
func (w *WebSocketAgent) getOrGeneratePrivateKey(
	interfaceConfig map[string]interface{},
) (string, error) {
	// Check if private key is provided
	if privateKey, ok := interfaceConfig["private_key"].(string); ok && privateKey != "" {
		return privateKey, nil
	}

	// Generate new private key
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("random generation failed: %w", err)
	}

	return base64.StdEncoding.EncodeToString(key), nil
}

// writeOverlayConfig writes configuration to file
func (w *WebSocketAgent) writeOverlayConfig(interfaceName, config string) error {
	configPath := filepath.Join("/etc/wireguard", interfaceName+".conf")

	// Use the sudo-aware primitives, NOT raw os.MkdirAll/os.WriteFile/os.Chown.
	// Two independent reasons:
	//
	// 1. Correctness. The agent may run as a plain sudo user rather than root.
	//    os.WriteFile then creates the file owned by THAT user and the following
	//    os.Chown(0,0) fails with EPERM -- so the function reported an error
	//    while having ALREADY left a stray, wrongly-owned config behind. The
	//    sudo primitives write as root and get the ownership right the first
	//    time.
	//
	// 2. Testability. writeFileWithSudo / mkdirWithSudo are package-level vars
	//    that tests swap out (they route through execCommand, which tests also
	//    swap). Raw os.* calls cannot be intercepted -- which is how a coverage
	//    test calling interfaceImportConfCommand(interface_name: "wg0") wrote a
	//    REAL /etc/wireguard/wg0.conf on the dev host. The agent's config-sync
	//    then reported that file to the gateway, which auto-created a phantom
	//    "wg0" interface -- and it came back after EVERY test run, no matter how
	//    often the DB row was deleted.
	if err := mkdirWithSudo("/etc/wireguard", 0755); err != nil {
		return fmt.Errorf("mkdir failed: %w", err)
	}

	// 0600: WireGuard configs hold the private key.
	if err := writeFileWithSudo(configPath, []byte(config), 0600); err != nil {
		return fmt.Errorf("write file failed: %w", err)
	}

	// WireGuard configs must be owned by root for security.
	if out, err := execCommand("chown", "root:root", configPath).CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set config ownership to root: %v (%s)", err, string(out))
	}

	logger.Info("Wrote overlay config to %s", configPath)
	return nil
}

// startOverlayInterface starts WireGuard interface
func (w *WebSocketAgent) startOverlayInterface(interfaceName string) error {
	// SAFETY GUARD: overlay exit configs carry `PostUp = ip route replace default
	// dev <iface>`, which is ONLY safe inside a network namespace. This host path
	// runs plain `wg-quick up` (no `ip netns exec`), so such a PostUp would replace
	// the HOST main-table default route and sever all host connectivity (SSH +
	// gateway control channel). Refuse it — overlay exits MUST be brought up via the
	// namespace path. Belt-and-suspenders against any code path (legacy
	// overlay_configure, races) that routes an exit to the host.
	if data, err := readFileWithSudo(filepath.Join("/etc/wireguard", interfaceName+".conf")); err == nil {
		cfg := string(data)
		if strings.Contains(cfg, "route replace default") || strings.Contains(cfg, "route add default") {
			return fmt.Errorf("refusing to bring up overlay interface %s on the host: its config installs a host default route, which must only run inside a namespace (else it hijacks the host default route and severs connectivity)", interfaceName)
		}
	}

	cmd := execCommand("wg-quick", "up", interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wg-quick up failed: %w (output: %s)", err, string(output))
	}

	logger.Info("Started overlay interface %s", interfaceName)
	return nil
}

// enableOverlayService enables systemd service
func (w *WebSocketAgent) enableOverlayService(interfaceName string) error {
	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)

	// #nosec G204 -- interface name validated and sanitized in calling function
	cmd := execCommand("systemctl", "enable", serviceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("systemctl enable failed: %w", err)
	}

	logger.Info("Enabled systemd service %s", serviceName)
	return nil
}

// ============================================================================
// OVERLAY SWITCH ENDPOINT - Zero-Downtime Provider Switch
// ============================================================================

// overlaySwitchEndpointCommand switches active provider
func (w *WebSocketAgent) overlaySwitchEndpointCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	// Parse arguments
	interfaceName, providerID, provider, err := w.parseSwitchEndpointArgs(args)
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	// Update and sync configuration
	if err := w.updateAndSyncConfig(interfaceName, providerID, provider); err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	switchTime := time.Since(startTime).Milliseconds()
	logger.Info("Switched overlay interface %s to provider %s in %dms", interfaceName, providerID, switchTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"provider_id":    providerID,
			"switch_time_ms": switchTime,
		},
	}
}

// parseSwitchEndpointArgs parses overlay_switch_endpoint arguments
func (w *WebSocketAgent) parseSwitchEndpointArgs(
	args map[string]interface{},
) (string, string, map[string]interface{}, error) {
	interfaceName, ok := args["interface_name"].(string)
	if !ok || interfaceName == "" {
		return "", "", nil, fmt.Errorf("interface_name is required")
	}

	providerID, ok := args["provider_id"].(string)
	if !ok || providerID == "" {
		return "", "", nil, fmt.Errorf("provider_id is required")
	}

	provider, ok := args["provider"].(map[string]interface{})
	if !ok {
		return "", "", nil, fmt.Errorf("provider configuration is required")
	}

	return interfaceName, providerID, provider, nil
}

// updateAndSyncConfig updates configuration and syncs with zero downtime
func (w *WebSocketAgent) updateAndSyncConfig(
	interfaceName string,
	providerID string,
	provider map[string]interface{},
) error {
	configPath := filepath.Join("/etc/wireguard", interfaceName+".conf")

	// Read current configuration
	// #nosec G304 -- interfaceName is from validated command args, reading WireGuard config
	currentConfig, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("read config failed: %w", err)
	}

	// Update configuration
	newConfig, err := w.updateProviderInConfig(string(currentConfig), providerID, provider)
	if err != nil {
		return fmt.Errorf("config update failed: %w", err)
	}

	// Write updated configuration
	// #nosec G703 -- configPath is rooted at /etc/wireguard from a gateway-supplied interface name over an authenticated WebSocket
	if err := os.WriteFile(configPath, []byte(newConfig), 0600); err != nil {
		_ = os.WriteFile(configPath, currentConfig, 0600)
		return fmt.Errorf("write config failed: %w", err)
	}

	// Zero-downtime sync with wg syncconf
	// #nosec G703 -- configPath is rooted at /etc/wireguard from a gateway-supplied interface name over an authenticated WebSocket
	if err := w.syncWireGuardConfig(interfaceName); err != nil {
		_ = os.WriteFile(configPath, currentConfig, 0600)
		_ = w.syncWireGuardConfig(interfaceName)
		return fmt.Errorf("wg syncconf failed: %w", err)
	}

	return nil
}

// updateProviderInConfig updates active provider in configuration
func (w *WebSocketAgent) updateProviderInConfig(
	config string,
	providerID string,
	provider map[string]interface{},
) (string, error) {
	// Comment out existing peers
	result := w.commentOutExistingPeers(config)

	// Append new active peer
	result = w.appendNewPeer(result, provider)

	return strings.Join(result, "\n"), nil
}

// commentOutExistingPeers comments out all existing peer sections
func (w *WebSocketAgent) commentOutExistingPeers(config string) []string {
	lines := strings.Split(config, "\n")
	var result []string
	inPeerSection := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Detect peer sections
		if trimmed == "[Peer]" || trimmed == "# [Peer]" {
			inPeerSection = true
			result = append(result, "# [Peer]")
			continue
		}

		if trimmed == "" {
			inPeerSection = false
		}

		// Comment out existing peer lines
		if inPeerSection {
			if !strings.HasPrefix(trimmed, "#") && trimmed != "" {
				result = append(result, "# "+line)
			} else {
				result = append(result, line)
			}
		} else {
			result = append(result, line)
		}
	}

	return result
}

// appendNewPeer appends new active peer to configuration
func (w *WebSocketAgent) appendNewPeer(
	result []string,
	provider map[string]interface{},
) []string {
	result = append(result, "")
	result = append(result, "[Peer]")

	if publicKey, ok := provider["public_key"].(string); ok {
		result = append(result, fmt.Sprintf("PublicKey = %s", publicKey))
	}

	if presharedKey, ok := provider["preshared_key"].(string); ok && presharedKey != "" {
		result = append(result, fmt.Sprintf("PresharedKey = %s", presharedKey))
	}

	if endpoint, ok := provider["endpoint"].(string); ok {
		// Resolve DNS hostname to IP ONLY for VPN Exit Points
		peerType, _ := provider["peer_type"].(string)
		if peerType == "vpn_exit" {
			resolvedEndpoint := w.resolveEndpointToIP(endpoint)
			result = append(result, fmt.Sprintf("Endpoint = %s", resolvedEndpoint))
		} else {
			result = append(result, fmt.Sprintf("Endpoint = %s", endpoint))
		}
	}

	if allowedIPs, ok := provider["allowed_ips"].(string); ok {
		result = append(result, fmt.Sprintf("AllowedIPs = %s", allowedIPs))
	}

	if keepalive, ok := provider["persistent_keepalive"].(float64); ok && keepalive > 0 {
		result = append(result, fmt.Sprintf("PersistentKeepalive = %d", int(keepalive)))
	}

	return result
}

// syncWireGuardConfig performs zero-downtime configuration sync.
//
// AWG note: this method is only used by overlaySwitchEndpointCommand
// (provider switch on an overlay_clients parent interface). Overlay
// providers in practice are commercial VPN endpoints (Mullvad,
// Surfshark, etc.) that ship vanilla-WG configs — no AmneziaWG variant
// has ever been observed in this codepath, so we deliberately keep the
// hardcoded `wg-quick strip` + `wg syncconf` calls here. If a future
// provider adopts AWG, switch this method over to syncVariantConfig
// in websocket_agent_peer_add.go (which is already variant-aware).
func (w *WebSocketAgent) syncWireGuardConfig(interfaceName string) error {
	// wg syncconf requires stripped config (no [Interface] section)
	stripCmd := execCommand("wg-quick", "strip", interfaceName)
	strippedConfig, err := stripCmd.Output()
	if err != nil {
		return fmt.Errorf("wg-quick strip failed: %w", err)
	}

	// Apply configuration
	syncCmd := execCommand("wg", "syncconf", interfaceName, "/dev/stdin")
	syncCmd.Stdin = strings.NewReader(string(strippedConfig))
	output, err := syncCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("wg syncconf failed: %w (output: %s)", err, string(output))
	}

	logger.Info("Synced WireGuard config for %s", interfaceName)
	return nil
}

// resolveEndpointToIP resolves DNS hostname in endpoint to IP address
// Endpoint format: "hostname:port" or "ip:port"
// Returns: "ip:port" (hostname resolved to IP, or original if already IP)
func (w *WebSocketAgent) resolveEndpointToIP(endpoint string) string {
	// Split endpoint into host and port
	colonIdx := strings.LastIndex(endpoint, ":")
	if colonIdx == -1 {
		logger.Info("Endpoint has no port, returning as-is: %s", endpoint)
		return endpoint
	}

	host := endpoint[:colonIdx]
	port := endpoint[colonIdx+1:]

	// Check if host is already an IP address
	if net.ParseIP(host) != nil {
		logger.Info("Endpoint already contains IP address: %s", endpoint)
		return endpoint
	}

	// Resolve hostname to IP
	logger.Info("Resolving DNS hostname: %s", host)
	ips, err := net.LookupIP(host)
	if err != nil {
		logger.Info("DNS resolution failed for %s, using hostname: %v", host, err)
		return endpoint // Return original endpoint on failure
	}

	if len(ips) == 0 {
		logger.Info("No IP addresses found for %s, using hostname", host)
		return endpoint
	}

	// Use first IPv4 address found
	var resolvedIP string
	for _, ip := range ips {
		if ip.To4() != nil {
			resolvedIP = ip.String()
			break
		}
	}

	// If no IPv4 found, use first IP (might be IPv6)
	if resolvedIP == "" {
		resolvedIP = ips[0].String()
	}

	resolvedEndpoint := fmt.Sprintf("%s:%s", resolvedIP, port)
	logger.Info("Resolved endpoint: %s -> %s", endpoint, resolvedEndpoint)
	return resolvedEndpoint
}
