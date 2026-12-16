package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/lib/pq"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Site-to-site tunnels must come back after a reboot of either site.
//
// The wizard built its interfaces with Autostart: true, but its own deploy path
// (deployInterface) neither stored the flag nor enabled wg-quick@ on the site,
// so every tunnel stayed down after a reboot until someone started it. New
// tunnels are now enabled when they are deployed; the ones that already exist
// are enabled once, when their site next connects.

// s2sAutostartRepairKey holds, in system_config, the JSON list of S2S
// interface ids still to be enabled. It is filled once from the interfaces
// that had autostart off when this version first ran and is never refilled,
// so a tunnel whose autostart an operator turns off later stays off.
const s2sAutostartRepairKey = "s2s_autostart_repair_pending"

var s2sAutostartRepairMu sync.Mutex

// setWGAutostartState persists a WireGuard interface's autostart state.
type setWGAutostartState func(ctx context.Context, ifaceID int, autostart, systemdEnabled bool) error

// enableWGAutostart enables a WireGuard interface's unit for boot on its site
// and records that in the database. The site is asked first: the snapshot
// reconciler writes the site's reported state back into the row, so a row
// changed without the site would flip back within a heartbeat.
func enableWGAutostart(ctx context.Context, send agentCommandFunc, setState setWGAutostartState,
	agentID string, ifaceID int, name string, obfuscated bool) error {
	if _, err := send(agentID, "set_interface_autostart", map[string]interface{}{
		"interface_name":      name,
		"autostart":           true,
		"obfuscation_enabled": obfuscated,
	}, 30*time.Second); err != nil {
		return fmt.Errorf("enable %s at boot on %s: %w", name, agentID, err)
	}
	if err := setState(ctx, ifaceID, true, true); err != nil {
		return fmt.Errorf("%s is enabled at boot, but that was not saved: %w", name, err)
	}
	return nil
}

// enableNewS2SInterfaceAutostart is called after a site-to-site interface was
// deployed. A failure leaves a working tunnel that will not come back after a
// reboot, so it is logged rather than failing the link.
func (g *Gateway) enableNewS2SInterfaceAutostart(ctx context.Context, agentID string, ifaceID int, name string, obfuscated bool) {
	setState := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetInterfaceAutostartState
	if err := enableWGAutostart(ctx, g.SendCommandAndWait, setState, agentID, ifaceID, name, obfuscated); err != nil {
		logger.Warning("Site-to-site %s: %v; it will not start after a reboot until autostart is turned on", name, err)
	}
}

// repairS2SAutostartOnAgentConnect enables autostart for this site's S2S
// interfaces that are still on the repair list.
func (g *Gateway) repairS2SAutostartOnAgentConnect(agentID string) {
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	setState := repository.NewWireGuardSQL(db).SetInterfaceAutostartState
	if err := repairS2SAutostart(ctx, db, g.SendCommandAndWait, setState, agentID); err != nil {
		logger.Warning("Site-to-site autostart repair for %s: %v", agentID, err)
	}
}

type s2sRepairTarget struct {
	id         int
	name       string
	obfuscated bool
}

// repairS2SAutostart works through the repair list for one site. Ids of
// interfaces that no longer exist are dropped; an id whose command fails stays
// on the list for the next connect.
func repairS2SAutostart(ctx context.Context, db *sql.DB, send agentCommandFunc, setState setWGAutostartState, agentID string) error {
	s2sAutostartRepairMu.Lock()
	defer s2sAutostartRepairMu.Unlock()

	kv := repository.NewSystemConfigKVSQL(db)
	pending, err := loadOrSeedS2SAutostartPending(ctx, db, kv)
	if err != nil || len(pending) == 0 {
		return err
	}

	existing := map[int]bool{}
	var targets []s2sRepairTarget
	rows, err := db.QueryContext(ctx, `
		SELECT id, agent_id, interface_name, COALESCE(obfuscation_enabled, false)
		FROM wireguard_interfaces WHERE id = ANY($1)`, pq.Array(pending))
	if err != nil {
		return fmt.Errorf("read interfaces: %w", err)
	}
	for rows.Next() {
		var t s2sRepairTarget
		var owner string
		if err := rows.Scan(&t.id, &owner, &t.name, &t.obfuscated); err != nil {
			_ = rows.Close()
			return fmt.Errorf("read interfaces: %w", err)
		}
		existing[t.id] = true
		if owner == agentID {
			targets = append(targets, t)
		}
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read interfaces: %w", err)
	}

	done := map[int]bool{}
	for _, t := range targets {
		if err := enableWGAutostart(ctx, send, setState, agentID, t.id, t.name, t.obfuscated); err != nil {
			logger.Warning("Site-to-site autostart repair: %v", err)
			continue
		}
		done[t.id] = true
		logger.Info("Site-to-site %s on %s now starts at boot", t.name, agentID)
	}

	remaining := []int{}
	for _, id := range pending {
		if existing[id] && !done[id] {
			remaining = append(remaining, id)
		}
	}
	if len(remaining) == len(pending) {
		return nil
	}
	return saveS2SAutostartPending(ctx, kv, remaining)
}

// loadOrSeedS2SAutostartPending returns the repair list, creating it on the
// first call: the interfaces of site-to-site links that have autostart off.
func loadOrSeedS2SAutostartPending(ctx context.Context, db *sql.DB, kv *repository.SystemConfigKVSQL) ([]int, error) {
	var raw string
	err := kv.GetValueRow(ctx, s2sAutostartRepairKey).Scan(&raw)
	if err == nil {
		var ids []int
		if jerr := json.Unmarshal([]byte(raw), &ids); jerr != nil {
			return nil, fmt.Errorf("repair list is not valid: %w", jerr)
		}
		return ids, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("read repair list: %w", err)
	}

	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT wi.id
		FROM site_to_site_links l
		JOIN wireguard_interfaces wi ON wi.id IN (l.site_a_interface_id, l.site_b_interface_id)
		WHERE l.status <> 'deleted' AND NOT COALESCE(wi.autostart, false)
		ORDER BY wi.id`)
	if err != nil {
		return nil, fmt.Errorf("find site-to-site interfaces: %w", err)
	}
	ids := []int{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("find site-to-site interfaces: %w", err)
		}
		ids = append(ids, id)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("find site-to-site interfaces: %w", err)
	}
	if err := saveS2SAutostartPending(ctx, kv, ids); err != nil {
		return nil, err
	}
	logger.Info("Site-to-site autostart repair: %d interface(s) to enable", len(ids))
	return ids, nil
}

func saveS2SAutostartPending(ctx context.Context, kv *repository.SystemConfigKVSQL, ids []int) error {
	raw, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	if err := kv.UpsertValue(ctx, s2sAutostartRepairKey, string(raw)); err != nil {
		return fmt.Errorf("save repair list: %w", err)
	}
	return nil
}
