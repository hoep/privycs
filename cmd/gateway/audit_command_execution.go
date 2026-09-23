package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Command-execution auditing.
//
// LogCommandExecution was the audit_events category with the most to record and
// no callers at all. A tracked command already carries exactly what the table was
// designed to hold: who initiated it, which agent ran it, how it ended, and --
// uniquely among the platform's audit trails -- a PreState/PostState pair
// describing what the agent's configuration looked like before and after. That
// pair had nowhere to go; audit_events has a column for each, and a command_id
// column for the command itself.
//
// The guard is the state, not the call site. recordCommandAuditIfTerminal is
// invoked after every state write and does nothing for a non-terminal one, so
// intermediate transitions (acknowledged, executing) never reach the table and
// any future terminal path is covered without remembering to add a hook. That
// matters here specifically: a timeout does NOT flow through CompleteCommand --
// handleTimeout is its own path, and timed_out is the dominant real-world failure
// state. A hook placed on the completion seam alone would have missed it.

// commandAuditTimeout bounds the audit write. A command has already finished and
// been persisted by the time this runs.
const commandAuditTimeout = 5 * time.Second

// commandAuditSeverity maps a terminal state to an audit severity.
//
// timed_out is a warning rather than an error on purpose: the command may well
// have executed on the agent and only its report went missing. Calling that an
// error asserts more than the gateway knows.
func commandAuditSeverity(state CommandState) EventSeverity {
	switch state {
	case CommandStateSuccess:
		return EventSeverityInfo
	case CommandStateTimedOut:
		return EventSeverityWarning
	default:
		return EventSeverityError
	}
}

// recordCommandAuditIfTerminal writes one audit row for a command that has
// reached a terminal state, and returns immediately for one that has not.
//
// An audit failure never propagates: the command is finished and its own row is
// already written, and there is no caller who could act on the error. It is
// logged instead. A detached context is used so the audit row survives a
// cancelled request that happened to trigger the transition.
func recordCommandAuditIfTerminal(db *sql.DB, cmd *Command) {
	if cmd == nil || db == nil {
		return
	}

	snap := cmd.auditSnapshot()
	if !isTerminalCommandState(snap.state) {
		return
	}

	// audit_events.username is NOT NULL and Validate() requires user_id too. A
	// command raised by a worker rather than a person carries neither, and is
	// recorded as the system rather than dropped.
	userID, username := snap.userID, snap.username
	if userID == "" {
		userID = "system"
	}
	if username == "" {
		username = userID
	}

	event := NewAuditEvent(
		"command_"+string(snap.commandType),
		EventCategoryCommandExecution,
		commandAuditSeverity(snap.state),
		userID,
		username,
		snap.success,
	).
		WithCommand(snap.id).
		WithAgent(snap.agentID).
		WithResource("agent_command", snap.id.String(), string(snap.commandType)).
		WithStateBefore(redactAuditSecrets(snap.preState)).
		WithStateAfter(redactAuditSecrets(snap.postState)).
		WithDuration(time.Duration(snap.durationMs)*time.Millisecond).
		WithMetadata("final_state", string(snap.state)).
		WithMetadata("retry_count", snap.retryCount).
		WithTag("command")

	if snap.errorMessage != "" {
		event.ErrorMessage = snap.errorMessage
	}

	ctx, cancel := context.WithTimeout(context.Background(), commandAuditTimeout)
	defer cancel()

	if err := NewAuditLogger(db).LogCommandExecution(ctx, event); err != nil {
		logger.Error("audit: failed to record command %s (%s, %s): %v",
			snap.id, snap.commandType, snap.state, err)
	}
}
