package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// suricataAutoUpdateStatePath persists the auto-update setting so the periodic
// timer survives an agent restart WITHOUT the gateway re-pushing the config (the
// main Suricata config is only pushed on user-save, not on connect).
var suricataAutoUpdateStatePath = privycsConfigDir + "/suricata_autoupdate.json"

// minSuricataUpdateInterval is the floor for the configured frequency. ET Open
// publishes roughly daily; anything below a minute is almost certainly a typo
// and would thrash suricata-update.
const minSuricataUpdateInterval = time.Minute

// defaultSuricataUpdateFrequency matches the DB column default.
const defaultSuricataUpdateFrequency = "1d"

// defaultSuricataUpdateHour / Minute match the DB column defaults (03:00) and
// are applied when a persisted state predates the fixed-time feature.
const (
	defaultSuricataUpdateHour   = 3
	defaultSuricataUpdateMinute = 0
)

// suricataAutoUpdateState is the persisted on-disk state.
type suricataAutoUpdateState struct {
	Enabled   bool      `json:"enabled"`
	Frequency string    `json:"frequency"`
	Hour      int       `json:"hour"`
	Minute    int       `json:"minute"`
	LastRun   time.Time `json:"last_run"`
}

// suricataAutoUpdateManager owns the single periodic ruleset-update goroutine.
// Reconfiguring stops the old goroutine and (when enabled) starts a fresh one.
type suricataAutoUpdateManager struct {
	mu     sync.Mutex
	agent  *WebSocketAgent
	cancel context.CancelFunc
	state  suricataAutoUpdateState
}

var suricataAutoUpdate = &suricataAutoUpdateManager{}

// parseSuricataUpdateFrequency parses a human duration with CASE-SENSITIVE units
// m=minutes, h=hours, d=days, w=weeks, M=months(~30d), Y=years(~365d). A bare
// number is treated as minutes. Months/years are approximated — fine for a
// ruleset-update cadence. Enforces the 1-minute floor.
func parseSuricataUpdateFrequency(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty frequency")
	}

	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0, fmt.Errorf("frequency %q must start with a number", s)
	}

	n, err := strconv.Atoi(s[:i])
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid quantity in frequency %q", s)
	}

	var per time.Duration
	switch strings.TrimSpace(s[i:]) {
	case "", "m":
		per = time.Minute
	case "h":
		per = time.Hour
	case "d":
		per = 24 * time.Hour
	case "w":
		per = 7 * 24 * time.Hour
	case "M":
		per = 30 * 24 * time.Hour
	case "Y":
		per = 365 * 24 * time.Hour
	default:
		return 0, fmt.Errorf("unknown unit in frequency %q (use m/h/d/w/M/Y)", s)
	}

	d := time.Duration(n) * per
	if d < minSuricataUpdateInterval {
		d = minSuricataUpdateInterval
	}
	return d, nil
}

// attach binds the manager to the agent and restores the persisted state at
// startup, starting the timer if it was enabled (without an immediate run).
func (m *suricataAutoUpdateManager) attach(agent *WebSocketAgent) {
	st := loadSuricataAutoUpdateState()

	m.mu.Lock()
	m.agent = agent
	// Seed the in-memory state (esp. LastRun) so configure() preserves it instead
	// of resetting the nightly schedule on every reconnect.
	m.state = st
	m.mu.Unlock()

	if st.Enabled {
		logger.Info("Restoring Suricata auto-update from disk (every %s at %02d:%02d)", st.Frequency, st.Hour, st.Minute)
	}
	m.configure(st.Enabled, st.Frequency, st.Hour, st.Minute, false)
}

// configure (re)starts or stops the periodic update goroutine and persists the
// new state. runNow triggers one immediate update (used for a user-initiated
// enable, NOT for the startup restore — avoids hammering on reconnect loops).
// unchanged reports whether the given schedule equals the active one and,
// when enabled, its timer is running.
func (m *suricataAutoUpdateManager) unchanged(enabled bool, frequency string, hour, minute int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if strings.TrimSpace(frequency) == "" {
		frequency = defaultSuricataUpdateFrequency
	}
	st := m.state
	if st.Enabled != enabled || st.Frequency != frequency || st.Hour != hour || st.Minute != minute {
		return false
	}
	return !enabled || m.cancel != nil
}

func (m *suricataAutoUpdateManager) configure(enabled bool, frequency string, hour, minute int, runNow bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if strings.TrimSpace(frequency) == "" {
		frequency = defaultSuricataUpdateFrequency
	}
	if hour < 0 || hour > 23 {
		hour = defaultSuricataUpdateHour
	}
	if minute < 0 || minute > 59 {
		minute = defaultSuricataUpdateMinute
	}

	// Stop any running goroutine before reconfiguring.
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}

	// Preserve the persisted LastRun across reconfigure/reconnect so the fixed
	// nightly schedule is not reset — that is the whole point of the wall-clock
	// model replacing the old reconnect-resetting interval ticker.
	m.state = suricataAutoUpdateState{
		Enabled:   enabled,
		Frequency: frequency,
		Hour:      hour,
		Minute:    minute,
		LastRun:   m.state.LastRun,
	}
	persistSuricataAutoUpdateState(m.state)

	if !enabled {
		logger.Info("Suricata auto-update disabled")
		return
	}

	interval, err := parseSuricataUpdateFrequency(frequency)
	if err != nil {
		logger.Warning("Invalid Suricata auto-update frequency %q: %v; falling back to %s",
			frequency, err, defaultSuricataUpdateFrequency)
		interval = 24 * time.Hour
	}

	if m.agent == nil {
		logger.Warning("Suricata auto-update enabled but no agent bound yet; timer not started")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	go m.run(ctx, m.agent, interval, frequency, hour, minute, runNow)
	if interval < 24*time.Hour {
		logger.Info("Suricata auto-update enabled (every %s, interval %s)", frequency, interval)
	} else {
		logger.Info("Suricata auto-update enabled (every %s at %02d:%02d)", frequency, hour, minute)
	}
}

// run drives the schedule with a 1-minute wall-clock tick (like the backup
// scheduler) instead of an interval ticker, so reconnects no longer reset the
// timer and daily-and-coarser updates land at a fixed nightly hour:minute.
func (m *suricataAutoUpdateManager) run(ctx context.Context, agent *WebSocketAgent, interval time.Duration, freq string, hour, minute int, runNow bool) {
	if runNow {
		m.runOnce(agent, freq)
	}

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			m.mu.Lock()
			lastRun := m.state.LastRun
			m.mu.Unlock()
			if suricataUpdateDue(now, lastRun, interval, hour, minute) {
				m.runOnce(agent, freq)
			}
		}
	}
}

// suricataUpdateDue reports whether an update is due now. Sub-daily intervals
// (<24h) run as a pure interval since the last run — a fixed wall-clock time has
// no meaning there. Daily-and-coarser intervals fire at the configured
// hour:minute once roughly a full period has elapsed (a 12h slack absorbs the
// minute-granular check), giving a stable nightly run like the backup.
func suricataUpdateDue(now, lastRun time.Time, interval time.Duration, hour, minute int) bool {
	if interval < 24*time.Hour {
		return now.Sub(lastRun) >= interval
	}
	if now.Hour() != hour || now.Minute() != minute {
		return false
	}
	return now.Sub(lastRun) >= interval-12*time.Hour
}

func (m *suricataAutoUpdateManager) runOnce(agent *WebSocketAgent, freq string) {
	logger.Info("Suricata auto-update (every %s): running ruleset update", freq)
	result := agent.suricataUpdateRules(map[string]interface{}{"source": "auto-update"})
	if result != nil && !result.Success {
		logger.Warning("Suricata auto-update run failed: %s", result.Error)
		return
	}
	// Record the successful run so the next due-check measures from here; this
	// LastRun is what survives reconnects/restarts via the persisted state file.
	m.mu.Lock()
	m.state.LastRun = time.Now()
	persistSuricataAutoUpdateState(m.state)
	m.mu.Unlock()
	logger.Info("Suricata auto-update run completed")
}

// extractSuricataAutoUpdate pulls the auto-update fields out of a pushed config
// map. present is true if either field was in the map; the other falls back to
// the currently persisted value so a partial push never clobbers it.
func extractSuricataAutoUpdate(config map[string]interface{}) (enabled bool, frequency string, hour, minute int, present bool) {
	cur := loadSuricataAutoUpdateState()
	enabled = cur.Enabled
	frequency = cur.Frequency
	if frequency == "" {
		frequency = defaultSuricataUpdateFrequency
	}
	hour = cur.Hour
	minute = cur.Minute

	if v, ok := config["auto_update_enabled"]; ok {
		if b, ok := v.(bool); ok {
			enabled = b
			present = true
		}
	}
	if v, ok := config["auto_update_frequency"]; ok {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			frequency = strings.TrimSpace(s)
			present = true
		}
	}
	if n, ok := configInt(config["auto_update_hour"]); ok {
		hour = n
		present = true
	}
	if n, ok := configInt(config["auto_update_minute"]); ok {
		minute = n
		present = true
	}
	return enabled, frequency, hour, minute, present
}

// configInt coerces a pushed JSON value (numbers arrive as float64) to an int.
func configInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return int(i), true
		}
	}
	return 0, false
}

// suricataConfigHasEngineFields reports whether the pushed map contains any
// field that affects the Suricata YAML. Used to skip updateSuricataConfig (and
// its restart) when only the auto-update toggle/frequency changed.
func suricataConfigHasEngineFields(config map[string]interface{}) bool {
	for k := range config {
		if k == "auto_update_enabled" || k == "auto_update_frequency" ||
			k == "auto_update_hour" || k == "auto_update_minute" || suricataGatewaySideKey(k) {
			continue
		}
		return true
	}
	return false
}

// suricataGatewaySideKey reports settings the gateway's auto-ban service
// enforces; Suricata does not read them. Each auto-ban save used to count them
// as engine settings, write them into suricata.yaml and reload (or restart)
// Suricata for nothing.
func suricataGatewaySideKey(k string) bool {
	switch k {
	case "auto_ban_enabled", "threshold_count", "threshold_window", "respect_crowdsec_whitelist":
		return true
	}
	return strings.HasPrefix(k, "auto_ban_") || strings.HasPrefix(k, "ban_duration_") ||
		strings.HasPrefix(k, "excluded_")
}

func loadSuricataAutoUpdateState() suricataAutoUpdateState {
	// Pre-seed Hour/Minute with the 03:00 defaults BEFORE unmarshal: a state file
	// written before the fixed-time feature has no hour/minute keys, so they keep
	// the default; an explicit 00:00 saved later is preserved (the key is present).
	st := suricataAutoUpdateState{
		Enabled:   false,
		Frequency: defaultSuricataUpdateFrequency,
		Hour:      defaultSuricataUpdateHour,
		Minute:    defaultSuricataUpdateMinute,
	}
	data, err := readFileWithSudo(suricataAutoUpdateStatePath)
	if err != nil {
		return st
	}
	if err := json.Unmarshal(data, &st); err != nil {
		logger.Warning("Failed to parse %s: %v; using defaults", suricataAutoUpdateStatePath, err)
		return suricataAutoUpdateState{
			Enabled:   false,
			Frequency: defaultSuricataUpdateFrequency,
			Hour:      defaultSuricataUpdateHour,
			Minute:    defaultSuricataUpdateMinute,
		}
	}
	if strings.TrimSpace(st.Frequency) == "" {
		st.Frequency = defaultSuricataUpdateFrequency
	}
	return st
}

func persistSuricataAutoUpdateState(st suricataAutoUpdateState) {
	data, err := json.Marshal(st)
	if err != nil {
		logger.Warning("Failed to marshal Suricata auto-update state: %v", err)
		return
	}
	if err := writeFileWithSudo(suricataAutoUpdateStatePath, data, 0644); err != nil {
		logger.Warning("Failed to persist Suricata auto-update state to %s: %v", suricataAutoUpdateStatePath, err)
	}
}
