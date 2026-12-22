package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// A link is deployed one site after the other. When the second site fails,
// the first one already runs a tunnel to a peer that never comes up: on
// create a dead interface (its id was not stored on the link, so a later
// delete had to guess its name), on edit a configuration that no longer
// matches the other site. The helpers below undo the first site.

// removeFailedLinkSide removes a tunnel end that a failed create left behind,
// on the agent and in the database. The interface id is used when known, else
// the row is looked up by name.
func (h *SiteToSiteWizardHandler) removeFailedLinkSide(ctx context.Context, agent *AgentConnection, agentID, ifaceName string, ifaceID int) error {
	if strings.TrimSpace(agentID) == "" || ifaceName == "" {
		return nil
	}
	if agent == nil {
		return fmt.Errorf("site %s is offline", agentID)
	}
	if err := h.deleteInterfaceOnAgent(agent, ifaceName); err != nil {
		return err
	}
	wgRepo := repository.NewWireGuardSQL(h.gateway.connectionPool.GetDB())
	if ifaceID <= 0 {
		if id, err := wgRepo.GetInterfaceIDByNameAndAgent(ctx, ifaceName, agentID); err == nil {
			ifaceID = id
		}
	}
	if ifaceID > 0 {
		_ = wgRepo.DeletePeersByInterfaceID(ctx, ifaceID)
		_ = wgRepo.DeleteInterface(ctx, ifaceID)
	}
	return nil
}

// rollbackFailedCreate undoes the ends of a link whose create failed and sets
// the link status. firstDone is the end that deployed (removal required), the
// failed end is cleaned up as far as it got (best effort).
func (h *SiteToSiteWizardHandler) rollbackFailedCreate(ctx context.Context, linkID, failure string, firstDone, failed s2sCreatedEnd) {
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())

	if failed.agentID != "" && failed.agent != nil {
		if err := h.removeFailedLinkSide(ctx, failed.agent, failed.agentID, failed.ifaceName, failed.ifaceID); err != nil {
			logger.Info("[S2S] Link %s: cleanup of the failed end on %s: %v", linkID, failed.agentID, err)
		}
	}

	msg := failure
	if firstDone.agentID != "" {
		if err := h.removeFailedLinkSide(ctx, firstDone.agent, firstDone.agentID, firstDone.ifaceName, firstDone.ifaceID); err != nil {
			logger.Error("[S2S] Link %s: removing the tunnel on %s after the failed create failed: %v", linkID, firstDone.agentID, err)
			msg += fmt.Sprintf("; the tunnel on %s could not be removed (%v), delete the link to clean it up", firstDone.agentID, err)
		} else {
			msg += fmt.Sprintf("; the tunnel already set up on %s was removed again", firstDone.agentID)
			_ = s2s.UpdateLinkInterfaceIDs(ctx, 0, 0, linkID)
		}
	}
	_ = s2s.UpdateLinkStatus(ctx, "error", msg, linkID)
}

// s2sCreatedEnd is one end of a link during create.
type s2sCreatedEnd struct {
	agent     *AgentConnection
	agentID   string
	ifaceName string
	ifaceID   int
}

// s2sLinkKeys are the WireGuard keys of one existing link end.
type s2sLinkKeys struct {
	priv, pub string
}

// existingLinkKeys reads the stored keypair of a link end. ok is false when
// the key is missing, cannot be opened or does not match the public key.
func (h *SiteToSiteWizardHandler) existingLinkKeys(ctx context.Context, agentID string, ifaceID int) (s2sLinkKeys, bool) {
	db := h.gateway.connectionPool.GetDB()
	var stored, pub sql.NullString
	if err := db.QueryRowContext(ctx,
		`SELECT private_key_encrypted, public_key FROM wireguard_interfaces WHERE id = $1 AND agent_id = $2`,
		ifaceID, agentID).Scan(&stored, &pub); err != nil || stored.String == "" || pub.String == "" {
		return s2sLinkKeys{}, false
	}
	priv := h.gateway.decryptKeyMaterial(agentID, stored.String)
	derived, err := wgPublicFromPrivate(priv)
	if err != nil || derived != pub.String {
		return s2sLinkKeys{}, false
	}
	return s2sLinkKeys{priv: priv, pub: pub.String}, true
}

// previousLinkRequest reads the settings a link runs with now, so a failed
// edit can be put back.
func (h *SiteToSiteWizardHandler) previousLinkRequest(ctx context.Context, linkID string) (quickLinkRequest, error) {
	db := h.gateway.connectionPool.GetDB()
	var prev quickLinkRequest
	var aLAN, bLAN, serverSide sql.NullString
	if err := db.QueryRowContext(ctx,
		`SELECT link_name, COALESCE(site_a_subnet, ''), site_a_lan_networks,
		        COALESCE(site_b_subnet, ''), site_b_lan_networks, server_side
		 FROM site_to_site_links WHERE id = $1`, linkID).Scan(
		&prev.LinkName, &prev.SiteA.Subnet, &aLAN, &prev.SiteB.Subnet, &bLAN, &serverSide); err != nil {
		return prev, err
	}
	prev.SiteA.LANNetworks = splitCSVNonEmpty(aLAN.String)
	prev.SiteB.LANNetworks = splitCSVNonEmpty(bLAN.String)
	prev.ServerSide = serverSide.String
	if prev.ServerSide != "b" {
		prev.ServerSide = "a"
	}
	prev.MTU, prev.PersistentKeepalive = 1420, 25
	if tuning, err := repository.NewSiteToSiteSQL(db).ListLinkTuning(ctx); err == nil {
		if t, ok := tuning[linkID]; ok {
			if t[0] > 0 {
				prev.MTU = t[0]
			}
			if t[1] > 0 {
				prev.PersistentKeepalive = t[1]
			}
		}
	}
	return prev, nil
}

// storeLinkRequest writes a link's settings (used to put the previous ones
// back after a failed edit).
func (h *SiteToSiteWizardHandler) storeLinkRequest(ctx context.Context, linkID string, req quickLinkRequest) error {
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	if err := s2s.UpdateLinkFields(ctx, linkID, req.LinkName,
		req.SiteA.Subnet, strings.Join(req.SiteA.LANNetworks, ","),
		req.SiteB.Subnet, strings.Join(req.SiteB.LANNetworks, ","), req.ServerSide); err != nil {
		return err
	}
	if err := s2s.SetLinkTuning(ctx, linkID, req.MTU, req.PersistentKeepalive); err != nil {
		logger.Warning("[S2S] Link %s: storing MTU/keepalive failed: %v", linkID, err)
	}
	return nil
}

// splitCSVNonEmpty splits a stored comma list, dropping empty entries.
func splitCSVNonEmpty(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
