package main

// Tests for the "autostart interface is down" notification.
//
// The gap it closes: on 2026-09-03 a site-to-site tunnel was dead for two
// minutes after a reboot and nothing said so -- the operator found out by
// looking. The gateway had both halves of the fact all along (autostart is on,
// the interface is not active) and never put them together.

import (
	"os"
	"strings"
	"testing"
	"time"
)

func resetAutostartDownState() {
	autostartDownMu.Lock()
	autostartDownReported = map[string]time.Time{}
	autostartDownMu.Unlock()
}

func newAutostartNotifyGateway() (*Gateway, chan NotificationEvent) {
	ch := make(chan NotificationEvent, 8)
	return &Gateway{notificationDispatcher: &NotificationDispatcher{eventChan: ch}}, ch
}

// The event must be actionable: name the interface and the agent, and say what
// to look at on the host. A bare "interface down" sends the reader hunting.
func TestNotifyAutostartInterfaceDown_IsActionable(t *testing.T) {
	resetAutostartDownState()
	g, ch := newAutostartNotifyGateway()

	g.notifyAutostartInterfaceDown("agent-wireguard-branch", "wg0", "inactive", "wg-quick@wg0")

	select {
	case ev := <-ch:
		if !ev.NotifyAll {
			t.Error("NotifyAll is false -- no admin would receive it")
		}
		if ev.Severity == SeverityInfo {
			t.Error("severity Info -- a dead tunnel deserves more")
		}
		for _, want := range []string{"wg0", "agent-wireguard-branch"} {
			if !strings.Contains(ev.Message, want) {
				t.Errorf("message does not name %q: %s", want, ev.Message)
			}
		}
		// The diagnosis took a journalctl and a systemctl call; the message
		// should hand both over rather than make the reader rediscover them.
		if !strings.Contains(ev.Message, "systemctl status wg-quick@wg0") {
			t.Errorf("message does not say how to check the unit: %s", ev.Message)
		}
		if !strings.Contains(ev.Message, "journalctl -u wg-quick@wg0 -b") {
			t.Errorf("message does not point at the boot journal: %s", ev.Message)
		}
		if ev.Metadata["interface_name"] != "wg0" {
			t.Errorf("metadata interface_name = %v", ev.Metadata["interface_name"])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no event dispatched")
	}
}

// Snapshots arrive continuously. Without a cooldown one down interface would
// notify on every one of them, and the alert would be trained away.
func TestNotifyAutostartInterfaceDown_SecondReportIsSuppressed(t *testing.T) {
	resetAutostartDownState()
	g, ch := newAutostartNotifyGateway()

	g.notifyAutostartInterfaceDown("agent-a", "wg0", "inactive", "wg-quick@wg0")
	g.notifyAutostartInterfaceDown("agent-a", "wg0", "inactive", "wg-quick@wg0")

	if len(ch) != 1 {
		t.Errorf("dispatched %d events for the same interface, want 1", len(ch))
	}
}

// Different interfaces must not suppress each other.
func TestNotifyAutostartInterfaceDown_SeparatePerInterface(t *testing.T) {
	resetAutostartDownState()
	g, ch := newAutostartNotifyGateway()

	g.notifyAutostartInterfaceDown("agent-a", "wg0", "inactive", "wg-quick@wg0")
	g.notifyAutostartInterfaceDown("agent-a", "wg1", "inactive", "wg-quick@wg1")
	g.notifyAutostartInterfaceDown("agent-b", "wg0", "inactive", "wg-quick@wg0")

	if len(ch) != 3 {
		t.Errorf("dispatched %d events, want 3 -- interfaces are being conflated", len(ch))
	}
}

// Once an interface recovers, a later failure must be reported at once instead
// of waiting out the remaining cooldown.
func TestNotifyAutostartInterfaceDown_RecoveryReArms(t *testing.T) {
	resetAutostartDownState()
	g, ch := newAutostartNotifyGateway()

	g.notifyAutostartInterfaceDown("agent-a", "wg0", "inactive", "wg-quick@wg0")
	(&Gateway{}).clearAutostartInterfaceDown("agent-a", "wg0")
	g.notifyAutostartInterfaceDown("agent-a", "wg0", "inactive", "wg-quick@wg0")

	if len(ch) != 2 {
		t.Errorf("dispatched %d events, want 2 -- a failure after recovery was swallowed", len(ch))
	}
}

// A gateway without a dispatcher must not panic: this runs inside snapshot
// handling, on every agent message.
func TestNotifyAutostartInterfaceDown_NilDispatcher_DoesNotPanic(t *testing.T) {
	resetAutostartDownState()
	(&Gateway{}).notifyAutostartInterfaceDown("agent-a", "wg0", "inactive", "wg-quick@wg0")
	var g *Gateway
	g.notifyAutostartInterfaceDown("agent-a", "wg0", "inactive", "wg-quick@wg0")
}

// The reconcile loop has to call it, and only on a complete snapshot -- a
// partial one omits interfaces it has not covered yet, and alerting on those
// would be noise that teaches everyone to ignore the real thing.
func TestSnapshotReconcile_NotifiesOnlyOnCompleteSnapshots(t *testing.T) {
	src, err := os.ReadFile("websocket_interface_handlers.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	s := string(src)

	if !strings.Contains(s, "notifyAutostartInterfaceDown(") {
		t.Fatal("the snapshot reconcile never reports a down autostart interface -- the gap is open again")
	}
	if !strings.Contains(s, "clearAutostartInterfaceDown(") {
		t.Error("recovery is never recorded, so a later failure would be suppressed by the cooldown")
	}
	// The completeness guard must sit between the two.
	notifyAt := strings.Index(s, "notifyAutostartInterfaceDown(")
	guardAt := strings.LastIndex(s[:notifyAt], "if !complete {")
	if guardAt < 0 {
		t.Error("no completeness guard before the notification -- a partial snapshot would report interfaces it simply has not covered")
	}
}
