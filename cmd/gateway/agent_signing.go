package main

// Agent-update Ed25519 signing (plan 0.4).
//
// The gateway publishes an agent binary that the whole fleet auto-updates to.
// SHA-256 alone protects against corruption but not against a malicious update
// (the checksum travels the same channel as the binary). Ed25519 signatures
// add origin authentication.
//
// Transition design (zero breakage):
//
//   * The private key (Ed25519 seed, hex) lives in /etc/privycs/secrets.env as
//     PRIVYCS_AGENT_SIGNING_KEY -- same pattern as PRIVYCS_MASTER_KEY. If the
//     env var is absent at first use, a fresh keypair is generated and
//     persisted.
//
//   * The matching public key (hex) is mirrored to
//     /etc/privycs/agent_signing_pub.key so that `make agent` can embed it
//     into the agent binary at build time (ldflags). Existing agents built
//     without the embed simply log "no embedded pubkey" and install
//     unchanged.
//
//   * The gateway signs the agent binary lazily on first use, caches the
//     signature keyed by the binary's SHA-256, and ships it in the
//     agent_binary_update WebSocket message and the version-check response.
//
//   * Agents verify in verify-and-log-only mode: a valid signature is logged,
//     a missing or invalid signature is logged but NEVER blocks the install.
//     Enforcement is a later, deliberate flip.

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/hoep/privycs/pkg/logger"
)

const (
	agentSigningKeyEnv  = "PRIVYCS_AGENT_SIGNING_KEY"
	agentSigningPubFile = "/etc/privycs/agent_signing_pub.key"
	agentSecretsFile    = "/etc/privycs/secrets.env"
)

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
func (s *agentSigner) load() {
	s.loadOnce.Do(func() {
		if seed := strings.TrimSpace(os.Getenv(agentSigningKeyEnv)); seed != "" {
			if priv, ok := parseAgentSigningSeed(seed); ok {
				s.assign(priv)
				logger.Info("[AgentSign] Loaded signing key from environment")
				ensureAgentSigningPubFile(priv)
				s.loaded = true
				return
			}
			logger.Warning("[AgentSign] %s is set but unparseable -- generating a fresh key", agentSigningKeyEnv)
		}
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			logger.Error("[AgentSign] Failed to generate signing key: %v -- signatures disabled this boot", err)
			return
		}
		seedHex := hex.EncodeToString(priv.Seed())
		if err := persistAgentSigningSeed(seedHex); err != nil {
			logger.Warning("[AgentSign] Generated key but persisting failed: %v -- signatures disabled this boot", err)
			return
		}
		_ = os.Setenv(agentSigningKeyEnv, seedHex)
		s.assign(priv)
		logger.Info("[AgentSign] Generated and persisted new signing key; pubkey=%s", hex.EncodeToString(pub))
		ensureAgentSigningPubFile(priv)
		s.loaded = true
	})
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
