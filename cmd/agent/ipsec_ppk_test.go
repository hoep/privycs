package main

import (
	"strings"
	"testing"
)

const (
	ppkTestIDA = "ppk-0123456789abcdef01234567"
	ppkTestIDB = "ppk-fedcba9876543210fedcba98"
)

var ppkTestSecret = strings.Repeat("ab", 32) // 256 bit

// GUARANTEE: only the gateway's id format and a 256-bit hex key pass; the
// secret always leaves in the 0x form swanctl reads as binary.
func TestNormalizePPK(t *testing.T) {
	for _, in := range []string{ppkTestSecret, "0x" + ppkTestSecret, strings.ToUpper(ppkTestSecret)} {
		got, ok := normalizePPK(IPSecPPK{ID: ppkTestIDA, Secret: in})
		if !ok || got != "0x"+ppkTestSecret {
			t.Errorf("normalizePPK(%q) = %q, %v", in, got, ok)
		}
	}
	for _, p := range []IPSecPPK{
		{ID: "ppk-1", Secret: ppkTestSecret},                    // short id
		{ID: ppkTestIDA + "\n}", Secret: ppkTestSecret},         // config injection
		{ID: ppkTestIDA, Secret: "abcdef"},                      // short key
		{ID: ppkTestIDA, Secret: strings.Repeat("zz", 32)},      // not hex
		{ID: ppkTestIDA, Secret: ppkTestSecret + "\n secret=x"}, // injection
	} {
		if _, ok := normalizePPK(p); ok {
			t.Errorf("accepted %+v", p)
		}
	}
}

func ppkTestRequest(required bool) *IPSecCommandRequest {
	return &IPSecCommandRequest{
		InterfaceName: "ipsMobile1",
		LocalID:       "srv",
		PPKRequired:   required,
		PPKs: []IPSecPPK{
			{ID: ppkTestIDA, Secret: ppkTestSecret},
			{ID: "bad", Secret: ppkTestSecret},
			{ID: ppkTestIDB, Secret: "0x" + ppkTestSecret},
		},
		ConnectionOverrides: []IPSecConnectionOverride{
			{RemoteID: "user@example.com", LocalTS: []string{"10.0.0.0/8"}},
		},
	}
}

// GUARANTEE: one secret per valid client PPK, named after its id;
// malformed ones are dropped. In optional mode no connection requires a PPK.
func TestAddClientPPKs_Optional(t *testing.T) {
	cfg := buildSwanctlConfigFromRequest(ppkTestRequest(false))
	var names []string
	for _, s := range cfg.Secrets {
		if s.Type == "ppk" {
			names = append(names, s.Name)
		}
	}
	if strings.Join(names, ",") != ppkTestIDA+","+ppkTestIDB {
		t.Fatalf("ppk secrets = %v", names)
	}
	for name, c := range cfg.Connections {
		if c.PPKRequired != "" {
			t.Errorf("%s: ppk_required = %q in optional mode", name, c.PPKRequired)
		}
	}
}

// GUARANTEE: in required mode the base connection AND every per-client
// bypass block require a PPK, so no client escapes it by matching a bypass
// block.
func TestAddClientPPKs_RequiredCoversBypassBlocks(t *testing.T) {
	cfg := buildSwanctlConfigFromRequest(ppkTestRequest(true))
	for _, name := range []string{"ipsMobile1", "ipsMobile1-bypass-user-example-com"} {
		c, ok := cfg.Connections[name]
		if !ok {
			t.Fatalf("missing connection %s", name)
		}
		if c.PPKRequired != "yes" {
			t.Errorf("%s: ppk_required = %q", name, c.PPKRequired)
		}
	}
}

// GUARANTEE: the rendered swanctl.conf has ppk_required only at connection
// level (strongSwan discards a connection with ppk_id/ppk_required inside an
// auth block), no ppk_id at all, and one uniquely named block per PPK.
func TestRenderedConfig_PPKPlacement(t *testing.T) {
	out, err := NewIPSecConfigGenerator().GenerateConfig(buildSwanctlConfigFromRequest(ppkTestRequest(true)))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "ppk_id") {
		t.Errorf("ppk_id must not be rendered:\n%s", out)
	}
	for _, id := range []string{ppkTestIDA, ppkTestIDB} {
		if !strings.Contains(out, id+" {\n") || !strings.Contains(out, "id = "+id+"\n") {
			t.Errorf("secret block for %s missing:\n%s", id, out)
		}
	}
	if !strings.Contains(out, "secret = 0x"+ppkTestSecret+"\n") {
		t.Errorf("raw hex secret missing:\n%s", out)
	}
	// No ppk_required between "local {"/"remote {" and its closing brace.
	depth, inAuth := 0, 0
	for _, line := range strings.Split(out, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasSuffix(trim, "{") {
			depth++
			if trim == "local {" || trim == "remote {" {
				inAuth = depth
			}
		}
		if inAuth > 0 && strings.HasPrefix(trim, "ppk_required") {
			t.Fatalf("ppk_required inside an auth block:\n%s", out)
		}
		if trim == "}" {
			if depth == inAuth {
				inAuth = 0
			}
			depth--
		}
	}
	if strings.Count(out, "ppk_required = yes") != 2 {
		t.Errorf("want ppk_required on base + bypass connection:\n%s", out)
	}
}
