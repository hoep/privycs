package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/lib/pq"

	"github.com/hoep/privycs/pkg/logger"
)

// handleIPSecLoadedConns sets the site's IPsec interfaces to what strongSwan
// has loaded: active when loaded, inactive when not. Before, the status was
// only what the last start or stop wrote, so after a reboot the console
// showed interfaces as running that were not, and the other way round.
// Interfaces in a transition (starting, stopping) or in error are left alone.
func (g *Gateway) handleIPSecLoadedConns(agentID string, data map[string]interface{}) {
	if g.dbManager == nil {
		return
	}
	raw, _ := data["connections"].([]interface{})
	names := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok {
			names = append(names, s)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	n, err := applyIPSecLoadedConns(ctx, g.dbManager.GetDB(), agentID, names)
	if err != nil {
		logger.Warning("IPsec status of %s not updated: %v", agentID, err)
		return
	}
	if n > 0 {
		logger.Info("IPsec status of %s: %d interface(s) updated to what strongSwan has loaded", agentID, n)
	}
}

func applyIPSecLoadedConns(ctx context.Context, db *sql.DB, agentID string, loaded []string) (int64, error) {
	res, err := db.ExecContext(ctx, `
		UPDATE ipsec_interfaces
		SET status = CASE WHEN interface_name = ANY($2) THEN 'active' ELSE 'inactive' END,
		    updated_at = NOW()
		WHERE agent_id = $1
		  AND status IN ('active', 'inactive')
		  AND status <> CASE WHEN interface_name = ANY($2) THEN 'active' ELSE 'inactive' END`,
		agentID, pq.Array(loaded))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
