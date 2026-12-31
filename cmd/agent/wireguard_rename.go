package main

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// renameWireguardInterfaceCommand renames a WireGuard or AmneziaWG interface
// on this host: the old interface is brought down and its unit disabled, the
// conf is moved to the new name, and the interface is brought up (and its
// unit enabled) under the new name. Any failure rolls back to the old name.
//
// Args: old_name, new_name.
func (w *WebSocketAgent) renameWireguardInterfaceCommand(args map[string]interface{}) *CommandResult {
	oldName, _ := args["old_name"].(string)
	newName, _ := args["new_name"].(string)
	if oldName == "" || newName == "" || oldName == newName {
		return &CommandResult{Success: false, Error: "old_name and a different new_name are required"}
	}
	for _, n := range []string{oldName, newName} {
		if err := security.ValidateInterface(n); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("invalid interface name %q: %v", n, err)}
		}
	}

	defer lockInterfaceConf(oldName)()

	// Which variant holds the interface (wg-quick or awg-quick)?
	var variant InterfaceVariant
	found := false
	for _, v := range AllVariants() {
		if fileExistsWithSudo(v.ConfigPath(oldName)) {
			variant, found = v, true
			break
		}
	}
	if !found {
		return &CommandResult{Success: false, Error: fmt.Sprintf("no WireGuard/AmneziaWG config for %s on this host", oldName)}
	}
	if fileExistsWithSudo(variant.ConfigPath(newName)) {
		return &CommandResult{Success: false, Error: fmt.Sprintf("a config for %s already exists on this host", newName)}
	}

	oldUnit := variant.QuickBinary() + "@" + oldName
	newUnit := variant.QuickBinary() + "@" + newName
	wasEnabled := wireguardUnitEnabled(oldUnit)
	wasUp := wireguardLinkExists(oldName)
	oldPath, newPath := variant.ConfigPath(oldName), variant.ConfigPath(newName)

	logger.Info("WireGuard: renaming %s -> %s (%s, enabled=%v, up=%v)", oldName, newName, variant.QuickBinary(), wasEnabled, wasUp)

	rollback := func(stage string, cause error) *CommandResult {
		logger.Error("WireGuard: rename %s -> %s failed at %s: %v; rolling back", oldName, newName, stage, cause)
		_ = execCommand(variant.QuickBinary(), "down", newName).Run() // #nosec G204 -- names validated
		if fileExistsWithSudo(newPath) && !fileExistsWithSudo(oldPath) {
			_ = execCommand("mv", "-f", newPath, oldPath).Run() // #nosec G204 -- agent-built paths
		}
		_ = execCommand("systemctl", "disable", newUnit).Run() // #nosec G204
		if wasUp {
			_ = execCommand(variant.QuickBinary(), "up", oldName).Run() // #nosec G204
		}
		if wasEnabled {
			_ = execCommand("systemctl", "enable", oldUnit).Run() // #nosec G204
		}
		return &CommandResult{Success: false, Error: fmt.Sprintf("rename failed at %s (rolled back): %v", stage, cause)}
	}

	if wasUp {
		if out, err := execCommand(variant.QuickBinary(), "down", oldName).CombinedOutput(); err != nil { // #nosec G204
			return rollback("down", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out))))
		}
	}
	if wasEnabled {
		_ = execCommand("systemctl", "disable", oldUnit).Run() // #nosec G204
	}
	if out, err := execCommand("mv", "-f", oldPath, newPath).CombinedOutput(); err != nil { // #nosec G204
		return rollback("move config", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out))))
	}
	if wasUp {
		if out, err := execCommand(variant.QuickBinary(), "up", newName).CombinedOutput(); err != nil { // #nosec G204
			return rollback("up", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out))))
		}
	}
	if wasEnabled {
		if out, err := execCommand("systemctl", "enable", newUnit).CombinedOutput(); err != nil { // #nosec G204
			return rollback("enable", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out))))
		}
	}

	logger.Info("WireGuard: renamed %s -> %s", oldName, newName)
	return &CommandResult{Success: true, Result: map[string]interface{}{
		"old_name": oldName, "new_name": newName, "variant": variant.QuickBinary(),
		"enabled": wasEnabled, "up": wasUp,
	}}
}

// wireguardUnitEnabled reports whether a systemd unit is enabled.
func wireguardUnitEnabled(unit string) bool {
	out, _ := execCommand("systemctl", "is-enabled", unit).Output() // #nosec G204
	return strings.TrimSpace(string(out)) == "enabled"
}

// wireguardLinkExists reports whether a network link of that name exists.
func wireguardLinkExists(name string) bool {
	return execCommand("ip", "link", "show", name).Run() == nil // #nosec G204
}
