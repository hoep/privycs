package main

import (
	"encoding/hex"
	"testing"
)

// withSigningSvc swaps the package-global signer for one with a pre-assigned
// key (loadOnce already done, so nothing is loaded from env or written to
// /etc/privycs) and restores the original on cleanup.
func withSigningSvc(t *testing.T) (*agentSigner, string) {
	t.Helper()
	s, priv := newAgentSigner(t)
	prev := agentSigningSvc
	agentSigningSvc = s
	t.Cleanup(func() { agentSigningSvc = prev })
	return s, hex.EncodeToString(priv.Seed())
}

func TestAnnouncedAgentSigningPubKeyHex_ValidSeed(t *testing.T) {
	s, seedHex := withSigningSvc(t)
	t.Setenv(agentSigningKeyEnv, seedHex)
	if got, want := announcedAgentSigningPubKeyHex(), s.PubKeyHex(); got != want || got == "" {
		t.Fatalf("announced = %q, want %q", got, want)
	}
}

// Without a usable seed nothing is announced, and the signer is never asked
// (asking would load it, and load() exits the process on a missing seed).
func TestAnnouncedAgentSigningPubKeyHex_NoOrBadSeedAnnouncesNothing(t *testing.T) {
	withSigningSvc(t)
	for _, seed := range []string{"", "not-hex", "abcd"} {
		t.Setenv(agentSigningKeyEnv, seed)
		if got := announcedAgentSigningPubKeyHex(); got != "" {
			t.Errorf("seed %q: announced %q, want empty", seed, got)
		}
	}
}

func TestAuthResponseMessage_KeyOnlyOnSuccess(t *testing.T) {
	const key = "aa"
	ok := authResponseMessage("agent-1", true, "Authenticated successfully", key)
	if ok.Type != MessageTypeAuth || ok.Data["authenticated"] != true || ok.Data["agent_id"] != "agent-1" {
		t.Fatalf("unexpected success response: %+v", ok.Data)
	}
	if ok.Data["agent_signing_pub_key_hex"] != key {
		t.Errorf("success response must announce the key, got %v", ok.Data["agent_signing_pub_key_hex"])
	}

	fail := authResponseMessage("agent-1", false, "Invalid token", key)
	if _, present := fail.Data["agent_signing_pub_key_hex"]; present {
		t.Error("a failed authentication must not announce the signing key")
	}

	noKey := authResponseMessage("agent-1", true, "Authenticated successfully", "")
	if _, present := noKey.Data["agent_signing_pub_key_hex"]; present {
		t.Error("without a key the field must be absent, not empty")
	}
}

func TestEffectivePinnedAgentKey(t *testing.T) {
	cases := []struct {
		name      string
		reported  string
		tofu      bool
		announced string
		want      string
	}{
		{"embedded or pinned key reported", "k-reported", true, "k-gw", "k-reported"},
		{"reported key wins over announcement for old agents too", "k-reported", false, "k-gw", "k-reported"},
		{"TOFU agent on first connect takes the announced key", "", true, "k-gw", "k-gw"},
		{"TOFU agent, gateway announces nothing", "", true, "", ""},
		{"legacy agent without TOFU stays unpinned", "", false, "k-gw", ""},
		{"whitespace counts as empty", "  ", true, "k-gw", "k-gw"},
	}
	for _, c := range cases {
		if got := effectivePinnedAgentKey(c.reported, c.tofu, c.announced); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// An agent that pinned on first use must pass the auto-update eligibility
// check instead of being classified as an unsigned legacy build.
func TestClassifyEligibility_TOFUAgentIsEligible(t *testing.T) {
	const gw = "k-gw"
	agent := &AgentConnection{ID: "agent-tofu", Version: "0.9.5.1", BuildNumber: "1"}
	agent.PinnedAgentSigningPubKeyHex = effectivePinnedAgentKey("", true, gw)
	if reason := classifyEligibility(agent, "0.9.5.2", "2", gw); reason != "" {
		t.Fatalf("TOFU agent should be eligible, got %q", reason)
	}
	legacy := &AgentConnection{ID: "agent-legacy", Version: "0.9.5.1", BuildNumber: "1"}
	legacy.PinnedAgentSigningPubKeyHex = effectivePinnedAgentKey("", false, gw)
	if reason := classifyEligibility(legacy, "0.9.5.2", "2", gw); reason == "" {
		t.Fatal("legacy agent without a key must stay excluded")
	}
}
