package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// Enrollment of a privycs-connect device, shared by the v1 (WireGuard only) and
// the v2 API (all protocols of the site), and the end of such a device.
//
// An enrollment either succeeds completely or leaves nothing behind: on any
// failure the device's entries are removed again and the token gets its use
// back, so the user can simply run the command again.

// connectEnrollTimeout covers key generation and one command per protocol.
const connectEnrollTimeout = 150 * time.Second

// connectAllocMu keeps two enrollments from choosing the same tunnel address or
// name: both read what is in use and insert afterwards.
var connectAllocMu sync.Mutex

// connectEnrollError is an enrollment failure as the device reports it.
type connectEnrollError struct {
	status int
	msg    string
}

func (e *connectEnrollError) Error() string { return e.msg }

// respondConnectError answers a device. The command line client reads "error",
// the console "message".
func respondConnectError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false, "status": "error", "message": msg, "error": msg,
	})
}

// respondConnectEnrollFailure answers a failed enrollConnectDevice.
func respondConnectEnrollFailure(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	var known *connectEnrollError
	if errors.As(err, &known) {
		status = known.status
	}
	respondConnectError(w, status, err.Error())
}

// connectDevice is one device while it is being enrolled.
type connectDevice struct {
	token         *ConnectEnrollmentToken
	agentID       string
	interfaceName string
	obfuscated    bool
	name          string
	peerID        int
	publicKey     string
	sentToSite    bool
	endpoint      string
	jwt           string
	wireguard     *ConnectWireGuardConfig
	natInfo       *ClientNATTraversalInfo
	router        *ConnectRouterConfig
}

// splitNetworks are the networks a split tunnel reaches, nil for a full tunnel.
func (d *connectDevice) splitNetworks() []string {
	if d.token.TunnelType != "split" || d.token.RouterMode {
		return nil
	}
	return splitCommaList(d.token.ServerNetworks)
}

// enrollConnectDevice consumes the token and sets the device up on WireGuard;
// more runs afterwards and may add the other protocols. It undoes everything
// when a step fails or when the device is no longer waiting for the answer.
func (g *Gateway) enrollConnectDevice(r *http.Request, tokenStr, hostname, osName, arch string, more func(context.Context, *connectDevice) error) (*connectDevice, error) {
	// Not tied to the request: a device that hangs up must not leave the
	// enrollment half done. Whether it still waits is checked at the end.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), connectEnrollTimeout)
	defer cancel()

	token, err := g.ValidateAndConsumeConnectToken(ctx, tokenStr)
	if err != nil {
		logger.Warning("Connect enrollment failed: %v", err)
		return nil, &connectEnrollError{http.StatusForbidden, err.Error()}
	}
	logger.Info("Connect enrollment: token valid for interface %d (%s), hostname=%s", token.InterfaceID, token.InterfaceName, hostname)

	d := &connectDevice{token: token}
	err = g.setUpConnectDevice(ctx, r, d, hostname, osName, arch)
	if err == nil && more != nil {
		err = more(ctx, d)
	}
	if err == nil && r.Context().Err() != nil {
		err = &connectEnrollError{http.StatusRequestTimeout, "the device did not wait for the answer"}
	}
	if err != nil {
		logger.Error("Connect enrollment of %s (peer %d) failed: %v - it is undone", hostname, d.peerID, err)
		g.undoConnectEnrollment(d)
		var known *connectEnrollError
		if !errors.As(err, &known) {
			err = &connectEnrollError{http.StatusInternalServerError, err.Error()}
		}
		return nil, err
	}
	return d, nil
}

// setUpConnectDevice creates the device's WireGuard peer, puts it on the site
// and builds its configuration.
func (g *Gateway) setUpConnectDevice(ctx context.Context, r *http.Request, d *connectDevice, hostname, osName, arch string) error {
	db := g.dbManager.GetDB()
	repo := repository.NewConnectEnrollmentSQL(db)
	wgRepo := repository.NewWireGuardSQL(db)

	var address, serverPublicKey string
	var listenPort int
	if err := repo.GetInterfaceForEnrollmentRow(ctx, d.token.InterfaceID).
		Scan(&d.agentID, &d.interfaceName, &address, &listenPort, &serverPublicKey); err != nil {
		logger.Error("Connect enrollment: interface %d not found: %v", d.token.InterfaceID, err)
		return errors.New("interface not found")
	}
	var err error
	if d.obfuscated, err = wgRepo.IsInterfaceObfuscationEnabled(ctx, d.token.InterfaceID); err != nil {
		logger.Error("Connect enrollment: interface %d: %v", d.token.InterfaceID, err)
		return errors.New("the interface could not be read")
	}
	if d.obfuscated {
		return &connectEnrollError{http.StatusConflict, connectNoObfuscationMsg}
	}
	if d.token.TunnelType == "split" && !d.token.RouterMode && normalizeCIDRList(d.token.ServerNetworks) == "" {
		return &connectEnrollError{http.StatusConflict, "this token is for a split tunnel but names no networks, create a new one"}
	}
	if g.GetAgentByID(d.agentID) == nil {
		return &connectEnrollError{http.StatusServiceUnavailable, "the VPN site is offline, try again later"}
	}

	keys, err := g.newConnectDeviceKeys(d.agentID)
	if err != nil {
		return err
	}
	d.publicKey = keys.public
	tunnelAddress, err := g.insertConnectPeer(ctx, d, services.SanitizeAgentID(hostname), address, keys)
	if err != nil {
		return err
	}
	logger.Info("Connect enrollment: peer %d created (name=%s, ip=%s, interface=%s)", d.peerID, d.name, tunnelAddress, d.interfaceName)

	g.recordConnectDeviceOrigin(ctx, r, d)
	// Router mode: mark the peer as infrastructure (user_id='system') and record
	// the advertised subnets in peer_networks so the ACL grants the LAN.
	g.finalizeRouterModePeer(ctx, d.peerID, d.token)
	g.applyConnectTokenOwner(ctx, d.peerID, d.token)

	if err := g.addConnectPeerToSite(ctx, d, tunnelAddress, keys.preshared); err != nil {
		return err
	}

	// Shield interfaces: prepare the exit now, before the device connects.
	go func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		g.autoCreateWireGuardRoutingRule(ctx, d.agentID, d.peerID, d.name, d.token.InterfaceID, "")
	}(context.WithoutCancel(ctx))

	// Without credentials the device cannot refresh its configuration later.
	jwtSecret, err := g.CreateConnectClientCredential(ctx, d.peerID, hostname, osName, arch, &d.token.ID)
	if err != nil || jwtSecret == "" {
		logger.Error("Connect enrollment: credentials for peer %d: %v", d.peerID, err)
		return errors.New("failed to create client credentials")
	}
	if d.jwt, err = services.IssueConnectJWT(d.peerID, d.agentID, jwtSecret); err != nil {
		return fmt.Errorf("failed to issue client token: %w", err)
	}

	d.endpoint = g.resolveServerEndpoint(ctx, d.agentID, r)
	d.wireguard, d.router, err = g.getConnectWireGuardConfig(ctx, d.peerID, d.agentID, d.token.InterfaceID, d.endpoint)
	if err != nil {
		logger.Error("Connect enrollment: configuration of peer %d: %v", d.peerID, err)
		return errors.New("failed to build the WireGuard configuration")
	}
	d.natInfo = g.buildNATTraversalInfo(ctx, d.agentID, strconv.Itoa(d.peerID), d.endpoint)
	return nil
}

const connectNoObfuscationMsg = "privycs-connect does not support AmneziaWG interfaces, use a token for a WireGuard interface"

type connectDeviceKeys struct {
	public, preshared                    string
	privateEncrypted, presharedEncrypted string
}

// newConnectDeviceKeys generates the device's keys on the site, or here when
// the site cannot, and encrypts them for storage.
func (g *Gateway) newConnectDeviceKeys(agentID string) (connectDeviceKeys, error) {
	var k connectDeviceKeys
	private, public, preshared, err := g.GenerateWireGuardKeypair(agentID)
	if err != nil {
		logger.Warning("Connect enrollment: agent keygen failed, generating locally: %v", err)
		if private, err = generateWireGuardPrivateKey(); err != nil {
			return k, errors.New("failed to generate keys")
		}
		if public, err = deriveWireGuardPublicKey(private); err != nil {
			return k, errors.New("failed to derive public key")
		}
		if preshared, err = generateWireGuardPresharedKey(); err != nil {
			return k, errors.New("failed to generate preshared key")
		}
	}
	k.public, k.preshared = public, preshared
	if k.privateEncrypted, err = encryptWithAgentKey(g.agentKeyManager, agentID, private); err != nil {
		return k, errors.New("failed to encrypt keys")
	}
	if k.presharedEncrypted, err = encryptWithAgentKey(g.agentKeyManager, agentID, preshared); err != nil {
		return k, errors.New("failed to encrypt keys")
	}
	return k, nil
}

// insertConnectPeer picks a free address and name and stores the peer.
func (g *Gateway) insertConnectPeer(ctx context.Context, d *connectDevice, hostname, interfaceAddress string, keys connectDeviceKeys) (string, error) {
	connectAllocMu.Lock()
	defer connectAllocMu.Unlock()

	repo := repository.NewConnectEnrollmentSQL(g.dbManager.GetDB())
	tunnelAddress, err := g.allocateNextPeerIP(ctx, d.token.InterfaceID, interfaceAddress)
	if err != nil {
		logger.Error("Connect enrollment: IP allocation failed: %v", err)
		return "", errors.New("failed to allocate IP address")
	}
	// The hostname is the device's own choice and need not be unique, and the
	// name also identifies its OpenVPN and IPSec clients on the site.
	base := "connect-" + hostname
	for n := 1; ; n++ {
		d.name = base
		if n > 1 {
			d.name = fmt.Sprintf("%s-%d", base, n)
		}
		taken, err := repo.DeviceNameTaken(ctx, d.agentID, d.name)
		if err != nil {
			logger.Error("Connect enrollment: name lookup failed: %v", err)
			return "", errors.New("failed to look up the existing devices")
		}
		if !taken {
			break
		}
	}
	// Router mode: the advertised downstream subnets go to this peer too.
	if err := repo.InsertEnrollmentPeerRow(ctx,
		d.token.InterfaceID, keys.public, d.name, keys.presharedEncrypted,
		routerModeServerAllowedIPs(tunnelAddress, d.token), 25, d.token.PeerType,
		keys.privateEncrypted, "aes-256-gcm").Scan(&d.peerID); err != nil {
		logger.Error("Connect enrollment: failed to create peer: %v", err)
		return "", errors.New("failed to create peer")
	}
	return tunnelAddress, nil
}

// recordConnectDeviceOrigin stores where the device enrolled from and what it
// reaches through a split tunnel.
func (g *Gateway) recordConnectDeviceOrigin(ctx context.Context, r *http.Request, d *connectDevice) {
	db := g.dbManager.GetDB()
	clientIP := getClientIP(r)
	if host, _, err := net.SplitHostPort(clientIP); err == nil {
		clientIP = host
	}
	networks := ""
	if d.token.TunnelType == "split" {
		networks = normalizeCIDRList(d.token.ServerNetworks)
	}
	if clientIP == "" && networks == "" {
		return
	}
	if err := repository.NewConnectEnrollmentSQL(db).SetPeerEnrollmentContext(ctx, clientIP, networks, d.peerID); err != nil {
		logger.Warning("Connect enrollment: origin of peer %d not stored: %v", d.peerID, err)
	}
	if clientIP == "" {
		return
	}
	go func(ctx context.Context) {
		if info := NewGeoIPLookup().Lookup(clientIP); info != nil && info.CountryCode != "" {
			_ = repository.NewWireGuardSQL(db).SetPeerCountryCode(ctx, d.peerID, info.CountryCode)
		}
	}(context.WithoutCancel(ctx))
}

// addConnectPeerToSite puts the peer on the running interface. peer.add also
// writes the interface's config file, so the peer survives a restart.
func (g *Gateway) addConnectPeerToSite(ctx context.Context, d *connectDevice, tunnelAddress, presharedKey string) error {
	// Mark the row as on the interface BEFORE dispatching: a delete reads the
	// flag, and a row left at the INSERT default false was treated as orphaned
	// and dropped without removing the device from the interface.
	if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetPeerInConfigFile(ctx, d.peerID, true); err != nil {
		logger.Error("Connect enrollment: peer %d in_config_file=true failed: %v - the next WireGuard sync corrects it", d.peerID, err)
	}
	d.sentToSite = true
	if _, err := g.SendCommandAndWait(d.agentID, "peer.add", map[string]interface{}{
		"interface_name":       d.interfaceName,
		"public_key":           d.publicKey,
		"wg_interface_ip":      bareTunnelIPs(tunnelAddress),
		"allowed_ips":          []string{routerModeServerAllowedIPs(tunnelAddress, d.token)},
		"preshared_key":        presharedKey,
		"persistent_keepalive": 25,
		"obfuscation_enabled":  d.obfuscated,
	}, 30*time.Second); err != nil {
		logger.Error("Connect enrollment: peer %d not added to %s: %v", d.peerID, d.interfaceName, err)
		return errors.New("failed to add peer to the running WireGuard interface")
	}
	return nil
}

// undoConnectEnrollment removes what a failed enrollment created.
func (g *Gateway) undoConnectEnrollment(d *connectDevice) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	db := g.dbManager.GetDB()

	if d.peerID != 0 {
		if err := g.removeConnectDeviceClients(ctx, d.peerID); err != nil {
			logger.Error("Connect enrollment: clients of peer %d not removed: %v", d.peerID, err)
		}
		wgRepo := repository.NewWireGuardSQL(db)
		remove := !d.sentToSite
		if d.sentToSite {
			// The site may have added the peer although its answer was lost. The
			// row goes when the site confirms the removal (finalizeTrackedPeerRemove);
			// until then the command is retried.
			err := wgRepo.MarkPeerPendingDeletionNotInConfig(ctx, d.peerID)
			if err == nil {
				_, err = g.dispatchTrackedPeerRemove(ctx, d.agentID, d.interfaceName, d.publicKey, d.obfuscated, d.peerID, "system", "connect enrollment")
			}
			remove = errors.Is(err, ErrAgentNotFound)
			if err != nil && !remove {
				logger.Error("Connect enrollment: peer %d not removed from its site: %v", d.peerID, err)
			}
		}
		if remove {
			if _, err := wgRepo.DeletePeer(ctx, d.peerID); err != nil {
				logger.Error("Connect enrollment: peer %d not deleted: %v", d.peerID, err)
			}
		}
	}
	if err := repository.NewConnectEnrollmentSQL(db).ReleaseTokenUse(ctx, d.token.ID); err != nil {
		logger.Error("Connect enrollment: token %d did not get its use back: %v", d.token.ID, err)
	}
}

// connectDeviceClient is an OpenVPN or IPSec client of an enrolled device.
type connectDeviceClient struct {
	protocol string
	id       int
}

func (g *Gateway) connectDeviceClients(ctx context.Context, peerID int) ([]connectDeviceClient, error) {
	var clients []connectDeviceClient
	rows, err := repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).ListDeviceClientsRows(ctx, peerID)
	err = readRows(rows, err, func() error {
		var c connectDeviceClient
		err := rows.Scan(&c.protocol, &c.id)
		clients = append(clients, c)
		return err
	})
	return clients, err
}

// endConnectDeviceClients ends the OpenVPN and IPSec access of a device
// whose WireGuard peer is about to be deleted. Any profile it still has would
// otherwise keep working. An error means the peer must stay: the console would
// report a device as gone that still has access. So does an offline site: the
// peer cannot be removed there, and the device would lose only a part.
func (g *Gateway) endConnectDeviceClients(ctx context.Context, peerID int, agentID string) error {
	clients, err := g.connectDeviceClients(ctx, peerID)
	if err != nil {
		return fmt.Errorf("the device's other clients could not be read: %w", err)
	}
	if len(clients) == 0 {
		return nil
	}
	if g.GetAgentByID(agentID) == nil {
		return errors.New("the site is offline")
	}
	return g.removeConnectDeviceClients(ctx, peerID)
}

// removeConnectDeviceClients removes the device's OpenVPN and IPSec clients.
func (g *Gateway) removeConnectDeviceClients(ctx context.Context, peerID int) error {
	clients, err := g.connectDeviceClients(ctx, peerID)
	if err != nil {
		return fmt.Errorf("the device's other clients could not be read: %w", err)
	}
	for _, c := range clients {
		if c.protocol == "ipsec" {
			err = g.removeIPSecClient(ctx, c.id)
		} else {
			err = g.removeOpenVPNClient(ctx, c.id)
		}
		if err != nil {
			return fmt.Errorf("the device's %s access could not be removed: %w", protocolLabel(c.protocol), err)
		}
		logger.Info("Device of peer %d: %s client %d removed", peerID, c.protocol, c.id)
	}
	return nil
}

func protocolLabel(protocol string) string {
	switch protocol {
	case "ipsec":
		return "IPSec"
	case "openvpn":
		return "OpenVPN"
	}
	return "WireGuard"
}

// removeOpenVPNClient revokes an OpenVPN client, takes it off its site and
// deletes it. With the site offline the stored revocation list reaches it with
// the next update.
func (g *Gateway) removeOpenVPNClient(ctx context.Context, clientID int) error {
	db := g.dbManager.GetDB()
	client, err := NewOpenVPNClientsRepository(db).GetByID(ctx, clientID)
	if err != nil {
		return err
	}
	iface, err := NewOpenVPNInterfacesRepository(db).GetByID(ctx, client.InterfaceID)
	if err != nil {
		return err
	}
	if g.GetAgentByID(iface.AgentID) != nil {
		return g.removeOpenVPNClientFromSource(ctx, db, clientID, &openvpnClientSource{
			ClientName: client.ClientName, InterfaceName: iface.InterfaceName, AgentID: iface.AgentID,
		})
	}
	if _, err := g.revokeOpenVPNClientForRemoval(ctx, clientID); err != nil {
		return err
	}
	return NewOpenVPNClientsRepository(db).Delete(ctx, clientID)
}

// syncConnectDeviceClients gives the device's OpenVPN and IPSec clients the
// owner and the end of access of its WireGuard peer, after either changed.
func (g *Gateway) syncConnectDeviceClients(ctx context.Context, peerID int) error {
	clients, err := g.connectDeviceClients(ctx, peerID)
	if err != nil || len(clients) == 0 {
		return err
	}
	if err := repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).SyncDeviceClients(ctx, peerID); err != nil {
		return err
	}
	for _, c := range clients {
		// The site refuses an expired OpenVPN client by its client file. IPSec
		// follows with the revocation list (syncIPSecCRLs).
		if c.protocol == "openvpn" {
			if err := g.triggerExcludedNetworkCCDUpdate(ctx, c.id); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateConnectTokenTunnel checks the tunnel settings of a new token. They go
// into the device's configuration file as they are.
func validateConnectTokenTunnel(tunnelType, serverNetworks, dnsOverride string, routerMode bool) string {
	if tunnelType != "full" && tunnelType != "split" {
		return "tunnel_type must be full or split"
	}
	if tunnelType == "split" && !routerMode && serverNetworks == "" {
		return "A split tunnel needs at least one network"
	}
	for _, n := range splitCommaList(serverNetworks) {
		if _, _, err := net.ParseCIDR(n); err != nil {
			return fmt.Sprintf("Invalid network %q: use CIDR notation, e.g. 192.168.1.0/24", n)
		}
	}
	for _, a := range splitCommaList(dnsOverride) {
		if net.ParseIP(a) == nil {
			return fmt.Sprintf("Invalid DNS server %q: use an IP address", a)
		}
	}
	return ""
}

// requireConnectTokenInterface refuses a token for an interface no device could
// connect to, and answers the request in that case.
func (g *Gateway) requireConnectTokenInterface(ctx context.Context, w http.ResponseWriter, interfaceID int) bool {
	obfuscated, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, interfaceID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		respondWithError(w, http.StatusBadRequest, "Unknown interface", nil)
	case err != nil:
		logger.Error("Connect token: interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to look up the interface", nil)
	case obfuscated:
		respondWithError(w, http.StatusBadRequest, connectNoObfuscationMsg, nil)
	default:
		return true
	}
	return false
}
