package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// HandleRenameInterface renames a WireGuard / AmneziaWG interface.
// POST /api/v1/interfaces/{id}/rename   {"new_name": "wgNew"}
//
// The edit form's name field used to be editable, but a changed name either
// did nothing (DB-only save) or brought up a second interface while the old
// one kept running. A rename now:
//  1. checks the new name (charset, global uniqueness), that the site is
//     online, and that the interface is not part of a twin pair and not
//     monitored by Suricata;
//  2. renames it on the site (down, disable unit, move conf, up, enable),
//     with rollback there on any failure;
//  3. rewrites the interface row and every live reference by name in one
//     transaction (port forwards, Shield provider links, TCP tunnels; exit
//     assignments and provider peers are views and follow by themselves);
//  4. resynchronises network access, port forwards, TCP tunnels and the
//     Shield provider links, which carry the name in agent-side rules.
func (g *Gateway) HandleRenameInterface(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	var req struct {
		NewName string `json:"new_name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	newName := strings.TrimSpace(req.NewName)
	if err := security.ValidateInterface(newName); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface name: "+err.Error(), nil)
		return
	}

	db := g.dbManager.GetDB()
	ctx := r.Context()
	var agentID, oldName string
	if err := db.QueryRowContext(ctx,
		`SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1`, id).Scan(&agentID, &oldName); err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	} else if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load the interface", nil)
		return
	}
	if newName == oldName {
		respondWithError(w, http.StatusBadRequest, "The new name is the current name", nil)
		return
	}
	if rejectTakenInterfaceName(w, r, db, newName, "wireguard", id) {
		return
	}
	if role := twinRoleFor(ctx, db, "wireguard", id); role != "" {
		respondWithError(w, http.StatusConflict, "This interface is part of a digital twin pair ("+role+"); unlink the twin before renaming", nil)
		return
	}
	var suricataUses bool
	_ = db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM suricata_config WHERE agent_id = $1 AND interface = $2)`, agentID, oldName).Scan(&suricataUses)
	if suricataUses {
		respondWithError(w, http.StatusConflict, "Suricata monitors this interface; change Suricata's interface first", nil)
		return
	}
	if g.GetAgentByID(agentID) == nil {
		respondSiteOffline(w)
		return
	}

	if _, err := g.SendCommandAndWait(agentID, "rename_wireguard_interface", map[string]interface{}{
		"old_name": oldName, "new_name": newName,
	}, 90*time.Second); err != nil {
		logger.Error("WireGuard rename %s -> %s on %s failed: %v", oldName, newName, agentID, err)
		respondWithError(w, http.StatusBadGateway, "The site could not rename the interface: "+err.Error(), nil)
		return
	}

	if err := renameWireGuardReferences(ctx, db, id, agentID, oldName, newName); err != nil {
		logger.Error("WireGuard rename %s -> %s: site renamed, DB not updated: %v; renaming back", oldName, newName, err)
		if _, rbErr := g.SendCommandAndWait(agentID, "rename_wireguard_interface", map[string]interface{}{
			"old_name": newName, "new_name": oldName,
		}, 90*time.Second); rbErr != nil {
			logger.Error("WireGuard rename rollback %s -> %s failed: %v", newName, oldName, rbErr)
		}
		respondWithError(w, http.StatusInternalServerError, "Rename could not be stored; the site was renamed back", nil)
		return
	}

	logger.Info("WireGuard interface %d renamed %s -> %s on %s", id, oldName, newName, agentID)
	go g.resyncAfterWireGuardRename(agentID, id)

	g.respondJSON(w, map[string]interface{}{
		"success": true, "id": id, "old_name": oldName, "new_name": newName,
	})
}

// renameWireGuardReferences rewrites the interface row and the live
// references by name in one transaction. Historical rows (metrics, events)
// keep the old name; route templates are global and are not changed.
func renameWireGuardReferences(ctx context.Context, db *sql.DB, id int, agentID, oldName, newName string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmts := []struct {
		q    string
		args []interface{}
	}{
		{`UPDATE wireguard_interfaces SET interface_name = $2, updated_at = NOW() WHERE id = $1`, []interface{}{id, newName}},
		{`UPDATE agent_port_forwards SET wg_interface = $3 WHERE agent_id = $1 AND wg_interface = $2`, []interface{}{agentID, oldName, newName}},
		{`UPDATE overlay_shield_provider_links SET shield_interface_name = $2 WHERE shield_interface_type = 'wireguard' AND shield_interface_id = $1`, []interface{}{id, newName}},
		// overlay_interface_exit_assignments and overlay_provider_peers are
		// views over wireguard_interfaces and follow the new name by themselves.
		{`UPDATE tcp_tunnels SET interface_name = $3 WHERE agent_id = $1 AND interface_name = $2`, []interface{}{agentID, oldName, newName}},
	}
	for _, st := range stmts {
		if _, err := tx.ExecContext(ctx, st.q, st.args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// resyncAfterWireGuardRename pushes the state that carries the interface
// name into agent-side rules again, so nothing keeps pointing at the old name.
func (g *Gateway) resyncAfterWireGuardRename(agentID string, id int) {
	g.syncNetworkAccessToAgent(agentID)
	g.syncPortForwardsToAgent(agentID)
	g.pushTCPTunnelsToAgent(agentID)
	rows, err := g.dbManager.GetDB().Query(
		`SELECT id FROM overlay_shield_provider_links WHERE shield_interface_type = 'wireguard' AND shield_interface_id = $1 AND link_status = 'active'`, id)
	if err != nil {
		logger.Warning("WireGuard rename: Shield links not re-activated: %v", err)
		return
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var linkID int
		if rows.Scan(&linkID) == nil {
			g.activateShieldProviderLinkAsync(linkID)
		}
	}
	if err := rows.Err(); err != nil {
		logger.Warning("WireGuard rename: Shield links not re-activated: %v", err)
		return
	}
}
