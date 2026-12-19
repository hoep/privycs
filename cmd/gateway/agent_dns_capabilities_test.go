package main

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

type fakeDNSCapsRepo struct {
	repository.WebsocketAuthRepository
	upserts  int
	versions []string
}

func (f *fakeDNSCapsRepo) UpsertAgentDNSCapabilities(_ context.Context, _ string, _, _ bool) error {
	f.upserts++
	return nil
}

func (f *fakeDNSCapsRepo) SetAgentCoreDNSVersion(_ context.Context, _, v string) error {
	f.versions = append(f.versions, v)
	return nil
}

// Heartbeats write only when the reported values change; the version is only
// written when the agent sent it; a message without the flags writes nothing.
func TestPersistAgentDNSCapabilitiesWritesOnChange(t *testing.T) {
	const id = "agent-caps-test"
	agentDNSCapsSeen.Delete(id)
	t.Cleanup(func() { agentDNSCapsSeen.Delete(id) })
	repo := &fakeDNSCapsRepo{}
	hb := map[string]interface{}{"dns_routing_capable": true, "coredns_installed": true, "coredns_version": "1.11.1"}

	for i := 0; i < 3; i++ {
		if err := persistAgentDNSCapabilities(repo, id, hb); err != nil {
			t.Fatal(err)
		}
	}
	if repo.upserts != 1 || len(repo.versions) != 1 {
		t.Fatalf("unchanged heartbeats: upserts=%d versions=%v", repo.upserts, repo.versions)
	}

	hb["coredns_version"] = "1.14.7"
	_ = persistAgentDNSCapabilities(repo, id, hb)
	if repo.upserts != 2 || repo.versions[len(repo.versions)-1] != "1.14.7" {
		t.Fatalf("upgrade not written: upserts=%d versions=%v", repo.upserts, repo.versions)
	}

	old := map[string]interface{}{"dns_routing_capable": true, "coredns_installed": false}
	_ = persistAgentDNSCapabilities(repo, id, old)
	if repo.upserts != 3 || len(repo.versions) != 2 {
		t.Fatalf("agent without version field: upserts=%d versions=%v", repo.upserts, repo.versions)
	}

	_ = persistAgentDNSCapabilities(repo, id, map[string]interface{}{"status": "alive"})
	if repo.upserts != 3 {
		t.Fatalf("heartbeat without flags wrote: %d", repo.upserts)
	}
}
