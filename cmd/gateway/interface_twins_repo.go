package main

import (
	"context"
	"database/sql"
	"net/http"
)

// ============================================================================
// INTERFACE DIGITAL-TWIN REPO + CLONE LOCK GUARD
// ============================================================================
//
// A managed digital-twin clone is READ-ONLY: every mutating handler
// across all protocols calls enforceNotManagedTwinClone() right after it
// has resolved the interface id. The only legitimate writer of a clone
// is the autosync engine itself, which runs with a context carrying the
// engine-writer flag so the guard lets it through.

type twinCtxKey struct{}

// WithTwinEngineWriter marks a context as the autosync engine so the
// clone-lock guard does not reject the engine's own writes.
func WithTwinEngineWriter(ctx context.Context) context.Context {
	return context.WithValue(ctx, twinCtxKey{}, true)
}

func isTwinEngineWriter(ctx context.Context) bool {
	v, _ := ctx.Value(twinCtxKey{}).(bool)
	return v
}

// TwinLink is one row of interface_twins.
type TwinLink struct {
	ID                int
	SourceInterfaceID int
	CloneInterfaceID  int
	Protocol          string
	Autosync          bool
	LastSyncAt        sql.NullTime
	LastSyncStatus    sql.NullString
	LastSyncDetail    sql.NullString
}

// isManagedTwinClone reports whether (protocol, interfaceID) is the
// clone side of a twin link. protocol disambiguates the per-protocol id
// namespaces (wireguard/openvpn/ipsec interface tables).
func isManagedTwinClone(ctx context.Context, db *sql.DB, protocol string, interfaceID int) bool {
	if db == nil || interfaceID == 0 {
		return false
	}
	var one int
	err := db.QueryRowContext(ctx,
		`SELECT 1 FROM interface_twins WHERE protocol = $1 AND clone_interface_id = $2 LIMIT 1`,
		protocol, interfaceID).Scan(&one)
	return err == nil
}

// enforceNotManagedTwinClone is the guard call. Returns true if the
// caller may proceed; returns false AND writes a 409 if the interface
// is a managed clone and the context is not the autosync engine.
func (g *Gateway) enforceNotManagedTwinClone(ctx context.Context, w http.ResponseWriter, protocol string, interfaceID int) bool {
	if isTwinEngineWriter(ctx) {
		return true // the autosync engine is the only legitimate clone writer
	}
	if g.dbManager == nil {
		return true
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return true
	}
	if isManagedTwinClone(ctx, db, protocol, interfaceID) {
		respondWithError(w, http.StatusConflict,
			"managed digital-twin clone is read-only — edit the source interface", nil)
		return false
	}
	// Allowed source-side mutation: if this interface is an autosync
	// twin source, schedule a debounced add/update reconcile. Central
	// wiring point — every mutating handler already calls this guard
	// with (protocol, interfaceID). Pre-mutation is fine: the 10s
	// debounce fires after commit; a failed mutation makes the
	// idempotent reconcile a near no-op; non-twin interfaces no-op.
	g.propagateToTwins(ctx, protocol, interfaceID)
	return true
}

// twinRoleFor returns "clone", "source" or "" for an interface — used by
// the interface-list DTOs (Phase 3) and is cheap (two indexed lookups).
func twinRoleFor(ctx context.Context, db *sql.DB, protocol string, interfaceID int) string {
	if db == nil || interfaceID == 0 {
		return ""
	}
	var one int
	if db.QueryRowContext(ctx,
		`SELECT 1 FROM interface_twins WHERE protocol=$1 AND clone_interface_id=$2 LIMIT 1`,
		protocol, interfaceID).Scan(&one) == nil {
		return "clone"
	}
	if db.QueryRowContext(ctx,
		`SELECT 1 FROM interface_twins WHERE protocol=$1 AND source_interface_id=$2 LIMIT 1`,
		protocol, interfaceID).Scan(&one) == nil {
		return "source"
	}
	return ""
}

// twinInfoFor returns the twin role ("" | "source" | "clone") and the
// counterpart interface id for an interface. counterpart is 0 when the
// interface is not a twin, or is a source with multiple clones.
func twinInfoFor(ctx context.Context, db *sql.DB, protocol string, interfaceID int) (string, int) {
	if db == nil || interfaceID == 0 {
		return "", 0
	}
	var src int
	if db.QueryRowContext(ctx,
		`SELECT source_interface_id FROM interface_twins WHERE protocol=$1 AND clone_interface_id=$2 LIMIT 1`,
		protocol, interfaceID).Scan(&src) == nil {
		return "clone", src
	}
	rows, err := db.QueryContext(ctx,
		`SELECT clone_interface_id FROM interface_twins WHERE protocol=$1 AND source_interface_id=$2`,
		protocol, interfaceID)
	if err != nil {
		return "", 0
	}
	defer rows.Close()
	n, only := 0, 0
	for rows.Next() {
		var c int
		if rows.Scan(&c) == nil {
			n++
			only = c
		}
	}
	if n == 1 {
		return "source", only
	}
	if n > 1 {
		return "source", 0
	}
	return "", 0
}

// --- entity → interface resolvers (for peer/client/connection-level
//     guard call sites; return 0 when unknown so the guard is skipped
//     rather than wrongly blocking) ---

func resolveWGPeerInterface(ctx context.Context, db *sql.DB, peerID int) int {
	if db == nil || peerID == 0 {
		return 0
	}
	var ifID int
	_ = db.QueryRowContext(ctx, `SELECT interface_id FROM wireguard_peers WHERE id = $1`, peerID).Scan(&ifID)
	return ifID
}

func resolveOVPNClientInterface(ctx context.Context, db *sql.DB, clientID int) int {
	if db == nil || clientID == 0 {
		return 0
	}
	var ifID int
	_ = db.QueryRowContext(ctx, `SELECT interface_id FROM openvpn_clients WHERE id = $1`, clientID).Scan(&ifID)
	return ifID
}

func resolveIPSecConnInterface(ctx context.Context, db *sql.DB, connID int) int {
	if db == nil || connID == 0 {
		return 0
	}
	var ifID int
	_ = db.QueryRowContext(ctx, `SELECT interface_id FROM ipsec_connections WHERE id = $1`, connID).Scan(&ifID)
	return ifID
}

// --- CRUD ---

func createTwinLink(ctx context.Context, db *sql.DB, sourceID, cloneID int, protocol string, autosync bool) (int, error) {
	var id int
	err := db.QueryRowContext(ctx, `
		INSERT INTO interface_twins (source_interface_id, clone_interface_id, protocol, autosync)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (protocol, clone_interface_id)
		DO UPDATE SET source_interface_id = EXCLUDED.source_interface_id,
		              autosync = EXCLUDED.autosync
		RETURNING id`,
		sourceID, cloneID, protocol, autosync).Scan(&id)
	return id, err
}

func listTwinsBySource(ctx context.Context, db *sql.DB, protocol string, sourceID int) ([]TwinLink, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, source_interface_id, clone_interface_id, protocol, autosync,
		       last_sync_at, last_sync_status, last_sync_detail
		FROM interface_twins WHERE protocol = $1 AND source_interface_id = $2`,
		protocol, sourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TwinLink
	for rows.Next() {
		var t TwinLink
		if err := rows.Scan(&t.ID, &t.SourceInterfaceID, &t.CloneInterfaceID, &t.Protocol,
			&t.Autosync, &t.LastSyncAt, &t.LastSyncStatus, &t.LastSyncDetail); err != nil {
			continue
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// listAllAutosyncTwins returns every autosync-enabled twin across all
// protocols, oldest-synced first so the backstop reconciles the most
// stale links earliest within its per-tick cap.
func listAllAutosyncTwins(ctx context.Context, db *sql.DB) ([]TwinLink, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, source_interface_id, clone_interface_id, protocol, autosync,
		       last_sync_at, last_sync_status, last_sync_detail
		FROM interface_twins
		WHERE autosync = true
		ORDER BY last_sync_at ASC NULLS FIRST`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TwinLink
	for rows.Next() {
		var t TwinLink
		if err := rows.Scan(&t.ID, &t.SourceInterfaceID, &t.CloneInterfaceID, &t.Protocol,
			&t.Autosync, &t.LastSyncAt, &t.LastSyncStatus, &t.LastSyncDetail); err != nil {
			continue
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func getTwinByClone(ctx context.Context, db *sql.DB, protocol string, cloneID int) (*TwinLink, error) {
	var t TwinLink
	err := db.QueryRowContext(ctx, `
		SELECT id, source_interface_id, clone_interface_id, protocol, autosync,
		       last_sync_at, last_sync_status, last_sync_detail
		FROM interface_twins WHERE protocol = $1 AND clone_interface_id = $2`,
		protocol, cloneID).Scan(&t.ID, &t.SourceInterfaceID, &t.CloneInterfaceID, &t.Protocol,
		&t.Autosync, &t.LastSyncAt, &t.LastSyncStatus, &t.LastSyncDetail)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func setTwinAutosync(ctx context.Context, db *sql.DB, twinID int, autosync bool) error {
	_, err := db.ExecContext(ctx,
		`UPDATE interface_twins SET autosync = $1 WHERE id = $2`, autosync, twinID)
	return err
}

func touchTwinSyncStatus(ctx context.Context, db *sql.DB, twinID int, status, detail string) {
	_, _ = db.ExecContext(ctx, `
		UPDATE interface_twins
		SET last_sync_at = now(), last_sync_status = $1, last_sync_detail = $2
		WHERE id = $3`, status, detail, twinID)
}
