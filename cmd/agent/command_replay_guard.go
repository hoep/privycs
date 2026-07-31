package main

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/replayguard"
)

// Replay protection for commands arriving from the gateway.
//
// Agent commands run privileged system operations -- iptables rules, wg-quick,
// systemctl, file writes under /etc. A command captured and re-delivered would
// re-execute them, which is why the receiving end is where this check belongs.
// The gateway stamps every outbound message with a RequestID and a Timestamp at
// its single write point; this validates both.
//
// The default mode is WARN, not enforce, and that is deliberate. A gateway older
// than this release does not stamp consistently, and rejecting on a version skew
// would take an agent's whole command path offline -- a self-inflicted outage far
// worse than the replay it prevents. Warn mode makes the same decision visible in
// the log without acting on it, so the switch to enforce can be made once the
// logs are quiet. PRIVYCS_REPLAY_GUARD=enforce flips it; "off" disables it.

type replayGuardMode int

const (
	replayGuardWarn replayGuardMode = iota
	replayGuardEnforce
	replayGuardOff
)

// replayGuardMaxAge, replayGuardCleanup and replayGuardSkew bound the guard.
// The tolerance is generous on purpose: an agent's clock is not disciplined by
// anything, and a stricter window would reject legitimate commands on a host
// whose time drifted.
const (
	replayGuardMaxAge  = 10 * time.Minute
	replayGuardCleanup = 1 * time.Minute
	replayGuardSkew    = 5 * time.Minute
)

// resolveReplayGuardMode reads the mode from the environment. Anything
// unrecognised means warn: an unreadable setting must not silently turn the
// check off, nor silently start rejecting commands.
func resolveReplayGuardMode() replayGuardMode {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PRIVYCS_REPLAY_GUARD"))) {
	case "enforce":
		return replayGuardEnforce
	case "off", "disabled", "false":
		return replayGuardOff
	default:
		return replayGuardWarn
	}
}

// commandReplayGuard validates inbound gateway messages.
type commandReplayGuard struct {
	guard *replayguard.ReplayProtection
	mode  replayGuardMode
}

// newCommandReplayGuard builds the guard, or nil when it is switched off.
func newCommandReplayGuard() *commandReplayGuard {
	mode := resolveReplayGuardMode()
	if mode == replayGuardOff {
		logger.Warning("Command replay protection is DISABLED via PRIVYCS_REPLAY_GUARD")
		return nil
	}
	label := "warn-only"
	if mode == replayGuardEnforce {
		label = "enforcing"
	}
	logger.Info("Command replay protection active (%s, tolerance %v)", label, replayGuardSkew)
	return &commandReplayGuard{
		guard: replayguard.NewReplayProtection(replayGuardMaxAge, replayGuardCleanup, replayGuardSkew),
		mode:  mode,
	}
}

// replayGuardedTypes are the message types worth checking: those that make the
// agent change system state.
//
// Restricted on purpose. Metrics, heartbeats and status broadcasts are frequent,
// harmless to receive twice, and tracking them would fill the seen-command map
// with entries that protect nothing.
var replayGuardedTypes = map[string]bool{
	"command":         true,
	"config_update":   true,
	"config_apply":    true,
	"encryption_key":  true,
	"agent_update":    true,
	"binary_update":   true,
	"routing_sync":    true,
	"firewall_config": true,
}

// shouldCheck reports whether a message type is state-changing.
func shouldCheck(msgType string) bool { return replayGuardedTypes[msgType] }

// Allow reports whether a message may be processed.
//
// A guard in warn mode always returns true; it only records what it would have
// done. The nil receiver case (guard switched off) is handled here so callers do
// not need a nil check.
func (g *commandReplayGuard) Allow(msg GatewayMessage) bool {
	if g == nil || !shouldCheck(msg.Type) {
		return true
	}

	// A message without a RequestID predates the gateway that stamps them. It is
	// reported but never rejected: an old gateway is a deployment state, not an
	// attack, and refusing its commands would break the upgrade path.
	if msg.RequestID == "" {
		logger.Debug("Replay guard: %s message carries no request id (gateway older than this agent) -- not checked", msg.Type)
		return true
	}

	if err := g.guard.ValidateCommand(context.Background(), replayCommandUUID(msg.RequestID), "", msg.Timestamp); err != nil {
		return g.decide(msg, err.Error())
	}
	return true
}

// replayIDNamespace is a fixed namespace for deriving a UUID from a request id
// that is not one. It is a protocol constant, not configuration: the value never
// varies and only has to be stable, so that the same request id always maps to
// the same key.
var replayIDNamespace = uuid.MustParse("6f9619ff-8b86-d011-b42d-00c04fc964ff")

// replayCommandUUID turns any request id into the UUID the guard tracks.
//
// The gateway does not use one id format. Alongside uuid.New() there are
// req_<hex>, cmd_<...> and several per-feature prefixes, so requiring a UUID
// would reject legitimate commands -- as warn mode reported on the first run
// after this landed, for overlay_config_sync and ovpn_overlay_config_sync.
// Hashing into a v5 UUID is deterministic, so duplicate detection works
// unchanged for every format, and no sender has to be rewritten.
func replayCommandUUID(requestID string) uuid.UUID {
	if id, err := uuid.Parse(requestID); err == nil {
		return id
	}
	return uuid.NewSHA1(replayIDNamespace, []byte(requestID))
}

// decide applies the configured mode to a rejection.
func (g *commandReplayGuard) decide(msg GatewayMessage, reason string) bool {
	cmdName, _ := msg.Data["command"].(string)
	if cmdName == "" {
		cmdName = msg.Type
	}
	if g.mode == replayGuardEnforce {
		logger.Error("Replay guard REJECTED %s from gateway: %s", cmdName, reason)
		return false
	}
	logger.Warning("Replay guard would reject %s from gateway: %s (warn-only; set PRIVYCS_REPLAY_GUARD=enforce to act on this)",
		cmdName, reason)
	return true
}

// Stop releases the guard's background cleanup.
func (g *commandReplayGuard) Stop() {
	if g != nil && g.guard != nil {
		g.guard.Stop()
	}
}
