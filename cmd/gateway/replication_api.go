package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"

	"github.com/hoep/privycs/pkg/logger"
)

// Failover modes stored in server_settings.replication_failover_mode.
const (
	failoverModeManual   = "manual"   // promotion done by operator via runbook/CLI
	failoverModeAssisted = "assisted" // one-click promote from the UI (guarded)
)

func isValidFailoverMode(m string) bool {
	return m == failoverModeManual || m == failoverModeAssisted
}

// replicationConfig is the operator-facing DB replication / failover config.
type replicationConfig struct {
	Enabled      bool   `json:"enabled"`
	StandbyHost  string `json:"standby_host"`
	StandbyPort  int    `json:"standby_port"`
	FailoverMode string `json:"failover_mode"`
}

// getReplicationConfig reads the persisted config from server_settings (id=1),
// defaulting sanely when unset.
func getReplicationConfig(ctx context.Context, db *sql.DB) replicationConfig {
	cfg := replicationConfig{Enabled: false, StandbyPort: 5432, FailoverMode: failoverModeManual}
	if db == nil {
		return cfg
	}
	var host, mode sql.NullString
	var port sql.NullInt64
	var enabled sql.NullBool
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(replication_enabled, false),
		       COALESCE(replication_standby_host, ''),
		       COALESCE(replication_standby_port, 5432),
		       COALESCE(replication_failover_mode, 'manual')
		FROM server_settings WHERE id = 1`).Scan(&enabled, &host, &port, &mode)
	if err != nil {
		return cfg
	}
	cfg.Enabled = enabled.Bool
	cfg.StandbyHost = host.String
	if port.Valid && port.Int64 > 0 {
		cfg.StandbyPort = int(port.Int64)
	}
	if mode.Valid && isValidFailoverMode(mode.String) {
		cfg.FailoverMode = mode.String
	}
	return cfg
}

// GetReplication returns the persisted config plus the live replication status.
func (h *ServerSettingsAPIHandler) GetReplication(w http.ResponseWriter, r *http.Request) {
	db := h.gateway.connectionPool.GetDB()
	cfg := getReplicationConfig(r.Context(), db)
	status := h.replicationStatus(r.Context(), db)
	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"config": cfg,
		"status": status,
	})
}

// replicationStatus queries the gateway's current DB (the live primary) for its
// role and any connected standbys.
func (h *ServerSettingsAPIHandler) replicationStatus(ctx context.Context, db *sql.DB) map[string]interface{} {
	out := map[string]interface{}{"role": "unknown", "standbys": []interface{}{}, "healthy": false}
	if db == nil {
		return out
	}
	var inRecovery bool
	if err := db.QueryRowContext(ctx, `SELECT pg_is_in_recovery()`).Scan(&inRecovery); err != nil {
		out["error"] = err.Error()
		return out
	}
	if inRecovery {
		// The gateway is talking to a standby (unexpected in normal operation).
		out["role"] = "standby"
		return out
	}
	out["role"] = "primary"

	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(client_addr::text, ''), COALESCE(state, ''), COALESCE(sync_state, ''),
		       COALESCE(EXTRACT(epoch FROM replay_lag), 0)::float8
		FROM pg_stat_replication`)
	if err != nil {
		out["error"] = err.Error()
		return out
	}
	defer func() { _ = rows.Close() }()
	standbys := []interface{}{}
	for rows.Next() {
		var addr, state, sync string
		var lag float64
		if err := rows.Scan(&addr, &state, &sync, &lag); err != nil {
			continue
		}
		standbys = append(standbys, map[string]interface{}{
			"client_addr": addr, "state": state, "sync_state": sync, "replay_lag_seconds": lag,
		})
	}
	out["standbys"] = standbys

	// Slot health (invalidated slot => standby needs rebuild).
	var slotName, walStatus sql.NullString
	var slotActive sql.NullBool
	_ = db.QueryRowContext(ctx, `
		SELECT slot_name, active, wal_status FROM pg_replication_slots
		WHERE slot_name = 'privycs_standby_slot'`).Scan(&slotName, &slotActive, &walStatus)
	out["slot_active"] = slotActive.Bool
	out["slot_wal_status"] = walStatus.String
	out["healthy"] = len(standbys) > 0 && slotActive.Bool && walStatus.String != "lost"
	return out
}

// standbyDSN builds a libpq DSN for the configured standby using the gateway's
// own app credentials (username/password/dbname from the live pool config).
func (h *ServerSettingsAPIHandler) standbyDSN(cfg replicationConfig) string {
	dbc := h.gateway.connectionPool.GetConfig()
	sslMode := dbc.SSLMode
	if sslMode == "" {
		sslMode = "prefer"
	}
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s connect_timeout=5",
		cfg.StandbyHost, cfg.StandbyPort, dbc.Username, dbc.Password, dbc.Name, sslMode)
}

// TestReplication opens a short-lived connection to the configured standby and
// reports whether it is reachable and is indeed a standby (in recovery).
func (h *ServerSettingsAPIHandler) TestReplication(w http.ResponseWriter, r *http.Request) {
	db := h.gateway.connectionPool.GetDB()
	cfg := getReplicationConfig(r.Context(), db)
	w.Header().Set("Content-Type", "application/json")

	if cfg.StandbyHost == "" {
		h.respondJSON(w, map[string]interface{}{"reachable": false, "error": "no standby host configured"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	sdb, err := sql.Open("postgres", h.standbyDSN(cfg))
	if err != nil {
		h.respondJSON(w, map[string]interface{}{"reachable": false, "error": err.Error()})
		return
	}
	defer func() { _ = sdb.Close() }()

	var inRecovery bool
	var version string
	var replayAge sql.NullFloat64
	err = sdb.QueryRowContext(ctx, `
		SELECT pg_is_in_recovery(), version(),
		       EXTRACT(epoch FROM (now() - pg_last_xact_replay_timestamp()))`).Scan(&inRecovery, &version, &replayAge)
	if err != nil {
		h.respondJSON(w, map[string]interface{}{"reachable": false, "error": err.Error()})
		return
	}
	resp := map[string]interface{}{
		"reachable":  true,
		"is_standby": inRecovery,
		"version":    version,
		"host":       cfg.StandbyHost,
		"port":       cfg.StandbyPort,
	}
	if replayAge.Valid {
		resp["replay_age_seconds"] = replayAge.Float64
	}
	h.respondJSON(w, resp)
}

// PromoteStandby performs an assisted failover: it promotes the configured
// standby to primary and hot-swaps the gateway's DB connection to it live (no
// restart). Guarded: requires failover_mode=assisted and an explicit confirm.
func (h *ServerSettingsAPIHandler) PromoteStandby(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	db := h.gateway.connectionPool.GetDB()
	cfg := getReplicationConfig(r.Context(), db)

	var req struct {
		Confirm bool `json:"confirm"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	if !cfg.Enabled || cfg.StandbyHost == "" {
		h.sendError(w, "replication is not configured/enabled", http.StatusBadRequest)
		return
	}
	if cfg.FailoverMode != failoverModeAssisted {
		h.sendError(w, "failover_mode is not 'assisted' -- promote via the runbook", http.StatusBadRequest)
		return
	}
	if !req.Confirm {
		h.sendError(w, "promotion requires explicit confirm=true", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	// 1) Connect to the standby and verify it IS a standby before promoting.
	sdb, err := sql.Open("postgres", h.standbyDSN(cfg))
	if err != nil {
		h.sendError(w, "cannot open standby connection: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = sdb.Close() }()
	var inRecovery bool
	if err := sdb.QueryRowContext(ctx, `SELECT pg_is_in_recovery()`).Scan(&inRecovery); err != nil {
		h.sendError(w, "standby unreachable: "+err.Error(), http.StatusBadGateway)
		return
	}
	if !inRecovery {
		h.sendError(w, "configured standby is not in recovery (already a primary?) -- aborting", http.StatusConflict)
		return
	}

	logger.Info("[Failover] Assisted promote requested -> promoting %s:%d", cfg.StandbyHost, cfg.StandbyPort)

	// 2) Promote (wait until it has become a primary).
	if _, err := sdb.ExecContext(ctx, `SELECT pg_promote(true, 60)`); err != nil {
		h.sendError(w, "pg_promote failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 3) Hot-swap the gateway's live DB connection to the new primary.
	if err := h.gateway.connectionPool.SwapPrimary(cfg.StandbyHost, cfg.StandbyPort); err != nil {
		// Promotion succeeded but repoint failed -- report clearly so the operator
		// can repoint manually (config + restart per runbook).
		h.respondJSON(w, map[string]interface{}{
			"promoted":      true,
			"repointed":     false,
			"error":         "standby promoted but live repoint failed: " + err.Error(),
			"manual_action": "set database.host to the new primary and restart the gateway",
		})
		return
	}

	// 4) Best-effort: persist the new primary host so a restart stays repointed.
	persistErr := persistPrimaryHostToConfig(cfg.StandbyHost, cfg.StandbyPort)

	logger.Info("[Failover] Promote + live repoint complete: gateway now on %s:%d", cfg.StandbyHost, cfg.StandbyPort)
	resp := map[string]interface{}{
		"promoted":    true,
		"repointed":   true,
		"new_primary": map[string]interface{}{"host": cfg.StandbyHost, "port": cfg.StandbyPort},
	}
	if persistErr != nil {
		resp["persist_warning"] = "live repoint OK but config file not updated: " + persistErr.Error() +
			" -- update database.host manually so a restart stays on the new primary"
	}
	h.respondJSON(w, resp)
}

// persistPrimaryHostToConfig updates .database.host/.database.port in the gateway
// config JSON files so that a gateway restart keeps pointing at the new primary.
// Best-effort across both the runtime config path and /etc/privycs/privycs.json.
func persistPrimaryHostToConfig(host string, port int) error {
	paths := []string{privycsConfigPath(), "/etc/privycs/privycs.json"}
	seen := map[string]bool{}
	var lastErr error
	updated := false
	for _, p := range paths {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		raw, err := os.ReadFile(p) // #nosec G304 -- fixed config paths, not user input
		if err != nil {
			lastErr = err
			continue
		}
		var m map[string]interface{}
		if err := json.Unmarshal(raw, &m); err != nil {
			lastErr = err
			continue
		}
		dbSect, ok := m["database"].(map[string]interface{})
		if !ok {
			continue
		}
		dbSect["host"] = host
		dbSect["port"] = port
		out, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			lastErr = err
			continue
		}
		if err := os.WriteFile(p, out, 0o600); err != nil {
			lastErr = err
			continue
		}
		updated = true
	}
	if !updated && lastErr != nil {
		return lastErr
	}
	return nil
}

// RegisterReplicationRoutes wires the replication/failover endpoints.
func (h *ServerSettingsAPIHandler) RegisterReplicationRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/server/replication", authMiddleware.RequireAdmin(h.GetReplication)).Methods("GET")
	router.HandleFunc("/api/v1/server/replication/config", authMiddleware.RequireAdmin(h.SaveReplication)).Methods("POST")
	router.HandleFunc("/api/v1/server/replication/test", authMiddleware.RequireAdmin(h.TestReplication)).Methods("POST")
	router.HandleFunc("/api/v1/server/replication/promote", authMiddleware.RequireAdmin(h.PromoteStandby)).Methods("POST")
}

// SaveReplication persists the replication/failover config.
func (h *ServerSettingsAPIHandler) SaveReplication(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req replicationConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.StandbyPort <= 0 {
		req.StandbyPort = 5432
	}
	if !isValidFailoverMode(req.FailoverMode) {
		req.FailoverMode = failoverModeManual
	}
	if err := h.ensureServerSettingsTable(); err != nil {
		h.sendError(w, "settings table init failed", http.StatusInternalServerError)
		return
	}
	db := h.gateway.connectionPool.GetDB()
	_, err := db.ExecContext(r.Context(), `
		UPDATE server_settings SET
		  replication_enabled = $1,
		  replication_standby_host = $2,
		  replication_standby_port = $3,
		  replication_failover_mode = $4
		WHERE id = 1`, req.Enabled, req.StandbyHost, req.StandbyPort, req.FailoverMode)
	if err != nil {
		h.sendError(w, "failed to save: "+err.Error(), http.StatusInternalServerError)
		return
	}
	h.respondJSON(w, map[string]interface{}{"success": true, "config": req})
}
