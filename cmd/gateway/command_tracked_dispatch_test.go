package main

// Proof tests for the tracked command path:
//   - per-type execution timeouts (the flat 30s produced false timed_out verdicts)
//   - the acknowledgment/execution deadline split
//   - the fail-closed command-type allowlist on the tracked ingress
//   - the GET-by-id route pattern (it was {id:[0-9]+} against a uuid id: dead)
//   - scanCommandRow against a NULL error_message, which the live DB contains
//
// Unique prefix for all helpers/tests in this file: ctd*.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// Per-type execution timeouts
// ---------------------------------------------------------------------------

// The whole point of the table: the operation must not be slower than the
// budget that judges it, or the tracker reports a false timed_out for healthy,
// still-running work -- and that false verdict is what would feed a retry.
func TestCtdExecutionTimeoutsExceedTheWorkTheyJudge(t *testing.T) {
	tests := []struct {
		commandType CommandType
		minMs       int
		why         string
	}{
		{CommandTypeSystemStatus, 10000, "local read"},
		{CommandTypePeerAdd, 60000, "conf rewrite + syncconf"},
		{CommandTypePeerRemove, 60000, "conf rewrite + syncconf"},
		{CommandTypeInterfaceStart, 60000, "wg-quick up + systemd"},
		{CommandTypeInterfaceStop, 60000, "wg-quick down + systemd"},
		{CommandTypeInterfaceDelete, 60000, "wg-quick down + conf removal + systemd disable"},
		{CommandTypeInterfaceCreate, 120000, "teardown of both variants + bring-up + endpoint DNS"},
		{CommandTypeInterfaceUpdate, 120000, "teardown of both variants + bring-up + endpoint DNS"},
		{CommandType(MsgTypeSystemCheckUpdates), 180000, "network round-trip to package mirrors"},
		{CommandType(MsgTypeSystemUpgrade), 3600000, "a full package upgrade takes far longer than 30s"},
	}

	for _, tt := range tests {
		t.Run(string(tt.commandType), func(t *testing.T) {
			got := ExecutionTimeoutMsFor(tt.commandType)
			if got != tt.minMs {
				t.Fatalf("ExecutionTimeoutMsFor(%s) = %d, want %d (%s)",
					tt.commandType, got, tt.minMs, tt.why)
			}
			if got <= DefaultExecutionTimeoutMs && tt.commandType != CommandTypeSystemStatus {
				t.Fatalf("%s still gets <= the old flat %dms budget (%d): "+
					"it would keep producing false timed_out verdicts",
					tt.commandType, DefaultExecutionTimeoutMs, got)
			}
			// NewCommand must actually apply the table, not just define it.
			cmd := NewCommand(tt.commandType, CommandPayload{}, "a1", "u-1", "admin")
			if cmd.ExecutionTimeoutMs != tt.minMs {
				t.Fatalf("NewCommand(%s).ExecutionTimeoutMs = %d, want %d",
					tt.commandType, cmd.ExecutionTimeoutMs, tt.minMs)
			}
		})
	}
}

// The most dangerous false verdict in the system: a 30s budget on an apt upgrade
// marks a healthy, still-running upgrade as timed_out.
func TestCtdSystemUpgradeSurvivesLongerThanTheOldFlatTimeout(t *testing.T) {
	cmd := NewCommand(CommandType(MsgTypeSystemUpgrade), CommandPayload{}, "a1", "u-1", "admin")

	// Simulate an upgrade that has been running for 10 minutes: far past the old
	// flat 30s budget, well inside the real one.
	ackedAt := time.Now().Add(-10 * time.Minute)
	cmd.State = CommandStateExecuting
	cmd.CreatedAt = ackedAt.Add(-time.Second)
	cmd.AcknowledgedAt = &ackedAt

	if cmd.IsTimedOut() {
		t.Fatal("a 10-minute-old system_upgrade is reported timed_out: " +
			"the tracker is lying about a healthy, running upgrade")
	}
}

// An unlisted type keeps the old fallback rather than an accidental zero.
func TestCtdUnlistedTypeFallsBackToDefaultTimeout(t *testing.T) {
	if got := ExecutionTimeoutMsFor(CommandType("no.such.command")); got != DefaultExecutionTimeoutMs {
		t.Fatalf("fallback = %d, want %d", got, DefaultExecutionTimeoutMs)
	}
}

// ---------------------------------------------------------------------------
// Acknowledgment vs execution deadline
// ---------------------------------------------------------------------------

// A pending command to an OFFLINE agent must fail on the short acknowledgment
// deadline. Raising system_upgrade's execution budget to an hour must NOT leave
// an undelivered command hanging for an hour -- that regression is the reason
// the two deadlines have to stay separate.
func TestCtdPendingUsesAckDeadlineNotExecutionDeadline(t *testing.T) {
	cmd := NewCommand(CommandType(MsgTypeSystemUpgrade), CommandPayload{}, "a1", "u-1", "admin")
	// Just past the acknowledgment deadline.
	cmd.CreatedAt = time.Now().Add(-time.Duration(DefaultAcknowledgmentTimeoutMs+1000) * time.Millisecond)

	if !cmd.IsTimedOut() {
		t.Fatalf("a pending system_upgrade (exec budget %dms) that was never acknowledged "+
			"is not timed out after the ack deadline: an offline agent would hang for the full "+
			"execution budget", cmd.ExecutionTimeoutMs)
	}
}

// A site on a slow link acknowledges after a second or two. That is not a
// lost command: at 500 ms such commands were marked timed out although the
// site carried them out.
func TestCtdPendingSlowAckIsNotTimedOut(t *testing.T) {
	cmd := NewCommand(CommandType("peer.add"), CommandPayload{}, "a1", "u-1", "admin")
	cmd.CreatedAt = time.Now().Add(-2 * time.Second)
	if cmd.IsTimedOut() {
		t.Fatal("a command not yet acknowledged after 2s must not count as timed out")
	}
}

// Conversely, once ACKNOWLEDGED the command is work in flight and must be
// charged the execution deadline. Charging it the 500ms ack deadline (the old
// behaviour) killed healthy commands whose "executing" report was merely slow,
// and the completion report was then rejected against a terminal state.
func TestCtdAcknowledgedUsesExecutionDeadline(t *testing.T) {
	cmd := NewCommand(CommandTypeInterfaceCreate, CommandPayload{}, "a1", "u-1", "admin")
	ackedAt := time.Now().Add(-3 * time.Second) // way past the 500ms ack deadline
	cmd.CreatedAt = ackedAt.Add(-100 * time.Millisecond)
	cmd.State = CommandStateAcknowledged
	cmd.AcknowledgedAt = &ackedAt

	if cmd.IsTimedOut() {
		t.Fatal("an acknowledged command is timed out 3s in, against a 120s execution " +
			"budget: it is being charged the acknowledgment deadline")
	}
}

// ---------------------------------------------------------------------------
// Fail-closed ingress allowlist
// ---------------------------------------------------------------------------

func TestCtdTrackedCommandTypeAllowlistFailsClosed(t *testing.T) {
	allowed := []CommandType{
		CommandTypeInterfaceCreate, CommandTypeInterfaceUpdate, CommandTypeInterfaceDelete,
		CommandTypeInterfaceStart, CommandTypeInterfaceStop,
		CommandTypePeerAdd, CommandTypePeerRemove, CommandTypeSystemStatus,
		CommandType(MsgTypeSystemCheckUpdates), CommandType(MsgTypeSystemUpgrade),
	}
	for _, commandType := range allowed {
		if !IsTrackedCommandType(commandType) {
			t.Errorf("%s should be dispatchable on the tracked path", commandType)
		}
	}

	// Types that exist as constants but have NO working agent handler must be
	// refused, not dispatched and reported as a fake success.
	refused := []CommandType{
		CommandTypeConfigReload, // agent target is itself a stub
		CommandTypePeerUpdate,   // no atomic peer-update handler exists
		CommandTypeConfigSync,
		CommandTypeSystemRestart,
		CommandTypeKillSwitchEnable,
		CommandTypeKillSwitchDisable,
		CommandTypeKillSwitchUpdate,
		CommandType(""),
		CommandType("firewall.flush"), // arbitrary string: the ingress accepted this before
	}
	for _, commandType := range refused {
		if IsTrackedCommandType(commandType) {
			t.Errorf("%s must NOT be dispatchable on the tracked path", commandType)
		}
	}
}

// ---------------------------------------------------------------------------
// Dispatch seam
// ---------------------------------------------------------------------------

func ctdGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
		commandTracker: &CommandTracker{
			db:          db,
			commands:    make(map[uuid.UUID]*Command),
			agentIndex:  make(map[string][]uuid.UUID),
			stopMonitor: make(chan struct{}),
		},
	}
	return g, mock
}

// The seam must persist the command BEFORE it leaves the gateway: a command that
// reached the agent with no `commands` row is the fire-and-forget hole this path
// exists to close (and dead_letter_queue.command_id has an FK to commands(id),
// so a row-less command can never be dead-lettered).
func TestCtdDispatchTrackedCommandPersistsThenDispatches(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	commandCh := make(chan GatewayMessage, 1)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	cmd, err := g.DispatchTrackedCommand(context.Background(), TrackedDispatchRequest{
		CommandType: CommandTypeSystemStatus,
		Payload:     CommandPayload{},
		AgentID:     "agent-1",
		UserID:      "u-1",
		Username:    "admin",
	})
	if err != nil {
		t.Fatalf("DispatchTrackedCommand: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("command was not persisted before dispatch: %v", err)
	}
	if _, err := g.commandTracker.GetCommand(cmd.ID); err != nil {
		t.Fatalf("command is not tracked: %v", err)
	}

	// The message is JSON round-tripped on the way to the agent, so command_id
	// arrives as a string. Its presence is what makes the agent route this to its
	// acknowledging handler instead of the legacy fire-and-forget switch.
	select {
	case msg := <-commandCh:
		if msg.Data["command_id"] != cmd.ID.String() {
			t.Fatalf("dispatched command_id = %v, want %s", msg.Data["command_id"], cmd.ID)
		}
		if msg.Data["command_type"] != string(CommandTypeSystemStatus) {
			t.Fatalf("dispatched command_type = %v, want %s", msg.Data["command_type"], CommandTypeSystemStatus)
		}
	default:
		t.Fatal("nothing was dispatched to the agent")
	}
}

// An unlisted type must be refused before anything is persisted or sent.
func TestCtdDispatchTrackedCommandRefusesUnlistedType(t *testing.T) {
	g, mock := ctdGateway(t)
	commandCh := make(chan GatewayMessage, 1)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	_, err := g.DispatchTrackedCommand(context.Background(), TrackedDispatchRequest{
		CommandType: CommandType("firewall.flush"),
		AgentID:     "agent-1",
		UserID:      "u-1",
		Username:    "admin",
	})
	if !errors.Is(err, ErrCommandTypeNotTracked) {
		t.Fatalf("expected ErrCommandTypeNotTracked, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("an unlisted type touched the database: %v", err)
	}
	if len(commandCh) != 0 {
		t.Fatal("an unlisted type was dispatched to the agent")
	}
}

// An offline agent yields an error AND a persisted command: the row has to exist
// so the failure is recorded (and can later be dead-lettered) rather than lost.
func TestCtdDispatchTrackedCommandOfflineAgentStillPersists(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	cmd, err := g.DispatchTrackedCommand(context.Background(), TrackedDispatchRequest{
		CommandType: CommandTypeSystemStatus,
		AgentID:     "agent-offline",
		UserID:      "u-1",
		Username:    "admin",
	})
	if !errors.Is(err, ErrAgentNotFound) {
		t.Fatalf("expected ErrAgentNotFound, got %v", err)
	}
	if cmd == nil {
		t.Fatal("the command must still be returned: it was persisted")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("command was not persisted: %v", err)
	}
	// It stays pending; the acknowledgment deadline is what records the outcome.
	if cmd.GetState() != CommandStatePending {
		t.Fatalf("state = %s, want pending", cmd.GetState())
	}
}

// ---------------------------------------------------------------------------
// peer.remove: a REAL mutating command migrated onto the tracked path
// ---------------------------------------------------------------------------

// A real mutating command (the normal peer-delete PHASE 2) now becomes a tracked
// `commands` row BEFORE it leaves the gateway -- the FK precondition for the DLQ.
// The payload carries exactly the keys the agent handler and the DLQ fence read,
// and peer_id is stamped into metadata so the completion hook can finalize.
func TestCtdPeerRemoveDispatchPersistsTrackedRow(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	commandCh := make(chan GatewayMessage, 1)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	cmd, err := g.dispatchTrackedPeerRemove(
		context.Background(), "agent-1", "wg0", "PUBKEY==", true, 42, "u-1", "admin")
	if err != nil {
		t.Fatalf("dispatchTrackedPeerRemove: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("command was not persisted before dispatch: %v", err)
	}
	if _, err := g.commandTracker.GetCommand(cmd.ID); err != nil {
		t.Fatalf("command is not tracked: %v", err)
	}
	if cmd.CommandType != CommandTypePeerRemove {
		t.Fatalf("command_type = %s, want %s", cmd.CommandType, CommandTypePeerRemove)
	}
	if cmd.Payload["public_key"] != "PUBKEY==" {
		t.Fatalf("payload public_key = %v, want PUBKEY==", cmd.Payload["public_key"])
	}
	if cmd.Payload["interface"] != "wg0" {
		t.Fatalf("payload interface = %v, want wg0 (the spelling both the agent and the DLQ fence read)", cmd.Payload["interface"])
	}
	if cmd.Payload["obfuscation_enabled"] != true {
		t.Fatalf("payload obfuscation_enabled = %v, want true", cmd.Payload["obfuscation_enabled"])
	}
	if pid, ok := metadataPeerID(cmd.Metadata); !ok || pid != 42 {
		t.Fatalf("metadata peer_id = %v (ok=%v), want 42", cmd.Metadata["peer_id"], ok)
	}

	// command_id is what makes the agent route this to its acknowledging handler
	// instead of the legacy fire-and-forget switch.
	select {
	case msg := <-commandCh:
		if msg.Data["command_type"] != string(CommandTypePeerRemove) {
			t.Fatalf("dispatched command_type = %v, want %s", msg.Data["command_type"], CommandTypePeerRemove)
		}
		if msg.Data["command_id"] != cmd.ID.String() {
			t.Fatalf("dispatched command_id = %v, want %s", msg.Data["command_id"], cmd.ID)
		}
	default:
		t.Fatal("nothing was dispatched to the agent")
	}
}

// A failed (here: timed-out) peer.remove lands in the dead-letter queue. This is
// the whole point of migrating it: a lost removal is now recorded and re-tryable
// rather than silently leaving a revoked peer authorized on the interface.
func TestCtdPeerRemoveFailedDispatchEnqueuesToDLQ(t *testing.T) {
	// peer.remove was chosen precisely because it is DLQ-retryable (idempotent AND
	// fenced), whereas a mutating type like interface.stop is not.
	if !isDLQRetryableCommandType(CommandTypePeerRemove) {
		t.Fatal("peer.remove must be DLQ-retryable for this increment to be meaningful")
	}
	if isDLQRetryableCommandType(CommandTypeInterfaceStop) {
		t.Fatal("interface.stop must NOT be DLQ-retryable: it has no fence")
	}

	g, mock := ctdGateway(t)
	ct := g.commandTracker
	ct.dlq = NewDeadLetterQueueManager(ct.db) // as NewCommandTracker does

	cmd := NewCommand(CommandTypePeerRemove,
		CommandPayload{"interface": "wg0", "public_key": "PUBKEY=="},
		"agent-1", "u-1", "admin")
	cmd.CreatedAt = time.Now().Add(-2 * time.Second) // past the 500ms ack deadline
	ct.addToCache(cmd)

	// The timed_out transition writes `commands`, then the DLQ enqueue inserts.
	mock.ExpectExec(`UPDATE commands`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO dead_letter_queue`).WillReturnResult(sqlmock.NewResult(1, 1))

	if err := ct.handleTimeout(context.Background(), cmd.ID); err != nil {
		t.Fatalf("handleTimeout: %v", err)
	}
	if cmd.GetState() != CommandStateTimedOut {
		t.Fatalf("state = %s, want timed_out", cmd.GetState())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a failed peer.remove was not enqueued to the DLQ: %v", err)
	}
}

// finalizeTrackedPeerRemove re-homes the two-phase PHASE 2 finalizer onto the
// command-completion path. On success it deletes the (still-pending) row; on
// failure it does nothing, leaving the row for a fenced DLQ retry; and it ignores
// any other command type.
func TestCtdFinalizeTrackedPeerRemove(t *testing.T) {
	t.Run("success deletes the pending peer row", func(t *testing.T) {
		g, mock := ctdGateway(t)
		mock.ExpectExec(`DELETE FROM wireguard_peers`).
			WithArgs(42).
			WillReturnResult(sqlmock.NewResult(0, 1))

		cmd := NewCommand(CommandTypePeerRemove, CommandPayload{}, "agent-1", "u-1", "admin")
		yes := true
		cmd.Success = &yes
		cmd.Metadata["peer_id"] = 42

		g.finalizeTrackedPeerRemove(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a successful peer.remove did not finalize the row delete: %v", err)
		}
	})

	t.Run("failure leaves the row for a fenced DLQ retry", func(t *testing.T) {
		g, mock := ctdGateway(t)
		// No DB expectation is set: a failed removal must NOT delete the row, so
		// the pending_deletion marker survives for the fenced retry.
		cmd := NewCommand(CommandTypePeerRemove, CommandPayload{}, "agent-1", "u-1", "admin")
		no := false
		cmd.Success = &no
		cmd.Metadata["peer_id"] = 42

		g.finalizeTrackedPeerRemove(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a failed peer.remove touched the database: %v", err)
		}
	})

	t.Run("wrong command type is a no-op", func(t *testing.T) {
		g, mock := ctdGateway(t)
		cmd := NewCommand(CommandTypeSystemStatus, CommandPayload{}, "agent-1", "u-1", "admin")
		yes := true
		cmd.Success = &yes
		cmd.Metadata["peer_id"] = 42

		g.finalizeTrackedPeerRemove(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("finalize acted on a non-peer.remove command: %v", err)
		}
	})
}

// The completion hook must actually be invoked by CompleteCommand -- this guards
// against a future edit dropping the call, which would silently leave every
// tracked peer.remove stuck pending_deletion.
func TestCtdCompleteCommandInvokesCompletionHook(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`UPDATE commands`).WillReturnResult(sqlmock.NewResult(0, 1))

	var fired *Command
	g.commandTracker.SetCompletionHook(func(cmd *Command) { fired = cmd })

	cmd := NewCommand(CommandTypeSystemStatus, CommandPayload{}, "agent-1", "u-1", "admin")
	cmd.State = CommandStateExecuting // executing -> success is a legal completion
	g.commandTracker.addToCache(cmd)

	if err := g.commandTracker.CompleteCommand(context.Background(), cmd.ID, true, "", nil); err != nil {
		t.Fatalf("CompleteCommand: %v", err)
	}
	if fired == nil {
		t.Fatal("the completion hook was not invoked by CompleteCommand")
	}
	if fired.ID != cmd.ID {
		t.Fatalf("hook received command %s, want %s", fired.ID, cmd.ID)
	}
}

// ---------------------------------------------------------------------------
// suricata.install: a REAL install-class command migrated onto the tracked path
// ---------------------------------------------------------------------------

// The representative migrated command persists a `commands` row BEFORE it leaves
// the gateway -- the FK precondition for the DLQ and the whole reason for the
// migration: a lost install used to return an HTTP "initiated" for work the agent
// never received. The payload carries exactly the keys suricataInstall reads
// (interface, home_net), plus session_id for the independent progress stream.
func TestCtdSuricataInstallDispatchPersistsTrackedRow(t *testing.T) {
	if !IsTrackedCommandType(CommandTypeSuricataInstall) {
		t.Fatal("suricata.install must be on the tracked ingress allowlist")
	}

	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	commandCh := make(chan GatewayMessage, 1)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	cmd, err := g.DispatchTrackedCommand(context.Background(), TrackedDispatchRequest{
		CommandType: CommandTypeSuricataInstall,
		Payload: CommandPayload{
			"session_id": "sess-1",
			"interface":  "eth0",
			"home_net":   "10.0.0.0/24",
		},
		AgentID:  "agent-1",
		UserID:   "u-1",
		Username: "admin",
	})
	if err != nil {
		t.Fatalf("DispatchTrackedCommand: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("command was not persisted before dispatch: %v", err)
	}
	if _, err := g.commandTracker.GetCommand(cmd.ID); err != nil {
		t.Fatalf("command is not tracked: %v", err)
	}
	if cmd.CommandType != CommandTypeSuricataInstall {
		t.Fatalf("command_type = %s, want %s", cmd.CommandType, CommandTypeSuricataInstall)
	}
	if cmd.Payload["interface"] != "eth0" || cmd.Payload["home_net"] != "10.0.0.0/24" {
		t.Fatalf("payload missing the keys suricataInstall reads: %v", cmd.Payload)
	}

	// command_id is what makes the agent route this to its acknowledging handler
	// (and then to the suricata_install legacy handler) instead of the legacy
	// fire-and-forget switch.
	select {
	case msg := <-commandCh:
		if msg.Data["command_type"] != string(CommandTypeSuricataInstall) {
			t.Fatalf("dispatched command_type = %v, want %s", msg.Data["command_type"], CommandTypeSuricataInstall)
		}
		if msg.Data["command_id"] != cmd.ID.String() {
			t.Fatalf("dispatched command_id = %v, want %s", msg.Data["command_id"], cmd.ID)
		}
	default:
		t.Fatal("nothing was dispatched to the agent")
	}
}

// suricata.install is INSTALL-CLASS: it is tracked (so its outcome is recorded)
// but blacklisted from retry, exactly like system_upgrade. A retryable command
// (peer.remove) is enqueued to the DLQ when it fails; a blacklisted one is not --
// this proves both halves of the classification are wired.
func TestCtdSuricataInstallIsBlacklistedNotEnqueued(t *testing.T) {
	// Classification: blacklisted, never retryable; peer.remove stays retryable.
	if !dlqNeverRetryCommandTypes[CommandTypeSuricataInstall] {
		t.Fatal("suricata.install must be on the DLQ blacklist")
	}
	if isDLQRetryableCommandType(CommandTypeSuricataInstall) {
		t.Fatal("suricata.install must NOT be DLQ-retryable (install-class, unfenceable singleton)")
	}
	if !isDLQRetryableCommandType(CommandTypePeerRemove) {
		t.Fatal("peer.remove must remain DLQ-retryable, to contrast with the blacklisted install")
	}

	g, mock := ctdGateway(t)
	ct := g.commandTracker
	ct.dlq = NewDeadLetterQueueManager(ct.db)

	cmd := NewCommand(CommandTypeSuricataInstall,
		CommandPayload{"interface": "eth0", "home_net": "10.0.0.0/24"},
		"agent-1", "u-1", "admin")
	cmd.CreatedAt = time.Now().Add(-2 * time.Second) // past the 500ms ack deadline
	ct.addToCache(cmd)

	// Only the timed_out transition writes `commands`. There must be NO
	// dead_letter_queue INSERT: a blacklisted command is tracked, never enqueued.
	// sqlmock fails ExpectationsWereMet on any unexpected Exec, so an accidental
	// enqueue would fail this test.
	mock.ExpectExec(`UPDATE commands`).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := ct.handleTimeout(context.Background(), cmd.ID); err != nil {
		t.Fatalf("handleTimeout: %v", err)
	}
	if cmd.GetState() != CommandStateTimedOut {
		t.Fatalf("state = %s, want timed_out", cmd.GetState())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a blacklisted suricata.install was enqueued to the DLQ (it must not be): %v", err)
	}
}

// The per-type execution budget must exceed the work suricata.install actually
// does (apt install + suricata-update download + service bring-up), or the
// tracker declares a healthy, still-running install timed_out.
func TestCtdSuricataInstallExecutionTimeoutIsGenerous(t *testing.T) {
	got := ExecutionTimeoutMsFor(CommandTypeSuricataInstall)
	if got <= DefaultExecutionTimeoutMs {
		t.Fatalf("suricata.install exec budget %dms <= default %dms: a real install would be reported as a false timeout",
			got, DefaultExecutionTimeoutMs)
	}
	cmd := NewCommand(CommandTypeSuricataInstall, CommandPayload{}, "a1", "u-1", "admin")
	if cmd.ExecutionTimeoutMs != got {
		t.Fatalf("NewCommand did not apply the suricata.install budget: %d != %d", cmd.ExecutionTimeoutMs, got)
	}
}

// ---------------------------------------------------------------------------
// GET-by-id route pattern
// ---------------------------------------------------------------------------

// The route was /api/v1/commands/{id:[0-9]+} while commands.id is a uuid, so it
// could never match: GET-by-id was unreachable. It must now match a uuid -- and
// the literal /stats route must not be swallowed by the bare {id} pattern.
func TestCtdCommandRoutePatterns(t *testing.T) {
	g, _ := ctdGateway(t)
	router := mux.NewRouter()
	g.RegisterCommandTrackingRoutes(router, &AuthMiddleware{gateway: g})

	tests := []struct {
		name     string
		path     string
		wantTmpl string
	}{
		{"uuid id matches the by-id route", "/api/v1/commands/" + uuid.New().String(), "/api/v1/commands/{id}"},
		{"stats is not swallowed by {id}", "/api/v1/commands/stats", "/api/v1/commands/stats"},
		{"agent route still matches", "/api/v1/commands/agent/a1", "/api/v1/commands/agent/{agent_id}"},
		{"list route still matches", "/api/v1/commands", "/api/v1/commands"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			var match mux.RouteMatch
			if !router.Match(req, &match) {
				t.Fatalf("no route matched %s", tt.path)
			}
			tmpl, err := match.Route.GetPathTemplate()
			if err != nil {
				t.Fatalf("GetPathTemplate: %v", err)
			}
			if tmpl != tt.wantTmpl {
				t.Fatalf("%s matched %q, want %q", tt.path, tmpl, tt.wantTmpl)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// scanCommandRow against a NULL error_message (the live DB contains one)
// ---------------------------------------------------------------------------

// commands.error_message and commands.metadata are nullable and the INSERT sets
// NEITHER, so every freshly created command has error_message = NULL until its
// first state update. Scanning that into a plain string fails, and both callers
// swallow the scan error and `continue` -- so LoadCommandsFromDB silently
// skipped exactly the pending commands it exists to restore after a restart.
func TestCtdScanCommandRowHandlesNullErrorMessageAndMetadata(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	columns := []string{
		"id", "command_type", "command_payload", "agent_id", "interface_id", "peer_id",
		"state", "initiated_by_user_id", "initiated_by_username",
		"created_at", "acknowledged_at", "executing_at", "completed_at",
		"acknowledgment_timeout_ms", "execution_timeout_ms",
		"success", "error_message", "result_data", "pre_state", "post_state",
		"retry_count", "max_retries", "parent_command_id", "metadata",
		"deleted_at", "updated_at",
	}

	id := uuid.New()
	now := time.Now()
	// A freshly INSERTed, never-updated pending command, exactly as the INSERT
	// leaves it: error_message NULL, metadata NULL.
	rows := sqlmock.NewRows(columns).AddRow(
		id, "system.status", []byte(`{}`), "agent-1", nil, nil,
		"pending", "u-1", "admin",
		now, nil, nil, nil,
		500, 10000,
		nil, nil, nil, nil, nil,
		0, 3, nil, nil,
		nil, now,
	)
	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	sqlRows, err := db.Query("SELECT")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer sqlRows.Close()
	if !sqlRows.Next() {
		t.Fatal("no row")
	}

	tracker := &CommandTracker{db: db}
	cmd, err := tracker.scanCommandRow(sqlRows)
	if err != nil {
		t.Fatalf("scanCommandRow failed on a NULL error_message/metadata row: %v "+
			"(this row shape exists in the live commands table)", err)
	}
	if cmd.ID != id {
		t.Fatalf("id = %s, want %s", cmd.ID, id)
	}
	if cmd.ErrorMessage != "" {
		t.Fatalf("ErrorMessage = %q, want empty", cmd.ErrorMessage)
	}
	if cmd.Metadata == nil {
		t.Fatal("Metadata must be a usable empty map, not nil")
	}
	if cmd.GetState() != CommandStatePending {
		t.Fatalf("state = %s, want pending", cmd.GetState())
	}
}

// ===========================================================================
// WAVE 3 -- interfaces / peers migrated onto the tracked path
// ===========================================================================

// ctdWave3TrackedTypes is every WAVE-3 command type, so the registration
// assertions below cannot silently miss one that was added later.
func ctdWave3TrackedTypes() []CommandType {
	return []CommandType{
		CommandTypeInterfaceStart,
		CommandTypeInterfaceStop,
		CommandTypeInterfaceRestart,
		CommandTypePeerAdd,
		CommandTypeOpenVPNStart,
		CommandTypeOpenVPNStop,
		CommandTypeOpenVPNRestart,
		CommandTypeOpenVPNReload,
		CommandTypeOpenVPNInterfaceUpdate,
		CommandTypeOpenVPNInterfaceDelete,
		CommandTypeOverlayNamespaceDelete,
		CommandTypeOverlayNamespaceRename,
	}
}

// A HALF-WIRED command type is the failure this whole contract exists to
// prevent: a dispatch site that sends a type the allowlist does not contain is
// rejected at runtime with "command type is not dispatchable on the tracked
// path" -- i.e. the operation simply stops working, and only in production.
// Every WAVE-3 type must be in BOTH the map and the ordered slice, must own an
// execution budget, and must have been deliberately classified for replay.
func TestCtdWave3TypesAreFullyRegistered(t *testing.T) {
	ordered := make(map[CommandType]bool, len(TrackedCommandTypes()))
	for _, commandType := range TrackedCommandTypes() {
		ordered[commandType] = true
	}

	for _, commandType := range ctdWave3TrackedTypes() {
		t.Run(string(commandType), func(t *testing.T) {
			if !IsTrackedCommandType(commandType) {
				t.Fatalf("%s is not on the tracked allowlist: DispatchTrackedCommand "+
					"would reject every dispatch of it at runtime", commandType)
			}
			if !ordered[commandType] {
				t.Fatalf("%s is in trackedCommandTypes but missing from the ordered "+
					"TrackedCommandTypes() slice, so it is invisible to API discovery", commandType)
			}
			// Each of these drives systemd / wg-quick / a config rewrite, so none may
			// sit on the bare 30s default and manufacture a false timed_out -- the
			// verdict that feeds the DLQ. openvpn.reload is the one exception: it is a
			// single SIGHUP.
			if commandType != CommandTypeOpenVPNReload {
				if got := ExecutionTimeoutMsFor(commandType); got <= DefaultExecutionTimeoutMs {
					t.Fatalf("%s has execution budget %dms (<= the %dms default): a healthy, "+
						"still-running command would be reported timed_out",
						commandType, got, DefaultExecutionTimeoutMs)
				}
			}
			// Fails closed on the classification: every tracked type must have been
			// deliberately sorted into retry-safe or refused.
			retryable := dlqRetryableCommandTypes[commandType]
			refused := dlqNeverRetryCommandTypes[commandType] || dlqRollbackOwnedCommandTypes[commandType]
			if retryable == refused {
				t.Fatalf("%s is classified neither exactly retryable nor exactly refused "+
					"(retryable=%v refused=%v): its replay safety was never decided",
					commandType, retryable, refused)
			}
		})
	}
}

// peer.add is the headline migration: the ORIGINAL fire-and-forget hole. The row
// must exist BEFORE the command leaves the gateway (the FK precondition for the
// DLQ), the payload must carry exactly what addPeerToInterface reads, and the
// message must carry a command_id.
func TestCtdPeerAddDispatchPersistsTrackedRow(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	commandCh := make(chan GatewayMessage, 1)
	// The ID FIELD (not just the map key) must match: dispatchCommandToAgent
	// resolves via GetAgentByID, which matches on the field.
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	ctx := context.WithValue(context.Background(), ctxKeyUserEmail, "admin@example.com")
	err := g.sendAddPeerCommand(ctx, "agent-1", 42, AddPeerWebSocketPayload{
		InterfaceName:      "wg0",
		PublicKey:          "PUBKEYPUBKEYPUBKEY==",
		WgInterfaceIP:      "10.8.0.2/32",
		AllowedIPs:         []string{"10.8.0.2/32"},
		ObfuscationEnabled: true,
	})
	if err != nil {
		t.Fatalf("sendAddPeerCommand: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("peer.add was not persisted before dispatch: %v", err)
	}

	select {
	case msg := <-commandCh:
		if msg.Data["command_type"] != string(CommandTypePeerAdd) {
			t.Fatalf("dispatched command_type = %v, want %s", msg.Data["command_type"], CommandTypePeerAdd)
		}
		// command_id is what routes this to the agent's acknowledging handler
		// instead of the legacy fire-and-forget switch.
		if msg.Data["command_id"] == nil || msg.Data["command_id"] == "" {
			t.Fatal("dispatched message carries no command_id: the agent would route it " +
				"to the legacy switch and never report an outcome")
		}
		// broadcastToAgent marshals the command and unmarshals it back into a
		// generic map, so the payload arrives as map[string]interface{} -- this is
		// the shape the agent actually receives.
		payload, ok := msg.Data["payload"].(map[string]interface{})
		if !ok {
			t.Fatalf("payload has unexpected type %T", msg.Data["payload"])
		}
		// These are the exact keys AddPeerWebSocketPayload's JSON produces and
		// addPeerToInterface reads. A silent rename here breaks the agent.
		for key, want := range map[string]interface{}{
			"interface_name":      "wg0",
			"public_key":          "PUBKEYPUBKEYPUBKEY==",
			"wg_interface_ip":     "10.8.0.2/32",
			"obfuscation_enabled": true,
		} {
			if payload[key] != want {
				t.Fatalf("payload[%q] = %v, want %v", key, payload[key], want)
			}
		}
	default:
		t.Fatal("nothing was dispatched to the agent")
	}
}

// The tracked peer.add must still tell rollbackPeerCreation the truth. Every
// DispatchTrackedCommand error refuses BEFORE the wire, so every one of them is
// a provably-never-dispatched error -- which is what lets the rollback simply
// delete the row instead of reaching out to the agent.
func TestCtdPeerAddOfflineAgentIsNeverDispatched(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	err := g.sendAddPeerCommand(context.Background(), "agent-offline", 42, AddPeerWebSocketPayload{
		InterfaceName: "wg0",
		PublicKey:     "PUBKEYPUBKEYPUBKEY==",
	})
	if err == nil {
		t.Fatal("dispatch to an offline agent reported success")
	}
	if !errors.Is(err, errPeerNeverDispatched) {
		t.Fatalf("error is not errPeerNeverDispatched: %v. rollbackPeerCreation would "+
			"then assume the peer MIGHT be live on the agent and take the "+
			"ask-the-agent path for a command that provably never left the gateway", err)
	}
	// The underlying error must stay in the chain too: the caller distinguishes a
	// 504 from a 500 with errors.Is(err, context.DeadlineExceeded), and flattening
	// the cause to %v would silently make that branch unreachable.
	if !errors.Is(err, ErrAgentNotFound) {
		t.Fatalf("the underlying dispatch error was flattened out of the chain: %v. "+
			"The caller's errors.Is checks on the cause stop working.", err)
	}

	// The row still had to be written: that is what records the attempt.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("an offline-agent peer.add was not persisted: %v", err)
	}
}

// peer.add is ROLLBACK-OWNED, so a failure must NOT be enqueued to the DLQ --
// rollbackPeerCreation already deleted the row, and a retry would push the peer
// back onto the interface with no database row behind it.
//
// This is the blacklist half of the retryable-vs-refused pair; the retryable
// half is TestCtdOpenVPNDeleteFailedDispatchEnqueuesToDLQ below. Both drive the
// SAME code path (handleTimeout -> maybeEnqueueFailedCommand), so the difference
// is attributable to the classification alone.
func TestCtdPeerAddFailedDispatchIsNotEnqueuedToDLQ(t *testing.T) {
	if isDLQRetryableCommandType(CommandTypePeerAdd) {
		t.Fatal("peer.add must never be DLQ-retryable: its dispatch site owns a compensating rollback")
	}

	g, mock := ctdGateway(t)
	ct := g.commandTracker
	ct.dlq = NewDeadLetterQueueManager(ct.db) // as NewCommandTracker does

	cmd := NewCommand(CommandTypePeerAdd,
		CommandPayload{"interface_name": "wg0", "public_key": "PUBKEY=="},
		"agent-1", "u-1", "admin")
	cmd.CreatedAt = time.Now().Add(-2 * time.Second) // past the 500ms ack deadline
	ct.addToCache(cmd)

	// ONLY the timed_out transition writes. No dead-letter insert is expected;
	// sqlmock fails the test if one is issued.
	mock.ExpectExec(`UPDATE commands`).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := ct.handleTimeout(context.Background(), cmd.ID); err != nil {
		t.Fatalf("handleTimeout: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a rollback-owned peer.add was enqueued to the DLQ: %v", err)
	}
}

// The retryable half of the pair: openvpn.interface.delete IS enqueued. A lost
// delete is otherwise unrecoverable -- the DB row is dropped unconditionally at
// the dispatch site, so nothing is left that knows the orphan on the box exists.
func TestCtdOpenVPNDeleteFailedDispatchEnqueuesToDLQ(t *testing.T) {
	if !isDLQRetryableCommandType(CommandTypeOpenVPNInterfaceDelete) {
		t.Fatal("openvpn.interface.delete must be DLQ-retryable (idempotent AND fenced) " +
			"for this increment to be meaningful")
	}
	// Its siblings must NOT be: they have no honest fence.
	for _, refused := range []CommandType{
		CommandTypeOpenVPNRestart,
		CommandTypeOpenVPNReload,
		CommandTypeOpenVPNInterfaceUpdate,
		CommandTypeInterfaceStart,
		CommandTypeInterfaceStop,
		CommandTypeInterfaceRestart,
		CommandTypeOverlayNamespaceRename,
	} {
		if isDLQRetryableCommandType(refused) {
			t.Fatalf("%s must NOT be DLQ-retryable: it has no per-object desired state to fence on", refused)
		}
	}

	g, mock := ctdGateway(t)
	ct := g.commandTracker
	ct.dlq = NewDeadLetterQueueManager(ct.db)

	cmd := NewCommand(CommandTypeOpenVPNInterfaceDelete,
		CommandPayload{"interface_name": "tun0"},
		"agent-1", "u-1", "admin")
	cmd.CreatedAt = time.Now().Add(-2 * time.Second)
	ct.addToCache(cmd)

	mock.ExpectExec(`UPDATE commands`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO dead_letter_queue`).WillReturnResult(sqlmock.NewResult(1, 1))

	if err := ct.handleTimeout(context.Background(), cmd.ID); err != nil {
		t.Fatalf("handleTimeout: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a failed openvpn.interface.delete was not enqueued to the DLQ: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Fences for the WAVE-3 mutating retryable types
// ---------------------------------------------------------------------------

// ctdFenceWorker builds a DLQRetryWorker whose fence reads the sqlmock DB.
func ctdFenceWorker(t *testing.T) (*DLQRetryWorker, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &DLQRetryWorker{dlq: NewDeadLetterQueueManager(db)}, mock
}

func ctdEntry(commandType CommandType, payload map[string]interface{}) *DeadLetterQueueEntry {
	return &DeadLetterQueueEntry{
		AgentID:     "agent-1",
		CommandType: string(commandType),
		Metadata:    map[string]interface{}{dlqMetadataPayloadKey: payload},
	}
}

// The OpenVPN start/stop fence: replay only while the row still carries the
// status the queued command was dispatched to achieve. This is what stops a
// dead-lettered stop from taking down a service the operator has since
// deliberately started.
func TestCtdOpenVPNStatusFence(t *testing.T) {
	t.Run("holds while the requested status still stands", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM openvpn_interfaces`).
			WithArgs("agent-1", "tun0", "active").
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeOpenVPNStart,
			ctdEntry(CommandTypeOpenVPNStart, map[string]interface{}{"interface_name": "tun0"}))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if !holds {
			t.Fatal("fence refused a start whose 'active' intent is still recorded: " +
				"the retry that would fix a lying DB never happens")
		}
	})

	t.Run("refuses once the opposite verb has been issued", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		// The row no longer says 'inactive' -> somebody started it again.
		mock.ExpectQuery(`FROM openvpn_interfaces`).
			WithArgs("agent-1", "tun0", "inactive").
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

		holds, reason, err := w.evaluateFence(context.Background(), CommandTypeOpenVPNStop,
			ctdEntry(CommandTypeOpenVPNStop, map[string]interface{}{"interface_name": "tun0"}))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if holds {
			t.Fatal("fence admitted a STALE stop: replaying it would take down a service " +
				"that was deliberately started since")
		}
		if !strings.Contains(reason, "tun0") {
			t.Fatalf("cancellation reason does not name the object: %q", reason)
		}
	})

	t.Run("a database error refuses rather than dispatching unverified", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM openvpn_interfaces`).WillReturnError(errors.New("db down"))

		_, _, err := w.evaluateFence(context.Background(), CommandTypeOpenVPNStart,
			ctdEntry(CommandTypeOpenVPNStart, map[string]interface{}{"interface_name": "tun0"}))
		if err == nil {
			t.Fatal("an unverifiable fence returned no error: fenceEntry would treat it as " +
				"a pass and dispatch an unverified mutation")
		}
	})
}

// The OpenVPN delete fence, mirroring InterfaceDeleteIntentHolds: the row coming
// BACK means the interface was re-created, so replaying the queued delete would
// destroy a live, wanted interface.
func TestCtdOpenVPNDeleteFence(t *testing.T) {
	t.Run("holds while the interface is still gone", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM openvpn_interfaces`).
			WithArgs("agent-1", "tun0").
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeOpenVPNInterfaceDelete,
			ctdEntry(CommandTypeOpenVPNInterfaceDelete, map[string]interface{}{"interface_name": "tun0"}))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if !holds {
			t.Fatal("fence refused a delete whose interface is still absent from the DB: " +
				"the orphan on the box is never cleaned up")
		}
	})

	t.Run("refuses once the interface exists again", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM openvpn_interfaces`).
			WithArgs("agent-1", "tun0").
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeOpenVPNInterfaceDelete,
			ctdEntry(CommandTypeOpenVPNInterfaceDelete, map[string]interface{}{"interface_name": "tun0"}))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if holds {
			t.Fatal("fence admitted a STALE delete: replaying it would destroy an interface " +
				"that was re-created since")
		}
	})
}

// The overlay namespace delete fence is keyed on the PEER, not an interface
// name -- an overlay namespace has no interface of its own. This also proves
// evaluateFence does not demand an interface name from a payload that has none.
func TestCtdOverlayNamespaceDeleteFence(t *testing.T) {
	t.Run("holds while no live peer row exists", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM wireguard_peers`).
			WithArgs(42).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeOverlayNamespaceDelete,
			ctdEntry(CommandTypeOverlayNamespaceDelete,
				map[string]interface{}{"peer_id": 42, "peer_name": "exit1"}))
		if err != nil {
			t.Fatalf("evaluateFence: %v (a peer-keyed payload carries no interface name; "+
				"the fence must not demand one)", err)
		}
		if !holds {
			t.Fatal("fence refused a teardown whose peer is still gone/pending: " +
				"the orphan namespace is never cleaned up")
		}
	})

	t.Run("refuses once the peer is live again", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM wireguard_peers`).
			WithArgs(42).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		holds, _, err := w.evaluateFence(context.Background(), CommandTypeOverlayNamespaceDelete,
			ctdEntry(CommandTypeOverlayNamespaceDelete, map[string]interface{}{"peer_id": 42}))
		if err != nil {
			t.Fatalf("evaluateFence: %v", err)
		}
		if holds {
			t.Fatal("fence admitted a STALE overlay teardown: replaying it would tear down " +
				"a peer that was restored since")
		}
	})

	t.Run("a payload with no usable peer_id refuses", func(t *testing.T) {
		w, _ := ctdFenceWorker(t)
		_, _, err := w.evaluateFence(context.Background(), CommandTypeOverlayNamespaceDelete,
			ctdEntry(CommandTypeOverlayNamespaceDelete, map[string]interface{}{"peer_name": "exit1"}))
		if err == nil {
			t.Fatal("a payload with no peer_id was accepted: the mutation is unverifiable " +
				"and must not be dispatched")
		}
	})

	// peer_id survives a JSON round-trip through the commands table as a float64.
	// If the fence only accepted int, every post-restart retry would refuse.
	t.Run("tolerates the float64 a JSON round-trip produces", func(t *testing.T) {
		w, mock := ctdFenceWorker(t)
		mock.ExpectQuery(`FROM wireguard_peers`).
			WithArgs(42).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

		if _, _, err := w.evaluateFence(context.Background(), CommandTypeOverlayNamespaceDelete,
			ctdEntry(CommandTypeOverlayNamespaceDelete,
				map[string]interface{}{"peer_id": float64(42)})); err != nil {
			t.Fatalf("evaluateFence with a float64 peer_id: %v", err)
		}
	})
}

// ---------------------------------------------------------------------------
// WAVE-3 completion hooks
// ---------------------------------------------------------------------------

// The interface-control status write used to live in the requestID-keyed
// handleInterfaceCommandResponse, which never fires for a tracked command.
// Without this hook a started interface would sit 'inactive' forever.
func TestCtdFinalizeTrackedInterfaceControl(t *testing.T) {
	t.Run("success writes the resulting status", func(t *testing.T) {
		for _, tc := range []struct {
			commandType CommandType
			wantStatus  string
		}{
			{CommandTypeInterfaceStart, "active"},
			{CommandTypeInterfaceStop, "inactive"},
			{CommandTypeInterfaceRestart, "active"}, // a restart ends up active
		} {
			t.Run(string(tc.commandType), func(t *testing.T) {
				g, mock := ctdGateway(t)
				mock.ExpectExec(`UPDATE wireguard_interfaces`).
					WithArgs(tc.wantStatus, 7).
					WillReturnResult(sqlmock.NewResult(0, 1))

				cmd := NewCommand(tc.commandType, CommandPayload{}, "agent-1", "u-1", "admin")
				yes := true
				cmd.Success = &yes
				cmd.Metadata["interface_id"] = 7

				g.finalizeTrackedInterfaceControl(cmd)

				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatalf("a successful %s did not write the interface status: %v", tc.commandType, err)
				}
			})
		}
	})

	t.Run("failure writes nothing", func(t *testing.T) {
		// No DB expectation: claiming a state the agent did not confirm is the lie
		// the legacy responder correctly avoided, and this must too.
		g, mock := ctdGateway(t)
		cmd := NewCommand(CommandTypeInterfaceStart, CommandPayload{}, "agent-1", "u-1", "admin")
		no := false
		cmd.Success = &no
		cmd.Metadata["interface_id"] = 7

		g.finalizeTrackedInterfaceControl(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a FAILED interface.start wrote a status: %v", err)
		}
	})

	t.Run("wrong command type is a no-op", func(t *testing.T) {
		g, mock := ctdGateway(t)
		cmd := NewCommand(CommandTypeSystemStatus, CommandPayload{}, "agent-1", "u-1", "admin")
		yes := true
		cmd.Success = &yes
		cmd.Metadata["interface_id"] = 7

		g.finalizeTrackedInterfaceControl(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("finalize acted on a non-interface-control command: %v", err)
		}
	})
}

// The peer.add hook makes good on a promise the code has been making in a
// comment and NOT keeping: the old dispatch minted a requestID it registered
// nowhere, so an agent-reported failure never reverted in_config_file and the
// database kept claiming the peer was live in the interface config.
func TestCtdFinalizeTrackedPeerAdd(t *testing.T) {
	t.Run("agent-reported failure reverts in_config_file", func(t *testing.T) {
		g, mock := ctdGateway(t)
		mock.ExpectExec(`UPDATE wireguard_peers`).
			WithArgs(42).
			WillReturnResult(sqlmock.NewResult(0, 1))

		cmd := NewCommand(CommandTypePeerAdd, CommandPayload{}, "agent-1", "u-1", "admin")
		no := false
		cmd.Success = &no
		cmd.Metadata["peer_id"] = 42

		g.finalizeTrackedPeerAdd(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a failed peer.add left in_config_file=true: the DB keeps claiming a "+
				"peer is in the conf when it is not: %v", err)
		}
	})

	t.Run("success leaves the optimistic flag alone", func(t *testing.T) {
		g, mock := ctdGateway(t)
		cmd := NewCommand(CommandTypePeerAdd, CommandPayload{}, "agent-1", "u-1", "admin")
		yes := true
		cmd.Success = &yes
		cmd.Metadata["peer_id"] = 42

		g.finalizeTrackedPeerAdd(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a successful peer.add touched the database: %v", err)
		}
	})
}

// The overlay namespace hooks re-home PHASE 2 of both two-phase commits off the
// requestID-keyed responder -- success finalizers AND failure rollbacks.
func TestCtdFinalizeTrackedOverlayNamespace(t *testing.T) {
	t.Run("delete success hard-deletes the pending peer row", func(t *testing.T) {
		g, mock := ctdGateway(t)
		mock.ExpectExec(`DELETE FROM wireguard_peers`).
			WithArgs(42).
			WillReturnResult(sqlmock.NewResult(0, 1))

		cmd := NewCommand(CommandTypeOverlayNamespaceDelete, CommandPayload{}, "agent-1", "u-1", "admin")
		yes := true
		cmd.Success = &yes
		cmd.Metadata["peer_id"] = 42

		g.finalizeTrackedOverlayNamespace(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a successful overlay delete did not finalize the row delete: %v", err)
		}
	})

	t.Run("delete failure reverts pending_deletion", func(t *testing.T) {
		g, mock := ctdGateway(t)
		mock.ExpectExec(`UPDATE wireguard_peers`).
			WithArgs(42).
			WillReturnResult(sqlmock.NewResult(0, 1))

		cmd := NewCommand(CommandTypeOverlayNamespaceDelete, CommandPayload{}, "agent-1", "u-1", "admin")
		no := false
		cmd.Success = &no
		cmd.Metadata["peer_id"] = 42

		g.finalizeTrackedOverlayNamespace(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a failed overlay delete did not restore the peer: %v", err)
		}
	})

	t.Run("rename success writes the new name and namespace", func(t *testing.T) {
		g, mock := ctdGateway(t)
		mock.ExpectExec(`UPDATE wireguard_peers`).
			WithArgs("new1", "ns-new1", 42).
			WillReturnResult(sqlmock.NewResult(0, 1))

		cmd := NewCommand(CommandTypeOverlayNamespaceRename, CommandPayload{}, "agent-1", "u-1", "admin")
		yes := true
		cmd.Success = &yes
		cmd.Metadata["peer_id"] = 42
		cmd.Metadata["old_peer_name"] = "old1"
		cmd.Metadata["new_peer_name"] = "new1"

		g.finalizeTrackedOverlayNamespace(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a successful rename did not complete the DB rename: %v", err)
		}
	})

	t.Run("rename failure reverts pending_rename", func(t *testing.T) {
		g, mock := ctdGateway(t)
		mock.ExpectExec(`UPDATE wireguard_peers`).
			WithArgs(42).
			WillReturnResult(sqlmock.NewResult(0, 1))

		cmd := NewCommand(CommandTypeOverlayNamespaceRename, CommandPayload{}, "agent-1", "u-1", "admin")
		no := false
		cmd.Success = &no
		cmd.Metadata["peer_id"] = 42
		cmd.Metadata["old_peer_name"] = "old1"
		cmd.Metadata["new_peer_name"] = "new1"

		g.finalizeTrackedOverlayNamespace(cmd)

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("a failed rename did not clear pending_rename: %v", err)
		}
	})
}

// The fan-out is the ONE hook the tracker gets. If a future edit installs a
// single finalizer directly again, every other tracked type silently stops
// finalizing -- so assert the installed hook reaches a WAVE-3 finalizer, and
// that it tolerates a gateway with no database rather than nil-panicking the
// tracker goroutine.
func TestCtdCompletionFanOutReachesWave3Finalizers(t *testing.T) {
	g, mock := ctdGateway(t)

	mock.ExpectExec(`UPDATE wireguard_interfaces`).
		WithArgs("active", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	cmd := NewCommand(CommandTypeInterfaceStart, CommandPayload{}, "agent-1", "u-1", "admin")
	yes := true
	cmd.Success = &yes
	cmd.Metadata["interface_id"] = 7

	g.finalizeTrackedCommand(cmd)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the completion fan-out did not reach finalizeTrackedInterfaceControl: %v", err)
	}

	bare := &Gateway{}
	bare.finalizeTrackedCommand(cmd)
}

// ---------------------------------------------------------------------------
// WAVE 4 -- IPSec PKI material
// ---------------------------------------------------------------------------

// ctdWave4TrackedTypes are the types WAVE 4 moved onto the tracked path.
func ctdWave4TrackedTypes() []CommandType {
	return []CommandType{
		CommandTypeIPSecLoadCA,
		CommandTypeIPSecLoadCert,
		CommandTypeIPSecLoadKey,
	}
}

// The half-wiring guard, for WAVE 4. A dispatch site that sends a type the
// allowlist does not contain is REJECTED at runtime -- the credential push simply
// stops working, and only in production.
func TestCtdWave4TypesAreFullyRegistered(t *testing.T) {
	ordered := make(map[CommandType]bool, len(TrackedCommandTypes()))
	for _, commandType := range TrackedCommandTypes() {
		ordered[commandType] = true
	}

	for _, commandType := range ctdWave4TrackedTypes() {
		t.Run(string(commandType), func(t *testing.T) {
			if !IsTrackedCommandType(commandType) {
				t.Fatalf("%s is not on the tracked allowlist: DispatchTrackedCommand "+
					"would reject every dispatch of it at runtime", commandType)
			}
			if !ordered[commandType] {
				t.Fatalf("%s is in trackedCommandTypes but missing from the ordered "+
					"TrackedCommandTypes() slice, so it is invisible to API discovery", commandType)
			}
			// Each writes a PEM through sudo and then reloads the ENTIRE swanctl
			// credential store into a live charon, so none may sit on the bare 30s
			// default and manufacture a false timed_out for a push that landed.
			if got := ExecutionTimeoutMsFor(commandType); got <= DefaultExecutionTimeoutMs {
				t.Fatalf("%s has execution budget %dms (<= the %dms default): a healthy, "+
					"still-running credential push would be reported timed_out",
					commandType, got, DefaultExecutionTimeoutMs)
			}
			// Fails closed on the classification.
			retryable := dlqRetryableCommandTypes[commandType]
			refused := dlqNeverRetryCommandTypes[commandType] || dlqRollbackOwnedCommandTypes[commandType]
			if retryable == refused {
				t.Fatalf("%s is classified neither exactly retryable nor exactly refused "+
					"(retryable=%v refused=%v): its replay safety was never decided",
					commandType, retryable, refused)
			}
		})
	}
}

// The headline of the wave: a lost cert/key push left IPSec unable to
// authenticate while the gateway reported success. The row must exist BEFORE the
// command leaves the gateway (the FK precondition for any dead-lettering), and
// the payload must carry exactly the keys ipsecLoadCertCommand reads.
func TestCtdIPSecLoadCADispatchPersistsTrackedRow(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	commandCh := make(chan GatewayMessage, 1)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	if err := g.deployIPSecCAToAgent("agent-1", 3, "My CA", "-----BEGIN CERTIFICATE-----"); err != nil {
		t.Fatalf("deployIPSecCAToAgent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the CA push was not persisted before dispatch: %v", err)
	}

	select {
	case msg := <-commandCh:
		if msg.Data["command_type"] != string(CommandTypeIPSecLoadCA) {
			t.Fatalf("dispatched command_type = %v, want %s",
				msg.Data["command_type"], CommandTypeIPSecLoadCA)
		}
		// command_id is what routes this to the agent's acknowledging handler (and
		// on to ipsec_load_cert) instead of the legacy fire-and-forget router.
		if msg.Data["command_id"] == nil || msg.Data["command_id"] == "" {
			t.Fatal("dispatched message carries no command_id: the agent would not track it")
		}
		payload, ok := msg.Data["payload"].(map[string]interface{})
		if !ok {
			t.Fatalf("payload has unexpected shape: %T", msg.Data["payload"])
		}
		// type=x509ca is what selects /etc/swanctl/x509ca on the agent. If this key
		// were wrong the CA would land in the leaf-cert directory and IKE would fail
		// to build a chain.
		if payload["type"] != "x509ca" {
			t.Fatalf("payload type = %v, want x509ca", payload["type"])
		}
		if payload["name"] == nil || payload["name"] == "" {
			t.Fatal("payload carries no name: the agent would write a timestamped file")
		}
	default:
		t.Fatal("nothing was dispatched to the agent")
	}
}

// Both halves of the wave's classification, proven against each other: the
// blacklisted PKI push is TRACKED but never enqueued on timeout, while a
// retryable type (peer.remove) IS enqueued. A blacklisted type that quietly
// enqueued would be replayed, which for a cert push means reverting a reissue or
// re-arming a revoked credential.
func TestCtdIPSecPKIIsBlacklistedNotEnqueued(t *testing.T) {
	for _, commandType := range ctdWave4TrackedTypes() {
		if !dlqNeverRetryCommandTypes[commandType] {
			t.Fatalf("%s must be on the DLQ blacklist", commandType)
		}
		if isDLQRetryableCommandType(commandType) {
			t.Fatalf("%s must NOT be DLQ-retryable: a PEM snapshot has no generation "+
				"stamp, so a replay cannot be told apart from a newer push", commandType)
		}
	}
	if !isDLQRetryableCommandType(CommandTypePeerRemove) {
		t.Fatal("peer.remove must remain DLQ-retryable, to contrast with the blacklisted PKI push")
	}

	g, mock := ctdGateway(t)
	ct := g.commandTracker
	ct.dlq = NewDeadLetterQueueManager(ct.db)

	cmd := NewCommand(CommandTypeIPSecLoadCert,
		CommandPayload{"type": "x509", "name": "client-a", "data": "-----BEGIN CERTIFICATE-----"},
		"agent-1", "u-1", "admin")
	cmd.CreatedAt = time.Now().Add(-2 * time.Second) // past the 500ms ack deadline
	ct.addToCache(cmd)

	// Only the timed_out transition writes `commands`. There must be NO
	// dead_letter_queue INSERT; sqlmock fails ExpectationsWereMet on any
	// unexpected Exec, so an accidental enqueue fails this test.
	mock.ExpectExec(`UPDATE commands`).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := ct.handleTimeout(context.Background(), cmd.ID); err != nil {
		t.Fatalf("handleTimeout: %v", err)
	}
	if cmd.GetState() != CommandStateTimedOut {
		t.Fatalf("state = %s, want timed_out", cmd.GetState())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("a blacklisted IPSec PKI push was enqueued to the DLQ (it must not be): %v", err)
	}
}

// The fence machinery must never be asked to vouch for a PKI push. These types
// are mutating, so if one were ever added to the retry allowlist without a fence
// the worker would refuse it -- but the honest invariant is that they are not on
// the allowlist at all. This pins the reason (no injective per-object key, and
// the DB retains the PEM of revoked certs), so admitting them later requires
// deleting a line that says why not.
func TestCtdIPSecPKIHasNoFenceBecauseItIsNotRetryable(t *testing.T) {
	for _, commandType := range ctdWave4TrackedTypes() {
		if dlqFencedCommandTypes[commandType] {
			t.Fatalf("%s is listed as fenced, but no honest fence exists for a PEM "+
				"snapshot: the sanitized-name key is not injective and revoked certs "+
				"keep their PEM. A fence here would prove nothing.", commandType)
		}
		if dlqReadOnlyRetryCommandTypes[commandType] {
			t.Fatalf("%s is marked read-only, but it writes a PEM and reloads swanctl", commandType)
		}
		// The worker's fail-closed default: an unfenced mutating type must not be
		// dispatchable by the retry path.
		if dlqRetryableCommandTypes[commandType] {
			t.Fatalf("%s is on the retry allowlist without a fence: evaluateFence would "+
				"refuse it, but it must not be enqueued in the first place", commandType)
		}
	}
}
