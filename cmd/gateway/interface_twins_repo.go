package main

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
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

// twinInfoFor returns the twin role ("" | "source" | "clone"), the
// counterpart interface id, the autosync flag, and the interface_twins
// row id for an interface. counterpart/twinID are 0 (autosync false)
// when the interface is not a twin, or is a source with multiple clones
// (per-clone toggle/unlink is then done from each clone side).
func twinInfoFor(ctx context.Context, db *sql.DB, protocol string, interfaceID int) (string, int, bool, int) {
	if db == nil || interfaceID == 0 {
		return "", 0, false, 0
	}
	var src, tid int
	var autosync bool
	if db.QueryRowContext(ctx,
		`SELECT source_interface_id, id, autosync FROM interface_twins WHERE protocol=$1 AND clone_interface_id=$2 LIMIT 1`,
		protocol, interfaceID).Scan(&src, &tid, &autosync) == nil {
		return "clone", src, autosync, tid
	}
	rows, err := db.QueryContext(ctx,
		`SELECT clone_interface_id, id, autosync FROM interface_twins WHERE protocol=$1 AND source_interface_id=$2`,
		protocol, interfaceID)
	if err != nil {
		return "", 0, false, 0
	}
	defer rows.Close()
	n, only, onlyTid := 0, 0, 0
	var onlyAuto bool
	for rows.Next() {
		var c, id int
		var a bool
		if rows.Scan(&c, &id, &a) == nil {
			n++
			only, onlyTid, onlyAuto = c, id, a
		}
	}
	if n == 1 {
		return "source", only, onlyAuto, onlyTid
	}
	if n > 1 {
		return "source", 0, false, 0
	}
	return "", 0, false, 0
}

// --- entity → interface resolvers (for peer/client/connection-level
//     guard call sites; return 0 when unknown so the guard is skipped
//     rather than wrongly blocking) ---

func resolveWGPeerInterface(ctx context.Context, db *sql.DB, peerID int) int {
	if db == nil || peerID == 0 {
		return 0
	}
	ifID, _ := repository.NewWireGuardSQL(db).GetPeerInterfaceID(ctx, peerID)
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

// deleteTwinLink removes the twin relationship row. The clone interface
// and all its entities are left intact; the clone-lock guard and the
// autosync dispatch both read this table live, so deleting the row
// immediately releases the clone (writable again) and stops sync.
func deleteTwinLink(ctx context.Context, db *sql.DB, twinID int) error {
	_, err := db.ExecContext(ctx, `DELETE FROM interface_twins WHERE id = $1`, twinID)
	return err
}

func touchTwinSyncStatus(ctx context.Context, db *sql.DB, twinID int, status, detail string) {
	_, _ = db.ExecContext(ctx, `
		UPDATE interface_twins
		SET last_sync_at = now(), last_sync_status = $1, last_sync_detail = $2
		WHERE id = $3`, status, detail, twinID)
}

// ============================================================================
// TWIN-LINK OVERVIEW (read model for the interface-list pair pill)
// ============================================================================

// TwinLinkNamed is an interface_twins row with BOTH interface names
// resolved. It is the read model behind GET /api/v1/interfaces/twins,
// the overlay the interface lists (unified + per-protocol) read to
// render the twin-pair connector — those per-protocol DTOs carry no
// twin fields of their own.
type TwinLinkNamed struct {
	TwinID              int        `json:"twin_id"`
	Protocol            string     `json:"protocol"`
	SourceInterfaceID   int        `json:"source_interface_id"`
	SourceInterfaceName string     `json:"source_interface_name"`
	CloneInterfaceID    int        `json:"clone_interface_id"`
	CloneInterfaceName  string     `json:"clone_interface_name"`
	Autosync            bool       `json:"autosync"`
	LastSyncAt          *time.Time `json:"last_sync_at,omitempty"`
	LastSyncStatus      string     `json:"last_sync_status,omitempty"`
}

// twinInterfaceName resolves an interface id to its name in the
// protocol-specific table. Returns "" when the interface is gone — the
// caller renders a placeholder rather than failing the whole list.
func twinInterfaceName(ctx context.Context, db *sql.DB, protocol string, id int) string {
	if db == nil || id == 0 {
		return ""
	}
	var table string
	switch protocol {
	case "wireguard":
		table = "wireguard_interfaces"
	case "openvpn":
		table = "openvpn_interfaces"
	case "ipsec":
		table = "ipsec_interfaces"
	default:
		return ""
	}
	// table comes from the fixed switch above — no injection surface.
	var name string
	_ = db.QueryRowContext(ctx,
		"SELECT interface_name FROM "+table+" WHERE id = $1", id).Scan(&name)
	return name
}

// listAllTwinsWithNames returns every twin link with both interface
// names resolved. Twin counts are small (one row per managed clone), so
// per-row name lookups are cheap and keep the join out of the three
// protocol-specific id namespaces a single SQL JOIN cannot span.
func listAllTwinsWithNames(ctx context.Context, db *sql.DB) ([]TwinLinkNamed, error) {
	if db == nil {
		return []TwinLinkNamed{}, nil
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, protocol, source_interface_id, clone_interface_id,
		       autosync, last_sync_at, last_sync_status
		FROM interface_twins
		ORDER BY protocol, source_interface_id, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TwinLinkNamed{}
	for rows.Next() {
		var t TwinLinkNamed
		var lastAt sql.NullTime
		var lastStatus sql.NullString
		if err := rows.Scan(&t.TwinID, &t.Protocol, &t.SourceInterfaceID,
			&t.CloneInterfaceID, &t.Autosync, &lastAt, &lastStatus); err != nil {
			continue
		}
		if lastAt.Valid {
			at := lastAt.Time
			t.LastSyncAt = &at
		}
		t.LastSyncStatus = lastStatus.String
		t.SourceInterfaceName = twinInterfaceName(ctx, db, t.Protocol, t.SourceInterfaceID)
		t.CloneInterfaceName = twinInterfaceName(ctx, db, t.Protocol, t.CloneInterfaceID)
		out = append(out, t)
	}
	return out, rows.Err()
}
