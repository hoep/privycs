package main

// Tests for agent_signing.go -- the gateway's Ed25519 signing surface for
// agent-update binaries (plan 0.4).
//
// We exercise:
//
//   - parseAgentSigningSeed: valid hex / wrong length / unparseable input /
//     whitespace trimming.
//   - agentSigner.load: env-fed seed (happy path); the
//     fresh-key-generation branch isn't exercised here because it persists to
//     /etc/privycs/secrets.env, which would need root and would mutate the
//     host. The test environment exercises the env-driven path instead.
//   - agentSigner.SignBinaryAt: full round-trip (sign -> verify with the same
//     key), cache hit on re-sign, missing-file branch, unsigned branch when no
//     key is loaded, concurrent-call safety.
//   - agentSigner.PubKeyHex: returns the matching hex of the loaded key.
//
// All tests instantiate a fresh agentSigner; the package-global
// agentSigningSvc is never touched.

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

// newAgentSigner returns a freshly-initialised signer with a known private
// key pre-assigned via assign(), bypassing load()'s file/env side-effects.
func newAgentSigner(t *testing.T) (*agentSigner, ed25519.PrivateKey) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate keypair: %v", err)
	}
	s := &agentSigner{sigCache: make(map[string]string)}
	s.assign(priv)
	// Mark loadOnce done so SignBinaryAt's lazy-load short-circuits without
	// reaching the env-or-generate branch we don't want to trigger.
	s.loadOnce.Do(func() { s.loaded = true })
	return s, priv
}

func TestParseAgentSigningSeed_Valid(t *testing.T) {
	t.Parallel()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	hexSeed := hex.EncodeToString(priv.Seed())

	got, ok := parseAgentSigningSeed(hexSeed)
	if !ok {
		t.Fatal("expected parse success on valid seed hex")
	}
	if !got.Equal(priv) {
		t.Error("parsed key does not equal source key")
	}
}

func TestParseAgentSigningSeed_WhitespaceTrimming(t *testing.T) {
	t.Parallel()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	hexSeed := "  " + hex.EncodeToString(priv.Seed()) + "\n"

	if _, ok := parseAgentSigningSeed(hexSeed); !ok {
		t.Error("seed with surrounding whitespace should still parse")
	}
}

func TestParseAgentSigningSeed_InvalidHex(t *testing.T) {
	t.Parallel()
	if _, ok := parseAgentSigningSeed("not-hex-at-all-zzz"); ok {
		t.Error("non-hex input should fail to parse")
	}
}

func TestParseAgentSigningSeed_WrongLength(t *testing.T) {
	t.Parallel()
	// Valid hex but only 2 bytes, not 32 (ed25519.SeedSize).
	if _, ok := parseAgentSigningSeed("abcd"); ok {
		t.Error("hex of wrong length should fail to parse")
	}
}

func TestParseAgentSigningSeed_EmptyInput(t *testing.T) {
	t.Parallel()
	if _, ok := parseAgentSigningSeed(""); ok {
		t.Error("empty input should fail to parse")
	}
}

func TestAgentSigner_AssignAndPubKeyHex(t *testing.T) {
	t.Parallel()
	s, priv := newAgentSigner(t)

	got := s.PubKeyHex()
	want := hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	if got != want {
		t.Errorf("PubKeyHex mismatch:\n got=%s\nwant=%s", got, want)
	}
}

func TestAgentSigner_SignBinaryAt_RoundTrip(t *testing.T) {
	t.Parallel()
	s, priv := newAgentSigner(t)

	data := []byte("an agent binary blob, pretend it's a real ELF")
	path := filepath.Join(t.TempDir(), "agent")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	sig := s.SignBinaryAt("fake-checksum-1", path)
	if sig == "" {
		t.Fatal("expected non-empty signature")
	}

	rawSig, err := base64.StdEncoding.DecodeString(sig)
	if err != nil {
		t.Fatalf("decode signature: %v", err)
	}
	if !ed25519.Verify(priv.Public().(ed25519.PublicKey), data, rawSig) {
		t.Error("signature did not verify against the signer's pubkey")
	}
}

func TestAgentSigner_SignBinaryAt_CacheHit(t *testing.T) {
	t.Parallel()
	s, _ := newAgentSigner(t)

	data := []byte("binary data")
	path := filepath.Join(t.TempDir(), "agent")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	first := s.SignBinaryAt("checksum-abc", path)
	// Delete the file so any non-cached path would fail.
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove: %v", err)
	}

	second := s.SignBinaryAt("checksum-abc", path)
	if first != second {
		t.Errorf("expected cache hit (identical sigs), got %q vs %q", first, second)
	}
	if second == "" {
		t.Error("cached signature should still be returned even though file is gone")
	}
}

func TestAgentSigner_SignBinaryAt_MissingFile(t *testing.T) {
	t.Parallel()
	s, _ := newAgentSigner(t)

	sig := s.SignBinaryAt("never-seen", "/nonexistent/path/zzz-not-here")
	if sig != "" {
		t.Errorf("expected empty sig for missing file, got %q", sig)
	}
}

func TestAgentSigner_SignBinaryAt_NoKeyLoaded(t *testing.T) {
	t.Parallel()
	// Construct a signer that's "loaded" but has no priv key -- this is the
	// state agentSigner.load reaches when ed25519.GenerateKey or persist fails.
	s := &agentSigner{sigCache: make(map[string]string)}
	s.loadOnce.Do(func() { /* mark done with no priv assigned */ })

	path := filepath.Join(t.TempDir(), "agent")
	if err := os.WriteFile(path, []byte("data"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	sig := s.SignBinaryAt("any", path)
	if sig != "" {
		t.Errorf("expected empty sig when no key is loaded, got %q", sig)
	}
}

func TestAgentSigner_SignBinaryAt_ConcurrentSafety(t *testing.T) {
	t.Parallel()
	s, _ := newAgentSigner(t)

	data := []byte("contention test data")
	path := filepath.Join(t.TempDir(), "agent")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	// 32 goroutines all signing the same checksum -- with the cache, all
	// must observe identical signatures, and nothing may race-detect.
	var wg sync.WaitGroup
	results := make([]string, 32)
	for i := range results {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx] = s.SignBinaryAt("concurrent-checksum", path)
		}(i)
	}
	wg.Wait()

	first := results[0]
	if first == "" {
		t.Fatal("expected non-empty signature")
	}
	for i, r := range results {
		if r != first {
			t.Errorf("goroutine %d got different signature: %q != %q", i, r, first)
		}
	}
}

func TestAgentSigner_Load_FromEnvVariable(t *testing.T) {
	// NOT t.Parallel -- mutates the process env AND the agentSigningPubFile var.
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	seedHex := hex.EncodeToString(priv.Seed())

	t.Setenv(agentSigningKeyEnv, seedHex)

	// Redirect the pubkey mirror to a tempfile. Without this, load() ->
	// ensureAgentSigningPubFile writes the test pubkey via writeFileWithSudo to
	// the REAL /etc/privycs/agent_signing_pub.key on dev hosts with passwordless
	// sudo, breaking the next gateway start (preflight detects derived !=
	// pubfile mismatch and refuses to start). The savedPath / t.Cleanup pair
	// restores the production value when the test finishes.
	savedPath := agentSigningPubFile
	agentSigningPubFile = t.TempDir() + "/agent_signing_pub.key"
	t.Cleanup(func() { agentSigningPubFile = savedPath })

	s := &agentSigner{sigCache: make(map[string]string)}
	s.load()

	want := hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	if got := s.PubKeyHex(); got != want {
		t.Errorf("load(env) did not pick up the seed:\n got=%s\nwant=%s", got, want)
	}
}

// TestAgentSigner_Load_EnvVariableUnparseable verifies the production
// contract that load() is a HARD STOP on an unparseable
// PRIVYCS_AGENT_SIGNING_KEY -- it MUST call os.Exit(1) via
// fatalSigningBanner rather than silently regenerate a key (see
// agent_signing.go banner: regenerating would orphan every deployed
// agent because their builds embed the gateway's signing pubkey).
//
// We can't call load() directly from a test process because os.Exit
// would take the test binary down with it. The subprocess pattern
// re-execs this same test under a sentinel env var; the parent
// asserts the subprocess exited with code 1.
//
// Replaces a previous version of this test that called load()
// in-process and aborted the whole cmd/gateway test binary
// mid-run; that variant was in the coverage-run skip list
// (see memory project_pretest_panics_gateway).
func TestAgentSigner_Load_EnvVariableUnparseable(t *testing.T) {
	const sentinelEnv = "PRIVYCS_TEST_AGENTSIGNER_LOAD_UNPARSEABLE"
	if os.Getenv(sentinelEnv) == "1" {
		// SUBPROCESS path: run the real load() -- it must os.Exit(1).
		os.Setenv(agentSigningKeyEnv, "definitely-not-valid-hex-of-32-bytes") //nolint:tenv // intentionally exec'd outside t.Setenv lifetime
		s := &agentSigner{sigCache: make(map[string]string)}
		s.load()
		// If we reach here, load() did NOT hard-stop. That's a
		// regression -- exit 0 so the parent sees the violation.
		os.Exit(0)
	}

	// DRIVER path: re-exec ourselves with -test.run scoped to this
	// single test and the sentinel env set.
	cmd := exec.Command(os.Args[0], "-test.run=^TestAgentSigner_Load_EnvVariableUnparseable$") //nolint:gosec // os.Args[0] is the test binary
	cmd.Env = append(os.Environ(), sentinelEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected subprocess to exit non-zero (load() must os.Exit on unparseable seed). "+
			"got success with output:\n%s", out)
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected *exec.ExitError, got %T: %v\noutput:\n%s", err, err, out)
	}
	if got := exitErr.ExitCode(); got != 1 {
		t.Errorf("subprocess exit code: got %d, want 1\noutput:\n%s", got, out)
	}
}
