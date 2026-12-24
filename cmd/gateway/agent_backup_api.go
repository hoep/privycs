package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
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

// State of the current backup run over one or more sites, guarded by
// pendingBackupAgentsMutex.
var (
	pendingBackupAgents      = make(map[string]bool) // sites that have not answered yet
	siteBackupNames          = make(map[string]string)
	siteBackupFailures       []string // "site: reason"
	siteBackupDone           int
	restoringSite            string // site of the current restore
	pendingBackupAgentsMutex sync.Mutex
)

// siteBackupTimeout is how long a site may take for a backup or a restore. A
// site that goes offline in between never answers; without a limit the run
// stayed "running" and blocked every new one until the gateway was restarted.
const siteBackupTimeout = 15 * time.Minute

var errSiteBackupRunning = errors.New("a site backup is already running")

// startSiteBackups asks the sites for a backup and returns the ones it reached.
// The result arrives as "agent_backup_create" in the operation registry.
func (g *Gateway) startSiteBackups(agents []*AgentConnection) (opID string, sentTo []string, err error) {
	pendingBackupAgentsMutex.Lock()
	operationsMutex.RLock()
	op, exists := runningOperations["agent_backup_create"]
	running := exists && op.Status == "running"
	operationsMutex.RUnlock()
	if running {
		pendingBackupAgentsMutex.Unlock()
		return "", nil, errSiteBackupRunning
	}
	opID = setOperationRunning("agent_backup_create", "")
	// Registered before the first command is sent: a site can answer at once.
	pendingBackupAgents = make(map[string]bool, len(agents))
	siteBackupNames = make(map[string]string, len(agents))
	siteBackupFailures, siteBackupDone = nil, 0
	for _, a := range agents {
		pendingBackupAgents[a.ID] = true
		siteBackupNames[a.ID] = a.Hostname
	}
	pendingBackupAgentsMutex.Unlock()

	for _, a := range agents {
		sendErr := a.SendMessage(GatewayMessage{
			Type:      "agent_backup.create",
			AgentID:   a.ID,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{},
		})
		if sendErr != nil {
			logger.Info("[AgentBackup] Failed to send create to agent %s: %v", a.ID, sendErr)
			finishSiteBackup(a.ID, "the site could not be reached")
			continue
		}
		sentTo = append(sentTo, a.ID)
		logger.Info("[AgentBackup] Create backup command sent to agent %s", a.ID)
	}

	time.AfterFunc(siteBackupTimeout, func() {
		if !operationStillRunning("agent_backup_create", opID) {
			return
		}
		pendingBackupAgentsMutex.Lock()
		silent := make([]string, 0, len(pendingBackupAgents))
		for id := range pendingBackupAgents {
			silent = append(silent, id)
		}
		pendingBackupAgentsMutex.Unlock()
		for _, id := range silent {
			finishSiteBackup(id, "no answer from the site")
		}
	})
	return opID, sentTo, nil
}

// finishSiteBackup records the result of one site; failure is empty when the
// backup worked. The last site closes the run. One failed site makes the whole
// run a failure that names it: only the last answer used to count.
func finishSiteBackup(agentID, failure string) {
	pendingBackupAgentsMutex.Lock()
	defer pendingBackupAgentsMutex.Unlock()
	if !pendingBackupAgents[agentID] {
		return
	}
	delete(pendingBackupAgents, agentID)
	if failure == "" {
		siteBackupDone++
	} else {
		name := siteBackupNames[agentID]
		if name == "" {
			name = agentID
		}
		siteBackupFailures = append(siteBackupFailures, name+": "+failure)
	}
	if len(pendingBackupAgents) > 0 {
		return
	}
	sort.Strings(siteBackupFailures)
	message := fmt.Sprintf("%d site(s) backed up", siteBackupDone)
	setOperationCompleted("agent_backup_create", len(siteBackupFailures) == 0, message,
		strings.Join(siteBackupFailures, "; "))
}

// operationStillRunning reports whether exactly this run is still active.
func operationStillRunning(opType, id string) bool {
	operationsMutex.RLock()
	defer operationsMutex.RUnlock()
	op, ok := runningOperations[opType]
	return ok && op.ID == id && op.Status == "running"
}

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
			respondSiteOffline(w)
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
		if a == nil || a.isVirtualSystemAgent() {
			continue // no connection, cannot run a backup
		}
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

	opID, sentTo, err := h.gateway.startSiteBackups(agents)
	if errors.Is(err, errSiteBackupRunning) {
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"message": "An agent backup operation is already running",
		})
		return
	}
	if len(sentTo) == 0 {
		respondWithError(w, http.StatusInternalServerError, "Failed to send backup command to any agent", nil)
		return
	}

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
	pendingBackupAgentsMutex.Lock()
	restoringSite = agent.ID
	pendingBackupAgentsMutex.Unlock()
	time.AfterFunc(siteBackupTimeout, func() {
		if operationStillRunning("agent_backup_restore", opID) {
			setOperationCompleted("agent_backup_restore", false, "",
				"No answer from the site. It may have lost its connection while its services were restarted; check its state.")
		}
	})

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

	failure := ""
	switch status {
	case "completed":
	case "completed_with_errors", "error":
		if failure = message; failure == "" {
			failure = "the site reported an error"
		}
	default:
		return
	}

	pendingBackupAgentsMutex.Lock()
	creating := pendingBackupAgents[agent.ID]
	restoring := restoringSite == "" || restoringSite == agent.ID
	pendingBackupAgentsMutex.Unlock()
	// Sites since 0.9.6.91 say what the status is about. For older ones an
	// expected backup comes first.
	if op, _ := msg.Data["operation"].(string); op != "" {
		creating = creating && op == "create"
		restoring = restoring && op == "restore"
	}

	if creating {
		go NewAgentBackupHandler(g).requestAgentBackupList(agent)
		finishSiteBackup(agent.ID, failure)
		return
	}
	if restoring {
		operationsMutex.RLock()
		op, exists := runningOperations["agent_backup_restore"]
		running := exists && op.Status == "running"
		operationsMutex.RUnlock()
		if running {
			setOperationCompleted("agent_backup_restore", failure == "", message, failure)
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
