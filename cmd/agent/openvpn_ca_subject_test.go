package main

import "testing"

func TestOpenVPNCASubject(t *testing.T) {
	for _, tc := range []struct {
		args map[string]interface{}
		want string
	}{
		{map[string]interface{}{}, "/O=Privycs/CN=Main"},
		{map[string]interface{}{"country": "DE", "organization": "A/B", "organizational_unit": "IT", "common_name": "vpn ca", "state": " "},
			`/C=DE/O=A\/B/OU=IT/CN=vpn ca`},
	} {
		if got := openVPNCASubject(tc.args, "Main"); got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}
