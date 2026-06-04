package services

import "testing"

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
