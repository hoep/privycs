package main

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// bootRecoveryWindow is how long after boot a missing interface is still
// treated as "systemd did not manage to start it" rather than "the operator
// took it down".
//
// It has to outlast a slow boot. On 2026-09-03 wg-quick@wg0 on the
// site2site host started 121 seconds after boot, because
// systemd-networkd-wait-online sat in its 120-second timeout and held back
// network-online.target. Five minutes leaves room for that and worse without
// reaching into normal operation.
const bootRecoveryWindow = 5 * time.Minute

// startUptime is the host uptime when the agent process started, recorded
// by recordStartUptime before the (synchronous, retrying) first gateway
// connection. Measured after that connection, a gateway that was unreachable
// at boot could push the reading past bootRecoveryWindow and skip the
// recovery on exactly the boot that needed it.
var (
	startUptimeMu  sync.Mutex
	startUptime    time.Duration
	startUptimeErr error
	startUptimeSet bool
)

// recordStartUptime stores the uptime at process start (first call wins).
func recordStartUptime() {
	startUptimeMu.Lock()
	defer startUptimeMu.Unlock()
	if !startUptimeSet {
		startUptime, startUptimeErr = systemUptime()
		startUptimeSet = true
	}
}

// uptimeAtAgentStart returns the recorded start uptime, or the current
// uptime when none was recorded.
func uptimeAtAgentStart() (time.Duration, error) {
	startUptimeMu.Lock()
	defer startUptimeMu.Unlock()
	if startUptimeSet {
		return startUptime, startUptimeErr
	}
	return systemUptime()
}

// bootRecoverySettleDelay is how long to let systemd finish its own attempt
// before checking whether it worked.
//
// Without it the recovery becomes the very race it is meant to cover. The agent
// starts at roughly the moment systemd reaches wg-quick@ -- on 2026-09-03 both
// happened in the same second, 11:22:29, because both wait on
// network-online.target. Checking immediately would sometimes find the
// interface still down, start it first, and leave systemd's unit failing with
// "wg0 already exists": a working tunnel reported as a failed service, which is
// exactly the misleading state this whole investigation began with.
const bootRecoverySettleDelay = 60 * time.Second

// systemUptime returns how long this host has been up.
var systemUptime = func() (time.Duration, error) {
	data, err := os.ReadFile("/proc/uptime") // #nosec G304 -- static system proc path
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, os.ErrInvalid
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, err
	}
	return time.Duration(secs * float64(time.Second)), nil
}

// runBootAutostartRecovery brings up interfaces that systemd was supposed to
// start at boot and did not.
//
// Why this exists: the autostart machinery -- StartAutostartInterfaces,
// GetAutostartInterfaces, IsSystemdEnabled -- was written, tested, and never
// called from anywhere in production. It looked healthy because its tests
// covered it. So the whole boot autostart rested on wg-quick@<iface> starting
// successfully, with nothing watching whether it had.
//
// Why only shortly after boot: the agent restarts often, self-updates among
// them. Running this on every start would fight the operator -- an interface
// deliberately taken down with wg-quick down, whose unit is still enabled,
// would be pulled back up minutes later with no explanation. Inside the boot
// window that same action is almost certainly systemd having failed, not a
// decision; outside it, the operator's state is left alone.
func (a *Agent) runBootAutostartRecovery(ctx context.Context) {
	if a.wsAgent == nil {
		return
	}

	uptime, err := uptimeAtAgentStart()
	if err != nil {
		// Without an uptime reading we cannot tell a boot from a restart, and
		// guessing the wrong way means overriding the operator. Skip.
		logger.Warning("Boot autostart recovery skipped: cannot read system uptime: %v", err)
		return
	}
	if uptime > bootRecoveryWindow {
		logger.Debug("Boot autostart recovery skipped: host up for %s, past the %s boot window",
			uptime.Round(time.Second), bootRecoveryWindow)
		return
	}

	// Give systemd its turn first. Anything it starts successfully needs no
	// help, and stepping in early only produces a failed unit next to a working
	// interface.
	logger.Info("Boot autostart recovery: host up %s, waiting %s for systemd to finish its own attempt",
		uptime.Round(time.Second), bootRecoverySettleDelay)
	select {
	case <-time.After(bootRecoverySettleDelay):
	case <-ctx.Done():
		return
	}

	logger.Info("Boot autostart recovery: checking interfaces systemd should have started")
	if err := a.wsAgent.StartAutostartInterfaces(); err != nil {
		logger.Error("Boot autostart recovery failed: %v", err)
	}
}
