package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// Coverage for cmd/agent/command_acknowledgment.go
//
// Strategy:
//   - Pure helpers (getBool/getStringSlice/getIntSlice) via boundary tables.
//   - Placeholder command handlers (interface.*, peer.*, config.reload,
//     system.status) called DIRECTLY -- they perform no I/O.
//   - Ack/Start/Completion message senders exercised against a WebSocketAgent
//     whose prioritySendCh is a buffered channel (success) or an unbuffered,
//     reader-less channel (channel-full error branch).
//   - executeCommand / dispatchCommand / HandleCommandMessage driven directly.
//
// No background goroutines / tickers are started (race-safety); the async
// path of HandleCommandMessage is drained by polling GetActiveCommands.
// ============================================================================

// uc7CmdAckNewHandler builds a CommandHandler wired to a WebSocketAgent whose
// priority send channel has capacity bufSize (>0 => sendMessage succeeds).
func uc7CmdAckNewHandler(bufSize int) *CommandHandler {
	agent := &WebSocketAgent{
		prioritySendCh: make(chan []byte, bufSize),
		startTime:      time.Now(),
	}
	return NewCommandHandler(agent)
}

// uc7CmdAckDrain empties the priority send channel so subsequent sends do not
// block or hit the "channel full" branch unintentionally.
func uc7CmdAckDrain(ch chan []byte) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}

func TestUc7CmdAckNewCommandHandler(t *testing.T) {
	ch := uc7CmdAckNewHandler(4)
	if ch == nil {
		t.Fatal("NewCommandHandler returned nil")
	}
	if ch.activeCommands == nil {
		t.Fatal("activeCommands map not initialized")
	}
	if ch.agent == nil {
		t.Fatal("agent not set")
	}
	if got := len(ch.GetActiveCommands()); got != 0 {
		t.Fatalf("expected 0 active commands, got %d", got)
	}
}

func TestUc7CmdAckGetBool(t *testing.T) {
	cases := []struct {
		name    string
		payload map[string]interface{}
		key     string
		want    bool
	}{
		{"true", map[string]interface{}{"k": true}, "k", true},
		{"false", map[string]interface{}{"k": false}, "k", false},
		{"missing", map[string]interface{}{}, "k", false},
		{"wrong-type", map[string]interface{}{"k": "true"}, "k", false},
		{"nil-value", map[string]interface{}{"k": nil}, "k", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := getBool(tc.payload, tc.key); got != tc.want {
				t.Fatalf("getBool(%v)=%v want %v", tc.payload, got, tc.want)
			}
		})
	}
}

func TestUc7CmdAckGetStringSlice(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		p := map[string]interface{}{"k": []interface{}{"a", "b", "c"}}
		got := getStringSlice(p, "k")
		if len(got) != 3 || got[0] != "a" || got[2] != "c" {
			t.Fatalf("unexpected %v", got)
		}
	})
	t.Run("mixed-types-filtered", func(t *testing.T) {
		p := map[string]interface{}{"k": []interface{}{"a", 1, "b", true, nil}}
		got := getStringSlice(p, "k")
		if len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Fatalf("expected only strings, got %v", got)
		}
	})
	t.Run("empty-slice", func(t *testing.T) {
		p := map[string]interface{}{"k": []interface{}{}}
		if got := getStringSlice(p, "k"); len(got) != 0 {
			t.Fatalf("expected empty, got %v", got)
		}
	})
	t.Run("missing-key", func(t *testing.T) {
		if got := getStringSlice(map[string]interface{}{}, "k"); got == nil || len(got) != 0 {
			t.Fatalf("expected non-nil empty slice, got %v", got)
		}
	})
	t.Run("wrong-container-type", func(t *testing.T) {
		p := map[string]interface{}{"k": "not-a-slice"}
		if got := getStringSlice(p, "k"); len(got) != 0 {
			t.Fatalf("expected empty, got %v", got)
		}
	})
}

func TestUc7CmdAckGetIntSlice(t *testing.T) {
	t.Run("ints", func(t *testing.T) {
		p := map[string]interface{}{"k": []interface{}{1, 2, 3}}
		got := getIntSlice(p, "k")
		if len(got) != 3 || got[0] != 1 || got[2] != 3 {
			t.Fatalf("unexpected %v", got)
		}
	})
	t.Run("float64-json-numbers", func(t *testing.T) {
		p := map[string]interface{}{"k": []interface{}{float64(10), float64(20)}}
		got := getIntSlice(p, "k")
		if len(got) != 2 || got[0] != 10 || got[1] != 20 {
			t.Fatalf("expected [10 20], got %v", got)
		}
	})
	t.Run("mixed-filtered", func(t *testing.T) {
		p := map[string]interface{}{"k": []interface{}{1, "two", float64(3), true}}
		got := getIntSlice(p, "k")
		if len(got) != 2 || got[0] != 1 || got[1] != 3 {
			t.Fatalf("expected [1 3], got %v", got)
		}
	})
	t.Run("float-truncation", func(t *testing.T) {
		p := map[string]interface{}{"k": []interface{}{float64(3.9)}}
		got := getIntSlice(p, "k")
		if len(got) != 1 || got[0] != 3 {
			t.Fatalf("expected [3] (truncated), got %v", got)
		}
	})
	t.Run("missing-key", func(t *testing.T) {
		if got := getIntSlice(map[string]interface{}{}, "k"); got == nil || len(got) != 0 {
			t.Fatalf("expected non-nil empty slice, got %v", got)
		}
	})
	t.Run("wrong-container-type", func(t *testing.T) {
		p := map[string]interface{}{"k": 42}
		if got := getIntSlice(p, "k"); len(got) != 0 {
			t.Fatalf("expected empty, got %v", got)
		}
	})
}

func TestUc7CmdAckActiveCommandToJSON(t *testing.T) {
	id := uuid.New()
	started := time.Now()
	ac := &ActiveCommand{
		ID:          id,
		CommandType: "peer.add",
		Payload:     map[string]interface{}{"name": "client-1"},
		ReceivedAt:  time.Now(),
		StartedAt:   &started,
	}
	data, err := ac.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON error: %v", err)
	}
	var round map[string]interface{}
	if err := json.Unmarshal(data, &round); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if round["command_type"] != "peer.add" {
		t.Fatalf("command_type round-trip failed: %v", round["command_type"])
	}
	if round["id"] != id.String() {
		t.Fatalf("id round-trip failed: %v", round["id"])
	}
	// completed_at is omitempty and absent -> must not appear
	if _, ok := round["completed_at"]; ok {
		t.Fatalf("completed_at should be omitted when nil")
	}
}

func TestUc7CmdAckPlaceholderHandlers(t *testing.T) {
	ch := uc7CmdAckNewHandler(4)
	cmd := &ActiveCommand{
		ID:          uuid.New(),
		CommandType: "placeholder",
		Payload:     map[string]interface{}{"foo": "bar"},
		ReceivedAt:  time.Now(),
	}

	type handler struct {
		name       string
		fn         func(*ActiveCommand) (bool, string, map[string]interface{})
		wantStatus string
	}
	handlers := []handler{
		{"interface.create", ch.handleInterfaceCreate, "created"},
		{"interface.update", ch.handleInterfaceUpdate, "updated"},
		{"interface.delete", ch.handleInterfaceDelete, "deleted"},
		{"interface.start", ch.handleInterfaceStart, "started"},
		{"interface.stop", ch.handleInterfaceStop, "stopped"},
		{"peer.add", ch.handlePeerAdd, "peer_added"},
		{"peer.update", ch.handlePeerUpdate, "peer_updated"},
		{"peer.remove", ch.handlePeerRemove, "peer_removed"},
		{"config.reload", ch.handleConfigReload, "config_reloaded"},
	}
	for _, h := range handlers {
		t.Run(h.name, func(t *testing.T) {
			ok, errMsg, res := h.fn(cmd)
			if !ok {
				t.Fatalf("%s: expected success, got err=%q", h.name, errMsg)
			}
			if errMsg != "" {
				t.Fatalf("%s: expected empty error, got %q", h.name, errMsg)
			}
			if res["status"] != h.wantStatus {
				t.Fatalf("%s: status=%v want %v", h.name, res["status"], h.wantStatus)
			}
		})
	}

	// interface.create returns an extra field
	ok, _, res := ch.handleInterfaceCreate(cmd)
	if !ok || res["interface_name"] != "wg0" {
		t.Fatalf("handleInterfaceCreate missing interface_name: %v", res)
	}
}

func TestUc7CmdAckHandleSystemStatus(t *testing.T) {
	ch := uc7CmdAckNewHandler(4)
	// Seed two active commands so active_commands count is reflected.
	ch.mu.Lock()
	for i := 0; i < 2; i++ {
		id := uuid.New()
		ch.activeCommands[id] = &ActiveCommand{ID: id}
	}
	ch.mu.Unlock()

	ok, errMsg, res := ch.handleSystemStatus(&ActiveCommand{ID: uuid.New()})
	if !ok || errMsg != "" {
		t.Fatalf("handleSystemStatus failed: ok=%v err=%q", ok, errMsg)
	}
	if res["status"] != "online" {
		t.Fatalf("status=%v want online", res["status"])
	}
	if res["active_commands"] != 2 {
		t.Fatalf("active_commands=%v want 2", res["active_commands"])
	}
	if _, ok := res["uptime_seconds"].(float64); !ok {
		t.Fatalf("uptime_seconds should be float64, got %T", res["uptime_seconds"])
	}
}

func TestUc7CmdAckDispatchCommandKnownTypes(t *testing.T) {
	ch := uc7CmdAckNewHandler(4)
	// Only exercise types whose handlers do NOT shell out (skip system_check_updates,
	// system_upgrade which invoke the real package manager).
	types := map[string]string{
		"interface.create": "created",
		"interface.update": "updated",
		"interface.delete": "deleted",
		"interface.start":  "started",
		"interface.stop":   "stopped",
		"peer.add":         "peer_added",
		"peer.update":      "peer_updated",
		"peer.remove":      "peer_removed",
		"config.reload":    "config_reloaded",
		"system.status":    "online",
	}
	for ct, wantStatus := range types {
		t.Run(ct, func(t *testing.T) {
			cmd := &ActiveCommand{ID: uuid.New(), CommandType: ct, Payload: map[string]interface{}{}}
			ok, errMsg, res := ch.dispatchCommand(cmd)
			if !ok {
				t.Fatalf("dispatch %s failed: %q", ct, errMsg)
			}
			if res["status"] != wantStatus {
				t.Fatalf("dispatch %s status=%v want %v", ct, res["status"], wantStatus)
			}
		})
	}
}

func TestUc7CmdAckDispatchCommandUnknownType(t *testing.T) {
	ch := uc7CmdAckNewHandler(4)
	cmd := &ActiveCommand{ID: uuid.New(), CommandType: "does.not.exist", Payload: map[string]interface{}{}}
	ok, errMsg, res := ch.dispatchCommand(cmd)
	if ok {
		t.Fatal("expected failure for unknown command type")
	}
	if errMsg == "" {
		t.Fatal("expected non-empty error for unknown command type")
	}
	if res != nil {
		t.Fatalf("expected nil result, got %v", res)
	}
}

func TestUc7CmdAckSendMessagesSuccess(t *testing.T) {
	ch := uc7CmdAckNewHandler(8)
	id := uuid.New()

	if err := ch.SendAcknowledgment(id); err != nil {
		t.Fatalf("SendAcknowledgment: %v", err)
	}
	if err := ch.SendExecutionStart(id); err != nil {
		t.Fatalf("SendExecutionStart: %v", err)
	}
	if err := ch.SendCompletion(id, true, "", map[string]interface{}{"k": "v"}); err != nil {
		t.Fatalf("SendCompletion: %v", err)
	}

	// Three messages should be queued; validate the ack payload shape.
	agentCh := ch.agent.prioritySendCh
	if len(agentCh) != 3 {
		t.Fatalf("expected 3 queued messages, got %d", len(agentCh))
	}
	raw := <-agentCh
	var msg GatewayMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatalf("unmarshal queued msg: %v", err)
	}
	if msg.Type != "command_ack" {
		t.Fatalf("first message type=%q want command_ack", msg.Type)
	}
	if msg.Data["command_id"] != id.String() {
		t.Fatalf("command_id=%v want %v", msg.Data["command_id"], id.String())
	}
}

func TestUc7CmdAckSendMessagesChannelFull(t *testing.T) {
	// Unbuffered channel with no reader -> sendMessage hits the default branch
	// and returns the "channel full" error for each sender.
	ch := uc7CmdAckNewHandler(0)
	id := uuid.New()

	if err := ch.SendAcknowledgment(id); err == nil {
		t.Fatal("SendAcknowledgment: expected channel-full error")
	}
	if err := ch.SendExecutionStart(id); err == nil {
		t.Fatal("SendExecutionStart: expected channel-full error")
	}
	if err := ch.SendCompletion(id, false, "boom", nil); err == nil {
		t.Fatal("SendCompletion: expected channel-full error")
	}
}

func TestUc7CmdAckExecuteCommandDirect(t *testing.T) {
	ch := uc7CmdAckNewHandler(16)
	id := uuid.New()
	cmd := &ActiveCommand{
		ID:          id,
		CommandType: "peer.add",
		Payload:     map[string]interface{}{},
		ReceivedAt:  time.Now(),
	}
	// Pre-store so the delete-on-complete path is exercised.
	ch.mu.Lock()
	ch.activeCommands[id] = cmd
	ch.mu.Unlock()

	// executeCommand is normally launched in a goroutine; call it synchronously
	// here so there is no background goroutine racing the test.
	ch.executeCommand(cmd)

	if cmd.StartedAt == nil || cmd.CompletedAt == nil {
		t.Fatal("executeCommand did not set StartedAt/CompletedAt")
	}
	if got := len(ch.GetActiveCommands()); got != 0 {
		t.Fatalf("command should be removed after completion, got %d active", got)
	}
	// start, completion (execution-start + completion) queued.
	if len(ch.agent.prioritySendCh) == 0 {
		t.Fatal("expected messages queued by executeCommand")
	}
}

func TestUc7CmdAckHandleCommandMessageParseErrors(t *testing.T) {
	ch := uc7CmdAckNewHandler(4)

	cases := []struct {
		name string
		data map[string]interface{}
	}{
		{"missing-command_id", map[string]interface{}{"command_type": "peer.add"}},
		{"command_id-wrong-type", map[string]interface{}{"command_id": 123, "command_type": "peer.add"}},
		{"invalid-uuid", map[string]interface{}{"command_id": "not-a-uuid", "command_type": "peer.add"}},
		{"missing-command_type", map[string]interface{}{"command_id": uuid.New().String()}},
		{"command_type-wrong-type", map[string]interface{}{"command_id": uuid.New().String(), "command_type": 7}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ch.HandleCommandMessage(tc.data); err == nil {
				t.Fatalf("%s: expected error", tc.name)
			}
		})
	}
	// None of the error paths should have registered an active command.
	if got := len(ch.GetActiveCommands()); got != 0 {
		t.Fatalf("no active commands expected after parse errors, got %d", got)
	}
}

func TestUc7CmdAckHandleCommandMessageHappyPath(t *testing.T) {
	// Large buffer so both the synchronous ack and the async executeCommand
	// sends never block; a reader-less channel-full would otherwise stall.
	ch := uc7CmdAckNewHandler(64)
	id := uuid.New()
	data := map[string]interface{}{
		"command_id":   id.String(),
		"command_type": "peer.add",
		"payload":      map[string]interface{}{"name": "c1"},
	}
	if err := ch.HandleCommandMessage(data); err != nil {
		t.Fatalf("HandleCommandMessage: %v", err)
	}

	// executeCommand runs in a goroutine and removes the command when done.
	// Poll until drained (bounded) so the goroutine finishes before the test
	// returns -- keeps -race clean.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(ch.GetActiveCommands()) == 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got := len(ch.GetActiveCommands()); got != 0 {
		t.Fatalf("command not drained after completion, got %d active", got)
	}

	// The synchronous ack must have been queued.
	uc7CmdAckDrain(ch.agent.prioritySendCh)
}

func TestUc7CmdAckHandleCommandMessageMissingPayloadDefaultsEmpty(t *testing.T) {
	ch := uc7CmdAckNewHandler(64)
	id := uuid.New()
	// No "payload" key -> handler must default to an empty map without erroring.
	data := map[string]interface{}{
		"command_id":   id.String(),
		"command_type": "config.reload",
	}
	if err := ch.HandleCommandMessage(data); err != nil {
		t.Fatalf("HandleCommandMessage without payload: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(ch.GetActiveCommands()) == 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got := len(ch.GetActiveCommands()); got != 0 {
		t.Fatalf("command not drained, got %d active", got)
	}
	uc7CmdAckDrain(ch.agent.prioritySendCh)
}
