package repository

import (
	"context"
	"fmt"
)

// OpenVPNClientAddress is a client with its fixed addresses, "" for none.
type OpenVPNClientAddress struct {
	ID         int
	Name       string
	IPv4, IPv6 string
}

// ListClientAddresses lists the clients of an OpenVPN interface, also blocked
// ones: they get their address back when they are unblocked.
func (r *OpenVPNSQL) ListClientAddresses(ctx context.Context, interfaceID int) ([]OpenVPNClientAddress, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, client_name, COALESCE(host(assigned_ip), ''), COALESCE(host(assigned_ip_ipv6), '')
		FROM openvpn_clients WHERE interface_id = $1 ORDER BY id`, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("client addresses of interface %d: %w", interfaceID, err)
	}
	defer func() { _ = rows.Close() }()
	var list []OpenVPNClientAddress
	for rows.Next() {
		var c OpenVPNClientAddress
		if err := rows.Scan(&c.ID, &c.Name, &c.IPv4, &c.IPv6); err != nil {
			return nil, fmt.Errorf("client addresses of interface %d: %w", interfaceID, err)
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// MoveClientAddresses stores new fixed addresses, all or none.
func (r *OpenVPNSQL) MoveClientAddresses(ctx context.Context, moves []OpenVPNClientAddress) error {
	if len(moves) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, m := range moves {
		if _, err := tx.ExecContext(ctx, `
			UPDATE openvpn_clients SET assigned_ip = NULLIF($2, '')::inet, assigned_ip_ipv6 = NULLIF($3, '')::inet, updated_at = NOW()
			WHERE id = $1`, m.ID, m.IPv4, m.IPv6); err != nil {
			return fmt.Errorf("client %s: %w", m.Name, err)
		}
	}
	return tx.Commit()
}
