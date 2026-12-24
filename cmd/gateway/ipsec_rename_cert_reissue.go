package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// deriveIPSecRemoteIDFromConnectionName converts a human-friendly connection
// name (e.g. "Example Device") into the remote_id slug form used by
// autoIssueClientCert (e.g. "example-device@<localID>"). Spaces are
// replaced with hyphens and the whole string is lower-cased; non-ASCII
// alphanumerics are passed through unchanged because strongSwan tolerates
// them inside identities.
//
// The localID suffix matches what the cert SAN already contains so the
// post-rename cert remains addressable both as a DNS name (cn.localID) and
// as an email (remote_id == cn@localID).
func deriveIPSecRemoteIDFromConnectionName(connectionName, localID string) string {
	cn := strings.ToLower(strings.TrimSpace(connectionName))
	cn = strings.ReplaceAll(cn, " ", "-")
	cn = strings.ReplaceAll(cn, "_", "-")
	if cn == "" {
		return ""
	}
	if localID == "" {
		return cn
	}
	return cn + "@" + localID
}

// reissueIPSecCertForConnection replaces a client's certificate by one for its
// new identity, so CN and SANs match what its profile signs in with (otherwise
// strongSwan refuses the authentication, RFC 7296 code 24).
//
// The new certificate is issued and linked first; only then is the old one
// revoked, so a failure leaves the client on a valid certificate. The old one
// stays valid when another client uses it as well. The caller installs the
// revocation on the site (applyIPSecClientAccess).
func (g *Gateway) reissueIPSecCertForConnection(ctx context.Context, connID, oldCertID int, newCommonName string, newSANs []string) error {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())

	existing, err := g.getIPSecCertificateByID(ctx, oldCertID)
	if err != nil {
		return fmt.Errorf("load existing cert %d: %w", oldCertID, err)
	}

	// Recover original validity window so the regenerated cert has the same
	// lifetime as before.
	validityDays := int(existing.ExpiresAt.Sub(existing.IssuedAt).Hours() / 24)
	if validityDays <= 0 {
		validityDays = 730 // 2 years default for client certs
	}

	ca, err := g.getIPSecCAByID(ctx, existing.CAID)
	if err != nil {
		return fmt.Errorf("load CA %d: %w", existing.CAID, err)
	}
	if ca.CACertificate == "" || ca.CAKeyEncrypted == "" {
		return fmt.Errorf("CA %d has no certificate data", existing.CAID)
	}

	req := CreateIPSecCertificateRequest{
		CAID:                  existing.CAID,
		CommonName:            newCommonName,
		CertificateType:       existing.CertificateType,
		SubjectAltNames:       newSANs,
		KeyUsage:              existing.KeyUsage,
		ExtKeyUsage:           existing.ExtKeyUsage,
		ValidityDays:          validityDays,
		CRLDistributionPoints: ca.CRLDistributionPoints,
	}

	nextSerial, err := g.getAndIncrementCASerial(ctx, existing.CAID)
	if err != nil {
		return fmt.Errorf("allocate serial: %w", err)
	}
	caKeyPlain, err := g.decryptIPSecKey(ca.AgentID, ca.CAKeyEncrypted)
	if err != nil {
		return fmt.Errorf("decrypt CA key: %w", err)
	}
	certPEM, keyPEM, err := generateIPSecCertKeyPair(ca.CACertificate, caKeyPlain, &req, nextSerial)
	if err != nil {
		return fmt.Errorf("generate cert+key: %w", err)
	}
	created, err := g.createIPSecCertificate(ctx, &req, certPEM, keyPEM)
	if err != nil {
		return fmt.Errorf("persist new cert: %w", err)
	}
	if err := repo.SetConnectionCertificate(ctx, connID, created.ID); err != nil {
		return fmt.Errorf("link new cert %d: %w", created.ID, err)
	}

	others, err := repo.CountOtherConnectionsWithCertificate(ctx, oldCertID, connID)
	if err == nil && others == 0 {
		err = g.revokeIPSecCertificate(ctx, oldCertID, "superseded")
	}
	if err != nil {
		return fmt.Errorf("revoke old cert %d: %w", oldCertID, err)
	}

	// Push new cert to the agent's swanctl x509/private dirs. Fire-and-forget
	// — the agent's periodic sync will pick the cert if this push fails.
	if deployErr := g.deployIPSecCertToAgent(ca.AgentID, created.ID, newCommonName, certPEM, keyPEM); deployErr != nil {
		logger.Warning("Failed to deploy new IPSec cert %d to agent %s: %v", created.ID, ca.AgentID, deployErr)
	}
	if others == 0 {
		go g.replaceIPSecCertOnTwins(context.WithoutCancel(ctx), oldCertID, created.ID)
	}

	logger.Info("Reissued IPSec client cert for connection %d: old cert %d (CN=%q), new cert %d (CN=%q)",
		connID, oldCertID, existing.CommonName, created.ID, newCommonName)
	return nil
}
