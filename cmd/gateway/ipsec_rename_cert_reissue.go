package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// deriveIPSecRemoteIDFromConnectionName converts a human-friendly connection
// name (e.g. "Alice Laptop Acme") into the remote_id slug form used by
// autoIssueClientCert (e.g. "alice-laptop-acme@<localID>"). Spaces are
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

// reissueIPSecCertForConnection regenerates the client certificate associated
// with an IPSec connection so its CN and SANs reflect the connection's
// current remote_id. Used by HandleUpdateIPSecConnection when the user
// renames the connection — without this, the .sswan profile's local.id
// would not match the cert subject and strongSwan would reject the
// authentication exchange (RFC 7296 code 24).
//
// Side effects:
//   - Revokes the old cert (reason "superseded")
//   - Issues a new cert with the new CN + SAN list
//   - Repoints every ipsec_connections.remote_cert_id that referenced the
//     old cert to the new one (handled by repointIPSecCertReferences, which
//     the existing HandleRegenerateIPSecCertificate path already trusts)
//   - Pushes the new cert to the agent so swanctl can load it on next sync
//
// Returns the new cert ID (so callers can update connection.remote_cert_id
// if they choose to) and an error if any step fails. The function is safe
// to call inside the request handler — it does not start its own DB
// transaction; the connection update is expected to land in the same
// request scope. If the reissue fails partway, the caller should NOT
// commit the rename — the connection_name + remote_id update should be
// reverted to keep DB consistent with what swanctl/strongSwan still has.
func (g *Gateway) reissueIPSecCertForConnection(ctx context.Context, connID int, newCommonName string, newSANs []string) (int, error) {
	db := g.dbManager.GetDB()

	// Find the existing cert for this connection. Prefer the explicit
	// remote_cert_id link; fall back to the same "latest non-revoked client
	// cert by CA" query the mobile-profile generator uses, so connections
	// that lost their FK link (e.g. via earlier manual cleanup) still get
	// repaired by this rename path.
	var oldCertID int
	err := db.QueryRowContext(ctx, `
		SELECT remote_cert_id FROM ipsec_connections
		WHERE id = $1 AND remote_cert_id IS NOT NULL
	`, connID).Scan(&oldCertID)
	if err != nil {
		// Fall back: latest client cert under the CA tied to this connection's
		// interface. Same logic as ipsec_mobile_profiles_api.go uses.
		fallbackErr := db.QueryRowContext(ctx, `
			SELECT c.id
			FROM ipsec_certificates c
			JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
			JOIN ipsec_interfaces ii ON ii.agent_id = ca.agent_id
			JOIN ipsec_connections ic ON ic.interface_id = ii.id
			WHERE ic.id = $1
			  AND c.certificate_type = 'client'
			  AND c.revoked = false
			ORDER BY c.created_at DESC
			LIMIT 1
		`, connID).Scan(&oldCertID)
		if fallbackErr != nil {
			return 0, fmt.Errorf("no existing client cert found for connection %d (fk: %v, fallback: %v)", connID, err, fallbackErr)
		}
	}

	existing, err := g.getIPSecCertificateByID(ctx, oldCertID)
	if err != nil {
		return 0, fmt.Errorf("load existing cert %d: %w", oldCertID, err)
	}

	// Recover original validity window so the regenerated cert has the same
	// lifetime as before.
	validityDays := int(existing.ExpiresAt.Sub(existing.IssuedAt).Hours() / 24)
	if validityDays <= 0 {
		validityDays = 730 // 2 years default for client certs
	}

	ca, err := g.getIPSecCAByID(ctx, existing.CAID)
	if err != nil {
		return 0, fmt.Errorf("load CA %d: %w", existing.CAID, err)
	}
	if ca.CACertificate == "" || ca.CAKeyEncrypted == "" {
		return 0, fmt.Errorf("CA %d has no certificate data", existing.CAID)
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

	// Revoke old cert BEFORE issuing the new one so the mobile-profile
	// generator's "latest non-revoked" fallback doesn't pick the soon-stale
	// old cert if anything goes wrong with the FK repoint below.
	if err := g.revokeIPSecCertificate(ctx, oldCertID, "superseded"); err != nil {
		return 0, fmt.Errorf("revoke old cert %d: %w", oldCertID, err)
	}

	nextSerial, err := g.getAndIncrementCASerial(ctx, existing.CAID)
	if err != nil {
		return 0, fmt.Errorf("allocate serial: %w", err)
	}

	caKeyPlain, caKeyErr := g.decryptIPSecKey(ca.AgentID, ca.CAKeyEncrypted)
	if caKeyErr != nil {
		return 0, fmt.Errorf("decrypt CA key: %w", caKeyErr)
	}
	certPEM, keyPEM, err := generateIPSecCertKeyPair(ca.CACertificate, caKeyPlain, &req, nextSerial)
	if err != nil {
		return 0, fmt.Errorf("generate cert+key: %w", err)
	}

	created, err := g.createIPSecCertificate(ctx, &req, certPEM, keyPEM)
	if err != nil {
		return 0, fmt.Errorf("persist new cert: %w", err)
	}

	// Repoint every connection that pointed at the old cert (typically just
	// this one) to the new cert ID, so the mobile-profile generator picks
	// the new cert immediately.
	if err := g.repointIPSecCertReferences(ctx, oldCertID, created.ID); err != nil {
		// Not fatal — log loudly. The next mobile-profile fetch will still
		// pick the latest-non-revoked cert (= the new one) via the fallback
		// query, just less explicitly.
		logger.Warning("Failed to repoint references from old cert %d to new cert %d: %v",
			oldCertID, created.ID, err)
	}

	// Push new cert to the agent's swanctl x509/private dirs. Fire-and-forget
	// — the agent's periodic sync will pick the cert up if this push fails.
	if deployErr := g.deployIPSecCertToAgent(ca.AgentID, created.ID, newCommonName, certPEM, keyPEM); deployErr != nil {
		logger.Warning("Failed to deploy new IPSec cert %d to agent %s after rename: %v",
			created.ID, ca.AgentID, deployErr)
	}

	logger.Info("Reissued IPSec client cert for connection %d: old cert %d (CN=%q) revoked, new cert %d (CN=%q) active",
		connID, oldCertID, existing.CommonName, created.ID, newCommonName)

	return created.ID, nil
}
