package main

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// CUSTOM DNS RECORD SYNC API
// ============================================================================
//
// Admin REST API for managing per-agent AdGuard Home / Pi-hole sync sources and
// reading the merged record set. Credentials are set-only: they are never
// returned (GET exposes has_credentials) and are stored master-key encrypted.
//
// Endpoints (all admin-auth via createAuthChain):
//   GET    /api/v1/agents/{agentId}/dns/sync-sources
//   POST   /api/v1/agents/{agentId}/dns/sync-sources
//   PUT    /api/v1/agents/{agentId}/dns/sync-sources/{id}
//   DELETE /api/v1/agents/{agentId}/dns/sync-sources/{id}
//   POST   /api/v1/agents/{agentId}/dns/sync-sources/{id}/sync-now
//   GET    /api/v1/agents/{agentId}/dns/synced-records

// dnsSyncSourceRequest is the create/update body.
type dnsSyncSourceRequest struct {
	Type                string `json:"type"`
	URL                 string `json:"url"`
	Username            string `json:"username"`
	Password            string `json:"password"` // set-only; empty on update = keep existing
	Priority            *int   `json:"priority,omitempty"`
	Enabled             *bool  `json:"enabled,omitempty"`
	SyncIntervalSeconds *int   `json:"sync_interval_seconds,omitempty"`
}

// HandleListDNSSyncSources lists sources for an agent (never returns the credential).
func (g *Gateway) HandleListDNSSyncSources(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDNSSyncRepository(g.dbManager.GetDB())
	sources, err := repo.ListSources(ctx, agentID)
	if err != nil {
		logger.Error("Failed to list DNS sync sources for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list sync sources", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"sources": sources,
		"total":   len(sources),
	})
}

// HandleCreateDNSSyncSource creates a source. The password is encrypted with
// the Gateway master key before storage.
func (g *Gateway) HandleCreateDNSSyncSource(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	var req dnsSyncSourceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if msg, ok := validateDNSSyncSourceRequest(&req); !ok {
		respondWithError(w, http.StatusBadRequest, msg, nil)
		return
	}

	source := &repository.DNSSyncSource{
		AgentID:             agentID,
		Type:                strings.ToLower(strings.TrimSpace(req.Type)),
		URL:                 strings.TrimSpace(req.URL),
		Username:            strings.TrimSpace(req.Username),
		Priority:            valueOr(req.Priority, 100),
		Enabled:             valueOrBool(req.Enabled, true),
		SyncIntervalSeconds: valueOr(req.SyncIntervalSeconds, 900),
	}

	// Encrypt the credential with the master key (never the agent-scoped key);
	// the Gateway pull worker must be able to decrypt it independently.
	credEnc := ""
	if req.Password != "" {
		enc, err := g.agentKeyManager.EncryptKey(req.Password)
		if err != nil {
			logger.Error("Failed to encrypt DNS sync credential: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to store credential", nil)
			return
		}
		credEnc = enc
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDNSSyncRepository(g.dbManager.GetDB())
	created, err := repo.CreateSource(ctx, source, credEnc)
	if err != nil {
		logger.Error("Failed to create DNS sync source for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create sync source", nil)
		return
	}

	logger.Info("Created %s DNS sync source %d for agent %s", created.Type, created.ID, agentID)
	g.respondJSON(w, map[string]interface{}{"success": true, "source": created})
}

// HandleUpdateDNSSyncSource updates a source. Password is set-only: empty keeps
// the existing stored credential.
func (g *Gateway) HandleUpdateDNSSyncSource(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid source ID", nil)
		return
	}

	var req dnsSyncSourceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if msg, ok := validateDNSSyncSourceRequest(&req); !ok {
		respondWithError(w, http.StatusBadRequest, msg, nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDNSSyncRepository(g.dbManager.GetDB())

	existing, err := repo.GetSource(ctx, id)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Sync source not found", nil)
			return
		}
		logger.Error("Failed to load DNS sync source %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load sync source", nil)
		return
	}
	if existing.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "Sync source not found for this agent", nil)
		return
	}

	updated := &repository.DNSSyncSource{
		Type:                strings.ToLower(strings.TrimSpace(req.Type)),
		URL:                 strings.TrimSpace(req.URL),
		Username:            strings.TrimSpace(req.Username),
		Priority:            valueOr(req.Priority, existing.Priority),
		Enabled:             valueOrBool(req.Enabled, existing.Enabled),
		SyncIntervalSeconds: valueOr(req.SyncIntervalSeconds, existing.SyncIntervalSeconds),
	}

	// Set-only credential: only re-encrypt when a non-empty password was sent.
	updateCredential := req.Password != ""
	credEnc := ""
	if updateCredential {
		enc, encErr := g.agentKeyManager.EncryptKey(req.Password)
		if encErr != nil {
			logger.Error("Failed to encrypt DNS sync credential: %v", encErr)
			respondWithError(w, http.StatusInternalServerError, "Failed to store credential", nil)
			return
		}
		credEnc = enc
	}

	if err := repo.UpdateSource(ctx, id, updated, updateCredential, credEnc); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Sync source not found", nil)
			return
		}
		logger.Error("Failed to update DNS sync source %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update sync source", nil)
		return
	}

	logger.Info("Updated DNS sync source %d for agent %s", id, agentID)
	g.respondJSON(w, map[string]interface{}{"success": true, "message": "Sync source updated"})
}

// HandleDeleteDNSSyncSource removes a source (records cascade). The agent's
// merged set then drops those records on the next sync, so we re-push.
func (g *Gateway) HandleDeleteDNSSyncSource(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid source ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDNSSyncRepository(g.dbManager.GetDB())

	existing, err := repo.GetSource(ctx, id)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Sync source not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to load sync source", nil)
		return
	}
	if existing.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "Sync source not found for this agent", nil)
		return
	}

	if err := repo.DeleteSource(ctx, id); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Sync source not found", nil)
			return
		}
		logger.Error("Failed to delete DNS sync source %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete sync source", nil)
		return
	}

	logger.Info("Deleted DNS sync source %d for agent %s", id, agentID)

	// Re-push DNS config so the agent drops the now-removed custom records.
	go func() {
		if pushErr := g.PushDNSConfigToAgent(agentID); pushErr != nil {
			logger.Warning("DNS config re-push after source delete failed for agent %s: %v", agentID, pushErr)
		}
	}()

	g.respondJSON(w, map[string]interface{}{"success": true, "message": "Sync source deleted"})
}

// HandleSyncDNSSourceNow pulls a single source immediately and returns the
// fetched count / error. It runs the same per-source pull as the worker.
func (g *Gateway) HandleSyncDNSSourceNow(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid source ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	repo := repository.NewDNSSyncRepository(g.dbManager.GetDB())
	source, err := repo.GetSource(ctx, id)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Sync source not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to load sync source", nil)
		return
	}
	if source.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "Sync source not found for this agent", nil)
		return
	}

	fetched, pullErr := g.pullDNSSyncSource(ctx, *source)
	if pullErr != nil {
		// 200 with error payload: the operation completed but the source failed.
		g.respondJSON(w, map[string]interface{}{"fetched": fetched, "error": pullErr.Error()})
		return
	}

	g.respondJSON(w, map[string]interface{}{"fetched": fetched, "error": ""})
}

// HandleListSyncedDNSRecords returns the read-only merged (precedence-resolved)
// custom record set for the agent.
func (g *Gateway) HandleListSyncedDNSRecords(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDNSSyncRepository(g.dbManager.GetDB())
	records, err := repo.ListMergedRecordsForAgent(ctx, agentID)
	if err != nil {
		logger.Error("Failed to list merged DNS records for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list synced records", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"records": records,
		"total":   len(records),
	})
}

// ----------------------------------------------------------------------------
// Shared per-source pull (used by sync-now endpoint AND the pull worker)
// ----------------------------------------------------------------------------

// pullDNSSyncSource decrypts the source credential, fetches records from the
// AdGuard/Pi-hole client, replaces the source's stored records, records the
// sync status, and triggers a DNS config push so the agent gets the new merged
// set. Returns the number of records fetched. On error the source status is
// marked failed and the error is returned (it is also persisted in last_error).
// pushDNSConfigAfterSourcePull is the push a changed pull triggers; a test
// seam so the "push only on change" rule can be observed.
var pushDNSConfigAfterSourcePull = func(g *Gateway, agentID string) error {
	return g.PushDNSConfigToAgent(agentID)
}

func (g *Gateway) pullDNSSyncSource(ctx context.Context, source repository.DNSSyncSource) (int, error) {
	repo := repository.NewDNSSyncRepository(g.dbManager.GetDB())

	credential := ""
	if source.CredentialEncrypted != "" {
		dec, err := g.agentKeyManager.decryptKey(source.CredentialEncrypted)
		if err != nil {
			_ = repo.UpdateSourceSyncStatus(ctx, source.ID, "error", "failed to decrypt credential")
			return 0, errDNSSync("failed to decrypt credential")
		}
		credential = dec
	}

	records, err := fetchDNSSyncSource(ctx, source, credential)
	if err != nil {
		_ = repo.UpdateSourceSyncStatus(ctx, source.ID, "error", err.Error())
		return 0, err
	}

	// The merged set the agent has now, to push only when the pull changed it.
	before, beforeErr := repo.ListMergedRecordsForAgent(ctx, source.AgentID)

	if err := repo.UpsertSourceRecords(ctx, source.AgentID, source.ID, records); err != nil {
		_ = repo.UpdateSourceSyncStatus(ctx, source.ID, "error", err.Error())
		return 0, err
	}

	if err := repo.UpdateSourceSyncStatus(ctx, source.ID, "ok", ""); err != nil {
		logger.Warning("Failed to record DNS sync status for source %d: %v", source.ID, err)
	}

	logger.Info("DNS sync pulled %d records from %s source %d (agent %s)",
		len(records), source.Type, source.ID, source.AgentID)

	// An unchanged pull must not push: every push rewrites the site's DNS
	// config, and an hourly pull without changes interrupted DNS each time.
	// An agent that missed a change gets the full config on its next connect.
	if beforeErr == nil {
		if after, err := repo.ListMergedRecordsForAgent(ctx, source.AgentID); err == nil && reflect.DeepEqual(before, after) {
			logger.Debug("DNS sync source %d (agent %s): records unchanged, no push", source.ID, source.AgentID)
			return len(records), nil
		}
	}

	// Push merged set to the agent (best-effort; agent may be offline).
	go func(agentID string) {
		if pushErr := pushDNSConfigAfterSourcePull(g, agentID); pushErr != nil {
			logger.Warning("DNS config push after sync failed for agent %s: %v", agentID, pushErr)
		}
	}(source.AgentID)

	return len(records), nil
}

// ----------------------------------------------------------------------------
// helpers
// ----------------------------------------------------------------------------

type dnsSyncError string

func (e dnsSyncError) Error() string { return string(e) }
func errDNSSync(msg string) error    { return dnsSyncError(msg) }

func validateDNSSyncSourceRequest(req *dnsSyncSourceRequest) (string, bool) {
	t := strings.ToLower(strings.TrimSpace(req.Type))
	if t != "adguard" && t != "pihole" {
		return "type must be 'adguard' or 'pihole'", false
	}
	if strings.TrimSpace(req.URL) == "" {
		return "url is required", false
	}
	if req.Priority != nil && *req.Priority < 0 {
		return "priority must be >= 0", false
	}
	if req.SyncIntervalSeconds != nil && *req.SyncIntervalSeconds < 30 {
		return "sync_interval_seconds must be >= 30", false
	}
	return "", true
}

func valueOr(p *int, def int) int {
	if p != nil {
		return *p
	}
	return def
}

func valueOrBool(p *bool, def bool) bool {
	if p != nil {
		return *p
	}
	return def
}
