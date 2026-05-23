package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IPSec digital-twin PKI cloning
// ============================================================================
//
// For a cross-agent IPSec twin to actually work with certificate (pubkey)
// auth, the target agent must own the CA (to validate peers), the server
// cert+key (the interface identity) and any per-connection remote/client
// cert. The migration/clone path previously only copied the ID *references*
// — leaving those rows (and the agent files) absent on the clone.
//
// These helpers clone the rows VERBATIM (identical cert + key, so the same
// client certificate validates against source and clone interchangeably).
// Private keys are stored as-is at rest and are deployed plaintext over the
// TLS WebSocket via the existing deployIPSecCAToAgent / deployIPSecCertToAgent
// commands — exactly the path the normal create flow uses. Both helpers are
// idempotent (an already-cloned CA/cert is reused, never duplicated), so the
// autosync engine may call them repeatedly.

// ensureIPSecCAForAgent guarantees the target agent has a verbatim copy of
// the source CA. Returns the target-side CA id plus its cert/key PEM and
// name (for deployment).
func (g *Gateway) ensureIPSecCAForAgent(ctx context.Context, db *sql.DB, srcCAID int, targetAgentID string) (caID int, caCertPEM, caKeyPEM, caName string, err error) {
	// IPSec CA rows store the certificate in ca_certificate; the legacy
	// ca_cert column exists but is NULL — COALESCE both (and guard the
	// scan against NULL) so loading the source CA never crashes.
	var srcName, srcAgentID, srcKeyStored string
	if err = db.QueryRowContext(ctx, `
		SELECT name, agent_id, COALESCE(ca_certificate, ca_cert, ''), COALESCE(ca_key_encrypted, '')
		FROM ipsec_certificate_authorities WHERE id = $1`,
		srcCAID).Scan(&srcName, &srcAgentID, &caCertPEM, &srcKeyStored); err != nil {
		return 0, "", "", "", fmt.Errorf("load source CA %d: %w", srcCAID, err)
	}

	// Idempotent: an identical CA cert already present for the target agent.
	var existing int
	if db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_certificate_authorities
		WHERE agent_id = $1 AND COALESCE(ca_certificate, ca_cert, '') = $2 LIMIT 1`,
		targetAgentID, caCertPEM).Scan(&existing) == nil && existing != 0 {
		return existing, caCertPEM, "", srcName, nil
	}

	// Re-envelope the CA private key for the TARGET agent's key (the source
	// blob is encrypted with the source agent's key and would be undecryptable
	// on the clone).
	tgtKey, kerr := g.reEncryptIPSecKey(srcAgentID, targetAgentID, srcKeyStored)
	if kerr != nil {
		return 0, "", "", "", fmt.Errorf("re-encrypt CA key for target agent: %w", kerr)
	}

	// Respect the UNIQUE(agent_id, name) constraint.
	name := srcName
	var clash int
	if db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_certificate_authorities
		WHERE agent_id = $1 AND name = $2 LIMIT 1`,
		targetAgentID, name).Scan(&clash) == nil && clash != 0 {
		name = fmt.Sprintf("%s (twin %d)", srcName, srcCAID)
	}

	// $5 = the resolved CA cert PEM, written to BOTH ca_cert and
	// ca_certificate so any reader (legacy or current column) works.
	// issued_at / expires_at / validity_days are copied verbatim — a
	// clone CA missing those would later crash getIPSecCAByID, whose
	// IssuedAt/ExpiresAt scan targets are non-nullable time.Time.
	if err = db.QueryRowContext(ctx, `
		INSERT INTO ipsec_certificate_authorities
			(agent_id, name, description, ca_cert, ca_certificate, ca_key_encrypted, ca_serial,
			 country, state, locality, organization, organizational_unit, common_name,
			 key_type, key_size, digest, days_valid, validity_days, crl, crl_updated_at, crl_next_update,
			 is_active, issued_at, expires_at, created_at, updated_at, created_by)
		SELECT $1, $2, description, $5, $5, $3, ca_serial,
			 country, state, locality, organization, organizational_unit, common_name,
			 key_type, key_size, digest, days_valid, validity_days, crl, crl_updated_at, crl_next_update,
			 is_active, issued_at, expires_at, NOW(), NOW(), created_by
		FROM ipsec_certificate_authorities WHERE id = $4
		RETURNING id`,
		targetAgentID, name, tgtKey, srcCAID, caCertPEM).Scan(&caID); err != nil {
		return 0, "", "", "", fmt.Errorf("clone IPSec CA %d for agent %s: %w", srcCAID, targetAgentID, err)
	}
	logger.Info("[TwinPKI] cloned IPSec CA %d -> %d for agent %s (%q)", srcCAID, caID, targetAgentID, name)
	// CA private key is never deployed to the agent (only the CA cert is);
	// caKeyPEM is intentionally returned empty.
	return caID, caCertPEM, "", name, nil
}

// cloneIPSecCertUnderCA copies an ipsec_certificates row verbatim, re-parented
// to newCAID. Returns the new cert id plus cert/key PEM, type and common name
// (for deployment). Idempotent: an identical cert already under newCAID is
// reused.
func (g *Gateway) cloneIPSecCertUnderCA(ctx context.Context, db *sql.DB, srcCertID, newCAID int) (certID int, certPEM, keyPEM, certType, commonName string, err error) {
	var fp, srcStoredKey, srcAgentID string
	if err = db.QueryRowContext(ctx, `
		SELECT c.certificate_pem, COALESCE(c.private_key_encrypted, ''),
		       c.certificate_type, c.common_name, COALESCE(c.fingerprint_sha256, ''),
		       ca.agent_id
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
		WHERE c.id = $1`,
		srcCertID).Scan(&certPEM, &srcStoredKey, &certType, &commonName, &fp, &srcAgentID); err != nil {
		return 0, "", "", "", "", fmt.Errorf("load source cert %d: %w", srcCertID, err)
	}

	// Plaintext key (for agent deploy) and target-enveloped key (for storage).
	tgtAgentID := g.ipsecAgentIDForCA(ctx, db, newCAID)
	plainKey, derr := g.decryptIPSecKey(srcAgentID, srcStoredKey)
	if derr != nil {
		return 0, "", "", "", "", fmt.Errorf("decrypt source cert key: %w", derr)
	}
	tgtStoredKey, eerr := g.encryptIPSecKey(tgtAgentID, plainKey)
	if eerr != nil {
		return 0, "", "", "", "", fmt.Errorf("re-encrypt cert key for target agent: %w", eerr)
	}
	keyPEM = plainKey // returned plaintext is what the agent deploy needs

	var existing int
	if fp != "" {
		_ = db.QueryRowContext(ctx, `
			SELECT id FROM ipsec_certificates
			WHERE ca_id = $1 AND fingerprint_sha256 = $2 LIMIT 1`,
			newCAID, fp).Scan(&existing)
	}
	if existing == 0 {
		_ = db.QueryRowContext(ctx, `
			SELECT id FROM ipsec_certificates
			WHERE ca_id = $1 AND certificate_pem = $2 LIMIT 1`,
			newCAID, certPEM).Scan(&existing)
	}
	if existing != 0 {
		return existing, certPEM, keyPEM, certType, commonName, nil
	}

	if err = db.QueryRowContext(ctx, `
		INSERT INTO ipsec_certificates
			(ca_id, certificate_type, common_name, organization, organizational_unit,
			 certificate_pem, private_key_encrypted, serial_number, fingerprint_sha256,
			 issued_at, expires_at, revoked, revoked_at, revocation_reason,
			 created_at, created_by)
		SELECT $1, certificate_type, common_name, organization, organizational_unit,
			 certificate_pem, $2, serial_number, fingerprint_sha256,
			 issued_at, expires_at, revoked, revoked_at, revocation_reason,
			 NOW(), created_by
		FROM ipsec_certificates WHERE id = $3
		RETURNING id`,
		newCAID, tgtStoredKey, srcCertID).Scan(&certID); err != nil {
		return 0, "", "", "", "", fmt.Errorf("clone IPSec cert %d under CA %d: %w", srcCertID, newCAID, err)
	}
	logger.Info("[TwinPKI] cloned IPSec cert %d -> %d under CA %d (%s/%s)", srcCertID, certID, newCAID, certType, commonName)
	return certID, certPEM, keyPEM, certType, commonName, nil
}

// cloneIPSecPKIForInterface clones the CA + server cert of a source IPSec
// interface onto targetAgentID, deploys them, and returns the target-side
// (caID, serverCertID). Used by interface-level twin creation so the clone
// interface has a working, identical PKI.
func (g *Gateway) cloneIPSecPKIForInterface(ctx context.Context, db *sql.DB, srcInterfaceID, targetInterfaceID int, targetAgentID string) error {
	var srcCAID, srcLocalCertID sql.NullInt64
	if err := db.QueryRowContext(ctx, `
		SELECT ca_id, local_cert_id FROM ipsec_interfaces WHERE id = $1`,
		srcInterfaceID).Scan(&srcCAID, &srcLocalCertID); err != nil {
		return fmt.Errorf("load source interface PKI refs: %w", err)
	}
	if !srcCAID.Valid || srcCAID.Int64 == 0 {
		// PSK/EAP-only interface — no PKI to clone.
		return nil
	}

	newCAID, caCert, _, caName, err := g.ensureIPSecCAForAgent(ctx, db, int(srcCAID.Int64), targetAgentID)
	if err != nil {
		return err
	}
	if derr := g.deployIPSecCAToAgent(targetAgentID, newCAID, caName, caCert); derr != nil {
		return fmt.Errorf("deploy cloned CA: %w", derr)
	}

	newServerCertID := 0
	if srcLocalCertID.Valid && srcLocalCertID.Int64 != 0 {
		id, certPEM, keyPEM, _, cn, cerr := g.cloneIPSecCertUnderCA(ctx, db, int(srcLocalCertID.Int64), newCAID)
		if cerr != nil {
			return cerr
		}
		newServerCertID = id
		if derr := g.deployIPSecCertToAgent(targetAgentID, id, cn, certPEM, keyPEM); derr != nil {
			return fmt.Errorf("deploy cloned server cert: %w", derr)
		}
	}

	if _, err := db.ExecContext(ctx, `
		UPDATE ipsec_interfaces SET ca_id = $1, local_cert_id = NULLIF($2, 0)
		WHERE id = $3`, newCAID, newServerCertID, targetInterfaceID); err != nil {
		return fmt.Errorf("repoint interface PKI refs: %w", err)
	}

	// Re-point + deploy each cloned connection's remote/client cert.
	rows, err := db.QueryContext(ctx, `
		SELECT id, remote_cert_id FROM ipsec_connections
		WHERE interface_id = $1 AND remote_cert_id IS NOT NULL AND remote_cert_id <> 0`,
		targetInterfaceID)
	if err != nil {
		return nil // connections without certs are fine
	}
	type connRef struct{ connID, oldCert int }
	var refs []connRef
	for rows.Next() {
		var c connRef
		if rows.Scan(&c.connID, &c.oldCert) == nil {
			refs = append(refs, c)
		}
	}
	_ = rows.Close()
	for _, c := range refs {
		id, certPEM, keyPEM, _, cn, cerr := g.cloneIPSecCertUnderCA(ctx, db, c.oldCert, newCAID)
		if cerr != nil {
			logger.Warning("[TwinPKI] connection %d remote cert clone failed: %v", c.connID, cerr)
			continue
		}
		_ = g.deployIPSecCertToAgent(targetAgentID, id, cn, certPEM, keyPEM)
		_, _ = db.ExecContext(ctx, `UPDATE ipsec_connections SET remote_cert_id = $1 WHERE id = $2`, id, c.connID)
	}
	return nil
}
