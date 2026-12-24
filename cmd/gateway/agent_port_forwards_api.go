package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// AGENT PORT FORWARDS API (inbound ingress)
// ============================================================================
//
// Per-agent inbound port-forwarding (ingress) CRUD. All endpoints sit under the
// existing /api/v1/routing prefix and are registered from
// RegisterAgentPortForwardsAPIRoutes(), wired into RegisterRoutingAPIRoutes()
// so auth + rate-limiting come for free.
//
//   GET    /api/v1/routing/agents/{agentId}/port-forwards                list
//   POST   /api/v1/routing/agents/{agentId}/port-forwards                create
//   GET    /api/v1/routing/agents/{agentId}/port-forwards/{id}           get
//   PUT    /api/v1/routing/agents/{agentId}/port-forwards/{id}           update
//   PATCH  /api/v1/routing/agents/{agentId}/port-forwards/{id}/enabled   toggle
//   DELETE /api/v1/routing/agents/{agentId}/port-forwards/{id}           delete
//   POST   /api/v1/routing/agents/{agentId}/port-forwards/sync           manual push
//
// Mutations trigger an asynchronous port_forward_sync push to the agent if it's
// connected -- analogous to triggerIPRulesResync(). The agent does the delta
// reconciliation against the kernel (add-only).
//
// ============================================================================

// portForwardDenylistPorts are listen ports a forward may NEVER claim on the
// Relay (H9): DNS (53), SSH (22), the Privycs gateway (8090), and IKE/IPSec
// (500, 4500). The agent's own WireGuard listen ports are added dynamically per
// request. Claiming any of these would collide with an existing critical
// listener on the host.
var portForwardDenylistPorts = map[int]string{
	53:   "DNS",
	22:   "SSH",
	8090: "Privycs gateway",
	500:  "IKE (IPSec)",
	4500: "IKE NAT-T (IPSec)",
}

// RegisterAgentPortForwardsAPIRoutes wires the routes onto the existing
// /api/v1/routing subrouter. Called from RegisterRoutingAPIRoutes.
func RegisterAgentPortForwardsAPIRoutes(
	routingRouter *mux.Router,
	repo *AgentPortForwardsRepository,
	gateway *Gateway,
	authMiddleware func(http.HandlerFunc) http.HandlerFunc,
) {
	base := "/agents/{agentId}/port-forwards"

	routingRouter.HandleFunc(base, authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleListAgentPortForwards(w, r, repo, gateway)
	})).Methods("GET")

	routingRouter.HandleFunc(base, authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleCreateAgentPortForward(w, r, repo, gateway)
	})).Methods("POST")

	routingRouter.HandleFunc(base+"/sync", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleTriggerAgentPortForwardsSync(w, r, gateway)
	})).Methods("POST")

	routingRouter.HandleFunc(base+"/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleGetAgentPortForward(w, r, repo)
	})).Methods("GET")

	routingRouter.HandleFunc(base+"/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleUpdateAgentPortForward(w, r, repo, gateway)
	})).Methods("PUT")

	routingRouter.HandleFunc(base+"/{id}/enabled", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleSetAgentPortForwardEnabled(w, r, repo, gateway)
	})).Methods("PATCH")

	routingRouter.HandleFunc(base+"/{id}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		handleDeleteAgentPortForward(w, r, repo, gateway)
	})).Methods("DELETE")

	logger.Info("[AgentPortForwardsAPI] Registered port-forward routes under /api/v1/routing/agents/{agentId}/port-forwards")
}

// ----------------------------------------------------------------------------
// Handlers
// ----------------------------------------------------------------------------

func handleListAgentPortForwards(w http.ResponseWriter, r *http.Request, repo *AgentPortForwardsRepository, gw *Gateway) {
	agentID := strings.TrimSpace(mux.Vars(r)["agentId"])
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Agent ID is required", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	forwards, err := repo.ListForAgent(ctx, agentID, false /* include disabled */)
	if err != nil {
		logger.Error("[AgentPortForwardsAPI] List failed for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list port forwards", err)
		return
	}

	links, err := portForwardLinks(ctx, repo.connectionPool.GetDB(), agentID)
	if err != nil {
		logger.Error("[AgentPortForwardsAPI] %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list port forwards", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    gw.portForwardViews(forwards, links),
		"count":   len(forwards),
	})
}

func handleGetAgentPortForward(w http.ResponseWriter, r *http.Request, repo *AgentPortForwardsRepository) {
	vars := mux.Vars(r)
	id, err := parsePortForwardID(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid port-forward ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	fwd, err := repo.Get(ctx, id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Port forward not found", nil)
		return
	}
	if err != nil {
		logger.Error("[AgentPortForwardsAPI] Get failed for forward %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get port forward", err)
		return
	}

	// Path agent ID must match the row's agent ID -- prevents cross-agent
	// enumeration via a guessed ID.
	if strings.TrimSpace(vars["agentId"]) != fwd.AgentID {
		respondWithError(w, http.StatusNotFound, "Port forward not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"data":    fwd,
	})
}

func handleCreateAgentPortForward(w http.ResponseWriter, r *http.Request, repo *AgentPortForwardsRepository, gw *Gateway) {
	agentID := strings.TrimSpace(mux.Vars(r)["agentId"])
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Agent ID is required", nil)
		return
	}

	var fwd AgentPortForward
	if err := json.NewDecoder(r.Body).Decode(&fwd); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Always trust path agent ID -- body's agent_id is ignored.
	fwd.AgentID = agentID

	if err := validatePortForward(&fwd); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// H9: uniqueness + port denylist (checked against live DB state).
	if msg := gatewayHostPortConflict(gw, fwd.AgentID, fwd.ListenPort); msg != "" {
		respondWithError(w, http.StatusConflict, msg, nil)
		return
	}
	if err := checkPortForwardConflicts(ctx, repo, &fwd, 0); err != nil {
		respondWithError(w, http.StatusConflict, err.Error(), nil)
		return
	}

	if err := repo.Create(ctx, &fwd); err != nil {
		logger.Error("[AgentPortForwardsAPI] Create failed for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create port forward", err)
		return
	}

	connected := pushPortForwards(gw, agentID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	respondRoutingJSON(w, map[string]interface{}{
		"success":      true,
		"data":         fwd,
		"site_offline": !connected,
	})
}

func handleUpdateAgentPortForward(w http.ResponseWriter, r *http.Request, repo *AgentPortForwardsRepository, gw *Gateway) {
	vars := mux.Vars(r)
	agentID := strings.TrimSpace(vars["agentId"])
	id, err := parsePortForwardID(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid port-forward ID", nil)
		return
	}

	var fwd AgentPortForward
	if err := json.NewDecoder(r.Body).Decode(&fwd); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	fwd.ID = id
	fwd.AgentID = agentID

	if err := validatePortForward(&fwd); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Confirm the row exists AND belongs to this agent before writing.
	existing, err := repo.Get(ctx, id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Port forward not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load port forward", err)
		return
	}
	if existing.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "Port forward not found", nil)
		return
	}

	// H9: uniqueness + denylist, excluding this row from the uniqueness check.
	if msg := gatewayHostPortConflict(gw, fwd.AgentID, fwd.ListenPort); msg != "" {
		respondWithError(w, http.StatusConflict, msg, nil)
		return
	}
	if err := checkPortForwardConflicts(ctx, repo, &fwd, id); err != nil {
		respondWithError(w, http.StatusConflict, err.Error(), nil)
		return
	}

	if err := repo.Update(ctx, &fwd); err != nil {
		logger.Error("[AgentPortForwardsAPI] Update failed for forward %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update port forward", err)
		return
	}

	connected := pushPortForwards(gw, agentID)

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success":      true,
		"data":         fwd,
		"site_offline": !connected,
	})
}

func handleDeleteAgentPortForward(w http.ResponseWriter, r *http.Request, repo *AgentPortForwardsRepository, gw *Gateway) {
	vars := mux.Vars(r)
	agentID := strings.TrimSpace(vars["agentId"])
	id, err := parsePortForwardID(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid port-forward ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	existing, err := repo.Get(ctx, id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Port forward not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load port forward", err)
		return
	}
	if existing.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "Port forward not found", nil)
		return
	}

	if err := repo.Delete(ctx, id); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete port forward", err)
		return
	}

	connected := pushPortForwards(gw, agentID)

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success":      true,
		"deleted":      id,
		"site_offline": !connected,
	})
}

func handleSetAgentPortForwardEnabled(
	w http.ResponseWriter, r *http.Request,
	repo *AgentPortForwardsRepository, gw *Gateway,
) {
	vars := mux.Vars(r)
	agentID := strings.TrimSpace(vars["agentId"])
	id, err := parsePortForwardID(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid port-forward ID", nil)
		return
	}

	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	existing, err := repo.Get(ctx, id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Port forward not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load port forward", err)
		return
	}
	if existing.AgentID != agentID {
		respondWithError(w, http.StatusNotFound, "Port forward not found", nil)
		return
	}

	if err := repo.SetEnabled(ctx, id, body.Enabled); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to toggle port forward", err)
		return
	}

	connected := pushPortForwards(gw, agentID)

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success":      true,
		"enabled":      body.Enabled,
		"site_offline": !connected,
	})
}

func handleTriggerAgentPortForwardsSync(w http.ResponseWriter, r *http.Request, gw *Gateway) {
	agentID := strings.TrimSpace(mux.Vars(r)["agentId"])
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "Agent ID is required", nil)
		return
	}

	go gw.pushPortForwardsToLinkedSites(agentID)
	if err := gw.triggerPortForwardResync(agentID); err != nil {
		if err == ErrAgentNotFound {
			respondSiteOffline(w)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to trigger sync", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	respondRoutingJSON(w, map[string]interface{}{
		"success": true,
		"queued":  true,
	})
}

// ----------------------------------------------------------------------------
// Validation
// ----------------------------------------------------------------------------

// parsePortForwardID parses the serial ID path segment. Returns an error for
// non-numeric or non-positive input so the handler returns a clean 400.
func parsePortForwardID(s string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid id")
	}
	return id, nil
}

// validatePortForward enforces the API contract -- a superset of the DB CHECKs
// so we return clean 400s instead of opaque pg constraint errors. Field-shape
// only; DB-stateful checks (uniqueness, denylist) live in
// checkPortForwardConflicts.
func validatePortForward(fwd *AgentPortForward) error {
	fwd.Protocol = strings.ToLower(strings.TrimSpace(fwd.Protocol))
	if fwd.Protocol != "tcp" && fwd.Protocol != "udp" {
		return fmt.Errorf("protocol must be one of: tcp, udp")
	}

	if fwd.ListenPort < 1 || fwd.ListenPort > 65535 {
		return fmt.Errorf("listen_port must be between 1 and 65535")
	}
	if fwd.DestPort < 1 || fwd.DestPort > 65535 {
		return fmt.Errorf("dest_port must be between 1 and 65535")
	}

	// target_kind defaults to "ip" (a raw dest_ip target).
	fwd.TargetKind = strings.TrimSpace(fwd.TargetKind)
	if fwd.TargetKind == "" {
		fwd.TargetKind = "ip"
	}
	switch fwd.TargetKind {
	case "ip", "peer", "agent":
	default:
		return fmt.Errorf("target_kind must be one of: ip, peer, agent")
	}

	// dest_ip is a bare IP fed into the agent's `iptables ... --to-destination`
	// / `ip route ... via` later -- validate shape as an injection pre-filter.
	fwd.DestIP = strings.TrimSpace(fwd.DestIP)
	if fwd.DestIP == "" {
		return fmt.Errorf("dest_ip is required")
	}
	if isIP, _, err := security.ValidateIPOrCIDR(fwd.DestIP); err != nil || !isIP {
		return fmt.Errorf("dest_ip must be a valid IP address")
	}

	// dest_ipv6 is the OPTIONAL IPv6 leg for a dual-stack service (either/or/both is
	// expressed by which dest addresses are set). It must be a bare IPv6 address, and is
	// only meaningful when dest_ip is IPv4 -- an IPv6-only forward puts its address in
	// dest_ip. An empty value normalises to NULL.
	if fwd.DestIPv6 != nil {
		v := strings.TrimSpace(*fwd.DestIPv6)
		if v == "" {
			fwd.DestIPv6 = nil
		} else {
			if isIP, _, err := security.ValidateIPOrCIDR(v); err != nil || !isIP {
				return fmt.Errorf("dest_ipv6 must be a valid IP address")
			}
			if !strings.Contains(v, ":") {
				return fmt.Errorf("dest_ipv6 must be an IPv6 address")
			}
			if strings.Contains(fwd.DestIP, ":") {
				return fmt.Errorf("dest_ipv6 cannot be combined with an IPv6 dest_ip; for IPv6-only put the address in dest_ip")
			}
			fwd.DestIPv6 = &v
		}
	}

	fwd.WGInterface = strings.TrimSpace(fwd.WGInterface)
	if fwd.WGInterface == "" {
		return fmt.Errorf("wg_interface is required")
	}
	if err := security.ValidateInterface(fwd.WGInterface); err != nil {
		return fmt.Errorf("wg_interface invalid: %w", err)
	}

	if err := validatePortForwardFamilies(fwd); err != nil {
		return err
	}

	if fwd.Description != nil {
		if len(*fwd.Description) > 500 {
			return fmt.Errorf("description must be 500 characters or fewer")
		}
	}

	// Multi-hop paths (Phase 2) reference agent IDs -- reject empty entries so a
	// malformed path can't produce a dangling hop.
	for _, hop := range fwd.HopAgentIDs {
		if strings.TrimSpace(hop) == "" {
			return fmt.Errorf("hop_agent_ids must not contain empty entries")
		}
	}

	return nil
}

// validatePortForwardFamilies checks that every address family a service is
// published on has a target and, if there is an allowlist, an entry in it.
func validatePortForwardFamilies(fwd *AgentPortForward) error {
	destIsV6 := strings.Contains(fwd.DestIP, ":")
	has := map[string]bool{"v4": !destIsV6, "v6": destIsV6 || fwd.DestIPv6 != nil}

	fwd.ListenFamily = strings.TrimSpace(fwd.ListenFamily)
	var families []string
	switch fwd.ListenFamily {
	case "": // whatever the targets offer
		for _, family := range []string{"v4", "v6"} {
			if has[family] {
				families = append(families, family)
			}
		}
		fwd.ListenFamily = "both"
		if len(families) == 1 {
			fwd.ListenFamily = families[0]
		}
	case "v4", "v6":
		families = []string{fwd.ListenFamily}
	case "both":
		families = []string{"v4", "v6"}
	default:
		return fmt.Errorf("listen_family must be one of: v4, v6, both")
	}
	for _, family := range families {
		if !has[family] {
			return fmt.Errorf("a service published on IP%s needs a target with an IP%s address", family, family)
		}
	}

	// The allowlist ends up in the "-s" of the site's iptables rules.
	if fwd.SourceCIDR == nil || strings.Trim(*fwd.SourceCIDR, " ,") == "" {
		fwd.SourceCIDR = nil
		return nil
	}
	var sources []string
	allows := map[string]bool{}
	for _, source := range strings.Split(*fwd.SourceCIDR, ",") {
		if source = strings.TrimSpace(source); source == "" {
			continue
		}
		if _, _, err := security.ValidateIPOrCIDR(source); err != nil {
			return fmt.Errorf("source_cidr invalid: %w", err)
		}
		if strings.HasSuffix(source, "/0") {
			return fmt.Errorf("%s allows every source; leave the allowlist empty for that", source)
		}
		family := "v4"
		if strings.Contains(source, ":") {
			family = "v6"
		}
		allows[family] = true
		sources = append(sources, source)
	}
	for _, family := range families {
		if !allows[family] {
			return fmt.Errorf("the service is published on IP%s too, but the source allowlist has no IP%s entry, so nobody could reach it there", family, family)
		}
	}
	list := strings.Join(sources, ", ")
	fwd.SourceCIDR = &list
	return nil
}

// gatewayHostPortConflict refuses the ports the gateway host itself serves
// when the forward is on the site that runs on that host: nginx (80/443, the
// console and Web Access) and the gateway's own port. A forward there
// redirected the console away. Other sites may publish 80/443.
func gatewayHostPortConflict(gw *Gateway, agentID string, port int) string {
	if gw == nil {
		return ""
	}
	gw.agentsMutex.RLock()
	agent := gw.agents[agentID]
	gw.agentsMutex.RUnlock()
	if agent == nil || !agent.IsSystemAgent {
		return ""
	}
	switch {
	case port == 80 || port == 443:
		return fmt.Sprintf("listen_port %d is used by the console on this host (nginx)", port)
	case gw.config != nil && port == gw.config.Port:
		return fmt.Sprintf("listen_port %d is the Privycs gateway port on this host", port)
	}
	return ""
}

// checkPortForwardConflicts enforces the DB-stateful H9 guarantees: the
// (agent, protocol, listen_port) triple must be unique, and the listen_port
// must not collide with a reserved host port (DNS/SSH/gateway/IKE) or one of
// the agent's own WireGuard listen ports. excludeID is the row being updated
// (0 for create) so an Update doesn't conflict with itself.
func checkPortForwardConflicts(ctx context.Context, repo *AgentPortForwardsRepository, fwd *AgentPortForward, excludeID int) error {
	// Reserved static ports.
	if name, blocked := portForwardDenylistPorts[fwd.ListenPort]; blocked {
		return fmt.Errorf("listen_port %d is reserved (%s) and cannot be forwarded", fwd.ListenPort, name)
	}

	// The agent's own WireGuard listen ports.
	wgPorts, err := repo.AgentWireGuardListenPorts(ctx, fwd.AgentID)
	if err != nil {
		return fmt.Errorf("failed to load agent WireGuard listen ports: %w", err)
	}
	for _, p := range wgPorts {
		if p == fwd.ListenPort {
			return fmt.Errorf("listen_port %d is in use by a WireGuard interface on this agent", fwd.ListenPort)
		}
	}

	// The agent's own OpenVPN listen ports.
	ovpnPorts, err := repo.AgentOpenVPNListenPorts(ctx, fwd.AgentID)
	if err != nil {
		return fmt.Errorf("failed to load agent OpenVPN listen ports: %w", err)
	}
	for _, p := range ovpnPorts {
		if p == fwd.ListenPort {
			return fmt.Errorf("listen_port %d is in use by an OpenVPN interface on this agent", fwd.ListenPort)
		}
	}

	// Uniqueness of (agent, protocol, listen_port).
	inUse, err := repo.ListenPortInUse(ctx, fwd.AgentID, fwd.Protocol, fwd.ListenPort, excludeID)
	if err != nil {
		return fmt.Errorf("failed to check listen_port uniqueness: %w", err)
	}
	if inUse {
		return fmt.Errorf("a %s forward on listen_port %d already exists for this agent", fwd.Protocol, fwd.ListenPort)
	}

	return nil
}
