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
const suricataAutoUpdateStatePath = "/etc/privycs/suricata_autoupdate.json"

// minSuricataUpdateInterval is the floor for the configured frequency. ET Open
// publishes roughly daily; anything below a minute is almost certainly a typo
// and would thrash suricata-update.
const minSuricataUpdateInterval = time.Minute

// defaultSuricataUpdateFrequency matches the DB column default.
const defaultSuricataUpdateFrequency = "1d"

// suricataAutoUpdateState is the persisted on-disk state.
type suricataAutoUpdateState struct {
	Enabled   bool   `json:"enabled"`
	Frequency string `json:"frequency"`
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
	m.mu.Lock()
	m.agent = agent
	m.mu.Unlock()

	st := loadSuricataAutoUpdateState()
	if st.Enabled {
		logger.Info("Restoring Suricata auto-update from disk (every %s)", st.Frequency)
	}
	m.configure(st.Enabled, st.Frequency, false)
}

// configure (re)starts or stops the periodic update goroutine and persists the
// new state. runNow triggers one immediate update (used for a user-initiated
// enable, NOT for the startup restore — avoids hammering on reconnect loops).
func (m *suricataAutoUpdateManager) configure(enabled bool, frequency string, runNow bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if strings.TrimSpace(frequency) == "" {
		frequency = defaultSuricataUpdateFrequency
	}

	// Stop any running goroutine before reconfiguring.
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}

	m.state = suricataAutoUpdateState{Enabled: enabled, Frequency: frequency}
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
	go m.run(ctx, m.agent, interval, frequency, runNow)
	logger.Info("Suricata auto-update enabled (every %s, interval %s)", frequency, interval)
}

func (m *suricataAutoUpdateManager) run(ctx context.Context, agent *WebSocketAgent, interval time.Duration, freq string, runNow bool) {
	if runNow {
		m.runOnce(agent, freq)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.runOnce(agent, freq)
		}
	}
}

func (m *suricataAutoUpdateManager) runOnce(agent *WebSocketAgent, freq string) {
	logger.Info("Suricata auto-update (every %s): running ruleset update", freq)
	result := agent.suricataUpdateRules(map[string]interface{}{"source": "auto-update"})
	if result != nil && !result.Success {
		logger.Warning("Suricata auto-update run failed: %s", result.Error)
		return
	}
	logger.Info("Suricata auto-update run completed")
}

// extractSuricataAutoUpdate pulls the auto-update fields out of a pushed config
// map. present is true if either field was in the map; the other falls back to
// the currently persisted value so a partial push never clobbers it.
func extractSuricataAutoUpdate(config map[string]interface{}) (enabled bool, frequency string, present bool) {
	cur := loadSuricataAutoUpdateState()
	enabled = cur.Enabled
	frequency = cur.Frequency
	if frequency == "" {
		frequency = defaultSuricataUpdateFrequency
	}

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
	return enabled, frequency, present
}

// suricataConfigHasEngineFields reports whether the pushed map contains any
// field that affects the Suricata YAML. Used to skip updateSuricataConfig (and
// its restart) when only the auto-update toggle/frequency changed.
func suricataConfigHasEngineFields(config map[string]interface{}) bool {
	for k := range config {
		if k != "auto_update_enabled" && k != "auto_update_frequency" {
			return true
		}
	}
	return false
}

func loadSuricataAutoUpdateState() suricataAutoUpdateState {
	st := suricataAutoUpdateState{Enabled: false, Frequency: defaultSuricataUpdateFrequency}
	data, err := readFileWithSudo(suricataAutoUpdateStatePath)
	if err != nil {
		return st
	}
	if err := json.Unmarshal(data, &st); err != nil {
		logger.Warning("Failed to parse %s: %v; using defaults", suricataAutoUpdateStatePath, err)
		return suricataAutoUpdateState{Enabled: false, Frequency: defaultSuricataUpdateFrequency}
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
