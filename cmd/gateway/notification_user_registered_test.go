package main

// Tests for the self-registration notification.
//
// Both registration paths create the account inactive and refuse the login, so
// this notification is the only thing that tells an admin it happened at all.
// Three uninvited accounts were found by hand on 2026-08-29 precisely because
// nothing reported them.

import (
	"os"
	"strings"
	"testing"
	"time"
)

// A Gateway without a dispatcher must not panic. Tests build bare Gateways, and
// during start-up the dispatcher is not wired yet -- a missing notification may
// never turn a successful registration into a crash.
func TestNotifyUserSelfRegistered_NilDispatcher_DoesNotPanic(t *testing.T) {
	g := &Gateway{}
	g.notifyUserSelfRegistered("the registration form", "stranger@example.com", "stranger_x", "203.0.113.9")
	// Reaching this line is the assertion.
}

// A nil receiver must be tolerated as well.
func TestNotifyUserSelfRegistered_NilGateway_DoesNotPanic(t *testing.T) {
	var g *Gateway
	g.notifyUserSelfRegistered("OAuth (Google)", "stranger@example.com", "uuid", "203.0.113.9")
}

// The dispatched event has to reach the admins and carry enough to act on.
func TestNotifyUserSelfRegistered_DispatchesActionableEvent(t *testing.T) {
	d := &NotificationDispatcher{eventChan: make(chan NotificationEvent, 4)}
	g := &Gateway{notificationDispatcher: d}

	g.notifyUserSelfRegistered("the registration form", "stranger@example.com", "stranger_x", "203.0.113.9")

	select {
	case ev := <-d.eventChan:
		if ev.Type != EventSecurityUserRegistered {
			t.Errorf("type = %q, want %q", ev.Type, EventSecurityUserRegistered)
		}
		if ev.Category != CategorySecurityAlerts {
			t.Errorf("category = %q, want %q -- it would land in the wrong preference group", ev.Category, CategorySecurityAlerts)
		}
		if !ev.NotifyAll {
			t.Error("NotifyAll is false -- no admin would receive it")
		}
		// The message must name who registered; an admin decides on the address.
		if !strings.Contains(ev.Message, "stranger@example.com") {
			t.Errorf("message does not name the account: %q", ev.Message)
		}
		// And it must say the account cannot log in, so nobody panics.
		if !strings.Contains(strings.ToLower(ev.Message), "inactive") {
			t.Errorf("message does not say the account is inactive: %q", ev.Message)
		}
		for _, k := range []string{"email", "user_id", "method", "ip_address"} {
			if _, ok := ev.Metadata[k]; !ok {
				t.Errorf("metadata is missing %q", k)
			}
		}
		if ev.Metadata["ip_address"] != "203.0.113.9" {
			t.Errorf("ip_address = %v, want the caller address", ev.Metadata["ip_address"])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no event dispatched")
	}
}

// The method must be distinguishable: the form and OAuth are different doors,
// and an admin wants to know which one was used.
func TestNotifyUserSelfRegistered_NamesTheMethod(t *testing.T) {
	for _, method := range []string{"the registration form", "OAuth (Google)"} {
		d := &NotificationDispatcher{eventChan: make(chan NotificationEvent, 2)}
		g := &Gateway{notificationDispatcher: d}
		g.notifyUserSelfRegistered(method, "a@b.c", "id", "203.0.113.9")

		ev := <-d.eventChan
		if ev.Metadata["method"] != method {
			t.Errorf("metadata method = %v, want %q", ev.Metadata["method"], method)
		}
		if !strings.Contains(ev.Message, method) {
			t.Errorf("message does not name the method %q: %s", method, ev.Message)
		}
	}
}

// Both registration paths must call it. A path that creates an account without
// reporting it is the exact gap this closes, and it is easy to reintroduce by
// adding a third path or refactoring one away.
func TestBothSelfRegistrationPaths_Notify(t *testing.T) {
	for file, what := range map[string]string{
		"auth_endpoints.go":  "the public registration form",
		"oauth_processor.go": "OAuth self-registration",
	} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if !strings.Contains(string(src), "notifyUserSelfRegistered(") {
			t.Errorf("%s (%s) creates an account without notifying anyone", file, what)
		}
	}
}

// Severity must not be Info: this is something an admin should look at, and
// Info-level events are routinely filtered out of the noisier channels.
func TestNotifyUserSelfRegistered_SeverityIsAtLeastWarning(t *testing.T) {
	d := &NotificationDispatcher{eventChan: make(chan NotificationEvent, 2)}
	g := &Gateway{notificationDispatcher: d}
	g.notifyUserSelfRegistered("the registration form", "a@b.c", "id", "203.0.113.9")

	ev := <-d.eventChan
	if ev.Severity == SeverityInfo {
		t.Error("severity is Info -- an uninvited account deserves at least a warning")
	}
	if ev.Severity != SeverityWarning {
		t.Errorf("severity = %q, want %q", ev.Severity, SeverityWarning)
	}
}
