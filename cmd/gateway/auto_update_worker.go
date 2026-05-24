package main

// Agent auto-update worker.
//
// When AutoUpdateConfig.Enabled is true, this worker pushes the local agent
// binary version to every connected agent that is on an older version. It
// runs:
//
//   * once at gateway start (catch-up for already-connected agents)
//   * once per agent on auth/reconnect (catch the late-joiner)
//
// It does NOT run on a periodic ticker -- nothing changes between agent
// connects, so periodic re-checks would only add log noise.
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

// MaybeEnqueueOnAuth is called from handleAgentAuth after the agent
// completes authentication. If auto-update is enabled and this single
// agent is on an older version, push it (subject to the safety skip rules).
// This is the "late joiner" path -- the agent arrived after the start-time
// rollout already ran.
func (w *AutoUpdateWorker) MaybeEnqueueOnAuth(agent *AgentConnection) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cfg, err := loadAutoUpdateConfig(ctx, w.gateway.dbManager.GetDB())
		if err != nil || cfg == nil || !cfg.Enabled {
			return
		}
		// Reuse the per-agent push helper. Skip reasons are logged inside.
		_ = w.pushOneIfEligible(agent, "agent reconnect")
	}()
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

	// Persist telemetry on the config row.
	now := time.Now()
	cfg.LastRolloutAt = &now
	cfg.LastRolloutVersion = localVersion
	cfg.LastRolloutSucceeded = succeeded
	cfg.LastRolloutFailed = failed
	cfg.LastRolloutSkipped = len(skipped)
	cfg.LastSkippedAgentIDs = skipped
	if err := saveAutoUpdateConfig(context.Background(), db, cfg); err != nil {
		logger.Warning("[AutoUpdate] failed to persist rollout telemetry: %v", err)
	}

	logger.Info("[AutoUpdate] rollout complete: succeeded=%d failed=%d skipped=%d (skip-ids=%v)",
		succeeded, failed, len(skipped), skipped)
}

// pushOneIfEligible handles the late-joiner path: classify the agent, push
// if eligible, log if skipped. Returns true on a successful push, false
// otherwise (including all skip reasons -- the caller only uses this to
// know "did something useful happen").
func (w *AutoUpdateWorker) pushOneIfEligible(agent *AgentConnection, trigger string) bool {
	localVersion, localBuild := w.gateway.getLocalAgentVersion()
	gatewayPubKey := agentSigningSvc.PubKeyHex()
	if reason := classifyEligibility(agent, localVersion, localBuild, gatewayPubKey); reason != "" {
		logger.Debug("[AutoUpdate] %s skip %s: %s", trigger, agent.ID, reason)
		return false
	}
	logger.Info("[AutoUpdate] %s push: %s (target=%s/%s)", trigger, agent.ID, localVersion, localBuild)
	return w.pushAndWait(agent, 60*time.Second)
}

// pushAndWait fires an agent_binary_update for the agent and waits up to
// `timeout` for the agent to report state=complete or state=failed. Returns
// true on complete, false on failed/timeout.
func (w *AutoUpdateWorker) pushAndWait(agent *AgentConnection, timeout time.Duration) bool {
	checksum, fileSize, err := w.gateway.getAgentBinaryChecksum()
	if err != nil {
		logger.Error("[AutoUpdate] cannot prepare binary for %s: %v", agent.ID, err)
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
			"signature":       w.gateway.getAgentBinarySignature(checksum),
			"download_url":    "/downloads/privycs-agent-amd64",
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
	// Update already in flight?
	binaryUpdateStatesMu.RLock()
	st, hasState := binaryUpdateStates[agent.ID]
	binaryUpdateStatesMu.RUnlock()
	if hasState && st.State != "complete" && st.State != "failed" {
		return "update in flight (state=" + st.State + ")"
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
