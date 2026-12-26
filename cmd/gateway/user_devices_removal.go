package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// userDevice is one VPN device of a user.
type userDevice struct {
	protocol, name string
	id             int
	clone          bool // on a digital twin, copied from its source
}

// listUserDevices returns the user's devices, those on digital twins last:
// a copy goes after its original, so the twin does not bring it back. Exits
// are infrastructure and not devices of a user.
func listUserDevices(ctx context.Context, db *sql.DB, userID string) ([]userDevice, error) {
	var devices []userDevice
	rows, err := db.QueryContext(ctx, `
		SELECT d.protocol, d.id, d.name,
		       EXISTS (SELECT 1 FROM interface_twins t WHERE t.protocol = d.protocol AND t.clone_interface_id = d.interface_id) AS clone
		FROM (
			SELECT 'wireguard' AS protocol, p.id, COALESCE(p.peer_name, '') AS name, p.interface_id, p.user_id
			FROM wireguard_peers p JOIN wireguard_interfaces i ON i.id = p.interface_id
			WHERE COALESCE(i.interface_role, '') <> 'overlay_providers'
			UNION ALL
			SELECT 'openvpn', id, client_name, interface_id, user_id FROM openvpn_clients
			UNION ALL
			SELECT 'ipsec', id, connection_name, interface_id, user_id FROM ipsec_connections
		) d
		WHERE d.user_id = $1
		ORDER BY clone, d.protocol DESC, d.id`, userID)
	err = readRows(rows, err, func() error {
		var d userDevice
		err := rows.Scan(&d.protocol, &d.id, &d.name, &d.clone)
		devices = append(devices, d)
		return err
	})
	return devices, err
}

var errDeviceStillListed = errors.New("it is still in the database")

// removeUserDevices takes all VPN devices of a user off their sites and deletes
// them. It stops at the first one that cannot be removed: a device that is
// gone from the console must not have access any more.
func (g *Gateway) removeUserDevices(ctx context.Context, userID string) error {
	db := g.dbManager.GetDB()
	// An unused enrollment token would let in a device without an owner.
	if _, err := db.ExecContext(ctx, `UPDATE connect_enrollment_tokens SET is_revoked = true WHERE user_id = $1 AND NOT is_revoked`, userID); err != nil {
		logger.Error("Enrollment tokens of user %s could not be revoked: %v", userID, err)
		return errors.New("the user's enrollment tokens could not be revoked")
	}
	ctx = WithTwinEngineWriter(ctx) // copies on digital twins go with their original
	var last userDevice
	for removed := 0; ; removed++ {
		// A device enrolled with privycs-connect has clients in several
		// protocols that go together, so the list is read again each time.
		devices, err := listUserDevices(ctx, db, userID)
		if err != nil {
			logger.Error("Devices of user %s could not be read: %v", userID, err)
			return errors.New("the user's devices could not be read")
		}
		if len(devices) == 0 {
			logger.Info("User %s: %d VPN devices removed", userID, removed)
			return nil
		}
		d := devices[0]
		if d == last {
			return fmt.Errorf("%s: %w", d.name, errDeviceStillListed)
		}
		last = d
		switch d.protocol {
		case "wireguard":
			_, err = g.bulkDeletePeer(ctx, db, d.id)
		case "openvpn":
			err = g.removeOpenVPNClient(ctx, d.id)
		default:
			err = g.removeIPSecClient(ctx, d.id)
		}
		if err != nil {
			logger.Error("User %s: %s device %d (%s) not removed: %v", userID, d.protocol, d.id, d.name, err)
			return fmt.Errorf("%s: %w", d.name, err)
		}
	}
}
