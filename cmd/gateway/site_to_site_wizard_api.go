package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/netutil"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// SiteToSiteWizardHandler handles quick site-to-site link creation
type SiteToSiteWizardHandler struct {
	gateway *Gateway
}

// NewSiteToSiteWizardHandler creates a new wizard handler
func NewSiteToSiteWizardHandler(gateway *Gateway) *SiteToSiteWizardHandler {
	return &SiteToSiteWizardHandler{gateway: gateway}
}

// RegisterSiteToSiteRoutes registers all site-to-site wizard routes
func (h *SiteToSiteWizardHandler) RegisterSiteToSiteRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.Handle("/api/v1/site-to-site/quick-link", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleCreateQuickLink))).Methods("POST")
	// The link LIST is readable by the api role: handleListLinks builds its own
	// fourteen-field response of topology, subnets, status and timestamps, with no key
	// material. The config download below stays admin-only -- it returns a complete
	// WireGuard configuration including a private key.
	router.Handle("/api/v1/site-to-site/links", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleListLinks))).Methods("GET")
	router.Handle("/api/v1/site-to-site/links/{id}", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleGetLink))).Methods("GET")
	router.Handle("/api/v1/site-to-site/links/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleUpdateLink))).Methods("PUT")
	router.Handle("/api/v1/site-to-site/links/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleDeleteLink))).Methods("DELETE")
	router.Handle("/api/v1/site-to-site/links/{id}/preshared-key", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleRotateLinkPSK))).Methods("POST")
	router.Handle("/api/v1/site-to-site/links/{id}/config/{side}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleDownloadExternalConfig))).Methods("GET")
	router.Handle("/api/v1/site-to-site/available-agents", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleAvailableAgents))).Methods("GET")
	router.Handle("/api/v1/site-to-site/suggest-subnet", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleSuggestSubnet))).Methods("GET")

	logger.Info("Site-to-Site wizard API endpoints registered")
}

func (h *SiteToSiteWizardHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *SiteToSiteWizardHandler) sendError(w http.ResponseWriter, status int, message string) {
	h.sendJSON(w, status, map[string]interface{}{"success": false, "error": message})
}

// --- Quick Link Creation (the main wizard endpoint) ---

// quickLinkSide describes one end of a link. endpoint_type 'agent' (default) is a
// Privycs-managed agent (existing behaviour). 'standard'/'fritzbox' are EXTERNAL
// devices with no agent: we generate (or ingest) their WireGuard config instead of
// deploying an interface. For external sides, public_key/endpoint/device_address may
// be supplied (ingest), or left empty and we generate a keypair (generate direction).
type quickLinkSide struct {
	AgentID string `json:"agent_id"`
	// Subnet holds this side's TUNNEL ADDRESS as a CIDR, e.g. "10.100.50.254/24".
	// The host part is this gateway's tunnel IP; the prefix defines the shared
	// virtual tunnel network (both sides must be in the same network).
	Subnet      string   `json:"tunnel_address"`
	LANNetworks []string `json:"lan_networks"`

	// External-endpoint fields (endpoint_type != "agent")
	EndpointType  string `json:"endpoint_type"`  // "agent" | "standard" | "fritzbox"
	PublicKey     string `json:"public_key"`     // ingest: the device's WG public key
	Endpoint      string `json:"endpoint"`       // the device's reachable host:port (when it listens)
	DeviceAddress string `json:"device_address"` // device [Interface] Address (box LAN IP for fritzbox)

	// PrivateKey lets an AGENT side ADOPT a key from an uploaded device config
	// (agent-as-client). When set, the agent uses this key + Subnet (the file's
	// [Interface] Address) instead of generating a fresh keypair on the agent.
	PrivateKey string `json:"private_key"`
	// PresharedKey is the PresharedKey of that uploaded device config. The
	// device already uses it, so the agent must use the same key.
	PresharedKey string `json:"preshared_key"`
}

type quickLinkRequest struct {
	SiteA quickLinkSide `json:"site_a"`
	SiteB quickLinkSide `json:"site_b"`
	// ServerSide is "a" (default) or "b": the server LISTENS (ListenPort, no peer
	// Endpoint); the other side is the CLIENT (sets the server's Endpoint + a
	// PersistentKeepalive and initiates the handshake).
	ServerSide          string `json:"server_side"`
	LinkName            string `json:"link_name"`
	PersistentKeepalive int    `json:"persistent_keepalive"`
	MTU                 int    `json:"mtu"`
}

func (h *SiteToSiteWizardHandler) handleCreateQuickLink(w http.ResponseWriter, r *http.Request) {
	var req quickLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	extA := isExternalEndpoint(req.SiteA.EndpointType)
	extB := isExternalEndpoint(req.SiteB.EndpointType)

	// Defaults shared by all combinations
	if req.ServerSide != "a" && req.ServerSide != "b" {
		req.ServerSide = "a"
	}
	if req.LinkName == "" {
		req.LinkName = "s2s-link"
	}
	if req.PersistentKeepalive <= 0 {
		req.PersistentKeepalive = 25
	}
	if req.MTU <= 0 {
		req.MTU = 1420
	}

	// Per-side validation: agent sides need a connected agent + tunnel address;
	// external sides (standard router / FRITZ!Box) need a device address instead.
	if err := h.validateQuickLinkSide(req.SiteA, extA, "Site A"); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.validateQuickLinkSide(req.SiteB, extB, "Site B"); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !extA && !extB && req.SiteA.AgentID == req.SiteB.AgentID {
		h.sendError(w, http.StatusBadRequest, "Cannot link an agent to itself")
		return
	}
	if err := validateS2SSides(req.SiteA, req.SiteB); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Two agent sides share one tunnel network (checked on update already).
	if !extA && !extB {
		if _, err := netutil.ValidateTunnelAddresses(req.SiteA.Subnet, req.SiteB.Subnet); err != nil {
			h.sendError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	ctx := r.Context()
	agentIDA, agentIDB := req.SiteA.AgentID, req.SiteB.AgentID
	if extA {
		agentIDA = ""
	}
	if extB {
		agentIDB = ""
	}
	if err := h.checkS2SLANsFreeOnPeerSites(ctx, req.SiteA, req.SiteB, agentIDA, agentIDB, 0, 0); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	db := h.gateway.connectionPool.GetDB()
	linkID, err := repository.NewSiteToSiteSQL(db).InsertLink(ctx, req.LinkName,
		req.SiteA.AgentID, req.SiteA.Subnet, strings.Join(req.SiteA.LANNetworks, ","),
		req.SiteB.AgentID, req.SiteB.Subnet, strings.Join(req.SiteB.LANNetworks, ","), req.ServerSide)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to create link record: "+err.Error())
		return
	}
	if err := repository.NewSiteToSiteSQL(db).SetLinkTuning(ctx, linkID, req.MTU, req.PersistentKeepalive); err != nil {
		logger.Warning("[S2S] Link %s: storing MTU/keepalive failed: %v", linkID, err)
	}
	recordAccessChange(db, r, "s2s_link_created", "site_to_site_link", linkID, req.LinkName, map[string]interface{}{
		"site_a": req.SiteA.AgentID, "site_b": req.SiteB.AgentID,
		"site_a_networks": req.SiteA.LANNetworks, "site_b_networks": req.SiteB.LANNetworks,
	})

	// Both-agent links keep the proven (byte-identical) deploy path; any external
	// side routes to the mixed deployer (deploys only the agent side(s) and
	// generates/ingests the external device's config).
	if !extA && !extB {
		h.gateway.agentsMutex.RLock()
		agentA := h.gateway.agents[req.SiteA.AgentID]
		agentB := h.gateway.agents[req.SiteB.AgentID]
		h.gateway.agentsMutex.RUnlock()
		go h.deployQuickLink(linkID, req, agentA, agentB)
	} else {
		go h.deployQuickLinkMixed(linkID, req, extA, extB)
	}

	h.sendJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"link_id": linkID,
		"message": "Site-to-site link deployment started",
	})
}

// validateQuickLinkSide validates one side of a quick-link request. Agent sides
// require a connected agent + a tunnel address; external sides require a device
// [Interface] Address (and, for ingest, a public key already in the request).
func (h *SiteToSiteWizardHandler) validateQuickLinkSide(s quickLinkSide, external bool, label string) error {
	if external {
		// Generate flow needs the device address (we render its [Interface]);
		// upload/manual flow instead supplies the device's public key. Require one.
		if s.DeviceAddress == "" && s.PublicKey == "" {
			return fmt.Errorf("%s: provide either a device address (generate) or the device public key (upload/manual)", label)
		}
		return nil
	}
	if s.AgentID == "" {
		return fmt.Errorf("%s: agent_id is required", label)
	}
	if s.Subnet == "" {
		return fmt.Errorf("%s: tunnel_address is required (e.g. 10.100.50.254/24)", label)
	}
	h.gateway.agentsMutex.RLock()
	agent, ok := h.gateway.agents[s.AgentID]
	h.gateway.agentsMutex.RUnlock()
	if !ok || agent == nil {
		return fmt.Errorf("%s agent not connected: %s", label, s.AgentID)
	}
	return nil
}

// --- List Links ---

func (h *SiteToSiteWizardHandler) handleListLinks(w http.ResponseWriter, r *http.Request) {
	rows, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).ListLinksRows(r.Context())
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query links: "+err.Error())
		return
	}
	defer rows.Close()

	splitCSV := func(s string) []string {
		out := []string{}
		for _, p := range strings.Split(s, ",") {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		return out
	}

	// Per-link live stats from the WireGuard peer(s) on the link's interface:
	// real latency (ms) and cumulative transfer (rx/tx). The topology + links UI
	// uses these instead of placeholders.
	type linkStat struct {
		latency       float64
		rxBytes       int64
		txBytes       int64
		peerConnected bool
	}
	// Source the live stats from the WireGuard metrics timeseries (the agent reports
	// routing-interface peers there continuously), matched by the deterministic
	// interface name (wg_ + sanitized, truncated link name). The previous query
	// joined wireguard_peers on site_a_interface_id, which is empty for mixed links
	// AND has no rows for site-to-site interfaces at all -> latency/transfer always
	// came back zero. peer_public_key IS NOT NULL selects the peer rows (rx/tx/latency
	// + handshake); the interface-level row is skipped.
	statsByLink := map[string]linkStat{}
	if statRows, statErr := h.gateway.connectionPool.GetDB().QueryContext(r.Context(), `
		WITH latest AS (
			SELECT DISTINCT ON (t.agent_id, t.interface_name)
			       t.agent_id, t.interface_name,
			       t.latency_ms, t.rx_bytes, t.tx_bytes,
			       (t.last_handshake_seconds_ago > 0 AND t.last_handshake_seconds_ago < 180) AS connected
			FROM wireguard_metrics_timeseries t
			WHERE t.peer_public_key IS NOT NULL
			  AND t.time > NOW() - INTERVAL '5 minutes'
			ORDER BY t.agent_id, t.interface_name, t.time DESC
		)
		SELECT l.id::text,
		       COALESCE(MAX(lt.latency_ms), 0),
		       COALESCE(MAX(lt.rx_bytes), 0),
		       COALESCE(MAX(lt.tx_bytes), 0),
		       COALESCE(BOOL_OR(lt.connected), false)
		FROM site_to_site_links l
		JOIN wireguard_interfaces wi ON (wi.id = l.site_a_interface_id OR wi.id = l.site_b_interface_id)
		JOIN latest lt ON lt.interface_name = wi.interface_name AND lt.agent_id = wi.agent_id
		WHERE l.status <> 'deleted'
		GROUP BY l.id`); statErr == nil {
		defer statRows.Close()
		for statRows.Next() {
			var lid string
			var st linkStat
			if statRows.Scan(&lid, &st.latency, &st.rxBytes, &st.txBytes, &st.peerConnected) == nil {
				statsByLink[lid] = st
			}
		}
		logIncompleteRead("the traffic of the links", statRows, nil)
	}

	var links []map[string]interface{}
	for rows.Next() {
		var id, linkName, aAgent, aSubnet, aLAN, bAgent, bSubnet, bLAN, status, errMsg, createdAt, aHost, bHost, serverSide string
		var listAIfaceID, listBIfaceID sql.NullInt64
		var transitSubnet sql.NullString
		if err := rows.Scan(&id, &linkName, &aAgent, &aSubnet, &aLAN, &bAgent, &bSubnet, &bLAN, &status, &errMsg, &createdAt, &aHost, &bHost, &transitSubnet, &serverSide, &listAIfaceID, &listBIfaceID); err != nil {
			continue
		}
		linkMap := map[string]interface{}{
			"id":              id,
			"link_name":       linkName,
			"site_a_agent_id": aAgent,
			// Interface ids of both ends: the console pairs the two ends of a link
			// by these, not by name (the ends have different names).
			"site_a_interface_id": s2sNullableID(listAIfaceID),
			"site_b_interface_id": s2sNullableID(listBIfaceID),
			"site_a_hostname":     aHost,
			"site_a_subnet":       aSubnet,
			"site_a_lan_networks": splitCSV(aLAN),
			"site_b_agent_id":     bAgent,
			"site_b_hostname":     bHost,
			"site_b_subnet":       bSubnet,
			"site_b_lan_networks": splitCSV(bLAN),
			"transit_subnet":      transitSubnet.String,
			"server_side":         serverSide,
			"status":              status,
			"error_message":       errMsg,
			"created_at":          createdAt,
		}
		if st, ok := statsByLink[id]; ok {
			linkMap["latency_ms"] = st.latency
			linkMap["rx_bytes"] = st.rxBytes
			linkMap["tx_bytes"] = st.txBytes
			linkMap["peer_connected"] = st.peerConnected
		}
		links = append(links, linkMap)
	}
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query links: "+err.Error())
		return
	}
	if links == nil {
		links = []map[string]interface{}{}
	}
	// Stored MTU/keepalive, so the edit form starts from them (it used to
	// default to 1420/25 and redeploy with that).
	if tuning, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).ListLinkTuning(r.Context()); err == nil {
		for _, l := range links {
			id, _ := l["id"].(string)
			if t, ok := tuning[id]; ok {
				if t[0] > 0 {
					l["mtu"] = t[0]
				}
				if t[1] > 0 {
					l["persistent_keepalive"] = t[1]
				}
			}
		}
	}

	// Expose the gateway host's own hostname so the topology can always anchor the
	// hub on the Privycs server itself (the co-located agent), not merely the agent
	// with the most links.
	gwHostname, _ := os.Hostname()
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":          true,
		"links":            links,
		"gateway_hostname": gwHostname,
	})
}

// --- Get Link ---

func (h *SiteToSiteWizardHandler) handleGetLink(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]

	var linkName, aAgent, aSubnet, bAgent, bSubnet, status, errMsg, createdAt string
	var aIfaceID, bIfaceID sql.NullInt64
	var transitSubnet sql.NullString
	err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).GetLinkRow(r.Context(), linkID).Scan(
		&linkName, &aAgent, &aSubnet, &aIfaceID, &bAgent, &bSubnet, &bIfaceID, &status, &errMsg, &createdAt, &transitSubnet)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Link not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get link: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"link": map[string]interface{}{
			"id":                  linkID,
			"link_name":           linkName,
			"site_a_agent_id":     aAgent,
			"site_a_subnet":       aSubnet,
			"site_a_interface_id": aIfaceID.Int64,
			"site_b_agent_id":     bAgent,
			"site_b_subnet":       bSubnet,
			"site_b_interface_id": bIfaceID.Int64,
			"transit_subnet":      transitSubnet.String,
			"status":              status,
			"error_message":       errMsg,
			"created_at":          createdAt,
		},
	})
}

// --- Update / Edit Link ---

// handleUpdateLink re-deploys an existing site-to-site link with edited subnets,
// LAN networks and/or link name. The transit /30 is NOT reallocated: the stored
// transit_subnet is re-used so the tunnel link IPs stay stable. The interface
// name also stays as originally created (a rename is out of scope); only the
// interface config and peer AllowedIPs are updated.
func (h *SiteToSiteWizardHandler) handleUpdateLink(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]
	ctx := r.Context()

	var req quickLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if req.SiteA.Subnet == "" || req.SiteB.Subnet == "" {
		h.sendError(w, http.StatusBadRequest, "Both tunnel addresses are required (e.g. 10.100.50.254/24)")
		return
	}
	if _, err := netutil.ValidateTunnelAddresses(req.SiteA.Subnet, req.SiteB.Subnet); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateS2SSides(req.SiteA, req.SiteB); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ServerSide != "a" && req.ServerSide != "b" {
		req.ServerSide = "a"
	}
	if req.PersistentKeepalive <= 0 {
		req.PersistentKeepalive = 25
	}
	if req.MTU <= 0 {
		req.MTU = 1420
	}

	db := h.gateway.connectionPool.GetDB()
	s2s := repository.NewSiteToSiteSQL(db)

	// Load existing link context: agents, interface IDs, original name, transit.
	var aAgent, bAgent, origLinkName, transitSubnet string
	var aIfaceID, bIfaceID sql.NullInt64
	err := s2s.GetLinkEditContextRow(ctx, linkID).Scan(
		&aAgent, &aIfaceID, &bAgent, &bIfaceID, &origLinkName, &transitSubnet)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Link not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to load link: "+err.Error())
		return
	}

	if req.LinkName == "" {
		req.LinkName = origLinkName
	}

	// Re-use the LIVE interface name from the actually-deployed interface (by id)
	// rather than re-deriving it from the link name. A link rename must NOT change
	// the WireGuard interface name: deriving it from a renamed link produced a
	// differently-named interface (e.g. "FSN - HEL" -> wg_FSN___HEL, later renamed
	// "DC1-DC3" -> wg_DC1_DC3) that collided with the old interface's routes on
	// re-deploy ("RTNETLINK answers: File exists"). Fall back to the link-derived
	// name only if the interface row can't be read.
	//
	// Each end has its own name (interface names are unique; older links named
	// both ends alike), so each is read by its own interface id.
	ifaceNameA := s2sEndName(ctx, db, aIfaceID, origLinkName, "a")
	ifaceNameB := s2sEndName(ctx, db, bIfaceID, origLinkName, "b")
	if !bIfaceID.Valid && aIfaceID.Valid {
		ifaceNameB = ifaceNameA // legacy link without a stored B id: same name on both ends
	}

	// Tunnel addresses + server/client role come from the request now
	// (redeployLink parses them); the stored transit network is informational.
	_ = transitSubnet

	// Both agents must be connected.
	h.gateway.agentsMutex.RLock()
	agentA, existsA := h.gateway.agents[aAgent]
	agentB, existsB := h.gateway.agents[bAgent]
	h.gateway.agentsMutex.RUnlock()
	if !existsA || agentA == nil {
		respondSiteOfflineWith(w, "Site A ("+aAgent+") is offline. Try again once it has reconnected.")
		return
	}
	if !existsB || agentB == nil {
		respondSiteOfflineWith(w, "Site B ("+bAgent+") is offline. Try again once it has reconnected.")
		return
	}
	if !aIfaceID.Valid || !bIfaceID.Valid {
		h.sendError(w, http.StatusBadRequest, "Link interfaces not fully deployed; cannot edit (re-create the link)")
		return
	}
	if err := h.checkS2SLANsFreeOnPeerSites(ctx, req.SiteA, req.SiteB, aAgent, bAgent, int(aIfaceID.Int64), int(bIfaceID.Int64)); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	// The settings the link runs with now: a failed re-deploy puts them back.
	prev, err := h.previousLinkRequest(ctx, linkID)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to load link: "+err.Error())
		return
	}

	// Persist the edited values before the re-deploy starts, so a follow-up
	// GET reflects them and a failed re-deploy can overwrite them with prev.
	if err := h.storeLinkRequest(ctx, linkID, req); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to persist link fields: "+err.Error())
		return
	}

	// Re-deploy asynchronously (ports, and keys where readable, preserved) and
	// return the updated link immediately.
	go h.redeployLink(linkID, ifaceNameA, ifaceNameB, aAgent, bAgent, agentA, agentB, int(aIfaceID.Int64), int(bIfaceID.Int64), req, prev)
	recordAccessChange(h.gateway.connectionPool.GetDB(), r, "s2s_link_updated", "site_to_site_link", linkID, req.LinkName, map[string]interface{}{
		"site_a_networks": req.SiteA.LANNetworks, "site_b_networks": req.SiteB.LANNetworks,
	})

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Site-to-site link update started",
		"link": map[string]interface{}{
			"id":                  linkID,
			"link_name":           req.LinkName,
			"site_a_agent_id":     aAgent,
			"site_a_subnet":       req.SiteA.Subnet,
			"site_a_lan_networks": req.SiteA.LANNetworks,
			"site_a_interface_id": aIfaceID.Int64,
			"site_b_agent_id":     bAgent,
			"site_b_subnet":       req.SiteB.Subnet,
			"site_b_lan_networks": req.SiteB.LANNetworks,
			"site_b_interface_id": bIfaceID.Int64,
			"transit_subnet":      transitSubnet,
			"status":              "deploying",
		},
	})
}

// --- Delete Link ---

func (h *SiteToSiteWizardHandler) handleDeleteLink(w http.ResponseWriter, r *http.Request) {
	linkID := mux.Vars(r)["id"]
	db := h.gateway.connectionPool.GetDB()

	// Get link details for cleanup
	var aAgent, bAgent, ifaceName string
	var aIfaceID, bIfaceID sql.NullInt64
	err := repository.NewSiteToSiteSQL(db).GetLinkForDeleteRow(r.Context(), linkID).Scan(
		&aAgent, &bAgent, &aIfaceID, &bIfaceID, &ifaceName)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Link not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get link: "+err.Error())
		return
	}

	// Each end by its own name (read by interface id; derived when the id is
	// missing). Links created before v0.9.5.199 use one name on both ends.
	nameA := s2sEndName(r.Context(), db, aIfaceID, ifaceName, "a")
	nameB := s2sEndName(r.Context(), db, bIfaceID, ifaceName, "b")
	legacyName := sanitizeInterfaceName(ifaceName)

	// Delete interfaces on both agents
	h.gateway.agentsMutex.RLock()
	agentA := h.gateway.agents[aAgent]
	agentB := h.gateway.agents[bAgent]
	h.gateway.agentsMutex.RUnlock()

	// An offline agent or a failed removal kept the tunnel, its routes and
	// its autostart unit on that site while the link was reported deleted.
	// ?force=true deletes anyway (a site that is gone for good).
	force := r.URL.Query().Get("force") == "true"
	for _, end := range []struct {
		label, agentID, name string
		agent                *AgentConnection
		hasInterface         bool
	}{
		{"Site A", aAgent, nameA, agentA, aIfaceID.Valid},
		{"Site B", bAgent, nameB, agentB, bIfaceID.Valid},
	} {
		if strings.TrimSpace(end.agentID) == "" {
			continue // external router side
		}
		if end.agent == nil {
			if end.hasInterface && !force {
				h.sendError(w, http.StatusConflict, end.label+" ("+end.agentID+") is offline; the tunnel would stay on it. Bring it online, or delete with force.")
				return
			}
			continue
		}
		if err := h.deleteInterfaceOnAgent(end.agent, end.name); err != nil && !force {
			h.sendError(w, http.StatusBadGateway, end.label+": removing the tunnel failed: "+err.Error())
			return
		}
	}

	// Clean up database
	if aIfaceID.Valid {
		wgRepo := repository.NewWireGuardSQL(db)
		_ = wgRepo.DeletePeersByInterfaceID(r.Context(), int(aIfaceID.Int64))
		_ = wgRepo.DeleteInterface(r.Context(), int(aIfaceID.Int64))
	}
	if bIfaceID.Valid {
		wgRepo := repository.NewWireGuardSQL(db)
		_ = wgRepo.DeletePeersByInterfaceID(r.Context(), int(bIfaceID.Int64))
		_ = wgRepo.DeleteInterface(r.Context(), int(bIfaceID.Int64))
	}

	// Reap interface records orphaned by a failed deploy: when a deploy errors
	// before writing site_*_interface_id back to the link, the id-based cleanup
	// above cannot find the row, so the wireguard_interfaces record lingers (the
	// live interface itself was already removed by name via deleteInterfaceOnAgent).
	// Clean any leftover by interface name + agent on both sides, idempotently.
	wgByName := repository.NewWireGuardSQL(db)
	for _, end := range []struct{ agent, name string }{{aAgent, nameA}, {bAgent, nameB}} {
		if strings.TrimSpace(end.agent) == "" {
			continue
		}
		for _, name := range uniqueStrings(end.name, legacyName) {
			if id, e := wgByName.GetInterfaceIDByNameAndAgent(r.Context(), name, end.agent); e == nil && id > 0 {
				_ = wgByName.DeletePeersByInterfaceID(r.Context(), id)
				_ = wgByName.DeleteInterface(r.Context(), id)
			}
		}
	}

	// Mark link as deleted
	_ = repository.NewSiteToSiteSQL(db).MarkLinkDeleted(r.Context(), linkID)

	// Published services lose their way back through this link.
	for _, agentID := range uniqueStrings(aAgent, bAgent) {
		if strings.TrimSpace(agentID) != "" {
			h.gateway.syncPortForwardsToAgent(agentID)
		}
	}

	// Broadcast the updated active-link count to the frontend.
	h.broadcastS2SCount(r.Context())

	recordAccessChange(db, r, "s2s_link_deleted", "site_to_site_link", linkID, ifaceName, map[string]interface{}{"force": force})
	logger.Info("[S2S Wizard] Link %s deleted", linkID)
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Site-to-site link deleted",
	})
}

func (h *SiteToSiteWizardHandler) deleteInterfaceOnAgent(agent *AgentConnection, ifaceName string) error {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "delete_wireguard_interface",
			"arguments": map[string]interface{}{
				"interface": ifaceName,
			},
		},
		RequestID: fmt.Sprintf("del-iface-%s-%d", ifaceName, time.Now().UnixNano()),
	}
	resp, err := h.gateway.sendCommandWithTimeout(agent, msg, 15*time.Second)
	if err != nil {
		logger.Info("[S2S Wizard] Warning: Failed to delete interface %s on agent %s: %v", ifaceName, agent.ID, err)
		return err
	}
	if resp != nil {
		if ok, present := resp.Data["success"].(bool); present && !ok {
			msg, _ := resp.Data["error"].(string)
			if msg == "" {
				msg = "agent reported failure"
			}
			return fmt.Errorf("%s", msg)
		}
	}
	return nil
}

// --- External device config download ---

// handleDownloadExternalConfig returns the generated WireGuard .conf for an
// external link side (standard router / FRITZ!Box) as a file download. Only sides
// whose keypair we generated have a stored config; ingested sides keep the
// device's own private key and therefore have no downloadable config here.
func (h *SiteToSiteWizardHandler) handleDownloadExternalConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	linkID := vars["id"]
	side := strings.ToLower(strings.TrimSpace(vars["side"]))
	if side != "a" && side != "b" {
		h.sendError(w, http.StatusBadRequest, "side must be 'a' or 'b'")
		return
	}

	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	endpointType, encConfig, err := s2s.GetLinkExternalConfig(r.Context(), linkID, side)
	if err != nil {
		h.sendError(w, http.StatusNotFound, "link side not found: "+err.Error())
		return
	}
	if !isExternalEndpoint(endpointType) {
		h.sendError(w, http.StatusBadRequest, "this side is a Privycs agent, not an external device")
		return
	}
	if encConfig == "" {
		// Manual/ingest external side (e.g. a FRITZ!Box that keeps its OWN keypair):
		// no full .conf is stored. Render just the [Peer] block the user adds to the
		// device — the remote (agent) side as the device must see it. Importing only
		// this peer avoids the FRITZ!OS "a key pair already exists" conflict (no
		// foreign [Interface] key in the file).
		peerSide := "a"
		if side == "a" {
			peerSide = "b"
		}
		block, berr := h.renderExternalPeerBlock(r.Context(), linkID, peerSide)
		if berr != nil {
			h.sendError(w, http.StatusNotFound, "cannot render peer block: "+berr.Error())
			return
		}
		filename := fmt.Sprintf("%s-peer.conf", sanitizeInterfaceName(linkID))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(block))
		return
	}

	// Decrypt at-rest (tolerant: legacy plaintext passes through unchanged).
	conf := encConfig
	if fieldEncryptionManager != nil {
		if dec, derr := fieldEncryptionManager.decryptKey(encConfig); derr == nil {
			conf = dec
		}
	}

	filename := fmt.Sprintf("%s-%s.conf", sanitizeInterfaceName(linkID), side)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(conf))
}

// renderExternalPeerBlock builds the WireGuard [Peer] block for one side of a link
// (the agent), as the external device on the other side must see it. Used as a
// downloadable snippet for manual/ingest external devices (e.g. a FRITZ!Box that
// keeps its own keypair and only needs the new peer ADDED to its existing
// interface). AllowedIPs use the agent's transit /32 + its real LAN subnets.
func (h *SiteToSiteWizardHandler) renderExternalPeerBlock(ctx context.Context, linkID, peerSide string) (string, error) {
	if peerSide != "a" && peerSide != "b" {
		return "", fmt.Errorf("invalid side %q", peerSide)
	}
	db := h.gateway.connectionPool.GetDB()
	// #nosec G201 -- peerSide is validated to 'a'|'b' above; linkID is parameterized
	q := fmt.Sprintf(`SELECT site_%[1]s_public_key, site_%[1]s_endpoint, site_%[1]s_subnet,
	                  site_%[1]s_lan_networks, site_%[1]s_agent_id, site_%[1]s_interface_id, link_name
	                  FROM site_to_site_links WHERE id = $1`, peerSide)
	var pub, endpoint, subnet, lan, agentID sql.NullString
	var ifaceID sql.NullInt64
	var linkName string
	if err := db.QueryRowContext(ctx, q, linkID).Scan(&pub, &endpoint, &subnet, &lan, &agentID, &ifaceID, &linkName); err != nil {
		return "", err
	}

	pubKey := strings.TrimSpace(pub.String)
	ep := strings.TrimSpace(endpoint.String)

	// Agent sides do NOT persist their identity on the link record — their public
	// key + listen port live on the deployed interface. Read them from there (by
	// interface_id, else by interface name + agent) and derive the dial endpoint.
	if pubKey == "" || ep == "" {
		var ifacePub sql.NullString
		var ifacePort sql.NullInt64
		if ifaceID.Valid {
			_ = db.QueryRowContext(ctx, `SELECT public_key, listen_port FROM wireguard_interfaces WHERE id = $1`, ifaceID.Int64).Scan(&ifacePub, &ifacePort)
		}
		if strings.TrimSpace(ifacePub.String) == "" && agentID.String != "" {
			for _, name := range uniqueStrings(s2sEndBaseName(linkName, peerSide), sanitizeInterfaceName(linkName)) {
				_ = db.QueryRowContext(ctx, `SELECT id, public_key, listen_port FROM wireguard_interfaces WHERE interface_name = $1 AND agent_id = $2 LIMIT 1`, name, agentID.String).Scan(&ifaceID, &ifacePub, &ifacePort)
				if strings.TrimSpace(ifacePub.String) != "" {
					break
				}
			}
		}
		if pubKey == "" {
			pubKey = strings.TrimSpace(ifacePub.String)
		}
		if ep == "" && agentID.String != "" && ifacePort.Valid && ifacePort.Int64 > 0 {
			if host := h.detectEndpoint(agentID.String); host != "" {
				ep = s2sEndpoint(host, int(ifacePort.Int64))
			}
		}
	}
	if pubKey == "" {
		return "", fmt.Errorf("the agent side has no public key yet — deploy the link first")
	}

	// AllowedIPs (sanitized): the agent's tunnel transit /32 — always present, so the
	// block stays valid even when no LAN networks are configured — plus every REAL,
	// valid LAN subnet behind the agent. Empty/invalid entries are dropped and
	// duplicates collapsed so the rendered AllowedIPs line is always well-formed.
	seen := map[string]bool{}
	var allowed []string
	add := func(cidr string) {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" || seen[cidr] {
			return
		}
		if _, err := netip.ParsePrefix(cidr); err != nil {
			return
		}
		seen[cidr] = true
		allowed = append(allowed, cidr)
	}
	if p, e := netip.ParsePrefix(strings.TrimSpace(subnet.String)); e == nil {
		add(p.Addr().String() + "/32")
	}
	for _, n := range strings.Split(lan.String, ",") {
		add(n)
	}
	if len(allowed) == 0 {
		return "", fmt.Errorf("the agent side has no transit or LAN networks to announce")
	}

	psk, err := h.externalBlockPSK(ctx, linkID, peerSide, agentID.String, ifaceID.Int64)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	wl := func(s string) { b.WriteString(s); b.WriteByte('\n') }
	wl("[Peer]")
	wl("PublicKey = " + pubKey)
	if psk != "" {
		wl("PresharedKey = " + psk)
	}
	wl("AllowedIPs = " + strings.Join(allowed, ", "))
	if ep != "" {
		wl("Endpoint = " + ep)
	}
	wl("PersistentKeepalive = 25")
	return b.String(), nil
}

// --- Available Agents ---

func (h *SiteToSiteWizardHandler) handleAvailableAgents(w http.ResponseWriter, r *http.Request) {
	h.gateway.agentsMutex.RLock()
	defer h.gateway.agentsMutex.RUnlock()

	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	var agents []map[string]interface{}

	for id, agent := range h.gateway.agents {
		if agent == nil {
			continue
		}
		// Skip the virtual standalone pseudo-agent (privycs-system, no WebSocket):
		// it is not a real site and cannot be a site-to-site endpoint.
		if agent.IsSystemAgent && agent.Conn == nil {
			continue
		}
		hostname, publicIP, _ := s2s.GetAgentHostnameAndIP(r.Context(), id)

		agents = append(agents, map[string]interface{}{
			"agent_id":  id,
			"hostname":  hostname,
			"public_ip": publicIP,
			"connected": true,
		})
	}
	if agents == nil {
		agents = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"agents":  agents,
	})
}

// --- Suggest Subnet ---

// s2sTunnelPoolBase returns the first two octets of the operator-configured
// site-to-site tunnel /16 pool (server_settings.s2s_tunnel_pool_cidr), e.g.
// (10, 100) for "10.100.0.0/16". Falls back to the documented default pool when
// no settings row exists yet or the stored value is unparseable.
func (h *SiteToSiteWizardHandler) s2sTunnelPoolBase(ctx context.Context) (int, int) {
	var stored sql.NullString
	_ = h.gateway.connectionPool.GetDB().QueryRowContext(ctx,
		"SELECT s2s_tunnel_pool_cidr FROM server_settings ORDER BY id LIMIT 1").Scan(&stored)
	ip, _, err := net.ParseCIDR(strings.TrimSpace(stored.String))
	if err != nil || ip.To4() == nil {
		ip, _, _ = net.ParseCIDR(defaultS2STunnelPool) // const, always a valid /16
	}
	b := ip.To4()
	return int(b[0]), int(b[1])
}

func (h *SiteToSiteWizardHandler) handleSuggestSubnet(w http.ResponseWriter, r *http.Request) {
	// The tunnel-network pool is an operator-configurable /16 (no hardcoded
	// 10.100); hand out one /24 within it.
	o1, o2 := h.s2sTunnelPoolBase(r.Context())
	poolPrefix := fmt.Sprintf("%d.%d", o1, o2)
	firstSubnet := fmt.Sprintf("%s.50.0/24", poolPrefix)

	rows, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).ListInterfaceAddressesRows(r.Context())
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to read the used networks")
		return
	}
	defer rows.Close()

	usedThirdOctets := make(map[int]bool)
	for rows.Next() {
		var addr string
		if err := rows.Scan(&addr); err == nil {
			// Only track /24s that fall inside the configured tunnel /16.
			parts := strings.Split(strings.Split(addr, "/")[0], ".")
			if len(parts) >= 3 && parts[0] == strconv.Itoa(o1) && parts[1] == strconv.Itoa(o2) {
				if octet, err := strconv.Atoi(parts[2]); err == nil {
					usedThirdOctets[octet] = true
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to read the used networks")
		return
	}

	// Find the next free /24 within the configured /16.
	for i := 50; i < 250; i++ {
		if !usedThirdOctets[i] {
			h.sendJSON(w, http.StatusOK, map[string]interface{}{
				"success": true,
				"subnet":  fmt.Sprintf("%s.%d.0/24", poolPrefix, i),
			})
			return
		}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{"success": true, "subnet": firstSubnet})
}

// s2sNullableID returns the value of n, or nil when it is NULL.
func s2sNullableID(n sql.NullInt64) interface{} {
	if !n.Valid {
		return nil
	}
	return n.Int64
}
