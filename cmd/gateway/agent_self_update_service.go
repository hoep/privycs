package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/version"
)

// agentBinaryChecksumCache caches the SHA256 checksum of the agent binary to
// avoid recomputing it on every version-check or download request. The cache
// is invalidated when the file's modification time changes.
type agentBinaryChecksumCache struct {
	checksum string
	fileSize int64
	modTime  time.Time
	mutex    sync.RWMutex
}

// agentBinaryUpdateState tracks an in-progress binary update for a single agent.
type agentBinaryUpdateState struct {
	AgentID          string                   `json:"agent_id"`
	CommandID        string                   `json:"command_id"`
	State            string                   `json:"state"` // downloading, verifying, replacing, restarting, awaiting_health, complete, complete_no_health_check, rollback, failed
	Progress         int                      `json:"progress"`
	Error            string                   `json:"error,omitempty"`
	StartedAt        time.Time                `json:"started_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
	HealthState      string                   `json:"health_state,omitempty"`       // healthy, degraded, or empty
	HealthChecks     []map[string]interface{} `json:"health_checks,omitempty"`      // Individual health check results
	HealthReceivedAt *time.Time               `json:"health_received_at,omitempty"` // When health report was received
}

var (
	checksumCache        agentBinaryChecksumCache
	binaryUpdateStates   = make(map[string]*agentBinaryUpdateState) // agentID -> state
	binaryUpdateStatesMu sync.RWMutex
)

// terminalBinaryUpdateStates are the states in which an update attempt is OVER. An
// entry in one of these is a record of the past, not of work in progress.
var terminalBinaryUpdateStates = map[string]bool{
	"complete":                  true,
	"completed_no_health_check": true,
	"failed":                    true,
	"rollback":                  true,
}

// clearTerminalBinaryUpdateState drops the agent's binary-update entry if the attempt it
// describes has finished, and returns the state it removed (empty if it removed nothing).
//
// It is called when an agent (re)connects, because at that moment any finished attempt
// belongs to a process that no longer exists. Without it the entry lived until the next
// gateway restart: /sites kept reporting "rollback" for an agent that was back and
// healthy, and canUpdate() treated the same entry as an update in flight, so one rollback
// locked that agent out of every future rollout.
//
// In-flight states are deliberately left alone: an agent reconnects in the MIDDLE of its
// own update (it restarts into the new binary), and the awaiting_health handshake needs
// that state to survive the reconnect.
func clearTerminalBinaryUpdateState(agentID string) string {
	binaryUpdateStatesMu.Lock()
	defer binaryUpdateStatesMu.Unlock()

	st, ok := binaryUpdateStates[agentID]
	if !ok || !terminalBinaryUpdateStates[st.State] {
		return ""
	}
	cleared := st.State
	delete(binaryUpdateStates, agentID)
	return cleared
}

// getLocalAgentVersion returns the version and build number the fleet should be
// updated TO. That target is the most recently PUBLISHED agent binary, NOT whatever
// the co-located system agent happens to be running. The version file next to the
// published binaries says which one that is; installations without it use
// .version-agent / .build-number-agent, which the installer and `make agent` write.
//
// Reading the running system agent's build here froze the fleet: once the
// co-located agent is (correctly) recognised as the system agent, its own build
// became the target, so a build that was just published never rolled out -- the
// gateway kept "updating" everyone to the version already installed. The published
// files are the right source, and because only `make agent` writes them they do not
// move on a deploy-frontend.sh version bump (the false-update case the old
// system-agent preference was really guarding against). The system agent's running
// version stays as a fallback for when the files cannot be read.
func (g *Gateway) getLocalAgentVersion() (string, string) {
	if v, b := publishedAgentVersion(); v != "" {
		return v, b
	}
	fileVersion, fileBuild := "", ""
	if execPath, err := os.Executable(); err == nil {
		baseDir := filepath.Join(filepath.Dir(execPath), "..")
		// #nosec G304 -- gateway-internal file path, not unsanitized external input
		if data, err := os.ReadFile(filepath.Join(baseDir, ".version-agent")); err == nil {
			fileVersion = strings.TrimSpace(string(data))
		}
		// #nosec G304 -- gateway-internal file path, not unsanitized external input
		if data, err := os.ReadFile(filepath.Join(baseDir, ".build-number-agent")); err == nil {
			fileBuild = strings.TrimSpace(string(data))
		}
	}
	if fileVersion != "" && fileBuild != "" {
		return fileVersion, fileBuild
	}

	// Fallback: the running system agent (avoids treating a deploy-frontend version
	// bump as an update when the published files cannot be read).
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()
	for _, agent := range g.agents {
		if agent.IsSystemAgent && agent.Version != "" {
			return agent.Version, agent.BuildNumber
		}
	}
	return version.Version, version.BuildNumber
}

// agentDownloadsDir is where the cross-built agent binaries are published
// (privycs-agent-linux-<arch>); the gateway serves/signs the arch-matching one.
// PRIVYCS_DOWNLOADS_DIR relocates it for installs that serve downloads elsewhere.
var agentDownloadsDir = getEnvOrDefault("PRIVYCS_DOWNLOADS_DIR", "/var/www/privycs/downloads")

// publishedAgentVersion returns version and build number of the agent binaries in
// agentDownloadsDir, or "" when no valid version file is there.
func publishedAgentVersion() (string, string) {
	// #nosec G304 -- fixed file name in a configured directory, not user input
	data, err := os.ReadFile(filepath.Join(agentDownloadsDir, "privycs-agent.version"))
	if err != nil {
		return "", ""
	}
	fields := strings.Fields(string(data))
	if len(fields) != 2 {
		return "", ""
	}
	return fields[0], fields[1]
}

// normalizeGoArch maps common architecture spellings to Go's GOARCH vocabulary.
func normalizeGoArch(a string) string {
	switch strings.ToLower(strings.TrimSpace(a)) {
	case "amd64", "x86_64", "x64":
		return "amd64"
	case "arm64", "aarch64":
		return "arm64"
	default:
		return ""
	}
}

// agentBinaryPathForArch returns the path to the agent binary for the given GOARCH.
// It prefers the cross-built binary published to the downloads dir; if that is
// missing (or arch is unknown) it falls back to the gateway's co-located agent
// binary -- correct when that arch matches the gateway's own. Serve, checksum and
// signature all go through here so the three always describe the SAME file.
func (g *Gateway) agentBinaryPathForArch(arch string) string {
	if a := normalizeGoArch(arch); a != "" {
		p := filepath.Join(agentDownloadsDir, "privycs-agent-linux-"+a)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if execPath, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(execPath), "agent")
	}
	return ""
}

// getAgentArch returns the agent's most-recently reported GOARCH (amd64/arm64),
// or "" if unknown — then the caller falls back to the gateway's own arch.
func (g *Gateway) getAgentArch(agentID string) string {
	if agentID == "" || agentID == "unknown" {
		return ""
	}
	var arch sql.NullString
	_ = g.dbManager.GetDB().QueryRow(
		`SELECT system_architecture FROM system_metrics_1min
		 WHERE agent_id = $1 AND COALESCE(system_architecture,'') <> ''
		 ORDER BY time DESC LIMIT 1`, agentID).Scan(&arch)
	return normalizeGoArch(arch.String)
}

// getAgentBinaryChecksum returns the SHA256 checksum and file size of the agent
// binary for the given GOARCH ("" = the gateway's own). Results are cached and
// invalidated when the resolved file's modification time/size changes (so switching
// arch simply recomputes — correct, just not cached across arches).
func (g *Gateway) getAgentBinaryChecksum(arch string) (string, int64, error) {
	agentPath := g.agentBinaryPathForArch(arch)
	if agentPath == "" {
		return "", 0, fmt.Errorf("failed to resolve agent binary path")
	}

	info, err := os.Stat(agentPath)
	if err != nil {
		return "", 0, fmt.Errorf("agent binary not found at %s: %w", agentPath, err)
	}

	checksumCache.mutex.RLock()
	if checksumCache.checksum != "" && checksumCache.modTime.Equal(info.ModTime()) && checksumCache.fileSize == info.Size() {
		cs, sz := checksumCache.checksum, checksumCache.fileSize
		checksumCache.mutex.RUnlock()
		return cs, sz, nil
	}
	checksumCache.mutex.RUnlock()

	// Recompute checksum
	// #nosec G304 -- gateway-internal file path, not unsanitized external input
	f, err := os.Open(agentPath)
	if err != nil {
		return "", 0, fmt.Errorf("failed to open agent binary: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", 0, fmt.Errorf("failed to hash agent binary: %w", err)
	}
	cs := hex.EncodeToString(h.Sum(nil))

	checksumCache.mutex.Lock()
	checksumCache.checksum = cs
	checksumCache.fileSize = info.Size()
	checksumCache.modTime = info.ModTime()
	checksumCache.mutex.Unlock()

	return cs, info.Size(), nil
}

// getAgentBinarySignature returns the base64-encoded Ed25519 signature over
// the published agent binary, or "" if signing is unavailable. The signer
// caches by checksum so the binary is only ever signed once per build.
// Plan 0.4 transition-mode addition: agents verify-and-log; absence here
// is benign for older agents that ignore an unknown field.
func (g *Gateway) getAgentBinarySignature(checksumHex, arch string) string {
	agentPath := g.agentBinaryPathForArch(arch)
	if agentPath == "" {
		return ""
	}
	return agentSigningSvc.SignBinaryAt(checksumHex, agentPath)
}

// handleAgentVersionCheck handles GET /api/v1/agent/version-check.
// Agents call this endpoint to check if a newer binary is available.
// Authentication is via JWT query parameter (same per-agent HMAC key used for WebSocket auth).
func (g *Gateway) handleAgentVersionCheck(w http.ResponseWriter, r *http.Request) {
	// Version check is public -- version info is not sensitive and
	// connect clients may have expired JWTs that prevent updating.
	// Optional token for logging/tracking purposes only.
	token := r.URL.Query().Get("token")
	agentID := "unknown"
	if token != "" {
		if enrollSvc := NewEnrollmentService(g.dbManager.GetDB()); enrollSvc != nil {
			if id, err := enrollSvc.ValidateAgentJWT(r.Context(), token); err == nil {
				agentID = id
			}
		}
	}
	_ = agentID // Used for logging only

	agentVersion := r.URL.Query().Get("agent_version")
	agentBuild := r.URL.Query().Get("agent_build")

	// Reference is the LOCAL agent version (always up-to-date), not gateway compiled version
	localVersion, localBuild := g.getLocalAgentVersion()

	// Compare version AND build number to detect all updates.
	// Same version with different build = recompiled binary that needs updating.
	updateAvailable := agentVersion != localVersion || agentBuild != localBuild

	// Serve the binary matching the requesting agent's architecture: the agent may
	// send ?arch=, else we use its last-reported arch, else the gateway's own.
	arch := normalizeGoArch(r.URL.Query().Get("arch"))
	if arch == "" {
		arch = g.getAgentArch(agentID)
	}
	if arch == "" {
		arch = normalizeGoArch(runtime.GOARCH)
	}

	checksum, fileSize, err := g.getAgentBinaryChecksum(arch)
	if err != nil {
		logger.Warning("Failed to compute agent binary checksum for version-check (agent %s, arch %s): %v", agentID, arch, err)
		// Still return version info, just without checksum
		checksum = ""
		fileSize = 0
	}

	resp := map[string]interface{}{
		"update_available": updateAvailable,
		"gateway_version":  localVersion,
		"gateway_build":    localBuild,
		"agent_version":    agentVersion,
		"agent_build":      agentBuild,
		"checksum":         "sha256:" + checksum,
		"signature":        g.getAgentBinarySignature(checksum, arch),
		"download_url":     "/downloads/privycs-agent-" + arch,
		"file_size":        fileSize,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// handleTriggerAgentBinaryUpdate handles POST /api/v1/admin/agents/{agentId}/binary-update.
// Admin triggers a binary update for a single connected agent.
func (g *Gateway) handleTriggerAgentBinaryUpdate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]

	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		respondSiteOffline(w)
		return
	}

	// Check if update already in progress
	binaryUpdateStatesMu.RLock()
	existing, hasState := binaryUpdateStates[agentID]
	binaryUpdateStatesMu.RUnlock()
	if hasState && existing.State != "complete" && existing.State != "failed" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"error":         "update already in progress",
			"current_state": existing.State,
			"started_at":    existing.StartedAt,
		})
		return
	}

	// Reference is the local agent version (always up-to-date)
	localVersion, localBuild := g.getLocalAgentVersion()

	if agent.Version == localVersion && agent.BuildNumber == localBuild {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"message":         "agent already up to date",
			"agent_version":   agent.Version,
			"agent_build":     agent.BuildNumber,
			"gateway_version": localVersion,
			"gateway_build":   localBuild,
		})
		return
	}

	arch := g.getAgentArch(agentID)
	if arch == "" {
		arch = normalizeGoArch(runtime.GOARCH)
	}
	checksum, fileSize, err := g.getAgentBinaryChecksum(arch)
	if err != nil {
		logger.Error("Failed to compute agent binary checksum (arch %s): %v", arch, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to prepare update: agent binary not available", nil)
		return
	}

	commandID := uuid.New().String()

	// Send update command via WebSocket
	updateMsg := GatewayMessage{
		Type:      "agent_binary_update",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command_id":      commandID,
			"gateway_version": localVersion,
			"gateway_build":   localBuild,
			"checksum":        "sha256:" + checksum,
			"signature":       g.getAgentBinarySignature(checksum, arch),
			"download_url":    "/downloads/privycs-agent-" + arch,
			"file_size":       fileSize,
		},
	}

	if err := agent.SendCommand(updateMsg); err != nil {
		logger.Error("Failed to send binary update command to agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to send update command to agent", nil)
		return
	}

	// Track state
	binaryUpdateStatesMu.Lock()
	binaryUpdateStates[agentID] = &agentBinaryUpdateState{
		AgentID:   agentID,
		CommandID: commandID,
		State:     "pending",
		StartedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	binaryUpdateStatesMu.Unlock()

	logger.Info("Binary update triggered for agent %s (command %s), current=%s/%s target=%s/%s",
		agentID, commandID, agent.Version, agent.BuildNumber, localVersion, localBuild)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"command_id":      commandID,
		"agent_id":        agentID,
		"agent_version":   agent.Version,
		"gateway_version": localVersion,
		"state":           "pending",
	})
}

// handleTriggerBulkAgentBinaryUpdate handles POST /api/v1/admin/agents/binary-update.
// Triggers binary update for all connected agents that have an outdated version.
func (g *Gateway) handleTriggerBulkAgentBinaryUpdate(w http.ResponseWriter, r *http.Request) {
	// Checksum/signature/download_url are computed PER AGENT below, since a mixed-arch
	// fleet needs each agent to receive the binary matching its own architecture.
	localVersion, localBuild := g.getLocalAgentVersion()

	g.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0)
	for _, agent := range g.agents {
		if agent.Version != localVersion || agent.BuildNumber != localBuild {
			agents = append(agents, agent)
		}
	}
	g.agentsMutex.RUnlock()

	if len(agents) == 0 {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"message":        "all agents are up to date",
			"agents_total":   len(g.agents),
			"agents_updated": 0,
		})
		return
	}

	results := make([]map[string]interface{}, 0, len(agents))
	triggered := 0
	skipped := 0

	for _, agent := range agents {
		// Skip if update already in progress
		binaryUpdateStatesMu.RLock()
		existing, hasState := binaryUpdateStates[agent.ID]
		binaryUpdateStatesMu.RUnlock()
		if hasState && existing.State != "complete" && existing.State != "failed" {
			results = append(results, map[string]interface{}{
				"agent_id": agent.ID,
				"status":   "skipped",
				"reason":   "update already in progress",
			})
			skipped++
			continue
		}

		arch := g.getAgentArch(agent.ID)
		if arch == "" {
			arch = normalizeGoArch(runtime.GOARCH)
		}
		checksum, fileSize, cerr := g.getAgentBinaryChecksum(arch)
		if cerr != nil {
			results = append(results, map[string]interface{}{
				"agent_id": agent.ID,
				"status":   "skipped",
				"reason":   "agent binary not available for arch " + arch,
			})
			skipped++
			continue
		}

		commandID := uuid.New().String()
		updateMsg := GatewayMessage{
			Type:      "agent_binary_update",
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command_id":      commandID,
				"gateway_version": localVersion,
				"gateway_build":   localBuild,
				"checksum":        "sha256:" + checksum,
				"signature":       g.getAgentBinarySignature(checksum, arch),
				"download_url":    "/downloads/privycs-agent-" + arch,
				"file_size":       fileSize,
			},
		}

		if err := agent.SendCommand(updateMsg); err != nil {
			logger.Warning("Failed to send binary update to agent %s: %v", agent.ID, err)
			results = append(results, map[string]interface{}{
				"agent_id": agent.ID,
				"status":   "error",
				"error":    err.Error(),
			})
			continue
		}

		binaryUpdateStatesMu.Lock()
		binaryUpdateStates[agent.ID] = &agentBinaryUpdateState{
			AgentID:   agent.ID,
			CommandID: commandID,
			State:     "pending",
			StartedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		binaryUpdateStatesMu.Unlock()

		results = append(results, map[string]interface{}{
			"agent_id":   agent.ID,
			"command_id": commandID,
			"status":     "triggered",
		})
		triggered++
	}

	logger.Info("Bulk binary update triggered for %d agents (%d skipped)", triggered, skipped)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"agents_triggered": triggered,
		"agents_skipped":   skipped,
		"gateway_version":  localVersion,
		"gateway_build":    localBuild,
		"results":          results,
	})
}

// handleAllAgentsBinaryUpdateStatus handles GET /api/v1/admin/agents/binary-update/status.
// Returns the binary update status for all connected agents.
func (g *Gateway) handleAllAgentsBinaryUpdateStatus(w http.ResponseWriter, r *http.Request) {
	// Reference is the local agent version (always up-to-date)
	localVersion, localBuild := g.getLocalAgentVersion()

	g.agentsMutex.RLock()
	agentList := make([]map[string]interface{}, 0, len(g.agents))
	for _, agent := range g.agents {
		// Compare version AND build number to detect all updates
		updateAvailable := agent.Version != localVersion || agent.BuildNumber != localBuild

		entry := map[string]interface{}{
			"agent_id":         agent.ID,
			"hostname":         agent.Hostname,
			"agent_version":    agent.Version,
			"agent_build":      agent.BuildNumber,
			"update_available": updateAvailable,
		}

		binaryUpdateStatesMu.Lock()
		if state, ok := binaryUpdateStates[agent.ID]; ok {
			// Auto-expire stale pending/in-progress states after 5 minutes
			// (but not awaiting_health - that has its own timeout watcher)
			if state.State != "complete" && state.State != "failed" &&
				state.State != "awaiting_health" && state.State != "completed_no_health_check" &&
				state.State != "rollback" &&
				time.Since(state.UpdatedAt) > 5*time.Minute {
				state.State = "failed"
				state.Error = "timeout: no status update received"
				state.UpdatedAt = time.Now()
			}
			entry["update_state"] = state.State
			entry["update_progress"] = state.Progress
			entry["update_error"] = state.Error
			entry["update_started_at"] = state.StartedAt
			entry["update_updated_at"] = state.UpdatedAt
			if state.HealthState != "" {
				entry["health_state"] = state.HealthState
				entry["health_checks"] = state.HealthChecks
				entry["health_received_at"] = state.HealthReceivedAt
			}
		}
		binaryUpdateStatesMu.Unlock()

		agentList = append(agentList, entry)
	}
	g.agentsMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"gateway_version": localVersion,
		"gateway_build":   localBuild,
		"agents":          agentList,
	})
}

// handleAgentBinaryUpdateStatusMessage processes agent_binary_update_status messages
// from agents reporting their update progress.
func (g *Gateway) handleAgentBinaryUpdateStatusMessage(agent *AgentConnection, msg GatewayMessage) {
	state, _ := msg.Data["state"].(string)
	progress, _ := msg.Data["progress"].(float64)
	errMsg, _ := msg.Data["error"].(string)

	logger.Info("Agent %s binary update status: state=%s progress=%.0f%% error=%s",
		agent.ID, state, progress, errMsg)

	binaryUpdateStatesMu.Lock()
	if existing, ok := binaryUpdateStates[agent.ID]; ok {
		existing.State = state
		existing.Progress = int(progress)
		existing.Error = errMsg
		existing.UpdatedAt = time.Now()
	} else {
		binaryUpdateStates[agent.ID] = &agentBinaryUpdateState{
			AgentID:   agent.ID,
			State:     state,
			Progress:  int(progress),
			Error:     errMsg,
			StartedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
	}
	binaryUpdateStatesMu.Unlock()

	// Broadcast to frontend WebSocket listeners
	g.broadcastBinaryUpdateStatus(agent.ID, state, int(progress), errMsg)
}

// healthCheckTimeout is how long the gateway waits for a health check message
// from the agent after it reconnects with the new version, before marking
// the update as completed without health verification.
const healthCheckTimeout = 60 * time.Second

// checkAndCompleteBinaryUpdate checks if an agent was in "restarting" state from a
// binary update and has now reconnected with the expected version. Instead of marking
// complete immediately, it transitions to "awaiting_health" and waits for the agent
// to send its post-update health check. A timeout ensures the update is not stuck
// indefinitely if the health check never arrives.
// This should be called after agent authentication when the agent's Version is set.
func (g *Gateway) checkAndCompleteBinaryUpdate(agent *AgentConnection) {
	binaryUpdateStatesMu.Lock()
	state, ok := binaryUpdateStates[agent.ID]
	if !ok || state.State != "restarting" {
		binaryUpdateStatesMu.Unlock()
		return
	}

	localVersion, _ := g.getLocalAgentVersion()
	if agent.Version == localVersion {
		state.State = "awaiting_health"
		state.Progress = 95
		state.Error = ""
		state.UpdatedAt = time.Now()
		binaryUpdateStatesMu.Unlock()

		logger.Info("Agent %s reconnected with correct version %s - awaiting health check (timeout: %v)",
			agent.ID, agent.Version, healthCheckTimeout)
		g.broadcastBinaryUpdateStatus(agent.ID, "awaiting_health", 95, "")

		// Start timeout goroutine: if no health check arrives within the timeout,
		// mark as completed without health verification (warning state)
		go g.healthCheckTimeoutWatcher(agent.ID, time.Now())
	} else {
		// Agent reconnected but version doesn't match - mark as failed
		state.State = "failed"
		state.Error = fmt.Sprintf("agent reconnected with version %s, expected %s", agent.Version, localVersion)
		state.UpdatedAt = time.Now()
		binaryUpdateStatesMu.Unlock()

		logger.Warning("Agent %s reconnected after update but version mismatch: got %s, expected %s",
			agent.ID, agent.Version, localVersion)
		g.broadcastBinaryUpdateStatus(agent.ID, "failed", 0, state.Error)
	}
}

// healthCheckTimeoutWatcher waits for the health check timeout and, if the state
// is still "awaiting_health", transitions it to "complete" (since the agent already
// reconnected with the correct version and is sending metrics).
func (g *Gateway) healthCheckTimeoutWatcher(agentID string, awaitStarted time.Time) {
	time.Sleep(healthCheckTimeout)

	binaryUpdateStatesMu.Lock()
	state, ok := binaryUpdateStates[agentID]
	if !ok || state.State != "awaiting_health" {
		// State already changed (health check arrived, or something else happened)
		binaryUpdateStatesMu.Unlock()
		return
	}

	// The agent reconnected with the correct version - that's sufficient proof
	// the update succeeded. Mark as complete instead of a warning state.
	state.State = "complete"
	state.Progress = 100
	state.Error = ""
	state.UpdatedAt = time.Now()
	binaryUpdateStatesMu.Unlock()

	logger.Info("Agent %s binary update completed (version verified on reconnect, health check timeout is non-critical)",
		agentID)
	g.broadcastBinaryUpdateStatus(agentID, "complete", 100, "")
}

// CompleteUpdateOnMetrics checks if an agent in "awaiting_health" state is sending
// metrics, which proves it's healthy. Called from the metrics processing pipeline.
func (g *Gateway) CompleteUpdateOnMetrics(agentID string) {
	binaryUpdateStatesMu.Lock()
	state, ok := binaryUpdateStates[agentID]
	if !ok || state.State != "awaiting_health" {
		binaryUpdateStatesMu.Unlock()
		return
	}

	state.State = "complete"
	state.Progress = 100
	state.Error = ""
	state.UpdatedAt = time.Now()
	binaryUpdateStatesMu.Unlock()

	logger.Info("Agent %s binary update completed (health confirmed via metrics)",
		agentID)
	g.broadcastBinaryUpdateStatus(agentID, "complete", 100, "")
}

// handleAgentBinaryUpdateHealthMessage processes agent_binary_update_health messages
// from agents reporting their post-update health status.
func (g *Gateway) handleAgentBinaryUpdateHealthMessage(agent *AgentConnection, msg GatewayMessage) {
	healthState, _ := msg.Data["state"].(string)
	agentVersion, _ := msg.Data["version"].(string)
	agentBuild, _ := msg.Data["build"].(string)

	// Extract health check results
	var healthChecks []map[string]interface{}
	if checksRaw, ok := msg.Data["checks"]; ok {
		if checksSlice, ok := checksRaw.([]interface{}); ok {
			for _, c := range checksSlice {
				if checkMap, ok := c.(map[string]interface{}); ok {
					healthChecks = append(healthChecks, checkMap)
				}
			}
		}
	}

	logger.Info("Agent %s post-update health report: state=%s version=%s/%s checks=%d",
		agent.ID, healthState, agentVersion, agentBuild, len(healthChecks))

	// Log individual check results
	for _, check := range healthChecks {
		name, _ := check["name"].(string)
		healthy, _ := check["healthy"].(bool)
		detail, _ := check["detail"].(string)
		logger.Info("Agent %s health check: %s healthy=%v detail=%s", agent.ID, name, healthy, detail)
	}

	now := time.Now()

	binaryUpdateStatesMu.Lock()
	state, ok := binaryUpdateStates[agent.ID]
	if !ok {
		// No tracked update state - create one for logging purposes
		state = &agentBinaryUpdateState{
			AgentID:   agent.ID,
			StartedAt: now,
		}
		binaryUpdateStates[agent.ID] = state
	}

	// Handle rollback state from the agent
	if healthState == "rollback" {
		errMsg, _ := msg.Data["error"].(string)
		state.State = "rollback"
		state.Progress = 0
		state.Error = errMsg
		state.HealthState = "rollback"
		state.HealthChecks = healthChecks
		state.HealthReceivedAt = &now
		state.UpdatedAt = now
		binaryUpdateStatesMu.Unlock()

		logger.Warning("Agent %s reported rollback after binary update: %s", agent.ID, errMsg)
		g.broadcastBinaryUpdateStatus(agent.ID, "rollback", 0, errMsg)
		return
	}

	// Transition from awaiting_health to complete
	finalState := "complete"
	if healthState == "degraded" {
		finalState = "complete" // Still complete, but with degraded health info
	}

	state.State = finalState
	state.Progress = 100
	state.Error = ""
	state.HealthState = healthState
	state.HealthChecks = healthChecks
	state.HealthReceivedAt = &now
	state.UpdatedAt = now
	binaryUpdateStatesMu.Unlock()

	logger.Info("Agent %s binary update fully complete with health=%s", agent.ID, healthState)
	g.broadcastBinaryUpdateStatus(agent.ID, finalState, 100, "")
}

// broadcastBinaryUpdateStatus sends binary update progress to connected browser clients.
func (g *Gateway) broadcastBinaryUpdateStatus(agentID, state string, progress int, errMsg string) {
	update := map[string]interface{}{
		"type": "agent_binary_update_status",
		"data": map[string]interface{}{
			"agent_id": agentID,
			"state":    state,
			"progress": progress,
			"error":    errMsg,
		},
	}

	g.browserClientsMutex.RLock()
	defer g.browserClientsMutex.RUnlock()

	for client := range g.browserClients {
		if client != nil && client.conn != nil && client.authenticated {
			client.writeMutex.Lock()
			err := client.conn.WriteJSON(update)
			client.writeMutex.Unlock()
			if err != nil {
				logger.Warning("Failed to broadcast binary update status to browser client: %v", err)
			}
		}
	}
}
