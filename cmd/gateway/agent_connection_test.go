package main

import (
	"errors"
	"fmt"
	"net"
	"syscall"
	"testing"
)

// TestIsClosedConnErr pins which error classes are treated as the benign
// "connection going away" race (logged at Debug, not Error).
func TestIsClosedConnErr(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"ErrConnectionClosed sentinel", ErrConnectionClosed, true},
		{"net.ErrClosed (use of closed network connection)", net.ErrClosed, true},
		{"wrapped net.ErrClosed", fmt.Errorf("write tcp: %w", net.ErrClosed), true},
		{"EPIPE (broken pipe)", syscall.EPIPE, true},
		{"ECONNRESET (connection reset)", syscall.ECONNRESET, true},
		{"wrapped ErrConnectionClosed", fmt.Errorf("send: %w", ErrConnectionClosed), true},
		{"nil error", nil, false},
		{"unrelated error", errors.New("json: unsupported value"), false},
		{"ErrAgentNotFound is not a closed-conn error", ErrAgentNotFound, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isClosedConnErr(c.err); got != c.want {
				t.Errorf("isClosedConnErr(%v) = %v, want %v", c.err, got, c.want)
			}
		})
	}
}

// TestSendMessage_ClosedConnectionReturnsSentinel verifies that once Close()
// has claimed a connection, SendMessage skips the write entirely and returns
// ErrConnectionClosed -- the reconnect-race guard. No real websocket needed:
// the closed-flag check short-circuits before the Conn is touched.
func TestSendMessage_ClosedConnectionReturnsSentinel(t *testing.T) {
	a := &AgentConnection{ID: "agent-test"}

	// Before Close(): a nil Conn yields ErrAgentNotFound (not the closed path).
	if err := a.SendMessage(GatewayMessage{Type: "ping"}); !errors.Is(err, ErrAgentNotFound) {
		t.Fatalf("pre-close SendMessage = %v, want ErrAgentNotFound", err)
	}

	a.Close()

	if !a.closed.Load() {
		t.Fatal("Close() did not set the closed flag")
	}
	if err := a.SendMessage(GatewayMessage{Type: "ping"}); !errors.Is(err, ErrConnectionClosed) {
		t.Errorf("post-close SendMessage = %v, want ErrConnectionClosed", err)
	}
}

// TestClose_Idempotent verifies Close() is safe to call repeatedly (closeOnce)
// and the closed flag stays set.
func TestClose_Idempotent(t *testing.T) {
	a := &AgentConnection{ID: "agent-test"}
	a.Close()
	a.Close() // must not panic (closeOnce) or unset the flag
	if !a.closed.Load() {
		t.Error("closed flag should remain set after repeated Close()")
	}
}
