package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// A fixed exit and round robin for a single OpenVPN or IPSec device. The rule is
// stored here; moveTunnelDevices takes the turns and leaves an exit that is down.

var (
	errDeviceWithoutShield = errors.New("the device is not on a shield with VPN exits")
	errExitOfOtherSite     = errors.New("the exit belongs to another site than the client")
)

// setTunnelDeviceExit gives a device a fixed exit of its own site.
func (g *Gateway) setTunnelDeviceExit(ctx context.Context, clientType ClientType, id, exitID int) error {
	db := g.dbManager.GetDB()
	agentID, providerID, err := repository.DeviceSite(ctx, db, string(clientType), id)
	if errors.Is(err, sql.ErrNoRows) {
		return errDeviceWithoutShield
	}
	if err != nil {
		return fmt.Errorf("read the shield: %w", err)
	}
	ok, err := repository.IsSiteExit(ctx, db, exitID, agentID)
	if err != nil {
		return fmt.Errorf("read the exit: %w", err)
	}
	if !ok {
		return errExitOfOtherSite
	}
	store := repository.NewOpenVPNSQL(db).UpsertClientRoutingRuleWGExit
	if clientType == ClientTypeIPSec {
		store = repository.NewIPSecSQL(db).UpsertConnectionRoutingRuleWGExit
	}
	if err := store(ctx, providerID, id, exitID, string(RoutingPolicyManual)); err != nil {
		return fmt.Errorf("store the rule: %w", err)
	}
	// The site is told in the background, like for WireGuard.
	go g.useStoredExit(context.WithoutCancel(ctx), clientType, id)
	return nil
}

// setTunnelDeviceRoundRobin has a device take turns through the exits of a region.
func (g *Gateway) setTunnelDeviceRoundRobin(ctx context.Context, clientType ClientType, id int, region string, intervalSeconds int) error {
	db := g.dbManager.GetDB()
	_, providerID, err := repository.DeviceSite(ctx, db, string(clientType), id)
	if errors.Is(err, sql.ErrNoRows) {
		return errDeviceWithoutShield
	}
	if err != nil {
		return fmt.Errorf("read the shield: %w", err)
	}
	if err := repository.StoreTunnelRoundRobin(ctx, db, string(clientType), id, providerID, region, intervalSeconds); err != nil {
		return fmt.Errorf("store the rule: %w", err)
	}
	return nil
}

// useStoredExit has the site send a connected device through the exit in its rule.
// A device that is not connected gets it when it connects.
func (g *Gateway) useStoredExit(ctx context.Context, clientType ClientType, id int) {
	g.tunnelMoves.Lock()
	defer g.tunnelMoves.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	devices, err := repository.ListTunnelDevices(ctx, g.dbManager.GetDB())
	if err != nil {
		logger.Error("[ExitMoves] exit of %s device %d not applied: %v", clientType, id, err)
		return
	}
	for _, d := range devices {
		if d.ID == id && d.Protocol == string(clientType) && g.GetAgentByID(d.AgentID) != nil {
			g.moveTunnelDevice(ctx, d, d.ExitID, d.ExitProtocol)
		}
	}
}

// firstTurnExit returns the exit a round robin device starts with, 0 when no exit of
// the region works.
func (g *Gateway) firstTurnExit(ctx context.Context, providerID int, providerProtocol, region string) (int, string) {
	if providerProtocol == "" {
		providerProtocol = "wireguard"
	}
	exits, err := repository.ListWorkingExits(ctx, g.dbManager.GetDB(), providerID, providerProtocol)
	if err != nil {
		logger.Error("[ExitMoves] exits of provider %d not read: %v", providerID, err)
		return 0, ""
	}
	exit, _ := chooseTunnelExit(repository.TunnelDevice{Policy: "round_robin", Region: region, Index: -1, ProviderProtocol: providerProtocol}, exits, "")
	if exit == nil {
		return 0, ""
	}
	return exit.ID, providerProtocol
}

// selectIPSecExit chooses the exit of an IPSec connection. The round robin of the
// routing manager reads the rules of WireGuard devices, where the number of the
// connection belongs to somebody else.
func (g *Gateway) selectIPSecExit(ctx context.Context, connectionID int, policy RoutingPolicy, providerID, interfaceID int) (*ExitSelection, error) {
	if policy != RoutingPolicyRoundRobin {
		return NewOverlayClientRoutingManager(g).SelectExitForPeerWithPool(ctx, connectionID, policy, providerID, interfaceID, "ipsec")
	}
	var region string
	err := g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT COALESCE(round_robin_region, '') FROM peer_routing_rules WHERE ipsec_connection_id = $1 AND enabled = true`, connectionID).Scan(&region)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("read the region: %w", err)
	}
	id, protocol := g.firstTurnExit(ctx, providerID, "wireguard", exitRegion(region))
	if id == 0 {
		return nil, fmt.Errorf("no working exit in region %q", region)
	}
	return &ExitSelection{ExitPeerID: id, ExitProtocol: protocol, SelectionReason: "round robin: first turn"}, nil
}

// respondTunnelRuleError answers a request whose rule could not be stored.
func respondTunnelRuleError(w http.ResponseWriter, clientType ClientType, id int, err error) {
	switch {
	case errors.Is(err, errDeviceWithoutShield):
		respondWithError(w, http.StatusBadRequest, "The client is not on a shield with VPN exits", nil)
	case errors.Is(err, errExitOfOtherSite):
		respondWithError(w, http.StatusBadRequest, "The exit belongs to another site than the client", nil)
	default:
		logger.Error("Rule of %s client %d not stored: %v", clientType, id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to store routing rule", nil)
	}
}
