package main

import (
	"context"
	"crypto/rsa"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// openvpnSharedCA is a stored CA a new server gets its certificate from.
type openvpnSharedCA struct{ cert, key, crl string }

// openvpnCAForNewServer loads the CA an operator selected for a new server on
// agentID. It must belong to the same site: each site has its own row and
// revocation list, so a client revoked elsewhere would still be let in here.
func (g *Gateway) openvpnCAForNewServer(ctx context.Context, agentID string, caID int) (*openvpnSharedCA, int, error) {
	ca, err := NewOpenVPNCARepository(g.dbManager.GetDB()).GetByID(ctx, caID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && ca == nil) {
		return nil, http.StatusBadRequest, errors.New("The selected certificate authority does not exist") //nolint:staticcheck // shown to the operator
	}
	if err != nil {
		logger.Error("OpenVPN CA %d: %v", caID, err)
		return nil, http.StatusInternalServerError, errors.New("Failed to load the certificate authority") //nolint:staticcheck // shown to the operator
	}
	if ca.AgentID != agentID {
		return nil, http.StatusBadRequest, errors.New("The selected certificate authority belongs to another site") //nolint:staticcheck // shown to the operator
	}
	cert, signer, err := g.openvpnCASigner(ca)
	_, isRSA := signer.(*rsa.PrivateKey) // the only kind the site can use
	if err != nil || !isRSA || time.Now().After(cert.NotAfter) {
		logger.Warning("OpenVPN CA %d cannot be used for a new server (RSA key: %v): %v", caID, isRSA, err)
		return nil, http.StatusBadRequest, errors.New("The selected certificate authority is expired or cannot sign certificates") //nolint:staticcheck // shown to the operator
	}
	return &openvpnSharedCA{cert: ca.CACert, key: g.decryptKeyMaterial(ca.AgentID, ca.CAKeyEncrypted), crl: ptrToString(ca.CRL)}, 0, nil
}

// openvpnCreateData is the payload of openvpn_create_interface. Values the
// request leaves out are left out here too: the site and the row then use the
// same defaults.
func openvpnCreateData(req *OpenVPNInterfaceCreateRequest, pushDNS []string, tlsCryptV2ServerKey string, ca *openvpnSharedCA) map[string]interface{} {
	data := map[string]interface{}{
		"interface_name":          req.InterfaceName,
		"interface_type":          req.InterfaceType,
		"interface_role":          req.InterfaceRole,
		"interface_mode":          req.InterfaceMode,
		"listen_port":             req.ListenPort,
		"protocol":                req.Protocol,
		"server_network":          req.ServerNetwork,
		"server_network_ipv6":     req.ServerNetworkIPv6,
		"push_routes":             req.PushRoutes,
		"push_dns":                pushDNS,
		"cipher":                  req.Cipher,
		"tls_mode":                req.TLSMode,
		"tls_crypt_v2_server_key": tlsCryptV2ServerKey,
		"client_to_client":        req.ClientToClient,
		"compress":                req.Compress,
	}
	if req.AuthDigest != "" {
		data["auth_digest"] = req.AuthDigest
	}
	for key, v := range map[string]int{
		"keepalive_interval": req.KeepaliveInterval, "keepalive_timeout": req.KeepaliveTimeout,
		"max_clients": req.MaxClients, "log_verbosity": req.LogVerbosity,
	} {
		if v > 0 {
			data[key] = v
		}
	}
	if ca != nil {
		data["ca_cert"], data["ca_key"], data["ca_crl"] = ca.cert, ca.key, ca.crl
	}
	return data
}
