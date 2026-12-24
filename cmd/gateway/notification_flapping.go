package main

import (
	"context"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// While a site or peer flaps, its up and down notifications are held back. The
// last one held back is kept: when the source has settled and its state differs
// from what was reported, that notification is sent after all. Without it a
// site that came back and then went down for good was never reported.

type heldStateChange struct {
	event NotificationEvent
	at    time.Time
}

type flapHolder struct {
	mu       sync.Mutex
	reported map[string]NotificationEventType // state last sent, per source
	held     map[string]heldStateChange       // latest state held back
}

func (f *flapHolder) note(key string, event NotificationEvent, suppressed bool, now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.reported == nil {
		f.reported = make(map[string]NotificationEventType)
		f.held = make(map[string]heldStateChange)
	}
	if suppressed {
		f.held[key] = heldStateChange{event, now}
		return
	}
	f.reported[key] = event.Type
	delete(f.held, key)
}

// settled returns the held changes whose source has been quiet for the window
// and whose state was not reported. A source of which nothing was reported is
// taken to be up.
func (f *flapHolder) settled(window time.Duration, now time.Time) []NotificationEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	var events []NotificationEvent
	for key, held := range f.held {
		if now.Sub(held.at) < window {
			continue
		}
		delete(f.held, key)
		last, known := f.reported[key]
		if held.event.Type == last || (!known && isPairedRecoveryEvent(held.event.Type)) {
			continue
		}
		f.reported[key] = held.event.Type
		events = append(events, held.event)
	}
	return events
}

func (f *flapHolder) forget(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.held, key)
	delete(f.reported, key)
}

// dispatchStateChange sends an up or down event of a source, or holds it back
// while the source is flapping.
func (h *HealthMonitor) dispatchStateChange(sourceType string, event NotificationEvent) {
	suppressed := h.shouldSuppressFlapping(event.SourceID, sourceType, string(event.Type))
	h.flaps.note(sourceType+":"+event.SourceID, event, suppressed, time.Now())
	if !suppressed {
		go h.dispatcher.Dispatch(event)
	}
}

// reportSettled sends what was held back for sources that no longer flap.
func (h *HealthMonitor) reportSettled(now time.Time) {
	window := 5 * time.Minute
	if h.thresholdService != nil {
		if t, err := h.thresholdService.SystemThresholds(context.Background()); err == nil && t.AgentFlapWindowSeconds > 0 {
			window = time.Duration(t.AgentFlapWindowSeconds) * time.Second
		}
	}
	for _, event := range h.flaps.settled(window, now) {
		logger.Info("State of %s settled after flapping: %s", event.SourceID, event.Type)
		go h.dispatcher.Dispatch(event)
	}
}
