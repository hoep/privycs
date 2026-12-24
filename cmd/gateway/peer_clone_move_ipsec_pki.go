package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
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

// deriveTwinLocalID returns a per-twin IKE identity for the clone interface.
//
// The identity is re-homed onto the CLONE endpoint's OWN domain (its
// public_fqdn) so it (a) stays distinct from the source's IKE identity and
// (b) shares a domain with the client profile's RemoteAddress (= the clone's
// public_fqdn) and the freshly-issued server cert's SAN. Keeping the SOURCE
// domain — a "zerotrust" clone left referencing the source on a "notrust"
// endpoint — yields a cross-domain remote.id that iOS/macOS NEVPNManager
// rejects at IKE_AUTH (remoteIdentifier domain != server-address domain),
// even when the cert coincidentally still lists the stale SAN.
//
// Preferred derivation (clonePublicFQDN known and a DNS name):
//
//	sourceLocalID="ipsShield1.siteA.example.com", cloneIfaceName="ipsShield2",
//	clonePublicFQDN="siteB.example.com"  -> "ipsShield2.siteB.example.com"
//
// Fallback (no public_fqdn, or an IP endpoint where "<iface>.<ip>" would be
// malformed): substitute the source interface-name prefix only, keeping the
// source domain (the legacy behaviour):
//
//	sourceLocalID="ipsShield1.siteA.example.com", sourceIfaceName="ipsShield1",
//	cloneIfaceName="ipsShield2"  -> "ipsShield2.siteA.example.com"
//
// Why a distinct identity matters at all: Windows IKEv2 indexes IKE_SA state
// by the server's IKE identity. A verbatim-cloned twin reusing the source's
// local_id causes silent SA-state collision on Windows clients that have both
// profiles installed -- the OS routes the second tunnel's late IKE/DPD
// packets back to the first tunnel's cached endpoint, the new tunnel goes
// dead inside 90 seconds. Distinct local_ids cleanly separate the two SAs.
func deriveTwinLocalID(sourceLocalID, sourceIfaceName, cloneIfaceName, clonePublicFQDN string) string {
	sourceLocalID = strings.TrimSpace(sourceLocalID)
	sourceIfaceName = strings.TrimSpace(sourceIfaceName)
	cloneIfaceName = strings.TrimSpace(cloneIfaceName)
	clonePublicFQDN = strings.TrimSpace(clonePublicFQDN)
	if sourceLocalID == "" || cloneIfaceName == "" {
		return sourceLocalID
	}
	// Preferred: re-home onto the clone endpoint's own DNS domain so the IKE
	// identity matches the clone's public_fqdn (and the cert SAN the twin
	// server presents), not the source domain. Skipped for IP endpoints —
	// an "ipsShield2.<ip>" identity would be malformed.
	if clonePublicFQDN != "" && net.ParseIP(clonePublicFQDN) == nil {
		if clonePublicFQDN == cloneIfaceName || strings.HasPrefix(clonePublicFQDN, cloneIfaceName+".") {
			// public_fqdn already carries the iface prefix — use as-is.
			return clonePublicFQDN
		}
		return cloneIfaceName + "." + clonePublicFQDN
	}
	// Fallback: no usable public_fqdn. Substitute the source interface-name
	// prefix only, keeping the source domain (legacy behaviour).
	if sourceIfaceName == "" || sourceIfaceName == cloneIfaceName {
		return sourceLocalID
	}
	prefix := sourceIfaceName + "."
	if strings.HasPrefix(sourceLocalID, prefix) {
		return cloneIfaceName + "." + sourceLocalID[len(prefix):]
	}
	// No prefix match: prepend clone name so the resulting identity is
	// at least distinct from the source's (e.g. "vpn.example.com" ->
	// "ipsShield2.vpn.example.com"). Cosmetically odd but never collides.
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
	// ca_cert column exists but is NULL -- the repository's COALESCE
	// guards the scan against NULL.
	repo := repository.NewIPSecSQL(db)
	src, lerr := repo.LoadCertificateAuthorityForClone(ctx, srcCAID)
	if lerr != nil {
		return 0, "", "", "", fmt.Errorf("load source CA %d: %w", srcCAID, lerr)
	}
	srcName, srcAgentID, srcKeyStored := src.Name, src.AgentID, src.EncryptedKey
	caCertPEM = src.CertificatePEM

	// Resolve source interface name once so we can substitute it in the
	// CA label below ("ipsShield1-CA" -> "ipsShield2-CA").
	srcIfaceName, _ := repo.GetFirstInterfaceNameForCA(ctx, srcCAID, srcAgentID)
	twinCAName := deriveTwinCAName(srcName, nullStr(srcIfaceName), cloneIfaceName)

	// Idempotent: an identical CA cert already present for the target agent.
	// On hit, also fix up the label if it is still the un-derived source name.
	existing, existingName, ferr := repo.FindCAByAgentAndCert(ctx, targetAgentID, caCertPEM)
	if ferr == nil && existing != 0 {
		if twinCAName != "" && existingName != twinCAName {
			// Only rename if the derived label is free under this agent;
			// otherwise leave the existing label so we don't conflict.
			var clash int
			if repository.NewIPSecSQL(db).FindCAByAgentAndNameExceptIDRow(ctx, targetAgentID, twinCAName, existing).Scan(&clash) != nil || clash == 0 {
				if uerr := repo.RenameCertificateAuthority(ctx, existing, twinCAName); uerr == nil {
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
	if repository.NewIPSecSQL(db).FindCAIDByAgentAndNameRow(ctx, targetAgentID, name).Scan(&clash) == nil && clash != 0 {
		name = fmt.Sprintf("%s (twin %d)", name, srcCAID)
	}

	// $5 = the resolved CA cert PEM, written to BOTH ca_cert and
	// ca_certificate so any reader (legacy or current column) works.
	// issued_at / expires_at / validity_days are copied verbatim — a
	// clone CA missing those would later crash getIPSecCAByID, whose
	// IssuedAt/ExpiresAt scan targets are non-nullable time.Time.
	if err = repository.NewIPSecSQL(db).InsertCloneCertificateAuthorityRow(ctx,
		targetAgentID, name, tgtKey, srcCAID, caCertPEM,
	).Scan(&caID); err != nil {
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
	if err = repository.NewIPSecSQL(db).GetSourceIPSecCertForCloneRow(ctx, srcCertID).Scan(
		&certPEM, &srcStoredKey, &certType, &commonName, &fp, &srcAgentID,
	); err != nil {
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

	ipsecRepo := repository.NewIPSecSQL(db)
	var existing int
	if fp != "" {
		_ = ipsecRepo.FindIPSecCertByFingerprintRow(ctx, newCAID, fp).Scan(&existing)
	}
	if existing == 0 {
		_ = ipsecRepo.FindIPSecCertByPEMRow(ctx, newCAID, certPEM).Scan(&existing)
	}
	if existing != 0 {
		if err = ipsecRepo.ReactivateCertificateLike(ctx, existing, srcCertID); err != nil {
			return 0, "", "", "", "", fmt.Errorf("reactivate cert %d: %w", existing, err)
		}
		return existing, certPEM, keyPEM, certType, commonName, nil
	}

	if err = ipsecRepo.InsertCloneIPSecCertRow(ctx, newCAID, tgtStoredKey, srcCertID).Scan(&certID); err != nil {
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
	if err := repository.NewIPSecSQL(db).GetInterfacePKIRefsRow(ctx, srcInterfaceID).Scan(
		&srcCAID, &srcLocalCertID, &srcIfaceName, &srcLocalID,
	); err != nil {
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
	_ = repository.NewIPSecSQL(db).GetInterfaceNameAndLocalIDRow(ctx, targetInterfaceID).Scan(
		&cloneIfaceName, &cloneLocalIDStored,
	)
	// Resolve the target agent's public_fqdn up-front: it is both the
	// hostname the client profile's RemoteAddress carries AND the domain
	// the twin's IKE identity must re-home onto, so remote.id and
	// remote.addr share a domain and the freshly-issued cert SAN covers both.
	var publicFQDN sql.NullString
	_ = repository.NewIPSecSQL(db).GetAgentPublicFQDNRow(ctx, targetAgentID).Scan(&publicFQDN)

	twinLocalID := deriveTwinLocalID(
		nullStr(srcLocalID), nullStr(srcIfaceName), nullStr(cloneIfaceName), nullStr(publicFQDN))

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
		// publicFQDN resolved above (shared with the local_id re-home so the
		// cert SAN and the IKE identity stay on the same domain).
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
	repo := repository.NewIPSecSQL(db)
	if err := repo.AssignInterfacePKIRefs(ctx, targetInterfaceID, newCAID, newServerCertID, sqlNullIfEmpty(twinLocalID)); err != nil {
		return fmt.Errorf("repoint interface PKI refs + local_id: %w", err)
	}

	// Re-point + deploy each cloned connection's remote/client cert.
	refs, err := repo.ListConnectionRemoteCertRefs(ctx, targetInterfaceID)
	if err != nil {
		return nil // connections without certs are fine
	}
	for _, c := range refs {
		id, certPEM, keyPEM, _, cn, cerr := g.cloneIPSecCertUnderCA(ctx, db, c.RemoteCertID, newCAID)
		if cerr != nil {
			logger.Warning("[TwinPKI] connection %d remote cert clone failed: %v", c.ConnID, cerr)
			continue
		}
		_ = g.deployIPSecCertToAgent(targetAgentID, id, cn, certPEM, keyPEM)
		_ = repo.SetConnectionRemoteCertID(ctx, c.ConnID, id)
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
