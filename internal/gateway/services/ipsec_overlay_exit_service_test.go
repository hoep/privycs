package services

import "testing"

func TestValidateIPSecOverlayExitCreate(t *testing.T) {
	cases := []struct {
		name                     string
		providerID               int
		exitName, serverHostname string
		wantMsg                  string // "" => valid
	}{
		{"valid", 5, "exit-eu", "vpn.example.com", ""},
		{"provider_id zero -> required", 0, "exit-eu", "vpn.example.com", "provider_id is required"},
		{"provider_id negative -> required", -1, "exit-eu", "vpn.example.com", "provider_id is required"},
		{"missing exit_name", 5, "", "vpn.example.com", "exit_name and server_hostname are required"},
		{"missing server_hostname", 5, "exit-eu", "", "exit_name and server_hostname are required"},
		{"both name fields missing", 5, "", "", "exit_name and server_hostname are required"},
		// Ordering: provider_id checked before the name fields.
		{"all missing -> provider_id first", 0, "", "", "provider_id is required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateIPSecOverlayExitCreate(c.providerID, c.exitName, c.serverHostname)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateIPSecOverlayExitCreate(%d,%q,%q) = %q, want %q",
					c.providerID, c.exitName, c.serverHostname, got, c.wantMsg)
			}
		})
	}
}

func TestDefaultIPSecOverlayExitPort(t *testing.T) {
	cases := []struct {
		name     string
		in, want int
	}{
		{"zero -> 500", 0, 500},
		{"explicit 4500 unchanged", 4500, 4500},
		{"explicit 500 unchanged", 500, 500},
		{"negative passes through (only 0 replaced)", -1, -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := DefaultIPSecOverlayExitPort(c.in); got != c.want {
				t.Errorf("DefaultIPSecOverlayExitPort(%d) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}
