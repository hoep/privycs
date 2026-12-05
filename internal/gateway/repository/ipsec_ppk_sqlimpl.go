package repository

import (
	"context"
	"fmt"
)

// IPSec post-quantum preshared keys (RFC 8784), one per client.
// Migration 20261205120000_ipsec_per_client_ppk adds the columns.

// IPSecPPKPolicy is an interface's PPK setting plus whether it runs.
type IPSecPPKPolicy struct {
	PQSafe    bool // PPKs are handed out and loaded
	Required  bool // a client without a PPK is refused
	IsRunning bool
}

// StoredIPSecPPK is one client's PPK as stored (secret still sealed).
type StoredIPSecPPK struct {
	ConnectionID    int
	PPKID           string
	SecretEncrypted string
}

// GetInterfacePPKPolicy reads the PPK setting of an interface.
func (r *IPSecSQL) GetInterfacePPKPolicy(ctx context.Context, interfaceID int) (IPSecPPKPolicy, error) {
	var p IPSecPPKPolicy
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(pq_safe, false), COALESCE(ppk_required, false), COALESCE(is_running, false)
		FROM ipsec_interfaces WHERE id = $1`, interfaceID).Scan(&p.PQSafe, &p.Required, &p.IsRunning)
	return p, err
}

// SetInterfacePPKPolicy stores the PPK setting of an interface.
func (r *IPSecSQL) SetInterfacePPKPolicy(ctx context.Context, interfaceID int, pqSafe, required bool) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_interfaces SET pq_safe = $2, ppk_required = $3, updated_at = now()
		WHERE id = $1`, interfaceID, pqSafe, required)
	if err != nil {
		return err
	}
	return expectOneRow(res.RowsAffected())
}

// ListConnectionsWithoutPPK returns the clients of an interface that have no
// PPK yet.
func (r *IPSecSQL) ListConnectionsWithoutPPK(ctx context.Context, interfaceID int) ([]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id FROM ipsec_connections
		WHERE interface_id = $1 AND (ppk_id IS NULL OR ppk_secret_encrypted IS NULL)
		ORDER BY id`, interfaceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// SetConnectionPPK stores a client's PPK (secret already sealed).
func (r *IPSecSQL) SetConnectionPPK(ctx context.Context, connectionID int, ppkID, secretEncrypted string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections SET ppk_id = $2, ppk_secret_encrypted = $3, updated_at = now()
		WHERE id = $1`, connectionID, ppkID, secretEncrypted)
	if err != nil {
		return err
	}
	return expectOneRow(res.RowsAffected())
}

// ListInterfacePPKs returns the PPKs of all clients of an interface.
func (r *IPSecSQL) ListInterfacePPKs(ctx context.Context, interfaceID int) ([]StoredIPSecPPK, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, ppk_id, ppk_secret_encrypted FROM ipsec_connections
		WHERE interface_id = $1 AND ppk_id IS NOT NULL AND ppk_secret_encrypted IS NOT NULL
		ORDER BY id`, interfaceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []StoredIPSecPPK
	for rows.Next() {
		var p StoredIPSecPPK
		if err := rows.Scan(&p.ConnectionID, &p.PPKID, &p.SecretEncrypted); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CountInterfacePPKs returns how many clients an interface has and how many
// of them have a PPK.
func (r *IPSecSQL) CountInterfacePPKs(ctx context.Context, interfaceID int) (total, withPPK int, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE ppk_id IS NOT NULL AND ppk_secret_encrypted IS NOT NULL)
		FROM ipsec_connections WHERE interface_id = $1`, interfaceID).Scan(&total, &withPPK)
	return total, withPPK, err
}

// CopyConnectionPPK copies a client's PPK onto its clone (sealed value as is;
// a source without a PPK clears the clone's).
func (r *IPSecSQL) CopyConnectionPPK(ctx context.Context, dstConnectionID, srcConnectionID int) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections AS c
		SET ppk_id = s.ppk_id, ppk_secret_encrypted = s.ppk_secret_encrypted
		FROM ipsec_connections AS s
		WHERE c.id = $1 AND s.id = $2`, dstConnectionID, srcConnectionID)
	if err != nil {
		return err
	}
	return expectOneRow(res.RowsAffected())
}

func expectOneRow(n int64, err error) error {
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("expected 1 row updated, got %d", n)
	}
	return nil
}
