package services

import "testing"

// Pins the REAL hex behaviour (the original doc example was decimal and wrong).
func TestGenerateIPv6PoolFromIPv4(t *testing.T) {
	cases := []struct{ name, in, want string }{
		// 10=0x0a, 100=0x64, 126=0x7e; 4th group hardcoded 0000; /112 fixed.
		{"doc example -> real hex", "10.100.126.0/24", "fd0a:647e:0000::/112"},
		{"no CIDR suffix still works", "10.0.0.1", "fd0a:0000:0000::/112"},
		{"4th octet + prefix ignored", "192.168.5.250/16", "fdc0:a805:0000::/112"},
		{"empty -> empty", "", ""},
		{"not a dotted quad -> empty", "10.0.0", ""},
		{"too many octets -> empty", "1.2.3.4.5", ""},
		{"non-numeric octets -> treated as 0", "a.b.c.d", "fd00:0000:0000::/112"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := GenerateIPv6PoolFromIPv4(c.in); got != c.want {
				t.Errorf("GenerateIPv6PoolFromIPv4(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestGenerateIPv6PoolFromIPv4Ptr(t *testing.T) {
	s := "10.100.126.0/24"
	empty := ""
	cases := []struct {
		name string
		in   *string
		want string
	}{
		{"nil -> empty", nil, ""},
		{"empty string -> empty", &empty, ""},
		{"set -> delegates", &s, "fd0a:647e:0000::/112"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := GenerateIPv6PoolFromIPv4Ptr(c.in); got != c.want {
				t.Errorf("GenerateIPv6PoolFromIPv4Ptr(%v) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
