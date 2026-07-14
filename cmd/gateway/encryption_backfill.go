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
func looksLikeGCMEnvelope(val string) bool {
	if services.LooksLikePEM(val) {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(val)
	if err != nil {
		return false
	}
	const gcmNonceSize, gcmTagSize = 12, 16
	return len(raw) > gcmNonceSize+gcmTagSize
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
