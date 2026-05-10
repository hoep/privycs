package main

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AMNEZIAWG CAPABILITY DETECTION
// ============================================================================
//
// AmneziaWG (AWG) is a WireGuard fork with DPI-bypass obfuscation. Three
// host-side artifacts must be present for an agent to actually serve AWG
// interfaces:
//
//	1. The amneziawg kernel module loaded — only present after running
//	   scripts/install_amneziawg.sh on the host. LXC containers share the
//	   host kernel, so a container can also see the module if its host
//	   has it loaded.
//
//	2. awg-quick(8) on PATH — userspace systemd-unit dispatcher analogous
//	   to wg-quick.
//
//	3. awg(8) on PATH — userspace netlink frontend analogous to wg.
//
// The agent reports a single boolean awg_capable=true to the gateway iff
// all three are satisfied. The gateway uses this to gate the operator UI
// (no AWG toggle for non-capable agents) and to refuse pushing AWG
// interface configs to agents that cannot apply them.
//
// Refresh policy: capability is cached for 60s. The cache is invalidated
// implicitly on every agent reconnect (because a new process restart
// repopulates the cache from scratch on the next call). The 60s TTL
// ensures that an operator running install_amneziawg.sh on a live host
// sees their agent flip to awg_capable=true within a minute, without the
// agent having to be restarted.

const awgCapabilityCacheTTL = 60 * time.Second

// AWGCapability is the result of inspecting the host for AWG artifacts.
// Sent unmodified as a boolean (KernelModuleLoaded && AWGQuick != "" &&
// AWG != "") to the gateway in the agent registration payload.
type AWGCapability struct {
	KernelModuleLoaded bool   // amneziawg module present in /proc/modules
	AWGQuickPath       string // resolved path of awg-quick, "" if missing
	AWGPath            string // resolved path of awg, "" if missing
	DetectedAt         time.Time
}

// Capable returns true iff this host can actually run AWG interfaces.
// All three artifacts must be present.
func (c AWGCapability) Capable() bool {
	return c.KernelModuleLoaded && c.AWGQuickPath != "" && c.AWGPath != ""
}

// Reason returns a human-readable explanation of which artifacts are
// missing, useful for operator-facing log lines and for the gateway to
// surface in the UI tooltip on a disabled obfuscation toggle.
func (c AWGCapability) Reason() string {
	var missing []string
	if !c.KernelModuleLoaded {
		missing = append(missing, "amneziawg kernel module not loaded")
	}
	if c.AWGQuickPath == "" {
		missing = append(missing, "awg-quick not on PATH")
	}
	if c.AWGPath == "" {
		missing = append(missing, "awg not on PATH")
	}
	if len(missing) == 0 {
		return "AmneziaWG ready"
	}
	return strings.Join(missing, "; ")
}

// awgCapabilityCache holds the last-detected capability and the timestamp
// at which it was determined. Guarded by awgCapabilityMu.
var (
	awgCapabilityCache AWGCapability
	awgCapabilityMu    sync.Mutex
)

// DetectAWGCapability inspects the host for AWG artifacts. The result is
// cached for awgCapabilityCacheTTL — successive calls within that window
// return the cached value without re-running the (cheap but non-zero)
// /proc/modules read and PATH lookups.
//
// To force-refresh the cache (e.g. after running an installer), call
// InvalidateAWGCapabilityCache() first.
func DetectAWGCapability() AWGCapability {
	awgCapabilityMu.Lock()
	defer awgCapabilityMu.Unlock()

	if time.Since(awgCapabilityCache.DetectedAt) < awgCapabilityCacheTTL && !awgCapabilityCache.DetectedAt.IsZero() {
		return awgCapabilityCache
	}

	cap := AWGCapability{
		KernelModuleLoaded: isAmneziaWGModuleLoaded(),
		AWGQuickPath:       lookupBinaryPath("awg-quick"),
		AWGPath:            lookupBinaryPath("awg"),
		DetectedAt:         time.Now(),
	}
	awgCapabilityCache = cap

	logger.Info("AWG capability: capable=%v reason=%q (kernel=%v, awg-quick=%q, awg=%q)",
		cap.Capable(), cap.Reason(), cap.KernelModuleLoaded, cap.AWGQuickPath, cap.AWGPath)

	return cap
}

// InvalidateAWGCapabilityCache forces the next DetectAWGCapability() call
// to re-inspect the host. Useful after manually loading the kernel module
// or installing the userspace tools.
func InvalidateAWGCapabilityCache() {
	awgCapabilityMu.Lock()
	defer awgCapabilityMu.Unlock()
	awgCapabilityCache = AWGCapability{}
}

// isAmneziaWGModuleLoaded returns true if /proc/modules lists the
// amneziawg kernel module. Reading /proc/modules is preferred over
// `lsmod` because it works without a subprocess and is the same data
// source lsmod uses internally.
func isAmneziaWGModuleLoaded() bool {
	data, err := os.ReadFile("/proc/modules")
	if err != nil {
		// /proc/modules unreadable — could be a heavily restricted
		// container. Fall back to running lsmod via PATH (no sudo needed).
		out, lsmodErr := exec.Command("lsmod").Output()
		if lsmodErr != nil {
			return false
		}
		data = out
	}
	for _, line := range strings.Split(string(data), "\n") {
		// /proc/modules format: "<name> <size> <usecount> <deps> <state> <addr>"
		// We only want the leading token.
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "amneziawg" {
			return true
		}
	}
	return false
}

// lookupBinaryPath returns the resolved absolute path of name on $PATH,
// or "" if not found. Uses exec.LookPath which is the same logic
// `which` would use, but without a subprocess.
func lookupBinaryPath(name string) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return path
}
