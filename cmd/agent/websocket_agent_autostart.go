package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// INTERFACE AUTOSTART COMMANDS
// ============================================================================
//
// This file implements commands for enabling/disabling interface autostart
// on system boot. For regular interfaces, it uses systemd (wg-quick@interface).
// For overlay providers, it manages namespace autostart state.

// setInterfaceAutostartCommand enables or disables systemd autostart for a regular interface
func (w *WebSocketAgent) setInterfaceAutostartCommand(args map[string]interface{}) *CommandResult {
	interfaceName, ok := args["interface_name"].(string)
	if !ok || interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name is required",
		}
	}

	autostart, ok := args["autostart"].(bool)
	if !ok {
		return &CommandResult{
			Success: false,
			Error:   "autostart (boolean) is required",
		}
	}

	// Variant-aware unit name. Older gateway callers that pre-date AWG
	// support omit obfuscation_enabled; defaulting to false maps to
	// wg-quick@ which is the only correct option for the legacy path.
	obfuscationEnabled, _ := args["obfuscation_enabled"].(bool)
	variant := VariantFromObfuscationEnabled(obfuscationEnabled)
	unitName := variant.SystemdUnitName(interfaceName)

	logger.Info("Setting autostart=%v for interface %s (variant=%s, unit=%s)", autostart, interfaceName, variant, unitName)

	var cmd *exec.Cmd
	var action string

	// Defensive: when toggling on, also disable the OTHER variant's
	// unit if it happens to be enabled (e.g. operator just switched
	// obfuscation on). systemd has no problem disabling a non-enabled
	// unit, so this is a cheap idempotency guarantee.
	if autostart {
		for _, v := range AllVariants() {
			if v == variant {
				continue
			}
			otherUnit := v.SystemdUnitName(interfaceName)
			// #nosec G204 -- unit name composed from validated interfaceName + constant template
			_ = execCommand("systemctl", "disable", otherUnit).Run()
		}
		action = "enable"
		// #nosec G204 -- interface name validated from database and sanitized
		cmd = execCommand("systemctl", "enable", unitName)
	} else {
		action = "disable"
		// #nosec G204 -- interface name validated from database and sanitized
		cmd = execCommand("systemctl", "disable", unitName)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("Failed to %s %s: %v, output: %s", action, unitName, err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to %s autostart: %s", action, string(output)),
		}
	}

	// Verify the service state
	// #nosec G204 -- interface name validated from database and sanitized
	checkCmd := execCommand("systemctl", "is-enabled", unitName)
	checkOutput, _ := checkCmd.CombinedOutput()
	isEnabled := strings.TrimSpace(string(checkOutput)) == "enabled"

	logger.Info("Successfully %sd autostart for interface %s (variant=%s, verified: is_enabled=%v)", action, interfaceName, variant, isEnabled)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":  interfaceName,
			"autostart":       autostart,
			"systemd_enabled": isEnabled,
			"action":          action,
		},
	}
}

// setOverlayAutostartCommand enables or disables autostart for all namespace peers of an overlay interface
func (w *WebSocketAgent) setOverlayAutostartCommand(args map[string]interface{}) *CommandResult {
	interfaceIDFloat, ok := args["interface_id"].(float64)
	if !ok {
		return &CommandResult{
			Success: false,
			Error:   "interface_id is required",
		}
	}
	interfaceID := int(interfaceIDFloat)

	autostart, ok := args["autostart"].(bool)
	if !ok {
		return &CommandResult{
			Success: false,
			Error:   "autostart (boolean) is required",
		}
	}

	logger.Info("Setting overlay autostart=%v for interface_id=%d", autostart, interfaceID)

	// Update local overlay state
	if w.overlayState == nil {
		return &CommandResult{
			Success: false,
			Error:   "Overlay state not initialized",
		}
	}

	// Get all namespaces for this interface and update their autostart flag
	updatedCount := 0
	for _, entry := range w.overlayState.GetAllNamespaces() {
		if entry.InterfaceID == interfaceID {
			entry.Autostart = autostart
			updatedCount++
			logger.Info("Updated autostart=%v for namespace %s", autostart, entry.PeerName)
		}
	}

	// Save state to disk
	if err := w.overlayState.Save(); err != nil {
		logger.Error("Failed to save overlay state: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to save state: %v", err),
		}
	}

	logger.Info("Successfully set overlay autostart=%v for %d namespaces", autostart, updatedCount)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_id":       interfaceID,
			"autostart":          autostart,
			"namespaces_updated": updatedCount,
		},
	}
}

// GetAutostartInterfaces returns all interfaces that should autostart on boot.
// This is called during agent startup to restore interface state. Walks
// both wg-quick@*.service AND awg-quick@*.service so AmneziaWG interfaces
// are returned alongside vanilla WireGuard ones — the agent does not care
// which variant a given interface uses, only its name.
// systemdWantsRoot is where `systemctl enable` records an enabled unit. A var so
// tests can point it at a temporary tree; production never reassigns it.
var systemdWantsRoot = "/etc/systemd/system"

// GetAutostartInterfaces lists the interfaces whose wg-quick@/awg-quick@ instance
// is enabled in systemd, by reading the symlinks `systemctl enable` creates.
//
// WHY NOT `systemctl list-unit-files`, WHICH THIS USED TO DO: that command lists
// unit FILES, and an enabled template INSTANCE is not a file. The only file is the
// template `wg-quick@.service`, whose state is "indirect" -- so
// `list-unit-files 'wg-quick@*.service' --state=enabled` matched nothing, returned
// success, and this function handed back an EMPTY LIST ON EVERY HOST. Verified on
// systemd 257 with seven enabled instances present.
//
// The consequence was not cosmetic. StartAutostartInterfaces iterates this list, so
// the entire boot-autostart recovery could never start anything -- it ran, found
// nothing, and said nothing. On 2026-09-16 the site2site host booted without wg0:
// the recovery logged "checking interfaces systemd should have started" at boot+60s
// and produced no further line, and seven site tunnels stayed down for 12 minutes
// until the interface was brought up by hand. The interface was enabled the whole
// time (`systemd_enabled = true` in the gateway's own inventory, reported by
// IsSystemdEnabled, which probes ONE instance at a time and therefore always
// worked). Discovery was the only broken half.
//
// `systemctl list-units --all` would also see instances, but only LOADED ones, and
// its first column shifts by one field for a failed unit (the leading "●" bullet) --
// the same silent-misparse shape as the bug being fixed. A symlink under
// <target>.wants IS the definition of an enabled instance, needs no runtime state,
// and cannot be mis-tokenised.
//
// An empty result is now logged. The old silence is what let this sit unnoticed: a
// mechanism that reports nothing looks identical whether it found nothing to do or
// cannot see anything at all.
func (w *WebSocketAgent) GetAutostartInterfaces() ([]string, error) {
	seen := make(map[string]struct{})
	interfaces := make([]string, 0)

	for _, v := range AllVariants() {
		prefix := strings.TrimSuffix(v.SystemdUnitGlob(), "*.service") // "wg-quick@" or "awg-quick@"
		pattern := filepath.Join(systemdWantsRoot, "*.wants", prefix+"*.service")

		matches, err := filepath.Glob(pattern)
		if err != nil {
			// Only a malformed pattern can fail here, and the pattern is built
			// from constants -- but report it rather than return a silent empty.
			logger.Warning("Autostart discovery: bad glob %q: %v", pattern, err)
			continue
		}

		for _, match := range matches {
			name := strings.TrimSuffix(filepath.Base(match), ".service")
			name = strings.TrimPrefix(name, prefix)
			if name == "" {
				continue // the bare template symlink, not an instance
			}
			if _, dup := seen[name]; dup {
				// Same iface enabled under both variants — pathological state,
				// but tolerate by taking the first.
				continue
			}
			seen[name] = struct{}{}
			interfaces = append(interfaces, name)
		}
	}

	// Deterministic order, so logs and any downstream comparison are stable.
	sort.Strings(interfaces)

	if len(interfaces) == 0 {
		logger.Info("Autostart discovery: no enabled wg-quick@/awg-quick@ instances found under %s/*.wants",
			systemdWantsRoot)
	} else {
		logger.Debug("Autostart discovery: %d enabled instance(s): %v", len(interfaces), interfaces)
	}

	return interfaces, nil
}

// systemdJobWaitTimeout bounds how long StartAutostartInterfaces defers to a
// systemd job that is still queued for an interface's unit. Sized above the
// 120-second systemd-networkd-wait-online timeout observed on 2026-09-03, which is
// the longest legitimate delay seen on these hosts, plus a margin.
const systemdJobWaitTimeout = 150 * time.Second

// systemdJobPollInterval is how often the queued-job check is repeated. A var so
// tests need not sleep for seconds; production never reassigns it.
var systemdJobPollInterval = 3 * time.Second

// waitForPendingSystemdJob blocks while systemd still has a job queued or running
// for unit, and reports whether such a job existed at all.
//
// `systemctl show -p Job --value <unit>` prints the job id while one is pending and
// nothing when none is. That distinguishes "systemd has not got to this unit yet"
// from "systemd is done with it, successfully or not" -- a distinction
// `is-active` cannot make, because a unit queued behind an unreached target reads
// as plain "inactive", indistinguishable from one systemd will never touch.
//
// Returns false immediately when no job is pending, so the common case costs one
// subprocess.
func waitForPendingSystemdJob(unit string, timeout time.Duration) bool {
	if !systemdJobPending(unit) {
		return false
	}

	logger.Info("Autostart: systemd still has a job queued for %s, waiting up to %s before stepping in",
		unit, timeout)

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		time.Sleep(systemdJobPollInterval)
		if !systemdJobPending(unit) {
			logger.Info("Autostart: systemd finished its job for %s", unit)
			return true
		}
	}

	logger.Warning("Autostart: systemd job for %s still pending after %s, starting the interface anyway",
		unit, timeout)
	return true
}

// systemdJobPending reports whether systemd has a job queued or running for unit.
// An unreadable answer counts as "no job": guessing that one is pending would defer
// the recovery for the full timeout on every host whose systemctl cannot be queried,
// which is the opposite of what the recovery is for.
func systemdJobPending(unit string) bool {
	// #nosec G204 -- unit composed from a constant template plus an iface name
	// taken from systemd's own unit list
	out, err := execCommand("systemctl", "show", "-p", "Job", "--value", unit).CombinedOutput()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) != ""
}

// StartAutostartInterfaces starts all interfaces that have autostart enabled
// This is called during agent startup
func (w *WebSocketAgent) StartAutostartInterfaces() error {
	// Start regular interfaces with systemd autostart
	interfaces, err := w.GetAutostartInterfaces()
	if err != nil {
		logger.Warning("Failed to get autostart interfaces: %v", err)
	} else {
		for _, iface := range interfaces {
			// Check if already running
			// #nosec G204 -- interface name extracted from systemd service list
			checkCmd := execCommand("ip", "link", "show", iface)
			if checkCmd.Run() == nil {
				logger.Info("Interface %s is already running", iface)
				continue
			}

			// Pick the right systemd unit by probing both variants — the unit
			// the operator actually enabled is the one we should start. If
			// neither is enabled (race between disable+enable), default to
			// wg-quick@ as before.
			unit := fmt.Sprintf("wg-quick@%s", iface)
			for _, v := range AllVariants() {
				probe := execCommand("systemctl", "is-enabled", v.SystemdUnitName(iface))
				if out, err := probe.CombinedOutput(); err == nil && strings.TrimSpace(string(out)) == "enabled" {
					unit = v.SystemdUnitName(iface)
					break
				}
			}

			// Do not race systemd. If it still has a job queued for this unit it
			// is going to start the interface itself, and stepping in first
			// leaves its later attempt failing with `wg-quick: "wg0" already
			// exists` -- a working tunnel next to a failed unit, which is exactly
			// the misleading state that sent the 2026-09-03 diagnosis after the
			// wrong end. On that host wg-quick@ started 121 seconds into the boot
			// because systemd-networkd-wait-online sat out its full timeout, so a
			// queued job can legitimately take longer than this recovery waits
			// before looking.
			if waitForPendingSystemdJob(unit, systemdJobWaitTimeout) {
				// The job finished while we waited. If it did its work, there is
				// nothing left to do; if it failed, fall through and start.
				// #nosec G204 -- interface name extracted from systemd unit list
				if execCommand("ip", "link", "show", iface).Run() == nil {
					logger.Info("Interface %s was started by systemd while waiting for its queued job", iface)
					continue
				}
			}

			// Start the interface
			logger.Info("Starting autostart interface: %s (unit=%s)", iface, unit)
			// #nosec G204 -- unit name composed from constant template + iface from systemd list
			startCmd := execCommand("systemctl", "start", unit)
			if output, err := startCmd.CombinedOutput(); err != nil {
				logger.Error("Failed to start %s: %v, output: %s", iface, err, string(output))
			} else {
				logger.Info("Successfully started interface %s via %s", iface, unit)
			}
		}
	}

	// Start overlay namespaces with autostart
	if w.overlayStartup != nil {
		if err := w.overlayStartup.RunStartupSequence(w.ctx); err != nil {
			logger.Error("Failed to run overlay startup sequence: %v", err)
		}
	}

	return nil
}

// IsSystemdEnabled returns true if either wg-quick@<iface> or
// awg-quick@<iface> is enabled in systemd. We probe both because the
// caller doesn't always know the variant — checking only wg-quick@ would
// report AmneziaWG interfaces as disabled even when their awg-quick@ unit
// is enabled.
func IsSystemdEnabled(interfaceName string) bool {
	for _, v := range AllVariants() {
		// #nosec G204 -- unit composed from constant template + validated iface
		cmd := execCommand("systemctl", "is-enabled", v.SystemdUnitName(interfaceName))
		if output, err := cmd.CombinedOutput(); err == nil &&
			strings.TrimSpace(string(output)) == "enabled" {
			return true
		}
	}
	return false
}

// requestAutostartOverlayPeers requests the list of autostart overlay peers from gateway
func (w *WebSocketAgent) requestAutostartOverlayPeers() {
	// Brief delay to ensure connection is stable
	time.Sleep(500 * time.Millisecond)

	logger.Info("Requesting autostart overlay peers from gateway...")

	msg := GatewayMessage{
		Type:      "get_autostart_overlay_peers",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		RequestID: fmt.Sprintf("autostart-%d", time.Now().UnixNano()),
		Data:      map[string]interface{}{},
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to request autostart overlay peers: %v", err)
	}
}

// handleAutostartOverlayPeersResponse handles the response with autostart peers
func (w *WebSocketAgent) handleAutostartOverlayPeersResponse(msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	if !success {
		errMsg, _ := msg.Data["error"].(string)
		logger.Error("Failed to get autostart overlay peers: %s", errMsg)
		return
	}

	peersRaw, ok := msg.Data["peers"].([]interface{})
	if !ok {
		logger.Warning("No peers in autostart response")
		return
	}

	count := len(peersRaw)
	if count == 0 {
		logger.Info("No autostart overlay peers to activate")
		return
	}

	logger.Info("Received %d autostart overlay peers, activating namespaces in parallel...", count)

	// Activate all peers in parallel using goroutines
	var wg sync.WaitGroup
	successCount := 0
	failCount := 0
	var countMu sync.Mutex

	for _, peerRaw := range peersRaw {
		peer, ok := peerRaw.(map[string]interface{})
		if !ok {
			continue
		}

		peerName, _ := peer["peer_name"].(string)
		peerIDFloat, _ := peer["peer_id"].(float64)
		interfaceIDFloat, _ := peer["interface_id"].(float64)
		peerID := int(peerIDFloat)
		interfaceID := int(interfaceIDFloat)

		if peerName == "" || peerID == 0 {
			continue
		}

		wg.Add(1)
		go func(peerName string, peerID, interfaceID int) {
			defer wg.Done()

			// Read config from /etc/wireguard/{peerName}.conf — overlay
			// namespace peers are vanilla-WG even when host parents run
			// AWG, but fall back to /etc/amnezia/amneziawg/ so AWG-only
			// edge cases don't silently skip autostart.
			configPath := fmt.Sprintf("/etc/wireguard/%s.conf", peerName)
			// #nosec G204 -- peer name validated from database and sanitized
			configBytes, err := execCommand("cat", configPath).Output()
			if err != nil {
				awgPath := fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", peerName)
				if awgBytes, awgErr := execCommand("cat", awgPath).Output(); awgErr == nil {
					configBytes = awgBytes
					err = nil
				}
			}
			if err != nil {
				logger.Error("Failed to read config for %s: %v", peerName, err)
				countMu.Lock()
				failCount++
				countMu.Unlock()
				return
			}

			args := map[string]interface{}{
				"peer_name":      peerName,
				"peer_id":        float64(peerID),
				"interface_id":   float64(interfaceID),
				"config_content": string(configBytes),
				"autostart":      true,
			}
			result := w.overlayNamespaceActivateCommand(args)

			countMu.Lock()
			if result.Success {
				successCount++
				logger.Info("Activated namespace for %s", peerName)
			} else {
				failCount++
				logger.Error("Failed to activate %s: %s", peerName, result.Error)
			}
			countMu.Unlock()
		}(peerName, peerID, interfaceID)
	}

	wg.Wait()
	logger.Info("Autostart completed: %d success, %d failed", successCount, failCount)
}
