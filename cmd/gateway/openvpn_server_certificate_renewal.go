package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// openvpnServerCertTimeout leaves time for a new key and two restarts.
const openvpnServerCertTimeout = 2 * time.Minute

// renewDueOpenVPNServerCertificates asks the site of every OpenVPN server to renew
// the server's certificate if it ends within deviceCertRenewBefore. The site
// decides: it has the certificate in use, which the database lacks for a server
// that was imported. Each clone has its own row and gets a certificate of its own.
func (g *Gateway) renewDueOpenVPNServerCertificates(ctx context.Context, done func(deviceCert, error)) {
	interfaces, _, err := NewOpenVPNInterfacesRepository(g.dbManager.GetDB()).GetAll(ctx, &OpenVPNInterfaceListFilters{})
	if err != nil {
		logger.Error("[Certificates] OpenVPN servers not readable: %v", err)
		return
	}
	for i := range interfaces {
		iface := &interfaces[i]
		if iface.InterfaceMode == "client" {
			continue
		}
		cert := deviceCert{protocol: "OpenVPN", name: iface.InterfaceName, interfaceName: iface.InterfaceName, server: true}
		if stored := parseCertificatePEM(ptrToString(iface.ServerCert)); stored != nil {
			cert.expiresAt = stored.NotAfter
		}
		renewed, err := g.renewOpenVPNServerCertificate(ctx, iface, &cert)
		switch {
		case renewed:
			done(cert, nil)
		case err == nil:
		case !cert.expiresAt.IsZero() && time.Until(cert.expiresAt) < deviceCertRenewBefore:
			done(cert, err)
		default:
			logger.Info("[Certificates] server %s on %s not checked: %v", iface.InterfaceName, iface.AgentID, err)
		}
	}
}

// renewOpenVPNServerCertificate has the site check and renew one server. It sets
// the end of the certificate the site has found.
func (g *Gateway) renewOpenVPNServerCertificate(ctx context.Context, iface *OpenVPNInterface, cert *deviceCert) (bool, error) {
	if g.GetAgentByID(iface.AgentID) == nil {
		return false, errOpenVPNSiteOffline
	}
	// An update sends and saves the complete server, the certificate included.
	defer lockChange("openvpn-interface", iface.ID)()
	response, err := g.SendCommandAndWait(iface.AgentID, "openvpn_renew_server_cert", map[string]interface{}{
		"interface_name":    iface.InterfaceName,
		"renew_before_days": deviceCertRenewBefore.Hours() / 24,
	}, openvpnServerCertTimeout)
	if err != nil {
		return false, err
	}
	result, _ := response["result"].(map[string]interface{})
	expires, _ := result["expires_at"].(string)
	if cert.expiresAt, err = time.Parse(time.RFC3339, expires); err != nil {
		return false, fmt.Errorf("the site did not name the end of the certificate: %w", err)
	}
	if reason, _ := result["renew_error"].(string); reason != "" {
		return false, errors.New(reason)
	}
	if renewed, _ := result["renewed"].(bool); !renewed {
		return false, nil
	}
	// The site uses the new one already. If it cannot be stored, a later rebuild
	// of the server brings back the former, and the next run renews that one.
	certPEM, _ := result["server_cert"].(string)
	keyPEM, _ := result["server_key"].(string)
	key, err := g.agentKeyManager.EncryptKey(keyPEM)
	if err == nil {
		err = repository.NewCertificateRenewalSQL(g.dbManager.GetDB()).SetOpenVPNServerCertificate(ctx, iface.ID, certPEM, key)
	}
	if err != nil {
		logger.Error("[Certificates] renewed certificate of server %s not stored: %v", iface.InterfaceName, err)
	}
	return true, nil
}
