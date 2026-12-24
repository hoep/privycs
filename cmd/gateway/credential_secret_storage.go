package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// Storage of enrollment tokens and per-client JWT secrets.
//
// Enrollment tokens are shown once, at creation, and afterwards only compared,
// so the database keeps a SHA-256 digest ("sha256:<hex>") and the last four
// characters as a hint for the list. A database dump no longer hands out codes
// that enroll a site or a VPN client.
//
// The HMAC secrets in agent_credentials / connect_client_credentials must be
// read back to verify a JWT, so they are sealed with the master key
// (AgentKeyManager.EncryptKey, AES-256-GCM) like every other secret at rest.
// Both columns are listed in misnamedMasterSealedColumns so a master-key
// rotation re-seals them. Rows written before this change hold the plain
// 128-character hex secret; they stay readable and are sealed by
// sealLegacyCredentialSecrets at gateway start.

const enrollmentTokenHashPrefix = "sha256:"

var errFieldEncryptionUnavailable = errors.New("field encryption unavailable")

// hashEnrollmentToken returns the stored form of an enrollment token.
func hashEnrollmentToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return enrollmentTokenHashPrefix + hex.EncodeToString(sum[:])
}

// enrollmentTokenHint is the part of a token a list may show.
func enrollmentTokenHint(token string) string {
	if len(token) <= 4 {
		return ""
	}
	return token[len(token)-4:]
}

// storedTokenHint picks the hint for a listed token: the stored hint, or for a
// row that still holds a plaintext token (inserted by an old install.sh) the
// hint derived from it. A digest is never shown.
func storedTokenHint(stored, hint string) string {
	if hint != "" {
		return "..." + hint
	}
	if strings.HasPrefix(stored, enrollmentTokenHashPrefix) {
		return ""
	}
	return secretHint(stored)
}

// enrollmentTokenMatchSQL is the WHERE condition that finds a token by what the
// client sent: $N holds the digest, $N+1 the token as sent. The plaintext
// branch matches only rows that are not digests, so sending a digest copied
// from the database matches nothing.
const enrollmentTokenMatchSQL = `(token = $1 OR (token = $2 AND token NOT LIKE 'sha256:%'))` // #nosec G101 -- an SQL condition, no credential

// sealCredentialSecret seals a JWT secret for storage.
func sealCredentialSecret(km *AgentKeyManager, secret string) (string, error) {
	if km == nil {
		return "", errFieldEncryptionUnavailable
	}
	return km.EncryptKey(secret)
}

// openCredentialSecret returns the JWT secret of a stored value: a master-key
// envelope is opened, a legacy plain hex secret is used as it is. Anything
// else is refused rather than used as an HMAC key.
func openCredentialSecret(km *AgentKeyManager, stored string) (string, error) {
	if km != nil {
		if plain, err := km.decryptKey(stored); err == nil {
			return plain, nil
		}
	}
	if isHexText(stored) {
		return stored, nil
	}
	if km == nil {
		return "", errFieldEncryptionUnavailable
	}
	return "", errors.New("stored credential secret does not open with the master key")
}

// credentialSecretColumns are the JWT secret columns sealed at start.
var credentialSecretColumns = []encryptedColumnSpec{
	{"agent_credentials", "jwt_secret"},
	{"connect_client_credentials", "jwt_secret"},
}

// sealLegacyCredentialSecrets seals the plain hex JWT secrets left from before
// encryption, with the same verified, race-safe row routine as the encryption
// backfill. Before the migration that widens the columns the UPDATE fails
// (value too long); that is logged and the plain secrets keep working.
func (g *Gateway) sealLegacyCredentialSecrets(ctx context.Context) {
	if g == nil || g.agentKeyManager == nil || g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	for _, c := range credentialSecretColumns {
		// #nosec G201 G202 -- table and column names come from the fixed list above.
		rows, err := db.QueryContext(ctx, "SELECT id::text, "+c.valCol+" FROM "+c.table+" WHERE "+c.valCol+" ~ '^[0-9a-fA-F]+$'")
		if err != nil {
			logger.Warning("[CredentialSecrets] %s: query failed: %v", c.table, err)
			continue
		}
		type kv struct{ id, val string }
		var list []kv
		for rows.Next() {
			var r kv
			if err := rows.Scan(&r.id, &r.val); err == nil {
				list = append(list, r)
			}
		}
		logIncompleteRead("stored secrets in "+c.table, rows, nil)
		_ = rows.Close()

		sealed := 0
		for _, r := range list {
			outcome, err := g.backfillRow(ctx, c, r.id, r.val, false)
			if err != nil {
				logger.Warning("[CredentialSecrets] %s: sealing stopped: %v", c.table, err)
				break
			}
			if outcome == rowEncrypted {
				sealed++
			}
		}
		if sealed > 0 {
			logger.Info("[CredentialSecrets] %s: %d plain JWT secret(s) sealed with the master key", c.table, sealed)
		}
	}
}

// matchesPresented reports whether provided is this token, in constant time.
func (t *EnrollmentToken) matchesPresented(provided string) bool {
	if provided == "" || t.storedToken == "" {
		return false
	}
	want := provided
	if strings.HasPrefix(t.storedToken, enrollmentTokenHashPrefix) {
		want = hashEnrollmentToken(provided)
	}
	return subtle.ConstantTimeCompare([]byte(want), []byte(t.storedToken)) == 1
}
