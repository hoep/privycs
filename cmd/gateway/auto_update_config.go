package main

// Configuration storage for the agent auto-update worker.
//
// Stored as a single JSON blob in the `system_config` key/value table under
// the key "auto_update.config". Same pattern as gateway_log_rotation_api.go
// (loadGatewayLogRotationConfig).
//
// Defaults: every safety knob biased toward "do less, fail loudly":
//   - Enabled: false (operator must opt in explicitly)
//   - Canary first: empty (means push to all in parallel; setting a specific
//     agent ID limits blast radius for fleets >5 agents)
//   - StaggerSeconds: 30 (one push per agent per 30 s -- bandwidth + downstream
//     resilience)
//   - StopOnFailure: true (one failed install halts the rollout)
//
// NOT configurable (code invariants for safety):
//   - Skip-on-pubkey-drift: agents whose pinned pubkey != gateway active
//     pubkey are ALWAYS skipped (signature verify would fail anyway, and the
//     v0.9.0.4 hardening surfaces them as DRIFT warnings at auth time).
//   - Skip-same-version: agents already at the target version are skipped.
//   - Skip-in-flight: agents with an active update command are skipped.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

const autoUpdateConfigKey = "auto_update.config"

// AutoUpdateConfig represents the agent auto-update worker settings.
type AutoUpdateConfig struct {
	// Enabled: when true, the gateway pushes the local agent binary version
	// to every connected agent on (a) gateway start and (b) agent reconnect
	// whenever the connected agent reports an older version. Default false.
	Enabled bool `json:"enabled"`

	// CanaryAgentID: optional. If non-empty, this agent is pushed FIRST and
	// the rollout waits for state=installed (or CanaryTimeoutSeconds, see
	// below) before proceeding to the rest. Empty = no canary, push all in
	// parallel (subject to StaggerSeconds).
	CanaryAgentID string `json:"canary_agent_id,omitempty"`

	// CanaryTimeoutSeconds: how long to wait for the canary to report
	// state=installed before declaring it failed and halting the rollout
	// (assuming StopOnFailure is true). Default 90 s.
	CanaryTimeoutSeconds int `json:"canary_timeout_seconds"`

	// StaggerSeconds: delay between successive push commands. Caps the
	// outbound bandwidth burst (each agent downloads ~19 MB). Default 30 s.
	StaggerSeconds int `json:"stagger_seconds"`

	// StopOnFailure: when an agent reports state=failed during a rollout,
	// halt the rest of the rollout. Default true.
	StopOnFailure bool `json:"stop_on_failure"`

	// IntervalSeconds: how often the worker re-interviews the connected
	// agent fleet and pushes updates to any that are behind. v0.9.0.14:
	// added because v0.9.0.7..0.13 only triggered on gateway-start +
	// toggle-OFF->ON + manual, which missed remote agents that connect
	// after the start snapshot. Default 300 (5 min). Range enforced by
	// sanitize: 60 <= value <= 3600 (1 min .. 1 h).
	IntervalSeconds int `json:"interval_seconds"`

	// LastRolloutAt / Succeeded / Failed / Skipped: read-only telemetry from
	// the most recent completed rollout, written by the worker. The
	// frontend uses these to render the "Last rollout: ..." line.
	LastRolloutAt        *time.Time `json:"last_rollout_at,omitempty"`
	LastRolloutVersion   string     `json:"last_rollout_version,omitempty"`
	LastRolloutSucceeded int        `json:"last_rollout_succeeded"`
	LastRolloutFailed    int        `json:"last_rollout_failed"`
	LastRolloutSkipped   int        `json:"last_rollout_skipped"`
	LastSkippedAgentIDs  []string   `json:"last_skipped_agent_ids,omitempty"`
}

// DefaultAutoUpdateConfig returns the safety-biased defaults.
func DefaultAutoUpdateConfig() *AutoUpdateConfig {
	return &AutoUpdateConfig{
		Enabled:              false,
		CanaryAgentID:        "",
		CanaryTimeoutSeconds: 90,
		StaggerSeconds:       30,
		StopOnFailure:        true,
		IntervalSeconds:      300,
	}
}

// loadAutoUpdateConfig reads the current config from system_config. Returns
// defaults if no row exists or the value is empty.
func loadAutoUpdateConfig(ctx context.Context, db *sql.DB) (*AutoUpdateConfig, error) {
	if db == nil {
		return DefaultAutoUpdateConfig(), nil
	}
	var configJSON sql.NullString
	err := db.QueryRowContext(ctx,
		`SELECT value FROM system_config WHERE key = $1`, autoUpdateConfigKey,
	).Scan(&configJSON)

	if err == sql.ErrNoRows || !configJSON.Valid || configJSON.String == "" {
		return DefaultAutoUpdateConfig(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	var config AutoUpdateConfig
	if err := json.Unmarshal([]byte(configJSON.String), &config); err != nil {
		return nil, fmt.Errorf("unmarshal failed: %w", err)
	}

	// Sanitize: enforce safe minimums so a malformed/zero stored value
	// can't cause a thundering-herd push at 0 s stagger.
	if config.CanaryTimeoutSeconds <= 0 {
		config.CanaryTimeoutSeconds = 90
	}
	if config.StaggerSeconds < 0 {
		config.StaggerSeconds = 30
	}
	// IntervalSeconds clamp: zero/negative -> default 300; out-of-range
	// values (too fast = log spam + push thrash, too slow = late-connect
	// catchup window too wide) are pulled into [60, 3600].
	if config.IntervalSeconds <= 0 {
		config.IntervalSeconds = 300
	}
	if config.IntervalSeconds < 60 {
		config.IntervalSeconds = 60
	}
	if config.IntervalSeconds > 3600 {
		config.IntervalSeconds = 3600
	}
	return &config, nil
}

// saveAutoUpdateConfig persists the config back to system_config. Only the
// 4 user-tweakable knobs are PUT-able through the API; rollout telemetry
// fields are written exclusively by the worker.
func saveAutoUpdateConfig(ctx context.Context, db *sql.DB, config *AutoUpdateConfig) error {
	if db == nil {
		return fmt.Errorf("db is nil")
	}
	configJSON, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("marshal failed: %w", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO system_config (key, value, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (key) DO UPDATE SET value = $2, updated_at = NOW()
	`, autoUpdateConfigKey, string(configJSON))
	return err
}
