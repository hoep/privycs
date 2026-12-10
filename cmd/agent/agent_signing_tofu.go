package main

// Trust-on-first-use (TOFU) pinning of the gateway's agent-update signing key.
//
// An agent built by its gateway's own `make agent` embeds that gateway's
// Ed25519 public key (agentSigningPubKeyHex, set via ldflags). An agent from the
// public GitHub release cannot: every installation generates its own signing
// key at install time. Such an agent takes the key its gateway announces in the
// auth response the first time it authenticates, stores it next to its config
// file, and from then on enforces update signatures exactly like an
// embedded-key build.
//
// A later, DIFFERENT announced key is never accepted. It means either a
// deliberately re-keyed gateway (`make agent-signing-bootstrap`, which already
// requires re-deploying every agent) or a party impersonating the gateway. The
// operator recovers by deleting the pinned file and restarting the agent.
//
// The first connection is the trust anchor: it travels the same authenticated
// WebSocket channel that later delivers the update binary itself.

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// pinnedSigningKeyFileName is created next to the agent's privycs.json.
const pinnedSigningKeyFileName = "gateway_signing_pub.key"

// pinnedSigningKeyPathOverride redirects the pinned-key file. Only tests set
// it (TestMain points it into a temp dir) so a test run never reads or writes
// the host's real pinned key.
var pinnedSigningKeyPathOverride string

var (
	pinnedKeyMu sync.Mutex
	// pinnedKeyInMemory keeps a key pinned during this process even if writing
	// the file failed, so enforcement does not silently fall back to "no key"
	// for the rest of the process lifetime.
	pinnedKeyInMemory string
)

// Outcomes of pinGatewaySigningKey (returned for tests and logging).
const (
	pinOutcomeNoneAnnounced = "none-announced"
	pinOutcomeInvalid       = "invalid"
	pinOutcomeEmbedded      = "embedded"
	pinOutcomeUnchanged     = "unchanged"
	pinOutcomeMismatch      = "mismatch"
	pinOutcomePinned        = "pinned"
	pinOutcomePinnedMemOnly = "pinned-memory-only"
)

// pinnedSigningKeyPath returns the pinned-key file path, or "" when no safe
// path exists (a test binary without an override: fail closed, never touch
// the host).
func pinnedSigningKeyPath() string {
	if pinnedSigningKeyPathOverride != "" {
		return pinnedSigningKeyPathOverride
	}
	if testing.Testing() {
		return ""
	}
	return filepath.Join(filepath.Dir(getConfigPath()), pinnedSigningKeyFileName)
}

// readPinnedSigningKey returns the pinned key (hex, lower-case) or "".
func readPinnedSigningKey() string {
	if pinnedKeyInMemory != "" {
		return pinnedKeyInMemory
	}
	path := pinnedSigningKeyPath()
	if path == "" {
		return ""
	}
	// #nosec G304 -- fixed file name next to the agent's own config file
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(string(data)))
}

// effectiveSigningPubKeyHex returns the key update signatures are verified
// against and where it comes from ("embedded", "pinned" or "" for none).
// An embedded key always wins, so existing fleets behave exactly as before.
func effectiveSigningPubKeyHex() (key, source string) {
	if agentSigningPubKeyHex != "" {
		return agentSigningPubKeyHex, "embedded"
	}
	pinnedKeyMu.Lock()
	defer pinnedKeyMu.Unlock()
	if k := readPinnedSigningKey(); k != "" {
		return k, "pinned"
	}
	return "", ""
}

// effectiveSigningPubKeyHexOnly returns just the key of effectiveSigningPubKeyHex.
func effectiveSigningPubKeyHexOnly() string {
	k, _ := effectiveSigningPubKeyHex()
	return k
}

// isValidSigningPubKeyHex reports whether s is a hex-encoded Ed25519 public key.
func isValidSigningPubKeyHex(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == ed25519.PublicKeySize
}

// pinGatewaySigningKey applies trust-on-first-use to the key the gateway
// announced in its auth response.
func pinGatewaySigningKey(announced string) string {
	announced = strings.ToLower(strings.TrimSpace(announced))
	if announced == "" {
		// Gateway older than TOFU, or one without a loaded signing key.
		return pinOutcomeNoneAnnounced
	}
	if !isValidSigningPubKeyHex(announced) {
		logger.Warning("[AgentSign] gateway announced a malformed signing key (%d chars) -- ignoring it", len(announced))
		return pinOutcomeInvalid
	}
	if agentSigningPubKeyHex != "" {
		if !strings.EqualFold(agentSigningPubKeyHex, announced) {
			logger.Warning("[AgentSign] gateway signing key differs from the key embedded in this agent build -- updates from this gateway will be rejected; re-install this agent from the gateway or the public release")
		}
		return pinOutcomeEmbedded
	}

	pinnedKeyMu.Lock()
	defer pinnedKeyMu.Unlock()

	path := pinnedSigningKeyPath()
	if existing := readPinnedSigningKey(); existing != "" {
		if existing == announced {
			return pinOutcomeUnchanged
		}
		logger.Error("[AgentSign] gateway announces a DIFFERENT update-signing key than the one pinned in %s -- keeping the pinned key, so updates signed with the new key will be rejected. If the gateway was re-keyed deliberately, delete that file and restart the agent.", path)
		return pinOutcomeMismatch
	}

	pinnedKeyInMemory = announced
	if err := writePinnedSigningKey(path, announced); err != nil {
		logger.Error("[AgentSign] pinned the gateway's update-signing key for this run only -- could not store it: %v", err)
		return pinOutcomePinnedMemOnly
	}
	logger.Info("[AgentSign] pinned the gateway's update-signing key on first use (%s); updates must carry a valid signature from now on", path)
	return pinOutcomePinned
}

// writePinnedSigningKey stores the key atomically (temp file + rename).
func writePinnedSigningKey(path, key string) error {
	if path == "" {
		return fmt.Errorf("no pinned-key path available")
	}
	tmp := path + ".tmp"
	// #nosec G306 -- a public key; world-readable like /etc/privycs/agent_signing_pub.key
	if err := os.WriteFile(tmp, []byte(key+"\n"), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("rename %s: %w", tmp, err)
	}
	return nil
}
