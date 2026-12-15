package repository

import (
	"context"
	"database/sql"
)

// DeleteTwinLinks removes the digital-twin links of a deleted interface, as
// source or as clone. interface_twins references interfaces of three
// protocols and has no foreign key, so nothing removed the links: a deleted
// clone stayed counted ("2 clones"), autosync kept syncing it and failed, and
// the interface list could not group the remaining twin under its source.
// Best effort: called after the interface row is gone, a failure leaves the
// link as before.
func DeleteTwinLinks(ctx context.Context, db *sql.DB, protocol string, ifaceID int) {
	if db == nil {
		return
	}
	_, _ = db.ExecContext(ctx,
		`DELETE FROM interface_twins WHERE protocol = $1 AND (source_interface_id = $2 OR clone_interface_id = $2)`,
		protocol, ifaceID)
}
