package entities

import (
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// validKey is a syntactically-valid 44-character base64 WireGuard key.
const validKey = "QH/U6gXmL3wL+T0/y4P5wTtZc8KqMAlOd9p1H9z7AAA="

func TestValidateWireGuardKey(t *testing.T) {
	t.Parallel()
	if err := ValidateWireGuardKey(validKey); err != nil {
		t.Errorf("valid key rejected: %v", err)
	}
	if err := ValidateWireGuardKey("short"); err == nil {
		t.Error("short key should fail")
	}
	if err := ValidateWireGuardKey("not_base64_!!!_44_characters_long_xxxxxxxxxx"); err == nil {
		t.Error("non-base64 key should fail")
	}
}

func TestValidateIPAddress(t *testing.T) {
	t.Parallel()
	if err := validateIPAddress("10.0.0.1"); err != nil {
		t.Error("plain IPv4 should pass")
	}
	if err := validateIPAddress("10.0.0.1/32"); err != nil {
		t.Error("CIDR should pass")
	}
	if err := validateIPAddress("::1"); err != nil {
		t.Error("IPv6 should pass")
	}
	if err := validateIPAddress(""); err == nil {
		t.Error("empty should fail")
	}
	if err := validateIPAddress("999.999.999.999"); err == nil {
		t.Error("invalid octets should fail")
	}
}

func TestNewOverlayProvider(t *testing.T) {
	t.Parallel()
	p, err := NewOverlayProvider("mullvad", "wg-mullvad", validKey, "10.70.23.254/32", validKey, "1.2.3.4:51820")
	if err != nil {
		t.Fatal(err)
	}
	if p.MTU != 1420 || p.PeerPersistentKeepalive != 25 {
		t.Errorf("defaults wrong: %+v", p)
	}
	if p.HealthStatus != value_objects.Unknown {
		t.Error("default health should be Unknown")
	}

	bad := []struct {
		name, prov, iface, ck, ca, pk, ep, expect string
	}{
		{"empty provider", "", "wg0", validKey, "10.0.0.1", validKey, "1:1", "provider_name"},
		{"empty iface", "p", "", validKey, "10.0.0.1", validKey, "1:1", "interface_name required"},
		{"bad iface", "p", "***", validKey, "10.0.0.1", validKey, "1:1", "invalid interface_name"},
		{"bad client key", "p", "wg0", "short", "10.0.0.1", validKey, "1:1", "client_private_key"},
		{"bad client addr", "p", "wg0", validKey, "xxx", validKey, "1:1", "client_address"},
		{"bad peer key", "p", "wg0", validKey, "10.0.0.1", "short", "1:1", "peer_public_key"},
		{"empty endpoint", "p", "wg0", validKey, "10.0.0.1", validKey, "", "peer_endpoint"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewOverlayProvider(tc.prov, tc.iface, tc.ck, tc.ca, tc.pk, tc.ep)
			if err == nil || !strings.Contains(err.Error(), tc.expect) {
				t.Errorf("err = %v, want %q", err, tc.expect)
			}
		})
	}
}

func TestOverlayProvider_Validate(t *testing.T) {
	t.Parallel()
	mk := func(modify func(*OverlayProvider)) *OverlayProvider {
		p := &OverlayProvider{
			ProviderName:            "p",
			InterfaceName:           "wg0",
			ClientPrivateKey:        validKey,
			ClientAddress:           "10.0.0.1",
			PeerPublicKey:           validKey,
			PeerEndpoint:            "1.2.3.4:51820",
			MTU:                     1420,
			PeerPersistentKeepalive: 25,
			HealthStatus:            value_objects.Unknown,
		}
		if modify != nil {
			modify(p)
		}
		return p
	}
	cases := map[string]struct {
		p   *OverlayProvider
		msg string
	}{
		"happy":         {mk(nil), ""},
		"empty prov":    {mk(func(p *OverlayProvider) { p.ProviderName = "" }), "provider_name"},
		"empty iface":   {mk(func(p *OverlayProvider) { p.InterfaceName = "" }), "interface_name required"},
		"bad iface":     {mk(func(p *OverlayProvider) { p.InterfaceName = "***" }), "invalid interface_name"},
		"bad client":    {mk(func(p *OverlayProvider) { p.ClientPrivateKey = "x" }), "client_private_key"},
		"bad addr":      {mk(func(p *OverlayProvider) { p.ClientAddress = "x" }), "client_address"},
		"bad peerkey":   {mk(func(p *OverlayProvider) { p.PeerPublicKey = "x" }), "peer_public_key"},
		"empty ep":      {mk(func(p *OverlayProvider) { p.PeerEndpoint = "" }), "peer_endpoint"},
		"bad mtu low":   {mk(func(p *OverlayProvider) { p.MTU = 100 }), "invalid mtu"},
		"bad mtu high":  {mk(func(p *OverlayProvider) { p.MTU = 99999 }), "invalid mtu"},
		"bad keepalive": {mk(func(p *OverlayProvider) { p.PeerPersistentKeepalive = -1 }), "keepalive"},
		"bad health":    {mk(func(p *OverlayProvider) { p.HealthStatus = "xxx" }), "invalid health status"},
		"bad country": {
			mk(func(p *OverlayProvider) { cc := "de"; p.CountryCode = &cc }),
			"invalid country_code",
		},
		"bad psk": {
			mk(func(p *OverlayProvider) { psk := "x"; p.PeerPresharedKey = &psk }),
			"peer_preshared_key",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.p.Validate()
			if tc.msg == "" {
				if err != nil {
					t.Errorf("unexpected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err = %v, want %q", err, tc.msg)
			}
		})
	}
}

func TestOverlayProvider_Setters(t *testing.T) {
	t.Parallel()
	p := &OverlayProvider{}
	if err := p.SetCountryAndCity("AT", "Vienna"); err != nil {
		t.Fatal(err)
	}
	if *p.CountryCode != "AT" || *p.City != "Vienna" {
		t.Errorf("country/city not set: %+v", p)
	}
	if err := p.SetCountryAndCity("xx", ""); err == nil {
		t.Error("bad country should reject")
	}
	// Empty country code is allowed (no-op for that field).
	if err := p.SetCountryAndCity("", ""); err != nil {
		t.Errorf("empty country should not error: %v", err)
	}

	p.SetClientDNS([]string{"1.1.1.1", "8.8.8.8"})
	if len(p.ClientDNS) != 2 {
		t.Error("DNS not stored")
	}

	if err := p.SetPeerPresharedKey(validKey); err != nil {
		t.Fatal(err)
	}
	if p.PeerPresharedKey == nil || *p.PeerPresharedKey != validKey {
		t.Error("PSK not stored")
	}
	if err := p.SetPeerPresharedKey("bad"); err == nil {
		t.Error("bad PSK should reject")
	}

	if err := p.SetPeerAllowedIPs([]string{"10.0.0.0/24"}); err != nil {
		t.Fatal(err)
	}
	if err := p.SetPeerAllowedIPs([]string{"bad"}); err == nil {
		t.Error("bad CIDR should reject")
	}
}

func TestOverlayProvider_HealthPredicatesAndUpdate(t *testing.T) {
	t.Parallel()
	p := &OverlayProvider{HealthStatus: value_objects.Healthy}
	if !p.IsHealthy() {
		t.Error("Healthy should be healthy")
	}
	p.HealthStatus = value_objects.Degraded
	if p.IsHealthy() {
		t.Error("Degraded should NOT be IsHealthy")
	}

	p2 := &OverlayProvider{}
	if !p2.ShouldCheckHealth(5) {
		t.Error("never-checked should need check")
	}
	now := time.Now()
	p2.LastHealthCheck = &now
	if p2.ShouldCheckHealth(5) {
		t.Error("just-checked should not need check")
	}
	old := time.Now().Add(-10 * time.Minute)
	p2.LastHealthCheck = &old
	if !p2.ShouldCheckHealth(5) {
		t.Error("10min old should need check")
	}

	p3 := &OverlayProvider{}
	p3.UpdateHealthMetrics(42, value_objects.Healthy)
	if p3.LatencyMs == nil || *p3.LatencyMs != 42 {
		t.Error("latency not set")
	}
	if p3.HealthStatus != value_objects.Healthy {
		t.Error("status not set")
	}
	if p3.LastHealthCheck == nil {
		t.Error("LastHealthCheck not bumped")
	}
}
