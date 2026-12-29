package main

import (
	"context"
	"crypto"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// Ending an IPSec client's access.
//
// strongSwan accepts every certificate the interface's CA issued. Deleting a
// client, revoking its certificate or letting its access run out only changed
// the database: no site ever got a certificate revocation list, and the
// session was looked up by the client's name, which strongSwan does not know.
// The client stayed connected and could connect again.
//
// The gateway holds the CAs, so it builds each site's revocation lists from
// the database (ipsecSiteCRLs) and installs them. It lists every revoked
// certificate and those of clients whose access ran out; a client whose access
// is extended drops off the list again.

// ipsecCommandTimeout bounds one command that ends a session or loads a list.
const ipsecCommandTimeout = 30 * time.Second

// errIPSecCANoCRL: the site's CA cannot sign revocation lists (its key is not
// here, or its certificate forbids it), so revocation has no effect there.
var errIPSecCANoCRL = errors.New("the certificate authority of this interface cannot sign revocation lists, so revoking a certificate has no effect on it")

// ipsecClientSession is one client as its site sees it.
type ipsecClientSession struct {
	connID, interfaceID, certID  int
	interfaceName, agentID, role string
	name, remoteID, commonName   string
	connected, expired           bool
	virtualIP, virtualIPv6       string
}

func (g *Gateway) loadIPSecClientSession(ctx context.Context, connID int) (*ipsecClientSession, error) {
	s := &ipsecClientSession{connID: connID}
	err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetClientSessionRow(ctx, connID).Scan(
		&s.interfaceID, &s.interfaceName, &s.agentID, &s.role, &s.name, &s.remoteID, &s.connected,
		&s.virtualIP, &s.virtualIPv6, &s.certID, &s.commonName, &s.expired)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// siteArgs is what the site needs to find the client's sessions. The virtual
// addresses only count while the client is connected; afterwards another client
// may hold them.
func (s *ipsecClientSession) siteArgs() map[string]interface{} {
	args := map[string]interface{}{"interface_name": s.interfaceName}
	if s.remoteID != "" && s.remoteID != "%any" {
		args["identities"] = []string{s.remoteID}
	}
	if s.commonName != "" {
		args["common_name"] = s.commonName
	}
	if s.connected {
		var ips []string
		for _, ip := range []string{s.virtualIP, s.virtualIPv6} {
			if ip != "" {
				ips = append(ips, ip)
			}
		}
		if len(ips) > 0 {
			args["virtual_ips"] = ips
		}
	}
	return args
}

// identifiable reports whether the site can tell the client's sessions from
// those of others.
func (s *ipsecClientSession) identifiable() bool { return len(s.siteArgs()) > 1 }

// endIPSecClientSession ends the client's running sessions on its site.
func (g *Gateway) endIPSecClientSession(s *ipsecClientSession) error {
	if !s.identifiable() {
		return errors.New("the client has neither an identity nor a certificate, so its session cannot be told from others")
	}
	_, err := g.SendCommandAndWait(s.agentID, "ipsec_terminate", s.siteArgs(), ipsecCommandTimeout)
	return err
}

// ipsecClientLoadError: the client could not be read, so nothing was done.
type ipsecClientLoadError struct{ cause error }

func (e ipsecClientLoadError) Error() string {
	if errors.Is(e.cause, sql.ErrNoRows) {
		return "the client does not exist"
	}
	return "the client could not be read from the database"
}

func (e ipsecClientLoadError) Unwrap() error { return e.cause }

// respondIPSecClientNotRemoved answers a request whose removeIPSecClient failed.
func respondIPSecClientNotRemoved(w http.ResponseWriter, connID int, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Connection not found", nil)
		return
	}
	logger.Error("IPSec client %d not deleted: %v (%v)", connID, err, errors.Unwrap(err))
	status := http.StatusBadGateway
	if errors.As(err, &ipsecClientLoadError{}) {
		status = http.StatusInternalServerError
	}
	respondWithError(w, status, "The client was not deleted: "+err.Error(), nil)
}

// removeIPSecClient takes a client off its site and out of the database: its
// certificate is revoked, its session ended and its configuration removed.
//
// While the site is connected, a failure there keeps the client, so nothing is
// reported as gone that still has access. With the site offline the client is
// deleted; the site gets the revocation list when it is back.
func (g *Gateway) removeIPSecClient(ctx context.Context, connID int) error {
	s, err := g.loadIPSecClientSession(ctx, connID)
	if err != nil {
		return ipsecClientLoadError{err}
	}
	// First, or a device that reconnects by itself is back at once.
	if err := g.removeEAPUserOfClient(ctx, s); err != nil {
		logger.Error("IPSec client %d: its user name and password: %v", connID, err)
		return errors.New("its user name and password could not be removed from the site: " + err.Error())
	}
	if err := g.endIPSecClientOnSite(ctx, s); err != nil {
		return err
	}
	if err := repository.NewIPSecSQL(g.dbManager.GetDB()).DeleteConnection(ctx, connID); err != nil {
		logger.Error("IPSec client %d is off its site but was not deleted: %v", connID, err)
		return errors.New("the client no longer has access, but it could not be deleted from the database; delete it again")
	}
	g.afterIPSecClientChange(ctx, s.interfaceID)
	return nil
}

// endIPSecClientOnSite is removeIPSecClient without the database row, for
// callers that move the client elsewhere.
func (g *Gateway) endIPSecClientOnSite(ctx context.Context, s *ipsecClientSession) error {
	online := g.GetAgentByID(s.agentID) != nil
	if err := g.revokeIPSecClientCertificate(ctx, s); err != nil {
		if online {
			logger.Error("IPSec client %d: revocation before removal failed: %v", s.connID, err)
			return errors.New("its certificate could not be revoked on the site: " + err.Error())
		}
		logger.Warning("IPSec client %d: its site gets the revocation list when it is back: %v", s.connID, err)
	}
	if !online {
		return nil
	}
	args := s.siteArgs()
	args["interface_id"] = s.interfaceID
	args["connection_id"] = s.connID
	args["connection_name"] = s.name
	args["child_name"] = s.name
	if _, err := g.SendCommandAndWait(s.agentID, "ipsec_remove_connection", args, 60*time.Second); err != nil {
		return fmt.Errorf("the site did not remove it: %w", err)
	}
	g.removeIPSecClientRouting(s)
	return nil
}

// removeIPSecClientRouting removes the client's overlay routes. The usual
// teardown runs when the site reports the disconnect, and finds no client then.
func (g *Gateway) removeIPSecClientRouting(s *ipsecClientSession) {
	if s.role != "overlay_clients" || s.virtualIP == "" {
		return
	}
	args := map[string]interface{}{"connection_id": s.connID, "client_virtual_ip": s.virtualIP}
	if s.virtualIPv6 != "" {
		args["client_virtual_ip_ipv6"] = s.virtualIPv6
	}
	g.sendOverlayRoutingCommand(s.agentID, map[string]interface{}{
		"command": "remove_ipsec_overlay_client_routing", "args": args,
	})
	globalOverlayAppliedState.invalidate(fmt.Sprintf("ipsec:%d", s.connID))
}

// revokeIPSecClientCertificate revokes the client's certificate unless another
// client uses it too, and installs the revocation list on the site. A CA that
// cannot sign lists is not an error: there is nothing to revoke with.
func (g *Gateway) revokeIPSecClientCertificate(ctx context.Context, s *ipsecClientSession) error {
	if s.certID == 0 {
		return nil
	}
	shared, err := repository.NewIPSecSQL(g.dbManager.GetDB()).CountOtherConnectionsWithCertificate(ctx, s.certID, s.connID)
	if err != nil {
		return fmt.Errorf("look up who uses the certificate: %w", err)
	}
	if shared > 0 {
		logger.Info("IPSec client %d: certificate %d stays valid, %d other client(s) use it", s.connID, s.certID, shared)
		return nil
	}
	if err := g.revokeIPSecCertificate(ctx, s.certID, "cessationOfOperation"); err != nil {
		return fmt.Errorf("store the revocation: %w", err)
	}
	if err := g.publishIPSecCRLs(ctx, s.agentID); err != nil {
		if errors.Is(err, errIPSecCANoCRL) {
			logger.Warning("IPSec client %d: %v", s.connID, err)
			return nil
		}
		return err
	}
	return nil
}

// ipsecSiteCert is one certificate of a site's CA with what decides whether
// the site has to refuse it.
type ipsecSiteCert struct {
	pem                      string
	revoked, active, expired bool
	revokedAt                time.Time
}

// ipsecSiteCRL is one CA of a site and the certificates it has to refuse.
type ipsecSiteCRL struct {
	caPEM, caKeyEncrypted string
	certs                 []ipsecSiteCert
}

// entries are the refused certificates. The same certificate can be stored
// more than once (cloned clients): it stays allowed while a client with valid
// access uses a copy that is not revoked.
func (c *ipsecSiteCRL) entries(now time.Time) []x509.RevocationListEntry {
	blocked := map[string]x509.RevocationListEntry{}
	allowed := map[string]bool{}
	for _, cert := range c.certs {
		serial := certificateSerial(cert.pem)
		if serial == nil {
			continue
		}
		key := serial.String()
		switch {
		case cert.revoked:
			blocked[key] = x509.RevocationListEntry{SerialNumber: serial, RevocationTime: cert.revokedAt}
		case cert.active:
			allowed[key] = true
		case cert.expired:
			blocked[key] = x509.RevocationListEntry{SerialNumber: serial, RevocationTime: now}
		}
	}
	keys := make([]string, 0, len(blocked))
	for key := range blocked {
		if !allowed[key] {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	out := make([]x509.RevocationListEntry, 0, len(keys))
	for _, key := range keys {
		out = append(out, blocked[key])
	}
	return out
}

// name is the list's file name on the site.
func (c *ipsecSiteCRL) name() string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(c.caPEM)))
	return "privycs-ca-" + hex.EncodeToString(sum[:8])
}

func certificateSerial(certPEM string) *big.Int {
	if cert := parseCertificatePEM(certPEM); cert != nil {
		return cert.SerialNumber
	}
	return nil
}

func parseCertificatePEM(certPEM string) *x509.Certificate {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return nil
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil
	}
	return cert
}

// certificateSANs returns the alternative names of a certificate.
func certificateSANs(certPEM string) []string {
	cert := parseCertificatePEM(certPEM)
	if cert == nil {
		return nil
	}
	sans := append(append([]string{}, cert.DNSNames...), cert.EmailAddresses...)
	for _, ip := range cert.IPAddresses {
		sans = append(sans, ip.String())
	}
	return sans
}

// ipsecSiteCRLs reads the revocation lists of one site, or of all sites when
// agentID is empty, by site.
func (g *Gateway) ipsecSiteCRLs(ctx context.Context, agentID string) (map[string][]*ipsecSiteCRL, error) {
	sites := map[string][]*ipsecSiteCRL{}
	var site, caPEM, caKey string
	var cert ipsecSiteCert
	rows, err := repository.NewIPSecSQL(g.dbManager.GetDB()).ListSiteCertificatesForCRLRows(ctx, agentID)
	err = readRows(rows, err, func() error {
		if err := rows.Scan(&site, &caPEM, &caKey, &cert.pem, &cert.revoked, &cert.revokedAt, &cert.active, &cert.expired); err != nil {
			return err
		}
		if caPEM == "" {
			return nil
		}
		var list *ipsecSiteCRL
		for _, have := range sites[site] {
			if strings.TrimSpace(have.caPEM) == strings.TrimSpace(caPEM) {
				list = have
			}
		}
		if list == nil {
			list = &ipsecSiteCRL{caPEM: caPEM, caKeyEncrypted: caKey}
			sites[site] = append(sites[site], list)
		}
		list.certs = append(list.certs, cert)
		return nil
	})
	return sites, err
}

// ipsecCRLSignature identifies what a site has to refuse.
func ipsecCRLSignature(lists []*ipsecSiteCRL, now time.Time) string {
	var parts []string
	for _, list := range lists {
		for _, e := range list.entries(now) {
			parts = append(parts, list.name()+":"+e.SerialNumber.String())
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

// ipsecPublishedCRLs remembers what each site last confirmed, and lets only
// one publication run per site: an older list must not overtake a newer one.
var ipsecPublishedCRLs = struct {
	mu        sync.Mutex
	signature map[string]string
	site      map[string]*sync.Mutex
}{signature: map[string]string{}, site: map[string]*sync.Mutex{}}

func lockIPSecCRLSite(agentID string) func() {
	ipsecPublishedCRLs.mu.Lock()
	m := ipsecPublishedCRLs.site[agentID]
	if m == nil {
		m = &sync.Mutex{}
		ipsecPublishedCRLs.site[agentID] = m
	}
	ipsecPublishedCRLs.mu.Unlock()
	m.Lock()
	return m.Unlock
}

// publishIPSecCRLs builds the site's revocation lists and installs them.
func (g *Gateway) publishIPSecCRLs(ctx context.Context, agentID string) error {
	defer lockIPSecCRLSite(agentID)()
	sites, err := g.ipsecSiteCRLs(ctx, agentID)
	if err != nil {
		return fmt.Errorf("read the revoked certificates: %w", err)
	}
	now := time.Now()
	lists := sites[agentID]
	var unsignable error
	for _, list := range lists {
		entries := list.entries(now)
		crlPEM, err := g.signIPSecCRL(agentID, list, entries, now)
		if err != nil {
			if !errors.Is(err, errIPSecCANoCRL) {
				return err
			}
			if len(entries) > 0 {
				unsignable = err
			}
			continue
		}
		if _, err := g.SendCommandAndWait(agentID, "ipsec_load_crl", map[string]interface{}{
			"name": list.name(), "crl_pem": crlPEM,
		}, ipsecCommandTimeout); err != nil {
			return fmt.Errorf("the revocation list did not reach the site: %w", err)
		}
	}
	ipsecPublishedCRLs.mu.Lock()
	ipsecPublishedCRLs.signature[agentID] = ipsecCRLSignature(lists, now)
	ipsecPublishedCRLs.mu.Unlock()
	return unsignable
}

func (g *Gateway) signIPSecCRL(agentID string, list *ipsecSiteCRL, entries []x509.RevocationListEntry, now time.Time) (string, error) {
	block, _ := pem.Decode([]byte(list.caPEM))
	if block == nil {
		return "", errIPSecCANoCRL
	}
	caCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil || !openvpnCACanSignCRL(caCert) || list.caKeyEncrypted == "" {
		return "", errIPSecCANoCRL
	}
	keyPEM, err := g.decryptIPSecKey(agentID, list.caKeyEncrypted)
	if err != nil {
		return "", fmt.Errorf("open the CA key: %w", err)
	}
	key, err := parsePEMPrivateKey(keyPEM)
	if err != nil {
		return "", fmt.Errorf("read the CA key: %w", err)
	}
	signer, ok := key.(crypto.Signer)
	if !ok {
		return "", errIPSecCANoCRL
	}
	crlPEM, _, _, err := buildOpenVPNCRL(caCert, signer, "", entries, now)
	if err != nil {
		return "", fmt.Errorf("sign the revocation list: %w", err)
	}
	return crlPEM, nil
}

// syncIPSecCRLs brings every connected site up to date whose lists changed
// since it last confirmed them: access that ran out or was extended, and
// revocations while the site was offline. After a gateway start every site is
// asked once; it ignores a list it already has.
func (g *Gateway) syncIPSecCRLs(ctx context.Context) {
	sites, err := g.ipsecSiteCRLs(ctx, "")
	if err != nil {
		logger.Error("IPSec revocation lists: %v", err)
		return
	}
	for agentID, lists := range sites {
		if g.GetAgentByID(agentID) == nil {
			continue
		}
		ipsecPublishedCRLs.mu.Lock()
		published, known := ipsecPublishedCRLs.signature[agentID]
		ipsecPublishedCRLs.mu.Unlock()
		if known && published == ipsecCRLSignature(lists, time.Now()) {
			continue
		}
		if err := g.publishIPSecCRLs(ctx, agentID); err != nil {
			logger.Warning("IPSec revocation lists of %s: %v", agentID, err)
		}
	}
}

// checkIPSecClientFree says, in words for the user, why the name or identity
// cannot be used on the interface; "" when it can. Two clients with one
// identity could not be told apart. exceptID is the client being changed.
func (g *Gateway) checkIPSecClientFree(ctx context.Context, interfaceID, exceptID int, name, remoteID string) (string, error) {
	var otherName, otherID string
	var sameName bool
	err := repository.NewIPSecSQL(g.dbManager.GetDB()).
		FindConflictingClientRow(ctx, interfaceID, exceptID, name, remoteID).Scan(&otherName, &otherID, &sameName)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if sameName {
		return fmt.Sprintf("A client named %q already exists on this interface", otherName), nil
	}
	return fmt.Sprintf("The client %q already uses the remote ID %q on this interface", otherName, otherID), nil
}

// checkIPSecClientCertificate says why certificate certID cannot be assigned to
// a client of the interface; "" when it can.
func (g *Gateway) checkIPSecClientCertificate(ctx context.Context, interfaceID, certID int) (string, error) {
	ok, err := repository.NewIPSecSQL(g.dbManager.GetDB()).IsUsableClientCertificate(ctx, interfaceID, certID)
	if err != nil || ok {
		return "", err
	}
	return "This certificate is revoked, expired or not a client certificate of the interface's certificate authority", nil
}

// ipsecInterfaceLocalID is the server identity of an interface, "" if unknown.
func (g *Gateway) ipsecInterfaceLocalID(ctx context.Context, interfaceID int) string {
	var localID string
	if err := g.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT COALESCE(local_id, '') FROM ipsec_interfaces WHERE id = $1`, interfaceID).Scan(&localID); err != nil {
		logger.Warning("local_id of IPSec interface %d: %v", interfaceID, err)
	}
	return localID
}

// applyIPSecClientAccess makes a changed identity, certificate or expiry count
// on the client's site. before is the client as the site still knows it; with
// endSession its running session ends. The result says what is still missing,
// "" when the site is current.
func (g *Gateway) applyIPSecClientAccess(ctx context.Context, before *ipsecClientSession, endSession bool) string {
	if g.GetAgentByID(before.agentID) == nil {
		return "The site is offline. The change to the client's access takes effect there once it is back."
	}
	if err := g.publishIPSecCRLs(ctx, before.agentID); err != nil {
		logger.Warning("IPSec client %d: %v", before.connID, err)
		if errors.Is(err, errIPSecCANoCRL) {
			return "Saved, but " + errIPSecCANoCRL.Error()
		}
		return "Saved, but the site did not take over the change to the client's access yet. This is retried automatically."
	}
	if endSession && before.identifiable() {
		if err := g.endIPSecClientSession(before); err != nil {
			logger.Warning("IPSec client %d: %v", before.connID, err)
			return "Saved, but the client's running session could not be ended."
		}
	}
	return ""
}

// afterIPSecCertRevoked installs the revocation on the certificate's site and
// ends the sessions of the clients that use it. The result says what is still
// missing, "" when nothing is.
func (g *Gateway) afterIPSecCertRevoked(ctx context.Context, certID int, agentID string) string {
	const unknownClients = "The certificate is revoked, but its clients could not be read."
	var ids []int
	var id int
	rows, err := repository.NewIPSecSQL(g.dbManager.GetDB()).ListConnectionIDsWithCertificateRows(ctx, certID)
	if err = readRows(rows, err, func() error {
		err := rows.Scan(&id)
		ids = append(ids, id)
		return err
	}); err != nil {
		logger.Error("Clients of IPSec certificate %d: %v", certID, err)
		return unknownClients
	}
	if len(ids) == 0 {
		return g.applyIPSecClientAccess(ctx, &ipsecClientSession{agentID: agentID}, false)
	}
	for _, id := range ids {
		s, err := g.loadIPSecClientSession(ctx, id)
		if err != nil {
			logger.Error("IPSec client %d: %v", id, err)
			return unknownClients
		}
		if warning := g.applyIPSecClientAccess(ctx, s, true); warning != "" {
			return warning
		}
	}
	return ""
}

// replaceIPSecCertOnTwins gives the clones of a client their copy of its new
// certificate, then revokes their copy of the old one. In this order the clone
// is never without a valid certificate.
func (g *Gateway) replaceIPSecCertOnTwins(ctx context.Context, oldCertID, newCertID int) {
	g.propagateIPSecCertRegenToTwins(ctx, oldCertID, newCertID)
	g.propagateIPSecCertRevocationToTwins(ctx, oldCertID, "superseded")
}

// endRevokedIPSecCertOnTwin makes a revocation count on the site of a clone.
func (g *Gateway) endRevokedIPSecCertOnTwin(ctx context.Context, cloneCAID int, serial string) {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	var certID int
	if err := repo.FindCloneCertBySerialRow(ctx, cloneCAID, serial).Scan(&certID); err != nil {
		logger.Warning("[TwinCertPropagation] revoked cert %s of clone CA %d: %v", serial, cloneCAID, err)
		return
	}
	agentID := g.ipsecAgentIDForCA(ctx, g.dbManager.GetDB(), cloneCAID)
	if warning := g.afterIPSecCertRevoked(ctx, certID, agentID); warning != "" {
		logger.Warning("[TwinCertPropagation] clone CA %d (%s): %s", cloneCAID, agentID, warning)
	}
}

// endRevokedIPSecSession ends the session of an unknown client that signed in
// with a revoked certificate: it was deleted while its site was offline and
// stayed connected. Other unknown clients (EAP accounts without a client entry)
// are left alone.
func (g *Gateway) endRevokedIPSecSession(ctx context.Context, agentID, interfaceName, remoteID string) {
	name := services.ExtractCNFromDN(remoteID)
	if name == "" {
		name, _, _ = strings.Cut(remoteID, "@")
	}
	if name == "" {
		return
	}
	revoked, err := repository.NewIPSecSQL(g.dbManager.GetDB()).IdentityOnlyRevoked(ctx, agentID, name)
	if err != nil {
		logger.Error("IPSec client %s on %s: %v", remoteID, interfaceName, err)
		return
	}
	if !revoked {
		return
	}
	if _, err := g.SendCommandAndWait(agentID, "ipsec_terminate", map[string]interface{}{
		"interface_name": interfaceName, "identities": []string{remoteID},
	}, ipsecCommandTimeout); err != nil {
		logger.Error("IPSec client %s on %s signed in with a revoked certificate, its session could not be ended: %v", remoteID, interfaceName, err)
		return
	}
	logger.Info("IPSec client %s on %s signed in with a revoked certificate; session ended", remoteID, interfaceName)
}

// endExpiredIPSecSession ends the session of a client whose access has run out
// and reports whether it has. remoteID is the identity the site reported.
func (g *Gateway) endExpiredIPSecSession(ctx context.Context, connID int, remoteID string) bool {
	s, err := g.loadIPSecClientSession(ctx, connID)
	if err != nil {
		logger.Error("IPSec client %d: %v", connID, err)
		return false
	}
	if !s.expired {
		return false
	}
	args := s.siteArgs()
	if remoteID != "" {
		args["identities"] = []string{remoteID}
	}
	if _, err := g.SendCommandAndWait(s.agentID, "ipsec_terminate", args, ipsecCommandTimeout); err != nil {
		logger.Error("IPSec client %d (%s): access has run out, its session could not be ended: %v", connID, s.name, err)
		return false // shown as connected, so the expiry worker tries again
	}
	logger.Info("IPSec client %d (%s): access has run out, session ended", connID, s.name)
	return true
}

// issueMissingIPSecClientCert gives a client without a certificate its own,
// with an identity derived from its name when it has none. The error is meant
// for the user.
func (g *Gateway) issueMissingIPSecClientCert(ctx context.Context, connID int) (*ipsecClientSession, error) {
	conn, err := g.getIPSecConnectionByID(ctx, connID)
	if err != nil {
		return nil, fmt.Errorf("the client could not be loaded: %w", err)
	}
	if isManagedTwinClone(ctx, g.dbManager.GetDB(), "ipsec", conn.InterfaceID) {
		return nil, errors.New("this client has no certificate yet; it is copied from the source interface of the twin")
	}
	iface, err := g.getIPSecInterfaceByID(ctx, conn.InterfaceID)
	if err != nil {
		return nil, fmt.Errorf("the interface could not be loaded: %w", err)
	}
	if !iface.issuesClientCerts() {
		return nil, errors.New("this client has no certificate, and its interface does not issue any")
	}
	if id := derefString(conn.RemoteID); id == "" || id == "%any" {
		derived := deriveIPSecRemoteIDFromConnectionName(conn.ConnectionName, derefString(iface.LocalID))
		if msg, err := g.checkIPSecClientFree(ctx, conn.InterfaceID, connID, conn.ConnectionName, derived); err != nil {
			return nil, fmt.Errorf("the existing clients could not be checked: %w", err)
		} else if msg != "" {
			return nil, errors.New(msg + "; give this client a remote ID first")
		}
		if err := repository.NewIPSecSQL(g.dbManager.GetDB()).SetConnectionRemoteID(ctx, connID, derived); err != nil {
			return nil, fmt.Errorf("the remote ID could not be stored: %w", err)
		}
		conn.RemoteID = &derived
	}
	g.autoIssueClientCert(ctx, iface, conn)
	s, err := g.loadIPSecClientSession(ctx, connID)
	if err != nil {
		return nil, fmt.Errorf("the client could not be loaded: %w", err)
	}
	if s.certID == 0 {
		return nil, errors.New("no certificate could be issued for this client (see the gateway log)")
	}
	return s, nil
}
