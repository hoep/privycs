package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// IPsec interfaces: stop that lasts, and autostart that the site applies.
//
// strongSwan loads every file matching conf.d/*.conf when it starts, and every
// `swanctl --load-all` (the agent runs it from many places) replaces the set of
// loaded connections with exactly those files. So an interface that was only
// unloaded came back with the next --load-all or reboot, and the console's
// autostart switch, stored only in the database, changed nothing.
//
// The state now lives in the file name:
//   <name>.conf      loaded
//   <name>.conf.off  defined, not loaded (strongSwan does not include it)
// Stop renames to .off, start renames back. Which interfaces must not start
// with the system is listed in ipsecAutostartOffList; a script that strongSwan
// runs before its first start after a boot sets each interface's file to its
// autostart, as wg-quick@ units do for WireGuard.

const (
	ipsecConfSuffix       = ".conf"
	ipsecOffSuffix        = ".conf.off"
	ipsecAutostartOffList = "/etc/swanctl/privycs-autostart-off"
	ipsecBootScriptPath   = "/etc/swanctl/privycs-boot-autostart.sh"
	ipsecBootDropInDir    = "/etc/systemd/system/strongswan.service.d"
	ipsecBootDropInPath   = ipsecBootDropInDir + "/privycs-autostart.conf"
)

// ipsecBootScript runs once per boot (the marker lives in /run, which a boot
// empties) before strongSwan loads conf.d: interfaces with autostart on are
// loaded, the ones on the off list are not. Restarting strongSwan later in
// the same boot keeps whatever was started or stopped by hand.
const ipsecBootScript = `#!/bin/sh
# Written by the Privycs agent. Sets each IPsec interface to its autostart
# before strongSwan's first start after a boot.
marker=/run/privycs-ipsec-boot-applied
[ -e "$marker" ] && exit 0
touch "$marker"
d=/etc/swanctl/conf.d
list=/etc/swanctl/privycs-autostart-off
for f in "$d"/*.conf.off; do
  [ -e "$f" ] || continue
  n=$(basename "$f" .conf.off)
  grep -qxF "$n" "$list" 2>/dev/null || mv -f "$f" "$d/$n.conf"
done
if [ -f "$list" ]; then
  while IFS= read -r n; do
    [ -n "$n" ] && [ -f "$d/$n.conf" ] && mv -f "$d/$n.conf" "$d/$n.conf.off"
  done < "$list"
fi
exit 0
`

const ipsecBootDropIn = `[Service]
ExecStartPre=-/bin/sh ` + ipsecBootScriptPath + `
`

func ipsecConfPath(name string) string {
	return filepath.Join(SwanctlConfigDir, sanitizeConfigName(name)+ipsecConfSuffix)
}

func ipsecOffPath(name string) string {
	return filepath.Join(SwanctlConfigDir, sanitizeConfigName(name)+ipsecOffSuffix)
}

// ipsecInterfaceConfigPath is the interface's config file as it is now:
// .conf when loaded, .conf.off when stopped, .conf when it does not exist yet.
func ipsecInterfaceConfigPath(name string) string {
	if !fileExists(ipsecConfPath(name)) && fileExists(ipsecOffPath(name)) {
		return ipsecOffPath(name)
	}
	return ipsecConfPath(name)
}

// ipsecInterfaceStopped reports whether the interface's config is parked.
func ipsecInterfaceStopped(name string) bool {
	return ipsecInterfaceConfigPath(name) == ipsecOffPath(name)
}

// activateIPSecConfig makes a stopped interface's config loadable again.
func activateIPSecConfig(name string) error {
	if !ipsecInterfaceStopped(name) {
		return nil
	}
	if out, err := execCommand("mv", "-f", ipsecOffPath(name), ipsecConfPath(name)).CombinedOutput(); err != nil {
		return fmt.Errorf("activate %s: %v - %s", name, err, string(out))
	}
	return nil
}

// deactivateIPSecConfig parks a loaded interface's config so that no later
// --load-all or reboot loads it again.
func deactivateIPSecConfig(name string) error {
	if !fileExists(ipsecConfPath(name)) {
		return nil
	}
	if out, err := execCommand("mv", "-f", ipsecConfPath(name), ipsecOffPath(name)).CombinedOutput(); err != nil {
		return fmt.Errorf("deactivate %s: %v - %s", name, err, string(out))
	}
	return nil
}

// readIPSecAutostartOff returns the names on the autostart off list.
func readIPSecAutostartOff() []string {
	raw, err := os.ReadFile(ipsecAutostartOffList)
	if err != nil {
		return nil
	}
	var names []string
	for _, l := range strings.Split(string(raw), "\n") {
		if n := strings.TrimSpace(l); n != "" {
			names = append(names, n)
		}
	}
	return names
}

// withAutostart returns the off list with name added (autostart off) or
// removed (autostart on), sorted and without duplicates.
func withAutostart(list []string, name string, autostart bool) []string {
	set := map[string]bool{}
	for _, n := range list {
		set[n] = true
	}
	if autostart {
		delete(set, name)
	} else {
		set[name] = true
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// setIPSecAutostart records whether the interface starts with the system. It
// does not start or stop it now.
func setIPSecAutostart(name string, autostart bool) error {
	if testing.Testing() {
		return fmt.Errorf("refusing to change %s from a test", ipsecAutostartOffList)
	}
	safe := sanitizeConfigName(name)
	names := withAutostart(readIPSecAutostartOff(), safe, autostart)
	content := strings.Join(names, "\n")
	if content != "" {
		content += "\n"
	}
	if err := writeFileWithSudo(ipsecAutostartOffList, []byte(content), 0644); err != nil {
		return fmt.Errorf("write %s: %w", ipsecAutostartOffList, err)
	}
	return ensureIPSecBootHook()
}

// ensureIPSecBootHook installs the boot script and strongSwan drop-in when
// strongSwan is present. Idempotent; reloads systemd only after a change.
func ensureIPSecBootHook() error {
	if testing.Testing() || !fileExists("/etc/swanctl") {
		return nil
	}
	changed := false
	for _, f := range []struct {
		path    string
		content string
		mode    os.FileMode
	}{
		{ipsecBootScriptPath, ipsecBootScript, 0755},
		{ipsecBootDropInPath, ipsecBootDropIn, 0644},
	} {
		if cur, err := os.ReadFile(f.path); err == nil && bytes.Equal(cur, []byte(f.content)) {
			continue
		}
		if err := mkdirWithSudo(filepath.Dir(f.path), 0755); err != nil {
			return fmt.Errorf("create %s: %w", filepath.Dir(f.path), err)
		}
		if err := writeFileWithSudo(f.path, []byte(f.content), f.mode); err != nil {
			return fmt.Errorf("write %s: %w", f.path, err)
		}
		changed = true
	}
	if changed {
		if out, err := execCommand("systemctl", "daemon-reload").CombinedOutput(); err != nil {
			return fmt.Errorf("systemctl daemon-reload: %v - %s", err, string(out))
		}
		logger.Info("IPSec: boot autostart hook installed for strongSwan")
	}
	return nil
}

// ipsecSetAutostartCommand handles ipsec_set_autostart.
func (w *WebSocketAgent) ipsecSetAutostartCommand(args map[string]interface{}) *CommandResult {
	name, _ := args["interface_name"].(string)
	autostart, ok := args["autostart"].(bool)
	if name == "" || !ok {
		return &CommandResult{Success: false, Error: "interface_name and autostart (boolean) are required"}
	}
	if err := setIPSecAutostart(name, autostart); err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}
	logger.Info("IPSec: %s autostart set to %v", name, autostart)
	return &CommandResult{Success: true, Result: map[string]interface{}{"interface_name": name, "autostart": autostart}}
}

// ipsecOffListHas reports whether name is on the autostart off-list.
func ipsecOffListHas(name string) bool {
	safe := sanitizeConfigName(name)
	for _, n := range readIPSecAutostartOff() {
		if n == safe {
			return true
		}
	}
	return false
}
