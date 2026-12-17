package main

import "testing"

// A user who turned off "Server Status" for e-mail: the Critical disconnect
// still reaches them there, so the reconnect must too.
func recoveryTestUser(id string) UserNotificationPrefs {
	return UserNotificationPrefs{
		UserID:       id,
		Email:        id + "@example.test",
		EmailEnabled: true,
		Categories:   map[string]bool{"email_server_status": false},
	}
}

func agentReconnectedEvent(agentID string) NotificationEvent {
	return NotificationEvent{
		Type:     EventAgentConnected,
		Severity: SeveritySuccess,
		Category: CategoryServerStatus,
		SourceID: agentID,
	}
}

// Before: the disconnect e-mail went out (Critical), the reconnect did not
// (Success, category off). Now the all-clear follows the alarm.
func TestRecoveryFollowsAlarm_ReconnectReachesWhoGotTheDisconnect(t *testing.T) {
	d := &NotificationDispatcher{}
	user := recoveryTestUser("u1")

	if d.wantsChannel(user, agentReconnectedEvent("agent-a"), "email") {
		t.Fatal("without a delivered alarm the reconnect must follow the category setting (off)")
	}

	d.notifyUser(user, CreateAgentDisconnectedEvent("agent-a", "site-a"))

	if !d.wantsChannel(user, agentReconnectedEvent("agent-a"), "email") {
		t.Fatal("the reconnect must reach the e-mail channel that got the disconnect")
	}
}

// Only the channels and users the alarm reached, and only for that agent.
func TestRecoveryFollowsAlarm_OnlyTheSameUserChannelAndAgent(t *testing.T) {
	d := &NotificationDispatcher{}
	d.notifyUser(recoveryTestUser("u1"), CreateAgentDisconnectedEvent("agent-a", "site-a"))

	other := recoveryTestUser("u2")
	if d.wantsChannel(other, agentReconnectedEvent("agent-a"), "email") {
		t.Error("a user who did not get the alarm must not get the recovery through the pairing")
	}
	if d.wantsChannel(recoveryTestUser("u1"), agentReconnectedEvent("agent-a"), "telegram") {
		t.Error("a channel that did not get the alarm must not get the recovery through the pairing")
	}
	if d.wantsChannel(recoveryTestUser("u1"), agentReconnectedEvent("agent-b"), "email") {
		t.Error("another agent's recovery must not be paired with agent-a's alarm")
	}
}

// Once the recovery went out the pair is closed: a later reconnect without a
// new alarm follows the category setting again.
func TestRecoveryFollowsAlarm_ClearedAfterRecovery(t *testing.T) {
	d := &NotificationDispatcher{}
	user := recoveryTestUser("u1")
	d.notifyUser(user, CreateAgentDisconnectedEvent("agent-a", "site-a"))

	d.alarms.clear(d.getCooldownKey(agentReconnectedEvent("agent-a")))

	if d.wantsChannel(user, agentReconnectedEvent("agent-a"), "email") {
		t.Fatal("after the pair is closed the reconnect must follow the category setting again")
	}
}

// Events that are not a recovery keep the old rules: category or Critical.
func TestWantsChannel_UnpairedEventsUnchanged(t *testing.T) {
	d := &NotificationDispatcher{}
	user := recoveryTestUser("u1")
	info := NotificationEvent{Type: "backup_completed", Severity: SeveritySuccess, Category: CategoryServerStatus, SourceID: "x"}
	if d.wantsChannel(user, info, "email") {
		t.Error("a non-critical event with the category off must not be sent")
	}
	user.Categories["email_server_status"] = true
	if !d.wantsChannel(user, info, "email") {
		t.Error("an enabled category must be sent")
	}
	crit := NotificationEvent{Type: "disk_full", Severity: SeverityCritical, Category: CategoryServerStatus, SourceID: "x"}
	if !d.wantsChannel(recoveryTestUser("u3"), crit, "email") {
		t.Error("a critical event must be sent whatever the category")
	}
}

// Peer and VPN interface pairs follow the same rule.
func TestPairedEventKinds(t *testing.T) {
	for _, down := range []NotificationEventType{EventAgentDisconnected, EventPeerDisconnected, EventVPNInterfaceDown} {
		if !isPairedDownEvent(down) || isPairedRecoveryEvent(down) {
			t.Errorf("%s must be a down event", down)
		}
	}
	for _, up := range []NotificationEventType{EventAgentConnected, EventPeerConnected, EventVPNInterfaceUp} {
		if !isPairedRecoveryEvent(up) || isPairedDownEvent(up) {
			t.Errorf("%s must be a recovery event", up)
		}
	}
}
