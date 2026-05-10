package main

import "testing"

func TestVariantFromObfuscationEnabled(t *testing.T) {
	if v := VariantFromObfuscationEnabled(false); v != VariantWireGuard {
		t.Errorf("false → %v, want VariantWireGuard", v)
	}
	if v := VariantFromObfuscationEnabled(true); v != VariantAmneziaWG {
		t.Errorf("true → %v, want VariantAmneziaWG", v)
	}
}

func TestInterfaceVariant_String(t *testing.T) {
	cases := map[InterfaceVariant]string{
		VariantWireGuard: "wireguard",
		VariantAmneziaWG: "amneziawg",
	}
	for v, want := range cases {
		if got := v.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", v, got, want)
		}
	}
}

func TestInterfaceVariant_ConfigPath(t *testing.T) {
	cases := []struct {
		variant InterfaceVariant
		iface   string
		want    string
	}{
		{VariantWireGuard, "wg0", "/etc/wireguard/wg0.conf"},
		{VariantAmneziaWG, "wg0", "/etc/amnezia/amneziawg/wg0.conf"},
		{VariantWireGuard, "ovpool0", "/etc/wireguard/ovpool0.conf"},
		{VariantAmneziaWG, "ovpool0", "/etc/amnezia/amneziawg/ovpool0.conf"},
	}
	for _, tc := range cases {
		if got := tc.variant.ConfigPath(tc.iface); got != tc.want {
			t.Errorf("%s.ConfigPath(%q) = %q, want %q", tc.variant, tc.iface, got, tc.want)
		}
	}
}

func TestInterfaceVariant_SystemdUnitName(t *testing.T) {
	cases := []struct {
		variant InterfaceVariant
		iface   string
		want    string
	}{
		{VariantWireGuard, "wg0", "wg-quick@wg0.service"},
		{VariantAmneziaWG, "wg0", "awg-quick@wg0.service"},
	}
	for _, tc := range cases {
		if got := tc.variant.SystemdUnitName(tc.iface); got != tc.want {
			t.Errorf("%s.SystemdUnitName(%q) = %q, want %q", tc.variant, tc.iface, got, tc.want)
		}
	}
}

func TestInterfaceVariant_SystemdUnitGlob(t *testing.T) {
	if got := VariantWireGuard.SystemdUnitGlob(); got != "wg-quick@*.service" {
		t.Errorf("VariantWireGuard glob = %q", got)
	}
	if got := VariantAmneziaWG.SystemdUnitGlob(); got != "awg-quick@*.service" {
		t.Errorf("VariantAmneziaWG glob = %q", got)
	}
}

func TestAllVariants(t *testing.T) {
	all := AllVariants()
	if len(all) != 2 {
		t.Fatalf("expected 2 variants, got %d", len(all))
	}
	if all[0] != VariantWireGuard || all[1] != VariantAmneziaWG {
		t.Errorf("unexpected order: %v", all)
	}
}

func TestInterfaceVariant_QuickBinary(t *testing.T) {
	if got := VariantWireGuard.QuickBinary(); got != "wg-quick" {
		t.Errorf("VariantWireGuard.QuickBinary() = %q, want wg-quick", got)
	}
	if got := VariantAmneziaWG.QuickBinary(); got != "awg-quick" {
		t.Errorf("VariantAmneziaWG.QuickBinary() = %q, want awg-quick", got)
	}
}

func TestInterfaceVariant_CLIBinary(t *testing.T) {
	if got := VariantWireGuard.CLIBinary(); got != "wg" {
		t.Errorf("VariantWireGuard.CLIBinary() = %q, want wg", got)
	}
	if got := VariantAmneziaWG.CLIBinary(); got != "awg" {
		t.Errorf("VariantAmneziaWG.CLIBinary() = %q, want awg", got)
	}
}
