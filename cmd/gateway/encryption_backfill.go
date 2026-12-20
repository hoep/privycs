package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// Encryption Backfill — Production-Readiness Plan 0.1e
// ============================================================================
//
// Plan 0.1c made every write path to the master-key "*_encrypted" columns
// encrypt at rest. Rows written before that change still hold plaintext.
// This backfill encrypts those legacy rows.
//
// It is:
//   - idempotent      — a value that already decrypts is skipped;
//   - self-verifying  — each new envelope is decrypted and compared to the
//                       original BEFORE the row is written; any mismatch
//                       aborts the run without writing anything further;
//   - race-safe       — the UPDATE applies only if the value is still the
//                       plaintext that was read (concurrent re-encryption by
//                       normal operation is detected and left alone);
//   - dry-run capable — with dryRun set, nothing is written.
//
// WireGuard and IPSec-certificate keys are excluded: they are already
// agent-key envelopes (see key_material.go).

type encryptedColumnSpec struct {
	table  string
	valCol string
}

// masterKeyEncryptedColumns are the columns Plan 0.1c routed onto master-key
// encryption. id is cast to text so the routine is agnostic to int vs uuid
// primary keys.
var masterKeyEncryptedColumns = []encryptedColumnSpec{
	{"smtp_configurations", "password_encrypted"},
	{"oauth_providers", "client_secret_encrypted"},
	{"ipsec_eap_users", "password_encrypted"},
	{"openvpn_certificate_authorities", "ca_key_encrypted"},
	{"openvpn_interfaces", "server_key_encrypted"},
	{"openvpn_clients", "private_key_encrypted"},
	{"server_settings", "geo_maxmind_license_key_encrypted"},
	{"threat_intel_settings", "abuseipdb_api_key"},
	{"threat_intel_settings", "greynoise_api_key"},
	{"threat_intel_settings", "otx_api_key"},
	{"openvpn_client_templates", "default_password"},
	{"openvpn_overlay_providers", "auth_password_encrypted"},
	{"openvpn_overlay_providers", "client_key_encrypted"},
}

type rowOutcome int

const (
	rowAlreadyEncrypted rowOutcome = iota
	rowEncrypted
	rowSkippedConcurrent
	rowSkippedForeignEnvelope
)

type columnBackfillResult struct {
	Table                  string `json:"table"`
	Column                 string `json:"column"`
	Scanned                int    `json:"scanned"`
	AlreadyEncrypted       int    `json:"already_encrypted"`
	Encrypted              int    `json:"encrypted"`
	SkippedConcurrent      int    `json:"skipped_concurrent"`
	SkippedForeignEnvelope int    `json:"skipped_foreign_envelope"`
}

// looksLikeGCMEnvelope reports whether val has the exact shape of an
// AES-256-GCM envelope as produced by AgentKeyManager.EncryptKey /
// EncryptWithAgentKey: base64 of a 12-byte nonce + ciphertext + 16-byte tag.
// PEM key material can never be valid StdEncoding base64, so genuine
// plaintext keys are never mistaken for an envelope.
//
// Hex text is valid base64 too: an AbuseIPDB key (80 hex characters) decodes
// to 60 bytes and used to pass this check, so a plaintext hex API key was
// skipped as a "foreign envelope" and never encrypted. A real envelope is
// base64 of at least 29 random bytes (40+ characters); that all of them fall
// into the 22 hex characters has a probability of about (22/64)^40, so a
// value made only of hex digits is treated as plaintext.
func looksLikeGCMEnvelope(val string) bool {
	if services.LooksLikePEM(val) || isHexText(val) {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(val)
	if err != nil {
		return false
	}
	const gcmNonceSize, gcmTagSize = 12, 16
	return len(raw) > gcmNonceSize+gcmTagSize
}

// isHexText reports whether s is non-empty and made only of hex digits.
func isHexText(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

type backfillReport struct {
	DryRun  bool                   `json:"dry_run"`
	Results []columnBackfillResult `json:"results"`
}

// backfillRow encrypts one stored value. It returns rowAlreadyEncrypted when
// the value is already a master-key envelope, rowEncrypted when it was
// (would be) encrypted, or rowSkippedConcurrent when the value changed
// underneath it. An error aborts the whole run.
func (g *Gateway) backfillRow(ctx context.Context, c encryptedColumnSpec, id, val string, dryRun bool) (rowOutcome, error) {
	km := g.agentKeyManager

	// Already a master-key envelope -> idempotent skip.
	if _, err := km.decryptKey(val); err == nil {
		return rowAlreadyEncrypted, nil
	}

	// Not master-openable, yet shaped exactly like an AES-GCM envelope: it is
	// an AGENT-KEY envelope, NOT plaintext. Three of the columns above hold one
	// legitimately — the cross-agent clone paths deliberately re-seal
	//   openvpn_certificate_authorities.ca_key_encrypted (peer_clone_move_openvpn_pki.go:60)
	//   openvpn_interfaces.server_key_encrypted          (interface_migration_openvpn.go:563)
	//   openvpn_clients.private_key_encrypted            (interface_migration_openvpn.go:617)
	// with the TARGET AGENT's key, and their readers all go through the tolerant
	// decryptKeyMaterial (key_material.go), which opens either envelope. Live
	// today: 30 such rows across the three twin agents.
	//
	// Encrypting one AGAIN would store master(agent(PEM)). decryptKeyMaterial
	// tries the MASTER key FIRST, so it would then hand the caller the inner
	// agent envelope as base64 instead of the PEM — the CA / server / client key
	// becomes unusable and the twin OpenVPN interfaces stop working.
	//
	// The self-verification below cannot catch this: it decrypts master-first
	// too, so back == val and the round-trip "succeeds" on a corrupt value.
	// Skipping is always safe — a value we cannot PROVE is plaintext is left
	// exactly as it is.
	if looksLikeGCMEnvelope(val) {
		return rowSkippedForeignEnvelope, nil
	}

	// Plaintext (including PEM): encrypt, then self-verify the round-trip.
	envelope, err := km.EncryptKey(val)
	if err != nil {
		return 0, fmt.Errorf("%s.%s id=%s: encrypt: %w", c.table, c.valCol, id, err)
	}
	if back := km.decryptKeyMaterial("", envelope); back != val {
		return 0, fmt.Errorf("%s.%s id=%s: self-verification mismatch — aborting, nothing further written", c.table, c.valCol, id)
	}
	if dryRun {
		return rowEncrypted, nil
	}

	// Race-safe write: only if the value is still the plaintext we read.
	upd := fmt.Sprintf("UPDATE %s SET %s = $1 WHERE id::text = $2 AND %s = $3", c.table, c.valCol, c.valCol)
	res, err := g.dbManager.GetDB().ExecContext(ctx, upd, envelope, id, val)
	if err != nil {
		return 0, fmt.Errorf("%s.%s id=%s: update: %w", c.table, c.valCol, id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return rowSkippedConcurrent, nil
	}
	return rowEncrypted, nil
}

// backfillDNSCredentials moves ssl_configurations.dns_credentials (plaintext
// JSONB) into dns_credentials_encrypted and clears the plaintext.
//
// It cannot use the loop below: that one encrypts a column IN PLACE and is
// race-safe by re-checking the same column. Here source and target differ, the
// source is JSONB rather than text, and the plaintext must be cleared in the
// same statement -- leaving it would keep the credential readable in a database
// dump and defeat the change entirely.
//
// Same safety properties as the rest of this file: idempotent (a row that
// already has ciphertext is skipped), self-verifying (the envelope is decrypted
// and compared before anything is written), race-safe (the UPDATE applies only
// while the plaintext is still the value that was read), and dry-run capable.
func (g *Gateway) backfillDNSCredentials(ctx context.Context, dryRun bool) (columnBackfillResult, error) {
	res := columnBackfillResult{Table: "ssl_configurations", Column: "dns_credentials_encrypted"}
	km := g.agentKeyManager
	db := g.dbManager.GetDB()

	type rowKV struct {
		id, plain string
	}
	var kvs []rowKV
	rs, err := db.QueryContext(ctx, `
		SELECT id::text, dns_credentials::text
		FROM ssl_configurations
		WHERE dns_credentials IS NOT NULL
		  AND (dns_credentials_encrypted IS NULL OR dns_credentials_encrypted = '')`)
	if err != nil {
		return res, fmt.Errorf("query ssl_configurations.dns_credentials: %w", err)
	}
	for rs.Next() {
		var kv rowKV
		if serr := rs.Scan(&kv.id, &kv.plain); serr != nil {
			_ = rs.Close()
			return res, fmt.Errorf("scan ssl_configurations.dns_credentials: %w", serr)
		}
		kvs = append(kvs, kv)
	}
	if ierr := rs.Err(); ierr != nil {
		_ = rs.Close()
		return res, fmt.Errorf("iterate ssl_configurations.dns_credentials: %w", ierr)
	}
	_ = rs.Close()

	for _, kv := range kvs {
		res.Scanned++

		envelope, eerr := km.EncryptKey(kv.plain)
		if eerr != nil {
			return res, fmt.Errorf("ssl_configurations id=%s: encrypt: %w", kv.id, eerr)
		}
		// Self-verify BEFORE writing: prove the envelope opens back to exactly
		// what was read. A credential that encrypts to something unreadable is
		// worse than one left in plaintext.
		back, derr := km.decryptKey(envelope)
		if derr != nil || back != kv.plain {
			return res, fmt.Errorf("ssl_configurations id=%s: self-verification mismatch -- aborting, nothing written", kv.id)
		}
		if dryRun {
			res.Encrypted++
			continue
		}

		upd, uerr := db.ExecContext(ctx, `
			UPDATE ssl_configurations
			SET dns_credentials_encrypted = $1,
			    dns_credentials = NULL
			WHERE id::text = $2 AND dns_credentials::text = $3`,
			envelope, kv.id, kv.plain)
		if uerr != nil {
			return res, fmt.Errorf("ssl_configurations id=%s: update: %w", kv.id, uerr)
		}
		if n, _ := upd.RowsAffected(); n == 0 {
			res.SkippedConcurrent++
			continue
		}
		res.Encrypted++
	}

	if res.Encrypted > 0 && !dryRun {
		logger.Info("[EncryptionBackfill] ssl_configurations: %d DNS credential(s) encrypted, plaintext cleared", res.Encrypted)
	}
	return res, nil
}

// runEncryptionBackfill encrypts every plaintext value in the master-key
// "*_encrypted" columns. See the file header for the safety properties.
func (g *Gateway) runEncryptionBackfill(ctx context.Context, dryRun bool) (*backfillReport, error) {
	if g.agentKeyManager == nil {
		return nil, fmt.Errorf("agent key manager unavailable")
	}
	db := g.dbManager.GetDB()
	report := &backfillReport{DryRun: dryRun}

	for _, c := range masterKeyEncryptedColumns {
		res := columnBackfillResult{Table: c.table, Column: c.valCol}

		// Read all rows up front so the iteration is stable across writes.
		type rowKV struct{ id, val string }
		var kvs []rowKV
		// #nosec G201 -- table/column identifiers are hardcoded literals, not user input
		sel := fmt.Sprintf("SELECT id::text, %s FROM %s WHERE %s IS NOT NULL AND %s <> ''",
			c.valCol, c.table, c.valCol, c.valCol)
		rs, err := db.QueryContext(ctx, sel)
		if err != nil {
			return nil, fmt.Errorf("query %s.%s: %w", c.table, c.valCol, err)
		}
		for rs.Next() {
			var kv rowKV
			if err := rs.Scan(&kv.id, &kv.val); err != nil {
				_ = rs.Close()
				return nil, fmt.Errorf("scan %s.%s: %w", c.table, c.valCol, err)
			}
			kvs = append(kvs, kv)
		}
		if err := rs.Err(); err != nil {
			_ = rs.Close()
			return nil, fmt.Errorf("iterate %s.%s: %w", c.table, c.valCol, err)
		}
		_ = rs.Close()

		for _, kv := range kvs {
			res.Scanned++
			outcome, err := g.backfillRow(ctx, c, kv.id, kv.val, dryRun)
			if err != nil {
				return nil, err
			}
			switch outcome {
			case rowAlreadyEncrypted:
				res.AlreadyEncrypted++
			case rowEncrypted:
				res.Encrypted++
			case rowSkippedConcurrent:
				res.SkippedConcurrent++
			case rowSkippedForeignEnvelope:
				res.SkippedForeignEnvelope++
			}
		}
		if res.SkippedForeignEnvelope > 0 {
			logger.Info("[EncryptionBackfill] %s.%s: left %d agent-key envelope(s) untouched (cross-agent clone material; re-encrypting them would destroy the key)",
				c.table, c.valCol, res.SkippedForeignEnvelope)
		}
		report.Results = append(report.Results, res)
	}

	// ssl_configurations.dns_credentials is a column PAIR rather than in-place
	// encryption, so it has its own routine. See backfillDNSCredentials.
	dnsRes, err := g.backfillDNSCredentials(ctx, dryRun)
	if err != nil {
		return nil, err
	}
	report.Results = append(report.Results, dnsRes)

	return report, nil
}

// HandleEncryptionBackfill encrypts legacy plaintext rows in the master-key
// "*_encrypted" columns (Production-Readiness Plan 0.1e). Admin only.
// Defaults to a dry run; pass ?dry_run=false to apply.
func (g *Gateway) HandleEncryptionBackfill(w http.ResponseWriter, r *http.Request) {
	dryRun := r.URL.Query().Get("dry_run") != "false"

	report, err := g.runEncryptionBackfill(r.Context(), dryRun)
	if err != nil {
		logger.Error("Encryption backfill failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Backfill failed: "+err.Error(), nil)
		return
	}

	mode := "dry-run"
	if !dryRun {
		mode = "applied"
	}
	logger.Info("Encryption backfill (%s) completed", mode)
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, report)
}
