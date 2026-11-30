package repository

import (
	"context"
	"database/sql"
)

// MarkPeerEndpointConflict stamps endpoint_conflict_at on the peer identified
// by agent + interface + public key (a key alone is not unique: twins and
// shared keys exist across interfaces). Returns the peer id and name, or
// sql.ErrNoRows when no such peer exists.
func (r *WireGuardSQL) MarkPeerEndpointConflict(ctx context.Context, agentID, interfaceName, publicKey string) (int64, string, error) {
	var id int64
	var name sql.NullString
	err := r.db.QueryRowContext(ctx, `
		UPDATE wireguard_peers p SET endpoint_conflict_at = NOW()
		FROM wireguard_interfaces i
		WHERE p.interface_id = i.id
		  AND i.agent_id = $1 AND i.interface_name = $2 AND p.public_key = $3
		RETURNING p.id, p.peer_name`, agentID, interfaceName, publicKey).Scan(&id, &name)
	return id, name.String, err
}

// ListRecentEndpointConflicts returns peer id -> endpoint_conflict_at for
// conflicts seen within the last sinceHours hours.
func (r *WireGuardSQL) ListRecentEndpointConflicts(ctx context.Context, sinceHours int) (map[int]sql.NullTime, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, endpoint_conflict_at FROM wireguard_peers
		WHERE endpoint_conflict_at > NOW() - make_interval(hours => $1)`, sinceHours)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make(map[int]sql.NullTime)
	for rows.Next() {
		var id int
		var at sql.NullTime
		if err := rows.Scan(&id, &at); err != nil {
			return nil, err
		}
		out[id] = at
	}
	return out, rows.Err()
}
