package main

// Agent auto-update worker.
//
// When AutoUpdateConfig.Enabled is true, this worker pushes the local agent
// binary version to every connected agent that is on an older version. It
// runs PROACTIVELY:
//
//   * once at gateway start (catch-up for already-connected agents)
//   * immediately when the operator flips Enabled OFF->ON via the API
//     (sweeps the currently-connected fleet -- "gateway interviews the
//     agents", as opposed to waiting for reconnect)
//   * on demand via POST /api/v1/admin/auto-update/trigger
//
// It does NOT run on agent reconnect (was an earlier design idea but
// rejected -- a flaky link causes reconnect storms that would re-push
// repeatedly, and an agent intentionally pinned to an older version
// shouldn't get force-updated just by re-authenticating). The proactive
// "interview on enable" path covers the same need without those failure
// modes.
//
// It does NOT run on a periodic ticker either -- nothing changes between
// agent connects, so periodic re-checks would only add log noise.
//
// Safety invariants (NOT toggle-able):
//
//   1. SKIP-ON-PUBKEY-DRIFT. If the agent's pinned pubkey (from auth) is
//      empty (legacy build) OR differs from the gateway's currently-active
//      signing pubkey, the agent is skipped and added to LastSkippedAgentIDs.
//      Pushing anyway would just fail signature verify -- exactly what
//      v0.9.0.4 was hardened against.
//
//   2. SKIP-SAME-VERSION. Agents already at the local version are skipped.
//
//   3. SKIP-IN-FLIGHT. Agents with an active binaryUpdateStates entry are
//      skipped to avoid duplicate concurrent pushes.
//
// Rollout strategy:
//
//   * If CanaryAgentID is set AND that agent is in the push queue, push it
//     first and wait up to CanaryTimeoutSeconds for state=installed (or
//     state=complete). On canary failure/timeout AND StopOnFailure=true,
//     abort the rollout (skip remaining).
//
//   * Push remaining agents in lexical order with StaggerSeconds between
//     successive pushes (bandwidth cap; one ~19 MB download per slot).
//
//   * On any agent push reporting state=failed during the rollout AND
//     StopOnFailure=true, halt remaining pushes (in-flight stay).
//
// Telemetry is written back to system_config under the same auto_update.config
// key (LastRolloutAt / LastRolloutSucceeded / LastRolloutFailed /
// LastRolloutSkipped / LastSkippedAgentIDs).

import (
	"context"
	"database/sql"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/hoep/privycs/pkg/logger"
)

// AutoUpdateWorker coordinates fleet-wide agent binary pushes.
type AutoUpdateWorker struct {
	gateway       *Gateway
	mu            sync.Mutex // serializes rollout runs (only one rollout at a time)
	rolloutActive bool
}

// NewAutoUpdateWorker constructs a worker bound to the gateway.
func NewAutoUpdateWorker(g *Gateway) *AutoUpdateWorker {
	return &AutoUpdateWorker{gateway: g}
}

// MaybeEnqueueOnStart is called from gateway startup. If auto-update is
// enabled, it runs a rollout in a fresh goroutine across all currently
// connected agents that are on an older version.
func (w *AutoUpdateWorker) MaybeEnqueueOnStart() {
	go func() {
		// Small delay so auth/registration of all agents has a chance to
		// settle before we snapshot the connected-agents map.
		time.Sleep(5 * time.Second)
		w.runRolloutIfEnabled("gateway start")
	}()
}

// RunPeriodicInterviewLoop is called once at gateway startup and runs for
// the gateway's lifetime. Every IntervalSeconds it re-interviews the
// currently-connected fleet and pushes to any agent on an older version --
// catches late-connecting remote agents that miss the gateway-start
// snapshot, recovers from transient push failures, and matches the
// operator's mental model ("toggle on -> within N min everything updates").
//
// The interval is re-read from the DB at the top of every iteration so
// changing it in the UI takes effect on the NEXT tick (no restart needed).
// Default 5 min, clamped to [60, 3600] s in loadAutoUpdateConfig.
//
// Stop condition: caller's done channel closes (gateway shutdown).
// Idempotency: runRolloutIfEnabled re-reads Enabled from DB and is a
// no-op if disabled, so toggling Enabled OFF stops further work without
// stopping the goroutine.
//
// Silent-on-empty: runRolloutIfEnabled itself logs only when there are
// candidates (existing behaviour). The ticker itself does not log per-tick
// to avoid noise on quiet fleets -- per operator design.
func (w *AutoUpdateWorker) RunPeriodicInterviewLoop(done <-chan struct{}) {
	// Initial sleep equal to one interval -- gives MaybeEnqueueOnStart the
	// first window, then the periodic loop takes over.
	for {
		interval := w.currentIntervalSeconds()
		select {
		case <-time.After(time.Duration(interval) * time.Second):
			w.runRolloutIfEnabled("periodic interview")
		case <-done:
			logger.Info("[AutoUpdate] periodic interview loop stopped")
			return
		}
	}
}

// currentIntervalSeconds reads the interval from DB. Falls back to the
// default if anything goes wrong so the ticker can't get wedged on a bad
// config read.
func (w *AutoUpdateWorker) currentIntervalSeconds() int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cfg, err := loadAutoUpdateConfig(ctx, w.gateway.dbManager.GetDB())
	if err != nil || cfg == nil || cfg.IntervalSeconds <= 0 {
		return 300
	}
	return cfg.IntervalSeconds
}

// runManualRollout fires a rollout regardless of the persisted Enabled
// toggle. Used by the POST /api/v1/admin/auto-update/trigger endpoint to
// let an operator do a one-shot push without flipping the toggle on.
// All safety skip rules still apply (drift, same-version, in-flight).
func (w *AutoUpdateWorker) runManualRollout(trigger string) {
	w.runRollout(trigger, true /*forceEnabled*/)
}

// runRolloutIfEnabled is the main rollout entry, gated by the persisted
// AutoUpdateConfig.Enabled toggle. Called from MaybeEnqueueOnStart.
func (w *AutoUpdateWorker) runRolloutIfEnabled(trigger string) {
	w.runRollout(trigger, false)
}

// runRollout is the shared body. forceEnabled=true bypasses the config-
// driven Enabled check (used by the manual trigger path).
func (w *AutoUpdateWorker) runRollout(trigger string, forceEnabled bool) {
	w.mu.Lock()
	if w.rolloutActive {
		w.mu.Unlock()
		logger.Debug("[AutoUpdate] rollout already in progress, skipping %s trigger", trigger)
		return
	}
	w.rolloutActive = true
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		w.rolloutActive = false
		w.mu.Unlock()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	db := w.gateway.dbManager.GetDB()

	cfg, err := loadAutoUpdateConfig(ctx, db)
	if err != nil {
		logger.Error("[AutoUpdate] config load failed: %v -- skipping rollout", err)
		return
	}
	if cfg == nil || (!cfg.Enabled && !forceEnabled) {
		return
	}

	localVersion, localBuild := w.gateway.getLocalAgentVersion()
	gatewayPubKey := agentSigningSvc.PubKeyHex()

	// Snapshot connected agents.
	w.gateway.agentsMutex.RLock()
	candidates := make([]*AgentConnection, 0, len(w.gateway.agents))
	for _, a := range w.gateway.agents {
		candidates = append(candidates, a)
	}
	w.gateway.agentsMutex.RUnlock()

	// Sort by ID for deterministic order (helps canary-first identification
	// and makes log output predictable).
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].ID < candidates[j].ID
	})

	logger.Info("[AutoUpdate] rollout starting (trigger=%s, target=%s/%s, candidates=%d, stagger=%ds, canary=%q, stop_on_failure=%v)",
		trigger, localVersion, localBuild, len(candidates), cfg.StaggerSeconds, cfg.CanaryAgentID, cfg.StopOnFailure)

	// Classify each candidate: SKIP reasons vs eligible.
	var canary *AgentConnection
	eligible := make([]*AgentConnection, 0, len(candidates))
	skipped := make([]string, 0)

	for _, a := range candidates {
		if reason := classifyEligibility(a, localVersion, localBuild, gatewayPubKey); reason != "" {
			logger.Debug("[AutoUpdate] skip %s: %s", a.ID, reason)
			if reason != "already at target version" {
				// Only record drift/in-flight as "skipped" telemetry --
				// already-up-to-date is the expected no-op state.
				skipped = append(skipped, a.ID)
			}
			continue
		}
		if cfg.CanaryAgentID != "" && a.ID == cfg.CanaryAgentID {
			canary = a
			continue
		}
		eligible = append(eligible, a)
	}

	// Canary push first if configured + present in the queue.
	rolloutAborted := false
	succeeded := 0
	failed := 0
	if canary != nil {
		logger.Info("[AutoUpdate] canary push: %s", canary.ID)
		ok := w.pushAndWait(canary, time.Duration(cfg.CanaryTimeoutSeconds)*time.Second)
		if ok {
			succeeded++
		} else {
			failed++
			if cfg.StopOnFailure {
				logger.Warning("[AutoUpdate] canary %s FAILED and stop_on_failure=true -- aborting rollout of %d remaining agents",
					canary.ID, len(eligible))
				skipped = append(skipped, collectIDs(eligible)...)
				rolloutAborted = true
			}
		}
	}

	if !rolloutAborted {
		// Stagger the rest.
		for i, a := range eligible {
			if i > 0 && cfg.StaggerSeconds > 0 {
				time.Sleep(time.Duration(cfg.StaggerSeconds) * time.Second)
			}
			ok := w.pushAndWait(a, 60*time.Second) // shorter wait per-agent post-canary
			if ok {
				succeeded++
			} else {
				failed++
				if cfg.StopOnFailure {
					logger.Warning("[AutoUpdate] %s FAILED and stop_on_failure=true -- aborting rollout of %d remaining agents",
						a.ID, len(eligible)-i-1)
					skipped = append(skipped, collectIDs(eligible[i+1:])...)
					break
				}
			}
		}
	}

	if err := recordRollout(context.Background(), db, localVersion, succeeded, failed, skipped, forceEnabled); err != nil {
		logger.Warning("[AutoUpdate] failed to persist rollout telemetry: %v", err)
	}

	logger.Info("[AutoUpdate] rollout complete: succeeded=%d failed=%d skipped=%d (skip-ids=%v)",
		succeeded, failed, len(skipped), skipped)
}

// recordRollout stores the outcome of a rollout. It reads the settings again
// and changes only the outcome: a rollout takes minutes, and writing back the
// settings it started with would undo what was changed meanwhile, such as
// switching auto-update off. A periodic run that had nothing to push keeps the
// outcome of the last real one.
func recordRollout(ctx context.Context, db *sql.DB, version string, succeeded, failed int, skipped []string, always bool) error {
	cfg, err := loadAutoUpdateConfig(ctx, db)
	if err != nil {
		return err
	}
	if succeeded+failed == 0 && !always {
		if slices.Equal(cfg.LastSkippedAgentIDs, skipped) {
			return nil
		}
	} else {
		now := time.Now()
		cfg.LastRolloutAt = &now
		cfg.LastRolloutVersion = version
		cfg.LastRolloutSucceeded = succeeded
		cfg.LastRolloutFailed = failed
	}
	cfg.LastRolloutSkipped = len(skipped)
	cfg.LastSkippedAgentIDs = skipped
	return saveAutoUpdateConfig(ctx, db, cfg)
}

// pushAndWait fires an agent_binary_update for the agent and waits up to
// `timeout` for the agent to report state=complete or state=failed. Returns
// true on complete, false on failed/timeout.
func (w *AutoUpdateWorker) pushAndWait(agent *AgentConnection, timeout time.Duration) bool {
	arch := w.gateway.getAgentArch(agent.ID)
	if arch == "" {
		arch = normalizeGoArch(runtime.GOARCH)
	}
	checksum, fileSize, err := w.gateway.getAgentBinaryChecksum(arch)
	if err != nil {
		logger.Error("[AutoUpdate] cannot prepare binary for %s (arch %s): %v", agent.ID, arch, err)
		return false
	}
	localVersion, localBuild := w.gateway.getLocalAgentVersion()
	commandID := uuid.New().String()
	updateMsg := GatewayMessage{
		Type:      "agent_binary_update",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command_id":      commandID,
			"gateway_version": localVersion,
			"gateway_build":   localBuild,
			"checksum":        "sha256:" + checksum,
			"signature":       w.gateway.getAgentBinarySignature(checksum, arch),
			"download_url":    "/downloads/privycs-agent-" + arch,
			"file_size":       fileSize,
		},
	}

	// Record state BEFORE sending so handleAgentBinaryUpdateStatusMessage
	// finds the row.
	binaryUpdateStatesMu.Lock()
	binaryUpdateStates[agent.ID] = &agentBinaryUpdateState{
		AgentID:   agent.ID,
		CommandID: commandID,
		State:     "pending",
		StartedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	binaryUpdateStatesMu.Unlock()

	if err := agent.SendCommand(updateMsg); err != nil {
		logger.Error("[AutoUpdate] send command to %s failed: %v", agent.ID, err)
		return false
	}

	// Poll for terminal state.
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		binaryUpdateStatesMu.RLock()
		st, ok := binaryUpdateStates[agent.ID]
		binaryUpdateStatesMu.RUnlock()
		if !ok {
			continue
		}
		switch st.State {
		case "complete":
			logger.Info("[AutoUpdate] %s installed successfully (command %s)", agent.ID, commandID)
			return true
		case "failed":
			logger.Warning("[AutoUpdate] %s FAILED to install (command %s): %s", agent.ID, commandID, st.Error)
			return false
		}
	}
	logger.Warning("[AutoUpdate] %s timed out waiting for terminal state (last=%s)", agent.ID, lastStateOf(agent.ID))
	return false
}

// classifyEligibility returns "" if the agent SHOULD be pushed, or a
// human-readable reason string if it should be skipped.
func classifyEligibility(agent *AgentConnection, localVersion, localBuild, gatewayPubKey string) string {
	// Already up to date?
	if agent.Version == localVersion && agent.BuildNumber == localBuild {
		return "already at target version"
	}
	// Update already in flight? Auto-expire a stale pending/in-progress state
	// after 5 minutes first — mirrors handleAllAgentsBinaryUpdateStatus. Without
	// this, an agent that dropped mid-update (so its status callback never
	// arrived) would leave a "pending" entry that blocks every future rollout
	// forever, until someone happens to call the status HTTP endpoint.
	binaryUpdateStatesMu.Lock()
	st, hasState := binaryUpdateStates[agent.ID]
	if hasState && st.State != "complete" && st.State != "failed" &&
		st.State != "awaiting_health" && st.State != "completed_no_health_check" &&
		st.State != "rollback" &&
		time.Since(st.UpdatedAt) > 5*time.Minute {
		st.State = "failed"
		st.Error = "timeout: no status update received"
		st.UpdatedAt = time.Now()
	}
	// "rollback" is TERMINAL: the agent tried the new binary, judged it unhealthy and
	// went back to the old one. The attempt is over. It used to count as blocking, and
	// it is excluded from the stale-state expiry above, so a single rollback froze that
	// agent out of every future rollout until someone restarted the gateway -- exactly
	// the "blocks every future rollout forever" failure the expiry was written to
	// prevent. A rollback must be a reason to try again, not a reason never to.
	blocking := hasState && st.State != "complete" && st.State != "failed" && st.State != "rollback"
	inFlightState := ""
	if blocking {
		inFlightState = st.State
	}
	binaryUpdateStatesMu.Unlock()
	if blocking {
		return "update in flight (state=" + inFlightState + ")"
	}
	// Pubkey drift?
	pinned := agent.PinnedAgentSigningPubKeyHex
	if pinned == "" {
		return "legacy agent build with no pinned pubkey (signature verify would fail)"
	}
	if gatewayPubKey != "" && !strings.EqualFold(pinned, gatewayPubKey) {
		return "pubkey drift (agent pinned " + pinned + ", gateway active " + gatewayPubKey + " -- signature verify would fail)"
	}
	return ""
}

func collectIDs(agents []*AgentConnection) []string {
	out := make([]string, len(agents))
	for i, a := range agents {
		out[i] = a.ID
	}
	return out
}

func lastStateOf(agentID string) string {
	binaryUpdateStatesMu.RLock()
	defer binaryUpdateStatesMu.RUnlock()
	if st, ok := binaryUpdateStates[agentID]; ok {
		return st.State
	}
	return "<no-state>"
}
