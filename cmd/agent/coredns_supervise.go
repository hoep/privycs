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
	waited  int    // checks in a row that found yet another list
}

// corefileMaxWait is how many checks a changing list may delay the write. On a
// host whose container networks come and go the list may never settle.
const corefileMaxWait = 4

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
		*watch = corefileWatch{}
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
		*watch = corefileWatch{}
		return
	}
	targets := strings.Join(strings.Fields(m.getBindAddress(config.BindMode)), " ")
	if targets != watch.pending && watch.waited < corefileMaxWait {
		watch.pending = targets // still changing: wait for the next check
		watch.waited++
		return
	}
	*watch = corefileWatch{}
	if err := m.WriteCorefile(config); err != nil {
		logger.Warning("CoreDNS config not written: %v", err)
		return
	}
	logger.Info("CoreDNS listens on a changed set of interfaces; it reloads the config itself")
}
