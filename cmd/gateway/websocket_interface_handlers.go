package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// handleInterfaceStateChange processes interface up/down events from agent.
//
// The agent multiplexes two shapes over this message type:
//   - a single-interface edge event ("state": "up"/"down"), handled below; and
//   - an authoritative live-state snapshot ("state": "snapshot", carrying
//     "up_interfaces"), dispatched to handleInterfaceSnapshot.
//
// Dispatching here (rather than adding a new router case) keeps the change
// scoped to this file.
func (g *Gateway) handleInterfaceStateChange(agent *AgentConnection, msg GatewayMessage) {
	if _, isSnapshot := msg.Data["up_interfaces"]; isSnapshot {
		g.handleInterfaceSnapshot(agent, msg)
		return
	}
	if st, _ := msg.Data["state"].(string); st == "snapshot" {
		g.handleInterfaceSnapshot(agent, msg)
		return
	}

	interfaceName, ok := msg.Data["interface_name"].(string)
	if !ok || interfaceName == "" {
		logger.Error("gateway: Invalid interface_state_change message - missing interface_name")
		return
	}

	state, ok := msg.Data["state"].(string)
	if !ok || (state != "up" && state != "down") {
		logger.Error("gateway: Invalid interface_state_change message - invalid state: %v", msg.Data["state"])
		return
	}

	logger.Info("gateway: Interface %s state changed to %s on agent %s", interfaceName, state, agent.ID)

	newStatus := mapStateToStatus(state)

	// State-Change-Detection: Skip if status unchanged
	if !g.checkInterfaceStatusChanged(interfaceName, agent.ID, newStatus) {
		return
	}

	// Update database
	if !g.updateInterfaceStatusInDB(interfaceName, agent.ID, newStatus) {
		return
	}

	// Log event
	g.logInterfaceStateChangeEvent(interfaceName, agent.ID, state)

	logger.Info("gateway: Interface %s status updated to %s", interfaceName, newStatus)
	g.broadcastInterfaceStatusChange(interfaceName, agent.ID, newStatus, state)
}

// mapStateToStatus converts interface state to database status
func mapStateToStatus(state string) string {
	if state == "up" {
		return "active"
	}
	return "inactive"
}

// checkInterfaceStatusChanged checks if interface status actually changed
func (g *Gateway) checkInterfaceStatusChanged(interfaceName, agentID, newStatus string) bool {
	var currentStatus string
	err := repository.NewWSInterfaceStatusSQL(g.dbManager.GetDB()).
		GetInterfaceStatusByNameRow(context.Background(), interfaceName, agentID).Scan(&currentStatus)

	if err != nil {
		// No row is not a failure: this gateway does not track an interface of
		// that name for that agent, so there is nothing to update and dropping
		// the event is the correct outcome.
		//
		// The events that land here are virtual overlay-provider exits, sent by
		// agents whose build still strips the namespace from "ns-<peer>:<iface>"
		// before reporting. Those names identify PEERS, not rows in
		// wireguard_interfaces, so the lookup correctly finds nothing. Logging it
		// at Error produced 38 of the last 400 error lines on 2026-09-20 and will
		// keep arriving from the fleet until every agent carries the agent-side
		// fix, which is why this branch stays tolerant rather than relying on the
		// sender alone.
		if errors.Is(err, sql.ErrNoRows) {
			logger.Debug("gateway: No tracked interface %s on agent %s; dropping its "+
				"state change (overlay provider exits are tracked as peers)",
				interfaceName, agentID)
			return false
		}
		logger.Error("gateway: Failed to query interface status for %s: %v", interfaceName, err)
		return false
	}

	if currentStatus == newStatus {
		logger.Debug("gateway: Interface %s status unchanged (%s), skipping duplicate event", interfaceName, currentStatus)
		return false
	}

	return true
}

// updateInterfaceStatusInDB updates interface status in database
func (g *Gateway) updateInterfaceStatusInDB(interfaceName, agentID, newStatus string) bool {
	result, err := repository.NewWSInterfaceStatusSQL(g.dbManager.GetDB()).
		UpdateInterfaceStatusByName(context.Background(), newStatus, interfaceName, agentID)

	if err != nil {
		logger.Error("gateway: Failed to update interface status for %s: %v", interfaceName, err)
		return false
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		logger.Warning("gateway: No interface found to update for %s on agent %s", interfaceName, agentID)
		return false
	}

	return true
}

// logInterfaceStateChangeEvent logs interface state change to database
func (g *Gateway) logInterfaceStateChangeEvent(interfaceName, agentID, state string) {
	eventID := fmt.Sprintf("state_change_%s_%d", interfaceName, time.Now().UnixNano())
	eventType := "state_change_" + state

	err := repository.NewWSInterfaceStatusSQL(g.dbManager.GetDB()).InsertInterfaceStateChangeEvent(context.Background(),
		eventID, interfaceName, agentID, eventType, "system", true, "")

	if err != nil {
		logger.Error("gateway: Failed to log interface state change event: %v", err)
	}
}

// broadcastInterfaceStatusChange sends interface status update to all frontend WebSocket clients
func (g *Gateway) broadcastInterfaceStatusChange(interfaceName, agentID, status, state string) {
	updateMessage := map[string]interface{}{
		"type": "interface_status_update",
		"data": map[string]interface{}{
			"interface_name": interfaceName,
			"agent_id":       agentID,
			"status":         status,
			"state":          state,
			"timestamp":      time.Now().Unix(),
		},
	}

	// Use existing broadcast mechanism to send to frontend clients
	g.BroadcastToFrontendClients(updateMessage)
	logger.Debug("gateway: Broadcast interface %s status change to frontend clients", interfaceName)
}

// snapshotInterfaceRow is one reconcile candidate for handleInterfaceSnapshot.
type snapshotInterfaceRow struct {
	name      string
	status    string
	autostart bool
	systemd   bool
}

// handleInterfaceSnapshot reconciles the DB against the agent's authoritative
// live-state snapshot (WireGuard-scoped). It is the honest desired-vs-actual
// source of truth for interface status + autostart.
//
// GUARDRAIL (this class broke prod in v0.9.0.12): an interface is only
// down-flipped to 'inactive' when snapshot.complete == true. An incomplete or
// partially-failed enumeration must never be used to infer that an absent
// interface is down — such a snapshot only up-flips the interfaces it
// explicitly reports.
//
// Virtual provider/overlay grouping rows ('overlay_providers', 'overlay') are
// DB containers, not host interfaces, and are excluded from reconciliation so
// they are never spuriously down-flipped. OpenVPN's own is_connected reconcile
// lives on separate tables and is untouched here.
func (g *Gateway) handleInterfaceSnapshot(agent *AgentConnection, msg GatewayMessage) {
	upRaw, _ := msg.Data["up_interfaces"].([]interface{})
	upSet := make(map[string]bool, len(upRaw))
	for _, v := range upRaw {
		if s, ok := v.(string); ok && s != "" {
			upSet[s] = true
		}
	}

	complete, _ := msg.Data["complete"].(bool)

	enabledMap := make(map[string]bool)
	if raw, ok := msg.Data["systemd_enabled"].(map[string]interface{}); ok {
		for k, v := range raw {
			if b, ok := v.(bool); ok {
				enabledMap[k] = b
			}
		}
	}

	db := g.dbManager.GetDB()
	if db == nil {
		// GetDB returns nil during a failover repoint / startup window; a nil
		// *sql.DB into QueryContext panics, and this runs in an unrecovered
		// message-worker goroutine — dropping the snapshot is the safe choice.
		logger.Error("gateway: interface snapshot skipped for agent %s: database unavailable", agent.ID)
		return
	}
	ctx := context.Background()

	rows, err := db.QueryContext(ctx, `
		SELECT interface_name,
		       COALESCE(status, ''),
		       COALESCE(autostart, false),
		       COALESCE(systemd_enabled, false)
		FROM wireguard_interfaces
		WHERE agent_id = $1
		  AND COALESCE(interface_role, '') NOT IN ('overlay_providers', 'overlay')
	`, agent.ID)
	if err != nil {
		logger.Error("gateway: interface snapshot query failed for agent %s: %v", agent.ID, err)
		return
	}

	var candidates []snapshotInterfaceRow
	for rows.Next() {
		var row snapshotInterfaceRow
		if scanErr := rows.Scan(&row.name, &row.status, &row.autostart, &row.systemd); scanErr != nil {
			logger.Error("gateway: interface snapshot scan failed for agent %s: %v", agent.ID, scanErr)
			continue
		}
		candidates = append(candidates, row)
	}
	if err := rows.Err(); err != nil {
		logger.Error("gateway: interface snapshot query failed for agent %s: %v", agent.ID, err)
		return
	}
	_ = rows.Close()

	for _, row := range candidates {
		effectiveStatus := g.reconcileSnapshotStatus(agent.ID, row, upSet[row.name], complete)
		g.reconcileSnapshotAutostart(ctx, db, agent.ID, row, enabledMap, effectiveStatus)

		// An interface set to start by itself and reported down is worth
		// hearing about. Only act on a COMPLETE snapshot: a partial one omits
		// interfaces it simply has not covered yet, and reporting those would
		// train everyone to ignore the alert.
		if !complete {
			continue
		}
		if row.autostart && effectiveStatus != "active" {
			g.notifyAutostartInterfaceDown(agent.ID, row.name, effectiveStatus, "wg-quick@"+row.name)
		} else if effectiveStatus == "active" {
			g.clearAutostartInterfaceDown(agent.ID, row.name)
		}
	}
}

// reconcileSnapshotStatus flips one interface's status from a snapshot and
// returns the effective (possibly unchanged) status. It up-flips a reported
// interface to 'active', and only down-flips an absent interface to 'inactive'
// when the snapshot is complete.
func (g *Gateway) reconcileSnapshotStatus(agentID string, row snapshotInterfaceRow, isUp, complete bool) string {
	var newStatus string
	switch {
	case isUp:
		newStatus = "active"
	case complete:
		newStatus = "inactive"
	default:
		return row.status // incomplete snapshot: never down-flip from absence
	}

	if newStatus == row.status {
		return row.status
	}

	if !g.updateInterfaceStatusInDB(row.name, agentID, newStatus) {
		return row.status
	}

	// Only a transition between COMMITTED states (active<->inactive) is a real
	// up/down event worth persisting to history and surfacing in the live feed.
	// A flip out of the non-committal 'unknown'/'pending'/'' (a fresh interface,
	// or a reconnect after a disconnect parked it 'unknown') is not a genuine
	// up/down — sync the badge only, using a feed-inert state so LiveActivityCard
	// does not inject a fake down/up pair on every agent flap.
	committed := row.status == "active" || row.status == "inactive"
	if !committed {
		g.broadcastInterfaceStatusChange(row.name, agentID, newStatus, "sync")
		logger.Info("gateway: snapshot reconcile set interface %s -> %s on agent %s (from %q, no state event)", row.name, newStatus, agentID, row.status)
		return newStatus
	}

	state := "down"
	if newStatus == "active" {
		state = "up"
	}
	g.logInterfaceStateChangeEvent(row.name, agentID, state)
	g.broadcastInterfaceStatusChange(row.name, agentID, newStatus, state)
	logger.Info("gateway: snapshot reconcile set interface %s -> %s on agent %s", row.name, newStatus, agentID)
	return newStatus
}

// reconcileSnapshotAutostart writes the agent-reported systemd is-enabled truth
// onto both the autostart and systemd_enabled columns (they track the same
// boot-autostart reality) and broadcasts the live change. The current status is
// included in the broadcast so status-only consumers (views/InterfacesView.vue)
// are not blanked by an autostart-only update.
func (g *Gateway) reconcileSnapshotAutostart(ctx context.Context, db *sql.DB, agentID string, row snapshotInterfaceRow, enabledMap map[string]bool, effectiveStatus string) {
	desired, ok := enabledMap[row.name]
	if !ok {
		return // agent did not report this interface's unit state
	}
	// Skip the write only when BOTH columns already carry the agent's truth.
	// They are checked separately on purpose: the two columns can drift apart
	// from each other, and repairing exactly that drift is why this reconcile
	// exists -- so "autostart already matches" alone is not enough to skip.
	autostartMatches := row.autostart == desired
	systemdMatches := row.systemd == desired
	if autostartMatches && systemdMatches {
		return
	}

	if _, err := db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET autostart = $1, systemd_enabled = $1, updated_at = NOW()
		WHERE interface_name = $2 AND agent_id = $3
	`, desired, row.name, agentID); err != nil {
		logger.Error("gateway: snapshot autostart update failed for %s on agent %s: %v", row.name, agentID, err)
		return
	}

	g.broadcastInterfaceAutostartChange(row.name, agentID, desired, effectiveStatus)
	logger.Info("gateway: snapshot reconcile set interface %s autostart=%v on agent %s", row.name, desired, agentID)
}

// broadcastInterfaceAutostartChange pushes a live autostart update to frontend
// clients (reuses the interface_status_update channel). Carries both autostart
// and the current status: status-only consumers set iface.status = data.status
// unconditionally, so omitting status would blank their badge.
func (g *Gateway) broadcastInterfaceAutostartChange(interfaceName, agentID string, autostart bool, status string) {
	// Derive state from the current status so the dashboard live-activity feed
	// (which keys off data.state) does not render a spurious "down" for an
	// autostart-only change.
	state := "down"
	if status == "active" {
		state = "up"
	}
	g.BroadcastToFrontendClients(map[string]interface{}{
		"type": "interface_status_update",
		"data": map[string]interface{}{
			"interface_name": interfaceName,
			"agent_id":       agentID,
			"autostart":      autostart,
			"status":         status,
			"state":          state,
			"timestamp":      time.Now().Unix(),
		},
	})
	logger.Debug("gateway: Broadcast interface %s autostart change to frontend clients", interfaceName)
}
