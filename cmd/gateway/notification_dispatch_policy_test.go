package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func policyThresholds() *NotificationThresholds {
	return &NotificationThresholds{
		MinSeverity:                   "warning",
		NotificationCooldownMinutes:   15,
		AgentReconnectCooldownSeconds: 120,
		EscalationEnabled:             true,
		EscalationTier2Count:          3,
		EscalationTier3Count:          5,
		EscalationWindowMinutes:       15,
	}
}

func TestDispatchPolicy_MinSeverity(t *testing.T) {
	var p dispatchPolicy
	th := policyThresholds()
	info := NotificationEvent{Type: EventVPNMetricsStopped, Severity: SeverityInfo, NotifyAll: true}
	if p.allows(th, info, "k") {
		t.Error("a system alert below the minimum must not be sent")
	}
	if !p.allows(th, NotificationEvent{Type: EventVPNMetricsStopped, Severity: SeverityWarning, NotifyAll: true}, "k") {
		t.Error("a warning must be sent at minimum warning")
	}
	if !p.allows(th, NotificationEvent{Type: EventSecurityPasswordChanged, Severity: SeverityInfo, UserID: "u1"}, "k") {
		t.Error("a user's own account notice is always sent")
	}
	if !p.allows(nil, info, "k") {
		t.Error("without settings everything is sent")
	}
}

// When the alarm of a pair was held back by the minimum severity, its
// all-clear is held back too; otherwise the all-clear is sent.
func TestDispatchPolicy_AllClearFollowsHeldBackAlarm(t *testing.T) {
	var p dispatchPolicy
	th := policyThresholds()
	th.MinSeverity = "critical"
	alarm := NotificationEvent{Type: EventHighCPUUsage, Severity: SeverityWarning, NotifyAll: true}
	clear := NotificationEvent{Type: EventHighCPUUsageResolved, Severity: SeveritySuccess, NotifyAll: true}
	if p.allows(th, alarm, "site_cpu:a1") {
		t.Fatal("warning alarm must be held back at minimum critical")
	}
	if p.allows(th, clear, "site_cpu:a1") {
		t.Fatal("the all-clear of a held-back alarm must be held back")
	}
	if !p.allows(th, clear, "site_cpu:a1") {
		t.Fatal("the hold is used up by one all-clear")
	}
	alarm.Severity = SeverityCritical
	if !p.allows(th, alarm, "site_cpu:a2") || !p.allows(th, clear, "site_cpu:a2") {
		t.Fatal("a sent alarm's all-clear is sent")
	}
}

func TestDispatchPolicy_Escalation(t *testing.T) {
	var p dispatchPolicy
	th := policyThresholds()
	now := time.Now()
	ev := NotificationEvent{Type: EventVPNMetricsStopped, Severity: SeverityWarning, Title: "Stale", NotifyAll: true}
	var got NotificationEvent
	for i := 0; i < 2; i++ {
		got = p.escalate(th, ev, "k", now.Add(time.Duration(i)*time.Minute))
	}
	if got.Severity != SeverityWarning {
		t.Fatalf("2 occurrences must not escalate, got %s", got.Severity)
	}
	got = p.escalate(th, ev, "k", now.Add(2*time.Minute))
	if got.Severity != SeverityCritical || !strings.Contains(got.Title, "repeated 3 times") {
		t.Fatalf("the 3rd occurrence must escalate to critical: %+v", got)
	}
	// Outside the window the count starts again.
	if got = p.escalate(th, ev, "k", now.Add(40*time.Minute)); got.Severity != SeverityWarning {
		t.Fatalf("old occurrences must fall out of the window, got %s", got.Severity)
	}
	// Info goes one level up at tier 2 and to critical at tier 3.
	info := NotificationEvent{Type: EventVPNMetricsStopped, Severity: SeverityInfo, NotifyAll: true}
	var sev []NotificationSeverity
	for i := 0; i < 5; i++ {
		sev = append(sev, p.escalate(th, info, "i", now.Add(time.Duration(i)*time.Second)).Severity)
	}
	if sev[2] != SeverityWarning || sev[4] != SeverityCritical {
		t.Fatalf("info escalation: %v", sev)
	}
	// All-clears and account notices are never escalated; disabled means off.
	clear := NotificationEvent{Type: EventAgentConnected, Severity: SeveritySuccess, NotifyAll: true}
	for i := 0; i < 6; i++ {
		if got := p.escalate(th, clear, "c", now); got.Severity != SeveritySuccess {
			t.Fatal("an all-clear must not escalate")
		}
	}
	th.EscalationEnabled = false
	for i := 0; i < 6; i++ {
		if got := p.escalate(th, ev, "off", now); got.Severity != SeverityWarning {
			t.Fatal("disabled escalation must not change the severity")
		}
	}
}

func TestDispatchPolicy_CooldownFor(t *testing.T) {
	var p dispatchPolicy
	th := policyThresholds()
	if d := p.cooldownFor(th, string(EventAgentDisconnected), 5*time.Minute); d != 2*time.Minute {
		t.Errorf("agent status uses the reconnect cooldown, got %v", d)
	}
	if d := p.cooldownFor(th, string(EventVPNMetricsStopped), 5*time.Minute); d != 15*time.Minute {
		t.Errorf("other events use the notification cooldown, got %v", d)
	}
	if d := p.cooldownFor(th, "overlay_routing_not_applied", 5*time.Minute); d != time.Hour {
		t.Errorf("overlay routing keeps its hour, got %v", d)
	}
	if d := p.cooldownFor(nil, string(EventVPNMetricsStopped), 5*time.Minute); d != 5*time.Minute {
		t.Errorf("without settings the fallback applies, got %v", d)
	}
}

func TestDispatchPolicy_Current(t *testing.T) {
	d := NewNotificationDispatcher(nil, nil, nil, nil, nil, nil)
	if d.policy.current() != nil {
		t.Fatal("no source: defaults")
	}
	d.SetThresholdSource(func(context.Context) (*NotificationThresholds, error) { return nil, errors.New("db down") })
	if d.policy.current() != nil {
		t.Fatal("a failing source means the defaults")
	}
	want := policyThresholds()
	d.SetThresholdSource(func(context.Context) (*NotificationThresholds, error) { return want, nil })
	if d.policy.current() != want {
		t.Fatal("the source's thresholds apply")
	}
}
