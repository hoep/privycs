package services

import "testing"

func TestValidateConnectEnrollmentTokenCreate(t *testing.T) {
	cases := []struct {
		name        string
		label       string
		interfaceID int
		wantMsg     string // "" => valid
	}{
		{"valid", "my-token", 5, ""},
		{"missing label", "", 5, "label and interface_id are required"},
		{"zero interface_id", "my-token", 0, "label and interface_id are required"},
		{"negative interface_id", "my-token", -1, "label and interface_id are required"},
		{"both invalid", "", 0, "label and interface_id are required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateConnectEnrollmentTokenCreate(c.label, c.interfaceID)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateConnectEnrollmentTokenCreate(%q,%d) = %q, want %q", c.label, c.interfaceID, got, c.wantMsg)
			}
		})
	}
}

func TestDefaultConnectEnrollmentTokenFields(t *testing.T) {
	cases := []struct {
		name           string
		pt, tt         string
		eh, mu         int
		wantPT, wantTT string
		wantEH, wantMU int
	}{
		{"all empty/zero -> defaults", "", "", 0, 0, "connect_client", "full", 24, 1},
		{"all set -> unchanged", "laptop", "split", 72, 5, "laptop", "split", 72, 5},
		{"negative ints -> defaults (<=0 not just ==0)", "", "", -3, -1, "connect_client", "full", 24, 1},
		{"partial: only peer_type set", "router", "", 0, 0, "router", "full", 24, 1},
		{"partial: only expires set", "", "", 48, 0, "connect_client", "full", 48, 1},
		{"partial: only max_uses set", "", "", 0, 10, "connect_client", "full", 24, 10},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pt, tt, eh, mu := DefaultConnectEnrollmentTokenFields(c.pt, c.tt, c.eh, c.mu)
			if pt != c.wantPT || tt != c.wantTT || eh != c.wantEH || mu != c.wantMU {
				t.Errorf("DefaultConnectEnrollmentTokenFields(%q,%q,%d,%d) = (%q,%q,%d,%d), want (%q,%q,%d,%d)",
					c.pt, c.tt, c.eh, c.mu, pt, tt, eh, mu, c.wantPT, c.wantTT, c.wantEH, c.wantMU)
			}
		})
	}
}
