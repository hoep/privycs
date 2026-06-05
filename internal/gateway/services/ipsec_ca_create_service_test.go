package services

import "testing"

func TestValidateIPSecCACreate(t *testing.T) {
	cases := []struct {
		name                     string
		agentID, cn, displayName string
		wantMsg                  string // "" => valid
	}{
		{"valid", "agent-1", "CN", "ca-name", ""},
		{"missing agent_id", "", "CN", "ca-name", "agent_id and name are required"},
		{"missing name", "agent-1", "CN", "", "agent_id and name are required"},
		{"both missing", "", "CN", "", "agent_id and name are required"},
		{"missing common_name", "agent-1", "", "ca-name", "common_name is required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateIPSecCACreate(c.agentID, c.displayName, c.cn)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateIPSecCACreate(%q,%q,%q) = %q, want %q", c.agentID, c.displayName, c.cn, got, c.wantMsg)
			}
		})
	}
}

func TestDefaultIPSecCAKeyParams(t *testing.T) {
	cases := []struct {
		name           string
		kt             string
		ks, vd         int
		wantKT         string
		wantKS, wantVD int
	}{
		{"all zero -> defaults", "", 0, 0, "rsa", 4096, 3650},
		{"all set -> unchanged", "ecdsa", 256, 365, "ecdsa", 256, 365},
		{"partial: only keytype", "ecdsa", 0, 0, "ecdsa", 4096, 3650},
		{"partial: only keysize", "", 2048, 0, "rsa", 2048, 3650},
		{"partial: only validity", "", 0, 730, "rsa", 4096, 730},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			kt, ks, vd := DefaultIPSecCAKeyParams(c.kt, c.ks, c.vd)
			if kt != c.wantKT || ks != c.wantKS || vd != c.wantVD {
				t.Errorf("DefaultIPSecCAKeyParams(%q,%d,%d) = (%q,%d,%d), want (%q,%d,%d)",
					c.kt, c.ks, c.vd, kt, ks, vd, c.wantKT, c.wantKS, c.wantVD)
			}
		})
	}
}
