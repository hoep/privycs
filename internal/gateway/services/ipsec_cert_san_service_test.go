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
		{"cn+local only (remote no @)", "client", "site.example", "10.0.0.1",
			[]string{"client.site.example"}},
		{"email remote only (no cn)", "", "site.example", "user@example.com",
			[]string{"user@example.com"}},
		{"email remote only (no local)", "client", "", "user@example.com",
			[]string{"user@example.com"}},
		{"nothing", "", "", "10.0.0.1", nil},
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
