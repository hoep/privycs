package main

import (
	"fmt"
	"path/filepath"
)

// ============================================================================
// AMNEZIAWG PATH AND SYSTEMD UNIT HELPERS
// ============================================================================
//
// AmneziaWG and vanilla WireGuard live in PARALLEL filesystem and systemd
// namespaces. This is mandated by the Amnezia upstream packaging and we
// follow it exactly so that:
//
//   * /etc/wireguard/<name>.conf  → wg-quick@<name>.service
//   * /etc/amnezia/amneziawg/<name>.conf → awg-quick@<name>.service
//
// An interface is in EXACTLY ONE of these locations at any time. When an
// operator toggles obfuscation on or off, the agent must move the conf
// file across the boundary, swap the systemd unit, and restart the
// interface. The helpers below give every call site a single source of
// truth for which path/unit a given InterfaceVariant uses; never hardcode
// "wg-quick@%s" or "/etc/wireguard" anywhere else in the agent.

// InterfaceVariant identifies whether an interface uses vanilla WireGuard
// or AmneziaWG. The discriminant comes from the wireguard_interfaces.
// obfuscation_enabled column delivered by the gateway over WebSocket.
type InterfaceVariant int

const (
	// VariantWireGuard is vanilla WireGuard via wg-quick. This is the
	// default and the only variant that existed prior to AWG support.
	VariantWireGuard InterfaceVariant = iota

	// VariantAmneziaWG is the obfuscated WireGuard fork via awg-quick.
	// Requires the amneziawg kernel module to be loaded on the host.
	VariantAmneziaWG
)

// Filesystem locations — kept exactly as the upstream Amnezia packaging
// expects. Do not change without coordinating with install_amneziawg.sh
// and the AWG userspace tools' compiled-in defaults.
const (
	WireGuardConfigDir = "/etc/wireguard"
	AmneziaWGConfigDir = "/etc/amnezia/amneziawg"
)

// VariantFromObfuscationEnabled converts the boolean column we receive
// from the gateway into the typed enum the rest of the agent uses.
// Centralised so a future "third variant" doesn't fan out conditionals.
func VariantFromObfuscationEnabled(enabled bool) InterfaceVariant {
	if enabled {
		return VariantAmneziaWG
	}
	return VariantWireGuard
}

// variantForInterfaceCommand picks the variant for a start/stop command.
//
// An explicit obfuscation_enabled argument from the gateway wins. Not every
// sender passes it, though: for years the start and stop commands carried only
// the interface name and were hardwired to wg-quick, so an AmneziaWG interface
// could be restarted from the UI but never started or stopped ("exit status
// 1"). When the argument is absent, the location of the interface's conf file
// decides -- the two variants keep their confs in different directories, and
// that is the same fact awg-quick/wg-quick themselves go by. A conf present
// under both directories is ambiguous and keeps the legacy wg-quick behaviour.
func variantForInterfaceCommand(args map[string]interface{}, interfaceName string) InterfaceVariant {
	if enabled, ok := args["obfuscation_enabled"].(bool); ok {
		return VariantFromObfuscationEnabled(enabled)
	}
	if _, err := readFileWithSudo(VariantAmneziaWG.ConfigPath(interfaceName)); err != nil {
		return VariantWireGuard
	}
	if _, err := readFileWithSudo(VariantWireGuard.ConfigPath(interfaceName)); err == nil {
		return VariantWireGuard
	}
	return VariantAmneziaWG
}

// String returns the human-readable variant name. Used in log lines.
func (v InterfaceVariant) String() string {
	switch v {
	case VariantAmneziaWG:
		return "amneziawg"
	case VariantWireGuard:
		return "wireguard"
	default:
		return fmt.Sprintf("unknown(%d)", int(v))
	}
}

// ConfigDir returns the directory where this variant's .conf files live.
// Callers should always use this and never hardcode the path string.
func (v InterfaceVariant) ConfigDir() string {
	if v == VariantAmneziaWG {
		return AmneziaWGConfigDir
	}
	return WireGuardConfigDir
}

// ConfigPath returns the absolute path to the .conf file for the given
// interface name and variant.
//
//	v.ConfigPath("wg0") → /etc/wireguard/wg0.conf            (VariantWireGuard)
//	v.ConfigPath("wg0") → /etc/amnezia/amneziawg/wg0.conf    (VariantAmneziaWG)
func (v InterfaceVariant) ConfigPath(interfaceName string) string {
	return filepath.Join(v.ConfigDir(), interfaceName+".conf")
}

// SystemdUnitName returns the systemd unit name for this variant and
// interface. Use this with `systemctl enable/disable/start/stop/is-active`
// — the unit is templated on the interface name, so the template returns
// the FULL unit name including the "@<iface>.service" suffix.
//
//	v.SystemdUnitName("wg0") → wg-quick@wg0.service
//	v.SystemdUnitName("wg0") → awg-quick@wg0.service   (VariantAmneziaWG)
func (v InterfaceVariant) SystemdUnitName(interfaceName string) string {
	if v == VariantAmneziaWG {
		return fmt.Sprintf("awg-quick@%s.service", interfaceName)
	}
	return fmt.Sprintf("wg-quick@%s.service", interfaceName)
}

// QuickBinary returns the userspace tool name to invoke directly via
// execCommand for ad-hoc up/down operations (when the systemd unit is
// not the right granularity, e.g. during a variant switch where we
// need to tear an interface down before its conf file moves).
//
//	VariantWireGuard.QuickBinary() → "wg-quick"
//	VariantAmneziaWG.QuickBinary() → "awg-quick"
func (v InterfaceVariant) QuickBinary() string {
	if v == VariantAmneziaWG {
		return "awg-quick"
	}
	return "wg-quick"
}

// CLIBinary returns the wg / awg netlink frontend name. Used for
// `wg show` / `awg show` and similar inspection calls. Has identical
// command-line interface for both variants — the only thing that
// changes is the binary name.
func (v InterfaceVariant) CLIBinary() string {
	if v == VariantAmneziaWG {
		return "awg"
	}
	return "wg"
}

// SystemdUnitGlob returns a glob pattern matching all units of this
// variant. Used by code that enumerates "all enabled WG-style units".
// To enumerate units of BOTH variants, callers should call this twice
// with both InterfaceVariant values and merge the results.
//
//	VariantWireGuard.SystemdUnitGlob() → wg-quick@*.service
//	VariantAmneziaWG.SystemdUnitGlob() → awg-quick@*.service
func (v InterfaceVariant) SystemdUnitGlob() string {
	if v == VariantAmneziaWG {
		return "awg-quick@*.service"
	}
	return "wg-quick@*.service"
}

// AllVariants returns the list of variants the agent knows about. Used
// when iterating over all units the agent might manage (e.g. during
// reconciliation or startup discovery). Order is stable.
func AllVariants() []InterfaceVariant {
	return []InterfaceVariant{VariantWireGuard, VariantAmneziaWG}
}
