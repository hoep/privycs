package dns

// Tests for pure-string helpers in dns_manager_utils.go that don't shell out:
// parseResolvConf, parseResolvectlStatus, parseDNSResponse,
// DNSValidator.ValidateDNSConfig, DefaultDNSCommandExecutor errors.

import (
	"context"
	"net"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// ===== parseResolvConf =====

func TestParseResolvConf(t *testing.T) {
	t.Parallel()
	m := &DNSManager{}
	input := `# generated
nameserver 1.1.1.1
nameserver 8.8.8.8
search example.com
options edns0
`
	got := m.parseResolvConf(input)
	want := []string{"1.1.1.1", "8.8.8.8"}
	if !equalStrings(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseResolvConf_Empty(t *testing.T) {
	t.Parallel()
	m := &DNSManager{}
	if got := m.parseResolvConf(""); len(got) != 0 {
		t.Errorf("empty input should yield zero servers, got %v", got)
	}
}

func TestParseResolvConf_NameserverWithoutValueIgnored(t *testing.T) {
	t.Parallel()
	m := &DNSManager{}
	got := m.parseResolvConf("nameserver\n")
	if len(got) != 0 {
		t.Errorf("malformed nameserver line should be ignored, got %v", got)
	}
}

// ===== parseResolvectlStatus =====

func TestParseResolvectlStatus(t *testing.T) {
	t.Parallel()
	m := &DNSManager{}
	input := `Global
       Protocols: -LLMNR -mDNS -DNSOverTLS DNSSEC=no/unsupported
       DNS Servers: 10.100.10.8 10.100.11.8 1.1.1.1
       DNS Domain: ~.
Link 2 (eth0)
       DNS Servers: 192.168.1.1
`
	got := m.parseResolvectlStatus(input)
	// All DNS-Server lines are aggregated.
	if len(got) < 4 {
		t.Errorf("expected at least 4 servers, got %v", got)
	}
}

func TestParseResolvectlStatus_NoMatches(t *testing.T) {
	t.Parallel()
	m := &DNSManager{}
	if got := m.parseResolvectlStatus("nothing relevant"); len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

// ===== parseDNSResponse =====

func TestParseDNSResponse_A(t *testing.T) {
	t.Parallel()
	m := &DNSManager{}
	dig := `; <<>> DiG 9.18 <<>> example.com
;; ANSWER SECTION:
example.com.		300	IN	A	93.184.216.34
example.com.		300	IN	A	93.184.216.35

;; AUTHORITY SECTION:
`
	got := m.parseDNSResponse(dig, "A")
	want := []string{"93.184.216.34", "93.184.216.35"}
	if !equalStrings(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestParseDNSResponse_FilterByType(t *testing.T) {
	t.Parallel()
	m := &DNSManager{}
	dig := `;; ANSWER SECTION:
example.com.	300	IN	A	1.2.3.4
example.com.	300	IN	AAAA	::1

`
	got := m.parseDNSResponse(dig, "A")
	if len(got) != 1 || got[0] != "1.2.3.4" {
		t.Errorf("filter by type A failed: %v", got)
	}
	got2 := m.parseDNSResponse(dig, "AAAA")
	if len(got2) != 1 || got2[0] != "::1" {
		t.Errorf("filter by type AAAA failed: %v", got2)
	}
}

func TestParseDNSResponse_NoAnswerSection(t *testing.T) {
	t.Parallel()
	m := &DNSManager{}
	got := m.parseDNSResponse("just\nrandom\nlines", "A")
	if len(got) != 0 {
		t.Errorf("no ANSWER SECTION should yield no responses, got %v", got)
	}
}

// ===== ValidateDNSConfig =====

func TestValidateDNSConfig_HappyPath(t *testing.T) {
	t.Parallel()
	v := &DNSValidator{}
	cfg := &entities.DNSConfig{
		Provider: entities.DNSProviderCustom,
		Mode:     entities.DNSModePreferred,
		Servers:  []net.IP{net.ParseIP("1.1.1.1")},
	}
	if err := v.ValidateDNSConfig(cfg); err != nil {
		t.Errorf("expected ok, got %v", err)
	}
}

func TestValidateDNSConfig_CustomMustHaveServers(t *testing.T) {
	t.Parallel()
	v := &DNSValidator{}
	cfg := &entities.DNSConfig{
		Provider: entities.DNSProviderCustom,
		Mode:     entities.DNSModePreferred,
		Servers:  nil,
	}
	err := v.ValidateDNSConfig(cfg)
	if err == nil || !strings.Contains(err.Error(), "at least one server") {
		t.Errorf("want server-required error, got %v", err)
	}
}

func TestValidateDNSConfig_SplitMustHaveOverrides(t *testing.T) {
	t.Parallel()
	v := &DNSValidator{}
	cfg := &entities.DNSConfig{
		Provider:        entities.DNSProviderSystem,
		Mode:            entities.DNSModeSplit,
		DomainOverrides: nil,
	}
	err := v.ValidateDNSConfig(cfg)
	if err == nil || !strings.Contains(err.Error(), "domain override") {
		t.Errorf("want domain-override-required error, got %v", err)
	}
}

func TestValidateDNSConfig_InvalidServer(t *testing.T) {
	t.Parallel()
	v := &DNSValidator{}
	cfg := &entities.DNSConfig{
		Provider: entities.DNSProviderCustom,
		Mode:     entities.DNSModePreferred,
		Servers:  []net.IP{net.IPv4zero},
	}
	err := v.ValidateDNSConfig(cfg)
	if err == nil || !strings.Contains(err.Error(), "invalid DNS server") {
		t.Errorf("want invalid-server error, got %v", err)
	}
}

// ===== DefaultDNSCommandExecutor =====

func TestDefaultDNSCommandExecutor_NotImplemented(t *testing.T) {
	t.Parallel()
	e := &DefaultDNSCommandExecutor{}
	if _, err := e.Execute(context.Background(), "nope"); err == nil {
		t.Error("Execute should return not-implemented error")
	}
	if _, err := e.ExecuteWithInput(context.Background(), "in", "nope"); err == nil {
		t.Error("ExecuteWithInput should return not-implemented error")
	}
}

// ===== generateSystemConfig =====

func TestGenerateSystemConfig_SystemProviderReturnsOriginal(t *testing.T) {
	t.Parallel()
	m := &DNSManager{originalConfig: "nameserver 8.8.8.8\n"}
	got, err := m.generateSystemConfig(context.Background(), &entities.DNSConfig{
		Provider: entities.DNSProviderSystem,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "nameserver 8.8.8.8\n" {
		t.Errorf("system provider should echo originalConfig, got %q", got)
	}
}

// ===== helpers =====

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
