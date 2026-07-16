package main

import "database/sql"

// ============================================================================
// TRACKED COMMAND COMPLETION FAN-OUT
// ============================================================================
//
// CommandTracker takes exactly ONE completion hook. Every tracked command type
// whose database state used to be finalized by a legacy requestID-keyed response
// handler needs its own finalizer, so this is the single hook that is installed
// and it fans out to them.
//
// WHY A FAN-OUT INSTEAD OF ONE BIG FUNCTION: each finalizer belongs next to the
// dispatch site whose state it completes -- finalizeTrackedPeerRemove lives with
// the peer-delete handler it finishes, finalizeTrackedInterfaceControl with the
// interface-control handlers. Keeping the fan-out separate lets each finalizer
// stay where its context is, while making the set of them enumerable in one
// place.
//
// EVERY finalizer here MUST no-op on a command type it does not own. They are all
// called for every completed command, so a finalizer that acts on the wrong type
// would corrupt unrelated state. Each one guards on cmd.CommandType first.

// finalizeTrackedCommand is the CommandTracker completion hook. It runs after a
// tracked command reaches a terminal state (success OR failure) and dispatches to
// each per-type finalizer.
//
// A timeout does NOT flow through here (see CommandTracker.handleTimeout), which
// is deliberate: leaving state untouched on timeout is what lets a fenced DLQ
// retry safely replay the command.
func (g *Gateway) finalizeTrackedCommand(cmd *Command) {
	if cmd == nil {
		return
	}

	// peer.remove: PHASE 2 of the two-phase peer delete (peers_api.go).
	g.finalizeTrackedPeerRemove(cmd)

	// peer.add: revert the optimistic in_config_file flag when the agent reports
	// the peer was NOT added (interfaces_peers_api.go).
	g.finalizeTrackedPeerAdd(cmd)

	// interface.start / .stop / .restart: write the interface status the legacy
	// handleInterfaceCommandResponse used to write (interfaces_control.go).
	g.finalizeTrackedInterfaceControl(cmd)

	// openvpn.start / .stop / .restart: correct the optimistically-written
	// openvpn_interfaces.status when the agent reports failure
	// (openvpn_interfaces_control.go).
	g.finalizeTrackedOpenVPNControl(cmd)

	// overlay.namespace.delete / .rename: finalize the peer row the legacy
	// handlePeerCommandResponse used to finalize (peers_api.go / peers_rename_api.go).
	g.finalizeTrackedOverlayNamespace(cmd)
}

// finalizerDB returns the database handle a completion hook should use, or nil
// when the gateway has none. Every finalizer runs on the tracker's completion
// path, which is live long before/after any single request, so each one must
// tolerate a gateway that was constructed without a database (as the httptest
// fixtures are) rather than nil-panic the tracker goroutine.
func (g *Gateway) finalizerDB() *sql.DB {
	if g == nil || g.dbManager == nil {
		return nil
	}
	return g.dbManager.GetDB()
}
