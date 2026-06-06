package services

import "testing"

func TestDefaultWGInterfaceMTU(t *testing.T) {
	cases := []struct {
		name     string
		in, want int
	}{
		{"zero -> 1420 default", 0, 1420},
		{"explicit 1280 unchanged", 1280, 1280},
		{"explicit 1420 unchanged", 1420, 1420},
		{"explicit 1500 unchanged", 1500, 1500},
		{"negative passes through (only 0 replaced)", -1, -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := DefaultWGInterfaceMTU(c.in); got != c.want {
				t.Errorf("DefaultWGInterfaceMTU(%d) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}

func TestValidateWGInterfaceCreate(t *testing.T) {
	cases := []struct {
		name               string
		agentID, ifaceName string
		addressCount       int
		wantMsg            string // "" => valid
	}{
		{"valid", "agent-1", "wg0", 1, ""},
		{"valid multi-address", "agent-1", "wg0", 3, ""},
		{"missing agent_id", "", "wg0", 1, "agent_id and interface_name are required"},
		{"missing interface_name", "agent-1", "", 1, "agent_id and interface_name are required"},
		{"both missing", "", "", 1, "agent_id and interface_name are required"},
		{"no address", "agent-1", "wg0", 0, "at least one address is required"},
		// Ordering: required-name check precedes the address check.
		{"all missing -> name message first", "", "", 0, "agent_id and interface_name are required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateWGInterfaceCreate(c.agentID, c.ifaceName, c.addressCount)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateWGInterfaceCreate(%q,%q,%d) = %q, want %q",
					c.agentID, c.ifaceName, c.addressCount, got, c.wantMsg)
			}
		})
	}
}
