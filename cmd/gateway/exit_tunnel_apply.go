package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// exitTunnelValues are the values of a WireGuard exit that live in the config
// inside its namespace.
type exitTunnelValues struct {
	isExit      bool
	interfaceID int
	agentID     string
	peerName    string
	endpoint    string
	keepalive   int
}

// readExitTunnelValues reads a peer's endpoint and keepalive, and whether it
// is an exit (a peer of an overlay_providers interface).
func readExitTunnelValues(ctx context.Context, db *sql.DB, peerID int) (exitTunnelValues, error) {
	var v exitTunnelValues
	var role string
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(i.interface_role, ''), p.interface_id, COALESCE(i.agent_id, ''),
		       COALESCE(p.peer_name, ''), COALESCE(p.endpoint, ''), COALESCE(p.persistent_keepalive, 0)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1`, peerID).Scan(&role, &v.interfaceID, &v.agentID, &v.peerName, &v.endpoint, &v.keepalive)
	v.isExit = role == "overlay_providers"
	return v, err
}

// exitTunnelApplyResult says what happened to an exit's tunnel after an edit.
type exitTunnelApplyResult struct {
	changed bool // endpoint or keepalive changed
	applied bool // the running exit uses the new values
	message string
	err     error // the running exit could not be updated
}

// applyExitTunnelChange re-applies an exit's config from the database when
// its endpoint or keepalive changed. The tunnel restarts inside its existing
// namespace (a few seconds without the exit). An exit that is not running
// picks the values up when it starts.
func (g *Gateway) applyExitTunnelChange(ctx context.Context, db *sql.DB, peerID int, before exitTunnelValues) exitTunnelApplyResult {
	if !before.isExit {
		return exitTunnelApplyResult{}
	}
	after, err := readExitTunnelValues(ctx, db, peerID)
	if err != nil || (after.endpoint == before.endpoint && after.keepalive == before.keepalive) {
		return exitTunnelApplyResult{}
	}
	res := exitTunnelApplyResult{changed: true}
	running, err := exitTunnelOps.running(g, ctx, after)
	if err != nil {
		res.err = fmt.Errorf("site %s did not answer: %w", after.agentID, err)
		return res
	}
	if !running {
		res.message = "Exit saved; it is not running, the new endpoint and keepalive apply when it starts"
		return res
	}
	if err := exitTunnelOps.reapply(g, ctx, peerID, after); err != nil {
		res.err = err
		return res
	}
	logger.Info("Exit %s on %s: endpoint/keepalive applied (%s, %ds)", after.peerName, after.agentID, after.endpoint, after.keepalive)
	res.applied = true
	res.message = "Exit saved and applied on the site"
	return res
}

// exitTunnelOps reach the agent (variables so tests can replace them).
var exitTunnelOps = struct {
	running func(g *Gateway, ctx context.Context, v exitTunnelValues) (bool, error)
	reapply func(g *Gateway, ctx context.Context, peerID int, v exitTunnelValues) error
}{
	running: func(g *Gateway, ctx context.Context, v exitTunnelValues) (bool, error) {
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		status, err := NewOverlayNamespaceManager(g.dbManager.GetDB, g).GetNamespaceStatusViaAgent(c, v.agentID, v.peerName)
		if err != nil {
			return false, err
		}
		return status.Exists, nil
	},
	reapply: func(g *Gateway, ctx context.Context, peerID int, v exitTunnelValues) error {
		c, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		return NewOverlayNamespaceManager(g.dbManager.GetDB, g).ReapplyWireGuardConfig(c, peerID, v.interfaceID)
	},
}
