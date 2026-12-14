package main

import (
	"context"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// connectTokenUserExists reports whether userID names an existing user.
func (g *Gateway) connectTokenUserExists(ctx context.Context, userID string) bool {
	ok, err := repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).UserExists(ctx, userID)
	if err != nil {
		logger.Warning("Connect token: user lookup failed: %v", err)
		return false
	}
	return ok
}

// applyConnectTokenOwner gives a freshly enrolled device the user named on
// its token (router-mode peers keep their infrastructure owner), then pushes
// the access rules: a new peer has no per-client rule on the agent until the
// next sync, and without one its traffic is not checked at all.
func (g *Gateway) applyConnectTokenOwner(ctx context.Context, peerID int, token *ConnectEnrollmentToken) {
	if token.UserID != "" && !token.RouterMode {
		if err := repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).SetPeerOwner(ctx, peerID, token.UserID); err != nil {
			logger.Warning("Connect enrollment: failed to assign peer %d to the token's user: %v", peerID, err)
		} else {
			logger.Info("Connect enrollment: peer %d belongs to user %s", peerID, token.UserID)
		}
	}
	go g.syncNetworkAccessToAllAgents()
}
