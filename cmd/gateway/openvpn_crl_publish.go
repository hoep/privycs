package main

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN certificate revocation, with the gateway as the CRL authority.
//
// Revoking or deleting an OpenVPN client never reached the servers: the
// revoke command lacked the certificate and CA the site needed (the site
// answered with an error the gateway ignored and reported success), the
// site would have built a CRL holding only that one certificate, its CRL
// update wrote to a path the server does not read, and deleting a client
// revoked nothing. A revoked or deleted client's configuration kept
// connecting.
//
// publishOpenVPNCRL builds the CA's complete CRL on the gateway (which holds
// the CA certificate and key), stores it, and installs it on every server
// that uses the CA. OpenVPN reads its crl-verify file at each new
// connection, so no restart is needed.

// openvpnCRLValidity is how long a published CRL is valid. OpenVPN refuses
// every client once a CRL's next update has passed, so this is long; any
// revocation republishes it.
const openvpnCRLValidity = 365 * 24 * time.Hour

// publishOpenVPNCRL rebuilds the CRL of CA caID from every certificate its
// stored CRL already lists, every revoked client of the interfaces using
// the CA, and extraSerials (a client being deleted, whose row will be gone).
// It signs and stores the CRL, then installs it on each interface that uses
// the CA. The error names every interface the CRL did not reach; the stored
// CRL is still the new one.
func (g *Gateway) publishOpenVPNCRL(ctx context.Context, caID int, extraSerials ...*big.Int) error {
	db := g.dbManager.GetDB()
	caRepo := NewOpenVPNCARepository(db)
	ca, err := caRepo.GetByID(ctx, caID)
	if err != nil {
		return fmt.Errorf("load CA %d: %w", caID, err)
	}
	caCert, signer, err := g.openvpnCASigner(ca)
	if err != nil {
		return err
	}

	interfaces, err := g.openvpnInterfacesUsingCA(ctx, caID)
	if err != nil {
		return err
	}

	var revoked []x509.RevocationListEntry
	clientRepo := NewOpenVPNClientsRepository(db)
	for _, iface := range interfaces {
		clients, cerr := clientRepo.GetByInterfaceID(ctx, iface.ID)
		if cerr != nil {
			return fmt.Errorf("load clients of %s: %w", iface.InterfaceName, cerr)
		}
		for _, c := range clients {
			if !c.CertificateRevoked {
				continue
			}
			at := time.Now()
			if c.CertificateRevokedAt != nil {
				at = *c.CertificateRevokedAt
			}
			serials, serr := g.openvpnClientSerials(ctx, &c)
			if serr != nil {
				return fmt.Errorf("client %s: %w", c.ClientName, serr)
			}
			for _, serial := range serials {
				revoked = append(revoked, x509.RevocationListEntry{SerialNumber: serial, RevocationTime: at})
			}
		}
	}
	for _, s := range extraSerials {
		if s != nil {
			revoked = append(revoked, x509.RevocationListEntry{SerialNumber: s, RevocationTime: time.Now()})
		}
	}
	previous := ""
	if ca.CRL != nil {
		previous = *ca.CRL
	}
	crlPEM, nextUpdate, count, err := buildOpenVPNCRL(caCert, signer, previous, revoked, time.Now())
	if err != nil {
		return fmt.Errorf("sign CRL of CA %d: %w", caID, err)
	}
	if err := caRepo.UpdateCRL(ctx, caID, crlPEM, nextUpdate); err != nil {
		return fmt.Errorf("store CRL of CA %d: %w", caID, err)
	}

	var missed []string
	for _, iface := range interfaces {
		if err := g.installOpenVPNCRL(iface.AgentID, iface.InterfaceName, crlPEM); err != nil {
			logger.Warning("OpenVPN CRL of CA %d not installed on %s (%s): %v", caID, iface.InterfaceName, iface.AgentID, err)
			missed = append(missed, fmt.Sprintf("%s (%v)", iface.InterfaceName, err))
		}
	}
	logger.Info("OpenVPN CRL of CA %d published: %d revoked, %d interface(s), %d not reached", caID, count, len(interfaces), len(missed))
	if len(missed) > 0 {
		return &openvpnCRLNotInstalledError{fmt.Sprintf("revocation list not installed on %s", strings.Join(missed, ", "))}
	}
	return nil
}

// openvpnCRLNotInstalledError: the CRL was built and stored but did not reach
// one or more servers. Its message is meant for the operator; any other
// publishOpenVPNCRL error is internal and only logged.
type openvpnCRLNotInstalledError struct{ msg string }

func (e *openvpnCRLNotInstalledError) Error() string { return e.msg }

// openvpnCRLUserMessage is what an operator is told about a failed
// publishOpenVPNCRL: which servers it did not reach, or a generic note.
func openvpnCRLUserMessage(err error) string {
	var notInstalled *openvpnCRLNotInstalledError
	if errors.As(err, &notInstalled) {
		return notInstalled.msg
	}
	if errors.Is(err, errOpenVPNCANoCRLSign) {
		return errOpenVPNCANoCRLSign.Error()
	}
	return "the revocation list could not be built (see the gateway log)"
}

// buildOpenVPNCRL signs a CRL that lists every certificate the previous CRL
// (PEM, may be empty) listed plus revoked, each serial once. It returns the
// PEM, its next update and the number of revoked certificates.
func buildOpenVPNCRL(caCert *x509.Certificate, signer crypto.Signer, previous string, revoked []x509.RevocationListEntry, now time.Time) (string, time.Time, int, error) {
	entries := map[string]x509.RevocationListEntry{}
	var order []string
	add := func(e x509.RevocationListEntry) {
		key := e.SerialNumber.String()
		if _, seen := entries[key]; !seen {
			entries[key] = e
			order = append(order, key)
		}
	}
	// Keep what the previous CRL revoked: deleted clients exist nowhere else.
	if block, _ := pem.Decode([]byte(previous)); block != nil {
		if prev, err := x509.ParseRevocationList(block.Bytes); err == nil {
			for _, e := range prev.RevokedCertificateEntries {
				add(x509.RevocationListEntry{SerialNumber: e.SerialNumber, RevocationTime: e.RevocationTime})
			}
		}
	}
	for _, e := range revoked {
		add(e)
	}
	list := &x509.RevocationList{
		Number:     big.NewInt(now.UnixNano()),
		ThisUpdate: now,
		NextUpdate: now.Add(openvpnCRLValidity),
	}
	for _, key := range order {
		list.RevokedCertificateEntries = append(list.RevokedCertificateEntries, entries[key])
	}
	der, err := x509.CreateRevocationList(rand.Reader, list, openvpnCRLIssuer(caCert), signer)
	if err != nil {
		return "", time.Time{}, 0, err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "X509 CRL", Bytes: der})), list.NextUpdate, len(order), nil
}

// openvpnCASigner returns the CA certificate and its private key.
func (g *Gateway) openvpnCASigner(ca *OpenVPNCA) (*x509.Certificate, crypto.Signer, error) {
	block, _ := pem.Decode([]byte(ca.CACert))
	if block == nil {
		return nil, nil, fmt.Errorf("CA %d has no certificate", ca.ID)
	}
	caCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("parse CA %d certificate: %w", ca.ID, err)
	}
	if !openvpnCACanSignCRL(caCert) {
		return nil, nil, errOpenVPNCANoCRLSign
	}
	key, err := parsePEMPrivateKey(g.decryptKeyMaterial(ca.AgentID, ca.CAKeyEncrypted))
	if err != nil {
		return nil, nil, fmt.Errorf("read CA %d key: %w", ca.ID, err)
	}
	signer, ok := key.(crypto.Signer)
	if !ok {
		return nil, nil, fmt.Errorf("CA %d key cannot sign", ca.ID)
	}
	return caCert, signer, nil
}

// errOpenVPNCANoCRLSign: the CA certificate does not allow signing CRLs
// (it has a key usage extension without cRLSign). OpenVPN checks the same,
// so revocation cannot work for servers using this CA; there is nothing to
// publish or install.
var errOpenVPNCANoCRLSign = errors.New("the certificate authority of this server cannot sign revocation lists, so revocation has no effect on it")

// openvpnCRLIssuer returns the CA certificate to sign a CRL with. A CA
// without a key usage extension is not restricted (RFC 5280; OpenSSL accepts
// its CRLs), but x509.CreateRevocationList insists on the cRLSign bit: for
// such a CA it gets a copy with the bit set. Only that check reads it; the
// CRL's issuer name, key identifier and signature are the CA's own.
func openvpnCRLIssuer(caCert *x509.Certificate) *x509.Certificate {
	if caCert.KeyUsage != 0 {
		return caCert
	}
	issuer := *caCert
	issuer.KeyUsage = x509.KeyUsageCRLSign
	return &issuer
}

// openvpnCACanSignCRL reports whether CRLs signed by caCert are valid: a CA
// without a key usage extension is unrestricted, one with the extension must
// include cRLSign (what OpenSSL checks when verifying).
func openvpnCACanSignCRL(caCert *x509.Certificate) bool {
	return caCert.KeyUsage == 0 || caCert.KeyUsage&x509.KeyUsageCRLSign != 0
}

// openvpnInterfacesUsingCA lists the OpenVPN interfaces whose CA is caID.
func (g *Gateway) openvpnInterfacesUsingCA(ctx context.Context, caID int) ([]OpenVPNInterface, error) {
	all, _, err := NewOpenVPNInterfacesRepository(g.dbManager.GetDB()).GetAll(ctx, &OpenVPNInterfaceListFilters{})
	if err != nil {
		return nil, fmt.Errorf("list OpenVPN interfaces: %w", err)
	}
	var out []OpenVPNInterface
	for _, iface := range all {
		if iface.CAID != nil && *iface.CAID == caID {
			out = append(out, iface)
		}
	}
	return out, nil
}

// openvpnClientSerial is the serial of a client's certificate, nil when it
// has none.
func openvpnClientSerial(c *OpenVPNClient) *big.Int {
	if c.CertificatePEM == nil || *c.CertificatePEM == "" {
		return nil
	}
	block, _ := pem.Decode([]byte(*c.CertificatePEM))
	if block == nil {
		return nil
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil
	}
	return cert.SerialNumber
}

// errOpenVPNSiteOffline: the interface's site is not connected.
var errOpenVPNSiteOffline = errors.New("the site is offline")

// installOpenVPNCRL writes crlPEM to the CRL file the interface's server
// checks, and fails when the site does not confirm it.
func (g *Gateway) installOpenVPNCRL(agentID, interfaceName, crlPEM string) error {
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return errOpenVPNSiteOffline
	}
	resp, err := g.sendCommandWithTimeout(agent, GatewayMessage{
		Type:      "openvpn_update_crl",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      map[string]interface{}{"interface_name": interfaceName, "crl_pem": crlPEM},
	}, 30*time.Second)
	if err != nil {
		return fmt.Errorf("the site did not answer: %w", err)
	}
	if resp != nil && resp.Data != nil {
		if ok, _ := resp.Data["success"].(bool); !ok {
			msg, _ := resp.Data["error"].(string)
			return fmt.Errorf("the site refused it: %s", msg)
		}
	}
	return nil
}

// disconnectOpenVPNClient ends a client's running session, so a revoked or
// deleted client does not stay connected until it reconnects. A client that is
// not connected is success.
func (g *Gateway) disconnectOpenVPNClient(agentID, interfaceName, commonName string) error {
	if g.GetAgentByID(agentID) == nil {
		return errOpenVPNSiteOffline
	}
	if commonName == "" {
		return nil
	}
	err := g.sendUnifiedVPNCommand(agentID, "openvpn_disconnect_client", map[string]interface{}{
		"interface_name": interfaceName,
		"common_name":    commonName,
	})
	if err != nil {
		logger.Warning("OpenVPN client %s on %s not disconnected: %v", commonName, interfaceName, err)
	}
	return err
}

// revokeOpenVPNClientForRemoval puts an OpenVPN client's certificate on its
// CA's revocation list before the client is deleted or moved away; the CA
// otherwise keeps trusting it and the client's configuration keeps working.
// The stored CRL keeps the serial after the client row is gone. It also ends
// the client's running session.
//
// It returns an error only when the client's site is connected and the CRL
// could not be applied there (the caller then keeps the client). With the
// site offline it returns a note for the response: the stored CRL already
// holds the serial and reaches the site with its next CRL update.
func (g *Gateway) revokeOpenVPNClientForRemoval(ctx context.Context, clientID int) (offlineNote string, err error) {
	db := g.dbManager.GetDB()
	client, err := NewOpenVPNClientsRepository(db).GetByID(ctx, clientID)
	if err != nil {
		return "", nil // nothing known about it: nothing to revoke
	}
	iface, err := NewOpenVPNInterfacesRepository(db).GetByID(ctx, client.InterfaceID)
	if err != nil || iface.CAID == nil {
		return "", nil
	}
	serials, err := g.openvpnClientSerials(ctx, client)
	if err != nil {
		return "", err
	}
	if len(serials) == 0 || client.CertificateRevoked {
		return "", nil
	}
	if perr := g.publishOpenVPNCRL(ctx, *iface.CAID, serials...); perr != nil {
		if errors.Is(perr, errOpenVPNCANoCRLSign) {
			// Nothing can be revoked for this CA; deleting stays possible.
			logger.Info("OpenVPN client %d: %v; removed without revocation", clientID, perr)
			return "", nil
		}
		if g.GetAgentByID(iface.AgentID) != nil {
			logger.Error("OpenVPN client %d: revocation before removal failed: %v", clientID, perr)
			return "", fmt.Errorf("its certificate could not be revoked on the server: %s", openvpnCRLUserMessage(perr))
		}
		return "the site is offline and receives the revocation list with the next CRL update", nil
	}
	_ = g.disconnectOpenVPNClient(iface.AgentID, iface.InterfaceName, openvpnClientCommonName(client))
	return "", nil
}
