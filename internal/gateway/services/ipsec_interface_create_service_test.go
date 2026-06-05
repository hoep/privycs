package services

import "testing"

func TestValidateIPSecInterfaceCreate(t *testing.T) {
	cases := []struct {
		name                               string
		agentID, interfaceName, authMethod string
		wantMsg                            string // "" => valid
	}{
		{"valid", "agent-1", "ipsec0", "pubkey", ""},
		{"missing agent_id", "", "ipsec0", "pubkey", "agent_id and interface_name are required"},
		{"missing interface_name", "agent-1", "", "pubkey", "agent_id and interface_name are required"},
		{"both missing", "", "", "pubkey", "agent_id and interface_name are required"},
		{"missing auth_method", "agent-1", "ipsec0", "", "auth_method is required"},
		// Ordering: agent/name precedes auth_method.
		{"all missing -> agent/name first", "", "", "", "agent_id and interface_name are required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateIPSecInterfaceCreate(c.agentID, c.interfaceName, c.authMethod)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateIPSecInterfaceCreate(%q,%q,%q) = %q, want %q", c.agentID, c.interfaceName, c.authMethod, got, c.wantMsg)
			}
		})
	}
}

func TestDefaultIPSecInterfaceFields(t *testing.T) {
	cases := []struct {
		name           string
		it             string
		iv, lp         int
		wantIT         string
		wantIV, wantLP int
	}{
		{"all empty/zero -> defaults", "", 0, 0, "roadwarrior", 2, 500},
		{"all set -> unchanged", "site-to-site", 1, 4500, "site-to-site", 1, 4500},
		{"only interface_type set", "net-to-net", 0, 0, "net-to-net", 2, 500},
		{"only ike_version set", "", 1, 0, "roadwarrior", 1, 500},
		{"only listen_port set", "", 0, 4500, "roadwarrior", 2, 4500},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			it, iv, lp := DefaultIPSecInterfaceFields(c.it, c.iv, c.lp)
			if it != c.wantIT || iv != c.wantIV || lp != c.wantLP {
				t.Errorf("DefaultIPSecInterfaceFields(%q,%d,%d) = (%q,%d,%d), want (%q,%d,%d)",
					c.it, c.iv, c.lp, it, iv, lp, c.wantIT, c.wantIV, c.wantLP)
			}
		})
	}
}
