package main

// Agent-update Ed25519 signing (plan 0.4).
//
// The gateway publishes an agent binary that the whole fleet auto-updates to.
// SHA-256 alone protects against corruption but not against a malicious update
// (the checksum travels the same channel as the binary). Ed25519 signatures
// add origin authentication.
//
// Design notes:
//
//   * The private key (Ed25519 seed, hex) lives in /etc/privycs/secrets.env as
//     PRIVYCS_AGENT_SIGNING_KEY -- same pattern as PRIVYCS_MASTER_KEY.
//
//   * The matching public key (hex) is mirrored to
//     /etc/privycs/agent_signing_pub.key so that `make agent` can embed it
//     into the agent binary at build time (ldflags). Every deployed agent
//     pins the pubkey it was built with; that's what makes update signing
//     trustworthy AND what makes a key change a fleet-wide breaking event.
//
//   * The gateway signs the agent binary lazily on first use, caches the
//     signature keyed by the binary's SHA-256, and ships it in the
//     agent_binary_update WebSocket message and the version-check response.
//
//   * Agents enforce: valid signature -> install proceeds, anything else
//     -> the install is rejected and the agent stays on its current version.
//
//   * FAIL-FAST: if the gateway starts without a parseable signing seed,
//     load() refuses to silently regenerate (which would orphan every
//     deployed agent's pinned pubkey -- exactly the bug behind v0.9.0.3's
//     broken fleet update). It logs a recovery banner and exits the process.
//     Re-keying is an explicit operator action via `make agent-signing-bootstrap`.

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/hoep/privycs/pkg/logger"
)

const (
	agentSigningKeyEnv = "PRIVYCS_AGENT_SIGNING_KEY"
	agentSecretsFile   = "/etc/privycs/secrets.env" // #nosec G101 -- file path constant, not a credential value
)

// agentSigningPubFile is the on-disk path that mirrors the public key derived
// from the seed in secrets.env. It is a var (not a const) so the test in
// agent_signing_test.go can redirect it to a tempfile -- otherwise running
// `go test ./cmd/gateway/...` on a host with passwordless sudo OVERWRITES the
// real production pubkey file with a random test key, killing every deployed
// agent's signature verification on the next auto-update (same failure shape
// as the v0.9.0.3 incident the FAIL-FAST banner exists to prevent).
//
// Production paths never assign to this var; only TestAgentSigner_*  setups do,
// and they restore the original value via t.Cleanup.
var agentSigningPubFile = "/etc/privycs/agent_signing_pub.key"

// agentSigner owns the gateway-side Ed25519 signing key and the per-binary
// signature cache.
type agentSigner struct {
	mu       sync.RWMutex
	priv     ed25519.PrivateKey
	pubHex   string
	sigCache map[string]string // sha256-of-binary (hex) -> base64(signature)
	loadOnce sync.Once
	loaded   bool
}

var agentSigningSvc = &agentSigner{sigCache: make(map[string]string)}

// load initialises the signing key. It is idempotent and safe to call lazily;
// the first invocation does the work, subsequent calls are a no-op.
//
// FAIL-FAST: if PRIVYCS_AGENT_SIGNING_KEY is missing or unparseable, load
// LOGS A LOUD BANNER AND EXITS the process. The historical behaviour was
// to silently generate a fresh key, persist it, and continue -- which
// orphaned every deployed agent's pinned pubkey (the v0.9.0.3 fleet-update
// outage). Re-keying is now an explicit operator action via
// `make agent-signing-bootstrap`.
func (s *agentSigner) load() {
	s.loadOnce.Do(func() {
		seed := strings.TrimSpace(os.Getenv(agentSigningKeyEnv))
		if seed == "" {
			fatalSigningBanner(
				"PRIVYCS_AGENT_SIGNING_KEY is MISSING from " + agentSecretsFile + " (or env).",
			)
		}
		priv, ok := parseAgentSigningSeed(seed)
		if !ok {
			fatalSigningBanner(
				"PRIVYCS_AGENT_SIGNING_KEY in " + agentSecretsFile + " is UNPARSEABLE " +
					"(must be 64 hex chars = 32-byte Ed25519 seed).",
			)
		}
		s.assign(priv)
		logger.Info("[AgentSign] Loaded signing key from environment (pubkey=%s)", s.pubHex)
		ensureAgentSigningPubFile(priv)
		s.loaded = true
	})
}

// fatalSigningBanner prints a multi-line recovery banner and exits the
// process. The banner is the only thing an operator sees when the gateway
// refuses to start -- it has to spell out the recovery path completely.
func fatalSigningBanner(reason string) {
	banner := []string{
		"",
		"================================================================================",
		" FATAL: cannot start gateway -- agent-update signing key is misconfigured",
		"================================================================================",
		" Reason: " + reason,
		"",
		" Why this is a HARD STOP (and not a silent regenerate as before):",
		"   The gateway's signing pubkey is BAKED INTO every deployed agent at",
		"   build time. Generating a fresh key here would orphan the entire fleet",
		"   -- every agent would reject the next auto-update with signature-verify",
		"   failure (see v0.9.0.3 incident report).",
		"",
		" Recovery:",
		"   1) RESTORE from backup if you lost the seed accidentally:",
		"        sudo cp /etc/privycs/secrets.env.bak.<date> /etc/privycs/secrets.env",
		"      then restart the gateway.",
		"",
		"   2) ROTATE deliberately (fleet-breaking -- all agents need re-deployment):",
		"        make agent-signing-bootstrap",
		"      The target backs up secrets.env, generates a fresh seed, mirrors the",
		"      pubkey, and prints the agent-rollout checklist.",
		"================================================================================",
		"",
	}
	for _, line := range banner {
		logger.Error("%s", line)
	}
	os.Exit(1)
}

func (s *agentSigner) assign(priv ed25519.PrivateKey) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.priv = priv
	s.pubHex = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
}

// SignBinaryAt returns the base64-encoded Ed25519 signature over the file at
// path, or "" if signing is unavailable. The signature is cached by the
// caller-supplied SHA-256 (hex) so the binary is only ever signed once.
func (s *agentSigner) SignBinaryAt(checksumHex, path string) string {
	s.load()
	s.mu.RLock()
	priv := s.priv
	if cached, ok := s.sigCache[checksumHex]; ok && priv != nil {
		s.mu.RUnlock()
		return cached
	}
	s.mu.RUnlock()
	if priv == nil {
		return ""
	}
	// #nosec G304 -- gateway-internal binary path supplied by the caller
	f, err := os.Open(path)
	if err != nil {
		logger.Warning("[AgentSign] open %s: %v", path, err)
		return ""
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		logger.Warning("[AgentSign] read %s: %v", path, err)
		return ""
	}
	sig := ed25519.Sign(priv, data)
	enc := base64.StdEncoding.EncodeToString(sig)
	s.mu.Lock()
	s.sigCache[checksumHex] = enc
	s.mu.Unlock()
	return enc
}

// PubKeyHex returns the gateway's agent-signing public key in hex form (or ""
// if the signer is not yet loaded). Exposed for diagnostic endpoints.
func (s *agentSigner) PubKeyHex() string {
	s.load()
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pubHex
}

func parseAgentSigningSeed(s string) (ed25519.PrivateKey, bool) {
	seed, err := hex.DecodeString(strings.TrimSpace(s))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, false
	}
	return ed25519.NewKeyFromSeed(seed), true
}

// persistAgentSigningSeed writes PRIVYCS_AGENT_SIGNING_KEY=<seedHex> to
// /etc/privycs/secrets.env, preserving any existing entries. The file is
// owned by root, so the write goes through writeFileWithSudo.
func persistAgentSigningSeed(seedHex string) error {
	// #nosec G304 -- agentSecretsFile is a static gateway secrets path
	content, _ := os.ReadFile(agentSecretsFile)
	lines := strings.Split(string(content), "\n")
	found := false
	for i, l := range lines {
		if strings.HasPrefix(l, agentSigningKeyEnv+"=") {
			lines[i] = agentSigningKeyEnv + "=" + seedHex
			found = true
			break
		}
	}
	if !found {
		// Keep a trailing newline; append the new line cleanly.
		if len(lines) > 0 && lines[len(lines)-1] != "" {
			lines = append(lines, "")
		}
		lines = append(lines, agentSigningKeyEnv+"="+seedHex)
	}
	out := strings.Join(lines, "\n")
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return writeFileWithSudo(agentSecretsFile, out, 0600)
}

// ensureAgentSigningPubFile mirrors the public key to /etc/privycs/agent_signing_pub.key
// so `make agent` can embed it via ldflags. The pubkey is non-secret -- 0644 is intentional.
func ensureAgentSigningPubFile(priv ed25519.PrivateKey) {
	pubHex := hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	// #nosec G304 -- static pubkey path on the gateway host
	existing, _ := os.ReadFile(agentSigningPubFile)
	if strings.TrimSpace(string(existing)) == pubHex {
		return
	}
	if err := writeFileWithSudo(agentSigningPubFile, pubHex+"\n", 0644); err != nil {
		logger.Warning("[AgentSign] Failed to mirror pubkey to %s: %v -- builds will not embed it until this is resolved", agentSigningPubFile, err)
		return
	}
	logger.Info("[AgentSign] Pubkey mirrored to %s for build-time embedding", agentSigningPubFile)
}
