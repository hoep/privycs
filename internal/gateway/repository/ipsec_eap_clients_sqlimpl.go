package repository

import (
	"context"
	"database/sql"
	"errors"
)

// An EAP user and its client entry belong together by name: the site reports
// the user name as the client's identity, which the entry holds as remote ID.

func (r *IPSecSQL) AddClientsForEAPUsers(ctx context.Context, interfaceID int) (map[int]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		INSERT INTO ipsec_connections (interface_id, connection_name, device_type, remote_id)
		SELECT u.interface_id, u.username, 'mobile', u.username
		FROM ipsec_eap_users u
		WHERE u.enabled AND ($1 = 0 OR u.interface_id = $1)
		  AND NOT EXISTS (SELECT 1 FROM interface_twins t
			WHERE t.protocol = 'ipsec' AND t.clone_interface_id = u.interface_id)
		  AND NOT EXISTS (SELECT 1 FROM ipsec_connections c
			WHERE c.interface_id = u.interface_id
			  AND (LOWER(c.remote_id) = LOWER(u.username) OR LOWER(c.connection_name) = LOWER(u.username)))
		ON CONFLICT (interface_id, connection_name) DO NOTHING
		RETURNING interface_id`, interfaceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	added := map[int]int{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		added[id]++
	}
	return added, rows.Err()
}

func (r *IPSecSQL) FindClientOfEAPUser(ctx context.Context, userID int) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `
		SELECT c.id FROM ipsec_eap_users u
		JOIN ipsec_connections c ON c.interface_id = u.interface_id AND LOWER(c.remote_id) = LOWER(u.username)
		WHERE u.id = $1 AND c.remote_cert_id IS NULL
		ORDER BY c.id LIMIT 1`, userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (r *IPSecSQL) DeleteEAPUserOfClient(ctx context.Context, connID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM ipsec_eap_users u USING ipsec_connections c
		WHERE c.id = $1 AND u.interface_id = c.interface_id AND LOWER(u.username) = LOWER(c.remote_id)`, connID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
