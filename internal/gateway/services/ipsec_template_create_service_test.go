package services

import (
	"reflect"
	"testing"
)

func TestValidateIPSecTemplateCreate(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantMsg string
	}{
		{"valid", "site-template", ""},
		{"empty -> required", "", "template_name is required"},
		{"whitespace-only -> required (TrimSpace)", "   ", "template_name is required"},
		{"tab/newline-only -> required", "\t\n", "template_name is required"},
		{"leading/trailing space but real name -> valid", "  ok  ", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateIPSecTemplateCreate(c.in)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateIPSecTemplateCreate(%q) = %q, want %q", c.in, got, c.wantMsg)
			}
		})
	}
}

// Empty input -> every canonical default applied (pins the exact policy values).
func TestApplyIPSecTemplateDefaults_AllDefaults(t *testing.T) {
	got := ApplyIPSecTemplateDefaults(IPSecTemplateFields{})
	want := IPSecTemplateFields{
		TemplateType:   "custom",
		AuthMethod:     "psk",
		IKEVersion:     2,
		IKEProposals:   []string{"aes256-sha256-modp2048"},
		IKELifetime:    "4h",
		ESPProposals:   []string{"aes256-sha256"},
		ChildLifetime:  "1h",
		DPDDelay:       "30s",
		DPDTimeout:     "120s",
		DPDAction:      "restart",
		StartAction:    "none",
		CloseAction:    "none",
		Mode:           "tunnel",
		RekeyTime:      "3h",
		ReauthTime:     "0s",
		Fragmentation:  "yes",
		LocalTS:        []string{},
		RemoteTS:       []string{},
		BypassNetworks: []string{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ApplyIPSecTemplateDefaults(zero) =\n %#v\n want\n %#v", got, want)
	}
}

// Fully-populated input -> every field passes through unchanged (no clobbering).
func TestApplyIPSecTemplateDefaults_NoClobber(t *testing.T) {
	in := IPSecTemplateFields{
		TemplateType:   "roadwarrior",
		AuthMethod:     "eap",
		IKEVersion:     1,
		IKEProposals:   []string{"aes128-sha1-modp1024"},
		IKELifetime:    "8h",
		ESPProposals:   []string{"aes128-sha1"},
		ChildLifetime:  "2h",
		DPDDelay:       "10s",
		DPDTimeout:     "60s",
		DPDAction:      "clear",
		StartAction:    "start",
		CloseAction:    "restart",
		Mode:           "transport",
		RekeyTime:      "6h",
		ReauthTime:     "12h",
		Fragmentation:  "no",
		LocalTS:        []string{"10.0.0.0/24"},
		RemoteTS:       []string{"192.168.0.0/24"},
		BypassNetworks: []string{"172.16.0.0/12"},
	}
	got := ApplyIPSecTemplateDefaults(in)
	if !reflect.DeepEqual(got, in) {
		t.Errorf("ApplyIPSecTemplateDefaults(populated) mutated input:\n got %#v\n want %#v", got, in)
	}
}

// IKEVersion=0 is the only int default; an explicit non-zero version is kept.
func TestApplyIPSecTemplateDefaults_PartialMix(t *testing.T) {
	got := ApplyIPSecTemplateDefaults(IPSecTemplateFields{IKEVersion: 0, Mode: "transport"})
	if got.IKEVersion != 2 {
		t.Errorf("IKEVersion zero -> want default 2, got %d", got.IKEVersion)
	}
	if got.Mode != "transport" {
		t.Errorf("Mode set -> want kept 'transport', got %q", got.Mode)
	}
	if got.AuthMethod != "psk" {
		t.Errorf("AuthMethod empty -> want default 'psk', got %q", got.AuthMethod)
	}
}
