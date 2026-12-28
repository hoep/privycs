package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// The addresses of a peer created through the API end up in the interface's
// config file: only real networks pass, and never another peer's address.
func TestCheckAPIPeerAllowedIPs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		in      []string
		query   bool
		want    []string
		wantErr string
	}{
		{"host without prefix", []string{"10.0.0.9"}, true, []string{"10.0.0.9/32"}, ""},
		{"dual stack", []string{"10.0.0.9/32", "fd00::9/128"}, true, []string{"10.0.0.9/32", "fd00::9/128"}, ""},
		{"network with host bits", []string{"192.168.7.4/24"}, true, []string{"192.168.7.0/24"}, ""},
		{"taken", []string{"10.0.0.5/32"}, true, nil, "already used by laptop"},
		{"second config line", []string{"10.0.0.9/32\nPostUp = id"}, false, nil, "not a valid"},
		{"all traffic", []string{"0.0.0.0/0"}, false, nil, "all traffic"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			if c.query {
				mock.ExpectQuery("FROM wireguard_peers").WillReturnRows(
					sqlmock.NewRows([]string{"peer_name", "allowed_ips"}).AddRow("laptop", "10.0.0.5/32"))
			}
			got, err := checkAPIPeerAllowedIPs(context.Background(), db, 1, c.in)
			if c.wantErr != "" {
				var input wgPeerInputError
				if !errors.As(err, &input) || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("want input error with %q, got %v", c.wantErr, err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %v, %v; want %v", got, err, c.want)
			}
		})
	}
}
