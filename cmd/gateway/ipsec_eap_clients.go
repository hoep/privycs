package main

import (
	"context"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ensureEAPClients gives every EAP user of the interface (0: of all
// interfaces) a client entry. Without one the site accepts the device, but it
// is listed nowhere and gets no exit on a shield. Clones of a twin are left
// out: they receive the entry from their source interface.
func (g *Gateway) ensureEAPClients(ctx context.Context, interfaceID int) {
	added, err := repository.NewIPSecSQL(g.dbManager.GetDB()).AddClientsForEAPUsers(ctx, interfaceID)
	if err != nil {
		logger.Error("IPSec: client entries for EAP users: %v", err)
		return
	}
	for iface, count := range added {
		logger.Info("IPSec interface %d: %d EAP user(s) got a client entry", iface, count)
	}
}

// applyEAPUserChange loads the EAP users into strongSwan. Until now a new user
// could not sign in, and a deleted one still could, until the next restart of
// the interface.
func (g *Gateway) applyEAPUserChange(ctx context.Context, interfaceID int) error {
	policy, err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetInterfacePPKPolicy(ctx, interfaceID)
	if err != nil {
		return err
	}
	_, err = g.redeployIfRunning(ctx, interfaceID, policy.IsRunning)
	return err
}

// removeEAPUserOfClient deletes the user name and password a client signs in
// with, so that a deleted client cannot come back with them.
func (g *Gateway) removeEAPUserOfClient(ctx context.Context, s *ipsecClientSession) error {
	deleted, err := repository.NewIPSecSQL(g.dbManager.GetDB()).DeleteEAPUserOfClient(ctx, s.connID)
	if err != nil || deleted == 0 {
		return err
	}
	if g.GetAgentByID(s.agentID) == nil {
		logger.Warning("IPSec client %d: %s forgets its password when the interface is deployed again", s.connID, s.agentID)
		return nil
	}
	return g.applyEAPUserChange(ctx, s.interfaceID)
}
