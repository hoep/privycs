package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// dispatchPolicy applies the system-wide notification thresholds to the
// dispatch: how long an event is throttled after it was sent (notification
// cooldown, and the agent reconnect cooldown for agent up/down), which system
// alerts are too minor to send (minimum severity), and the escalation of an
// alert that keeps recurring.
type dispatchPolicy struct {
	// settings returns the thresholds in effect; nil or an error means the
	// defaults (5 minute cooldown, everything sent, no escalation).
	settings func(ctx context.Context) (*NotificationThresholds, error)

	mu sync.Mutex
	// occurrences per cooldown key and event type within the escalation
	// window, throttled ones included.
	seen map[string][]time.Time
	// pair keys whose alarm was held back by the minimum severity; their
	// all-clear is held back too.
	heldBack map[string]bool
}

// SetThresholdSource makes the dispatch follow the system-wide thresholds.
func (d *NotificationDispatcher) SetThresholdSource(settings func(ctx context.Context) (*NotificationThresholds, error)) {
	d.policy.mu.Lock()
	d.policy.settings = settings
	d.policy.mu.Unlock()
}

// current returns the thresholds in effect, or nil for the defaults.
func (p *dispatchPolicy) current() *NotificationThresholds {
	p.mu.Lock()
	settings := p.settings
	p.mu.Unlock()
	if settings == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	t, err := settings(ctx)
	if err != nil {
		return nil
	}
	return t
}

// severityRank orders severities for the minimum severity; a success (an
// all-clear) is not ranked here, see allows.
func severityRank(s NotificationSeverity) int {
	switch s {
	case SeverityCritical:
		return 3
	case SeverityWarning:
		return 2
	default:
		return 1
	}
}

func minSeverityRank(min string) int {
	switch min {
	case "critical":
		return 3
	case "warning":
		return 2
	default:
		return 1
	}
}

// allows applies the minimum severity. It covers system alerts (sent to
// everyone); a user's own account notices (password or MFA changed) are
// always sent. An all-clear is held back exactly when its alarm was.
func (p *dispatchPolicy) allows(t *NotificationThresholds, event NotificationEvent, pairKey string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if isPairedRecoveryEvent(event.Type) {
		if p.heldBack[pairKey] {
			delete(p.heldBack, pairKey)
			return false
		}
		return true
	}
	if t == nil || event.accountNotice() || event.Severity == SeveritySuccess {
		return true
	}
	if severityRank(event.Severity) >= minSeverityRank(t.MinSeverity) {
		if isPairedDownEvent(event.Type) {
			delete(p.heldBack, pairKey)
		}
		return true
	}
	if isPairedDownEvent(event.Type) {
		if p.heldBack == nil {
			p.heldBack = make(map[string]bool)
		}
		p.heldBack[pairKey] = true
	}
	return false
}

// escalate counts the occurrence and raises the severity of a system alert
// that recurs within the escalation window: from the tier 2 count one level
// up (info to warning, warning to critical), from the tier 3 count critical.
// All-clears and a user's own account notices are left alone.
func (p *dispatchPolicy) escalate(t *NotificationThresholds, event NotificationEvent, key string, now time.Time) NotificationEvent {
	if t == nil || !t.EscalationEnabled || t.EscalationWindowMinutes <= 0 ||
		event.accountNotice() || event.Severity == SeveritySuccess || isPairedRecoveryEvent(event.Type) {
		return event
	}
	window := time.Duration(t.EscalationWindowMinutes) * time.Minute
	slot := key + "|" + string(event.Type)

	p.mu.Lock()
	if p.seen == nil {
		p.seen = make(map[string][]time.Time)
	}
	kept := p.seen[slot][:0]
	for _, at := range p.seen[slot] {
		if now.Sub(at) < window {
			kept = append(kept, at)
		}
	}
	kept = append(kept, now)
	p.seen[slot] = kept
	count := len(kept)
	p.mu.Unlock()

	raised := event.Severity
	switch {
	case t.EscalationTier3Count > 0 && count >= t.EscalationTier3Count:
		raised = SeverityCritical
	case t.EscalationTier2Count > 0 && count >= t.EscalationTier2Count:
		if event.Severity == SeverityWarning {
			raised = SeverityCritical
		} else if event.Severity != SeverityCritical {
			raised = SeverityWarning
		}
	}
	if raised == event.Severity {
		return event
	}
	event.Severity = raised
	event.Escalated = true
	event.Title = fmt.Sprintf("%s (repeated %d times in %d min)", event.Title, count, t.EscalationWindowMinutes)
	return event
}

// cooldownFor is the throttle window after an event of eventType was sent.
func (p *dispatchPolicy) cooldownFor(t *NotificationThresholds, eventType string, fallback time.Duration) time.Duration {
	switch {
	case eventType == "overlay_routing_not_applied":
		return time.Hour
	case t == nil:
		return fallback
	case (eventType == string(EventAgentDisconnected) || eventType == string(EventAgentConnected)) && t.AgentReconnectCooldownSeconds > 0:
		return time.Duration(t.AgentReconnectCooldownSeconds) * time.Second
	case t.NotificationCooldownMinutes > 0:
		return time.Duration(t.NotificationCooldownMinutes) * time.Minute
	default:
		return fallback
	}
}
