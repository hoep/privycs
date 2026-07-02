package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// AGENT CONFIG BACKUP API (Multi-Agent)
// ============================================================================
//
// REST API that proxies backup commands to agents via WebSocket.
// Supports multiple connected agents - each agent manages its own local backups.
//
// Per-agent in-memory cache for backup lists (populated by agent responses).
// Create/restore are async with operation polling.
// Download/delete use the pendingCommands response-channel pattern.
//
// Agent targeting:
//   - ?agent_id=xxx  query param targets a specific agent
//   - If omitted, operations target all agents (list/create) or infer from filename (download/delete/restore)

// perAgentBackupCache stores backup list + timestamp for one agent.
type perAgentBackupCache struct {
	Backups   []interface{}
	CacheTime time.Time
}

// agentBackupCaches stores per-agent backup caches keyed by agent ID.
var (
	agentBackupCaches     = make(map[string]*perAgentBackupCache)
	agentBackupCacheMutex sync.RWMutex
)

// pendingBackupAgents tracks how many agents still need to report completion
// for the current multi-agent backup operation.
var (
	pendingBackupAgents      = make(map[string]bool) // agent_id -> true if still pending
	pendingBackupAgentsMutex sync.Mutex
)

// AgentBackupHandler handles agent config backup API requests
type AgentBackupHandler struct {
	gateway *Gateway
}

// NewAgentBackupHandler creates a new agent backup handler
func NewAgentBackupHandler(gateway *Gateway) *AgentBackupHandler {
	return &AgentBackupHandler{gateway: gateway}
}

// RegisterAgentBackupRoutes registers agent backup API routes with authentication
func (h *AgentBackupHandler) RegisterAgentBackupRoutes(router *mux.Router, auth *AuthMiddleware) {
	router.HandleFunc("/api/v1/backup/agent/create", auth.RequireAdmin(h.HandleCreateAgentBackup)).Methods("POST")
	router.HandleFunc("/api/v1/backup/agent/list", auth.RequireAdmin(h.HandleListAgentBackups)).Methods("GET")
	router.HandleFunc("/api/v1/backup/agent/download/{name}", auth.RequireAdmin(h.HandleDownloadAgentBackup)).Methods("GET")
	router.HandleFunc("/api/v1/backup/agent/restore", auth.RequireAdmin(h.HandleRestoreAgentBackup)).Methods("POST")
	router.HandleFunc("/api/v1/backup/agent/{name}", auth.RequireAdmin(h.HandleDeleteAgentBackup)).Methods("DELETE")
}

// getAgent finds a specific agent by ID, or the first connected agent if agentID is empty.
func (h *AgentBackupHandler) getAgent(w http.ResponseWriter, agentID string) (*AgentConnection, bool) {
	h.gateway.agentsMutex.RLock()
	defer h.gateway.agentsMutex.RUnlock()

	if agentID != "" {
		agent, exists := h.gateway.agents[agentID]
		if !exists || agent == nil {
			respondWithError(w, http.StatusNotFound, fmt.Sprintf("Agent %s not connected", agentID), nil)
			return nil, false
		}
		return agent, true
	}

	// No specific agent requested - return first connected (never the virtual
	// pseudo-agent, which has no WebSocket and cannot run a backup).
	for _, a := range h.gateway.agents {
		if a.isVirtualSystemAgent() {
			continue
		}
		return a, true
	}

	respondWithError(w, http.StatusServiceUnavailable, "No agent connected", nil)
	return nil, false
}

// getAllAgents returns all connected agents.
func (h *AgentBackupHandler) getAllAgents() []*AgentConnection {
	h.gateway.agentsMutex.RLock()
	defer h.gateway.agentsMutex.RUnlock()

	agents := make([]*AgentConnection, 0, len(h.gateway.agents))
	for _, a := range h.gateway.agents {
		agents = append(agents, a)
	}
	return agents
}

// requestAgentBackupList sends a list command to the agent (fire-and-forget).
// The agent's response will update the cache via handleAgentBackupListResponse.
func (h *AgentBackupHandler) requestAgentBackupList(agent *AgentConnection) {
	msg := GatewayMessage{
		Type:      "agent_backup.list",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"request_id": fmt.Sprintf("agent-backup-list-%d", time.Now().UnixNano()),
		},
	}
	if err := agent.SendMessage(msg); err != nil {
		logger.Info("[AgentBackup] Failed to send list refresh to agent %s: %v", agent.ID, err)
	}
}

// HandleCreateAgentBackup triggers an agent config backup (async).
// Optional ?agent_id= targets a specific agent; otherwise backs up all connected agents.
func (h *AgentBackupHandler) HandleCreateAgentBackup(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")

	// Check if agent backup is already running
	operationsMutex.RLock()
	if op, exists := runningOperations["agent_backup_create"]; exists && op.Status == "running" {
		operationsMutex.RUnlock()
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"message": "An agent backup operation is already running",
		})
		return
	}
	operationsMutex.RUnlock()

	var agents []*AgentConnection
	if agentID != "" {
		agent, ok := h.getAgent(w, agentID)
		if !ok {
			return
		}
		agents = append(agents, agent)
	} else {
		agents = h.getAllAgents()
		if len(agents) == 0 {
			respondWithError(w, http.StatusServiceUnavailable, "No agents connected", nil)
			return
		}
	}

	// Track the operation
	opID := setOperationRunning("agent_backup_create", "")

	// Send command to all targeted agents
	var sentTo []string
	for _, agent := range agents {
		msg := GatewayMessage{
			Type:      "agent_backup.create",
			AgentID:   agent.ID,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{},
		}

		if err := agent.SendMessage(msg); err != nil {
			logger.Info("[AgentBackup] Failed to send create to agent %s: %v", agent.ID, err)
			continue
		}
		sentTo = append(sentTo, agent.ID)
		logger.Info("[AgentBackup] Create backup command sent to agent %s", agent.ID)
	}

	if len(sentTo) == 0 {
		setOperationCompleted("agent_backup_create", false, "", "Failed to send command to any agent")
		respondWithError(w, http.StatusInternalServerError, "Failed to send backup command to any agent", nil)
		return
	}

	// Register pending agents so we wait for ALL to complete before marking done
	pendingBackupAgentsMutex.Lock()
	pendingBackupAgents = make(map[string]bool)
	for _, id := range sentTo {
		pendingBackupAgents[id] = true
	}
	pendingBackupAgentsMutex.Unlock()

	respondWithJSON(w, http.StatusAccepted, map[string]interface{}{
		"success":      true,
		"message":      fmt.Sprintf("Agent backup operation started on %d agent(s)", len(sentTo)),
		"operation_id": opID,
		"agents":       sentTo,
	})
}

// HandleListAgentBackups returns the cached agent backup list from all agents.
// Optional ?agent_id= filters to a specific agent.
// Optional ?wait=true blocks until all agents have reported (up to 10s).
func (h *AgentBackupHandler) HandleListAgentBackups(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	waitMode := r.URL.Query().Get("wait") == "true"

	// Count real connected agents (must be authenticated, not just have a non-nil Conn pointer).
	// A closed WebSocket still has a non-nil Conn, so Authenticated is the reliable check.
	connectedAgents := h.getAllAgents()
	connectedCount := 0
	for _, a := range connectedAgents {
		if a != nil && a.Authenticated && a.Conn != nil {
			connectedCount++
		}
	}

	// Trigger background refreshes
	if agentID != "" {
		agent, ok := h.getAgent(w, agentID)
		if !ok {
			return
		}
		go h.requestAgentBackupList(agent)
	} else {
		for _, agent := range connectedAgents {
			if agent != nil && agent.Authenticated && agent.Conn != nil {
				go h.requestAgentBackupList(agent)
			}
		}
	}

	// In wait mode, poll until all agents have responded to our request.
	// Track which agents had cache updated AFTER we sent the request,
	// so fast-responding agents don't go "stale" while we wait for slow ones.
	if waitMode {
		targetAgents := connectedCount
		if agentID != "" {
			targetAgents = 1
		}

		requestTime := time.Now()

		// Check if we already have cached data for all agents
		agentBackupCacheMutex.RLock()
		cachedCount := 0
		for aID := range agentBackupCaches {
			if agentID != "" && aID != agentID {
				continue
			}
			cachedCount++
		}
		agentBackupCacheMutex.RUnlock()

		// If cache already covers all agents, use short wait for refresh (5s).
		// If cache is empty/partial, use moderate wait (10s) for first population.
		// 30s was too long - agents may be busy processing routing commands on startup.
		waitDuration := 10 * time.Second
		if cachedCount >= targetAgents {
			waitDuration = 5 * time.Second
		}

		deadline := time.Now().Add(waitDuration)
		for time.Now().Before(deadline) {
			agentBackupCacheMutex.RLock()
			freshCount := 0
			for aID, cache := range agentBackupCaches {
				if agentID != "" && aID != agentID {
					continue
				}
				// Count agents whose cache was updated AFTER we sent our request
				if cache.CacheTime.After(requestTime) {
					freshCount++
				}
			}
			agentBackupCacheMutex.RUnlock()

			if freshCount >= targetAgents {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
	}

	// Collect cached data from all (or specific) agents
	agentBackupCacheMutex.RLock()
	var allBackups []interface{}
	var oldestCache time.Duration
	cachedAgentCount := 0

	for aID, cache := range agentBackupCaches {
		if agentID != "" && aID != agentID {
			continue
		}
		age := time.Since(cache.CacheTime)
		if age > oldestCache {
			oldestCache = age
		}
		allBackups = append(allBackups, cache.Backups...)
		cachedAgentCount++
	}
	agentBackupCacheMutex.RUnlock()

	if allBackups == nil {
		allBackups = []interface{}{}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":          true,
		"data":             allBackups,
		"count":            len(allBackups),
		"cache_age":        oldestCache.String(),
		"connected_agents": connectedCount,
		"cached_agents":    cachedAgentCount,
	})
}

// HandleDownloadAgentBackup downloads an agent backup file via pending commands.
// Optional ?agent_id= targets a specific agent; otherwise uses first connected agent.
func (h *AgentBackupHandler) HandleDownloadAgentBackup(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	agent, ok := h.getAgent(w, agentID)
	if !ok {
		return
	}

	vars := mux.Vars(r)
	name := vars["name"]

	if name == "" {
		respondWithError(w, http.StatusBadRequest, "Backup name is required", nil)
		return
	}

	requestID := fmt.Sprintf("agent-backup-download-%d", time.Now().UnixNano())

	responseChan := make(chan *GatewayMessage, 1)
	h.gateway.pendingCommandsMutex.Lock()
	if h.gateway.pendingCommands == nil {
		h.gateway.pendingCommands = make(map[string]chan *GatewayMessage)
	}
	h.gateway.pendingCommands[requestID] = responseChan
	h.gateway.pendingCommandsMutex.Unlock()

	defer func() {
		h.gateway.pendingCommandsMutex.Lock()
		delete(h.gateway.pendingCommands, requestID)
		h.gateway.pendingCommandsMutex.Unlock()
	}()

	msg := GatewayMessage{
		Type:      "agent_backup.download",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		RequestID: requestID,
		Data: map[string]interface{}{
			"request_id": requestID,
			"filename":   name,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to send download command to agent", err)
		return
	}

	// Wait with generous timeout (WebSocket write contention can cause delays)
	select {
	case resp := <-responseChan:
		success, _ := resp.Data["success"].(bool)
		if !success {
			errMsg, _ := resp.Data["message"].(string)
			respondWithError(w, http.StatusInternalServerError, errMsg, nil)
			return
		}

		// Decode base64 data
		encoded, _ := resp.Data["data"].(string)
		if encoded == "" {
			respondWithError(w, http.StatusInternalServerError, "No data received from agent", nil)
			return
		}

		fileData, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to decode backup data", err)
			return
		}

		// Stream as file download
		w.Header().Set("Content-Type", "application/gzip")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", name))
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(fileData)))
		_, _ = w.Write(fileData)

	case <-time.After(120 * time.Second):
		respondWithError(w, http.StatusGatewayTimeout, "Agent did not respond in time", nil)
	}
}

// AgentRestoreRequest is the JSON body for restore requests
type AgentRestoreRequest struct {
	Filename string `json:"filename"`
	AgentID  string `json:"agent_id,omitempty"`
}

// HandleRestoreAgentBackup triggers a config restore on the agent (async).
func (h *AgentBackupHandler) HandleRestoreAgentBackup(w http.ResponseWriter, r *http.Request) {
	var req AgentRestoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.Filename == "" {
		respondWithError(w, http.StatusBadRequest, "filename is required", nil)
		return
	}

	// Use agent_id from body or query param
	agentID := req.AgentID
	if agentID == "" {
		agentID = r.URL.Query().Get("agent_id")
	}

	agent, ok := h.getAgent(w, agentID)
	if !ok {
		return
	}

	// Check if agent restore is already running
	operationsMutex.RLock()
	if op, exists := runningOperations["agent_backup_restore"]; exists && op.Status == "running" {
		operationsMutex.RUnlock()
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"message": "An agent restore operation is already running",
		})
		return
	}
	operationsMutex.RUnlock()

	opID := setOperationRunning("agent_backup_restore", req.Filename)

	msg := GatewayMessage{
		Type:      "agent_backup.restore",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"filename": req.Filename,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		setOperationCompleted("agent_backup_restore", false, "", fmt.Sprintf("Failed to send command: %v", err))
		respondWithError(w, http.StatusInternalServerError, "Failed to send restore command to agent", err)
		return
	}

	logger.Info("[AgentBackup] Restore command sent to agent %s for %s", agent.ID, req.Filename)

	respondWithJSON(w, http.StatusAccepted, map[string]interface{}{
		"success":      true,
		"message":      "Agent restore operation started",
		"operation_id": opID,
		"filename":     req.Filename,
		"agent_id":     agent.ID,
	})
}

// HandleDeleteAgentBackup deletes an agent backup via pending commands.
// Optional ?agent_id= targets a specific agent.
func (h *AgentBackupHandler) HandleDeleteAgentBackup(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	agent, ok := h.getAgent(w, agentID)
	if !ok {
		return
	}

	vars := mux.Vars(r)
	name := vars["name"]

	if name == "" {
		respondWithError(w, http.StatusBadRequest, "Backup name is required", nil)
		return
	}

	requestID := fmt.Sprintf("agent-backup-delete-%d", time.Now().UnixNano())

	responseChan := make(chan *GatewayMessage, 1)
	h.gateway.pendingCommandsMutex.Lock()
	if h.gateway.pendingCommands == nil {
		h.gateway.pendingCommands = make(map[string]chan *GatewayMessage)
	}
	h.gateway.pendingCommands[requestID] = responseChan
	h.gateway.pendingCommandsMutex.Unlock()

	defer func() {
		h.gateway.pendingCommandsMutex.Lock()
		delete(h.gateway.pendingCommands, requestID)
		h.gateway.pendingCommandsMutex.Unlock()
	}()

	msg := GatewayMessage{
		Type:      "agent_backup.delete",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		RequestID: requestID,
		Data: map[string]interface{}{
			"request_id": requestID,
			"filename":   name,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to send delete command to agent", err)
		return
	}

	select {
	case resp := <-responseChan:
		success, _ := resp.Data["success"].(bool)
		message, _ := resp.Data["message"].(string)
		if success {
			// Trigger a fresh list to update the cache
			go h.requestAgentBackupList(agent)

			respondWithJSON(w, http.StatusOK, map[string]interface{}{
				"success": true,
				"message": message,
			})
		} else {
			respondWithError(w, http.StatusInternalServerError, message, nil)
		}
	case <-time.After(60 * time.Second):
		respondWithError(w, http.StatusGatewayTimeout, "Agent did not respond in time", nil)
	}
}

// handleAgentBackupStatus is called from the WebSocket message router when the
// agent sends an agent_backup_status message (async create/restore results).
func (g *Gateway) handleAgentBackupStatus(agent *AgentConnection, msg GatewayMessage) {
	status, _ := msg.Data["status"].(string)
	message, _ := msg.Data["message"].(string)

	logger.Info("[AgentBackup] Status from agent %s: %s - %s", agent.ID, status, message)

	// Update the running operation tracker based on status
	switch status {
	case "completed", "completed_with_errors":
		operationsMutex.RLock()
		_, createRunning := runningOperations["agent_backup_create"]
		_, restoreRunning := runningOperations["agent_backup_restore"]
		operationsMutex.RUnlock()

		if createRunning {
			// Always refresh this agent's backup list cache
			handler := NewAgentBackupHandler(g)
			go handler.requestAgentBackupList(agent)

			// Mark this agent as done and check if all agents have completed
			pendingBackupAgentsMutex.Lock()
			delete(pendingBackupAgents, agent.ID)
			remaining := len(pendingBackupAgents)
			pendingBackupAgentsMutex.Unlock()

			if remaining == 0 {
				// All agents done - mark operation completed
				setOperationCompleted("agent_backup_create", true, message, "")
				logger.Info("[AgentBackup] All agents completed backup")
			} else {
				logger.Info("[AgentBackup] Agent %s completed backup, %d agent(s) still pending", agent.ID, remaining)
			}
		}
		if restoreRunning {
			isSuccess := status == "completed"
			errMsg := ""
			if !isSuccess {
				errMsg = message
			}
			setOperationCompleted("agent_backup_restore", isSuccess, message, errMsg)
		}
	case "error":
		operationsMutex.RLock()
		_, createRunning := runningOperations["agent_backup_create"]
		_, restoreRunning := runningOperations["agent_backup_restore"]
		operationsMutex.RUnlock()

		if createRunning {
			// Mark this agent as done (with error) and check remaining
			pendingBackupAgentsMutex.Lock()
			delete(pendingBackupAgents, agent.ID)
			remaining := len(pendingBackupAgents)
			pendingBackupAgentsMutex.Unlock()

			if remaining == 0 {
				setOperationCompleted("agent_backup_create", false, "", message)
			} else {
				logger.Info("[AgentBackup] Agent %s backup failed (%s), %d agent(s) still pending", agent.ID, message, remaining)
			}
		}
		if restoreRunning {
			setOperationCompleted("agent_backup_restore", false, "", message)
		}
	}
}

// handleAgentBackupListResponse is called from the WebSocket message router when the
// agent responds to a list request. Updates the per-agent cache.
func (g *Gateway) handleAgentBackupListResponse(agent *AgentConnection, msg GatewayMessage) {
	backups, _ := msg.Data["backups"].([]interface{})
	if backups == nil {
		backups = []interface{}{}
	}

	// Annotate each backup with agent info for the frontend
	for i, b := range backups {
		if bm, ok := b.(map[string]interface{}); ok {
			bm["agent_id"] = agent.ID
			bm["agent_hostname"] = agent.Hostname
			backups[i] = bm
		}
	}

	agentBackupCacheMutex.Lock()
	agentBackupCaches[agent.ID] = &perAgentBackupCache{
		Backups:   backups,
		CacheTime: time.Now(),
	}
	agentBackupCacheMutex.Unlock()

	logger.Info("[AgentBackup] Cache updated with %d backups from agent %s", len(backups), agent.ID)
}

// handleAgentBackupDataResponse is called when the agent sends backup file data
// (download response). Routes to pendingCommands channel.
func (g *Gateway) handleAgentBackupDataResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID := msg.RequestID
	if requestID == "" {
		requestID, _ = msg.Data["request_id"].(string)
	}

	if requestID == "" {
		logger.Info("[AgentBackup] Received data response without request_id from agent %s", agent.ID)
		return
	}

	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		logger.Info("[AgentBackup] No pending download request for %s", requestID)
		return
	}

	select {
	case responseChan <- &msg:
		logger.Info("[AgentBackup] Data response delivered for %s", requestID)
	default:
		logger.Info("[AgentBackup] Response channel full for %s", requestID)
	}
}

// handleAgentBackupDeleteResponse routes delete responses to pending commands.
func (g *Gateway) handleAgentBackupDeleteResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID := msg.RequestID
	if requestID == "" {
		requestID, _ = msg.Data["request_id"].(string)
	}

	if requestID == "" {
		return
	}

	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		return
	}

	select {
	case responseChan <- &msg:
	default:
	}
}
