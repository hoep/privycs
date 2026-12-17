package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Site health alerts: CPU, memory and disk usage each site reports, and the
// latency and packet loss each site measures on its connection to the
// gateway. A value must stay at a level for siteHealthSustainChecks checks in
// a row (one check per ResourceCheckInterval) before it is reported, so a
// short spike does not alert; the all-clear follows the same way once the
// value is back below the warning level.

// siteHealthSustainChecks is how many checks in a row a level must hold.
const siteHealthSustainChecks = 3

// siteHealthSample is the latest reading of one connected site.
type siteHealthSample struct {
	AgentID  string
	Hostname string

	HasSystem bool
	CPU       float64 // percent
	Memory    float64 // percent
	Disk      float64 // percent

	HasLatency bool
	LatencyMs  float64
	PacketLoss float64 // percent
}

// siteMetricKind is one monitored value of a site.
type siteMetricKind string

const (
	siteMetricCPU        siteMetricKind = "cpu"
	siteMetricMemory     siteMetricKind = "memory"
	siteMetricDisk       siteMetricKind = "disk"
	siteMetricLatency    siteMetricKind = "latency"
	siteMetricPacketLoss siteMetricKind = "packet_loss"
)

// Alert levels of a site metric.
const (
	siteLevelOK       = 0
	siteLevelWarning  = 1
	siteLevelCritical = 2
)

// siteMetricState is what the monitor remembers about one site metric.
type siteMetricState struct {
	level     int // level last reported (siteLevelOK: nothing reported)
	streak    int // checks in a row at a different level than reported
	streakMin int // lowest level seen during a rising streak
}

// siteMetricAction is what a check decided for one site metric.
type siteMetricAction int

const (
	siteActionNone siteMetricAction = iota
	siteActionAlarm
	siteActionRecover
)

// observedSiteLevel maps a value to a level; a threshold of 0 is not used.
func observedSiteLevel(value, warning, critical float64) int {
	switch {
	case critical > 0 && value >= critical:
		return siteLevelCritical
	case warning > 0 && value >= warning:
		return siteLevelWarning
	default:
		return siteLevelOK
	}
}

// nextSiteMetricState applies one reading. A higher level is reported after
// it held for sustain checks (at the lowest level seen meanwhile); the
// all-clear after the value stayed below the warning level for sustain
// checks. A drop from critical to warning is not reported separately.
func nextSiteMetricState(st siteMetricState, observed, sustain int) (siteMetricState, siteMetricAction) {
	switch {
	case observed > st.level:
		if st.streak == 0 || observed < st.streakMin {
			st.streakMin = observed
		}
		st.streak++
		if st.streak >= sustain {
			st.level, st.streak = st.streakMin, 0
			return st, siteActionAlarm
		}
		return st, siteActionNone
	case observed == siteLevelOK && st.level > siteLevelOK:
		st.streak++
		if st.streak >= sustain {
			st.level, st.streak = siteLevelOK, 0
			return st, siteActionRecover
		}
		return st, siteActionNone
	default:
		st.streak = 0
		return st, siteActionNone
	}
}

// siteHealthTracker keeps the state of every site metric.
type siteHealthTracker struct {
	mu     sync.Mutex
	states map[string]siteMetricState // agentID + "|" + kind
}

// siteMetricReading is one value to evaluate.
type siteMetricReading struct {
	kind              siteMetricKind
	value             float64
	warning, critical float64
}

// readingsFor lists the values of a sample with their thresholds.
func readingsFor(s siteHealthSample, cfg HealthMonitorConfig) []siteMetricReading {
	var out []siteMetricReading
	if s.HasSystem {
		out = append(out,
			siteMetricReading{siteMetricCPU, s.CPU, cfg.CPUWarningThreshold, cfg.CPUCriticalThreshold},
			siteMetricReading{siteMetricMemory, s.Memory, cfg.MemoryWarningThreshold, cfg.MemoryCriticalThreshold},
			siteMetricReading{siteMetricDisk, s.Disk, cfg.DiskWarningThreshold, cfg.DiskCriticalThreshold},
		)
	}
	if s.HasLatency {
		out = append(out,
			siteMetricReading{siteMetricLatency, s.LatencyMs, cfg.VPNHighLatencyMs, 0},
			siteMetricReading{siteMetricPacketLoss, s.PacketLoss, cfg.VPNPacketLossPercent, 0},
		)
	}
	return out
}

// evaluate applies the samples and returns the events to send. Sites without
// a sample (not connected) keep their state: their disconnect is reported
// separately, and once they are back the next readings decide.
func (t *siteHealthTracker) evaluate(samples []siteHealthSample, cfg HealthMonitorConfig) []NotificationEvent {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.states == nil {
		t.states = make(map[string]siteMetricState)
	}
	var events []NotificationEvent
	for _, s := range samples {
		for _, r := range readingsFor(s, cfg) {
			key := s.AgentID + "|" + string(r.kind)
			observed := observedSiteLevel(r.value, r.warning, r.critical)
			next, action := nextSiteMetricState(t.states[key], observed, siteHealthSustainChecks)
			t.states[key] = next
			switch action {
			case siteActionAlarm:
				threshold := r.warning
				if next.level == siteLevelCritical {
					threshold = r.critical
				}
				events = append(events, createSiteHealthEvent(r.kind, s, r.value, threshold, next.level))
			case siteActionRecover:
				events = append(events, createSiteHealthRecoveredEvent(r.kind, s, r.value, r.warning))
			}
		}
	}
	return events
}

// SetSiteHealthSource sets where the monitor reads the latest site values.
func (h *HealthMonitor) SetSiteHealthSource(source func() []siteHealthSample) {
	h.mutex.Lock()
	h.siteSource = source
	h.mutex.Unlock()
}

// monitorSiteHealth checks the site values periodically.
func (h *HealthMonitor) monitorSiteHealth() {
	defer h.wg.Done()
	ticker := time.NewTicker(h.config.ResourceCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-h.shutdown:
			return
		case <-ticker.C:
			h.checkSiteHealth()
		}
	}
}

// checkSiteHealth evaluates the latest values of all connected sites.
func (h *HealthMonitor) checkSiteHealth() {
	h.mutex.RLock()
	source := h.siteSource
	h.mutex.RUnlock()
	if source == nil {
		return
	}
	cfg := h.getEffectiveConfig(context.Background())
	for _, ev := range h.siteHealth.evaluate(source(), cfg) {
		go h.dispatcher.Dispatch(ev)
	}
}

// siteMetricEventTypes maps a metric to its alarm and all-clear events.
var siteMetricEventTypes = map[siteMetricKind][2]NotificationEventType{
	siteMetricCPU:        {EventHighCPUUsage, EventHighCPUUsageResolved},
	siteMetricMemory:     {EventHighMemoryUsage, EventHighMemoryUsageResolved},
	siteMetricDisk:       {EventDiskSpaceLow, EventDiskSpaceResolved},
	siteMetricLatency:    {EventVPNHighLatency, EventVPNHighLatencyResolved},
	siteMetricPacketLoss: {EventVPNPacketLoss, EventVPNPacketLossResolved},
}

// siteMetricText names a metric and its unit for messages.
func siteMetricText(kind siteMetricKind) (name, unit string) {
	switch kind {
	case siteMetricCPU:
		return "CPU usage", "%"
	case siteMetricMemory:
		return "Memory usage", "%"
	case siteMetricDisk:
		return "Disk usage", "%"
	case siteMetricLatency:
		return "Latency to the gateway", " ms"
	default:
		return "Packet loss to the gateway", "%"
	}
}

func siteDisplayName(s siteHealthSample) string {
	if s.Hostname != "" {
		return s.Hostname
	}
	return s.AgentID
}

// createSiteHealthEvent is the alarm for a site metric at level.
func createSiteHealthEvent(kind siteMetricKind, s siteHealthSample, value, threshold float64, level int) NotificationEvent {
	name, unit := siteMetricText(kind)
	severity := SeverityWarning
	if level == siteLevelCritical {
		severity = SeverityCritical
	}
	site := siteDisplayName(s)
	return NotificationEvent{
		Type:     siteMetricEventTypes[kind][0],
		Severity: severity,
		Category: CategoryHealthAlerts,
		Title:    fmt.Sprintf("%s high: %s", name, site),
		Message: fmt.Sprintf("%s on site '%s' is %.1f%s (threshold %.0f%s) for %d checks in a row.",
			name, site, value, unit, threshold, unit, siteHealthSustainChecks),
		Source:   site,
		SourceID: s.AgentID,
		Metadata: map[string]interface{}{
			"agent_id":     s.AgentID,
			"metric":       string(kind),
			"metric_value": value,
			"threshold":    threshold,
		},
		NotifyAll: true,
	}
}

// createSiteHealthRecoveredEvent is the all-clear for a site metric.
func createSiteHealthRecoveredEvent(kind siteMetricKind, s siteHealthSample, value, warning float64) NotificationEvent {
	name, unit := siteMetricText(kind)
	site := siteDisplayName(s)
	return NotificationEvent{
		Type:     siteMetricEventTypes[kind][1],
		Severity: SeveritySuccess,
		Category: CategoryHealthAlerts,
		Title:    fmt.Sprintf("%s back to normal: %s", name, site),
		Message: fmt.Sprintf("%s on site '%s' is %.1f%s again, below the warning threshold of %.0f%s.",
			name, site, value, unit, warning, unit),
		Source:   site,
		SourceID: s.AgentID,
		Metadata: map[string]interface{}{
			"agent_id":     s.AgentID,
			"metric":       string(kind),
			"metric_value": value,
		},
		NotifyAll: true,
	}
}

// siteHealthSamples reads the latest values of all connected sites.
func (g *Gateway) siteHealthSamples() []siteHealthSample {
	g.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0, len(g.agents))
	for _, a := range g.agents {
		agents = append(agents, a)
	}
	g.agentsMutex.RUnlock()

	samples := make([]siteHealthSample, 0, len(agents))
	for _, a := range agents {
		samples = append(samples, a.siteHealthSample())
	}
	return samples
}

// siteHealthSample reads this site's latest system values and connection
// quality; a value that is missing or not a number is left out.
func (a *AgentConnection) siteHealthSample() siteHealthSample {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	s := siteHealthSample{AgentID: a.ID, Hostname: a.Hostname}
	if sys := a.SystemMetrics; sys != nil {
		cpu, okC := sys["cpu_usage"].(float64)
		mem, okM := sys["memory_usage"].(float64)
		disk, okD := sys["disk_usage"].(float64)
		if okC && okM && okD {
			s.HasSystem, s.CPU, s.Memory, s.Disk = true, cpu, mem, disk
		}
	}
	if lat, ok := a.LatestMetrics["site_latency"].(SiteGatewayLatencyMessage); ok {
		s.HasLatency, s.LatencyMs, s.PacketLoss = true, lat.LatencyMS, lat.PacketLossPercent
	}
	return s
}
