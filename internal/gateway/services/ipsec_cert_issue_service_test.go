package services

import (
	"reflect"
	"testing"
)

func TestValidateIPSecCertIssue(t *testing.T) {
	cases := []struct {
		name       string
		commonName string
		wantMsg    string // "" => valid
	}{
		{"valid", "client.vpn.example", ""},
		{"empty -> required", "", "common_name is required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateIPSecCertIssue(c.commonName)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateIPSecCertIssue(%q) = %q, want %q", c.commonName, got, c.wantMsg)
			}
		})
	}
}

func TestDefaultIPSecCertType(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"empty -> client", "", "client"},
		{"server unchanged", "server", "server"},
		{"client unchanged", "client", "client"},
		{"arbitrary unchanged", "whatever", "whatever"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := DefaultIPSecCertType(c.in); got != c.want {
				t.Errorf("DefaultIPSecCertType(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestDefaultIPSecCertValidityDays(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{"zero -> 365", 0, 365},
		{"explicit 30 unchanged", 30, 30},
		{"explicit 365 unchanged", 365, 365},
		{"negative passes through", -1, -1}, // quirk: only 0 is replaced
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := DefaultIPSecCertValidityDays(c.in); got != c.want {
				t.Errorf("DefaultIPSecCertValidityDays(%d) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}

// Golden cases pin the original conditional: inherit from CA ONLY when the
// request has none AND the CA has some; otherwise the request value (incl. an
// empty one) is preserved unchanged.
func TestInheritCRLDistributionPoints(t *testing.T) {
	cases := []struct {
		name         string
		reqCDP       []string
		caCDP        []string
		want         []string
		wantSameAsCA bool // verify the CA slice is shared (no copy), matching `req.X = ca.X`
	}{
		{
			name:         "req empty, ca set -> inherit ca",
			reqCDP:       nil,
			caCDP:        []string{"http://crl.example/ca.crl"},
			want:         []string{"http://crl.example/ca.crl"},
			wantSameAsCA: true,
		},
		{
			name:   "req set -> keep req (ignore ca)",
			reqCDP: []string{"http://crl.example/req.crl"},
			caCDP:  []string{"http://crl.example/ca.crl"},
			want:   []string{"http://crl.example/req.crl"},
		},
		{
			name:   "both empty -> stays empty (req unchanged)",
			reqCDP: nil,
			caCDP:  nil,
			want:   nil,
		},
		{
			name:   "req empty slice, ca empty -> req preserved",
			reqCDP: []string{},
			caCDP:  nil,
			want:   []string{},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := InheritCRLDistributionPoints(c.reqCDP, c.caCDP)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("InheritCRLDistributionPoints(%#v,%#v) = %#v, want %#v", c.reqCDP, c.caCDP, got, c.want)
			}
			if c.wantSameAsCA && len(got) > 0 && len(c.caCDP) > 0 && &got[0] != &c.caCDP[0] {
				t.Errorf("expected the CA slice to be shared (byte-identical to req.X = ca.X), got a copy")
			}
		})
	}
}
