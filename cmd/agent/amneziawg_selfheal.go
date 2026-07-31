package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AMNEZIAWG KERNEL-MODULE SELF-HEAL
// ============================================================================
//
// The amneziawg kernel module is built out-of-tree via DKMS. When a host
// reboots into a NEW kernel (routine unattended-upgrades / kernel bump), the
// DKMS-built module for the previous kernel is no longer valid and the fresh
// kernel comes up WITHOUT amneziawg loaded. Every AWG interface then fails to
// start (awg-quick can't set link up) and the agent reports awg_capable=false
// until an operator manually intervenes.
//
// selfHealAmneziaWGModule() closes that gap on agent startup: if the host was
// configured to run AWG (userspace tools present + a should-heal signal) but
// the module is not currently loaded, it rebuilds/loads the module for the
// running kernel, re-detects capability, and brings the enabled awg-quick@
// interfaces back — all WITHOUT requiring a second reboot or gateway change.
// The next (re)auth automatically reports awg_capable=true again
// (websocket_agent_connection.go re-detects on every auth).
//
// It is invoked asynchronously from startMonitoringServices so a multi-minute
// DKMS build can never delay the gateway connect.

const (
	// awgDKMSTimeout bounds `dkms autoinstall`, which compiles the module
	// against the running kernel and can legitimately take several minutes on
	// a slow/small host. Generous, but finite — a wedged build must never pin
	// the goroutine forever.
	awgDKMSTimeout = 8 * time.Minute
	// awgModprobeTimeout bounds `modprobe amneziawg` — near-instant when the
	// module exists; the timeout only guards a pathological hang.
	awgModprobeTimeout = 30 * time.Second
	// awgSystemctlTimeout bounds the systemctl list/try-restart calls used to
	// recover interfaces once the module is back.
	awgSystemctlTimeout = 60 * time.Second
)

// selfHealAmneziaWGModule reloads/rebuilds the amneziawg kernel module on
// agent startup when the host is AWG-configured but the module is missing
// (typically after a reboot into a new kernel). Every outcome is logged
// (Info on success, Warning on failure) so the heal is never silent.
func (w *WebSocketAgent) selfHealAmneziaWGModule() {
	// 1. Container guard FIRST. Containers (LXC/docker) share the host kernel
	//    and cannot load modules — modprobe/dkms is the HOST's job. Bail before
	//    touching anything.
	if detectIsContainer() {
		logger.Info("AWG self-heal: skipped (running in a container — modprobe/dkms is the host's responsibility)")
		return
	}

	// 2. Should-heal predicate. Only act when the module is NOT loaded, the AWG
	//    userspace tools ARE present (this host actually uses AWG), and a
	//    should-heal signal exists (so we don't force a DKMS build on a host
	//    that merely happens to have the tools).
	awgCap := DetectAWGCapability()
	if awgCap.KernelModuleLoaded {
		// Nothing to heal — the module is already loaded.
		return
	}
	if awgCap.AWGQuickPath == "" && awgCap.AWGPath == "" {
		// No AWG userspace tools at all — this host does not run AWG. Not our job.
		logger.Info("AWG self-heal: skipped (no awg/awg-quick userspace tools present — host does not run AmneziaWG)")
		return
	}
	if !awgShouldHealSignalPresent() {
		// Tools present but no evidence this host is meant to load the module
		// kernel-side (e.g. a tools-only install). Do not force a rebuild.
		logger.Info("AWG self-heal: skipped (AWG tools present but no should-heal signal — not forcing a kernel-module rebuild)")
		return
	}

	logger.Info("AWG self-heal: amneziawg module not loaded on an AWG-configured host (%s) — attempting recovery", awgCap.Reason())

	// 3. Heal. Rebuild the module for the RUNNING kernel via DKMS, then load it.
	//    Each command is context-timeout-bounded so a hung dkms/modprobe cannot
	//    wedge the goroutine.
	kernel := strings.TrimSpace(runtimeUname())

	//    Headers first. The case this routine exists for is a reboot into a new
	//    kernel, which is exactly the case where headers for that kernel are not
	//    installed yet -- so going straight to dkms would fail on the very
	//    scenario it is meant to repair. Failure is not fatal: dkms is attempted
	//    regardless, because the headers may already be present through a path
	//    this check cannot see.
	if detectPackageManager() == PackageManagerAPT {
		var hdrOut strings.Builder
		if err := ensureKernelHeaders(&hdrOut); err != nil {
			logger.Warning("AWG self-heal: kernel headers for %s unavailable, attempting dkms anyway: %v", kernel, err)
		} else {
			logger.Info("AWG self-heal: kernel headers ready for %s", kernel)
		}
	}

	if out, err := runAWGHealCommand(awgDKMSTimeout, "dkms", "autoinstall", "-k", kernel); err != nil {
		logger.Warning("AWG self-heal: 'dkms autoinstall -k %s' failed: %v (output: %s)", kernel, err, strings.TrimSpace(out))
	} else {
		logger.Info("AWG self-heal: 'dkms autoinstall -k %s' completed", kernel)
	}
	if out, err := runAWGHealCommand(awgModprobeTimeout, "modprobe", "amneziawg"); err != nil {
		logger.Warning("AWG self-heal: 'modprobe amneziawg' failed: %v (output: %s)", err, strings.TrimSpace(out))
	} else {
		logger.Info("AWG self-heal: 'modprobe amneziawg' succeeded")
	}

	// 4. Persist auto-load-on-boot + re-detect. The marker is world-readable so
	//    a non-root sudo agent can still see it as a signal next time. The
	//    capability cache is invalidated so the next auth reports the fresh value.
	if err := writeFileWithSudo("/etc/modules-load.d/amneziawg.conf", []byte("amneziawg\n"), 0o644); err != nil {
		logger.Warning("AWG self-heal: failed to persist /etc/modules-load.d/amneziawg.conf: %v", err)
	}
	InvalidateAWGCapabilityCache()
	awgCap = DetectAWGCapability()

	// 5. Escalation. If the module is STILL not loaded after modprobe, the DKMS
	//    tree was likely never built for this kernel (missing headers/tools) —
	//    reuse the full installer to rebuild it. Do not duplicate that logic.
	if !isAmneziaWGModuleLoaded() {
		logger.Warning("AWG self-heal: module still not loaded after modprobe — escalating to full installAmneziaWG (kernel-module rebuild)")
		// installAmneziaWG runs apt-get update/install + dkms and takes no
		// context; right after a reboot unattended-upgrades commonly holds the
		// dpkg/apt lock, so it can block indefinitely. Run it detached and
		// abandon on deadline so a wedged apt never pins this self-heal goroutine.
		resCh := make(chan *CommandResult, 1)
		go func() {
			resCh <- installAmneziaWG(map[string]interface{}{"kernelModule": true, "tools": true})
		}()
		select {
		case result := <-resCh:
			switch {
			case result == nil:
				logger.Warning("AWG self-heal: escalation installAmneziaWG returned no result")
			case result.Success:
				logger.Info("AWG self-heal: escalation installAmneziaWG completed successfully")
			default:
				logger.Warning("AWG self-heal: escalation installAmneziaWG failed: %s", result.Error)
			}
		case <-time.After(awgDKMSTimeout):
			logger.Warning("AWG self-heal: escalation installAmneziaWG exceeded %v — abandoning (apt/dpkg likely locked)", awgDKMSTimeout)
		}
		InvalidateAWGCapabilityCache()
		awgCap = DetectAWGCapability()
	}

	// 6. Recover interfaces — but only if the module is genuinely back.
	if !awgCap.KernelModuleLoaded {
		logger.Warning("AWG self-heal: amneziawg module could not be restored (%s) — AWG interfaces will stay down until fixed on the host", awgCap.Reason())
		return
	}
	logger.Info("AWG self-heal: amneziawg module restored — recovering enabled awg-quick interfaces")
	w.recoverAmneziaWGInterfaces()
}

// awgShouldHealSignalPresent reports whether this host looks like it is
// supposed to load the amneziawg module kernel-side.
//
// PRIMARY signal: the world-readable /etc/modules-load.d/amneziawg.conf auto-
// load marker (written by installAmneziaWG and by this self-heal). Using the
// world-readable marker as the primary signal means a non-root sudo agent
// never gets a false negative.
//
// FALLBACK signal: any AWG interface .conf under AmneziaWGConfigDir. That
// directory can be root-only (0700), so a non-root agent may not be able to
// glob it — hence it is only a fallback behind the world-readable marker.
func awgShouldHealSignalPresent() bool {
	if _, err := os.Stat("/etc/modules-load.d/amneziawg.conf"); err == nil {
		return true
	}
	if matches, _ := filepath.Glob(filepath.Join(AmneziaWGConfigDir, "*.conf")); len(matches) > 0 {
		return true
	}
	return false
}

// recoverAmneziaWGInterfaces try-restarts every ENABLED awg-quick@<iface>
// systemd unit so AWG interfaces come back after the module was reloaded,
// without waiting for another reboot. try-restart (not restart) only touches
// units that are currently active-or-should-be, and is a no-op for units that
// are not loaded — safe to call broadly.
func (w *WebSocketAgent) recoverAmneziaWGInterfaces() {
	glob := VariantAmneziaWG.SystemdUnitGlob() // "awg-quick@*.service"
	out, err := runAWGHealCommand(awgSystemctlTimeout, "systemctl", "list-unit-files", glob, "--state=enabled", "--no-legend")
	if err != nil {
		logger.Warning("AWG self-heal: could not list enabled %s units: %v", glob, err)
		return
	}

	prefix := strings.TrimSuffix(glob, "*.service") // "awg-quick@"
	restarted := 0
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 1 {
			continue
		}
		unit := parts[0] // full unit name, e.g. awg-quick@wg0.service
		if rout, rerr := runAWGHealCommand(awgSystemctlTimeout, "systemctl", "try-restart", unit); rerr != nil {
			logger.Warning("AWG self-heal: 'systemctl try-restart %s' failed: %v (output: %s)", unit, rerr, strings.TrimSpace(rout))
			continue
		}
		logger.Info("AWG self-heal: try-restarted %s", unit)
		restarted++
	}
	logger.Info("AWG self-heal: recovered %d enabled awg-quick interface(s)", restarted)
}

// runAWGHealCommand runs a command through the sudo-aware execCommandContext
// seam (which skips sudo when already root) under a hard timeout, returning
// its combined output. cmd.WaitDelay guards against a child/daemon holding an
// inherited pipe open past process exit (cf. system_updates_commands.go), so
// CombinedOutput cannot block indefinitely even after the context fires.
func runAWGHealCommand(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := execCommandContext(ctx, name, args...)
	cmd.WaitDelay = 10 * time.Second
	out, err := cmd.CombinedOutput()
	return string(out), err
}
