package dnsname

import (
	"strings"
	"testing"
)

func TestValid(t *testing.T) {
	good := []string{"privycs.vpn", "gateway", "a-b.c1.internal", "X.Y", strings.Repeat("a", 63) + ".vpn"}
	for _, s := range good {
		if !Valid(s) {
			t.Errorf("Valid(%q) = false, want true", s)
		}
	}
	bad := []string{"", "../etc/cron.d/x", "a/b", "a\nb", "vpn.", ".vpn", "-a.vpn", "a-.vpn", "a..b",
		"a b", "a;b", "*.vpn", strings.Repeat("a", 64) + ".vpn", strings.Repeat("a.", 127) + "ab"}
	for _, s := range bad {
		if Valid(s) {
			t.Errorf("Valid(%q) = true, want false", s)
		}
	}
}

func TestCheck(t *testing.T) {
	if err := Check("domain suffix", "privycs.vpn"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := Check("domain suffix", "x\ny"); err == nil || !strings.Contains(err.Error(), "domain suffix") {
		t.Errorf("expected named error, got %v", err)
	}
}

func TestCheckRecordIP(t *testing.T) {
	cases := []struct {
		typ, ip string
		ok      bool
	}{
		{"A", "10.0.0.1", true},
		{"A", "fd00::1", false},
		{"AAAA", "fd00::1", true},
		{"AAAA", "10.0.0.1", false},
		{"A", "10.0.0.1\n@ IN NS x", false},
		{"A", "", false},
		{"CNAME", "10.0.0.1", false},
	}
	for _, c := range cases {
		err := CheckRecordIP(c.typ, c.ip)
		if (err == nil) != c.ok {
			t.Errorf("CheckRecordIP(%q, %q) err=%v, want ok=%v", c.typ, c.ip, err, c.ok)
		}
	}
}
