package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DEAD LETTER QUEUE RETRY WORKER
// ============================================================================
//
// Retries tracked agent commands that failed for a TRANSIENT reason, with
// exponential backoff, a hard attempt limit, and an operator-visible outcome
// when the attempts are exhausted.
//
// SCOPE -- WHAT MAY BE RETRIED, AND WHY SO LITTLE:
//
// Only commands that own a row in the `commands` table can ever enter the DLQ
// (dead_letter_queue.command_id has a foreign key to commands(id)), so the queue
// covers exactly the TRACKED dispatch path. Of the types on that path, four are
// retryable and they fall into two classes:
//
//   - READ-ONLY (system_check_updates, system.status). They mutate nothing, so a
//     replay leaves a byte-identical end state. Unconditionally safe, unfenced.
//
//   - MUTATING BUT IDEMPOTENT AND FENCED (interface.delete, peer.remove). Their
//     agent handlers converge on re-run -- deleteWireguardInterface tolerates an
//     already-down interface, a missing conf and a missing systemd unit;
//     removeWireguardPeer tolerates an already-absent peer. So they cannot
//     DOUBLE-apply. What they CAN do is WRONG-apply: a retry fires minutes after
//     the failure and therefore replays STALE INTENT. See fenceEntry -- these two
//     are admitted only because that guard re-reads current database intent
//     immediately before re-dispatch and cancels the entry if it no longer holds.
//     Remove the fence and these two must leave the allowlist with it.
//
// Everything else is refused, by default and on purpose:
//
//   - system_upgrade is BLACKLISTED. It is mutating, long-running, and it times
//     out while still succeeding, so a retry would launch a second package
//     manager run against a held dpkg lock. The most dangerous retry in the
//     system.
//
//   - peer.add is ROLLBACK-OWNED. Its dispatch site already compensates by
//     deleting the peer row; a retry would resurrect the peer on the box without
//     a database row. Rollback wins. See dlqRollbackOwnedCommandTypes.
//
//   - interface.start / interface.stop are excluded because wg-quick's exit code
//     LIES on an already-up / already-down interface: the end state converges but
//     the handler reports Success:false, so a retry would manufacture a false
//     failure verdict for work that did land.
//
// The allowlist FAILS CLOSED: a type nobody has classified is not retryable.

const (
	// dlqMetadataPayloadKey stores the original command payload on the DLQ
	// entry so a retry can be rebuilt after a gateway restart, when the
	// in-memory command cache is gone.
	dlqMetadataPayloadKey = "payload"

	// dlqMetadataUsernameKey stores the initiating username (required by both
	// Command.Validate and AuditEvent.Validate).
	dlqMetadataUsernameKey = "initiated_by_username"

	// dlqMetadataEntryKey links a retry command back to its DLQ entry.
	dlqMetadataEntryKey = "dlq_entry_id"

	// dlqMetadataCommandMetaKey stores the original command's metadata. The
	// completion hooks read it: peer.remove finalizes the row by its peer_id.
	// Without it a retried peer.remove succeeded on the site, the hook logged
	// "no peer_id in metadata", the entry was resolved, and the peer row stayed
	// pending_deletion for good, shown in the console but gone from the site.
	dlqMetadataCommandMetaKey = "command_metadata"

	// dlqErrorCodeExecutionFailed marks an agent-reported execution failure.
	dlqErrorCodeExecutionFailed = "execution_failed"

	// dlqErrorCodeTimeout marks a command that never reported an outcome.
	dlqErrorCodeTimeout = "timeout"

	// dlqEventTypePermanentFailure is the audit/notification event type raised
	// when an entry exhausts its retries.
	dlqEventTypePermanentFailure = "dlq_command_permanent_failure"
)

const (
	// defaultDLQPollInterval matches the existing RoundRobinRotationWorker tick,
	// keeping worker cadence consistent across the gateway.
	defaultDLQPollInterval = 30 * time.Second

	// defaultDLQBatchSize caps how many entries one tick may claim.
	defaultDLQBatchSize = 20

	// defaultDLQStaleRetryTimeout is how long an entry may sit in 'retrying'
	// before the worker assumes the outcome was lost (gateway restart) and
	// feeds it back through the failure path.
	defaultDLQStaleRetryTimeout = 10 * time.Minute

	// dlqInflightDeadlineFactor multiplies a retry command's own timeouts to
	// derive how long the worker waits for its outcome before giving up on it.
	dlqInflightDeadlineFactor = 2
)

// dlqRetryableCommandTypes is the retry ALLOWLIST. It fails closed: a command
// type that is not listed here is never enqueued and never retried. Add a type
// only after proving that replaying it cannot double-apply a mutation and that
// it does not have a compensating rollback.
//
// The two MUTATING entries are admitted ONLY because the fencing guard below
// exists (see fenceEntry). Without it they must be removed: a retry replays
// intent that is minutes stale, and for these two that means deleting an
// interface -- or revoking a peer -- that was legitimately re-created in the
// meantime.
var dlqRetryableCommandTypes = map[CommandType]bool{
	// Read-only. Replaying them cannot change anything, so they need no fence.
	CommandType(MsgTypeSystemCheckUpdates): true,
	CommandTypeSystemStatus:                true,

	// Mutating, but idempotent AND fenced. deleteWireguardInterface tolerates an
	// already-down interface, a missing conf and a missing systemd unit, so a
	// replay converges instead of erroring.
	CommandTypeInterfaceDelete: true,

	// Mutating, but idempotent AND fenced. removeWireguardPeer tolerates an
	// already-absent peer (warning only) and still rewrites the conf, so a replay
	// converges. Retrying this one actively serves security: a peer.remove that
	// silently vanished leaves a REVOKED peer still authorized on the interface.
	CommandTypePeerRemove: true,

	// Mutating, but idempotent AND fenced. systemctl start/stop of an already
	// started/stopped OpenVPN service is a no-op that still exits 0, so -- unlike
	// wg-quick, whose exit code lies on an already-up interface -- a replay
	// converges AND reports the truth. They earn a fence because their dispatch
	// site persists the desired state before dispatching: the handler writes
	// openvpn_interfaces.status = 'active'/'inactive' whether or not the send
	// lands, which is exactly the DB-lies-about-the-service gap that makes these
	// worth retrying. OpenVPNInterfaceStatusIntentHolds re-reads that status
	// immediately before replay and cancels the entry if the operator has since
	// asked for the opposite.
	CommandTypeOpenVPNStart: true,
	CommandTypeOpenVPNStop:  true,

	// Mutating, but idempotent AND fenced -- the OpenVPN sibling of
	// interface.delete, admitted for the same reasons. Every step of
	// deleteOpenVPNInterfaceCommand tolerates an already-absent target (a missing
	// service, unit, conf or ccd dir is a logged warning, not an error), so a
	// replay converges. It is worth retrying because a lost delete is
	// unrecoverable by any other mechanism: the DB row is dropped
	// unconditionally at the dispatch site, and routing-state reconcilers key off
	// DB rows and never auto-delete state that is merely absent from the desired
	// set -- so the orphaned interface and its systemd unit would live on the box
	// forever with nothing left that knows about them.
	CommandTypeOpenVPNInterfaceDelete: true,

	// Mutating, but idempotent AND fenced. executeOverlayDelete tears down the
	// namespace, the conf and the interface and tolerates each already being
	// gone, so a replay after a partial delete converges. Fenced on the peer row
	// itself (OverlayNamespaceDeleteIntentHolds) rather than on an interface
	// name, because an overlay namespace's identity is its peer.
	CommandTypeOverlayNamespaceDelete: true,

	// ------------------------------------------------------------------
	// WAVE 5 -- declarative full-state pushes
	// ------------------------------------------------------------------
	//
	// Both are DECLARATIVE: the payload is the complete desired state, so
	// re-applying it converges rather than double-applying. dnsBlocklist.configure
	// is a full-state setter (it stops the old timer before installing the new
	// state); the tunnel reconcile skips tunnels already running with the right
	// config and rebinds the rest.
	//
	// Being declarative is also exactly what makes an UNFENCED replay dangerous --
	// it is the openvpn.interface.update trap: a snapshot cannot be told apart from
	// a newer one, so replaying a stale push silently reverts the newer value.
	// These two earn their retry ONLY because a real equality fence exists for
	// them, which openvpn.interface.update could not have:
	//
	//   - the dispatch site persists the desired state BEFORE dispatching (the
	//     blocklist upsert precedes the push; every tcp_tunnels writer commits
	//     before pushing), so the row is a durable record of intent;
	//   - the payload is an EXACT, INJECTIVE projection of that row -- 5 scalar
	//     fields against 5 columns for the blocklist, and the tunnel list is built
	//     by the very function the fence re-derives with.
	//
	// So "payload still equals the row" is a true freshness test, not an invented
	// one: any newer push changes the row and the fence cancels the stale entry.
	// See DNSBlocklistConfigIntentHolds / TCPTunnelsSyncIntentHolds.
	//
	// Retrying them serves the operator directly. A lost blocklist push leaves
	// ad/malware filtering OFF while the UI shows it on. A lost tunnels push leaves
	// a NAT-traversal tunnel dead on the box while the database says it exists --
	// and nothing else repairs either, because both are push-only with no periodic
	// reconciler.
	CommandTypeDNSBlocklistConfig: true,
	CommandTypeTCPTunnelsSync:     true,
}

// dlqRollbackOwnedCommandTypes are commands whose dispatch site already performs
// a COMPENSATING ROLLBACK when dispatch fails. Rollback wins; retry must never
// touch them.
//
// This is kept as its own set, rather than folded into the blacklist, so the
// invariant is structural instead of conventional: dlqRetryableCommandTypes and
// dlqRollbackOwnedCommandTypes are asserted disjoint (TestDLQRetryAndRollbackSetsAreDisjoint),
// which makes it impossible for the two recovery mechanisms to both fire for one
// command without a test going red.
//
// WHY ROLLBACK WINS, so nobody re-litigates it: rollbackPeerCreation
// (interfaces_peers_api.go) DELETES the peer's database row and frees its IP the
// moment dispatch fails. It is synchronous, it runs at the dispatch site, and it
// leaves the database consistent. A DLQ retry of peer.add would fire LATER and
// push that peer back into the agent's WireGuard config AFTER its database row
// was deleted -- an orphaned, fully authorized peer, live on the interface,
// invisible in the UI, holding an IP that has since been handed to someone else.
// Rollback is the mechanism that already runs and already tells the truth.
var dlqRollbackOwnedCommandTypes = map[CommandType]bool{
	CommandTypePeerAdd: true,
}

// dlqFencedCommandTypes are the MUTATING allowlisted types. Every one of them
// must have a case in evaluateFence; a mutating type that reaches the worker
// without one is refused rather than dispatched.
//
// The rule this encodes: a read-only command may be retried freely, a mutating
// command may be retried ONLY behind a fence. TestDLQMutatingRetryTypesAreFenced
// asserts that every allowlisted type is either read-only or listed here.
var dlqFencedCommandTypes = map[CommandType]bool{
	CommandTypeInterfaceDelete:        true,
	CommandTypePeerRemove:             true,
	CommandTypeOpenVPNStart:           true,
	CommandTypeOpenVPNStop:            true,
	CommandTypeOpenVPNInterfaceDelete: true,
	CommandTypeOverlayNamespaceDelete: true,
	CommandTypeDNSBlocklistConfig:     true,
	CommandTypeTCPTunnelsSync:         true,
}

// dlqReadOnlyRetryCommandTypes are the allowlisted types that mutate NOTHING.
// They are the only types exempt from the fence.
var dlqReadOnlyRetryCommandTypes = map[CommandType]bool{
	CommandType(MsgTypeSystemCheckUpdates): true,
	CommandTypeSystemStatus:                true,
}

// dlqNeverRetryCommandTypes is an explicit blacklist. Membership here is
// redundant with the allowlist (absence is already a refusal) and that is the
// point: it documents the types whose retry is actively dangerous, so that
// adding them to the allowlist requires deleting a line that says why not.
var dlqNeverRetryCommandTypes = map[CommandType]bool{
	// Mutating, long-running, and it TIMES OUT WHILE STILL SUCCEEDING: the
	// tracker's execution deadline is far shorter than a real package upgrade, so
	// a healthy apt run is marked timed_out while it is still holding the dpkg
	// lock. An automatic retry would then launch a SECOND package manager run
	// against that held lock. This is the single most dangerous retry in the
	// system; it is never enqueued and never replayed.
	CommandType(MsgTypeSystemUpgrade): true,

	// Install-class, exactly like system_upgrade: suricata.install runs a package
	// install plus a ruleset download and brings up the engine. It is long-running
	// and can time out while still succeeding, so an automatic retry would launch a
	// second package-manager run against a held lock. It is also a SINGLETON-service
	// operation with no per-object identity, so the fence machinery (which verifies
	// per-interface / per-peer intent) has nothing to check -- there is no safe way
	// to admit it to the retry allowlist. Tracked and outcome-visible, never
	// auto-replayed.
	CommandTypeSuricataInstall: true,

	// ------------------------------------------------------------------
	// WAVE 3 -- WireGuard interface control
	// ------------------------------------------------------------------
	//
	// interface.start / interface.stop: wg-quick's exit code LIES on an
	// already-up / already-down interface. The end state converges but the
	// handler reports Success:false, so a replay would manufacture a false
	// failure verdict for work that did land. On top of that there is nothing to
	// fence against: unlike the OpenVPN siblings, the WireGuard dispatch site
	// does NOT persist the requested state -- wireguard_interfaces.status is
	// written from the AGENT'S REPORTED outcome (finalizeTrackedInterfaceControl),
	// so it records what happened, not what was wanted. A fence keyed on it would
	// be checking the command's own result, which proves nothing about whether the
	// intent still holds. No honest fence exists; therefore no retry.
	CommandTypeInterfaceStart: true,
	CommandTypeInterfaceStop:  true,

	// interface.restart is worse than either: it is DISRUPTIVE and unconditional.
	// A restart is an imperative operator action, not a desired state -- there is
	// no per-object key anywhere in the database that says "this interface is
	// still meant to be restarted", so there is nothing a fence could re-read.
	// A replay minutes later would tear down a working tunnel for a request the
	// operator has long since forgotten about.
	CommandTypeInterfaceRestart: true,

	// ------------------------------------------------------------------
	// WAVE 3 -- OpenVPN
	// ------------------------------------------------------------------
	//
	// openvpn.restart / openvpn.reload: same reasoning as interface.restart.
	// Both are imperative, both bounce or re-read a LIVE service, and neither has
	// any persisted desired state to fence on -- openvpn_interfaces.status is
	// 'active' both before and after a restart, so it cannot distinguish "the
	// restart still needs doing" from "the restart already happened". Tracked and
	// outcome-visible, never auto-replayed.
	CommandTypeOpenVPNRestart: true,
	CommandTypeOpenVPNReload:  true,

	// openvpn.interface.update carries a full config SNAPSHOT taken at dispatch
	// time. That makes it declarative and safely re-appliable in isolation, which
	// is exactly what makes a retry dangerous: the payload cannot be distinguished
	// from a NEWER one. If a second update lands while the first is dead-lettered,
	// replaying the first silently REVERTS it -- the textbook stale-intent
	// wrong-apply the fence exists to stop. Fencing it would require a version or
	// updated_at stamp in the payload to compare against the row; the payload
	// carries none, and inventing an "interface still exists" check would be a
	// fake fence that proves nothing about the config's freshness. Tracked and
	// outcome-visible, never auto-replayed.
	CommandTypeOpenVPNInterfaceUpdate: true,

	// ------------------------------------------------------------------
	// WAVE 3 -- overlay
	// ------------------------------------------------------------------
	// overlay.namespace.rename is NOT already-done-tolerant, which disqualifies
	// it outright. The payload is old_peer_name -> new_peer_name; once the rename
	// has applied, old_peer_name no longer exists and renameOverlayNamespace
	// fails looking for it. A replay of a rename that LANDED but whose ack was
	// lost therefore reports a hard failure for work that succeeded -- the tracker
	// would lie in the opposite direction. Making it retryable would require the
	// agent handler to first treat "old missing / new already present" as success;
	// until it does, it must not be replayed. Tracked and outcome-visible, which
	// is what closes the real gap (a peer stuck pending_rename with no visible
	// outcome).
	CommandTypeOverlayNamespaceRename: true,

	// ------------------------------------------------------------------
	// WAVE 4 -- IPSec PKI material
	// ------------------------------------------------------------------
	//
	// ipsec.ca.load / ipsec.cert.load / ipsec.key.load are each idempotent in
	// ISOLATION -- the agent writes the PEM to a deterministic filename
	// (SanitizeCertName(name)+".pem") and reloads swanctl, so re-applying the same
	// payload converges. That is exactly what makes an automatic replay dangerous,
	// and it is the same trap as openvpn.interface.update: the payload is a PEM
	// SNAPSHOT with no version or generation stamp, so a queued push CANNOT be
	// distinguished from a newer one. Three concrete wrong-applies, all reachable
	// from the real callers:
	//
	//   1. REISSUE (ipsec_rename_cert_reissue.go, ipsec_pki_revocation.go) pushes a
	//      NEW PEM to the SAME target filename. Replaying a dead-lettered older push
	//      afterwards silently reverts the live credential to the superseded key --
	//      stale intent, wrong-applied, with no error anywhere.
	//   2. REVOCATION. deployIPSecCertToAgent is on the revoke/regen path, so a
	//      queued push can outlive the revocation of the very cert it carries.
	//      Replaying it re-installs a credential that was deliberately withdrawn --
	//      a retry that re-arms revoked access is the opposite of what this queue is
	//      for.
	//   3. NON-ATOMIC PAIR. The cert and its private key are two commands. The DLQ
	//      retries per command, so a replay can restore half a unit (a cert whose
	//      key is gone, or a key whose cert is gone).
	//
	// No honest fence closes this today, and inventing one would be worse than
	// none. A fence needs a per-object key plus persisted desired state, and
	// neither holds: the natural key (agent + SanitizeCertName(common_name)) is NOT
	// injective -- distinct common names can sanitize to the same filename, so the
	// fence could confirm the wrong row -- and the database retains the PEM of
	// REVOKED certs, so neither an existence check nor a PEM-equality check proves
	// the push is still wanted. Making these retryable needs a generation stamp in
	// the payload compared against the row, plus a revoked_at check, plus the
	// cert+key pair dispatched as one unit; until then they are tracked and
	// outcome-visible -- which is what closes the real gap, since a silently lost
	// push previously left IPSec unable to authenticate while the gateway reported
	// success -- and never auto-replayed.
	CommandTypeIPSecLoadCA:   true,
	CommandTypeIPSecLoadCert: true,
	CommandTypeIPSecLoadKey:  true,

	// ------------------------------------------------------------------
	// WAVE 5 -- service DNS
	// ------------------------------------------------------------------
	//
	// service.dns.sync is a full-state snapshot with no version stamp, so it is the
	// openvpn.interface.update shape: a queued push cannot be told apart from a
	// newer one, and replaying a stale one silently reverts split-DNS to an older
	// view -- an internal name that was just re-pointed would resolve to the old IP
	// with no error anywhere. It is also a full-state reconcile, so it rewrites
	// every zone file, not just the entries that changed.
	//
	// Its SIBLINGS in this wave (dns.blocklist.config, tcp.tunnels.sync) escape that
	// trap because their payload is an exact projection of a per-agent row that the
	// dispatch site wrote first, which makes "payload still equals the row" a real
	// freshness test. This one cannot borrow that trick as it stands:
	//
	//   - The payload is a DERIVED AGGREGATE, not a projection of one row. It is
	//     assembled inline in syncServiceDNSToAgent from three independent sources:
	//     the active services rows, GetGlobalDNSSettings, and detectGatewayIP.
	//     There is no single row, and no per-agent row at all -- the services and
	//     the global DNS settings are SHARED, so nothing in the database says "this
	//     agent is still meant to receive this particular snapshot".
	//   - Re-deriving the aggregate inside a fence would make the fence depend on
	//     detectGatewayIP, which is best-effort and legitimately returns "" when the
	//     gateway IP cannot be read. A transient "" would make the re-derived
	//     payload differ from the queued one and CANCEL a perfectly good entry --
	//     the fence would silently eat the retries it exists to protect.
	//
	// A fence is buildable, but only after the derivation is extracted into one
	// reusable function shared by the dispatch site and the fence (the way
	// tcpTunnelsCommandPayload is), and after detectGatewayIP's empty case is
	// decided one way or the other. Inventing a weaker check -- "the agent still
	// exists", "some services exist" -- would prove nothing about the snapshot's
	// freshness and would be a fake fence.
	//
	// Tracked and outcome-visible still closes the REAL gap here: the push was
	// fire-and-forget, so a lost one left split-DNS stale with nothing recorded
	// anywhere. Never auto-replayed until the fence above is built.
	CommandTypeServiceDNSSync: true,
}

// dlqTerminalFailureMarkers identify failures that are deterministic: the
// command was rejected, not lost. Replaying them reproduces the same rejection,
// so they must never enter the queue.
var dlqTerminalFailureMarkers = []string{
	"unknown command type",
	"validation",
	"invalid",
	"unauthorized",
	"forbidden",
	"permission denied",
	"not found",
	"conflict",
	"already exists",
}

// isDLQRetryableCommandType reports whether a command type may be retried.
// Order matters: both refusal sets are consulted BEFORE the allowlist, so that
// a type accidentally added to the allowlist cannot override an explicit
// "never" or a rollback-owned command. The default, for anything unlisted, is
// refusal.
func isDLQRetryableCommandType(commandType CommandType) bool {
	if dlqNeverRetryCommandTypes[commandType] {
		return false
	}
	if dlqRollbackOwnedCommandTypes[commandType] {
		return false
	}
	return dlqRetryableCommandTypes[commandType]
}

// isTerminalCommandFailure reports whether a failure reason is deterministic
// (and therefore pointless, or harmful, to retry).
func isTerminalCommandFailure(failureReason string) bool {
	reason := strings.ToLower(failureReason)
	for _, marker := range dlqTerminalFailureMarkers {
		if strings.Contains(reason, marker) {
			return true
		}
	}
	return false
}

// dlqCommandDispatcher is the slice of the Gateway the retry worker needs:
// agent connectivity, and the WebSocket dispatch of a tracked command.
// *Gateway satisfies it as-is.
type dlqCommandDispatcher interface {
	GetAgentByID(agentID string) *AgentConnection
	notifyAgentCommand(cmd *Command)
}

// dlqInflight is a retry the worker dispatched and is waiting on.
type dlqInflight struct {
	commandID uuid.UUID
	deadline  time.Time
}

// DLQRetryWorker retries dead-lettered commands with exponential backoff.
type DLQRetryWorker struct {
	dlq        *DeadLetterQueueManager
	tracker    *CommandTracker
	dispatcher dlqCommandDispatcher
	auditor    *AuditLogger
	notifier   *NotificationDispatcher

	pollInterval      time.Duration
	batchSize         int
	staleRetryTimeout time.Duration

	inflight   map[uuid.UUID]dlqInflight
	inflightMu sync.Mutex

	stop     chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

// NewDLQRetryWorker creates a retry worker. auditor and notifier may be nil;
// the worker then degrades to logging only.
func NewDLQRetryWorker(
	dlq *DeadLetterQueueManager,
	tracker *CommandTracker,
	dispatcher dlqCommandDispatcher,
	auditor *AuditLogger,
	notifier *NotificationDispatcher,
) *DLQRetryWorker {
	return &DLQRetryWorker{
		dlq:               dlq,
		tracker:           tracker,
		dispatcher:        dispatcher,
		auditor:           auditor,
		notifier:          notifier,
		pollInterval:      defaultDLQPollInterval,
		batchSize:         defaultDLQBatchSize,
		staleRetryTimeout: defaultDLQStaleRetryTimeout,
		inflight:          make(map[uuid.UUID]dlqInflight),
		stop:              make(chan struct{}),
	}
}

// StartDeadLetterQueueRetryWorker builds and starts the retry worker from the
// gateway's own dependencies. Returns nil if the gateway is not in a state
// where retrying is possible (no database, no command tracker).
func (g *Gateway) StartDeadLetterQueueRetryWorker() *DLQRetryWorker {
	if g.commandTracker == nil {
		logger.Warning("[DLQRetryWorker] No command tracker, retry worker not started")
		return nil
	}

	dlq := g.commandTracker.DeadLetterQueue()
	if dlq == nil {
		logger.Warning("[DLQRetryWorker] No dead letter queue, retry worker not started")
		return nil
	}

	worker := NewDLQRetryWorker(
		dlq,
		g.commandTracker,
		g,
		NewAuditLogger(g.dbManager.GetDB()),
		g.notificationDispatcher,
	)
	worker.Start()
	return worker
}

// Start begins the retry loop. Nil-safe: StartDeadLetterQueueRetryWorker may
// return nil when the gateway has no database or command tracker.
func (w *DLQRetryWorker) Start() {
	if w == nil {
		return
	}
	w.wg.Add(1)
	go w.run()
	logger.Info("[DLQRetryWorker] Started (interval=%s batch=%d)", w.pollInterval, w.batchSize)
}

// Stop gracefully shuts the retry loop down. Nil-safe, so a caller can
// unconditionally defer Stop() on the result of StartDeadLetterQueueRetryWorker.
func (w *DLQRetryWorker) Stop() {
	if w == nil {
		return
	}
	w.stopOnce.Do(func() { close(w.stop) })
	w.wg.Wait()
	logger.Info("[DLQRetryWorker] Stopped")
}

// run is the worker loop.
func (w *DLQRetryWorker) run() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-w.stop:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), w.pollInterval)
			w.runOnce(ctx)
			cancel()
		}
	}
}

// runOnce performs one full pass: settle what is in flight, recover what was
// lost, then claim new work.
func (w *DLQRetryWorker) runOnce(ctx context.Context) {
	w.reconcileInflight(ctx)
	w.reclaimStaleRetrying(ctx)
	w.processPending(ctx)
}

// reconcileInflight resolves or fails the retries dispatched on earlier ticks.
func (w *DLQRetryWorker) reconcileInflight(ctx context.Context) {
	w.inflightMu.Lock()
	snapshot := make(map[uuid.UUID]dlqInflight, len(w.inflight))
	for entryID, inflight := range w.inflight {
		snapshot[entryID] = inflight
	}
	w.inflightMu.Unlock()

	for entryID, inflight := range snapshot {
		cmd, err := w.tracker.GetCommand(inflight.commandID)
		if err != nil {
			if time.Now().After(inflight.deadline) {
				w.forgetInflight(entryID)
				w.handleRetryFailure(ctx, entryID,
					"retry command vanished before reporting an outcome")
			}
			continue
		}

		switch cmd.GetState() {
		case CommandStateSuccess:
			w.forgetInflight(entryID)
			if err := w.dlq.MarkResolved(ctx, entryID); err != nil {
				logger.Error("[DLQRetryWorker] Failed to resolve entry %s: %v", entryID, err)
				continue
			}
			logger.Info("[DLQRetryWorker] Entry %s resolved by retry command %s",
				entryID, inflight.commandID)

		case CommandStateFailed, CommandStateTimedOut:
			w.forgetInflight(entryID)
			w.handleRetryFailure(ctx, entryID,
				fmt.Sprintf("retry command %s ended in state %s",
					inflight.commandID, cmd.GetState()))

		default:
			// Still running. The tracker's own timeout monitor will drive it to a
			// terminal state; the next tick picks the outcome up.
		}
	}
}

// reclaimStaleRetrying recovers entries left in 'retrying' by a gateway that
// died mid-retry. Without this they would never be looked at again: the pending
// query only sees status = 'pending'.
func (w *DLQRetryWorker) reclaimStaleRetrying(ctx context.Context) {
	entries, err := w.dlq.GetStaleRetrying(ctx, w.staleRetryTimeout, w.batchSize)
	if err != nil {
		logger.Error("[DLQRetryWorker] Failed to query stale retrying entries: %v", err)
		return
	}

	for _, entry := range entries {
		if w.isInflight(entry.ID) {
			continue
		}
		logger.Warning("[DLQRetryWorker] Entry %s stuck in retrying since %s, recovering",
			entry.ID, entry.LastRetryAt)
		w.handleRetryFailure(ctx, entry.ID,
			"retry outcome was lost (gateway restarted while the command was in flight)")
	}
}

// processPending claims and dispatches entries whose backoff has elapsed.
func (w *DLQRetryWorker) processPending(ctx context.Context) {
	entries, err := w.dlq.GetPendingRetries(ctx, w.batchSize)
	if err != nil {
		logger.Error("[DLQRetryWorker] Failed to query pending retries: %v", err)
		return
	}

	for _, entry := range entries {
		select {
		case <-ctx.Done():
			return
		default:
		}
		w.processEntry(ctx, entry)
	}
}

// processEntry runs one entry through: policy check, connectivity check, claim,
// state re-check, dispatch.
func (w *DLQRetryWorker) processEntry(ctx context.Context, entry *DeadLetterQueueEntry) {
	// Policy, re-checked at dispatch time. The enqueue hook already applies the
	// allowlist, but an entry can also be inserted by the DLQ API, and the
	// allowlist may have shrunk since the entry was created.
	if !isDLQRetryableCommandType(CommandType(entry.CommandType)) {
		reason := fmt.Sprintf("command type %s is not retry-safe and will not be replayed",
			entry.CommandType)
		if err := w.dlq.MarkPermanentFailure(ctx, entry.ID, reason); err != nil {
			logger.Error("[DLQRetryWorker] Failed to mark entry %s permanently failed: %v",
				entry.ID, err)
			return
		}
		w.emitPermanentFailure(ctx, entry, reason)
		return
	}

	// Do not hammer an offline agent, and -- crucially -- do not BURN an attempt
	// on it. Claiming is what increments retry_count, so an agent that is down
	// for an hour would otherwise exhaust every attempt without a single real
	// dispatch. Push the next attempt out instead and leave the entry pending.
	if w.dispatcher.GetAgentByID(entry.AgentID) == nil {
		w.deferOfflineAgent(ctx, entry)
		return
	}

	// Claim. The compare-and-swap inside MarkRetrying (status = 'pending') means
	// a competing worker affects zero rows and loses the race here.
	if err := w.dlq.MarkRetrying(ctx, entry.ID); err != nil {
		logger.Debug("[DLQRetryWorker] Could not claim entry %s: %v", entry.ID, err)
		return
	}

	// Re-check the original command before replaying it. If it reached success
	// after all (a late completion report racing the timeout monitor), its effect
	// is already applied and re-dispatching would apply it a second time.
	// For the allowlisted read-only command that is harmless, which is precisely
	// why it is the only one allowed; this check is the second line of defence,
	// not the first.
	if original, err := w.tracker.GetCommand(entry.CommandID); err == nil {
		if original.GetState() == CommandStateSuccess {
			if err := w.dlq.MarkResolved(ctx, entry.ID); err != nil {
				logger.Error("[DLQRetryWorker] Failed to resolve entry %s: %v", entry.ID, err)
				return
			}
			logger.Info("[DLQRetryWorker] Entry %s resolved without a retry: command %s already succeeded",
				entry.ID, entry.CommandID)
			return
		}
	}

	// FENCING GUARD. Re-read the CURRENT desired state immediately before
	// re-dispatch and refuse to replay intent that has gone stale. This is the
	// last thing that happens before the command goes back on the wire, on
	// purpose: the smaller the window between the check and the dispatch, the
	// smaller the race.
	if !w.fenceEntry(ctx, entry) {
		return
	}

	w.dispatchRetry(ctx, entry)
}

// fenceEntry re-asserts that the intent behind a queued retry STILL HOLDS.
// It returns true to proceed with the dispatch, false when the entry has been
// terminally cancelled (or could not be verified).
//
// It FAILS CLOSED in both directions:
//   - a mutating type with no fence implemented is refused outright, so adding a
//     mutating type to the allowlist without also teaching this function about it
//     cannot silently produce an unfenced retry;
//   - a fence that cannot be evaluated (database error) does NOT dispatch. An
//     unverifiable mutation is not replayed.
func (w *DLQRetryWorker) fenceEntry(ctx context.Context, entry *DeadLetterQueueEntry) bool {
	commandType := CommandType(entry.CommandType)

	// Read-only commands mutate nothing, so there is no stale intent to guard.
	if !dlqFencedCommandTypes[commandType] {
		return true
	}

	holds, reason, err := w.evaluateFence(ctx, commandType, entry)
	if err != nil {
		// Do not dispatch on an unverified fence. Leave the entry claimed and let
		// the stale-retrying reclaim path feed it back through the failure path,
		// so the attempt is recorded rather than silently dropped.
		logger.Error("[DLQRetryWorker] Fence check failed for entry %s (%s), not dispatching: %v",
			entry.ID, entry.CommandType, err)
		return false
	}

	if holds {
		return true
	}

	// Intent is stale. This is a SUCCESS for the guard, not a failure of the
	// command: the queue caught a mutation that would have been applied to the
	// wrong object. Cancel terminally -- never retry, never permanently "fail".
	logger.Warning("[DLQRetryWorker] Entry %s (%s, agent %s) fenced: %s",
		entry.ID, entry.CommandType, entry.AgentID, reason)

	if err := w.dlq.CancelEntry(ctx, entry.ID, reason); err != nil {
		logger.Error("[DLQRetryWorker] Failed to cancel fenced entry %s: %v", entry.ID, err)
	}
	return false
}

// evaluateFence dispatches to the per-type intent check.
func (w *DLQRetryWorker) evaluateFence(
	ctx context.Context,
	commandType CommandType,
	entry *DeadLetterQueueEntry,
) (holds bool, reason string, err error) {
	payload := dlqEntryPayload(entry)

	// Most fences are keyed on an interface name, but not all: an overlay
	// namespace's identity is its PEER, so its payload carries no interface at
	// all. The name is therefore resolved per case, and each case that needs one
	// fails closed on its own when it is missing -- demanding it up front here
	// would refuse a peer-keyed fence that is perfectly verifiable.
	interfaceNamed := func() (string, error) {
		name := dlqPayloadInterfaceName(payload)
		if name == "" {
			return "", fmt.Errorf("payload carries no interface name, intent cannot be verified")
		}
		return name, nil
	}

	switch commandType {
	case CommandTypeInterfaceDelete:
		interfaceName, nameErr := interfaceNamed()
		if nameErr != nil {
			return false, "", nameErr
		}
		holds, err = w.dlq.InterfaceDeleteIntentHolds(ctx, entry.AgentID, interfaceName)
		if err != nil {
			return false, "", err
		}
		return holds, fmt.Sprintf(
			"interface %s exists again on agent %s -- the queued delete is stale and was not replayed",
			interfaceName, entry.AgentID), nil

	case CommandTypePeerRemove:
		interfaceName, nameErr := interfaceNamed()
		if nameErr != nil {
			return false, "", nameErr
		}
		publicKey := dlqPayloadString(payload, "public_key")
		if publicKey == "" {
			return false, "", fmt.Errorf(
				"payload carries no public_key, intent cannot be verified")
		}
		holds, err = w.dlq.PeerRemoveIntentHolds(ctx, entry.AgentID, interfaceName, publicKey)
		if err != nil {
			return false, "", err
		}
		return holds, fmt.Sprintf(
			"a live peer with this public key exists again on %s -- the queued removal is stale and was not replayed",
			interfaceName), nil

	case CommandTypeOpenVPNStart, CommandTypeOpenVPNStop:
		interfaceName, nameErr := interfaceNamed()
		if nameErr != nil {
			return false, "", nameErr
		}
		// The dispatch site wrote the requested status BEFORE dispatching, so the
		// row is the durable record of what the operator asked for. Replay only
		// while it still says so: if the opposite verb has been issued since, this
		// entry is stale and must be cancelled rather than fight it.
		wantStatus := openVPNStatusForCommand(commandType)
		holds, err = w.dlq.OpenVPNInterfaceStatusIntentHolds(ctx, entry.AgentID, interfaceName, wantStatus)
		if err != nil {
			return false, "", err
		}
		return holds, fmt.Sprintf(
			"OpenVPN interface %s on agent %s is no longer meant to be %s -- the queued %s is stale and was not replayed",
			interfaceName, entry.AgentID, wantStatus, commandType), nil

	case CommandTypeOpenVPNInterfaceDelete:
		interfaceName, nameErr := interfaceNamed()
		if nameErr != nil {
			return false, "", nameErr
		}
		holds, err = w.dlq.OpenVPNInterfaceDeleteIntentHolds(ctx, entry.AgentID, interfaceName)
		if err != nil {
			return false, "", err
		}
		return holds, fmt.Sprintf(
			"OpenVPN interface %s exists again on agent %s -- the queued delete is stale and was not replayed",
			interfaceName, entry.AgentID), nil

	case CommandTypeOverlayNamespaceDelete:
		peerID, ok := dlqPayloadInt(payload, "peer_id")
		if !ok || peerID <= 0 {
			return false, "", fmt.Errorf(
				"payload carries no usable peer_id, intent cannot be verified")
		}
		holds, err = w.dlq.OverlayNamespaceDeleteIntentHolds(ctx, peerID)
		if err != nil {
			return false, "", err
		}
		return holds, fmt.Sprintf(
			"peer %d is live again -- the queued overlay namespace delete is stale and was not replayed",
			peerID), nil

	// ------------------------------------------------------------------
	// WAVE 5 -- equality fences over a persisted projection
	// ------------------------------------------------------------------
	//
	// Neither of these is keyed on an interface name: their object IS the agent,
	// and the whole payload is the value under test. Both compare the queued
	// payload against the CURRENT row, so any newer push cancels the stale entry
	// instead of reverting it.
	//
	// Both check the payload is USABLE before reading the database, mirroring
	// interfaceNamed() above. That distinction is not pedantry. Without it, an
	// entry whose payload was lost would compare an EMPTY map against a real row,
	// find them different, and be terminally CANCELLED with the reason "the config
	// has changed since this push was queued" -- a confident, wrong explanation for
	// a payload that was never read. Refusing to VERIFY instead returns an error,
	// which fenceEntry treats as "do not dispatch" while leaving the entry claimed
	// for the stale-reclaim path to record honestly.
	case CommandTypeDNSBlocklistConfig:
		if !dlqPayloadHasKey(payload, "config") {
			return false, "", fmt.Errorf(
				"payload carries no config object, intent cannot be verified")
		}
		holds, err = w.dlq.DNSBlocklistConfigIntentHolds(ctx, entry.AgentID, payload)
		if err != nil {
			return false, "", err
		}
		return holds, fmt.Sprintf(
			"the DNS blocklist config for agent %s has changed since this push was queued -- "+
				"replaying it would revert the newer setting, so it was not replayed",
			entry.AgentID), nil

	case CommandTypeTCPTunnelsSync:
		// An empty tunnel LIST is a legitimate desired state ("tear the last one
		// down"), so this checks the KEY is present, never that it is non-empty.
		// Demanding a non-empty list would refuse to verify exactly the entry whose
		// loss leaves a deleted tunnel running.
		if !dlqPayloadHasKey(payload, "tunnels") {
			return false, "", fmt.Errorf(
				"payload carries no tunnels list, intent cannot be verified")
		}
		holds, err = w.dlq.TCPTunnelsSyncIntentHolds(ctx, entry.AgentID, payload)
		if err != nil {
			return false, "", err
		}
		return holds, fmt.Sprintf(
			"the TCP tunnel set for agent %s has changed since this push was queued -- "+
				"replaying it would tear down tunnels created since, so it was not replayed",
			entry.AgentID), nil

	default:
		// A mutating type was allowlisted without a fence. Refuse it.
		return false, "", fmt.Errorf(
			"no fence implemented for mutating command type %s", commandType)
	}
}

// openVPNStatusForCommand maps an OpenVPN service-control command to the
// openvpn_interfaces.status value its dispatch site persisted for it.
func openVPNStatusForCommand(commandType CommandType) string {
	if commandType == CommandTypeOpenVPNStop {
		return "inactive"
	}
	return "active"
}

// dlqPayloadHasKey reports whether a recovered payload carries a key at all.
//
// The WAVE-5 fences compare the WHOLE payload against the database rather than
// keying on one field, so what they need before reading the database is not "is
// this field non-empty" but "was a payload recovered at all". A present key with
// an empty or zero value is a legitimate desired state for both of them (no
// tunnels; a blocklist turned off), and must be verified rather than refused.
func dlqPayloadHasKey(payload map[string]interface{}, key string) bool {
	_, ok := payload[key]
	return ok
}

// dlqEntryPayload recovers the original command payload from the entry metadata.
func dlqEntryPayload(entry *DeadLetterQueueEntry) map[string]interface{} {
	if raw, ok := entry.Metadata[dlqMetadataPayloadKey]; ok {
		if payload, ok := raw.(map[string]interface{}); ok {
			return payload
		}
	}
	return nil
}

// dlqPayloadInterfaceName reads the interface name, accepting BOTH spellings the
// agent's own handlers accept (getInterfaceNameFromArgs takes either).
func dlqPayloadInterfaceName(payload map[string]interface{}) string {
	if name := dlqPayloadString(payload, "interface_name"); name != "" {
		return name
	}
	return dlqPayloadString(payload, "interface")
}

// dlqPayloadString reads a string value from a command payload.
func dlqPayloadString(payload map[string]interface{}, key string) string {
	if payload == nil {
		return ""
	}
	if value, ok := payload[key].(string); ok {
		return value
	}
	return ""
}

// dlqPayloadInt reads an integer value from a command payload, tolerating the
// number types a JSON round-trip through the commands table produces (an int
// written in memory comes back as float64, or json.Number under a decoder
// configured with UseNumber).
func dlqPayloadInt(payload map[string]interface{}, key string) (int, bool) {
	if payload == nil {
		return 0, false
	}
	switch v := payload[key].(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n), true
		}
	}
	return 0, false
}

// deferOfflineAgent pushes the next attempt out without consuming an attempt.
func (w *DLQRetryWorker) deferOfflineAgent(ctx context.Context, entry *DeadLetterQueueEntry) {
	nextRetryAt := entry.CalculateNextRetryTime()
	if err := w.dlq.RescheduleRetry(ctx, entry.ID, nextRetryAt); err != nil {
		logger.Error("[DLQRetryWorker] Failed to reschedule entry %s: %v", entry.ID, err)
		return
	}
	logger.Debug("[DLQRetryWorker] Agent %s offline, entry %s deferred to %s (attempt %d/%d unchanged)",
		entry.AgentID, entry.ID, nextRetryAt.Format(time.RFC3339), entry.RetryCount, entry.MaxRetries)
}

// dispatchRetry mints a NEW tracked command for the retry and sends it.
//
// The original command is in a terminal state and its state machine will not
// transition back to executing, so its id cannot be reused. The new command
// carries parent_command_id so the attempt chain stays reconstructable, while
// the DLQ entry keeps pointing at the ORIGINAL command (its foreign key
// requires that).
func (w *DLQRetryWorker) dispatchRetry(ctx context.Context, entry *DeadLetterQueueEntry) {
	retryCmd := buildRetryCommand(entry)

	if err := w.tracker.SendCommand(ctx, retryCmd); err != nil {
		w.handleRetryFailure(ctx, entry.ID,
			fmt.Sprintf("failed to create retry command: %v", err))
		return
	}

	w.dispatcher.notifyAgentCommand(retryCmd)

	timeoutMs := retryCmd.AcknowledgmentTimeoutMs + retryCmd.ExecutionTimeoutMs
	deadline := time.Now().Add(
		time.Duration(timeoutMs*dlqInflightDeadlineFactor) * time.Millisecond)

	w.inflightMu.Lock()
	w.inflight[entry.ID] = dlqInflight{commandID: retryCmd.ID, deadline: deadline}
	w.inflightMu.Unlock()

	logger.Info("[DLQRetryWorker] Retrying %s for agent %s: attempt %d/%d, new command %s",
		entry.CommandType, entry.AgentID, entry.RetryCount+1, entry.MaxRetries, retryCmd.ID)
}

// buildRetryCommand reconstructs the command from the DLQ entry. The payload
// and username come from the entry's metadata, so a retry survives a gateway
// restart (the in-memory command cache does not).
func buildRetryCommand(entry *DeadLetterQueueEntry) *Command {
	payload := CommandPayload{}
	if raw, ok := entry.Metadata[dlqMetadataPayloadKey]; ok {
		if stored, ok := raw.(map[string]interface{}); ok {
			payload = CommandPayload(stored)
		}
	}

	cmd := NewCommand(
		CommandType(entry.CommandType),
		payload,
		entry.AgentID,
		entry.UserID,
		dlqEntryUsername(entry),
	)

	parentID := entry.CommandID
	cmd.ParentCommandID = &parentID
	cmd.RetryCount = entry.RetryCount
	cmd.MaxRetries = entry.MaxRetries
	if stored, ok := entry.Metadata[dlqMetadataCommandMetaKey].(map[string]interface{}); ok {
		for k, v := range stored {
			cmd.Metadata[k] = v
		}
	}
	cmd.Metadata[dlqMetadataEntryKey] = entry.ID.String()

	return cmd
}

// dlqEntryUsername returns the initiating username, falling back to the user id
// (both Command.Validate and AuditEvent.Validate reject an empty username).
func dlqEntryUsername(entry *DeadLetterQueueEntry) string {
	if raw, ok := entry.Metadata[dlqMetadataUsernameKey]; ok {
		if username, ok := raw.(string); ok && username != "" {
			return username
		}
	}
	return entry.UserID
}

// handleRetryFailure records a failed attempt: reschedule with backoff, or --
// when the attempts are spent -- fail permanently and TELL SOMEBODY.
func (w *DLQRetryWorker) handleRetryFailure(
	ctx context.Context,
	entryID uuid.UUID,
	reason string,
) {
	entry, err := w.dlq.GetEntryByID(ctx, entryID)
	if err != nil {
		logger.Error("[DLQRetryWorker] Failed to load entry %s: %v", entryID, err)
		return
	}

	// Exhaustion is handled explicitly here rather than left to MarkFailed's own
	// internal guard, because the operator has to be told. An entry that merely
	// rots in a table nobody reads is not a reported failure.
	if entry.RetryCount >= entry.MaxRetries {
		if err := w.dlq.MarkPermanentFailure(ctx, entryID, reason); err != nil {
			logger.Error("[DLQRetryWorker] Failed to mark entry %s permanently failed: %v",
				entryID, err)
			return
		}
		w.emitPermanentFailure(ctx, entry, reason)
		return
	}

	// MarkFailedEntry (not MarkFailed) because the entry is already loaded above:
	// MarkFailed would SELECT it a second time on every failed attempt.
	if err := w.dlq.MarkFailedEntry(ctx, entry, reason); err != nil {
		logger.Error("[DLQRetryWorker] Failed to reschedule entry %s: %v", entryID, err)
	}
}

// emitPermanentFailure makes an exhausted entry visible to a human: an audit
// event (which the operator's audit log view already renders) and a
// notification (which is what actually pushes it in front of somebody).
func (w *DLQRetryWorker) emitPermanentFailure(
	ctx context.Context,
	entry *DeadLetterQueueEntry,
	reason string,
) {
	logger.Warning("[DLQRetryWorker] Command %s (type=%s agent=%s) permanently failed after %d attempts: %s",
		entry.CommandID, entry.CommandType, entry.AgentID, entry.RetryCount, reason)

	message := fmt.Sprintf(
		"Command %s for agent %s failed permanently after %d of %d retry attempts: %s",
		entry.CommandType, entry.AgentID, entry.RetryCount, entry.MaxRetries, reason)

	w.auditPermanentFailure(ctx, entry, message)
	w.notifyPermanentFailure(entry, message)
}

// auditPermanentFailure writes the exhaustion to the audit trail.
//
// NOTE: this deliberately does NOT use LogSecurityEvent -- that method rejects
// any event whose category is not security_event, and a command exhausting its
// retries is an operational failure, not a security one. Mislabelling it would
// also pollute the security audit trail.
func (w *DLQRetryWorker) auditPermanentFailure(
	ctx context.Context,
	entry *DeadLetterQueueEntry,
	message string,
) {
	if w.auditor == nil {
		return
	}

	event := NewAuditEvent(
		dlqEventTypePermanentFailure,
		EventCategorySystemEvent,
		EventSeverityWarning,
		entry.UserID,
		dlqEntryUsername(entry),
		false,
	).
		WithCommand(entry.CommandID).
		WithAgent(entry.AgentID).
		WithMetadata("dlq_entry_id", entry.ID.String()).
		WithMetadata("command_type", entry.CommandType).
		WithMetadata("retry_count", entry.RetryCount).
		WithMetadata("max_retries", entry.MaxRetries)
	event.ErrorMessage = message

	if err := w.auditor.LogSystemEvent(ctx, event); err != nil {
		logger.Error("[DLQRetryWorker] Failed to write audit event for entry %s: %v",
			entry.ID, err)
	}
}

// notifyPermanentFailure raises an operator notification for an exhausted entry.
func (w *DLQRetryWorker) notifyPermanentFailure(
	entry *DeadLetterQueueEntry,
	message string,
) {
	if w.notifier == nil {
		return
	}

	// SourceID IS THE COOLDOWN KEY, and it is deliberately the DLQ entry id, not
	// the agent id. NotificationDispatcher.getCooldownKey builds its key as
	// "<type>:<SourceID>" and suppresses anything that repeats inside the cooldown
	// window. Keyed on the agent, the FIRST dead command on an agent would silence
	// every other command that died on the same agent in that window -- the queue
	// would quietly eat exactly the failures it exists to surface. Keyed on the
	// entry, each dead entry notifies exactly once and cannot flap.
	// Source stays the agent id, so the operator still reads a human name.
	w.notifier.Dispatch(NotificationEvent{
		Type:      NotificationEventType(dlqEventTypePermanentFailure),
		Severity:  SeverityWarning,
		Category:  CategoryMaintenance,
		Title:     fmt.Sprintf("Command %s permanently failed", entry.CommandType),
		Message:   message,
		Source:    entry.AgentID,
		SourceID:  entry.ID.String(),
		Timestamp: time.Now(),
		NotifyAll: true,
		Metadata: map[string]interface{}{
			"dlq_entry_id": entry.ID.String(),
			"command_id":   entry.CommandID.String(),
			"command_type": entry.CommandType,
			"agent_id":     entry.AgentID,
			"retry_count":  entry.RetryCount,
			"max_retries":  entry.MaxRetries,
		},
	})
}

// isInflight reports whether the worker is currently waiting on this entry.
func (w *DLQRetryWorker) isInflight(entryID uuid.UUID) bool {
	w.inflightMu.Lock()
	defer w.inflightMu.Unlock()
	_, exists := w.inflight[entryID]
	return exists
}

// forgetInflight stops tracking an entry's retry.
func (w *DLQRetryWorker) forgetInflight(entryID uuid.UUID) {
	w.inflightMu.Lock()
	defer w.inflightMu.Unlock()
	delete(w.inflight, entryID)
}

// commandMetadataForRetry copies a command's metadata for its DLQ entry,
// without the link to an earlier entry. Nil when there is none.
func commandMetadataForRetry(metadata map[string]interface{}) map[string]interface{} {
	if len(metadata) == 0 {
		return nil
	}
	meta := make(map[string]interface{}, len(metadata))
	for k, v := range metadata {
		if k != dlqMetadataEntryKey {
			meta[k] = v
		}
	}
	return meta
}
