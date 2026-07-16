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
	cmd.CreatedAt = time.Now().Add(-2 * time.Second) // past the 500ms ack deadline

	if !cmd.IsTimedOut() {
		t.Fatalf("a pending system_upgrade (exec budget %dms) that was never acknowledged "+
			"is not timed out after 2s: an offline agent would hang for the full "+
			"execution budget", cmd.ExecutionTimeoutMs)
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
