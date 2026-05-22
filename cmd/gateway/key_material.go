package main

import "strings"

// ============================================================================
// KEY MATERIAL — TOLERANT ACCESSORS
// ============================================================================
//
// Several "*_encrypted" columns store PLAINTEXT, not an envelope: the
// OpenVPN server/CA/client keys, the IPSec PSK/EAP secrets and others
// were created with the name but encryption was left as a TODO.
// WireGuard keys and the IPSec CA/cert keys ARE genuine AES-256-GCM
// agent-key envelopes. The column name alone is therefore not
// trustworthy, and code that calls Decrypt*/ReEncrypt* directly on a
// value that turns out to be plaintext fails ("failed to decrypt with
// any agent key") — a bug that has recurred once per overlooked path.
//
// Every key-material read should go through these accessors instead of
// calling Decrypt*/ReEncrypt* directly. That is what keeps the bug from
// coming back as new code is added.
//
// Detection: an EncryptWithAgentKey envelope is plain base64. PEM key
// material ("-----BEGIN ...") can never be valid StdEncoding base64, so
// it is reliably identified as plaintext. Raw base64-shaped secrets
// (PSKs, passwords) cannot be told apart from envelopes by format, so
// for those the accessor tries to decrypt and, on failure, treats the
// value as already-plaintext (the established try/fallback pattern).

// looksLikePlaintextPEM reports whether s is plaintext PEM key material
// — which can never be a valid agent-key envelope.
func looksLikePlaintextPEM(s string) bool {
	return strings.HasPrefix(strings.TrimSpace(s), "-----BEGIN")
}

// decryptKeyMaterial returns usable key material from a stored
// "*_encrypted" value. Plaintext PEM and empty values pass through; an
// agent-key or master-key envelope is decrypted; a non-PEM value that
// will not decrypt is returned as-is (legacy plaintext secret). It never
// errors — the caller can always use the result directly.
func (g *Gateway) decryptKeyMaterial(agentID, stored string) string {
	return g.agentKeyManager.decryptKeyMaterial(agentID, stored)
}

// decryptKeyMaterial is the AgentKeyManager-level implementation so callers
// that hold an *AgentKeyManager but not a *Gateway (e.g. config generators)
// can use the same tolerant accessor. Nil-receiver-safe.
func (km *AgentKeyManager) decryptKeyMaterial(agentID, stored string) string {
	if stored == "" || looksLikePlaintextPEM(stored) || km == nil {
		return stored
	}
	// Master-key envelope first: needs no DB access (the common case for
	// gateway-encrypted key material). Agent-key envelopes — produced only
	// by the cross-agent clone path — are tried next, and only when a DB
	// handle is available, so a missing or down DB degrades gracefully
	// instead of panicking. Order is irrelevant to correctness: a GCM
	// ciphertext decrypts with exactly one key.
	if dec, err := km.decryptKey(stored); err == nil {
		return dec
	}
	if km.getDB != nil && km.getDB() != nil {
		if dec, err := km.DecryptWithAnyAgentKey(agentID, stored); err == nil {
			return dec
		}
	}
	return stored // not an envelope we can open — legacy plaintext secret
}

// reEncryptKeyMaterial re-seals a stored "*_encrypted" value for a target
// agent. Plaintext PEM (not agent-specific) and empty values pass through
// verbatim; a genuine envelope is decrypted with the source agent and
// re-encrypted for the target. On any failure the original value is
// returned unchanged — a plaintext secret is agent-independent, so a
// verbatim copy is correct. Never errors.
func (g *Gateway) reEncryptKeyMaterial(srcAgentID, tgtAgentID, stored string) string {
	if stored == "" || looksLikePlaintextPEM(stored) || g.agentKeyManager == nil {
		return stored
	}
	if re, err := g.agentKeyManager.ReEncryptForAgent(srcAgentID, tgtAgentID, stored); err == nil {
		return re
	}
	return stored // not a re-encryptable envelope — legacy plaintext secret
}
