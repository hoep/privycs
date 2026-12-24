package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Every site-to-site tunnel carries a WireGuard preshared key. The key is
// mixed into the handshake next to the Curve25519 exchange, so traffic that is
// recorded today cannot be decrypted later by breaking Curve25519 alone (the
// post-quantum protection WireGuard provides by design).

const s2sPSKCommandTimeout = 30 * time.Second

// isWGPresharedKey reports whether s is a base64-encoded 32-byte key.
func isWGPresharedKey(s string) bool {
	raw, err := base64.StdEncoding.DecodeString(s)
	return err == nil && len(raw) == 32
}

// mixedLinkPSK returns the preshared key for a link with an external side.
// An uploaded device config defines the key itself (the device already uses
// it), so it is taken over as is, also when the file has none. Otherwise a new
// key is generated, unless both sides are external devices of which one keeps
// its own config: that device could never learn the key.
func mixedLinkPSK(req quickLinkRequest, a, b mixedSide) (string, error) {
	for _, s := range []quickLinkSide{req.SiteA, req.SiteB} {
		if strings.TrimSpace(s.PrivateKey) == "" {
			continue
		}
		psk := strings.TrimSpace(s.PresharedKey)
		if psk != "" && !isWGPresharedKey(psk) {
			return "", fmt.Errorf("the uploaded config has an invalid PresharedKey")
		}
		return psk, nil
	}
	if a.external && b.external && !(a.generated && b.generated) {
		return "", nil
	}
	return generateWGPresharedKey()
}

// storeS2SPeerPSK stores psk encrypted on the routing peer (interfaceID,
// pubKey). An empty psk stores nothing.
func (h *SiteToSiteWizardHandler) storeS2SPeerPSK(ctx context.Context, agentID string, interfaceID int, pubKey, psk string) error {
	if psk == "" {
		return nil
	}
	if h.gateway.agentKeyManager == nil {
		return fmt.Errorf("no key manager: preshared key not stored")
	}
	enc, err := encryptWithAgentKey(h.gateway.agentKeyManager, agentID, psk)
	if err != nil {
		return fmt.Errorf("encrypt preshared key: %w", err)
	}
	return repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).SetS2SPeerPresharedKey(ctx, interfaceID, pubKey, enc)
}

// loadS2SPeerPSK returns the decrypted preshared key of a routing peer ("" if
// it has none). A stored key that does not decrypt to a valid key is an error,
// never silently treated as "no key".
func (h *SiteToSiteWizardHandler) loadS2SPeerPSK(ctx context.Context, agentID string, interfaceID int, pubKey string) (string, error) {
	enc, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).GetS2SPeerPresharedKey(ctx, interfaceID, pubKey)
	if err != nil {
		return "", err
	}
	return h.decryptS2SPSK(agentID, enc)
}

// decryptS2SPSK decrypts a stored preshared key ("" stays "").
func (h *SiteToSiteWizardHandler) decryptS2SPSK(agentID, enc string) (string, error) {
	if enc == "" {
		return "", nil
	}
	psk := h.gateway.agentKeyManager.decryptKeyMaterial(agentID, enc)
	if !isWGPresharedKey(psk) {
		return "", fmt.Errorf("stored preshared key of the peer cannot be decrypted")
	}
	return psk, nil
}

// externalBlockPSK returns the preshared key the agent side (agentSide) uses
// for the external device on the other side of the link ("" if none).
func (h *SiteToSiteWizardHandler) externalBlockPSK(ctx context.Context, linkID, agentSide, agentID string, ifaceID int64) (string, error) {
	other := "a"
	if agentSide == "a" {
		other = "b"
	}
	var devicePub sql.NullString
	// #nosec G201 -- other is 'a' or 'b'; linkID is parameterized
	q := fmt.Sprintf(`SELECT site_%s_public_key FROM site_to_site_links WHERE id = $1`, other)
	if err := h.gateway.connectionPool.GetDB().QueryRowContext(ctx, q, linkID).Scan(&devicePub); err != nil {
		return "", err
	}
	if strings.TrimSpace(devicePub.String) == "" {
		return "", nil
	}
	return h.loadS2SPeerPSK(ctx, agentID, int(ifaceID), strings.TrimSpace(devicePub.String))
}

// s2sLinkSide is one agent end of an existing link.
type s2sLinkSide struct {
	agentID, ifaceName, pubKey string
	ifaceID                    int
}

// handleRotateLinkPSK gives an existing agent-to-agent link a new preshared
// key on both ends (adds one to links that have none).
func (h *SiteToSiteWizardHandler) handleRotateLinkPSK(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]
	err := h.rotateLinkPSK(r.Context(), linkID)
	h.auditLinkPSK(r, linkID, err)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"link_id": linkID,
		"message": "Preshared key set on both sides of the link",
	})
}

// auditLinkPSK records the rotation attempt (never the key itself).
func (h *SiteToSiteWizardHandler) auditLinkPSK(r *http.Request, linkID string, rotateErr error) {
	markAudited(r.Context())
	userID, username := auditActorFromRequest(r)
	event := NewAuditEvent("s2s_link_psk_rotated", EventCategoryConfigChange, EventSeverityInfo,
		userID, username, rotateErr == nil).
		WithUserContext(extractClientIP(r), r.UserAgent()).
		WithResource("site_to_site_link", linkID, "preshared_key").
		WithTag("configuration")
	if rotateErr != nil {
		event.ErrorMessage = rotateErr.Error()
	}
	ctx, cancel := context.WithTimeout(context.Background(), configAuditTimeout)
	defer cancel()
	if err := NewAuditLogger(h.gateway.connectionPool.GetDB()).LogConfigurationChange(ctx, event); err != nil {
		logger.Error("[S2S PSK] Audit record for link %s failed: %v", linkID, err)
	}
}

// s2sPSKLocks serializes rotations per link: two interleaved rotations could
// leave the ends with different keys.
var s2sPSKLocks sync.Map

// s2sPeerKeyState is the stored key of one end before a rotation.
type s2sPeerKeyState struct {
	plain, enc string
}

// rotateLinkPSK sets a fresh preshared key on both ends of an agent-to-agent
// link. A failed or unanswered agent command leaves the outcome on that agent
// unknown, so on ANY failure both ends are set back to their previous key and
// the DB rows are restored: the link ends up exactly as before.
func (h *SiteToSiteWizardHandler) rotateLinkPSK(ctx context.Context, linkID string) error {
	mu, _ := s2sPSKLocks.LoadOrStore(linkID, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()

	a, b, err := h.loadAgentLinkSides(ctx, linkID)
	if err != nil {
		return err
	}
	oldA, err := h.peerKeyState(ctx, a, b.pubKey)
	if err != nil {
		return err
	}
	oldB, err := h.peerKeyState(ctx, b, a.pubKey)
	if err != nil {
		return err
	}
	psk, err := generateWGPresharedKey()
	if err != nil {
		return fmt.Errorf("generate preshared key: %w", err)
	}
	restore := func(cause error) error {
		h.restoreLinkPSK(ctx, linkID, a, b, oldA, oldB)
		return cause
	}
	if err := h.setPeerPSKOnAgent(a, b.pubKey, psk); err != nil {
		return restore(fmt.Errorf("site A (%s): %w", a.agentID, err))
	}
	if err := h.setPeerPSKOnAgent(b, a.pubKey, psk); err != nil {
		return restore(fmt.Errorf("site B (%s): %w", b.agentID, err))
	}
	if err := h.storeS2SPeerPSK(ctx, a.agentID, a.ifaceID, b.pubKey, psk); err != nil {
		return restore(fmt.Errorf("store preshared key (site A): %w", err))
	}
	if err := h.storeS2SPeerPSK(ctx, b.agentID, b.ifaceID, a.pubKey, psk); err != nil {
		return restore(fmt.Errorf("store preshared key (site B): %w", err))
	}
	logger.Info("[S2S PSK] Preshared key set on link %s (%s <-> %s)", linkID, a.agentID, b.agentID)
	return nil
}

// peerKeyState reads the stored key of side s for the remote peer.
func (h *SiteToSiteWizardHandler) peerKeyState(ctx context.Context, s s2sLinkSide, remotePub string) (s2sPeerKeyState, error) {
	enc, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).GetS2SPeerPresharedKey(ctx, s.ifaceID, remotePub)
	if err != nil {
		return s2sPeerKeyState{}, err
	}
	plain, err := h.decryptS2SPSK(s.agentID, enc)
	return s2sPeerKeyState{plain: plain, enc: enc}, err
}

// restoreLinkPSK puts both ends and both DB rows back to the state before a
// failed rotation. Each step is attempted; failures are logged.
func (h *SiteToSiteWizardHandler) restoreLinkPSK(ctx context.Context, linkID string, a, b s2sLinkSide, oldA, oldB s2sPeerKeyState) {
	repo := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	for _, st := range []struct {
		side   s2sLinkSide
		remote string
		old    s2sPeerKeyState
	}{{a, b.pubKey, oldA}, {b, a.pubKey, oldB}} {
		if err := h.setPeerPSKOnAgent(st.side, st.remote, st.old.plain); err != nil {
			logger.Error("[S2S PSK] Restore on %s for link %s failed: %v", st.side.agentID, linkID, err)
		}
		if err := repo.SetS2SPeerPresharedKey(ctx, st.side.ifaceID, st.remote, st.old.enc); err != nil {
			logger.Error("[S2S PSK] Restoring stored key on %s for link %s failed: %v", st.side.agentID, linkID, err)
		}
	}
}

// loadAgentLinkSides reads both agent ends of a link. Links with an external
// device are refused: the device's config is not under our control.
func (h *SiteToSiteWizardHandler) loadAgentLinkSides(ctx context.Context, linkID string) (s2sLinkSide, s2sLinkSide, error) {
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	var a, b s2sLinkSide
	var aIface, bIface sql.NullInt64
	var name, transit string
	if err := s2s.GetLinkEditContextRow(ctx, linkID).Scan(&a.agentID, &aIface, &b.agentID, &bIface, &name, &transit); err != nil {
		return a, b, fmt.Errorf("link not found: %w", err)
	}
	if !aIface.Valid || !bIface.Valid || a.agentID == "" || b.agentID == "" {
		return a, b, fmt.Errorf("only links between two agents are supported")
	}
	a.ifaceID, b.ifaceID = int(aIface.Int64), int(bIface.Int64)
	for _, s := range []*s2sLinkSide{&a, &b} {
		n, p, err := s2s.GetInterfaceNameAndPublicKey(ctx, s.ifaceID)
		if err != nil || n == "" || p == "" {
			return a, b, fmt.Errorf("interface %d of the link not found", s.ifaceID)
		}
		s.ifaceName, s.pubKey = n, p
	}
	return a, b, nil
}

// sendPeerPSKCommand sends "set_wireguard_peer_psk" to an agent (a variable
// so tests can replace the agent round trip).
var sendPeerPSKCommand = func(g *Gateway, agentID string, args map[string]interface{}) error {
	_, err := g.SendCommandAndWait(agentID, "set_wireguard_peer_psk", args, s2sPSKCommandTimeout)
	return err
}

// setPeerPSKOnAgent sets psk for the remote peer remotePub on side s.
func (h *SiteToSiteWizardHandler) setPeerPSKOnAgent(s s2sLinkSide, remotePub, psk string) error {
	return sendPeerPSKCommand(h.gateway, s.agentID, map[string]interface{}{
		"interface":     s.ifaceName,
		"public_key":    remotePub,
		"preshared_key": psk,
	})
}
