package entities

import (
	"strings"
	"testing"
)

func TestNewPeerTemplate(t *testing.T) {
	tests := []struct {
		name         string
		templateName string
		interfaceID  int
		tunnelType   TunnelType
		keepalive    int
		wantErr      bool
	}{
		{"valid", "T", 1, TunnelTypeFull, 25, false},
		{"empty name", "", 1, TunnelTypeFull, 25, true},
		{"name too long", strings.Repeat("a", 101), 1, TunnelTypeFull, 25, true},
		{"bad interface id", "T", 0, TunnelTypeFull, 25, true},
		{"bad tunnel type", "T", 1, TunnelType("weird"), 25, true},
		{"bad keepalive", "T", 1, TunnelTypeFull, 999, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPeerTemplate(tt.templateName, tt.interfaceID, tt.tunnelType, tt.keepalive)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewPeerTemplate() err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if got != nil {
					t.Fatalf("expected nil on error, got %+v", got)
				}
				return
			}
			if got.PeerType != "client" {
				t.Errorf("default PeerType = %q, want client", got.PeerType)
			}
			if got.ServerNetworks == nil || got.PeerNetworks == nil {
				t.Errorf("network slices must be initialized")
			}
			if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
				t.Errorf("timestamps must be set")
			}
		})
	}
}

func TestValidateTunnelType(t *testing.T) {
	cases := []struct {
		tt      TunnelType
		wantErr bool
	}{
		{TunnelTypeFull, false},
		{TunnelTypeSplit, false},
		{TunnelType(""), true},
		{TunnelType("garbage"), true},
	}
	for _, c := range cases {
		if err := ValidateTunnelType(c.tt); (err != nil) != c.wantErr {
			t.Errorf("ValidateTunnelType(%q) err = %v, wantErr %v", c.tt, err, c.wantErr)
		}
	}
}

func TestValidateKeepalive(t *testing.T) {
	cases := []struct {
		v       int
		wantErr bool
	}{
		{0, false},
		{300, false},
		{150, false},
		{-1, true},
		{301, true},
	}
	for _, c := range cases {
		if err := ValidateKeepalive(c.v); (err != nil) != c.wantErr {
			t.Errorf("ValidateKeepalive(%d) err = %v, wantErr %v", c.v, err, c.wantErr)
		}
	}
}

func TestValidateNetworks(t *testing.T) {
	if err := ValidateNetworks([]string{"10.0.0.0/8", "192.168.0.0/16"}); err != nil {
		t.Errorf("valid networks: %v", err)
	}
	if err := ValidateNetworks([]string{"10.0.0.0/8", "bad"}); err == nil {
		t.Errorf("invalid network at index should error")
	}
	if err := ValidateNetworks(nil); err != nil {
		t.Errorf("empty list should pass: %v", err)
	}
}

func TestPeerTemplate_Setters(t *testing.T) {
	pt := &PeerTemplate{}

	if err := pt.SetServerNetworks([]string{"10.0.0.0/8"}); err != nil {
		t.Fatalf("SetServerNetworks valid: %v", err)
	}
	if err := pt.SetServerNetworks([]string{"bad"}); err == nil {
		t.Errorf("SetServerNetworks invalid should error")
	}

	if err := pt.SetPeerNetworks([]string{"192.168.0.0/16"}); err != nil {
		t.Fatalf("SetPeerNetworks valid: %v", err)
	}
	if err := pt.SetPeerNetworks([]string{"bad"}); err == nil {
		t.Errorf("SetPeerNetworks invalid should error")
	}

	if err := pt.SetKeepalive(50); err != nil {
		t.Fatalf("SetKeepalive valid: %v", err)
	}
	if pt.PersistentKeepalive != 50 {
		t.Errorf("SetKeepalive value = %d", pt.PersistentKeepalive)
	}
	if err := pt.SetKeepalive(999); err == nil {
		t.Errorf("SetKeepalive invalid should error")
	}

	pt.SetDescription("  desc  ")
	if pt.Description != "desc" {
		t.Errorf("SetDescription should trim: %q", pt.Description)
	}

	if err := pt.SetExcludedNetworks([]string{"172.16.0.0/12"}); err != nil {
		t.Fatalf("SetExcludedNetworks valid: %v", err)
	}
	if err := pt.SetExcludedNetworks([]string{"bad"}); err == nil {
		t.Errorf("SetExcludedNetworks invalid should error")
	}

	if err := pt.SetBypassNetworks([]string{"10.10.0.0/16"}); err != nil {
		t.Fatalf("SetBypassNetworks valid: %v", err)
	}
	if err := pt.SetBypassNetworks([]string{"bad"}); err == nil {
		t.Errorf("SetBypassNetworks invalid should error")
	}
}

func TestPeerTemplate_SetRoutingPolicy(t *testing.T) {
	pt := &PeerTemplate{}
	if err := pt.SetRoutingPolicy("geo_nearest"); err != nil {
		t.Fatalf("valid policy: %v", err)
	}
	if pt.RoutingPolicy != "geo_nearest" {
		t.Errorf("RoutingPolicy = %q", pt.RoutingPolicy)
	}
	if err := pt.SetRoutingPolicy("nonsense"); err == nil {
		t.Errorf("invalid policy should error")
	}
}

func TestPeerTemplate_SetRoundRobinConfig(t *testing.T) {
	pt := &PeerTemplate{}
	if err := pt.SetRoundRobinConfig("europe", 300); err != nil {
		t.Fatalf("valid round robin: %v", err)
	}
	if pt.RoundRobinRegion != "europe" || pt.RoundRobinInterval != 300 {
		t.Errorf("round robin values: %q/%d", pt.RoundRobinRegion, pt.RoundRobinInterval)
	}
	if err := pt.SetRoundRobinConfig("mars", 300); err == nil {
		t.Errorf("invalid region should error")
	}
	if err := pt.SetRoundRobinConfig("europe", 10); err == nil {
		t.Errorf("invalid interval should error")
	}
}

func TestValidateRoutingPolicy(t *testing.T) {
	cases := []struct {
		policy  string
		wantErr bool
	}{
		{"", false},
		{"manual", false},
		{"geo_nearest", false},
		{"lowest_latency", false},
		{"round_robin", false},
		{"geo", true},
		{"garbage", true},
	}
	for _, c := range cases {
		if err := ValidateRoutingPolicy(c.policy); (err != nil) != c.wantErr {
			t.Errorf("ValidateRoutingPolicy(%q) err = %v, wantErr %v", c.policy, err, c.wantErr)
		}
	}
}

func TestValidateRoundRobinRegion(t *testing.T) {
	cases := []struct {
		region  string
		wantErr bool
	}{
		{"", false},
		{"europe", false},
		{"americas", false},
		{"asia", false},
		{"oceania", false},
		{"africa", false},
		{"all", false},
		{"mars", true},
	}
	for _, c := range cases {
		if err := ValidateRoundRobinRegion(c.region); (err != nil) != c.wantErr {
			t.Errorf("ValidateRoundRobinRegion(%q) err = %v, wantErr %v", c.region, err, c.wantErr)
		}
	}
}

func TestValidateRoundRobinInterval(t *testing.T) {
	cases := []struct {
		v       int
		wantErr bool
	}{
		{0, false},
		{60, false},
		{86400, false},
		{3600, false},
		{59, true},
		{86401, true},
	}
	for _, c := range cases {
		if err := ValidateRoundRobinInterval(c.v); (err != nil) != c.wantErr {
			t.Errorf("ValidateRoundRobinInterval(%d) err = %v, wantErr %v", c.v, err, c.wantErr)
		}
	}
}

func TestPeerTemplate_GetTypeDescription(t *testing.T) {
	cases := map[TunnelType]string{
		TunnelTypeFull:      "Full Tunnel (All traffic through VPN)",
		TunnelTypeSplit:     "Split Tunnel (Specific networks only)",
		TunnelType("other"): "other",
	}
	for tt, want := range cases {
		pt := &PeerTemplate{TunnelType: tt}
		if got := pt.GetTypeDescription(); got != want {
			t.Errorf("GetTypeDescription(%q) = %q, want %q", tt, got, want)
		}
	}
}

func TestPeerTemplate_GetKeepaliveDescription(t *testing.T) {
	if got := (&PeerTemplate{PersistentKeepalive: 0}).GetKeepaliveDescription(); got != "Disabled (no keepalive)" {
		t.Errorf("zero keepalive = %q", got)
	}
	if got := (&PeerTemplate{PersistentKeepalive: 25}).GetKeepaliveDescription(); got != "25 seconds" {
		t.Errorf("25 keepalive = %q", got)
	}
}

func TestPeerTemplate_IsSystemTemplate(t *testing.T) {
	if (&PeerTemplate{}).IsSystemTemplate() {
		t.Errorf("empty CreatedBy should not be system")
	}
	if !(&PeerTemplate{CreatedBy: "system"}).IsSystemTemplate() {
		t.Errorf("CreatedBy=system should be system")
	}
}

func TestPeerTemplate_IsOverlayClientTemplate(t *testing.T) {
	if (&PeerTemplate{InterfaceRole: "client"}).IsOverlayClientTemplate() {
		t.Errorf("non-overlay role should be false")
	}
	if !(&PeerTemplate{InterfaceRole: "overlay_clients"}).IsOverlayClientTemplate() {
		t.Errorf("overlay_clients role should be true")
	}
}
