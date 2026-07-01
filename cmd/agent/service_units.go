package main

import "strings"

// firstAvailableUnit returns the first systemd unit (by base name, ".service"
// assumed) from candidates that actually exists on this host, or the last
// candidate as a fallback when none are found.
//
// It lets service management stay distro-agnostic without hardcoding Debian
// names: e.g. strongswan (RHEL / modern Debian) vs strongswan-starter (legacy
// Debian), or sshd (RHEL) vs ssh (Debian). The lookup is read-only
// (list-unit-files) so it needs no privileges and never mutates state.
func firstAvailableUnit(candidates ...string) string {
	for _, name := range candidates {
		if unitExists(name) {
			return name
		}
	}
	if len(candidates) > 0 {
		return candidates[len(candidates)-1]
	}
	return ""
}

// unitExists reports whether a systemd unit file (".service" assumed when no
// suffix is given) is present on this host. Read-only, no privileges needed.
func unitExists(name string) bool {
	unit := name
	if !strings.Contains(unit, ".") {
		unit += ".service"
	}
	// list-unit-files prints matching unit files (any enable state); "0 unit
	// files listed." when there is no match. Match on the unit name to be sure.
	out, err := runCommand("systemctl", "list-unit-files", unit)
	return err == nil && strings.Contains(out, unit)
}
