package services

import (
	"reflect"
	"testing"
)

func TestBuildIPSecClientCertSANs(t *testing.T) {
	cases := []struct {
		name              string
		cn, local, remote string
		want              []string
	}{
		{"both cn+local, email remote", "client", "site.example", "user@example.com",
			[]string{"client.site.example", "user@example.com"}},
		{"plain name", "client", "site.example", "client",
			[]string{"client.site.example", "client"}},
		{"address", "client", "site.example", "10.0.0.1",
			[]string{"client.site.example", "10.0.0.1"}},
		{"full name, not twice", "client", "site.example", "client.site.example",
			[]string{"client.site.example"}},
		{"distinguished name", "client", "site.example", "CN=client",
			[]string{"client.site.example"}},
		{"any", "client", "site.example", "%any", []string{"client.site.example"}},
		{"email remote only (no cn)", "", "site.example", "user@example.com",
			[]string{"user@example.com"}},
		{"email remote only (no local)", "client", "", "user@example.com",
			[]string{"user@example.com"}},
		{"nothing", "", "", "", nil},
		{"cn+local, no remote", "client", "site", "", []string{"client.site"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := BuildIPSecClientCertSANs(c.cn, c.local, c.remote)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("BuildIPSecClientCertSANs(%q,%q,%q) = %v, want %v", c.cn, c.local, c.remote, got, c.want)
			}
		})
	}
}

// Golden values captured from cmd/gateway's extractCNFromDN before extraction.
// Pins: first-CN-wins, case-insensitive CN key, inner+outer trimming, and the
// no-CN / empty-value -> "" cases.
func TestExtractCNFromDN(t *testing.T) {
	cases := []struct{ in, want string }{
		{"CN=alice", "alice"},
		{"C=US, O=Privycs, CN=bob.vpn", "bob.vpn"},
		{"cn=lowercase", "lowercase"},   // case-insensitive CN key
		{"  CN=  spaced  ", "spaced"},   // outer + inner trim
		{"O=NoCN", ""},                  // no CN component
		{"", ""},                        // empty DN
		{"CN=", ""},                     // empty CN value
		{"CN=first,CN=second", "first"}, // first match wins
		{"emailAddress=x@y.z,CN=carol", "carol"},
	}
	for _, c := range cases {
		if got := ExtractCNFromDN(c.in); got != c.want {
			t.Errorf("ExtractCNFromDN(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
