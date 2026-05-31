package main

import (
	"context"
	"database/sql"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IPSec PKI key-at-rest encryption
// ============================================================================
//
// The IPSec CA private key (ipsec_certificate_authorities.ca_key_encrypted)
// and the server/client cert private keys (ipsec_certificates.
// private_key_encrypted) were historically stored as PLAINTEXT PEM despite
// the column name. They are now enveloped with the per-agent AES-256-GCM key
// (the same scheme as WireGuard keys / PSK), and always decrypted
// gateway-side immediately before use (cert signing, deploy, mobile export).
//
// The agent protocol is intentionally UNCHANGED: agents still receive
// plaintext PEM over the TLS WebSocket. This keeps the change gateway-only
// (no agent rollout).
//
// decryptIPSecKey is tolerant of not-yet-migrated rows: a value that still
// looks like PEM is passed through unchanged, so the code can go live before
// the in-place data migration has run.

func ipsecLooksLikePEM(s string) bool {
	return strings.HasPrefix(strings.TrimSpace(s), "-----BEGIN")
}

// encryptIPSecKey envelopes a plaintext PEM key for the given agent. Empty
// input (PSK-only interfaces have no key) stays empty.
func (g *Gateway) encryptIPSecKey(agentID, plaintextPEM string) (string, error) {
	if plaintextPEM == "" || agentID == "" {
		return plaintextPEM, nil
	}
	return g.agentKeyManager.EncryptWithAgentKey(agentID, plaintextPEM)
}

// decryptIPSecKey returns the plaintext PEM. A value that still looks like
// PEM (un-migrated row) is returned as-is so deploy is safe before the data
// migration runs.
func (g *Gateway) decryptIPSecKey(agentID, stored string) (string, error) {
	if stored == "" {
		return "", nil
	}
	if ipsecLooksLikePEM(stored) {
		return stored, nil
	}
	if agentID == "" {
		return stored, nil
	}
	return g.agentKeyManager.DecryptWithAnyAgentKey(agentID, stored)
}

// reEncryptIPSecKey moves an enveloped (or still-plaintext) key from the
// source agent's key to the target agent's key — for cross-agent twin/clone.
func (g *Gateway) reEncryptIPSecKey(srcAgentID, targetAgentID, stored string) (string, error) {
	if stored == "" {
		return "", nil
	}
	pt, err := g.decryptIPSecKey(srcAgentID, stored)
	if err != nil {
		return "", err
	}
	return g.encryptIPSecKey(targetAgentID, pt)
}

// ipsecAgentIDForCA resolves the owning agent of a CA. ipsec_certificates
// has no agent_id; it must be resolved through ca_id.
func (g *Gateway) ipsecAgentIDForCA(ctx context.Context, db *sql.DB, caID int) string {
	var agentID string
	if db != nil {
		_ = db.QueryRowContext(ctx,
			`SELECT agent_id FROM ipsec_certificate_authorities WHERE id = $1`, caID).Scan(&agentID)
	}
	return agentID
}

// migrateIPSecKeysToEncrypted envelopes any still-plaintext IPSec CA / cert
// private keys in place. Idempotent: rows that are no longer PEM are skipped.
// Runs once at startup (offline-safe: the per-agent key is sourced from the
// DB key table, the agent need not be connected). Safe to re-run.
func (g *Gateway) migrateIPSecKeysToEncrypted(ctx context.Context, db *sql.DB) {
	if db == nil || g.agentKeyManager == nil {
		return
	}

	type row struct {
		id    int
		agent string
		key   string
	}

	caCount := 0
	if rows, err := db.QueryContext(ctx,
		`SELECT id, agent_id, COALESCE(ca_key_encrypted, '') FROM ipsec_certificate_authorities`); err == nil {
		var list []row
		for rows.Next() {
			var x row
			if rows.Scan(&x.id, &x.agent, &x.key) == nil {
				list = append(list, x)
			}
		}
		_ = rows.Close()
		for _, x := range list {
			if x.key == "" || !ipsecLooksLikePEM(x.key) {
				continue
			}
			enc, e := g.encryptIPSecKey(x.agent, x.key)
			if e != nil || enc == "" || enc == x.key {
				logger.Warning("[IPSecKeyMigrate] CA %d (agent %s) encrypt skipped: %v", x.id, x.agent, e)
				continue
			}
			if _, e := db.ExecContext(ctx,
				`UPDATE ipsec_certificate_authorities SET ca_key_encrypted = $1 WHERE id = $2`, enc, x.id); e == nil {
				caCount++
			}
		}
	}

	certCount := 0
	if rows, err := db.QueryContext(ctx, `
		SELECT c.id, ca.agent_id, COALESCE(c.private_key_encrypted, '')
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id`); err == nil {
		var list []row
		for rows.Next() {
			var x row
			if rows.Scan(&x.id, &x.agent, &x.key) == nil {
				list = append(list, x)
			}
		}
		_ = rows.Close()
		for _, x := range list {
			if x.key == "" || !ipsecLooksLikePEM(x.key) {
				continue
			}
			enc, e := g.encryptIPSecKey(x.agent, x.key)
			if e != nil || enc == "" || enc == x.key {
				logger.Warning("[IPSecKeyMigrate] cert %d (agent %s) encrypt skipped: %v", x.id, x.agent, e)
				continue
			}
			if e := repository.NewIPSecSQL(db).SetCertificateEncryptedPrivateKey(ctx, x.id, enc); e == nil {
				certCount++
			}
		}
	}

	if caCount+certCount > 0 {
		logger.Info("[IPSecKeyMigrate] enveloped %d CA key(s) and %d cert key(s) at rest", caCount, certCount)
	} else {
		logger.Info("[IPSecKeyMigrate] no plaintext IPSec keys found (already enveloped)")
	}
}
