package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// COMMAND ENTITY - ENTERPRISE COMMAND & CONTROL
// ============================================================================
//
// This file implements the Command entity with a state machine for tracking
// agent command execution with timeout monitoring and audit trails.
//
// STATE MACHINE:
// pending → acknowledged → executing → success/failed/timed_out
//
// COMPLIANCE: CLAUDE.md
// - Zero hardcoded values (configurable timeouts)
// - Immutable state transitions
// - Full audit trail support
// - GDPR-compliant data handling

// CommandState represents the current state of a command
type CommandState string

const (
	// CommandStatePending indicates command created but not yet sent to agent
	CommandStatePending CommandState = "pending"

	// CommandStateAcknowledged indicates agent received command (within 500ms)
	CommandStateAcknowledged CommandState = "acknowledged"

	// CommandStateExecuting indicates agent is executing command
	CommandStateExecuting CommandState = "executing"

	// CommandStateSuccess indicates command completed successfully
	CommandStateSuccess CommandState = "success"

	// CommandStateFailed indicates command execution failed
	CommandStateFailed CommandState = "failed"

	// CommandStateTimedOut indicates command exceeded timeout deadline
	CommandStateTimedOut CommandState = "timed_out"
)

// ValidCommandStates returns all valid command states
func ValidCommandStates() []CommandState {
	return []CommandState{
		CommandStatePending,
		CommandStateAcknowledged,
		CommandStateExecuting,
		CommandStateSuccess,
		CommandStateFailed,
		CommandStateTimedOut,
	}
}

// IsValidCommandState checks if a state string is valid
func IsValidCommandState(state string) bool {
	for _, validState := range ValidCommandStates() {
		if string(validState) == state {
			return true
		}
	}
	return false
}

// CommandType represents the type of command being executed
type CommandType string

const (
	// WireGuard interface commands
	CommandTypeInterfaceCreate CommandType = "interface.create"
	CommandTypeInterfaceUpdate CommandType = "interface.update"
	CommandTypeInterfaceDelete CommandType = "interface.delete"
	CommandTypeInterfaceStart  CommandType = "interface.start"
	CommandTypeInterfaceStop   CommandType = "interface.stop"

	// CommandTypeInterfaceRestart is the WireGuard interface restart the operator
	// HTTP handler (HandleRestartInterface) issues. It is its own type rather than
	// a stop+start pair because the agent handler restartWireguardInterface is a
	// single atomic operation whose down-phase deliberately ignores errors.
	CommandTypeInterfaceRestart CommandType = "interface.restart"

	// Peer management commands
	CommandTypePeerAdd    CommandType = "peer.add"
	CommandTypePeerUpdate CommandType = "peer.update"
	CommandTypePeerRemove CommandType = "peer.remove"

	// Configuration commands
	CommandTypeConfigReload CommandType = "config.reload"
	CommandTypeConfigSync   CommandType = "config.sync"

	// System commands
	CommandTypeSystemRestart CommandType = "system.restart"
	CommandTypeSystemStatus  CommandType = "system.status"

	// Kill switch commands
	CommandTypeKillSwitchEnable  CommandType = "killswitch.enable"
	CommandTypeKillSwitchDisable CommandType = "killswitch.disable"
	CommandTypeKillSwitchUpdate  CommandType = "killswitch.update"

	// Suricata IDS/IPS commands. The tracked type is bridged to the legacy agent
	// command string on the agent side (commandBridgeTable). Only suricata.install
	// is currently tracked: its real handler (suricataInstall) rejects an empty
	// payload at its "interface is required" gate BEFORE any host I/O, so it stays
	// hermetic in the bridge-liveness test. The other Suricata dispatch sites map
	// to handlers that shell out (systemctl / apt / suricata-update) the moment
	// they run, and could not be bridged without making that test mutate the host.
	CommandTypeSuricataInstall CommandType = "suricata.install"

	// ------------------------------------------------------------------
	// OpenVPN interface commands (WAVE 3)
	// ------------------------------------------------------------------
	//
	// These bridge to the openvpn_* legacy command strings, all of which have a
	// real case in (*WebSocketAgent).executeCommand AND gate on an empty
	// interface_name ("interface_name is required") BEFORE any host I/O -- the
	// args-dependent early bail that keeps TestTrackedBridgeTargetsAreAllLive
	// hermetic.
	CommandTypeOpenVPNStart           CommandType = "openvpn.start"
	CommandTypeOpenVPNStop            CommandType = "openvpn.stop"
	CommandTypeOpenVPNRestart         CommandType = "openvpn.restart"
	CommandTypeOpenVPNReload          CommandType = "openvpn.reload"
	CommandTypeOpenVPNInterfaceUpdate CommandType = "openvpn.interface.update"
	CommandTypeOpenVPNInterfaceDelete CommandType = "openvpn.interface.delete"

	// ------------------------------------------------------------------
	// Overlay commands (WAVE 3)
	// ------------------------------------------------------------------
	//
	// overlay.namespace.delete / .rename drive the per-peer overlay namespace
	// lifecycle. Both gate on their payload before touching the host.
	//
	// overlay.switch_endpoint is deliberately NOT tracked. Its legacy dispatch
	// (overlay_provider_api.go) sends msg.Type="overlay_switch_endpoint", for which
	// the agent's dispatchInboundMessage has no case -- it is silently discarded, so
	// the handler has never executed and its payload contract is unvalidated.
	// Registering the type here would not merely pre-stage it: trackedCommandTypes
	// gates the routed admin endpoint POST /api/v1/commands, so registration alone
	// would turn a dead no-op into an admin-reachable command that rewrites
	// /etc/wireguard/<iface>.conf and re-syncs the live interface. Migrating it needs
	// its payload contract established first.
	CommandTypeOverlayNamespaceDelete CommandType = "overlay.namespace.delete"
	CommandTypeOverlayNamespaceRename CommandType = "overlay.namespace.rename"

	// ------------------------------------------------------------------
	// IPSec PKI material (WAVE 4)
	// ------------------------------------------------------------------
	//
	// The credential push that IPSec authentication depends on. These were
	// fire-and-forget: deployIPSecCAToAgent / deployIPSecCertToAgent sent the frame
	// and their callers only logged a warning, so a lost push left the cert row in
	// the database and NOTHING in the agent's swanctl store -- and there is no
	// periodic reconciler for regular (non-twin) PKI to repair it, because IPSec has
	// no incremental agent command, only a full re-deploy. The gateway reported
	// success for a credential the peer never received.
	//
	// All three bridge to legacy handlers that have a real case in
	// (*WebSocketAgent).executeCommand (ipsec_load_cert / ipsec_load_key) AND bail
	// at an ARGS-dependent gate -- "either 'file' or 'data' must be provided" --
	// before any host I/O, which is what keeps TestTrackedBridgeTargetsAreAllLive
	// hermetic. (The security.ValidateCommand("sudo") call that precedes it is a
	// pure in-memory allowlist lookup, not a probe of the host.)
	//
	// CA and leaf cert are separate types even though both bridge to
	// ipsec_load_cert: they carry a different Data.type ("x509ca" vs "x509") and so
	// land in different swanctl directories, and keeping them apart means an
	// operator reading the commands table can tell a CA push from a leaf push.
	CommandTypeIPSecLoadCA   CommandType = "ipsec.ca.load"
	CommandTypeIPSecLoadCert CommandType = "ipsec.cert.load"
	CommandTypeIPSecLoadKey  CommandType = "ipsec.key.load"

	// ------------------------------------------------------------------
	// Router-only declarative pushes (WAVE 5)
	// ------------------------------------------------------------------
	//
	// Three per-agent full-state pushes that were fire-and-forget: the gateway sent
	// a bare msg.Type frame and only logged on a send error, so a lost push left the
	// agent silently out of sync with the database while the API answered 200. The
	// operator-visible symptoms were real: a dropped blocklist push leaves ad/malware
	// filtering off while the UI shows it on; a dropped tcp-tunnels push leaves a
	// NAT-traversal tunnel that the database says exists dead on the box; a dropped
	// service-DNS push leaves split-DNS stale, which is invisible until an internal
	// name stops resolving.
	//
	// All three were UNREACHABLE from the tracked path until this wave: they were
	// handled only on the agent's msg.Type connection router and had no case in
	// (*WebSocketAgent).executeCommand, which delegateToLegacy resolves through
	// exclusively. Each now has a real executeCommand case whose body is the former
	// router body, and each bails at an ARGS-dependent gate before any host I/O
	// (PROBED with an empty payload against a recording execCommand -- zero
	// shell-outs for all three), which is what keeps the bridge-liveness test
	// hermetic.
	//
	// Deliberately NOT tracked, from the same family:
	//   - tcp_tunnel_config_sync: its handler has no args gate at all -- an empty
	//     payload reads `enabled` as false and STOPS a running tunnel, so bridging it
	//     would make TestTrackedBridgeTargetsAreAllLive tear down live tunnels.
	//     Registering the type alone would also expose that handler through POST
	//     /api/v1/commands, since trackedCommandTypes is what gates the routed admin
	//     endpoint.
	//   - config_updated: already implements its own two-phase-commit outcome
	//     protocol (reportActualState), so the invisible-outcome gap this path exists
	//     to close is already closed. Tracking it would put two competing completion
	//     protocols on one command.
	//   - posture_config / traffic_flow_config: broadcast fan-outs to every connected
	//     agent with no per-agent persisted desired state at the send site. Tracking
	//     would turn one broadcast into N tracked commands to change a metrics
	//     interval.
	CommandTypeDNSBlocklistConfig CommandType = "dns.blocklist.config"
	CommandTypeTCPTunnelsSync     CommandType = "tcp.tunnels.sync"
	CommandTypeServiceDNSSync     CommandType = "service.dns.sync"
)

// ============================================================================
// TIMEOUT BUDGETS
// ============================================================================

const (
	// DefaultAcknowledgmentTimeoutMs is how long an agent has to acknowledge
	// receipt of a command. Acknowledgment is one WebSocket round-trip, but on
	// a slow or lossy link (satellite, mobile, retransmissions) that alone can
	// take well over a second. At 500 ms, a site 400 ms away had its peer adds
	// and removes marked timed out although it carried them out, and the
	// console then undid changes the site had made. Exceeding this budget
	// means the outcome is unknown, not that the command was lost.
	DefaultAcknowledgmentTimeoutMs = 10000

	// DefaultExecutionTimeoutMs is the fallback execution budget for command
	// types that have no entry in commandExecutionTimeoutsMs.
	DefaultExecutionTimeoutMs = 30000
)

// commandExecutionTimeoutsMs is the per-type EXECUTION budget in milliseconds:
// how long the agent may spend actually doing the work, measured from
// acknowledgment.
//
// WHY THIS TABLE EXISTS: every command used to get a flat 30s. That is shorter
// than several of the operations it is timing, so the tracker declared healthy,
// still-running work "timed_out" -- it was lying about outcomes. A false
// timed_out is not a cosmetic problem: it is the verdict that feeds the
// dead-letter queue, and a retry of a still-running mutation is exactly the
// failure mode a DLQ must never introduce (a second package-manager run against
// a held dpkg lock, for instance).
//
// The values are floors derived from what each handler actually does, not
// guesses:
//   - system.status is a local read.
//   - peer add/remove rewrite the interface config and re-sync it.
//   - interface start/stop/delete drive wg-quick and systemd.
//   - interface create/update tear down BOTH the wg-quick and awg-quick
//     variants and bring the interface back up; endpoint DNS resolution alone
//     can take tens of seconds.
//   - system_check_updates talks to package mirrors over the network.
//   - system_upgrade runs a full package upgrade. It is never auto-retried
//     (see dlqNeverRetryCommandTypes) but it must still be allowed to FINISH,
//     otherwise the tracker reports a false failure for a successful upgrade.
var commandExecutionTimeoutsMs = map[CommandType]int{
	CommandTypeSystemStatus:                10000,
	CommandTypePeerAdd:                     60000,
	CommandTypePeerRemove:                  60000,
	CommandTypeInterfaceStart:              60000,
	CommandTypeInterfaceStop:               60000,
	CommandTypeInterfaceRestart:            60000,
	CommandTypeInterfaceDelete:             60000,
	CommandTypeInterfaceCreate:             120000,
	CommandTypeInterfaceUpdate:             120000,
	CommandType(MsgTypeSystemCheckUpdates): 180000,
	CommandType(MsgTypeSystemUpgrade):      3600000,
	// suricata.install runs apt package installation, a suricata-update ruleset
	// download and a service bring-up whose start alone waits up to 180s
	// (TimeoutStartSec). Like system_upgrade it is never auto-retried, but it must
	// be allowed to FINISH or the tracker reports a false failure for a healthy,
	// still-running install.
	CommandTypeSuricataInstall: 1800000,

	// OpenVPN service control drives systemd and then SLEEPS: the start handler
	// waits 2s for the tun device to appear and then re-pins every OpenVPN
	// server-subnet route; restart does the same plus a table-100 re-ensure. The
	// flat 30s default is uncomfortably close to that on a loaded box, and a false
	// timed_out on a start is exactly the verdict that would feed a retry.
	CommandTypeOpenVPNStart:   60000,
	CommandTypeOpenVPNStop:    60000,
	CommandTypeOpenVPNRestart: 60000,
	CommandTypeOpenVPNReload:  30000,

	// openvpn_update_interface regenerates the server config and, if the service
	// was running, stops and restarts it -- the same systemd round-trip as a
	// restart, plus config generation.
	CommandTypeOpenVPNInterfaceUpdate: 120000,

	// openvpn_delete_interface stops the service, disables the systemd unit and
	// removes the config plus the CCD directory.
	CommandTypeOpenVPNInterfaceDelete: 60000,

	// The overlay namespace lifecycle drives wg-quick inside a netns plus the
	// namespace teardown/rename and verifies the result afterwards.
	CommandTypeOverlayNamespaceDelete: 120000,
	CommandTypeOverlayNamespaceRename: 120000,

	// The IPSec credential push writes one PEM through sudo and then runs
	// `swanctl --load-creds`, which re-reads the ENTIRE credential store (every
	// cert, CA and private key under /etc/swanctl) and reloads it into a live
	// charon. On an agent carrying many client certs that is comfortably more than
	// a local file write, and a false timed_out here would report a lost
	// credential for a push that actually landed -- the precise lie this migration
	// exists to remove. 60s is a floor over the observed work, not a guess at it.
	CommandTypeIPSecLoadCA:   60000,
	CommandTypeIPSecLoadCert: 60000,
	CommandTypeIPSecLoadKey:  60000,

	// ------------------------------------------------------------------
	// WAVE 5 -- router-only declarative pushes
	// ------------------------------------------------------------------
	//
	// dns.blocklist.config: the SYNCHRONOUS part is only dnsBlocklist.configure --
	// stop the old timer, persist state, re-apply the allowlist drop-in, start a
	// fresh refresh goroutine. The list DOWNLOAD runs on that goroutine and is
	// explicitly NOT what the command reports, so this does not need a
	// download-sized budget. 60s covers the drop-in write plus the dnsmasq restart
	// configure() triggers, with room to spare over the 30s default.
	CommandTypeDNSBlocklistConfig: 60000,

	// tcp.tunnels.sync: binds/unbinds a listener per tunnel. Local socket work, but
	// it is a loop over every tunnel on the agent and each bind can block on a port
	// that is still in TIME_WAIT.
	CommandTypeTCPTunnelsSync: 60000,

	// service.dns.sync: writes a CoreDNS zone file per domain suffix, rewrites the
	// dnsmasq forwarding drop-in, rewrites strongSwan's attr.conf, and then reloads
	// dnsmasq (systemctl reload, with a pidof+SIGHUP fallback). A systemctl reload
	// on a busy box is the slow part; 120s so a healthy sync is never reported
	// timed_out.
	CommandTypeServiceDNSSync: 120000,
}

// ExecutionTimeoutMsFor returns the execution budget for a command type,
// falling back to DefaultExecutionTimeoutMs for types that have no entry.
func ExecutionTimeoutMsFor(commandType CommandType) int {
	if timeoutMs, ok := commandExecutionTimeoutsMs[commandType]; ok {
		return timeoutMs
	}
	return DefaultExecutionTimeoutMs
}

// ============================================================================
// TRACKED COMMAND TYPE ALLOWLIST (INGRESS, FAILS CLOSED)
// ============================================================================
//
// Validate() checks that a command is well-formed; it does NOT check that the
// command type is one anybody has reviewed. Without the allowlist below, the
// tracked ingress (POST /api/v1/commands) accepts an ARBITRARY command_type
// string and forwards it to the agent. That was harmless only for as long as
// the agent's tracked dispatch did nothing real. Once the tracked dispatch
// delegates to the handlers that actually run production, an unlisted type is
// the single door through which unreviewed work could reach a real mutating
// handler with a default timeout and no idempotency analysis.
//
// So the ingress fails CLOSED: a type must be listed here, which means somebody
// deliberately gave it an execution budget and decided whether it may be
// retried. Types that exist as constants but have NO working agent handler
// (config.reload, peer.update, config.sync, system.restart, killswitch.*) are
// intentionally ABSENT -- they are rejected with a 400 at the edge instead of
// being dispatched and reported as a fake success.
var trackedCommandTypes = map[CommandType]bool{
	CommandTypeInterfaceCreate:             true,
	CommandTypeInterfaceUpdate:             true,
	CommandTypeInterfaceDelete:             true,
	CommandTypeInterfaceStart:              true,
	CommandTypeInterfaceStop:               true,
	CommandTypeInterfaceRestart:            true,
	CommandTypePeerAdd:                     true,
	CommandTypePeerRemove:                  true,
	CommandTypeSystemStatus:                true,
	CommandType(MsgTypeSystemCheckUpdates): true,
	CommandType(MsgTypeSystemUpgrade):      true,
	CommandTypeSuricataInstall:             true,
	CommandTypeOpenVPNStart:                true,
	CommandTypeOpenVPNStop:                 true,
	CommandTypeOpenVPNRestart:              true,
	CommandTypeOpenVPNReload:               true,
	CommandTypeOpenVPNInterfaceUpdate:      true,
	CommandTypeOpenVPNInterfaceDelete:      true,
	CommandTypeOverlayNamespaceDelete:      true,
	CommandTypeOverlayNamespaceRename:      true,
	CommandTypeIPSecLoadCA:                 true,
	CommandTypeIPSecLoadCert:               true,
	CommandTypeIPSecLoadKey:                true,
	CommandTypeDNSBlocklistConfig:          true,
	CommandTypeTCPTunnelsSync:              true,
	CommandTypeServiceDNSSync:              true,
}

// IsTrackedCommandType reports whether a command type may be dispatched on the
// tracked path. It fails closed: an unknown or unlisted type is refused.
func IsTrackedCommandType(commandType CommandType) bool {
	return trackedCommandTypes[commandType]
}

// TrackedCommandTypes returns the dispatchable command types, for error
// messages and API discovery. The order is stable so responses are stable.
func TrackedCommandTypes() []CommandType {
	types := make([]CommandType, 0, len(trackedCommandTypes))
	for _, commandType := range []CommandType{
		CommandTypeInterfaceCreate,
		CommandTypeInterfaceUpdate,
		CommandTypeInterfaceDelete,
		CommandTypeInterfaceStart,
		CommandTypeInterfaceStop,
		CommandTypeInterfaceRestart,
		CommandTypePeerAdd,
		CommandTypePeerRemove,
		CommandTypeSystemStatus,
		CommandType(MsgTypeSystemCheckUpdates),
		CommandType(MsgTypeSystemUpgrade),
		CommandTypeSuricataInstall,
		CommandTypeOpenVPNStart,
		CommandTypeOpenVPNStop,
		CommandTypeOpenVPNRestart,
		CommandTypeOpenVPNReload,
		CommandTypeOpenVPNInterfaceUpdate,
		CommandTypeOpenVPNInterfaceDelete,
		CommandTypeOverlayNamespaceDelete,
		CommandTypeOverlayNamespaceRename,
		CommandTypeIPSecLoadCA,
		CommandTypeIPSecLoadCert,
		CommandTypeIPSecLoadKey,
		CommandTypeDNSBlocklistConfig,
		CommandTypeTCPTunnelsSync,
		CommandTypeServiceDNSSync,
	} {
		if trackedCommandTypes[commandType] {
			types = append(types, commandType)
		}
	}
	return types
}

// Command represents a command sent to an agent with state tracking
type Command struct {
	// Identity
	ID          uuid.UUID      `json:"id"`
	CommandType CommandType    `json:"command_type"`
	Payload     CommandPayload `json:"command_payload"`

	// Target
	AgentID     string     `json:"agent_id"`
	InterfaceID *uuid.UUID `json:"interface_id,omitempty"`
	PeerID      *uuid.UUID `json:"peer_id,omitempty"`

	// State machine
	State CommandState `json:"state"`

	// Execution context
	InitiatedByUserID   string `json:"initiated_by_user_id"`
	InitiatedByUsername string `json:"initiated_by_username"`

	// Timing metrics
	CreatedAt      time.Time  `json:"created_at"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	ExecutingAt    *time.Time `json:"executing_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`

	// Timeout configuration
	AcknowledgmentTimeoutMs int `json:"acknowledgment_timeout_ms"`
	ExecutionTimeoutMs      int `json:"execution_timeout_ms"`

	// Result tracking
	Success      *bool                  `json:"success,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	ResultData   map[string]interface{} `json:"result_data,omitempty"`

	// Audit trail
	PreState  map[string]interface{} `json:"pre_state,omitempty"`
	PostState map[string]interface{} `json:"post_state,omitempty"`

	// Retry tracking
	RetryCount      int        `json:"retry_count"`
	MaxRetries      int        `json:"max_retries"`
	ParentCommandID *uuid.UUID `json:"parent_command_id,omitempty"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Soft delete
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`

	// mu protects the mutable fields of this command (state machine fields,
	// timestamps and result data) from concurrent access by the timeout
	// monitor goroutine and request handlers. It is unexported and tagged
	// json:"-" so it is never serialized to the database or API responses.
	mu sync.RWMutex `json:"-"`
}

// CommandPayload represents the command-specific payload
type CommandPayload map[string]interface{}

// NewCommand creates a new command with default values
func NewCommand(
	commandType CommandType,
	payload CommandPayload,
	agentID string,
	userID string,
	username string,
) *Command {
	now := time.Now()
	return &Command{
		ID:                      uuid.New(),
		CommandType:             commandType,
		Payload:                 payload,
		AgentID:                 agentID,
		State:                   CommandStatePending,
		InitiatedByUserID:       userID,
		InitiatedByUsername:     username,
		CreatedAt:               now,
		UpdatedAt:               now,
		AcknowledgmentTimeoutMs: DefaultAcknowledgmentTimeoutMs,
		ExecutionTimeoutMs:      ExecutionTimeoutMsFor(commandType),
		RetryCount:              0,
		MaxRetries:              3,
		Metadata:                make(map[string]interface{}),
	}
}

// CanTransitionTo checks if state transition is valid.
// It acquires a read lock; callers that already hold the command lock must use
// canTransitionToLocked instead to avoid deadlock.
func (c *Command) CanTransitionTo(newState CommandState) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.canTransitionToLocked(newState)
}

// commandStageRank orders the lifecycle stages a command passes through, so a
// transition can be judged by DIRECTION rather than by an enumerated pair.
//
// WHY A RANK AND NOT A TRANSITION TABLE: the table this replaced required the
// agent's three progress reports (command_ack, command_start, command_complete)
// to be APPLIED in the order the agent sent them. Nothing guarantees that.
// processMessageQueue drains one agent's message queue with four parallel
// workers -- deliberately, so a large metrics message cannot block a small
// time-critical one -- so three messages that leave the agent in order are
// applied in whatever order the workers win. On 2026-09-13 a peer.add did
// exactly that: command_start was applied first and rejected as
// "pending -> executing", the completion was then rejected as
// "acknowledged -> success", and a command the agent had confirmed in 5ms was
// filed 60 seconds later as timed out.
//
// Ranking makes the lifecycle what it always was -- a monotonic progression --
// and lets a skipped stage be exactly that, skipped. Every transition the table
// allowed still ranks strictly upward, so this is a superset, not a change of
// policy. The invariant that matters is unchanged and enforced below: a
// terminal state is absorbing, and the state never moves backwards.
//
// Unknown states rank -1 so they can neither be entered nor left.
func commandStageRank(state CommandState) int {
	switch state {
	case CommandStatePending:
		return 0
	case CommandStateAcknowledged:
		return 1
	case CommandStateExecuting:
		return 2
	case CommandStateSuccess, CommandStateFailed, CommandStateTimedOut:
		return commandStageRankTerminal
	default:
		return -1
	}
}

// commandStageRankTerminal is the rank shared by success, failed and timed_out.
// Sharing one rank is what makes terminal states absorbing: no terminal state
// ranks above another, so success -> failed and timed_out -> success are both
// refused, exactly as before.
const commandStageRankTerminal = 3

// isTerminalCommandState reports whether a state ends the command's lifecycle.
func isTerminalCommandState(state CommandState) bool {
	return commandStageRank(state) == commandStageRankTerminal
}

// canTransitionToLocked checks if state transition is valid without locking.
// The caller MUST hold c.mu (read or write) when calling this method.
func (c *Command) canTransitionToLocked(newState CommandState) bool {
	current, next := commandStageRank(c.State), commandStageRank(newState)
	if current < 0 || next < 0 {
		return false
	}
	return next > current
}

// TransitionTo changes command state with validation.
//
// A report for a stage the command has ALREADY PASSED is not an error: with four
// workers draining one agent's message queue (see commandStageRank), the agent's
// ack can be applied after its "executing" report. Such a report is recorded --
// its timestamp is stamped, because the stage genuinely happened and
// IsTimedOut/GetAcknowledgmentLatencyMs read those timestamps -- but it does NOT
// move the state backwards, and the method returns nil so the caller does not log
// a failure for a command that is progressing normally.
//
// Refused, and still an error: entering or leaving an unknown state, and any
// transition out of a terminal one. A second completion cannot overwrite the
// first, and a timeout cannot overwrite a completion.
func (c *Command) TransitionTo(newState CommandState) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.canTransitionToLocked(newState) {
		// Out-of-order, not invalid: a non-terminal stage that this command has
		// already advanced past. Terminal reports are excluded deliberately --
		// they carry an OUTCOME, and silently dropping a conflicting outcome
		// would hide a real disagreement.
		if commandStageRank(c.State) >= 0 && commandStageRank(newState) >= 0 &&
			!isTerminalCommandState(newState) {
			c.stampStageLocked(newState, time.Now())
			return nil
		}
		return fmt.Errorf("invalid state transition from %s to %s", c.State, newState)
	}

	now := time.Now()
	c.State = newState
	c.UpdatedAt = now

	// Update timing metrics based on state
	switch newState {
	case CommandStateSuccess, CommandStateFailed, CommandStateTimedOut:
		c.CompletedAt = &now
		success := newState == CommandStateSuccess
		c.Success = &success
	default:
		c.stampStageLocked(newState, now)
	}

	return nil
}

// stampStageLocked records WHEN a non-terminal stage was reached without touching
// the state. The caller MUST hold c.mu for writing.
//
// First report wins: a stage is reached once, and a duplicate must not move the
// timestamp later than the moment it actually happened.
func (c *Command) stampStageLocked(stage CommandState, at time.Time) {
	switch stage {
	case CommandStateAcknowledged:
		if c.AcknowledgedAt == nil {
			c.AcknowledgedAt = &at
			c.UpdatedAt = at
		}
	case CommandStateExecuting:
		if c.ExecutingAt == nil {
			c.ExecutingAt = &at
			c.UpdatedAt = at
		}
	}
}

// GetState returns the current command state under a read lock.
func (c *Command) GetState() CommandState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State
}

// SetResult sets the command result fields (error message and result data)
// under a write lock. Used after a terminal state transition.
func (c *Command) SetResult(errorMsg string, resultData map[string]interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ErrorMessage = errorMsg
	c.ResultData = resultData
}

// IsTimedOut checks if command has exceeded its timeout deadline.
//
// TWO DEADLINES, ONE PER PHASE -- they must not be conflated:
//
//   - NOT YET ACKNOWLEDGED (pending): the acknowledgment deadline applies,
//     measured from creation. Exceeding it means the command never reached the
//     agent, which is a fast, cheap failure and must stay fast: an offline agent
//     has to fail in half a second, not sit pending for the length of the
//     execution budget (up to an hour for system_upgrade).
//
//   - ACKNOWLEDGED OR EXECUTING: the per-type EXECUTION deadline applies,
//     measured from acknowledgment. The agent acknowledges first and only then
//     reports that it has started executing, so an acknowledged command is
//     already work in flight; charging it the 500ms acknowledgment deadline
//     (as this function used to) declared healthy commands timed_out whenever
//     the "executing" report was slower than the ack deadline, and the
//     subsequent completion report was then rejected against a terminal state.
func (c *Command) IsTimedOut() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	now := time.Now()

	switch c.State {
	case CommandStatePending:
		// Acknowledgment deadline: did the command reach the agent at all?
		deadline := c.CreatedAt.Add(time.Duration(c.AcknowledgmentTimeoutMs) * time.Millisecond)
		return now.After(deadline)

	case CommandStateAcknowledged, CommandStateExecuting:
		// Execution deadline: the agent has the command; is it still working?
		if c.AcknowledgedAt != nil {
			deadline := c.AcknowledgedAt.Add(time.Duration(c.ExecutionTimeoutMs) * time.Millisecond)
			return now.After(deadline)
		}
		// Fallback to created_at if acknowledged_at is missing
		deadline := c.CreatedAt.Add(time.Duration(c.ExecutionTimeoutMs) * time.Millisecond)
		return now.After(deadline)

	default:
		return false
	}
}

// CanRetry checks if command can be retried
func (c *Command) CanRetry() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State == CommandStateFailed && c.RetryCount < c.MaxRetries
}

// IsTerminal checks if command is in terminal state
func (c *Command) IsTerminal() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State == CommandStateSuccess ||
		c.State == CommandStateFailed ||
		c.State == CommandStateTimedOut
}

// commandAuditSnapshot is a consistent, lock-free copy of the fields an audit
// record needs. Every other reader of these fields takes c.mu, and an audit row
// assembled from unsynchronised reads could pair one transition's state with
// another's error message -- a record that is wrong in a way nobody would catch.
type commandAuditSnapshot struct {
	id           uuid.UUID
	commandType  CommandType
	agentID      string
	state        CommandState
	userID       string
	username     string
	success      bool
	errorMessage string
	preState     map[string]interface{}
	postState    map[string]interface{}
	durationMs   int64
	retryCount   int
}

// auditSnapshot takes one read lock and copies out everything the audit record
// needs, including the duration -- computing it separately would take the lock a
// second time and could straddle a transition.
func (c *Command) auditSnapshot() commandAuditSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	duration := time.Since(c.CreatedAt).Milliseconds()
	if c.CompletedAt != nil {
		duration = c.CompletedAt.Sub(c.CreatedAt).Milliseconds()
	}

	return commandAuditSnapshot{
		id:           c.ID,
		commandType:  c.CommandType,
		agentID:      c.AgentID,
		state:        c.State,
		userID:       c.InitiatedByUserID,
		username:     c.InitiatedByUsername,
		success:      c.Success != nil && *c.Success,
		errorMessage: c.ErrorMessage,
		preState:     cloneMap(c.PreState),
		postState:    cloneMap(c.PostState),
		durationMs:   duration,
		retryCount:   c.RetryCount,
	}
}

// GetDurationMs returns command execution duration in milliseconds
func (c *Command) GetDurationMs() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.CompletedAt == nil {
		return time.Since(c.CreatedAt).Milliseconds()
	}
	return c.CompletedAt.Sub(c.CreatedAt).Milliseconds()
}

// GetAcknowledgmentLatencyMs returns time from creation to acknowledgment
func (c *Command) GetAcknowledgmentLatencyMs() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.AcknowledgedAt == nil {
		return 0
	}
	return c.AcknowledgedAt.Sub(c.CreatedAt).Milliseconds()
}

// GetExecutionDurationMs returns time from executing to completion
func (c *Command) GetExecutionDurationMs() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ExecutingAt == nil || c.CompletedAt == nil {
		return 0
	}
	return c.CompletedAt.Sub(*c.ExecutingAt).Milliseconds()
}

// ToJSON converts command to JSON bytes
func (c *Command) ToJSON() ([]byte, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return json.Marshal(c)
}

// FromJSON parses command from JSON bytes
func FromJSON(data []byte) (*Command, error) {
	var cmd Command
	if err := json.Unmarshal(data, &cmd); err != nil {
		return nil, fmt.Errorf("failed to parse command JSON: %w", err)
	}
	return &cmd, nil
}

// Validate performs validation on command fields
func (c *Command) Validate() error {
	if c.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}
	if c.CommandType == "" {
		return fmt.Errorf("command_type is required")
	}
	if c.InitiatedByUserID == "" {
		return fmt.Errorf("initiated_by_user_id is required")
	}
	if c.InitiatedByUsername == "" {
		return fmt.Errorf("initiated_by_username is required")
	}
	if c.AcknowledgmentTimeoutMs <= 0 {
		return fmt.Errorf("acknowledgment_timeout_ms must be positive")
	}
	if c.ExecutionTimeoutMs <= 0 {
		return fmt.Errorf("execution_timeout_ms must be positive")
	}
	if c.MaxRetries < 0 {
		return fmt.Errorf("max_retries must be non-negative")
	}
	if !IsValidCommandState(string(c.State)) {
		return fmt.Errorf("invalid command state: %s", c.State)
	}
	return nil
}

// Clone creates a deep copy of the command for retry
func (c *Command) Clone() *Command {
	now := time.Now()
	clone := &Command{
		ID:                      uuid.New(),
		CommandType:             c.CommandType,
		Payload:                 cloneMap(c.Payload),
		AgentID:                 c.AgentID,
		InterfaceID:             c.InterfaceID,
		PeerID:                  c.PeerID,
		State:                   CommandStatePending,
		InitiatedByUserID:       c.InitiatedByUserID,
		InitiatedByUsername:     c.InitiatedByUsername,
		CreatedAt:               now,
		UpdatedAt:               now,
		AcknowledgmentTimeoutMs: c.AcknowledgmentTimeoutMs,
		ExecutionTimeoutMs:      c.ExecutionTimeoutMs,
		RetryCount:              c.RetryCount + 1,
		MaxRetries:              c.MaxRetries,
		ParentCommandID:         &c.ID,
		Metadata:                cloneMap(c.Metadata),
	}
	return clone
}

// cloneMap creates a deep copy of a map
func cloneMap(original map[string]interface{}) map[string]interface{} {
	if original == nil {
		return nil
	}
	clone := make(map[string]interface{}, len(original))
	for k, v := range original {
		clone[k] = v
	}
	return clone
}
