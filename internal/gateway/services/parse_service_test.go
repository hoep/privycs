package services

import (
	"reflect"
	"testing"
)

// Golden values captured from cmd/gateway's HandleGetPeers inline parser.
func TestParseAllowedIPsField(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"json array", `["10.0.0.1/32","10.0.0.2/32"]`, []string{"10.0.0.1/32", "10.0.0.2/32"}},
		{"csv trimmed", "10.0.0.1/32, 10.0.0.2/32", []string{"10.0.0.1/32", "10.0.0.2/32"}},
		{"single csv", "10.0.0.1/32", []string{"10.0.0.1/32"}},
		{"empty -> empty slice", "", []string{}},
		{"whitespace-only -> single empty element", "  ", []string{""}}, // quirk pinned
		{"json wins over csv-looking", `["a"]`, []string{"a"}},
		{"messy csv trimmed", "a , b ,c", []string{"a", "b", "c"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ParseAllowedIPsField(c.in)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("ParseAllowedIPsField(%q) = %#v, want %#v", c.in, got, c.want)
			}
		})
	}
}

func TestParseIntParam(t *testing.T) {
	cases := []struct {
		name  string
		value string
		def   int
		want  int
	}{
		{"empty -> default", "", 100, 100},
		{"valid positive", "42", 0, 42},
		{"valid zero", "0", -1, 0},
		{"negative", "-5", 0, -5},
		{"non-numeric -> default", "abc", 7, 7},
		{"trailing garbage -> default", "12x", 9, 9},
		{"whitespace -> default", " 3 ", 9, 9}, // Atoi rejects surrounding spaces
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ParseIntParam(c.value, c.def); got != c.want {
				t.Errorf("ParseIntParam(%q,%d) = %d, want %d", c.value, c.def, got, c.want)
			}
		})
	}
}

func TestParseIPAddress(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string // canonical String() form, or "" for nil
	}{
		{"empty -> nil", "", ""},
		{"plain ipv4", "10.0.0.1", "10.0.0.1"},
		{"ipv4 with port stripped", "10.0.0.1:8080", "10.0.0.1"},
		{"plain ipv6", "2606:4700::1", "2606:4700::1"},
		{"bracketed ipv6 with port", "[2606:4700::1]:443", "2606:4700::1"},
		{"garbage -> nil", "not-an-ip", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ParseIPAddress(c.in)
			gotStr := ""
			if got != nil {
				gotStr = got.String()
			}
			if gotStr != c.want {
				t.Errorf("ParseIPAddress(%q) = %q, want %q", c.in, gotStr, c.want)
			}
		})
	}
}

// Golden values captured from the original cmd/gateway extractIPFromAddress
// before extraction. Pins the heuristic port-strip (only when the part before
// the last ':' has no ':') and the CIDR-strip -- including the deliberate
// IPv6-with-port no-strip cases.
func TestExtractIPFromAddress(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"empty", "", ""},
		{"bare ipv4", "1.2.3.4", "1.2.3.4"},
		{"ipv4:port", "1.2.3.4:12345", "1.2.3.4"},
		{"ipv4/cidr", "1.2.3.4/32", "1.2.3.4"},
		{"ipv4:port/cidr", "1.2.3.4:443/32", "1.2.3.4"},
		{"bare ipv6 untouched", "2001:db8::1", "2001:db8::1"},
		{"ipv6:port NOT stripped", "2001:db8::1:443", "2001:db8::1:443"},
		{"ipv4 dns port", "10.0.0.1:53", "10.0.0.1"},
		{"host:port", "host.example:8080", "host.example"},
		{"ipv6/cidr stripped", "fe80::1/64", "fe80::1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ExtractIPFromAddress(c.in); got != c.want {
				t.Errorf("ExtractIPFromAddress(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
