package main

import (
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// CoreDNS binds the overlay veths by name, and these names change with every
// reboot. A Corefile written while the exits were still starting names only
// some of them, or one that is gone a moment later, and CoreDNS does not start
// with a name that does not exist. Nothing looked at it again until the next
// config sync: after a reboot on 2026-12-28 the internal domains stayed down.

// corefileWatch is what the last check saw, so a bind list that is still
// growing is not written again and again.
type corefileWatch struct {
	pending string // bind list that differs from the Corefile, seen last time
}

// coreDNSUnitState is the unit's state as systemd names it: "active",
// "activating" (between two attempts), "failed" or "inactive" (stopped).
func coreDNSUnitState() string {
	out, _ := execCommand("systemctl", "is-active", "coredns").Output() // exit code 3 unless active
	return strings.TrimSpace(string(out))
}

// superviseCoreDNS brings a CoreDNS that failed back and keeps the interfaces it
// listens on up to date. A running CoreDNS is not restarted: it reads the
// changed Corefile by itself (reload plugin) and keeps the old one if the new
// one fails.
func (m *CoreDNSManager) superviseCoreDNS(watch *corefileWatch) {
	config := m.GetCurrentConfig()
	if config == nil || !m.IsInstalled() {
		return
	}

	switch coreDNSUnitState() {
	case "active":
	case "failed", "activating":
		logger.Warning("CoreDNS is not running; writing its config again and starting it")
		watch.pending = ""
		m.mutex.Lock()
		m.isRunning = false
		m.mutex.Unlock()
		if err := m.WriteCorefile(config); err != nil {
			logger.Warning("CoreDNS config not written: %v", err)
			return
		}
		if err := m.Start(); err != nil {
			logger.Warning("CoreDNS not started, trying again: %v", err)
		}
		return
	default: // stopped on purpose
		return
	}
	m.mutex.Lock()
	m.isRunning = true
	m.mutex.Unlock()

	if m.corefileUnchanged(config) {
		watch.pending = ""
		return
	}
	targets := strings.Join(strings.Fields(m.getBindAddress(config.BindMode)), " ")
	if targets != watch.pending {
		watch.pending = targets // still changing: wait for the next check
		return
	}
	watch.pending = ""
	if err := m.WriteCorefile(config); err != nil {
		logger.Warning("CoreDNS config not written: %v", err)
		return
	}
	logger.Info("CoreDNS listens on a changed set of interfaces; it reloads the config itself")
}
