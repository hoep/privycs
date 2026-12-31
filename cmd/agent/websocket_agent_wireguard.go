package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WEBSOCKET AGENT COMMANDS - WIREGUARD INTERFACE MANAGEMENT
// ============================================================================

// getInterfaceNameFromArgs extracts interface name from command arguments.
// Accepts both "interface" (legacy/internal) and "interface_name" (unified VPN API).
func getInterfaceNameFromArgs(args map[string]interface{}) string {
	if name, ok := args["interface"].(string); ok && name != "" {
		return name
	}
	if name, ok := args["interface_name"].(string); ok && name != "" {
		return name
	}
	return ""
}

//
// This file implements WireGuard-specific interface management commands
// received from the gateway via WebSocket.
//
// Supported operations:
// - updateWireguardConfig: Update interface configuration and restart
// - addWireguardPeer: Add peer to running interface
// - removeWireguardPeer: Remove peer from interface
// - startWireguardInterface: Bring interface up
// - stopWireguardInterface: Bring interface down
// - restartWireguardInterface: Full interface restart
//
// Security:
// - All commands validated via security.ValidateCommand()
// - All arguments validated via security.ValidateArguments()
// - Interface names validated via security.ValidateInterface()
// - #nosec annotations document validation
//
// Core command routing is in websocket_agent_commands.go

// ============================================================================
// CONFIGURATION MANAGEMENT
// ============================================================================

// updateWireguardConfig updates WireGuard / AmneziaWG interface configuration.
// AWG and vanilla WG live in parallel (wg-quick@/awg-quick@ units, /etc/
// wireguard/ vs /etc/amnezia/amneziawg/ conf files); this function is the
// single switch-point between them. The variant is signalled by the
// gateway via the obfuscation_enabled arg.
func (w *WebSocketAgent) updateWireguardConfig(args map[string]interface{}) *CommandResult {
	interfaceName := getInterfaceNameFromArgs(args)
	configContent, _ := args["config"].(string)
	obfuscationEnabled, _ := args["obfuscation_enabled"].(bool)
	variant := VariantFromObfuscationEnabled(obfuscationEnabled)

	// Validate the binary the gateway just told us to use. ValidateCommand
	// is a no-op allow-list; both wg-quick and awg-quick must be permitted
	// in security.ValidateCommand for this to succeed.
	if err := security.ValidateCommand(variant.QuickBinary()); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	if configContent == "" {
		return &CommandResult{
			Success: false,
			Error:   "config content required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Record authoritative interface metadata (role/protocol/mtu) in the
	// registry so consumers classify this interface by data, not by parsing its
	// name. The gateway now sends interface_role + mtu; the protocol is the
	// variant the gateway selected (vanilla WireGuard vs AmneziaWG).
	wgProtocol := "wireguard"
	if obfuscationEnabled {
		wgProtocol = "amneziawg"
	}
	w.registerInterfaceFromArgs(args, wgProtocol)

	// Determine destination conf path from the variant, NOT hardcoded.
	configPath := variant.ConfigPath(interfaceName)
	defer lockInterfaceConf(interfaceName)()

	// SAFETY: never turn a running AmneziaWG interface into vanilla WireGuard
	// unless the gateway explicitly asks for it. A vanilla config for an
	// interface that has an AmneziaWG conf is almost always a gateway that
	// lost the obfuscation state; applying it deletes the obfuscation
	// parameters, which exist nowhere else, and every AmneziaWG client
	// stops connecting.
	if variant == VariantWireGuard {
		if existing, err := readFileWithSudo(VariantAmneziaWG.ConfigPath(interfaceName)); err == nil && strings.Contains(string(existing), "[Interface]") {
			if allow, _ := args["allow_obfuscation_removal"].(bool); !allow {
				logger.Error("Refusing vanilla WireGuard config for AmneziaWG interface %s: obfuscation removal not confirmed by the gateway", interfaceName)
				return &CommandResult{
					Success: false,
					Error:   fmt.Sprintf("refusing to replace AmneziaWG interface %s with vanilla WireGuard: obfuscation removal was not confirmed", interfaceName),
				}
			}
		}
	}

	// SAFETY: Backup existing config before overwriting.
	backupPath := configPath + ".pre-update"
	_ = execCommand("cp", "-f", configPath, backupPath).Run()

	// Variant-switch cleanup: tear down both candidate units and clean
	// the OTHER variant's conf file. This makes the operation atomic
	// from an operator perspective — no half-state where wg-quick@ and
	// awg-quick@ try to manage the same interface name simultaneously.
	for _, v := range AllVariants() {
		downArgs := []string{"down", interfaceName}
		if err := security.ValidateArguments(downArgs); err != nil {
			continue
		}
		// #nosec G204 -- arguments validated by security.ValidateArguments
		_ = execCommand(v.QuickBinary(), downArgs...).Run() // tolerate "not running"
		if v != variant {
			// Move the OTHER variant's conf file aside so a future
			// reconcile won't think the interface still exists there.
			// Moved, not deleted: it may hold the only copy of the
			// AmneziaWG obfuscation parameters.
			otherPath := v.ConfigPath(interfaceName)
			_ = execCommand("mv", "-f", otherPath, otherPath+".pre-variant-switch").Run() // tolerate "no such file"
		}
	}

	// Additional cleanup: remove interface link if still exists.
	// #nosec G204 -- interface name validated by security.ValidateInterface
	_ = execCommand("ip", "link", "delete", interfaceName).Run()

	// Ensure target conf directory exists (matters for AmneziaWG: a fresh
	// /etc/amnezia/amneziawg/ may not exist yet on legacy hosts that
	// only ever ran vanilla WG).
	_ = execCommand("mkdir", "-p", variant.ConfigDir()).Run()

	// Write new config via sudo tee.
	writeCmd := execCommand("tee", configPath)
	writeCmd.Stdin = strings.NewReader(configContent)
	writeCmd.Stdout = nil
	if output, err := writeCmd.CombinedOutput(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v (%s)", err, string(output)),
		}
	}
	_ = execCommand("chmod", "600", configPath).Run()

	// Start interface with new config using the right userspace tool.
	upArgs := []string{"up", interfaceName}
	if err := security.ValidateArguments(upArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand(variant.QuickBinary(), upArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// ROLLBACK: Restore backup config and try to bring interface
		// back up with the SAME variant we just used (the rollback
		// state matches the backup file we just restored).
		logger.Error("Failed to start interface %s (%s) with new config: %v - %s", interfaceName, variant, err, string(output))
		logger.Info("Attempting rollback to pre-update config for %s", interfaceName)
		_ = execCommand("cp", "-f", backupPath, configPath).Run()
		// #nosec G204 -- arguments validated above
		rollbackCmd := execCommand(variant.QuickBinary(), "up", interfaceName)
		if rollbackOut, rollbackErr := rollbackCmd.CombinedOutput(); rollbackErr != nil {
			logger.Error("Rollback also failed for %s: %v - %s", interfaceName, rollbackErr, string(rollbackOut))
		} else {
			logger.Info("Rollback successful — %s restored to previous config", interfaceName)
		}
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface with new config (rolled back): %v - %s", err, string(output)),
		}
	}

	logger.Info("Interface %s up via %s (variant=%s)", interfaceName, variant.QuickBinary(), variant)

	// Safety-net: ensure routing table 100 has a route for this interface's
	// subnet. The conf's PostUp normally adds this for overlay_clients role,
	// but the role-aware PostUp generator can be bypassed (e.g. legacy
	// fallback path when a partial PUT lacks role/mode in req body). Without
	// this route, dnsmasq replies from the gateway's source-routed local IP
	// take eth1 instead of the WG interface → asymmetric routing → client
	// DNS timeouts even though queries arrive at port 53. Idempotent — adds
	// missing routes for ALL VPN subnets, skips ones already present.
	w.ensureVPNSubnetRoutesInTable100()

	// Cleanup backup on success
	_ = execCommand("rm", "-f", backupPath).Run()

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s updated and restarted", interfaceName),
	}
}

// ============================================================================
// PEER MANAGEMENT
// ============================================================================

// addWireguardPeer adds a peer to existing WireGuard interface
func (w *WebSocketAgent) addWireguardPeer(args map[string]interface{}) *CommandResult {
	// Validate wg command
	if err := security.ValidateCommand("wg"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}

	interfaceName := getInterfaceNameFromArgs(args)
	publicKey, _ := args["public_key"].(string)
	allowedIPs, _ := args["allowed_ips"].(string)
	endpoint, _ := args["endpoint"].(string)

	if interfaceName == "" || publicKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface and public_key required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Build wg command
	cmdArgs := []string{"set", interfaceName, "peer", publicKey}

	if allowedIPs != "" {
		cmdArgs = append(cmdArgs, "allowed-ips", allowedIPs)
	}

	if endpoint != "" {
		cmdArgs = append(cmdArgs, "endpoint", endpoint)
	}

	// Validate command and arguments
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}
	if err := security.ValidateCommand("wg"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("wg validation failed: %v", err),
		}
	}

	// Prepend "wg" to args for sudo execution
	fullArgs := append([]string{"wg"}, cmdArgs...)
	if err := security.ValidateArguments(fullArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}

	// wg cannot access an AmneziaWG interface; awg takes the same arguments.
	err := execCommand("wg", cmdArgs...).Run()                     // #nosec G204 -- arguments validated by security.ValidateArguments
	if err != nil && execCommand("awg", cmdArgs...).Run() == nil { // #nosec G204 -- same validated arguments
		err = nil
	}
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to add peer: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s added to interface %s", publicKey[:12]+"...", interfaceName),
	}
}

// removeWireguardPeer removes a peer from WireGuard interface
func (w *WebSocketAgent) removeWireguardPeer(args map[string]interface{}) *CommandResult {
	interfaceName := getInterfaceNameFromArgs(args)
	publicKey, _ := args["public_key"].(string)

	if interfaceName == "" || publicKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface and public_key required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Variant-aware conf path + tooling. AWG interfaces live under
	// /etc/amnezia/amneziawg/ and are reconfigured with awg-quick / awg,
	// not wg-quick / wg — using the vanilla path/tool removes the peer
	// from the wrong file and the running awg interface never loses it
	// (issue #10 delete failure on obfuscated interfaces). The gateway
	// sends obfuscation_enabled; older gateways omit it (zero-value false
	// -> historical /etc/wireguard/ behaviour). Symmetric with
	// addPeerToInterface.
	obfuscationEnabled, _ := args["obfuscation_enabled"].(bool)
	variant := VariantFromObfuscationEnabled(obfuscationEnabled)

	// STEP 1: Remove peer from config file
	configPath := variant.ConfigPath(interfaceName)
	defer lockInterfaceConf(interfaceName)()
	originalContent, err := readConfigFile(configPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read config: %v", err),
		}
	}

	// Remove peer section from config
	newContent, found := removePeerFromConfig(originalContent, publicKey)
	if !found {
		logger.Warning("Peer %s not found in config file %s", publicKey[:12], configPath)
	}
	if err := writeConfigFile(configPath, newContent); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}

	// STEP 2: Reconcile the running interface to the new conf via the
	// variant-matching tool — wg-quick strip + wg syncconf for vanilla WG,
	// awg-quick strip + awg syncconf for AmneziaWG. Same mechanism the add
	// path (addPeerToInterface) uses, so peer add and remove behave
	// symmetrically on obfuscated interfaces. syncconf reconciles the live
	// peer set to the (peer-removed) conf, so the dropped peer leaves the
	// running interface too.
	if err := syncVariantConfig(variant, interfaceName); err != nil {
		errStr := err.Error()
		// Interface not currently up: the conf file was already updated,
		// so the peer is gone and will stay gone on next bring-up. Treat
		// as success (matches the historical wg-set "No such device" path).
		if strings.Contains(errStr, "No such device") ||
			strings.Contains(errStr, "does not exist") ||
			strings.Contains(errStr, "Unable to access interface") {
			logger.Info("Interface %s not running - peer %s removed from %s config file only", interfaceName, publicKey[:12], variant)
			return &CommandResult{
				Success: true,
				Result:  fmt.Sprintf("Peer %s removed from config file (interface %s not running)", publicKey[:12]+"...", interfaceName),
			}
		}
		// Real failure - roll the conf back so DB and agent stay consistent.
		logger.Error("Failed to sync %s after removing peer %s from interface %s: %v", variant, publicKey[:12], interfaceName, err)
		rollbackConfig(configPath, originalContent)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to remove peer from running interface: %v", err),
		}
	}

	_ = syncPeerRoutes(interfaceName, originalContent, newContent) // only removes routes

	logger.Info("Successfully removed peer %s from interface %s (config + running, variant=%s)", publicKey[:12], interfaceName, variant)

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s removed from interface %s (config + running)", publicKey[:12]+"...", interfaceName),
	}
}

// ============================================================================
// INTERFACE LIFECYCLE MANAGEMENT
// ============================================================================

// restartWireguardInterface restarts a WireGuard interface
func (w *WebSocketAgent) restartWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName := getInterfaceNameFromArgs(args)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// AmneziaWG interfaces are managed by awg-quick, vanilla WireGuard by
	// wg-quick. The discriminant comes from the gateway via the
	// obfuscation_enabled arg — the same contract updateWireguardConfig
	// and the autostart handler already use. Default false maps to
	// wg-quick, preserving legacy behaviour for vanilla interfaces.
	obfuscationEnabled, _ := args["obfuscation_enabled"].(bool)
	variant := VariantFromObfuscationEnabled(obfuscationEnabled)
	quick := variant.QuickBinary()

	// Stop interface (ignore errors if already stopped)
	if err := security.ValidateCommand(quick); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	downArgs := []string{"down", interfaceName}
	if err := security.ValidateArguments(downArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd := execCommand(quick, downArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	_ = cmd.Run()                          // Ignore error - interface might already be down

	// Wait a moment to ensure clean shutdown
	time.Sleep(500 * time.Millisecond)

	// Start interface - this is the critical operation
	if err := security.ValidateCommand(quick); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	upArgs := []string{"up", interfaceName}
	if err := security.ValidateArguments(upArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd = execCommand(quick, upArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface via %s: %v - %s", quick, err, string(output)),
		}
	}

	logger.Info("Interface %s restarted via %s (variant=%s)", interfaceName, quick, variant)
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s restarted (variant=%s)", interfaceName, variant),
	}
}

// startWireguardInterface starts a WireGuard interface
func (w *WebSocketAgent) startWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName := getInterfaceNameFromArgs(args)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// AmneziaWG interfaces are started by awg-quick from their own conf
	// directory, vanilla WireGuard by wg-quick. See variantForInterfaceCommand.
	variant := variantForInterfaceCommand(args, interfaceName)
	quick := variant.QuickBinary()

	// Start interface
	// Validate command and arguments
	if err := security.ValidateCommand(quick); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	upArgs := []string{"up", interfaceName}
	if err := security.ValidateArguments(upArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	// SAFETY GUARD: refuse to bring up on the HOST any config that installs a host
	// default route. Overlay exit configs carry `PostUp = ip route replace default
	// dev <iface>`, which is only safe inside a namespace; on the host it replaces
	// the main-table default and severs all connectivity (SSH + gateway). Overlay
	// exits MUST come up via the namespace path (`ip netns exec ns-<x> wg-quick up`).
	if data, derr := readFileWithSudo(variant.ConfigPath(interfaceName)); derr == nil {
		c := string(data)
		if strings.Contains(c, "route replace default") || strings.Contains(c, "route add default") {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("refusing host %s up %s: its config installs a host default route (must run inside a namespace, else it hijacks the host default)", quick, interfaceName),
			}
		}
	}

	// The tool's own output is the only place the reason is stated ("Unknown
	// device type", "does not exist", ...), so it travels with the error.
	cmd := execCommand(quick, upArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if output, err := cmd.CombinedOutput(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface via %s: %v - %s", quick, err, strings.TrimSpace(string(output))),
		}
	}

	logger.Info("Interface %s started via %s (variant=%s)", interfaceName, quick, variant)
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s started (variant=%s)", interfaceName, variant),
	}
}

// stopWireguardInterface stops a WireGuard interface
func (w *WebSocketAgent) stopWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName := getInterfaceNameFromArgs(args)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Same variant selection as startWireguardInterface.
	variant := variantForInterfaceCommand(args, interfaceName)
	quick := variant.QuickBinary()

	// Stop interface
	// Validate command and arguments
	if err := security.ValidateCommand(quick); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("command validation failed: %v", err),
		}
	}
	downArgs := []string{"down", interfaceName}
	if err := security.ValidateArguments(downArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	cmd := execCommand(quick, downArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if output, err := cmd.CombinedOutput(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to stop interface via %s: %v - %s", quick, err, strings.TrimSpace(string(output))),
		}
	}

	logger.Info("Interface %s stopped via %s (variant=%s)", interfaceName, quick, variant)
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s stopped (variant=%s)", interfaceName, variant),
	}
}

// deleteWireguardInterface stops and removes a WireGuard interface including its config file
func (w *WebSocketAgent) deleteWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName := getInterfaceNameFromArgs(args)

	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid interface name: %v", err),
		}
	}

	// Tear down BOTH variants. The gateway's delete carries only the name, and
	// this used to handle plain WireGuard only: an AmneziaWG interface kept
	// running (awg-quick, /etc/amnezia/amneziawg/<n>.conf, awg-quick@<n>
	// enabled) and came back after a reboot, while its row was gone.
	downArgs := []string{"down", interfaceName}
	if err := security.ValidateArguments(downArgs); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("argument validation failed: %v", err),
		}
	}
	configPaths := make([]string, 0, len(AllVariants()))
	for _, v := range AllVariants() {
		if err := security.ValidateCommand(v.QuickBinary()); err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("command validation failed: %v", err),
			}
		}
		cmd := execCommand(v.QuickBinary(), downArgs...) // #nosec G204 -- arguments validated
		_ = cmd.Run()                                    // Ignore error - interface might be down or of the other variant
		configPaths = append(configPaths, v.ConfigPath(interfaceName))
	}

	// Remove the config files of both variants (missing files are fine).
	// /etc/wireguard and /etc/amnezia are root-owned; the agent normally runs
	// as an unprivileged sudo user, so os.Remove would fail.
	if err := removeFilesWithSudo(configPaths...); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to remove config file: %v", err),
		}
	}

	// Disable both systemd units (ignore errors if a unit doesn't exist).
	for _, v := range AllVariants() {
		disableCmd := execCommand("systemctl", "disable", fmt.Sprintf("%s@%s", v.QuickBinary(), interfaceName)) // #nosec G204
		_ = disableCmd.Run()
	}

	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s deleted (stopped and config removed)", interfaceName),
	}
}
