package main

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// The guard sits in front of every state-changing gateway message. Two failure
// modes matter and they pull in opposite directions: letting a replayed command
// through, and locking the agent out of its own command path. The default mode
// is chosen so the second can never happen by accident.

func rgGuard(t *testing.T, mode replayGuardMode) *commandReplayGuard {
	t.Helper()
	t.Setenv("PRIVYCS_REPLAY_GUARD", map[replayGuardMode]string{
		replayGuardWarn: "warn", replayGuardEnforce: "enforce", replayGuardOff: "off",
	}[mode])
	g := newCommandReplayGuard()
	if g != nil {
		t.Cleanup(g.Stop)
	}
	return g
}

func rgMsg(msgType string) GatewayMessage {
	return GatewayMessage{
		Type:      msgType,
		RequestID: uuid.New().String(),
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"command": "setup_client_routing"},
	}
}

func TestReplayGuard_EnforceRejectsTheSecondDelivery(t *testing.T) {
	g := rgGuard(t, replayGuardEnforce)
	msg := rgMsg("command")

	if !g.Allow(msg) {
		t.Fatal("the first delivery must be allowed")
	}
	if g.Allow(msg) {
		t.Error("the same request id delivered twice must be rejected in enforce mode")
	}
}

func TestReplayGuard_WarnModeNeverBlocks(t *testing.T) {
	g := rgGuard(t, replayGuardWarn)
	msg := rgMsg("command")

	// Warn mode records what it would have done and lets everything through. A
	// gateway that predates the stamping must not be able to silence an agent.
	if !g.Allow(msg) || !g.Allow(msg) {
		t.Error("warn mode must never block a message, not even an exact replay")
	}
}

func TestReplayGuard_DefaultModeIsWarn(t *testing.T) {
	// The default decides what happens on every agent that never sets the
	// variable, so it is pinned explicitly. An unrecognised value must also land
	// here rather than silently disabling the check or starting to reject.
	t.Setenv("PRIVYCS_REPLAY_GUARD", "")
	if resolveReplayGuardMode() != replayGuardWarn {
		t.Error("an unset variable must mean warn")
	}
	t.Setenv("PRIVYCS_REPLAY_GUARD", "something-else")
	if resolveReplayGuardMode() != replayGuardWarn {
		t.Error("an unrecognised value must mean warn, never off and never enforce")
	}
	t.Setenv("PRIVYCS_REPLAY_GUARD", "ENFORCE")
	if resolveReplayGuardMode() != replayGuardEnforce {
		t.Error("mode parsing must be case-insensitive")
	}
}

func TestReplayGuard_StaleAndFutureTimestampsAreCaught(t *testing.T) {
	g := rgGuard(t, replayGuardEnforce)

	old := rgMsg("command")
	old.Timestamp = time.Now().Add(-30 * time.Minute)
	if g.Allow(old) {
		t.Error("a command far outside the tolerance must be rejected")
	}

	future := rgMsg("command")
	future.Timestamp = time.Now().Add(30 * time.Minute)
	if g.Allow(future) {
		t.Error("a command timestamped in the future must be rejected")
	}

	// Modest clock drift must still pass: an agent's clock is not disciplined by
	// anything, and rejecting on drift would be a self-inflicted outage.
	drifted := rgMsg("command")
	drifted.Timestamp = time.Now().Add(-2 * time.Minute)
	if !g.Allow(drifted) {
		t.Error("a few minutes of clock drift must not reject a legitimate command")
	}
}

func TestReplayGuard_UnstampedMessagesPass(t *testing.T) {
	g := rgGuard(t, replayGuardEnforce)
	// A gateway older than the stamping change sends no request id. That is a
	// deployment state, not an attack, and rejecting it would break the upgrade
	// path in the one direction that cannot be fixed remotely.
	msg := rgMsg("command")
	msg.RequestID = ""
	if !g.Allow(msg) {
		t.Error("a message without a request id must not be rejected")
	}
}

func TestReplayGuard_OnlyStateChangingTypesAreTracked(t *testing.T) {
	g := rgGuard(t, replayGuardEnforce)

	// Metrics and heartbeats are frequent and harmless to receive twice.
	// Tracking them would fill the seen map with entries that protect nothing.
	for _, msgType := range []string{"metrics", "heartbeat", "pong", "status"} {
		msg := rgMsg(msgType)
		if !g.Allow(msg) || !g.Allow(msg) {
			t.Errorf("%q must not be replay-tracked", msgType)
		}
	}

	// Everything that changes system state is.
	for _, msgType := range []string{"command", "config_update", "encryption_key", "binary_update"} {
		msg := rgMsg(msgType)
		if !g.Allow(msg) {
			t.Fatalf("%q first delivery must pass", msgType)
		}
		if g.Allow(msg) {
			t.Errorf("%q must be replay-tracked", msgType)
		}
	}
}

func TestReplayGuard_OffMeansNilAndNilAllowsEverything(t *testing.T) {
	g := rgGuard(t, replayGuardOff)
	if g != nil {
		t.Fatal("off must produce no guard")
	}
	// The nil receiver is handled inside Allow so no caller needs a nil check --
	// a missed check at a call site would be an unnoticed hole.
	msg := rgMsg("command")
	if !g.Allow(msg) || !g.Allow(msg) {
		t.Error("a disabled guard must allow everything, including a replay")
	}
}

func TestReplayGuard_NonUUIDRequestIDsAreTrackedNotRejected(t *testing.T) {
	// The gateway does not use one id format: req_<hex>, cmd_<...> and several
	// per-feature prefixes exist alongside uuid.New(). Requiring a UUID rejected
	// legitimate commands -- warn mode caught exactly that for overlay_config_sync
	// on the first run. Any format must be accepted and still deduplicated.
	g := rgGuard(t, replayGuardEnforce)

	for _, id := range []string{
		"req_2585b1cf8666bbac5a5cd611eb96f637",
		"cmd_17",
		"activate-exit-42",
		"req_1780000000000000000",
	} {
		msg := rgMsg("command")
		msg.RequestID = id
		if !g.Allow(msg) {
			t.Errorf("first delivery of %q must be allowed", id)
		}
		if g.Allow(msg) {
			t.Errorf("second delivery of %q must be caught as a replay", id)
		}
	}
}

func TestReplayCommandUUID_IsDeterministicAndDistinct(t *testing.T) {
	t.Parallel()
	// Determinism is what makes duplicate detection work for non-UUID ids: the
	// same string has to map to the same key on every call.
	a := replayCommandUUID("req_abc")
	if a != replayCommandUUID("req_abc") {
		t.Error("the same request id must always map to the same key")
	}
	if a == replayCommandUUID("req_abd") {
		t.Error("different request ids must map to different keys")
	}
	// A real UUID is used as-is rather than hashed, so ids that already are
	// UUIDs keep their identity.
	real := uuid.New()
	if replayCommandUUID(real.String()) != real {
		t.Error("a request id that already is a uuid must be used unchanged")
	}
}
