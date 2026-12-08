package providercatalog

import (
	"strings"
	"testing"
)

func TestMullvadParseIdentity(t *testing.T) {
	m := NewMullvadCatalog()
	var _ IdentityChecker = m
	if m.IdentityCheckURL() != MullvadIdentityURL {
		t.Error("url")
	}
	id, err := m.ParseIdentity([]byte(`{"ip":"193.32.248.67","country":"Germany","city":"Berlin",
		"mullvad_exit_ip":true,"mullvad_exit_ip_hostname":"de-ber-wg-002",
		"blacklisted":{"blacklisted":true,"results":[{"name":"Spamhaus","blacklisted":true},{"name":"Other","blacklisted":false}]}}`))
	if err != nil || !id.ProviderExit || id.ServerHostname != "de-ber-wg-002" || id.Country != "Germany" ||
		!id.Blacklisted || len(id.Lists) != 1 || id.Lists[0] != "Spamhaus" {
		t.Fatalf("id %+v err %v", id, err)
	}
	if _, err := m.ParseIdentity([]byte(`{`)); err == nil {
		t.Error("broken JSON must fail")
	}
	if _, err := m.ParseIdentity([]byte(`{"mullvad_exit_ip":true}`)); err == nil {
		t.Error("answer without address must fail")
	}
}

func TestCheckIdentity(t *testing.T) {
	ok := Identity{ProviderExit: true, ServerHostname: "de-ber-wg-002", IP: "1.2.3.4", Country: "Germany"}
	if s, n := CheckIdentity("DE-BER-WG-002", ok); s != StatusOK || n != "" {
		t.Errorf("match: %s %q", s, n)
	}
	if s, _ := CheckIdentity("", ok); s != StatusOK {
		t.Error("unknown expected server: only provider + blocklist are checked")
	}
	if s, n := CheckIdentity("de-ber-wg-001", ok); s != StatusIdentityMismatch || !strings.Contains(n, "via de-ber-wg-002 instead of de-ber-wg-001") {
		t.Errorf("other server: %s %q", s, n)
	}
	if s, n := CheckIdentity("de-ber-wg-002", Identity{IP: "5.6.7.8"}); s != StatusIdentityMismatch || !strings.Contains(n, "egress 5.6.7.8, -") {
		t.Errorf("not provider: %s %q", s, n)
	}
	listed := ok
	listed.Blacklisted, listed.Lists = true, []string{"A", "B"}
	if s, n := CheckIdentity("de-ber-wg-002", listed); s != StatusExitIPListed || n != "egress address 1.2.3.4 is on a blocklist (A, B)" {
		t.Errorf("listed: %s %q", s, n)
	}
	listed.Lists = nil
	if _, n := CheckIdentity("de-ber-wg-002", listed); n != "egress address 1.2.3.4 is on a blocklist" {
		t.Errorf("listed without names: %q", n)
	}
}
