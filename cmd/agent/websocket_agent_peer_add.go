package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// PEER ADD WEBSOCKET HANDLER (Agent)
// ============================================================================
//
// This file implements the WebSocket handler for peer.add commands from gateway.
// The agent receives peer configuration via WebSocket and adds it to the WireGuard
// interface configuration without touching the database.
//
// FLOW:
// 1. Gateway sends peer.add command via WebSocket
// 2. Agent acknowledges command (< 500ms)
// 3. Agent reads /etc/wireguard/{interface}.conf
// 4. Agent appends [Peer] section to config
// 5. Agent runs: wg syncconf {interface} <(wg-quick strip {interface})
// 6. Agent sends success/failure response
//
// COMPLIANCE: CLAUDE.md
// - Zero database access from agent (WebSocket-only communication)
// - All functions under 50 lines
// - Proper error handling and rollback
// - Dynamic configuration (no hardcoded paths)

// AddPeerPayload represents the peer.add command payload from gateway
type AddPeerPayload struct {
	InterfaceName       string   `json:"interface_name"`
	PublicKey           string   `json:"public_key"`
	WgInterfaceIP       string   `json:"wg_interface_ip"`
	AllowedIPs          []string `json:"allowed_ips"`
	Endpoint            string   `json:"endpoint,omitempty"`
	PersistentKeepalive int      `json:"persistent_keepalive,omitempty"`
	PresharedKey        string   `json:"preshared_key,omitempty"`
	// ObfuscationEnabled tells us which conf-file directory + userspace
	// tool to use. AWG interfaces live under /etc/amnezia/amneziawg/ and
	// must be reconfigured with awg-quick / awg, not wg-quick / wg.
	// Older gateway builds that omit this field send false (zero-value),
	// which keeps the historical /etc/wireguard/ behaviour.
	ObfuscationEnabled bool `json:"obfuscation_enabled"`
}

// addPeerToInterface handles the peer.add WebSocket command (WebSocketAgent method)
func (w *WebSocketAgent) addPeerToInterface(args map[string]interface{}) *CommandResult {
	payloadBytes, err := json.Marshal(args)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to marshal args: %v", err),
		}
	}

	var peerPayload AddPeerPayload
	if err := json.Unmarshal(payloadBytes, &peerPayload); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid peer.add payload: %v", err),
		}
	}

	if err := validatePeerPayload(&peerPayload); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("validation failed: %v", err),
		}
	}

	// Variant-aware conf path + sync. The conf for an AWG interface
	// lives in /etc/amnezia/amneziawg/ and is reconfigured with
	// awg-quick / awg; vanilla WG stays in /etc/wireguard/ with
	// wg-quick / wg. Falling back to wg-quick on an awg interface
	// fails silently — the peer ends up in the wrong conf file and
	// the running awg interface never sees it.
	variant := VariantFromObfuscationEnabled(peerPayload.ObfuscationEnabled)
	configPath := variant.ConfigPath(peerPayload.InterfaceName)
	originalContent, err := readConfigFile(configPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read config: %v", err),
		}
	}

	newContent := configWithPeer(originalContent, &peerPayload)

	if err := writeConfigFile(configPath, newContent); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}

	if err := syncVariantConfig(variant, peerPayload.InterfaceName); err != nil {
		rollbackConfig(configPath, originalContent)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to sync config: %v", err),
		}
	}

	logger.Info("Successfully added peer %s to interface %s", peerPayload.PublicKey[:12], peerPayload.InterfaceName)

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s added to interface %s", peerPayload.PublicKey[:12], peerPayload.InterfaceName),
	}
}

// configWithPeer returns the config with the peer's [Peer] section. It is
// idempotent: a section with the same key is replaced, not added a second
// time. The gateway repeats a peer.add whose outcome it does not know (a slow
// link, a connection that broke while the command was in flight); appending
// again would leave two [Peer] sections with the same key.
func configWithPeer(content string, payload *AddPeerPayload) string {
	base := content
	if stripped, found := removePeerFromConfig(content, payload.PublicKey); found {
		base = stripped
	}
	return strings.TrimRight(base, "\n") + "\n" + buildPeerSection(payload)
}

// validatePeerPayload validates the peer payload from gateway
func validatePeerPayload(payload *AddPeerPayload) error {
	if payload.InterfaceName == "" {
		return fmt.Errorf("interface_name is required")
	}

	if payload.PublicKey == "" {
		return fmt.Errorf("public_key is required")
	}

	if len(payload.PublicKey) != 44 {
		return fmt.Errorf("invalid public key length (expected 44, got %d)", len(payload.PublicKey))
	}

	if payload.WgInterfaceIP == "" {
		return fmt.Errorf("wg_interface_ip is required")
	}

	if len(payload.AllowedIPs) == 0 {
		return fmt.Errorf("allowed_ips cannot be empty")
	}

	return nil
}

// getWireGuardConfigPath returns the path to the WireGuard config file
func getWireGuardConfigPath(interfaceName string) string {
	return filepath.Join("/etc/wireguard", interfaceName+".conf")
}

// readConfigFile reads the WireGuard configuration file with sudo
func readConfigFile(path string) (string, error) {
	cmd := execCommand("cat", path)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", path, err)
	}
	return string(output), nil
}

// writeConfigFile writes the WireGuard configuration file with sudo
func writeConfigFile(path, content string) error {
	cmd := execCommand("tee", path)
	cmd.Stdin = strings.NewReader(content)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to write %s: %s - %w", path, string(output), err)
	}

	// Set proper permissions after writing
	chmodCmd := execCommand("chmod", "600", path)
	if err := chmodCmd.Run(); err != nil {
		return fmt.Errorf("failed to set permissions on %s: %w", path, err)
	}

	return nil
}

// buildPeerSection constructs the [Peer] section for WireGuard config
func buildPeerSection(payload *AddPeerPayload) string {
	var sb strings.Builder

	sb.WriteString("\n[Peer]\n")
	sb.WriteString(fmt.Sprintf("PublicKey = %s\n", payload.PublicKey))

	if payload.PresharedKey != "" {
		sb.WriteString(fmt.Sprintf("PresharedKey = %s\n", payload.PresharedKey))
	}

	sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(payload.AllowedIPs, ", ")))

	if payload.Endpoint != "" {
		sb.WriteString(fmt.Sprintf("Endpoint = %s\n", payload.Endpoint))
	}

	if payload.PersistentKeepalive > 0 {
		sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", payload.PersistentKeepalive))
	}

	return sb.String()
}

// syncWireGuardConfig applies the new configuration without interface restart.
// Kept for backwards-compatible callers that don't carry a variant; new code
// should call syncVariantConfig directly so AWG interfaces get awg-quick /
// awg syncconf instead.
func syncWireGuardConfig(interfaceName string) error {
	return syncVariantConfig(VariantWireGuard, interfaceName)
}

// syncVariantConfig applies the new configuration via the userspace tool
// matching the interface variant. wg-quick strip + wg syncconf for vanilla
// WG; awg-quick strip + awg syncconf for AmneziaWG. Identical CLI surface
// for both variants — only the binary name changes.
func syncVariantConfig(variant InterfaceVariant, interfaceName string) error {
	quickBin := variant.QuickBinary() // "wg-quick" or "awg-quick"
	cliBin := variant.CLIBinary()     // "wg" or "awg"

	stripCmd := execCommand(quickBin, "strip", interfaceName)
	stripOutput, err := stripCmd.Output()
	if err != nil {
		return fmt.Errorf("%s strip failed: %w", quickBin, err)
	}

	syncCmd := execCommand(cliBin, "syncconf", interfaceName, "/dev/stdin")
	syncCmd.Stdin = strings.NewReader(string(stripOutput))

	if output, err := syncCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s syncconf failed: %s - %w", cliBin, string(output), err)
	}

	return nil
}

// rollbackConfig restores the original configuration on failure
func rollbackConfig(path, originalContent string) {
	if err := writeConfigFile(path, originalContent); err != nil {
		logger.Error("Failed to rollback config %s: %v", path, err)
	} else {
		logger.Info("Successfully rolled back config %s", path)
	}
}
