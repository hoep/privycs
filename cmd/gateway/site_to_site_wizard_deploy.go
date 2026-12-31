package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/netutil"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

func (h *SiteToSiteWizardHandler) deployQuickLink(linkID string, req quickLinkRequest, agentA, agentB *AgentConnection) {
	ctx := context.Background()
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())

	updateStatus := func(status, errMsg string) {
		_ = s2s.UpdateLinkStatus(ctx, status, errMsg, linkID)
	}

	// Each end gets its own unique name, after its direction (max 15 chars).
	ifaceNameA, ifaceNameB := s2sNewEndNames(ctx, h.gateway.connectionPool.GetDB(), req.LinkName)

	// Step 1: Detect endpoints (public IPs)
	endpointA := h.detectEndpoint(req.SiteA.AgentID)
	endpointB := h.detectEndpoint(req.SiteB.AgentID)
	if endpointA == "" || endpointB == "" {
		updateStatus("error", "Failed to detect public IP for one or both agents")
		return
	}

	// Step 2: Find available ports
	portA, err := h.findAvailablePort(req.SiteA.AgentID)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to find a free port on Site A: %v", err))
		return
	}
	portB, err := h.findAvailablePort(req.SiteB.AgentID)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to find a free port on Site B: %v", err))
		return
	}

	// Step 3: Generate WireGuard keys on both agents
	privKeyA, pubKeyA, err := h.generateKeysOnAgent(agentA)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate keys on Site A: %v", err))
		return
	}
	privKeyB, pubKeyB, err := h.generateKeysOnAgent(agentB)
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate keys on Site B: %v", err))
		return
	}
	psk, err := generateWGPresharedKey()
	if err != nil {
		updateStatus("error", fmt.Sprintf("Failed to generate preshared key: %v", err))
		return
	}

	// Step 3b: Parse the user-defined tunnel addresses. Each side's Address is its
	// gateway IP within the SHARED virtual tunnel network (e.g. 10.100.50.254/24),
	// not a LAN subnet. Both sides live in the same network (validated earlier).
	addrA, errA := netip.ParsePrefix(strings.TrimSpace(req.SiteA.Subnet))
	addrB, errB := netip.ParsePrefix(strings.TrimSpace(req.SiteB.Subnet))
	if errA != nil || errB != nil {
		updateStatus("error", fmt.Sprintf("Invalid tunnel address (A=%q B=%q)", req.SiteA.Subnet, req.SiteB.Subnet))
		return
	}
	tunnelNet := addrA.Masked().String()     // the shared virtual network, e.g. 10.100.50.0/24
	peerAIP := addrA.Addr().String() + "/32" // A's tunnel IP as a host route
	peerBIP := addrB.Addr().String() + "/32" // B's tunnel IP as a host route
	aIsServer := req.ServerSide == "a"       // the server listens; the client dials it

	// Step 4: Deploy Site A's interface + peer (Site B as peer). Address is A's
	// full tunnel CIDR so both interfaces are visibly in the same network. The
	// per-side deploy logic is shared with handleUpdateLink via deployLinkSide.
	ifaceIDA, err := h.deployLinkSide(ctx, linkSideParams{
		localAgent:      agentA,
		localAgentID:    req.SiteA.AgentID,
		remoteAgentID:   req.SiteB.AgentID,
		ifaceName:       ifaceNameA,
		listenPort:      portA,
		localPrivKey:    privKeyA,
		localPubKey:     pubKeyA,
		localTransitIP:  req.SiteA.Subnet,
		mtu:             req.MTU,
		linkName:        req.LinkName,
		peerPubKey:      pubKeyB,
		peerEndpoint:    s2sEndpoint(endpointB, portB),
		peerTransitIP:   peerBIP,
		peerLANNetworks: req.SiteB.LANNetworks,
		keepalive:       req.PersistentKeepalive,
		isServer:        aIsServer,
		presharedKey:    psk,
	})
	if err != nil {
		// Site A may have got as far as its interface; remove what exists.
		h.rollbackFailedCreate(ctx, linkID, fmt.Sprintf("Failed to deploy Site A: %v", err),
			s2sCreatedEnd{}, s2sCreatedEnd{agent: agentA, agentID: req.SiteA.AgentID, ifaceName: ifaceNameA, ifaceID: ifaceIDA})
		return
	}
	// Stored right away so a delete finds this end even if the rest fails.
	_ = s2s.UpdateLinkInterfaceIDs(ctx, ifaceIDA, 0, linkID)

	// Step 5: Deploy Site B's interface + peer (Site A as peer).
	ifaceIDB, err := h.deployLinkSide(ctx, linkSideParams{
		localAgent:      agentB,
		localAgentID:    req.SiteB.AgentID,
		remoteAgentID:   req.SiteA.AgentID,
		ifaceName:       ifaceNameB,
		listenPort:      portB,
		localPrivKey:    privKeyB,
		localPubKey:     pubKeyB,
		localTransitIP:  req.SiteB.Subnet,
		mtu:             req.MTU,
		linkName:        req.LinkName,
		peerPubKey:      pubKeyA,
		peerEndpoint:    s2sEndpoint(endpointA, portA),
		peerTransitIP:   peerAIP,
		peerLANNetworks: req.SiteA.LANNetworks,
		keepalive:       req.PersistentKeepalive,
		isServer:        !aIsServer,
		presharedKey:    psk,
	})
	if err != nil {
		h.rollbackFailedCreate(ctx, linkID, fmt.Sprintf("Failed to deploy Site B: %v", err),
			s2sCreatedEnd{agent: agentA, agentID: req.SiteA.AgentID, ifaceName: ifaceNameA, ifaceID: ifaceIDA},
			s2sCreatedEnd{agent: agentB, agentID: req.SiteB.AgentID, ifaceName: ifaceNameB, ifaceID: ifaceIDB})
		return
	}

	// Update link with interface IDs and the shared tunnel network.
	if err := s2s.UpdateLinkInterfaceIDs(ctx, ifaceIDA, ifaceIDB, linkID); err != nil {
		logger.Error("[S2S] Link %s: storing the interface ids failed: %v", linkID, err)
	}
	_ = s2s.UpdateLinkTransit(ctx, tunnelNet, linkID)

	// Step 6: Finalize status from an actual handshake observation (not a blind
	// sleep). Both peers were added successfully above.
	h.finalizeLinkStatus(ctx, linkID, ifaceIDA, pubKeyB, ifaceIDB, pubKeyA)

	// Step 7: Broadcast the updated active-link count to the frontend.
	h.broadcastS2SCount(ctx)

	logger.Info("[S2S Wizard] Link %s deployed: %s <-> %s", req.LinkName, req.SiteA.AgentID, req.SiteB.AgentID)

	// Immediately whitelist both peers' endpoint IPs in each side's CrowdSec list so
	// neither agent can auto-ban the other (e.g. a noisy Suricata ICMP signature) and
	// silently kill the handshake. The periodic reconciler is the safety net.
	h.gateway.reconcileS2SWhitelists(ctx)
}

// mixedSide is a resolved view of one link side for a MIXED deployment (at least
// one external device). It carries (a) what the OTHER side's peer needs (pubKey,
// reachable endpoint, transit /32 + LAN networks) and (b) what THIS side needs to
// render its own .conf when it is an external device whose keypair we generated.
type mixedSide struct {
	external    bool
	profile     string // extProfileStandard | extProfileFritzbox (external only)
	letter      string // "a" | "b"
	agent       *AgentConnection
	agentID     string
	endpoint    string // host:port others dial to reach this side (when it listens)
	listenPort  int    // agent: chosen port; external: port parsed from its endpoint
	privKey     string // present for agent sides and for GENERATED external sides
	pubKey      string
	transitIP   string // this side's /32 host route (added to the remote peer's AllowedIPs)
	transitCIDR string // agent interface Address (full tunnel CIDR)
	deviceAddr  string // external [Interface] Address (box LAN IP for fritzbox)
	lanNetworks []string
	generated   bool // external: we minted the keypair -> a downloadable .conf exists
	isServer    bool // this side LISTENS (server); the other dials it
}

// resolveMixedSide resolves one side of a mixed link. Agent sides detect their
// endpoint, pick a port and mint keys ON the agent. External sides either ingest
// the device's existing public key, or generate a fresh keypair we can render into
// a downloadable .conf.
func (h *SiteToSiteWizardHandler) resolveMixedSide(side quickLinkSide, letter string, external bool, serverSide string) (mixedSide, error) {
	ms := mixedSide{
		external:    external,
		letter:      letter,
		lanNetworks: side.LANNetworks,
		isServer:    serverSide == letter,
	}

	if !external {
		h.gateway.agentsMutex.RLock()
		ms.agent = h.gateway.agents[side.AgentID]
		h.gateway.agentsMutex.RUnlock()
		ms.agentID = side.AgentID
		ms.endpoint = h.detectEndpoint(side.AgentID)
		if ms.endpoint == "" {
			return ms, fmt.Errorf("failed to detect public IP for agent %s", side.AgentID)
		}
		port, err := h.findAvailablePort(side.AgentID)
		if err != nil {
			return ms, fmt.Errorf("find a free port on agent %s: %w", side.AgentID, err)
		}
		ms.listenPort = port
		ms.endpoint = s2sEndpoint(ms.endpoint, port)
		if strings.TrimSpace(side.PrivateKey) != "" {
			// Agent-as-client: adopt the private key from an uploaded device config
			// (the device already trusts the matching public key).
			pub, err := wgPublicFromPrivate(side.PrivateKey)
			if err != nil {
				return ms, fmt.Errorf("invalid uploaded private key: %w", err)
			}
			ms.privKey, ms.pubKey = strings.TrimSpace(side.PrivateKey), pub
		} else {
			priv, pub, err := h.generateKeysOnAgent(ms.agent)
			if err != nil {
				return ms, fmt.Errorf("key generation failed: %w", err)
			}
			ms.privKey, ms.pubKey = priv, pub
		}
		addr, err := netip.ParsePrefix(strings.TrimSpace(side.Subnet))
		if err != nil {
			return ms, fmt.Errorf("invalid tunnel address %q: %w", side.Subnet, err)
		}
		ms.transitCIDR = side.Subnet
		ms.transitIP = addr.Addr().String() + "/32"
		return ms, nil
	}

	// External device.
	ms.profile = side.EndpointType
	ms.deviceAddr = side.DeviceAddress
	ms.endpoint = strings.TrimSpace(side.Endpoint)

	// The agent peer routes to this device via the device address as a /32 host
	// route (plus its LAN networks). Accept both CIDR and bare-IP device addresses.
	if a, err := netip.ParsePrefix(strings.TrimSpace(side.DeviceAddress)); err == nil {
		ms.transitIP = a.Addr().String() + "/32"
	} else if a, err := netip.ParseAddr(strings.TrimSpace(side.DeviceAddress)); err == nil {
		ms.transitIP = a.String() + "/32"
	}

	if side.PublicKey != "" {
		ms.pubKey = side.PublicKey // ingest: the device keeps its own private key
	} else {
		priv, pub, err := generateWGKeyPair() // generate: mint the device identity
		if err != nil {
			return ms, fmt.Errorf("key generation failed: %w", err)
		}
		ms.privKey, ms.pubKey, ms.generated = priv, pub, true
	}

	// When the device LISTENS (agent dials it), derive its listen port from the
	// user-provided endpoint (e.g. <id>.myfritz.net:51820).
	if ms.isServer && ms.endpoint != "" {
		if _, portStr, err := net.SplitHostPort(ms.endpoint); err == nil {
			if p, err := strconv.Atoi(portStr); err == nil {
				ms.listenPort = p
			}
		}
	}
	return ms, nil
}

// deployQuickLinkMixed deploys a link where at least one side is an external
// device. It deploys only the agent side(s) (the external device is configured by
// the user importing the generated/used .conf), and stores each external side's
// identity plus an encrypted, downloadable .conf when we generated its keypair.
// The both-agent path stays in deployQuickLink, byte-identical.
func (h *SiteToSiteWizardHandler) deployQuickLinkMixed(linkID string, req quickLinkRequest, extA, extB bool) {
	ctx := context.Background()
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	updateStatus := func(status, errMsg string) { _ = s2s.UpdateLinkStatus(ctx, status, errMsg, linkID) }

	ifaceNameA, ifaceNameB := s2sNewEndNames(ctx, h.gateway.connectionPool.GetDB(), req.LinkName)

	sideA, err := h.resolveMixedSide(req.SiteA, "a", extA, req.ServerSide)
	if err != nil {
		updateStatus("error", "Site A: "+err.Error())
		return
	}
	sideB, err := h.resolveMixedSide(req.SiteB, "b", extB, req.ServerSide)
	if err != nil {
		updateStatus("error", "Site B: "+err.Error())
		return
	}

	// An external side in manual/ingest mode supplies no DeviceAddress, so its
	// tunnel transit /32 was never derived. Without it the agent peer's AllowedIPs
	// can come out empty, which `wg setconf` rejects ("Line unrecognized: AllowedIPs=").
	// Derive it from the agent side's transit CIDR: the host the agent does not use.
	if sideA.external && strings.TrimSpace(sideA.transitIP) == "" {
		if ip, e := netutil.PeerHostFromTransit(sideB.transitCIDR); e == nil {
			sideA.transitIP = ip
		}
	}
	if sideB.external && strings.TrimSpace(sideB.transitIP) == "" {
		if ip, e := netutil.PeerHostFromTransit(sideA.transitCIDR); e == nil {
			sideB.transitIP = ip
		}
	}

	psk, err := mixedLinkPSK(req, sideA, sideB)
	if err != nil {
		updateStatus("error", err.Error())
		return
	}

	endA := s2sCreatedEnd{agent: sideA.agent, agentID: sideA.agentID, ifaceName: ifaceNameA}
	endB := s2sCreatedEnd{agent: sideB.agent, agentID: sideB.agentID, ifaceName: ifaceNameB}
	if sideA.external {
		endA = s2sCreatedEnd{}
	}
	if sideB.external {
		endB = s2sCreatedEnd{}
	}
	ifaceIDA, err := h.applyMixedSide(ctx, linkID, ifaceNameA, req, sideA, sideB, psk)
	if err != nil {
		endA.ifaceID = ifaceIDA
		h.rollbackFailedCreate(ctx, linkID, "Site A: "+err.Error(), s2sCreatedEnd{}, endA)
		return
	}
	endA.ifaceID = ifaceIDA
	if ifaceIDA > 0 {
		_ = s2s.UpdateLinkInterfaceIDs(ctx, ifaceIDA, 0, linkID)
	}
	ifaceIDB, err := h.applyMixedSide(ctx, linkID, ifaceNameB, req, sideB, sideA, psk)
	if err != nil {
		endB.ifaceID = ifaceIDB
		h.rollbackFailedCreate(ctx, linkID, "Site B: "+err.Error(), endA, endB)
		return
	}

	if ifaceIDA > 0 || ifaceIDB > 0 {
		if err := s2s.UpdateLinkInterfaceIDs(ctx, ifaceIDA, ifaceIDB, linkID); err != nil {
			logger.Error("[S2S] Link %s: storing the interface ids failed: %v", linkID, err)
		}
	}
	// Record the shared tunnel network from whichever side is an agent.
	for _, cidr := range []string{sideA.transitCIDR, sideB.transitCIDR} {
		if cidr == "" {
			continue
		}
		if p, e := netip.ParsePrefix(cidr); e == nil {
			_ = s2s.UpdateLinkTransit(ctx, p.Masked().String(), linkID)
			break
		}
	}

	// If there is an agent side, poll for an actual handshake (the user may have
	// already imported the device config); otherwise just mark it ready.
	if ifaceIDA > 0 || ifaceIDB > 0 {
		h.finalizeLinkStatus(ctx, linkID, ifaceIDA, sideB.pubKey, ifaceIDB, sideA.pubKey)
	} else {
		updateStatus("deploying", "External device configs generated; import them on both routers")
	}

	h.broadcastS2SCount(ctx)
	logger.Info("[S2S Wizard] Mixed link %s deployed (extA=%v extB=%v)", req.LinkName, extA, extB)

	// Whitelist both peers' endpoint IPs immediately (see deployQuickLink).
	h.gateway.reconcileS2SWhitelists(ctx)
}

// applyMixedSide deploys/persists ONE side of a mixed link. Agent sides deploy the
// routing interface + the single remote peer and return the interface DB id.
// External sides persist their identity (+ an encrypted downloadable .conf when we
// generated their keypair) and return 0.
func (h *SiteToSiteWizardHandler) applyMixedSide(ctx context.Context, linkID, ifaceName string, req quickLinkRequest, self, peer mixedSide, psk string) (int, error) {
	if !self.external {
		return h.deployLinkSide(ctx, linkSideParams{
			localAgent:      self.agent,
			localAgentID:    self.agentID,
			remoteAgentID:   peerLabel(peer),
			ifaceName:       ifaceName,
			listenPort:      self.listenPort,
			localPrivKey:    self.privKey,
			localPubKey:     self.pubKey,
			localTransitIP:  self.transitCIDR,
			mtu:             req.MTU,
			linkName:        req.LinkName,
			peerPubKey:      peer.pubKey,
			peerEndpoint:    peer.endpoint,
			peerTransitIP:   peer.transitIP,
			peerLANNetworks: peer.lanNetworks,
			keepalive:       req.PersistentKeepalive,
			isServer:        self.isServer,
			peerIsExternal:  peer.external,
			presharedKey:    psk,
		})
	}

	// External side: persist identity, and render+encrypt a downloadable .conf when
	// we generated the keypair (ingested configs keep the device's own private key).
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	encConfig := ""
	if self.generated {
		keepalive := req.PersistentKeepalive
		if keepalive <= 0 {
			keepalive = 25
		}
		// Far-side destinations only: the peer's tunnel /32 + the networks behind it.
		far := append([]string{peer.transitIP}, peer.lanNetworks...)
		params := externalConfigParams{
			profile:          self.profile,
			devicePrivateKey: self.privKey,
			deviceAddress:    self.deviceAddr,
			serverPublicKey:  peer.pubKey,
			presharedKey:     psk,
			allowedIPs:       far,
		}
		if self.isServer {
			params.deviceListenPort = self.listenPort // device waits; agent dials it
		} else {
			params.serverEndpoint = peer.endpoint // device dials the agent
			params.persistentKeepalive = keepalive
		}
		rendered := generateExternalWGConfig(params)
		if fieldEncryptionManager != nil {
			enc, err := fieldEncryptionManager.EncryptKey(rendered)
			if err != nil {
				return 0, fmt.Errorf("failed to encrypt external config: %w", err)
			}
			encConfig = enc
		} else {
			encConfig = rendered // no field encryption configured (dev); decrypt is tolerant
		}
	}

	if err := s2s.UpdateLinkExternalSide(ctx, linkID, self.letter, self.profile, self.pubKey, self.endpoint, self.deviceAddr, encConfig); err != nil {
		return 0, fmt.Errorf("failed to persist external side: %w", err)
	}
	return 0, nil
}

// linkSideParams carries everything needed to (re)deploy ONE side of a
// site-to-site link: the local routing interface plus the single remote peer.
type linkSideParams struct {
	localAgent     *AgentConnection
	localAgentID   string
	remoteAgentID  string // the OTHER side's agent (used to name the remote peer)
	ifaceName      string
	listenPort     int
	localPrivKey   string
	localPubKey    string
	localTransitIP string // this side's transit /32 (interface Address)
	mtu            int
	linkName       string

	peerPubKey      string
	peerEndpoint    string // the remote (server) endpoint; only written to the .conf when this side is the client
	peerTransitIP   string // remote side's tunnel /32 (prepended to AllowedIPs)
	peerLANNetworks []string
	keepalive       int
	isServer        bool   // this side LISTENS (no peer Endpoint/keepalive in its .conf); else it dials the server
	peerIsExternal  bool   // the REMOTE side is an external device (router/FRITZ!Box) → this link's routes get the preferred (lower) metric
	presharedKey    string // the link's WireGuard preshared key ("" only for an uploaded device config without one)
}

// deployLinkSide deploys one side of a site-to-site link: it pushes the routing
// interface config (Address = this side's transit /32) and (re)applies the
// single remote peer's AllowedIPs (peer-transit/32 + peer subnet + peer LANs).
// Both deployInterface and addPeerOnAgent are idempotent, so this is safe to
// re-run on edit. Returns the local interface DB id.
func (h *SiteToSiteWizardHandler) deployLinkSide(ctx context.Context, p linkSideParams) (int, error) {
	// AllowedIPs for the single remote peer: its tunnel /32 (so the tunnel link IP
	// is routed) plus the networks behind it. The shared tunnel network itself is
	// covered by this interface's own Address prefix. Filter empties so an
	// external/upload side with no transit /32 (only router AllowedIPs) is clean.
	allowedParts := make([]string, 0, 1+len(p.peerLANNetworks))
	if strings.TrimSpace(p.peerTransitIP) != "" {
		allowedParts = append(allowedParts, strings.TrimSpace(p.peerTransitIP))
	}
	for _, n := range p.peerLANNetworks {
		if t := strings.TrimSpace(n); t != "" {
			allowedParts = append(allowedParts, t)
		}
	}
	allowedIPs := strings.Join(allowedParts, ",")
	if strings.TrimSpace(allowedIPs) == "" {
		// A peer with no AllowedIPs is both useless (no routes) and fatal: `wg setconf`
		// rejects an empty "AllowedIPs =" line and rolls the whole interface back.
		return 0, fmt.Errorf("refusing to deploy peer on %s with empty AllowedIPs: the remote side has neither a tunnel transit /32 nor any LAN networks", p.ifaceName)
	}

	config := InterfaceCreateRequest{
		AgentID:       p.localAgentID,
		InterfaceName: p.ifaceName,
		InterfaceType: "wireguard",
		InterfaceRole: "routing",
		InterfaceMode: "server",
		ListenPort:    p.listenPort,
		PrivateKey:    p.localPrivKey,
		PublicKey:     p.localPubKey,
		Address:       []string{p.localTransitIP},
		MTU:           p.mtu,
		Autostart:     true,
		Description:   fmt.Sprintf("Site-to-Site: %s", p.linkName),
	}

	// Persist the remote peer INSIDE the interface config (survives the agent's
	// config-file sync; a wg-set-only peer is dropped on sync and never connects).
	// Server/client asymmetry: a SERVER side normally waits, so its peer (the client)
	// gets no Endpoint/keepalive; the CLIENT side dials the server. HYBRID exception:
	// when we know the peer's reachable Endpoint (e.g. a FRITZ!Box with a MyFRITZ!/
	// DynDNS address), the agent ALSO dials it + keepalive even in the server role, so
	// the tunnel can come up from either side and the handshake is reliable.
	peerConfig := s2sPeerConfig(p, allowedIPs)

	// Per-link route metric: external (direct device) links are preferred (lower
	// metric) over agent-agent transit links; the listen port is a tiebreaker so two
	// links that route the SAME subnet coexist at distinct metrics and fail over on
	// delete instead of one clobbering the other.
	routeMetric := 1100 + (p.listenPort % 1000)
	if p.peerIsExternal {
		routeMetric = 100 + (p.listenPort % 1000)
	}
	ifaceID, err := h.deployInterface(ctx, p.localAgent, config, peerConfig, routeMetric)
	if err != nil {
		return 0, fmt.Errorf("interface deploy failed: %w", err)
	}

	// Upsert the peer (DB record + idempotent wg set) so status/finalize see it
	// immediately, before the agent's async config sync reports it.
	// From here on the interface exists: errors return its id so the caller
	// can remove or restore it.
	if err := h.addPeerOnAgent(p.localAgent, p.ifaceName, p.peerPubKey, p.peerEndpoint, allowedIPs, p.keepalive, ifaceID, netutil.S2SPeerName(p.linkName, p.remoteAgentID)); err != nil {
		return ifaceID, fmt.Errorf("peer apply failed: %w", err)
	}
	// The live .conf already carries the key; the DB copy keeps it across
	// config rebuilds (interface PUT), so a missing copy fails the deploy.
	if err := h.storeS2SPeerPSK(ctx, p.localAgentID, ifaceID, p.peerPubKey, p.presharedKey); err != nil {
		return ifaceID, fmt.Errorf("preshared key not stored: %w", err)
	}

	return ifaceID, nil
}

// s2sPeerConfig renders the [Peer] block for the remote side of a link,
// including the link's preshared key.
func s2sPeerConfig(p linkSideParams, allowedIPs string) string {
	pskLine := ""
	if p.presharedKey != "" {
		pskLine = "PresharedKey = " + p.presharedKey + "\n"
	}
	if p.isServer && strings.TrimSpace(p.peerEndpoint) == "" {
		return fmt.Sprintf("[Peer]\nPublicKey = %s\n%sAllowedIPs = %s\n",
			p.peerPubKey, pskLine, allowedIPs)
	}
	keepalive := p.keepalive
	if keepalive <= 0 {
		keepalive = 25
	}
	return fmt.Sprintf("[Peer]\nPublicKey = %s\n%sEndpoint = %s\nAllowedIPs = %s\nPersistentKeepalive = %d\n",
		p.peerPubKey, pskLine, p.peerEndpoint, allowedIPs, keepalive)
}

// finalizeLinkStatus sets the link status based on an ACTUAL WireGuard
// handshake observation rather than a blind sleep.
//
// The gateway has no on-demand "wg show" command to an agent; agents stream
// peer metrics (latest handshake) over the WebSocket every ~5-30s, and the
// metrics writer updates wireguard_peers.last_handshake / is_connected. We poll
// that table for up to ~15s. If a recent handshake (within s2sHandshakeWindow)
// is observed on EITHER side, the tunnel is up -> "connected". Otherwise we do
// NOT claim a false "connected": the peers were added successfully, so we leave
// the link in "deploying" with an explanatory note. A later metrics cycle plus
// the standard peer-status pipeline reflects the eventual handshake; an edit or
// re-deploy will re-run this check.
func (h *SiteToSiteWizardHandler) finalizeLinkStatus(ctx context.Context, linkID string, ifaceIDA int, peerPubKeyA string, ifaceIDB int, peerPubKeyB string) {
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	h.gateway.syncPortForwardsOfLink(ctx, linkID)

	const (
		s2sHandshakeWindow = 3 * time.Minute // a handshake newer than this == live
		pollTimeout        = 15 * time.Second
		pollInterval       = 2 * time.Second
	)

	deadline := time.Now().Add(pollTimeout)
	for {
		if h.peerHandshakeRecent(ctx, s2s, ifaceIDA, peerPubKeyA, s2sHandshakeWindow) ||
			h.peerHandshakeRecent(ctx, s2s, ifaceIDB, peerPubKeyB, s2sHandshakeWindow) {
			_ = s2s.UpdateLinkStatus(ctx, "connected", "", linkID)
			return
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(pollInterval)
	}

	// No handshake observed within the poll window. Peers were applied
	// successfully; the tunnel may simply not have completed its first
	// handshake yet (or metrics have not been reported). Do NOT report a false
	// "connected".
	_ = s2s.UpdateLinkStatus(ctx, "deploying",
		"Interfaces and peers deployed; awaiting first WireGuard handshake", linkID)
}

// peerHandshakeRecent reports whether the given peer (interface_id + public_key)
// currently shows a handshake newer than window in wireguard_peers.
func (h *SiteToSiteWizardHandler) peerHandshakeRecent(ctx context.Context, s2s *repository.SiteToSiteSQL, interfaceID int, pubKey string, window time.Duration) bool {
	if interfaceID == 0 || pubKey == "" {
		return false
	}
	var isConnected bool
	var lastHandshake sql.NullTime
	if err := s2s.GetPeerHandshakeRow(ctx, interfaceID, pubKey).Scan(&isConnected, &lastHandshake); err != nil {
		return false
	}
	if isConnected {
		return true
	}
	if lastHandshake.Valid && time.Since(lastHandshake.Time) <= window {
		return true
	}
	return false
}

// broadcastS2SCount pushes the current active (non-deleted) site-to-site link
// count to all connected frontend clients via the shared frontend hub.
func (h *SiteToSiteWizardHandler) broadcastS2SCount(ctx context.Context) {
	count, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).CountActiveLinks(ctx)
	if err != nil {
		logger.Info("[S2S Wizard] Warning: failed to count active links for broadcast: %v", err)
		return
	}
	h.gateway.BroadcastToFrontendClients(map[string]interface{}{
		"type": "site_to_site_count",
		"data": map[string]interface{}{
			"count":     count,
			"timestamp": time.Now().Unix(),
		},
	})
}

// --- Helper Functions ---

func (h *SiteToSiteWizardHandler) detectEndpoint(agentID string) string {
	ctx := context.Background()
	db := h.gateway.connectionPool.GetDB()
	// The site's configured public endpoint first (Sites > Endpoints: FQDN,
	// IPv4, IPv6 and the preference between them), the same resolution the
	// client configs use. This used to read only public_ipv4/agent_public_ip,
	// so a site published by FQDN or IPv6 fell through to the fallback below.
	if ep := resolveAgentPublicEndpoint(ctx, db, agentID); usableEndpointHost(ep) {
		return ep
	}
	if ip, _ := repository.NewSiteToSiteSQL(db).GetAgentEndpointIP(ctx, agentID); usableEndpointHost(ip) {
		return ip
	}
	// Fallback: the agent's address as the gateway sees it. ClientIP honours
	// the trusted X-Forwarded-For; the raw socket address is nginx itself
	// (127.0.0.1) and once ended up as the tunnel endpoint on both sides.
	h.gateway.agentsMutex.RLock()
	agent, exists := h.gateway.agents[agentID]
	h.gateway.agentsMutex.RUnlock()
	if exists && agent != nil && usableEndpointHost(agent.ClientIP) {
		return agent.ClientIP
	}
	return ""
}

// usableEndpointHost reports whether host can be handed to the other site as
// a WireGuard endpoint: not empty, and not an address that only means
// something on this machine (loopback, unspecified, link-local).
func usableEndpointHost(host string) bool {
	host = strings.TrimSpace(host)
	if host == "" {
		return false
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		return true // a hostname
	}
	return !ip.IsLoopback() && !ip.IsUnspecified() && !ip.IsLinkLocalUnicast()
}

// s2sEndpoint joins host and port; IPv6 literals get the brackets WireGuard
// needs ("[2001:db8::1]:51830"), which "%s:%d" left out.
func s2sEndpoint(host string, port int) string {
	return net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(port))
}

// existingOrAvailablePort returns the stored listen port of a link end, or a
// free one when the end has no interface yet.
func (h *SiteToSiteWizardHandler) existingOrAvailablePort(ctx context.Context, ifaceID int, agentID string) (int, error) {
	if ifaceID > 0 {
		var port sql.NullInt64
		if err := h.gateway.connectionPool.GetDB().QueryRowContext(ctx,
			`SELECT listen_port FROM wireguard_interfaces WHERE id = $1`, ifaceID).Scan(&port); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("read the stored port: %w", err)
		}
		if port.Valid && port.Int64 > 0 {
			return int(port.Int64), nil
		}
	}
	return h.findAvailablePort(agentID)
}

func (h *SiteToSiteWizardHandler) findAvailablePort(agentID string) (int, error) {
	// Find ports already used by this agent
	rows, err := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB()).ListUsedPortsRows(context.Background(), agentID)
	if err != nil {
		return 0, fmt.Errorf("read the used ports: %w", err)
	}
	defer rows.Close()

	usedPorts := make(map[int]bool)
	for rows.Next() {
		var port int
		if err := rows.Scan(&port); err == nil {
			usedPorts[port] = true
		}
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("read the used ports: %w", err)
	}

	// Find first available port starting from 51830
	for port := 51830; port < 52000; port++ {
		if !usedPorts[port] {
			return port, nil
		}
	}
	return 0, errors.New("no free port between 51830 and 51999")
}

func (h *SiteToSiteWizardHandler) generateKeysOnAgent(agent *AgentConnection) (string, string, error) {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command":   "generate_wireguard_keypair",
			"arguments": map[string]interface{}{},
		},
		RequestID: fmt.Sprintf("genkey-%s-%d", agent.ID, time.Now().UnixNano()),
	}

	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 10*time.Second)
	if err != nil {
		return "", "", fmt.Errorf("key generation command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return "", "", fmt.Errorf("key generation failed: %s", errMsg)
	}

	result, _ := response.Data["result"].(map[string]interface{})
	if result == nil {
		return "", "", fmt.Errorf("no key data in response")
	}

	privKey, _ := result["private_key"].(string)
	pubKey, _ := result["public_key"].(string)
	if privKey == "" || pubKey == "" {
		return "", "", fmt.Errorf("empty keys in response")
	}

	return privKey, pubKey, nil
}
func (h *SiteToSiteWizardHandler) deployInterface(ctx context.Context, agent *AgentConnection, req InterfaceCreateRequest, peerConfig string, routeMetric int) (int, error) {
	// Build WireGuard config with role/mode awareness
	configContent, err := h.gateway.buildWireGuardConfigWithRoleMode(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("config generation failed: %w", err)
	}

	// Routing (site-to-site) interfaces: make peer routes idempotent. Inject
	// `Table = off` + `ip route replace` PostUp into [Interface] BEFORE the [Peer]
	// block, so an overlapping remote subnet (already routed via another link) does
	// not abort the bring-up with "RTNETLINK answers: File exists" and roll back.
	if req.InterfaceRole == "routing" && peerConfig != "" {
		if extra := buildIdempotentRoutingLines(peerConfig, req.Address, routeMetric); extra != "" {
			if !strings.HasSuffix(configContent, "\n") {
				configContent += "\n"
			}
			configContent += extra
		}
	}

	// Append the [Peer] block so the peer is PERSISTED in the interface .conf.
	// The agent reconciles the live interface against its config file, so a peer
	// added only via `wg set` is dropped on the next sync and never handshakes.
	// This mirrors how shielded-client peers are deployed (peer in the config).
	if peerConfig != "" {
		if !strings.HasSuffix(configContent, "\n") {
			configContent += "\n"
		}
		configContent += "\n" + peerConfig
	}

	// Send to agent
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "update_wireguard_config",
			"arguments": map[string]interface{}{
				"interface":           req.InterfaceName,
				"config":              configContent,
				"obfuscation_enabled": req.ObfuscationEnabled,
				// Authoritative role/MTU so the agent classifies by data, not name.
				"interface_role": req.InterfaceRole,
				"mtu":            req.MTU,
			},
		},
		RequestID: fmt.Sprintf("deploy-iface-%s-%d", req.InterfaceName, time.Now().UnixNano()),
	}

	// 90s (not 30s): a routing-interface deploy on a slow/new agent can apply the
	// config and complete the handshake but take >30s to return its response,
	// which falsely failed the link even though the tunnel was up. The deploy runs
	// in a background goroutine, so a longer timeout does not block the UI.
	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 90*time.Second)
	if err != nil {
		return 0, fmt.Errorf("deploy command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return 0, fmt.Errorf("agent deploy failed: %s", errMsg)
	}

	// Encrypt private key for DB storage
	encryptedKey := req.PrivateKey
	if h.gateway.agentKeyManager != nil {
		if encrypted, err := h.gateway.agentKeyManager.EncryptKey(req.PrivateKey); err == nil {
			encryptedKey = encrypted
		}
	}

	// Upsert to database
	iface := &WireGuardInterface{
		AgentID:       req.AgentID,
		InterfaceName: req.InterfaceName,
		InterfaceType: "wireguard",
		InterfaceRole: "routing",
		InterfaceMode: "server",
		ListenPort:    req.ListenPort,
		Address:       strings.Join(req.Address, ","),
		PrivateKey:    encryptedKey,
		PublicKey:     req.PublicKey,
		Status:        "active",
	}

	result, err := h.gateway.dbManager.UpsertWireGuardInterface(iface)
	if err != nil {
		return 0, fmt.Errorf("DB upsert failed: %w", err)
	}

	// The update_wireguard_config above writes and brings up the interface but
	// does not enable it for boot; without this the tunnel stays down after a
	// reboot of this site.
	if req.Autostart {
		h.gateway.enableNewS2SInterfaceAutostart(ctx, req.AgentID, result.ID, req.InterfaceName, req.ObfuscationEnabled)
	}
	h.gateway.RequestDebouncedDNSSync(req.AgentID)

	return result.ID, nil
}

func (h *SiteToSiteWizardHandler) addPeerOnAgent(agent *AgentConnection, ifaceName, pubKey, endpoint, allowedIPs string, keepalive int, interfaceID int, peerName string) error {
	msg := GatewayMessage{
		Type:      "command",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"command": "add_wireguard_peer",
			"arguments": map[string]interface{}{
				"interface":            ifaceName,
				"public_key":           pubKey,
				"endpoint":             endpoint,
				"allowed_ips":          allowedIPs,
				"persistent_keepalive": fmt.Sprintf("%d", keepalive),
			},
		},
		RequestID: fmt.Sprintf("add-peer-%s-%d", ifaceName, time.Now().UnixNano()),
	}

	response, err := h.gateway.sendCommandWithTimeout(agent, msg, 30*time.Second)
	if err != nil {
		return fmt.Errorf("add peer command failed: %w", err)
	}

	success, _ := response.Data["success"].(bool)
	if !success {
		errMsg, _ := response.Data["error"].(string)
		return fmt.Errorf("agent add peer failed: %s", errMsg)
	}

	// Insert/update the peer in the database, then prune any superseded routing
	// peers on this interface. A re-deploy/edit regenerates the WireGuard keys,
	// so the new peer has a new public key; without pruning, the old (now dead)
	// peer rows accumulate on the interface and pollute the UI. The agent's
	// config-file reconciliation already drops them on its side -- this keeps the
	// DB consistent with it.
	s2sRepo := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	if peerName == "" {
		peerName = "Site-to-Site Peer"
	}
	if err = s2sRepo.UpsertS2SPeer(context.Background(), interfaceID, pubKey, peerName, endpoint, allowedIPs, keepalive); err != nil {
		logger.Info("[S2S Wizard] Warning: DB peer insert failed (non-critical, sync will fix): %v", err)
	}
	if n, perr := s2sRepo.PruneStaleS2SPeers(context.Background(), interfaceID, pubKey); perr != nil {
		logger.Info("[S2S Wizard] Warning: pruning stale S2S peers on interface %d failed: %v", interfaceID, perr)
	} else if n > 0 {
		logger.Info("[S2S Wizard] Pruned %d superseded S2S peer(s) on interface %d", n, interfaceID)
	}

	return nil
}

// redeployLink re-deploys both sides of an edited link (the routed subnets/LANs
// changed) via deployLinkSide, keeping each end's listen port and, when they
// can be read back, its keys and preshared key. The peer is PERSISTED in the
// .conf (a wg-set-only peer is dropped by the agent's config-file sync and
// never connects).
//
// prev holds the settings the link ran with before the edit. When Site B
// fails after Site A was changed, Site A is deployed again with prev and the
// stored settings are put back, so both sites keep a working tunnel. With the
// keys unchanged even a half-applied edit leaves a tunnel that handshakes.
func (h *SiteToSiteWizardHandler) redeployLink(linkID, ifaceNameA, ifaceNameB, aAgentID, bAgentID string, agentA, agentB *AgentConnection, ifaceIDA, ifaceIDB int, req, prev quickLinkRequest) {
	ctx := context.Background()
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	updateStatus := func(status, errMsg string) { _ = s2s.UpdateLinkStatus(ctx, status, errMsg, linkID) }
	// Nothing was changed on a site yet: put the stored settings back.
	failBeforeDeploy := func(msg string) {
		if err := h.storeLinkRequest(ctx, linkID, prev); err != nil {
			logger.Error("[S2S] Link %s: restoring the stored settings failed: %v", linkID, err)
		}
		updateStatus("error", msg+"; nothing was changed on the sites")
	}

	updateStatus("deploying", "")

	endpointA := h.detectEndpoint(aAgentID)
	endpointB := h.detectEndpoint(bAgentID)
	if endpointA == "" || endpointB == "" {
		failBeforeDeploy("Failed to detect public IP for one or both agents")
		return
	}
	// Keep each end's listen port: findAvailablePort counts the link's own
	// port as taken, so every edit moved both ends to a new port and broke
	// sites behind a NAT port forward or a cloud security group.
	portA, err := h.existingOrAvailablePort(ctx, ifaceIDA, aAgentID)
	if err != nil {
		failBeforeDeploy(fmt.Sprintf("Failed to find the port on Site A: %v", err))
		return
	}
	portB, err := h.existingOrAvailablePort(ctx, ifaceIDB, bAgentID)
	if err != nil {
		failBeforeDeploy(fmt.Sprintf("Failed to find the port on Site B: %v", err))
		return
	}

	// Keep the keys when both can be read back; otherwise mint new ones on
	// the agents (a brief re-handshake).
	keysA, okA := h.existingLinkKeys(ctx, aAgentID, ifaceIDA)
	keysB, okB := h.existingLinkKeys(ctx, bAgentID, ifaceIDB)
	keysKept := okA && okB
	if !keysKept {
		var err error
		if keysA.priv, keysA.pub, err = h.generateKeysOnAgent(agentA); err != nil {
			failBeforeDeploy(fmt.Sprintf("Failed to generate keys on Site A: %v", err))
			return
		}
		if keysB.priv, keysB.pub, err = h.generateKeysOnAgent(agentB); err != nil {
			failBeforeDeploy(fmt.Sprintf("Failed to generate keys on Site B: %v", err))
			return
		}
	}
	psk := ""
	if keysKept {
		if stored, err := h.loadS2SPeerPSK(ctx, aAgentID, ifaceIDA, keysB.pub); err == nil && isWGPresharedKey(stored) {
			psk = stored
		}
	}
	if psk == "" {
		var err error
		if psk, err = generateWGPresharedKey(); err != nil {
			failBeforeDeploy(fmt.Sprintf("Failed to generate preshared key: %v", err))
			return
		}
	}

	sideParams := func(r quickLinkRequest, aSide bool) (linkSideParams, error) {
		addrA, errA := netip.ParsePrefix(strings.TrimSpace(r.SiteA.Subnet))
		addrB, errB := netip.ParsePrefix(strings.TrimSpace(r.SiteB.Subnet))
		if errA != nil || errB != nil {
			return linkSideParams{}, fmt.Errorf("invalid tunnel address (A=%q B=%q)", r.SiteA.Subnet, r.SiteB.Subnet)
		}
		aIsServer := r.ServerSide == "a"
		if aSide {
			return linkSideParams{
				localAgent: agentA, localAgentID: aAgentID, remoteAgentID: bAgentID, ifaceName: ifaceNameA, listenPort: portA,
				localPrivKey: keysA.priv, localPubKey: keysA.pub, localTransitIP: r.SiteA.Subnet, mtu: r.MTU, linkName: r.LinkName,
				peerPubKey: keysB.pub, peerEndpoint: s2sEndpoint(endpointB, portB), peerTransitIP: addrB.Addr().String() + "/32",
				peerLANNetworks: r.SiteB.LANNetworks, keepalive: r.PersistentKeepalive, isServer: aIsServer,
				presharedKey: psk,
			}, nil
		}
		return linkSideParams{
			localAgent: agentB, localAgentID: bAgentID, remoteAgentID: aAgentID, ifaceName: ifaceNameB, listenPort: portB,
			localPrivKey: keysB.priv, localPubKey: keysB.pub, localTransitIP: r.SiteB.Subnet, mtu: r.MTU, linkName: r.LinkName,
			peerPubKey: keysA.pub, peerEndpoint: s2sEndpoint(endpointA, portA), peerTransitIP: addrA.Addr().String() + "/32",
			peerLANNetworks: r.SiteA.LANNetworks, keepalive: r.PersistentKeepalive, isServer: !aIsServer,
			presharedKey: psk,
		}, nil
	}

	pA, err := sideParams(req, true)
	if err != nil {
		failBeforeDeploy(err.Error())
		return
	}
	pB, _ := sideParams(req, false)

	// restoreA puts Site A back to prev after a failed step.
	restoreA := func(failure string) {
		msg := failure
		prevA, perr := sideParams(prev, true)
		if perr == nil && keysKept {
			_, perr = h.deployLinkSide(ctx, prevA)
		} else if perr == nil {
			perr = fmt.Errorf("the keys of the link changed")
		}
		if perr != nil {
			logger.Error("[S2S] Link %s: restoring Site A after the failed edit failed: %v", linkID, perr)
			msg += fmt.Sprintf("; Site A could not be restored (%v), edit the link again or re-create it", perr)
		} else {
			msg += "; Site A was restored to the previous settings"
			if serr := h.storeLinkRequest(ctx, linkID, prev); serr != nil {
				logger.Error("[S2S] Link %s: restoring the stored settings failed: %v", linkID, serr)
			}
		}
		updateStatus("error", msg)
	}

	if ifaceID, err := h.deployLinkSide(ctx, pA); err != nil {
		if ifaceID > 0 || keysKept {
			restoreA(fmt.Sprintf("Failed to re-deploy Site A: %v", err))
		} else {
			updateStatus("error", fmt.Sprintf("Failed to re-deploy Site A: %v", err))
		}
		return
	}

	if _, err := h.deployLinkSide(ctx, pB); err != nil {
		restoreA(fmt.Sprintf("Failed to re-deploy Site B: %v", err))
		if keysKept {
			// Site B may have been changed before it failed: put it back too.
			if prevB, perr := sideParams(prev, false); perr == nil {
				if _, rerr := h.deployLinkSide(ctx, prevB); rerr != nil {
					logger.Error("[S2S] Link %s: restoring Site B after the failed edit failed: %v", linkID, rerr)
				}
			}
		}
		return
	}

	h.finalizeLinkStatus(ctx, linkID, ifaceIDA, keysB.pub, ifaceIDB, keysA.pub)
	h.broadcastS2SCount(ctx)

	logger.Info("[S2S Wizard] Link %s re-deployed (edit, keys kept=%v): %s <-> %s", req.LinkName, keysKept, aAgentID, bAgentID)
}
