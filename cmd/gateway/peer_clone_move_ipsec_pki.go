package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// deriveTwinCAName derives a UI label for the cloned CA in the gateway DB.
// Only the *name* column (the operator-facing label) is rewritten so the
// clone CA shows up as e.g. "ipsShield2-CA" on the twin agent instead of
// the confusing "ipsShield1-CA". The certificate's Subject CN (the value
// inside the PEM, used for X.509 chain validation) stays verbatim —
// rewriting that would invalidate every cloned client cert that chains
// to the CA.
func deriveTwinCAName(sourceCAName, sourceIfaceName, cloneIfaceName string) string {
	sourceCAName = strings.TrimSpace(sourceCAName)
	sourceIfaceName = strings.TrimSpace(sourceIfaceName)
	cloneIfaceName = strings.TrimSpace(cloneIfaceName)
	if sourceCAName == "" || cloneIfaceName == "" {
		return sourceCAName
	}
	if sourceIfaceName == "" || sourceIfaceName == cloneIfaceName {
		return sourceCAName
	}
	// Prefix substitution: "ipsShield1-CA" -> "ipsShield2-CA"
	if strings.HasPrefix(sourceCAName, sourceIfaceName) {
		return cloneIfaceName + sourceCAName[len(sourceIfaceName):]
	}
	// No prefix match: prepend clone-iface name so the resulting label is
	// at least distinct from the source's (e.g. "shared-CA" ->
	// "ipsShield2-shared-CA"). Cosmetically odd but never collides.
	return cloneIfaceName + "-" + sourceCAName
}

// deriveTwinLocalID returns a per-twin IKE identity derived from the
// source local_id by substituting the source interface-name prefix with
// the clone interface-name. Falls back to prepending the clone name if
// no prefix match is possible.
//
// Examples:
//
//	sourceLocalID="ipsShield1.vpn1.example.com",
//	sourceIfaceName="ipsShield1", cloneIfaceName="ipsShield2"
//	  -> "ipsShield2.vpn1.example.com"
//
//	sourceLocalID="vpn.privycs.com", sourceIfaceName="ipsShield1",
//	cloneIfaceName="ipsShield2"
//	  -> "ipsShield2.vpn.privycs.com"  (no prefix to substitute -> prepend)
//
// Why this matters: Windows IKEv2 indexes IKE_SA state by the server's
// IKE identity. A verbatim-cloned twin reusing the source's local_id
// causes silent SA-state collision on Windows clients that have both
// profiles installed -- the OS routes the second tunnel's late
// IKE/DPD packets back to the first tunnel's cached endpoint, the
// new tunnel goes dead inside 90 seconds. Distinct local_ids cleanly
// separate the two SAs.
func deriveTwinLocalID(sourceLocalID, sourceIfaceName, cloneIfaceName string) string {
	sourceLocalID = strings.TrimSpace(sourceLocalID)
	sourceIfaceName = strings.TrimSpace(sourceIfaceName)
	cloneIfaceName = strings.TrimSpace(cloneIfaceName)
	if sourceLocalID == "" || cloneIfaceName == "" {
		return sourceLocalID
	}
	if sourceIfaceName == "" || sourceIfaceName == cloneIfaceName {
		return sourceLocalID
	}
	// Prefix-with-dot substitution: "ipsShield1.<rest>" -> "ipsShield2.<rest>"
	prefix := sourceIfaceName + "."
	if strings.HasPrefix(sourceLocalID, prefix) {
		return cloneIfaceName + "." + sourceLocalID[len(prefix):]
	}
	// No prefix match: prepend clone name so the resulting identity is
	// at least distinct from the source's (e.g. "vpn.privycs.com" ->
	// "ipsShield2.vpn.privycs.com"). Cosmetically odd but never collides.
	return cloneIfaceName + "." + sourceLocalID
}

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
//
// cloneIfaceName is the twin interface's name; the CA's gateway-DB *label*
// is derived from it (e.g. "ipsShield2-CA") so the operator sees a
// twin-specific name in the UI. The X.509 Subject CN inside the PEM stays
// verbatim so client certs chain-validate the same on source and twin.
func (g *Gateway) ensureIPSecCAForAgent(ctx context.Context, db *sql.DB, srcCAID int, targetAgentID, cloneIfaceName string) (caID int, caCertPEM, caKeyPEM, caName string, err error) {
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

	// Resolve source interface name once so we can substitute it in the
	// CA label below ("ipsShield1-CA" -> "ipsShield2-CA"). The source CA
	// is bound to its agent; pick any interface on that agent whose
	// ca_id is srcCAID to recover the prefix to substitute.
	var srcIfaceName sql.NullString
	_ = db.QueryRowContext(ctx, `
		SELECT interface_name FROM ipsec_interfaces
		WHERE ca_id = $1 AND agent_id = $2 ORDER BY id LIMIT 1`,
		srcCAID, srcAgentID).Scan(&srcIfaceName)
	twinCAName := deriveTwinCAName(srcName, nullStr(srcIfaceName), cloneIfaceName)

	// Idempotent: an identical CA cert already present for the target agent.
	// On hit, also fix up the label if it is still the un-derived source name.
	var existing int
	var existingName string
	if db.QueryRowContext(ctx, `
		SELECT id, name FROM ipsec_certificate_authorities
		WHERE agent_id = $1 AND COALESCE(ca_certificate, ca_cert, '') = $2 LIMIT 1`,
		targetAgentID, caCertPEM).Scan(&existing, &existingName) == nil && existing != 0 {
		if twinCAName != "" && existingName != twinCAName {
			// Only rename if the derived label is free under this agent;
			// otherwise leave the existing label so we don't conflict.
			var clash int
			if db.QueryRowContext(ctx, `
				SELECT id FROM ipsec_certificate_authorities
				WHERE agent_id = $1 AND name = $2 AND id <> $3 LIMIT 1`,
				targetAgentID, twinCAName, existing).Scan(&clash) != nil || clash == 0 {
				if _, uerr := db.ExecContext(ctx,
					`UPDATE ipsec_certificate_authorities SET name = $1, updated_at = NOW() WHERE id = $2`,
					twinCAName, existing); uerr == nil {
					logger.Info("[TwinPKI] renamed cloned CA %d label %q -> %q (twin agent %s)",
						existing, existingName, twinCAName, targetAgentID)
					existingName = twinCAName
				}
			}
		}
		return existing, caCertPEM, "", existingName, nil
	}

	// Re-envelope the CA private key for the TARGET agent's key (the source
	// blob is encrypted with the source agent's key and would be undecryptable
	// on the clone).
	tgtKey, kerr := g.reEncryptIPSecKey(srcAgentID, targetAgentID, srcKeyStored)
	if kerr != nil {
		return 0, "", "", "", fmt.Errorf("re-encrypt CA key for target agent: %w", kerr)
	}

	// Respect the UNIQUE(agent_id, name) constraint.
	name := twinCAName
	if name == "" {
		name = srcName
	}
	var clash int
	if db.QueryRowContext(ctx, `
		SELECT id FROM ipsec_certificate_authorities
		WHERE agent_id = $1 AND name = $2 LIMIT 1`,
		targetAgentID, name).Scan(&clash) == nil && clash != 0 {
		name = fmt.Sprintf("%s (twin %d)", name, srcCAID)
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

// cloneIPSecPKIForInterface clones the CA and issues a NEW server cert
// for a digital-twin interface. The CA is cloned VERBATIM so existing
// client certificates continue to validate against the twin (the whole
// point of the twin pattern). The server cert is NOT verbatim cloned
// because that gave both source and twin an identical IKE server
// identity (same Subject CN, same Subject Alternative Name) -- Windows
// IKEv2 indexes its IKE_SA state by that identity and silently routes
// the twin's late IKE/DPD packets back to the source's cached endpoint
// when both profiles are installed on the same client. Result: the
// new tunnel dies inside ~90 seconds with no useful error.
//
// Instead the twin gets a freshly minted server cert under the cloned
// CA, signed by the same CA key (so the cert chain is still valid
// against the verbatim-cloned CA cert on the client), but with the
// twin's own CN ("<clone_iface>-server-v1") and SAN matching the
// twin's derived local_id. Combined with the local_id rewrite in
// migrateIPSec, this gives every twin a distinct IKE identity while
// preserving the verbatim-CA contract that lets client certs roam.
//
// Per-connection remote/client certs are still cloned verbatim --
// they identify clients to the server (no Windows-side state to
// collide), and the verbatim-cert-clone is what makes "one .sswan
// works against either server" actually work.
func (g *Gateway) cloneIPSecPKIForInterface(ctx context.Context, db *sql.DB, srcInterfaceID, targetInterfaceID int, targetAgentID string) error {
	var srcCAID, srcLocalCertID sql.NullInt64
	var srcIfaceName, srcLocalID sql.NullString
	if err := db.QueryRowContext(ctx, `
		SELECT ca_id, local_cert_id, interface_name, local_id
		FROM ipsec_interfaces WHERE id = $1`,
		srcInterfaceID).Scan(&srcCAID, &srcLocalCertID, &srcIfaceName, &srcLocalID); err != nil {
		return fmt.Errorf("load source interface PKI refs: %w", err)
	}
	if !srcCAID.Valid || srcCAID.Int64 == 0 {
		// PSK/EAP-only interface — no PKI to clone.
		return nil
	}

	// Read the clone's own name and the local_id the migration copied
	// verbatim from source. The local_id is rewritten here so the
	// freshly-issued server cert's SAN matches the new identity end-to-end.
	var cloneIfaceName, cloneLocalIDStored sql.NullString
	_ = db.QueryRowContext(ctx, `
		SELECT interface_name, local_id FROM ipsec_interfaces WHERE id = $1`,
		targetInterfaceID).Scan(&cloneIfaceName, &cloneLocalIDStored)
	twinLocalID := deriveTwinLocalID(
		nullStr(srcLocalID), nullStr(srcIfaceName), nullStr(cloneIfaceName))

	newCAID, caCert, _, caName, err := g.ensureIPSecCAForAgent(ctx, db, int(srcCAID.Int64), targetAgentID, nullStr(cloneIfaceName))
	if err != nil {
		return err
	}
	if derr := g.deployIPSecCAToAgent(targetAgentID, newCAID, caName, caCert); derr != nil {
		return fmt.Errorf("deploy cloned CA: %w", derr)
	}

	// Issue a fresh server cert under the cloned CA. The cert's CN
	// derives from the clone interface-name ("ipsShield2-server-v1");
	// the SAN list contains BOTH the target agent's public_fqdn AND the
	// twin's derived local_id, so:
	//   - the cert validates when Windows IKEv2 matches the
	//     "-ServerAddress <public_fqdn>" against the cert's SAN
	//     (the profile's RemoteAddress is the agent's public_fqdn by
	//     priority 1 in loadConnectionProfileData),
	//   - and the cert SAN still covers the IKE peer-id (the server's
	//     local_id), so strongSwan's identity-match check passes too.
	newServerCertID := 0
	if srcLocalCertID.Valid && srcLocalCertID.Int64 != 0 && nullStr(cloneIfaceName) != "" {
		// Resolve target agent's public_fqdn so the new cert validates
		// against the same hostname the profile's RemoteAddress carries.
		var publicFQDN sql.NullString
		_ = db.QueryRowContext(ctx,
			`SELECT public_fqdn FROM agent_configurations WHERE agent_id = $1`,
			targetAgentID).Scan(&publicFQDN)
		id, cn, cerr := g.issueServerCertForTwin(
			ctx, db, newCAID, nullStr(cloneIfaceName), twinLocalID, nullStr(publicFQDN))
		if cerr != nil {
			return fmt.Errorf("issue twin server cert: %w", cerr)
		}
		newServerCertID = id
		// Deployment to the agent happens inside issueServerCertForTwin
		// (it has the plaintext key right after generation; we do not
		// want to round-trip the key through the encrypted column).
		logger.Info("[TwinPKI] issued NEW server cert id=%d cn=%q for twin iface %d (local_id=%q, public_fqdn=%q)",
			id, cn, targetInterfaceID, twinLocalID, nullStr(publicFQDN))
	}

	// Repoint PKI refs AND the local_id atomically. local_id is the
	// IKE identity the swanctl-config-generator emits; without this
	// the freshly-issued cert's SAN would not match what the server
	// presents at IKE_AUTH.
	if _, err := db.ExecContext(ctx, `
		UPDATE ipsec_interfaces
		   SET ca_id = $1, local_cert_id = NULLIF($2, 0), local_id = $3
		 WHERE id = $4`,
		newCAID, newServerCertID, sqlNullIfEmpty(twinLocalID), targetInterfaceID); err != nil {
		return fmt.Errorf("repoint interface PKI refs + local_id: %w", err)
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

// issueServerCertForTwin generates a fresh server certificate signed by
// the (already-cloned) target CA, with the twin's own CN and SAN, then
// stores it in ipsec_certificates and deploys cert+key to the target
// agent. Returns the new cert id and CN.
//
// Why fresh-issue instead of verbatim-clone: see the doc comment on
// cloneIPSecPKIForInterface. The CA cert and CA key are byte-identical
// between source and twin (verbatim CA clone), so the freshly-signed
// twin cert validates on any client that trusts the cloned CA.
func (g *Gateway) issueServerCertForTwin(ctx context.Context, db *sql.DB, caID int, cloneIfaceName, twinLocalID, publicFQDN string) (int, string, error) {
	// Load CA so we can sign the new cert.
	ca, err := g.getIPSecCAByID(ctx, caID)
	if err != nil {
		return 0, "", fmt.Errorf("load target CA %d: %w", caID, err)
	}
	if ca.CACertificate == "" || ca.CAKeyEncrypted == "" {
		return 0, "", fmt.Errorf("target CA %d has no cert/key", caID)
	}

	caKeyPlain, kerr := g.decryptIPSecKey(ca.AgentID, ca.CAKeyEncrypted)
	if kerr != nil {
		return 0, "", fmt.Errorf("decrypt target CA key: %w", kerr)
	}

	// SAN: include both the public_fqdn (so Windows -ServerAddress <fqdn>
	// validates against this cert, profile RemoteAddress is sourced from
	// agent_configurations.public_fqdn) AND the IKE local_id (so
	// strongSwan's identity-match passes). Dedupe identical entries.
	// dns:<value> covers both Windows Subject-DN/SAN matching and the
	// strongSwan ID matching.
	var sans []string
	seen := map[string]bool{}
	addSAN := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] {
			return
		}
		seen[v] = true
		sans = append(sans, v)
	}
	addSAN(publicFQDN)
	addSAN(twinLocalID)

	cn := cloneIfaceName + "-server-v1"

	serial, serr := g.getAndIncrementCASerial(ctx, caID)
	if serr != nil {
		return 0, "", fmt.Errorf("alloc serial under target CA: %w", serr)
	}

	req := &CreateIPSecCertificateRequest{
		CAID:                  caID,
		CommonName:            cn,
		CertificateType:       "server",
		ValidityDays:          ca.ValidityDays, // mirror CA lifetime (clamped by generator if longer than CA)
		SubjectAltNames:       sans,
		CRLDistributionPoints: ca.CRLDistributionPoints,
	}
	if req.ValidityDays <= 0 {
		req.ValidityDays = 365
	}

	certPEM, keyPEM, gerr := generateIPSecCertKeyPair(ca.CACertificate, caKeyPlain, req, serial)
	if gerr != nil {
		return 0, "", fmt.Errorf("generate twin server cert: %w", gerr)
	}

	created, cerr := g.createIPSecCertificate(ctx, req, certPEM, keyPEM)
	if cerr != nil {
		return 0, "", fmt.Errorf("persist twin server cert: %w", cerr)
	}

	// Deploy cert+key to the agent (which is the CA's agent_id, i.e. the
	// target/twin agent — ensureIPSecCAForAgent ran for THIS agent).
	if derr := g.deployIPSecCertToAgent(ca.AgentID, created.ID, cn, certPEM, keyPEM); derr != nil {
		// Non-fatal: cert is persisted, agent can be re-synced later.
		logger.Warning("[TwinPKI] twin server cert deploy failed (agent %s, cert %d): %v",
			ca.AgentID, created.ID, derr)
	}

	return created.ID, cn, nil
}

// sqlNullIfEmpty returns a sql.NullString that is NULL when s is empty
// and Valid otherwise. Used to write an optional column verbatim without
// turning an empty input into a literal empty string.
func sqlNullIfEmpty(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
