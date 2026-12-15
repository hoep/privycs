package main

import (
	"testing"
	"time"
)

func newCooldownTestDispatcher() *NotificationDispatcher {
	return &NotificationDispatcher{cooldowns: map[string]time.Time{}, cooldownDuration: 5 * time.Minute}
}

// A site that recovers within the cooldown of its "disconnected" alert must
// still be reported as reconnected; only a repeat of the same state waits.
func TestCooldown_RecoveryAfterOutageIsDelivered(t *testing.T) {
	d := newCooldownTestDispatcher()
	key := d.getCooldownKey(NotificationEvent{Type: EventAgentDisconnected, SourceID: "site-a"})
	d.setCooldown(key, string(EventAgentDisconnected))

	if d.isInCooldownFor(key, string(EventAgentConnected)) {
		t.Fatal("recovery after a delivered outage must not be held back")
	}
	if !d.isInCooldownFor(key, string(EventAgentDisconnected)) {
		t.Fatal("a repeated outage within the cooldown must be held back")
	}
}

// An outage shortly after a delivered recovery must go out too, or the site
// stays "up" for every recipient while it is down.
func TestCooldown_OutageAfterRecoveryIsDelivered(t *testing.T) {
	d := newCooldownTestDispatcher()
	key := d.getCooldownKey(NotificationEvent{Type: EventAgentConnected, SourceID: "site-b"})
	d.setCooldown(key, string(EventAgentConnected))

	if d.isInCooldownFor(key, string(EventAgentDisconnected)) {
		t.Fatal("outage after a delivered recovery must not be held back")
	}
	if !d.isInCooldownFor(key, string(EventAgentConnected)) {
		t.Fatal("a repeated recovery within the cooldown must be held back")
	}
}

func TestCooldown_ExpiredCooldownHoldsNothing(t *testing.T) {
	d := newCooldownTestDispatcher()
	d.cooldowns["agent_status:site-c"] = time.Now().Add(-time.Second)
	if d.isInCooldownFor("agent_status:site-c", string(EventAgentDisconnected)) {
		t.Fatal("expired cooldown must not throttle")
	}
}
