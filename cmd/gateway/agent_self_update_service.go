package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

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
	AgentID    string    `json:"agent_id"`
	CommandID  string    `json:"command_id"`
	State      string    `json:"state"` // downloading, verifying, replacing, restarting, complete, failed
	Progress   int       `json:"progress"`
	Error      string    `json:"error,omitempty"`
	StartedAt  time.Time `json:"started_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

var (
	checksumCache        agentBinaryChecksumCache
	binaryUpdateStates   = make(map[string]*agentBinaryUpdateState) // agentID -> state
	binaryUpdateStatesMu sync.RWMutex
)

// getLocalAgentVersion returns the version and build number of the local (system) agent.
// This is the reference version for update checks -- NOT the gateway's compiled version,
// because deploy-frontend.sh can bump version.go without recompiling the agent binary.
func (g *Gateway) getLocalAgentVersion() (string, string) {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()
	for _, agent := range g.agents {
		if agent.IsSystemAgent && agent.Version != "" {
			return agent.Version, agent.BuildNumber
		}
	}
	// Fallback: no system agent connected yet -- use gateway version
	return version.Version, version.BuildNumber
}

// getAgentBinaryChecksum returns the SHA256 checksum and file size of the agent binary.
// Results are cached and invalidated when the file modification time changes.
func (g *Gateway) getAgentBinaryChecksum() (string, int64, error) {
	execPath, err := os.Executable()
	if err != nil {
		return "", 0, fmt.Errorf("failed to determine executable path: %w", err)
	}
	agentPath := filepath.Join(filepath.Dir(execPath), "agent")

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

	checksum, fileSize, err := g.getAgentBinaryChecksum()
	if err != nil {
		log.Printf("WARNING: Failed to compute agent binary checksum for version-check (agent %s): %v", agentID, err)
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
		"download_url":     "/downloads/privycs-agent-amd64",
		"file_size":        fileSize,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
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
		http.Error(w, "Agent not connected", http.StatusNotFound)
		return
	}

	// Check if update already in progress
	binaryUpdateStatesMu.RLock()
	existing, hasState := binaryUpdateStates[agentID]
	binaryUpdateStatesMu.RUnlock()
	if hasState && existing.State != "complete" && existing.State != "failed" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]interface{}{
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
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":         "agent already up to date",
			"agent_version":   agent.Version,
			"agent_build":     agent.BuildNumber,
			"gateway_version": localVersion,
			"gateway_build":   localBuild,
		})
		return
	}

	checksum, fileSize, err := g.getAgentBinaryChecksum()
	if err != nil {
		log.Printf("ERROR: Failed to compute agent binary checksum: %v", err)
		http.Error(w, "Failed to prepare update: agent binary not available", http.StatusInternalServerError)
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
			"download_url":    "/downloads/privycs-agent-amd64",
			"file_size":       fileSize,
		},
	}

	if err := agent.SendCommand(updateMsg); err != nil {
		log.Printf("ERROR: Failed to send binary update command to agent %s: %v", agentID, err)
		http.Error(w, "Failed to send update command to agent", http.StatusInternalServerError)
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

	log.Printf("INFO: Binary update triggered for agent %s (command %s), current=%s/%s target=%s/%s",
		agentID, commandID, agent.Version, agent.BuildNumber, localVersion, localBuild)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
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
	checksum, fileSize, err := g.getAgentBinaryChecksum()
	if err != nil {
		log.Printf("ERROR: Failed to compute agent binary checksum for bulk update: %v", err)
		http.Error(w, "Failed to prepare update: agent binary not available", http.StatusInternalServerError)
		return
	}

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
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":       "all agents are up to date",
			"agents_total":  len(g.agents),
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

		commandID := uuid.New().String()
		updateMsg := GatewayMessage{
			Type:      "agent_binary_update",
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"command_id":      commandID,
				"gateway_version": localVersion,
				"gateway_build":   localBuild,
				"checksum":        "sha256:" + checksum,
				"download_url":    "/downloads/privycs-agent-amd64",
				"file_size":       fileSize,
			},
		}

		if err := agent.SendCommand(updateMsg); err != nil {
			log.Printf("WARNING: Failed to send binary update to agent %s: %v", agent.ID, err)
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

	log.Printf("INFO: Bulk binary update triggered for %d agents (%d skipped)", triggered, skipped)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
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
			if state.State != "complete" && state.State != "failed" &&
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
		}
		binaryUpdateStatesMu.Unlock()

		agentList = append(agentList, entry)
	}
	g.agentsMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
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

	log.Printf("INFO: Agent %s binary update status: state=%s progress=%.0f%% error=%s",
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

// checkAndCompleteBinaryUpdate checks if an agent was in "restarting" state from a
// binary update and has now reconnected with the expected version. If so, it transitions
// the update state to "complete" and broadcasts the status to the frontend.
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
		state.State = "complete"
		state.Progress = 100
		state.Error = ""
		state.UpdatedAt = time.Now()
		binaryUpdateStatesMu.Unlock()

		log.Printf("INFO: Agent %s binary update completed - reconnected with version %s", agent.ID, agent.Version)
		g.broadcastBinaryUpdateStatus(agent.ID, "complete", 100, "")
	} else {
		// Agent reconnected but version doesn't match - mark as failed
		state.State = "failed"
		state.Error = fmt.Sprintf("agent reconnected with version %s, expected %s", agent.Version, localVersion)
		state.UpdatedAt = time.Now()
		binaryUpdateStatesMu.Unlock()

		log.Printf("WARNING: Agent %s reconnected after update but version mismatch: got %s, expected %s",
			agent.ID, agent.Version, localVersion)
		g.broadcastBinaryUpdateStatus(agent.ID, "failed", 0, state.Error)
	}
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
		if client != nil && client.conn != nil {
			client.writeMutex.Lock()
			err := client.conn.WriteJSON(update)
			client.writeMutex.Unlock()
			if err != nil {
				log.Printf("WARNING: Failed to broadcast binary update status to browser client: %v", err)
			}
		}
	}
}
