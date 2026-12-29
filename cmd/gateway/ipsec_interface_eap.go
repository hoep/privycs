package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ipsecServerNeedsCert: the server proves itself with a certificate; with
// EAP-TLS only the client side is EAP.
func ipsecServerNeedsCert(authMethod string) bool {
	return authMethod == "pubkey" || authMethod == "eap-tls"
}

// issuesClientCerts: clients of the interface sign in with a certificate of its
// own CA.
func (iface *IPSecInterface) issuesClientCerts() bool {
	return iface.CAID != nil && *iface.CAID > 0 && ipsecServerNeedsCert(iface.AuthMethod)
}

// prepareEAP turns the choice "EAP-MSCHAPv2" into what the site can run: the
// server authenticates with a certificate, the devices with user and password.
// Stored as it was sent, the interface had neither a certificate nor a user,
// and no device could connect.
func (req *CreateIPSecInterfaceRequest) prepareEAP() error {
	if req.AuthMethod != "eap-mschapv2" && req.AuthMethod != "eap-tls" {
		return nil
	}
	if req.InterfaceType != "roadwarrior" && req.InterfaceType != "overlay_clients" {
		return errors.New("EAP is only available on interfaces that devices connect to; use a certificate or a preshared key between sites")
	}
	if req.AuthMethod == "eap-tls" {
		return nil
	}
	user, password := ptrToString(req.EAPIdentity), ptrToString(req.EAPSecret)
	if user != "" || password != "" {
		if ve := services.ValidateIPSecEAPUserCreate(user, password); ve != nil {
			return errors.New(ve.Msg)
		}
	}
	req.AuthMethod = "pubkey"
	req.EAPEnabled = true
	return nil
}

// enableIPSecEAP switches EAP on for a new interface and stores its first
// user. It returns a warning for the answer if that fails.
func (g *Gateway) enableIPSecEAP(ctx context.Context, req *CreateIPSecInterfaceRequest, created *IPSecInterface) string {
	if !req.EAPEnabled {
		return ""
	}
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	err := repo.EnableInterfaceEAP(ctx, created.ID)
	if password := ptrToString(req.EAPSecret); err == nil && password != "" {
		_, err = repo.InsertEAPUser(ctx, created.ID, ptrToString(req.EAPIdentity), EncryptedString(password))
	}
	if err != nil {
		logger.Error("IPSec %s created, but EAP was not set up: %v", created.InterfaceName, err)
		return "the interface was created, but its EAP user could not be stored; devices cannot sign in with user name and password"
	}
	created.EAPEnabled = true
	g.ensureEAPClients(ctx, created.ID)
	return ""
}

func joinWarnings(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + "; " + b
}

// ipsecInterfaceOfConnection returns the interface a strongSwan connection
// belongs to. The site runs more connections for one interface: "-bypass-<id>"
// for a client with bypass networks and "-eap" for user name and password.
func (g *Gateway) ipsecInterfaceOfConnection(ctx context.Context, agentID, connection string) string {
	if idx := strings.Index(connection, "-bypass-"); idx > 0 {
		return connection[:idx]
	}
	base, isEAP := strings.CutSuffix(connection, "-eap")
	if !isEAP || base == "" {
		return connection
	}
	// The interface itself may be called "...-eap".
	_, err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetInterfaceIDByName(ctx, agentID, connection)
	if errors.Is(err, sql.ErrNoRows) {
		return base
	}
	if err != nil {
		logger.Error("IPSec connection %s on %s: %v", connection, agentID, err)
	}
	return connection
}
