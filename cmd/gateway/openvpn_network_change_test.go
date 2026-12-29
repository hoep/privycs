package main

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

func TestPlanOpenVPNClientMoves(t *testing.T) {
	type addr = repository.OpenVPNClientAddress
	const oldV4, oldV6 = "10.8.0.254/24", "fd00:8::1/64"
	clients := []addr{
		{ID: 1, Name: "anna", IPv4: "10.8.0.2", IPv6: "fd00:8::2"},
		{ID: 2, Name: "pool"},
		{ID: 3, Name: "stray", IPv4: "192.168.7.7"},
	}
	for _, tc := range []struct {
		name, newV4, newV6 string
		clients            []addr
		want               []addr
		wantErr            string
	}{
		{"other network", "10.9.0.254/24", oldV6, clients, []addr{{ID: 1, Name: "anna", IPv4: "10.9.0.2", IPv6: "fd00:8::2"}}, ""},
		{"both families", "10.9.0.254/24", "fd00:9::1/64", clients, []addr{{ID: 1, Name: "anna", IPv4: "10.9.0.2", IPv6: "fd00:9::2"}}, ""},
		{"larger network around it", "10.8.0.254/16", oldV6, clients, nil, ""},
		{"larger network elsewhere", "10.9.0.254/16", oldV6, clients, []addr{{ID: 1, Name: "anna", IPv4: "10.9.0.2", IPv6: "fd00:8::2"}}, ""},
		{"smaller network elsewhere", "10.9.0.6/29", oldV6, clients, []addr{{ID: 1, Name: "anna", IPv4: "10.9.0.2", IPv6: "fd00:8::2"}}, ""},
		{"IPv6 removed", oldV4, "", clients, nil, ""},
		{"server takes a client's address", "10.8.0.2/24", oldV6, clients, nil, `"anna"`},
		{"address beyond a smaller network", "10.9.0.6/29", oldV6, []addr{{ID: 1, Name: "bert", IPv4: "10.8.0.40"}}, nil, `"bert"`},
		{"two on one address", "10.8.1.254/24", "", []addr{{ID: 1, Name: "a", IPv4: "10.8.0.5"}, {ID: 2, Name: "b", IPv4: "10.8.1.5"}}, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := oldV4
			if tc.name == "two on one address" {
				old, tc.wantErr = "10.8.0.254/23", "same address"
			}
			got, err := planOpenVPNClientMoves(tc.clients, old, tc.newV4, oldV6, tc.newV6)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error %v, want one naming %s", err, tc.wantErr)
				}
				return
			}
			if err != nil || len(got) != len(tc.want) {
				t.Fatalf("got %+v, %v, want %+v", got, err, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("got %+v, want %+v", got[i], tc.want[i])
				}
			}
		})
	}
}
