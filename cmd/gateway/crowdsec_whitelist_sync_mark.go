package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Per-entry sync status for crowdsec_whitelist.
//
// Every entry is created as 'pending', and until now nothing ever promoted it
// after a sync the agent confirmed: only entries merged back FROM an agent's file
// were stored as 'synced'. The column therefore recorded where an entry came
// from, not whether it reached the device, and an operator reading it saw
// 'pending' on whitelists that had long been in effect.
//
// The gateway now stamps each sync it dispatches with its own clock, the agent
// echoes that sync_id in whitelist_sync_response (it always has), and a confirmed
// sync promotes exactly the entries that existed when it was sent.

// whitelistSyncIDPrefix marks a sync_id minted by the gateway. Agents mint their
// own ids ("sync-<nanos>") when the command carries none; those use the agent's
// clock, so they are never trusted as a cutoff.
const whitelistSyncIDPrefix = "gw-"

// newWhitelistSyncID returns a sync_id that encodes the dispatch time.
func newWhitelistSyncID(now time.Time) string {
	return whitelistSyncIDPrefix + strconv.FormatInt(now.UnixNano(), 10)
}

// whitelistSyncDispatchTime recovers the dispatch time from a gateway-minted
// sync_id. ok is false for agent-minted or malformed ids.
func whitelistSyncDispatchTime(syncID string) (time.Time, bool) {
	raw, found := strings.CutPrefix(syncID, whitelistSyncIDPrefix)
	if !found {
		return time.Time{}, false
	}
	nanos, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || nanos <= 0 {
		return time.Time{}, false
	}
	return time.Unix(0, nanos), true
}

// markWhitelistEntriesSynced promotes the agent's entries that existed at asOf.
func (g *Gateway) markWhitelistEntriesSynced(agentID string, asOf time.Time) {
	if g.dbManager == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	marked, err := repo.MarkEntriesSynced(ctx, agentID, asOf)
	if err != nil {
		logger.Error("Failed to mark whitelist entries synced for agent %s: %v", agentID, err)
		return
	}
	if marked > 0 {
		logger.Info("[WHITELIST] %d entries of agent %s confirmed applied", marked, agentID)
	}
}

// recordLocalWhitelistSync records the outcome of the system agent's local
// whitelist apply. That path writes the parser file directly on the gateway host
// and never produces a whitelist_sync_response, so crowdsec_whitelist_sync kept
// the date of the last remote-style sync and the entries stayed 'pending'.
//
// writeErr is the parser write failure, if any. reloaded reports whether CrowdSec
// was reloaded (or did not need to be because the file was already current); a
// parser written without a reload is not in effect and is recorded as failed.
func (g *Gateway) recordLocalWhitelistSync(agentID string, asOf time.Time, entries int, writeErr error, reloaded bool) {
	if g == nil {
		return
	}

	applied := writeErr == nil && reloaded
	errMsg := ""
	switch {
	case writeErr != nil:
		errMsg = fmt.Sprintf("writing the local parser file failed: %v", writeErr)
	case !reloaded:
		errMsg = "the parser file was written but CrowdSec was not reloaded, so the whitelist is NOT in effect"
	}

	g.persistWhitelistSyncStatus(agentID, applied, entries, applied, errMsg)
	if applied {
		g.markWhitelistEntriesSynced(agentID, asOf)
	}
}
