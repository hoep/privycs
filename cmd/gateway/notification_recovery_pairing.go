package main

import "sync"

// Paired notifications: a "down" alert (agent disconnected, peer
// disconnected, VPN interface down) and its recovery share one key, the same
// one the cooldown uses (getCooldownKey).
//
// The recovery has to reach everyone the alarm reached. A disconnect is
// Critical and goes out on every enabled channel whatever the user's category
// settings; the recovery is Success and followed the category settings. A
// user who had turned off "Server Status" for e-mail therefore got the
// disconnect e-mail and never the reconnect: an alarm without its all-clear.

// isPairedDownEvent reports whether t is the "down" half of a pair.
func isPairedDownEvent(t NotificationEventType) bool {
	switch t {
	case EventAgentDisconnected, EventPeerDisconnected, EventVPNInterfaceDown,
		EventHighCPUUsage, EventHighMemoryUsage, EventDiskSpaceLow, EventVPNHighLatency, EventVPNPacketLoss,
		EventVPNMetricsStopped:
		return true
	}
	return false
}

// isPairedRecoveryEvent reports whether t is the recovery half of a pair.
func isPairedRecoveryEvent(t NotificationEventType) bool {
	switch t {
	case EventAgentConnected, EventPeerConnected, EventVPNInterfaceUp,
		EventHighCPUUsageResolved, EventHighMemoryUsageResolved, EventDiskSpaceResolved,
		EventVPNHighLatencyResolved, EventVPNPacketLossResolved, EventVPNMetricsResumed:
		return true
	}
	return false
}

// alarmDelivery is one user's channel ("email", "pushover", "telegram",
// "webhook") that received a down alert.
type alarmDelivery struct {
	userID  string
	channel string
}

// alarmDeliveries remembers, per pair key, which users' channels received the
// down alert, until the recovery has been sent. In memory only: after a
// gateway restart the health monitor no longer knows the outage either and
// sends no recovery.
type alarmDeliveries struct {
	mu   sync.Mutex
	sent map[string]map[alarmDelivery]bool
}

// record notes that userID's channel received the down alert for key.
func (a *alarmDeliveries) record(key, userID, channel string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sent == nil {
		a.sent = make(map[string]map[alarmDelivery]bool)
	}
	if a.sent[key] == nil {
		a.sent[key] = make(map[alarmDelivery]bool)
	}
	a.sent[key][alarmDelivery{userID, channel}] = true
}

// owed reports whether userID's channel received the down alert for key and
// so must get the recovery.
func (a *alarmDeliveries) owed(key, userID, channel string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sent[key][alarmDelivery{userID, channel}]
}

// clear forgets key once its recovery has gone out.
func (a *alarmDeliveries) clear(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.sent, key)
}

// wantsChannel decides whether user gets event on channel: the category is
// enabled for it, the event is Critical by itself, or it is the recovery of an
// alarm this channel received. A Critical reached only through escalation
// (a recurring Warning) does not override a category the user switched off:
// a flapping peer must not turn an opted-out category into mail to everyone.
func (d *NotificationDispatcher) wantsChannel(user UserNotificationPrefs, event NotificationEvent, channel string) bool {
	if enabled, ok := user.Categories[channel+"_"+string(event.Category)]; ok && enabled {
		return true
	}
	if event.Severity == SeverityCritical && !event.Escalated {
		return true
	}
	return isPairedRecoveryEvent(event.Type) && d.alarms.owed(d.getCooldownKey(event), user.UserID, channel)
}

// noteDelivery records a down alert sent to user on channel, so its
// recovery follows it there.
func (d *NotificationDispatcher) noteDelivery(user UserNotificationPrefs, event NotificationEvent, channel string) {
	if isPairedDownEvent(event.Type) {
		d.alarms.record(d.getCooldownKey(event), user.UserID, channel)
	}
}
