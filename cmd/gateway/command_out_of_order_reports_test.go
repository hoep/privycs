package main

import (
	"testing"
	"time"
)

// The agent reports a command's progress with three separate WebSocket messages
// (command_ack, command_start, command_complete). They leave the agent in order
// -- one FIFO priority channel, one writer goroutine -- but processMessageQueue
// applies them with FOUR parallel workers, so the order in which they are APPLIED
// is not the order in which they were sent.
//
// On 2026-09-13, creating the peer "Alice iPad Acme Shielded" hit that: the
// gateway logged
//
//	Failed to start command execution: invalid state transition from pending to executing
//	Command acknowledged: latency=5ms
//	Failed to complete command: invalid state transition from acknowledged to success
//	Command timed out: duration=60071ms
//
// -- a command the agent had confirmed in 5 milliseconds, filed a minute later as
// timed out. These tests pin every applied order, not just the one observed.

// commandStageReport is one of the agent's progress reports.
type commandStageReport struct {
	state CommandState
	apply func(*Command) error
}

func stageReports() []commandStageReport {
	return []commandStageReport{
		{CommandStateAcknowledged, func(c *Command) error { return c.TransitionTo(CommandStateAcknowledged) }},
		{CommandStateExecuting, func(c *Command) error { return c.TransitionTo(CommandStateExecuting) }},
		{CommandStateSuccess, func(c *Command) error { return c.TransitionTo(CommandStateSuccess) }},
	}
}

// TestCommandReportsAppliedOutOfOrderStillSucceed walks all six orders in which
// the three reports can be applied. Whatever the order, the command must end in
// success and no report may be rejected -- a rejected report is what left the
// command in a non-terminal state for the timeout monitor to find.
func TestCommandReportsAppliedOutOfOrderStillSucceed(t *testing.T) {
	orders := [][]int{
		{0, 1, 2}, // the order the agent sent them
		{1, 0, 2}, // OBSERVED IN PRODUCTION 2026-09-13: start applied before ack
		{0, 2, 1},
		{1, 2, 0},
		{2, 0, 1}, // only the outcome arrived first
		{2, 1, 0},
	}

	for _, order := range orders {
		reports := stageReports()
		name := string(reports[order[0]].state) + "," +
			string(reports[order[1]].state) + "," +
			string(reports[order[2]].state)

		t.Run(name, func(t *testing.T) {
			cmd := &Command{State: CommandStatePending, CreatedAt: time.Now()}

			for _, i := range order {
				if err := cmd.TransitionTo(reports[i].state); err != nil {
					t.Fatalf("report %s was rejected when applied in order %s: %v"+
						" -- a rejected report leaves the command non-terminal and it is"+
						" then filed as timed out",
						reports[i].state, name, err)
				}
			}

			if got := cmd.GetState(); got != CommandStateSuccess {
				t.Errorf("applied in order %s: state = %s, want success", name, got)
			}
			if cmd.Success == nil || !*cmd.Success {
				t.Errorf("applied in order %s: Success flag not set to true", name)
			}
			if cmd.CompletedAt == nil {
				t.Errorf("applied in order %s: CompletedAt not set", name)
			}
		})
	}
}

// TestLateReportStampsItsTimestamp pins that a report applied late is RECORDED,
// not merely tolerated. IsTimedOut bases the execution deadline on AcknowledgedAt
// and GetAcknowledgmentLatencyMs reports from it, so dropping a late ack would
// silently degrade both.
func TestLateReportStampsItsTimestamp(t *testing.T) {
	cmd := &Command{State: CommandStatePending, CreatedAt: time.Now()}

	// start wins the race, ack is applied afterwards
	if err := cmd.TransitionTo(CommandStateExecuting); err != nil {
		t.Fatalf("executing: %v", err)
	}
	if err := cmd.TransitionTo(CommandStateAcknowledged); err != nil {
		t.Fatalf("late ack must not be an error: %v", err)
	}

	if got := cmd.GetState(); got != CommandStateExecuting {
		t.Errorf("late ack moved the state backwards to %s, want executing", got)
	}
	if cmd.AcknowledgedAt == nil {
		t.Error("late ack was accepted but its timestamp was not recorded;" +
			" IsTimedOut and GetAcknowledgmentLatencyMs read AcknowledgedAt")
	}
	if cmd.ExecutingAt == nil {
		t.Error("ExecutingAt not set")
	}
}

// TestDuplicateReportKeepsFirstTimestamp pins that a repeated report does not push
// a stage's timestamp later than the moment it actually happened -- which would
// extend the execution deadline IsTimedOut computes from it.
func TestDuplicateReportKeepsFirstTimestamp(t *testing.T) {
	cmd := &Command{State: CommandStatePending, CreatedAt: time.Now()}

	if err := cmd.TransitionTo(CommandStateAcknowledged); err != nil {
		t.Fatalf("ack: %v", err)
	}
	first := *cmd.AcknowledgedAt

	time.Sleep(2 * time.Millisecond)
	if err := cmd.TransitionTo(CommandStateAcknowledged); err != nil {
		t.Fatalf("duplicate ack must not be an error: %v", err)
	}

	if !cmd.AcknowledgedAt.Equal(first) {
		t.Errorf("duplicate ack moved AcknowledgedAt from %v to %v",
			first, *cmd.AcknowledgedAt)
	}
}

// TestOutcomeConflictIsStillRefused pins the invariant the rank model keeps: a
// terminal state is absorbing. A late or duplicated OUTCOME must not overwrite a
// recorded one, because that is a real disagreement and hiding it would be worse
// than the ordering bug this change fixes.
func TestOutcomeConflictIsStillRefused(t *testing.T) {
	for _, tc := range []struct{ from, to CommandState }{
		{CommandStateSuccess, CommandStateFailed},
		{CommandStateFailed, CommandStateSuccess},
		{CommandStateSuccess, CommandStateTimedOut},
		{CommandStateTimedOut, CommandStateSuccess},
	} {
		cmd := &Command{State: tc.from, CreatedAt: time.Now()}
		if err := cmd.TransitionTo(tc.to); err == nil {
			t.Errorf("%s -> %s was accepted; a recorded outcome must not be overwritten",
				tc.from, tc.to)
		}
		if got := cmd.GetState(); got != tc.from {
			t.Errorf("%s -> %s changed the state to %s", tc.from, tc.to, got)
		}
	}
}

// TestUnknownStateIsRefused pins that an unrecognised state can neither be entered
// nor left, so a protocol change cannot quietly start advancing commands.
func TestUnknownStateIsRefused(t *testing.T) {
	cmd := &Command{State: CommandStatePending, CreatedAt: time.Now()}
	if err := cmd.TransitionTo(CommandState("bogus")); err == nil {
		t.Error("transition into an unknown state was accepted")
	}

	cmd2 := &Command{State: CommandState("bogus"), CreatedAt: time.Now()}
	if err := cmd2.TransitionTo(CommandStateSuccess); err == nil {
		t.Error("transition out of an unknown state was accepted")
	}
}
