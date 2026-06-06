package services

import (
	"reflect"
	"testing"
)

func TestValidateIPSecConnectionCreate(t *testing.T) {
	cases := []struct {
		name           string
		connectionName string
		wantMsg        string // "" => valid
	}{
		{"valid", "site-to-site-1", ""},
		{"empty -> required", "", "connection_name is required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateIPSecConnectionCreate(c.connectionName)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateIPSecConnectionCreate(%q) = %q, want %q", c.connectionName, got, c.wantMsg)
			}
		})
	}
}

// Pins the precedence: explicit remote_ts wins, else peer networks, else nil.
func TestResolveConnectionRemoteTS(t *testing.T) {
	cases := []struct {
		name              string
		remoteTS, peerNet []string
		want              []string
	}{
		{"remoteTS set -> remoteTS wins", []string{"10.0.0.0/24"}, []string{"192.168.0.0/24"}, []string{"10.0.0.0/24"}},
		{"remoteTS empty, peer set -> peer", nil, []string{"192.168.0.0/24"}, []string{"192.168.0.0/24"}},
		{"both empty -> nil", nil, nil, nil},
		{"empty slices -> nil", []string{}, []string{}, nil},
		{"remoteTS empty slice, peer set -> peer", []string{}, []string{"172.16.0.0/12"}, []string{"172.16.0.0/12"}},
		{"both multi -> remoteTS all", []string{"a", "b"}, []string{"c"}, []string{"a", "b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ResolveConnectionRemoteTS(c.remoteTS, c.peerNet)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("ResolveConnectionRemoteTS(%#v,%#v) = %#v, want %#v", c.remoteTS, c.peerNet, got, c.want)
			}
		})
	}
}
