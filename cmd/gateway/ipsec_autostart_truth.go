package main

import (
	"context"
	"database/sql"
	"errors"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ipsecAutostartTruthKey marks, in system_config, that existing IPsec rows
// were set to what their sites actually do.
const ipsecAutostartTruthKey = "ipsec_autostart_truth_applied"

// applyIPSecAutostartTruthOnce sets autostart on for every IPsec interface,
// once. Up to 0.9.5.209 strongSwan loaded every interface at boot whatever
// the row said, and from 0.9.5.210 a site starts every interface that is not
// on its autostart off list; existing interfaces are on no list, so they
// start with the system and the rows are corrected to say so. Later changes
// go through the site and are left alone.
func applyIPSecAutostartTruthOnce(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return nil
	}
	kv := repository.NewSystemConfigKVSQL(db)
	var done string
	err := kv.GetValueRow(ctx, ipsecAutostartTruthKey).Scan(&done)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	res, err := db.ExecContext(ctx, `UPDATE ipsec_interfaces SET autostart = true, updated_at = NOW() WHERE NOT COALESCE(autostart, false)`)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		logger.Info("IPsec autostart: %d interface(s) shown as off now say on, as their sites start them at boot", n)
	}
	return kv.UpsertValue(ctx, ipsecAutostartTruthKey, "1")
}
