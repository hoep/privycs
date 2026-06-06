package services

import (
	"reflect"
	"testing"
)

func TestShouldBlockVPNExitRename(t *testing.T) {
	cases := []struct {
		name                              string
		currentType, newName, currentName string
		want                              bool
	}{
		{"vpn_exit, real rename -> block", "vpn_exit", "new", "old", true},
		{"vpn_exit, same name -> allow", "vpn_exit", "same", "same", false},
		{"vpn_exit, empty new name -> allow", "vpn_exit", "", "old", false},
		{"non-exit, real rename -> allow", "laptop", "new", "old", false},
		{"non-exit, empty -> allow", "mobile", "", "old", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ShouldBlockVPNExitRename(c.currentType, c.newName, c.currentName); got != c.want {
				t.Errorf("ShouldBlockVPNExitRename(%q,%q,%q) = %v, want %v", c.currentType, c.newName, c.currentName, got, c.want)
			}
		})
	}
}

func TestResolveEffectivePeerType(t *testing.T) {
	cases := []struct{ name, newType, currentType, want string }{
		{"new provided -> new", "server", "laptop", "server"},
		{"empty new -> keep current", "", "laptop", "laptop"},
		{"both empty -> empty", "", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ResolveEffectivePeerType(c.newType, c.currentType); got != c.want {
				t.Errorf("ResolveEffectivePeerType(%q,%q) = %q, want %q", c.newType, c.currentType, got, c.want)
			}
		})
	}
}

func TestResolveVPNExitInterfaceIP(t *testing.T) {
	cases := []struct {
		name          string
		effectiveType string
		existingValid bool
		existingValue string
		want          *string // nil => nil
	}{
		{"vpn_exit + valid existing -> preserve", "vpn_exit", true, "10.8.0.1/32", strPtr("10.8.0.1/32")},
		{"vpn_exit + valid empty -> nil", "vpn_exit", true, "", nil},
		{"vpn_exit + invalid -> nil", "vpn_exit", false, "10.8.0.1/32", nil},
		{"regular peer -> nil even with valid existing", "laptop", true, "10.8.0.1/32", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ResolveVPNExitInterfaceIP(c.effectiveType, c.existingValid, c.existingValue)
			if (got == nil) != (c.want == nil) {
				t.Fatalf("ResolveVPNExitInterfaceIP(%q,%v,%q) nil-ness = %v, want nil-ness %v", c.effectiveType, c.existingValid, c.existingValue, got == nil, c.want == nil)
			}
			if got != nil && *got != *c.want {
				t.Errorf("ResolveVPNExitInterfaceIP(%q,%v,%q) = %q, want %q", c.effectiveType, c.existingValid, c.existingValue, *got, *c.want)
			}
		})
	}
}

// Pins the exact ordering: IPv4 prepended; IPv6 inserted right after the IPv4
// when the IPv4 is the current first element, else appended; dedup on both.
func TestMergeWGInterfaceIPsIntoAllowedIPs(t *testing.T) {
	cases := []struct {
		name   string
		in     []string
		v4, v6 *string
		want   []string
	}{
		{"both nil -> unchanged", []string{"10.0.0.5/32"}, nil, nil, []string{"10.0.0.5/32"}},
		{"v4 new -> prepended", []string{"10.0.0.5/32"}, strPtr("10.8.0.1/32"), nil, []string{"10.8.0.1/32", "10.0.0.5/32"}},
		{"v4 already present -> unchanged", []string{"10.8.0.1/32", "x"}, strPtr("10.8.0.1/32"), nil, []string{"10.8.0.1/32", "x"}},
		{"v4 empty ptr -> ignored", []string{"10.0.0.5/32"}, strPtr(""), nil, []string{"10.0.0.5/32"}},
		{"v6 only (v4 nil) -> appended", []string{"10.0.0.5/32"}, nil, strPtr("fd00::1/128"), []string{"10.0.0.5/32", "fd00::1/128"}},
		{"v4+v6 both new -> v4 prepend, v6 after v4", []string{"10.0.0.5/32"}, strPtr("10.8.0.1/32"), strPtr("fd00::1/128"), []string{"10.8.0.1/32", "fd00::1/128", "10.0.0.5/32"}},
		{"v4 already first, v6 new -> v6 after v4", []string{"10.8.0.1/32", "other"}, strPtr("10.8.0.1/32"), strPtr("fd00::1/128"), []string{"10.8.0.1/32", "fd00::1/128", "other"}},
		{"v4 present but not first, v6 new -> v6 appended", []string{"other", "10.8.0.1/32"}, strPtr("10.8.0.1/32"), strPtr("fd00::1/128"), []string{"other", "10.8.0.1/32", "fd00::1/128"}},
		{"v6 already present -> unchanged", []string{"a", "fd00::1/128"}, nil, strPtr("fd00::1/128"), []string{"a", "fd00::1/128"}},
		{"empty list, v4+v6 -> v4 then v6", []string{}, strPtr("10.8.0.1/32"), strPtr("fd00::1/128"), []string{"10.8.0.1/32", "fd00::1/128"}},
		{"empty list, v6 only -> single v6", []string{}, nil, strPtr("fd00::1/128"), []string{"fd00::1/128"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := MergeWGInterfaceIPsIntoAllowedIPs(c.in, c.v4, c.v6)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("MergeWGInterfaceIPsIntoAllowedIPs(%#v,%v,%v) = %#v, want %#v", c.in, derefStr(c.v4), derefStr(c.v6), got, c.want)
			}
		})
	}
}

// derefStr renders a *string for test failure messages. strPtr (string -> *string)
// is provided here; the reverse package helper ptrStr already exists elsewhere in
// the package, so this reverse helper uses a distinct name to avoid a redeclare.
func derefStr(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func strPtr(s string) *string { return &s }

func TestIsDNSOnlyUpdate(t *testing.T) {
	base := PeerUpdateChangeSet{DNSOnlySet: true} // only dns_only -> true
	cases := []struct {
		name string
		c    PeerUpdateChangeSet
		want bool
	}{
		{"only dns_only -> true", base, true},
		{"dns_only not set -> false", PeerUpdateChangeSet{}, false},
		{"dns_only + peer_name -> false", PeerUpdateChangeSet{DNSOnlySet: true, PeerName: "x"}, false},
		{"dns_only + peer_type -> false", PeerUpdateChangeSet{DNSOnlySet: true, PeerType: "laptop"}, false},
		{"dns_only + endpoint -> false", PeerUpdateChangeSet{DNSOnlySet: true, Endpoint: "1.2.3.4:51820"}, false},
		{"dns_only + allowed_ips -> false", PeerUpdateChangeSet{DNSOnlySet: true, AllowedIPsLen: 1}, false},
		{"dns_only + expires_at -> false", PeerUpdateChangeSet{DNSOnlySet: true, ExpiresAtSet: true}, false},
		{"dns_only + clear_expiry -> false", PeerUpdateChangeSet{DNSOnlySet: true, ClearExpiry: true}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsDNSOnlyUpdate(c.c); got != c.want {
				t.Errorf("IsDNSOnlyUpdate(%+v) = %v, want %v", c.c, got, c.want)
			}
		})
	}
}

func TestIsObfuscationOverrideClear(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want bool
	}{
		{"json null -> clear", "null", true},
		{"empty string -> clear", "", true},
		{"empty object -> clear", "{}", true},
		{"whitespace-wrapped null -> clear", "  null\n", true},
		{"whitespace-wrapped empty object -> clear", " {} ", true},
		{"real override object -> keep", `{"jc":12}`, false},
		{"non-empty object with spaces -> keep", `  {"jc": 4, "jmin": 32}  `, false},
		{"json null-ish literal nullx -> keep", "nullx", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsObfuscationOverrideClear(c.raw); got != c.want {
				t.Errorf("IsObfuscationOverrideClear(%q) = %v, want %v", c.raw, got, c.want)
			}
		})
	}
}
