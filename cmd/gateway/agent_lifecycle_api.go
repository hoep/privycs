package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AGENT LIFECYCLE: DECOMMISSION + DELETE (admin only)
// ============================================================================
//
// Two-step retirement, by design (see the agent admin UI):
//
//   1. Decommission -- graceful: the gateway stops managing the agent
//      (managed_by_gateway=false) and marks it status='decommissioned'. The
//      record and its configuration are preserved, so the action is reversible
//      and the operator can still inspect or delete the agent afterwards.
//
//   2. Delete -- permanent: removes the agent_configurations row. It REFUSES
//      (409) while the agent still owns VPN interfaces, so a delete can never
//      orphan live VPN config -- those interfaces must be removed first via the
//      interface UI. On success, ON DELETE CASCADE removes the agent's config
//      modules, credentials, crowdsec settings, compliance violations, and
//      suricata rows; a live websocket connection is closed and dropped from
//      the registry.

// agentInterfaceCounts reports how many VPN interfaces of each protocol an
// agent still owns. A non-zero total blocks deletion.
type agentInterfaceCounts struct {
	WireGuard int `json:"wireguard"`
	OpenVPN   int `json:"openvpn"`
	IPSec     int `json:"ipsec"`
}

func (c agentInterfaceCounts) total() int { return c.WireGuard + c.OpenVPN + c.IPSec }

// countAgentInterfaces returns the per-protocol interface count an agent owns.
func (g *Gateway) countAgentInterfaces(ctx context.Context, agentID string) (agentInterfaceCounts, error) {
	db := g.dbManager.GetDB()
	var c agentInterfaceCounts
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM wireguard_interfaces WHERE agent_id = $1`, agentID).Scan(&c.WireGuard); err != nil {
		return c, err
	}
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM openvpn_interfaces WHERE agent_id = $1`, agentID).Scan(&c.OpenVPN); err != nil {
		return c, err
	}
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM ipsec_interfaces WHERE agent_id = $1`, agentID).Scan(&c.IPSec); err != nil {
		return c, err
	}
	return c, nil
}

// handleDecommissionAgent gracefully retires an agent.
// POST /api/v1/admin/agents/{agent_id}/decommission
func (g *Gateway) handleDecommissionAgent(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	db := g.dbManager.GetDB()
	res, err := db.ExecContext(r.Context(),
		`UPDATE agent_configurations
		    SET status = 'decommissioned', managed_by_gateway = false, updated_at = now()
		  WHERE agent_id = $1`, agentID)
	if err != nil {
		logger.Error("Failed to decommission agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to decommission agent", nil)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		respondWithError(w, http.StatusNotFound, "Agent not found", nil)
		return
	}

	// Decommissioning used to change only the status: the agent stayed
	// connected and kept receiving every config push. Its credentials are
	// revoked (it cannot reconnect; re-enroll to bring it back) and the live
	// connection is closed.
	if _, err := db.ExecContext(r.Context(),
		`UPDATE agent_credentials SET is_revoked = true, revoke_reason = 'decommissioned' WHERE agent_id = $1`,
		agentID); err != nil {
		logger.Error("Agent %s decommissioned but its credentials could not be revoked: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Decommissioned, but the site's credentials could not be revoked", nil)
		return
	}
	g.agentsMutex.Lock()
	if conn, ok := g.agents[agentID]; ok {
		conn.Close()
		delete(g.agents, agentID)
	}
	g.agentsMutex.Unlock()
	g.healthMonitor.ForgetAgent(agentID)

	// Surface the interface count so the UI can tell the operator what still
	// needs removing before a delete will be allowed.
	counts, err := g.countAgentInterfaces(r.Context(), agentID)
	if err != nil {
		logger.Warning("Decommissioned agent %s but failed to count its interfaces: %v", agentID, err)
	}
	logger.Info("Agent %s decommissioned (still owns %d interfaces)", agentID, counts.total())

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":              true,
		"agent_id":             agentID,
		"status":               "decommissioned",
		"remaining_interfaces": counts,
	})
}

// handleDeleteAgent permanently removes an agent record.
// DELETE /api/v1/admin/agents/{agent_id}
func (g *Gateway) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Existence check first, so a missing agent yields 404 (not a silent no-op).
	var exists bool
	if err := db.QueryRowContext(r.Context(),
		// The credentials count too: the purge removes the configuration row
		// first, so after a partial failure only they are left and a retry
		// would otherwise answer 404 and never finish the cleanup.
		`SELECT EXISTS(SELECT 1 FROM agent_configurations WHERE agent_id = $1)
		     OR EXISTS(SELECT 1 FROM agent_credentials WHERE agent_id = $1)`, agentID).Scan(&exists); err != nil {
		logger.Error("Failed to verify agent %s before delete: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to verify agent", nil)
		return
	}
	if !exists {
		respondWithError(w, http.StatusNotFound, "Agent not found", nil)
		return
	}

	// Guard: refuse while the agent still owns VPN interfaces, so deletion can
	// never orphan live config. The operator removes interfaces first.
	counts, err := g.countAgentInterfaces(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to count interfaces for agent %s before delete: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to check agent interfaces", nil)
		return
	}
	if counts.total() > 0 {
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success":              false,
			"error":                "agent still owns VPN interfaces; remove them before deleting",
			"remaining_interfaces": counts,
		})
		return
	}
	// Published services are DNAT rules on the host; the delete purged them
	// from the database without telling the agent, and they stayed active.
	var forwards int
	if err := g.dbManager.GetDB().QueryRowContext(r.Context(),
		`SELECT count(*) FROM agent_port_forwards WHERE agent_id = $1`, agentID).Scan(&forwards); err == nil && forwards > 0 {
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("site still publishes %d service(s); remove them under Published Services before deleting", forwards),
		})
		return
	}

	// Drop the live websocket connection if the agent is currently connected.
	g.agentsMutex.Lock()
	if conn, ok := g.agents[agentID]; ok {
		conn.Close()
		delete(g.agents, agentID)
	}
	g.agentsMutex.Unlock()
	g.healthMonitor.ForgetAgent(agentID)

	// Purge EVERY row keyed by this agent across all agent-scoped tables (config row
	// first, then the time-series/log history). Relying on ON DELETE CASCADE only covered a
	// handful of FK-linked tables and left the high-volume time-series/log history
	// (agent_logs, *_metrics_*, service_health_*, traffic_flows_*, ...) orphaned --
	// millions of rows per retired agent.
	removed, err := g.purgeAgentData(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to purge agent %s data: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete all of the site's data; delete it again to finish the cleanup", nil)
		return
	}

	logger.Info("Agent %s deleted (purged %d rows across all agent-scoped tables)", agentID, removed)
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":      true,
		"agent_id":     agentID,
		"deleted":      true,
		"rows_removed": removed,
	})
}

// agentScopedTables returns every base table in the public schema that has an
// agent_id column. Views are excluded (cannot DELETE from them). Used by
// purgeAgentData to remove ALL of an agent's data on delete.
func (g *Gateway) agentScopedTables(ctx context.Context) ([]string, error) {
	rows, err := g.dbManager.GetDB().QueryContext(ctx, `
		SELECT c.table_name
		FROM information_schema.columns c
		JOIN information_schema.tables t
		  ON t.table_schema = c.table_schema AND t.table_name = c.table_name
		WHERE c.column_name = 'agent_id'
		  AND c.table_schema = 'public'
		  AND t.table_type = 'BASE TABLE'
		ORDER BY c.table_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}

// purgeAgentData deletes every row keyed by agentID across all agent-scoped base
// tables (time-series, logs, metrics, config) and returns the total rows removed.
// agent_configurations is deleted FIRST: that immediately removes the agent from the
// view of background workers (DNS sync, routing, health, ...) so none can re-create a
// config-derived row mid-sweep (observed: a DNS-sync worker re-inserting
// dns_configurations), and its ON DELETE CASCADE clears the FK-linked tables. The bulk
// time-series/log history is then swept. A per-table delete error is logged and the
// sweep continues, so one odd table never blocks cleaning the rest.
func (g *Gateway) purgeAgentData(ctx context.Context, agentID string) (int64, error) {
	db := g.dbManager.GetDB()
	var total int64

	res, err := db.ExecContext(ctx, `DELETE FROM agent_configurations WHERE agent_id = $1`, agentID)
	if err != nil {
		return 0, fmt.Errorf("purge agent_configurations: %w", err)
	}
	if n, e := res.RowsAffected(); e == nil {
		total += n
	}

	tables, err := g.agentScopedTables(ctx)
	if err != nil {
		return total, fmt.Errorf("list agent-scoped tables: %w", err)
	}

	// Sweep repeatedly until a full pass removes nothing new. A DELETE on one table can
	// fire an audit trigger that INSERTS into another (e.g. deleting dns_configurations
	// writes a 'deleted' row into dns_config_audit), and that target may sort earlier in
	// the pass and so already be cleared -- the next pass mops it up. Converges in 2-3
	// passes; the cap is a safety bound. Passes after the first are cheap (index-only
	// 0-row deletes on already-empty tables).
	var failures int
	for pass := 0; pass < 5; pass++ {
		var passRemoved int64
		failures = 0
		for _, t := range tables {
			if t == "agent_configurations" {
				continue // already deleted above
			}
			// Table name comes from information_schema (trusted, not user input); the
			// agent_id value is always parameterised.
			res, derr := db.ExecContext(ctx, `DELETE FROM "`+t+`" WHERE agent_id = $1`, agentID) // #nosec G202 -- table name comes from information_schema (trusted, not user input); agent_id is parameterised
			if derr != nil {
				logger.Error("purgeAgentData: delete from %s for agent %s failed: %v", t, agentID, derr)
				failures++
				continue
			}
			if n, e := res.RowsAffected(); e == nil {
				passRemoved += n
			}
		}
		total += passRemoved
		if passRemoved == 0 {
			break
		}
	}
	if failures > 0 {
		return total, fmt.Errorf("purged %d rows but %d table(s) failed -- see logs; re-run delete to finish", total, failures)
	}
	return total, nil
}
