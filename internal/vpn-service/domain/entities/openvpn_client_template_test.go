package entities

import (
	"strings"
	"testing"
)

func TestNewOpenVPNClientTemplate(t *testing.T) {
	tests := []struct {
		name         string
		templateName string
		interfaceID  int
		tunnelType   TunnelType
		clientType   OpenVPNClientType
		wantErr      bool
	}{
		{
			name:         "valid full tunnel standard client",
			templateName: "Standard",
			interfaceID:  1,
			tunnelType:   TunnelTypeFull,
			clientType:   ClientTypeStandard,
			wantErr:      false,
		},
		{
			name:         "valid split tunnel router",
			templateName: "Router",
			interfaceID:  2,
			tunnelType:   TunnelTypeSplit,
			clientType:   ClientTypeRouter,
			wantErr:      false,
		},
		{
			name:         "empty template name",
			templateName: "",
			interfaceID:  1,
			tunnelType:   TunnelTypeFull,
			clientType:   ClientTypeStandard,
			wantErr:      true,
		},
		{
			name:         "template name too long",
			templateName: strings.Repeat("a", 101),
			interfaceID:  1,
			tunnelType:   TunnelTypeFull,
			clientType:   ClientTypeStandard,
			wantErr:      true,
		},
		{
			name:         "invalid interface id",
			templateName: "Bad",
			interfaceID:  0,
			tunnelType:   TunnelTypeFull,
			clientType:   ClientTypeStandard,
			wantErr:      true,
		},
		{
			name:         "invalid tunnel type",
			templateName: "Bad",
			interfaceID:  1,
			tunnelType:   TunnelType("weird"),
			clientType:   ClientTypeStandard,
			wantErr:      true,
		},
		{
			name:         "invalid client type",
			templateName: "Bad",
			interfaceID:  1,
			tunnelType:   TunnelTypeFull,
			clientType:   OpenVPNClientType("weird"),
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewOpenVPNClientTemplate(tt.templateName, tt.interfaceID, tt.tunnelType, tt.clientType)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewOpenVPNClientTemplate() err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if got != nil {
					t.Fatalf("expected nil template on error, got %+v", got)
				}
				return
			}
			// Defaults asserted byte-faithfully from source.
			if got.KeepalivePing != 10 {
				t.Errorf("KeepalivePing = %d, want 10", got.KeepalivePing)
			}
			if got.KeepaliveTimeout != 120 {
				t.Errorf("KeepaliveTimeout = %d, want 120", got.KeepaliveTimeout)
			}
			wantRedirect := tt.tunnelType == TunnelTypeFull
			if got.RedirectGateway != wantRedirect {
				t.Errorf("RedirectGateway = %v, want %v", got.RedirectGateway, wantRedirect)
			}
			if got.PushRoutes == nil || got.IRoute == nil || got.BypassNetworks == nil ||
				got.PushDNS == nil || got.PushOptions == nil {
				t.Errorf("slice fields must be initialized to non-nil")
			}
			if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
				t.Errorf("timestamps must be set")
			}
		})
	}
}

func TestValidateOpenVPNClientType(t *testing.T) {
	tests := []struct {
		name       string
		clientType OpenVPNClientType
		wantErr    bool
	}{
		{"standard", ClientTypeStandard, false},
		{"site-to-site", ClientTypeSiteToSite, false},
		{"mobile", ClientTypeMobile, false},
		{"server", ClientTypeServer, false},
		{"router", ClientTypeRouter, false},
		{"empty allowed", OpenVPNClientType(""), false},
		{"invalid", OpenVPNClientType("garbage"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateOpenVPNClientType(tt.clientType); (err != nil) != tt.wantErr {
				t.Errorf("ValidateOpenVPNClientType(%q) err = %v, wantErr %v", tt.clientType, err, tt.wantErr)
			}
		})
	}
}

func TestValidateKeepaliveTimeout(t *testing.T) {
	tests := []struct {
		name    string
		timeout int
		wantErr bool
	}{
		{"zero", 0, false},
		{"max", 3600, false},
		{"mid", 1800, false},
		{"negative", -1, true},
		{"too big", 3601, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateKeepaliveTimeout(tt.timeout); (err != nil) != tt.wantErr {
				t.Errorf("ValidateKeepaliveTimeout(%d) err = %v, wantErr %v", tt.timeout, err, tt.wantErr)
			}
		})
	}
}

func TestOpenVPNClientTemplate_Validate(t *testing.T) {
	base := func() OpenVPNClientTemplate {
		return OpenVPNClientTemplate{
			TemplateName:     "T",
			InterfaceID:      1,
			TunnelType:       TunnelTypeFull,
			ClientType:       ClientTypeStandard,
			KeepalivePing:    10,
			KeepaliveTimeout: 120,
		}
	}

	tests := []struct {
		name    string
		mutate  func(*OpenVPNClientTemplate)
		wantErr bool
	}{
		{"valid full", func(o *OpenVPNClientTemplate) {}, false},
		{"empty name", func(o *OpenVPNClientTemplate) { o.TemplateName = "" }, true},
		{"name too long", func(o *OpenVPNClientTemplate) { o.TemplateName = strings.Repeat("x", 101) }, true},
		{"bad interface id", func(o *OpenVPNClientTemplate) { o.InterfaceID = 0 }, true},
		{"bad tunnel type", func(o *OpenVPNClientTemplate) { o.TunnelType = TunnelType("nope") }, true},
		{"bad client type", func(o *OpenVPNClientTemplate) { o.ClientType = OpenVPNClientType("nope") }, true},
		{"bad keepalive ping", func(o *OpenVPNClientTemplate) { o.KeepalivePing = 999 }, true},
		{"bad keepalive timeout", func(o *OpenVPNClientTemplate) { o.KeepaliveTimeout = 99999 }, true},
		{"split with no networks", func(o *OpenVPNClientTemplate) { o.TunnelType = TunnelTypeSplit }, true},
		{
			name: "split with valid push routes",
			mutate: func(o *OpenVPNClientTemplate) {
				o.TunnelType = TunnelTypeSplit
				o.PushRoutes = []string{"10.0.0.0/24"}
			},
			wantErr: false,
		},
		{
			name: "split with invalid push routes",
			mutate: func(o *OpenVPNClientTemplate) {
				o.TunnelType = TunnelTypeSplit
				o.PushRoutes = []string{"not-a-cidr"}
			},
			wantErr: true,
		},
		{
			name: "split with invalid iroute",
			mutate: func(o *OpenVPNClientTemplate) {
				o.TunnelType = TunnelTypeSplit
				o.IRoute = []string{"bad"}
			},
			wantErr: true,
		},
		{
			name: "empty dns server",
			mutate: func(o *OpenVPNClientTemplate) {
				o.PushDNS = []string{""}
			},
			wantErr: true,
		},
		{
			name: "valid dns server",
			mutate: func(o *OpenVPNClientTemplate) {
				o.PushDNS = []string{"1.1.1.1"}
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := base()
			tt.mutate(&o)
			if err := o.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestOpenVPNClientTemplate_Setters(t *testing.T) {
	o := &OpenVPNClientTemplate{}

	if err := o.SetPushRoutes([]string{"10.0.0.0/8"}); err != nil {
		t.Fatalf("SetPushRoutes valid: %v", err)
	}
	if len(o.PushRoutes) != 1 || o.PushRoutes[0] != "10.0.0.0/8" {
		t.Errorf("PushRoutes not set: %v", o.PushRoutes)
	}
	if err := o.SetPushRoutes([]string{"bad"}); err == nil {
		t.Errorf("SetPushRoutes invalid should error")
	}

	if err := o.SetIRoute([]string{"192.168.0.0/16"}); err != nil {
		t.Fatalf("SetIRoute valid: %v", err)
	}
	if err := o.SetIRoute([]string{"bad"}); err == nil {
		t.Errorf("SetIRoute invalid should error")
	}

	o.SetPushDNS([]string{" 1.1.1.1 ", "", "  ", "8.8.8.8"})
	if len(o.PushDNS) != 2 || o.PushDNS[0] != "1.1.1.1" || o.PushDNS[1] != "8.8.8.8" {
		t.Errorf("SetPushDNS clean failed: %v", o.PushDNS)
	}

	o.SetPushOptions([]string{"comp-lzo"})
	if len(o.PushOptions) != 1 || o.PushOptions[0] != "comp-lzo" {
		t.Errorf("SetPushOptions failed: %v", o.PushOptions)
	}

	if err := o.SetKeepalive(15, 60); err != nil {
		t.Fatalf("SetKeepalive valid: %v", err)
	}
	if o.KeepalivePing != 15 || o.KeepaliveTimeout != 60 {
		t.Errorf("SetKeepalive values wrong: %d/%d", o.KeepalivePing, o.KeepaliveTimeout)
	}
	if err := o.SetKeepalive(999, 60); err == nil {
		t.Errorf("SetKeepalive bad ping should error")
	}
	if err := o.SetKeepalive(15, 99999); err == nil {
		t.Errorf("SetKeepalive bad timeout should error")
	}

	o.SetDescription("  hello  ")
	if o.Description != "hello" {
		t.Errorf("SetDescription should trim: %q", o.Description)
	}
}

func TestOpenVPNClientTemplate_Getters(t *testing.T) {
	o := &OpenVPNClientTemplate{TemplateName: "Foo"}
	if o.GetDisplayName() != "Foo" {
		t.Errorf("GetDisplayName = %q", o.GetDisplayName())
	}

	tunnelCases := map[TunnelType]string{
		TunnelTypeFull:      "Full Tunnel (All traffic through VPN)",
		TunnelTypeSplit:     "Split Tunnel (Specific networks only)",
		TunnelType("other"): "other",
	}
	for tt, want := range tunnelCases {
		o.TunnelType = tt
		if got := o.GetTypeDescription(); got != want {
			t.Errorf("GetTypeDescription(%q) = %q, want %q", tt, got, want)
		}
	}

	clientCases := map[OpenVPNClientType]string{
		ClientTypeStandard:           "Standard Client (Remote Access)",
		ClientTypeSiteToSite:         "Site-to-Site (Branch Office)",
		ClientTypeMobile:             "Mobile Client (Nomadic)",
		ClientTypeServer:             "Server Role (P2P Server)",
		ClientTypeRouter:             "Router (Routing Node)",
		OpenVPNClientType("unknown"): "unknown",
	}
	for ct, want := range clientCases {
		o.ClientType = ct
		if got := o.GetClientTypeDescription(); got != want {
			t.Errorf("GetClientTypeDescription(%q) = %q, want %q", ct, got, want)
		}
	}
}

func TestOpenVPNClientTemplate_IsSystemTemplate(t *testing.T) {
	o := &OpenVPNClientTemplate{}
	if o.IsSystemTemplate() {
		t.Errorf("empty CreatedBy should not be system")
	}
	o.CreatedBy = "system"
	if !o.IsSystemTemplate() {
		t.Errorf("CreatedBy=system should be system")
	}
}

func TestOpenVPNClientTemplate_Clone(t *testing.T) {
	o := &OpenVPNClientTemplate{
		TemplateName:   "Orig",
		PushRoutes:     []string{"10.0.0.0/8"},
		IRoute:         []string{"192.168.0.0/16"},
		BypassNetworks: []string{"172.16.0.0/12"},
		PushDNS:        []string{"1.1.1.1"},
		PushOptions:    []string{"comp-lzo"},
	}
	clone := o.Clone()
	if clone == o {
		t.Fatalf("Clone must return a new pointer")
	}
	// Mutating clone slices must not affect original.
	clone.PushRoutes[0] = "0.0.0.0/0"
	clone.IRoute[0] = "0.0.0.0/0"
	clone.BypassNetworks[0] = "0.0.0.0/0"
	clone.PushDNS[0] = "9.9.9.9"
	clone.PushOptions[0] = "changed"
	if o.PushRoutes[0] != "10.0.0.0/8" || o.IRoute[0] != "192.168.0.0/16" ||
		o.BypassNetworks[0] != "172.16.0.0/12" || o.PushDNS[0] != "1.1.1.1" ||
		o.PushOptions[0] != "comp-lzo" {
		t.Errorf("Clone did not deep-copy slices")
	}
}

func TestOpenVPNClientTemplate_GenerateCCDConfig(t *testing.T) {
	o := &OpenVPNClientTemplate{
		PushReset:       true,
		IRoute:          []string{"192.168.1.0/24"},
		PushRoutes:      []string{"10.0.0.0/24"},
		PushDNS:         []string{"1.1.1.1"},
		PushOptions:     []string{"comp-lzo"},
		RedirectGateway: true,
	}
	got := o.GenerateCCDConfig()
	want := "push-reset\n" +
		"iroute 192.168.1.0/24\n" +
		"push \"route 10.0.0.0/24\"\n" +
		"push \"dhcp-option DNS 1.1.1.1\"\n" +
		"push \"comp-lzo\"\n" +
		"push \"redirect-gateway def1 bypass-dhcp\"\n"
	if got != want {
		t.Errorf("GenerateCCDConfig() =\n%q\nwant\n%q", got, want)
	}

	// Minimal: no flags set produces empty string.
	empty := (&OpenVPNClientTemplate{}).GenerateCCDConfig()
	if empty != "" {
		t.Errorf("empty template CCD should be empty, got %q", empty)
	}
}
