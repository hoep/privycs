package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/application/use_cases"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Secrets that must never appear in an API response. Assembled at run time
// so secret scanners do not flag them.
var respFixture = "rs-" + strings.Repeat("K5v", 4)

func mustJSON(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTemplatePasswordNeverSerialized(t *testing.T) {
	tpl := &entities.OpenVPNClientTemplate{DefaultUsername: "user", DefaultPassword: respFixture}
	out := mustJSON(t, markTemplatePasswords(tpl)[0])
	if strings.Contains(out, respFixture) || strings.Contains(out, `"default_password":`) {
		t.Fatalf("template password in response: %s", out)
	}
	if !strings.Contains(out, `"has_default_password":true`) {
		t.Fatalf("has_default_password missing: %s", out)
	}
}

func TestOverlayResponsesHidePresharedKey(t *testing.T) {
	psk := respFixture
	for name, v := range map[string]interface{}{
		"provider list":   OverlayProvider{HasPresharedKey: true},
		"activate":        use_cases.ActivateResponse{PresharedKey: &psk},
		"select endpoint": use_cases.SelectEndpointResponse{PresharedKey: &psk},
	} {
		if out := mustJSON(t, v); strings.Contains(out, respFixture) || strings.Contains(strings.ToLower(out), `"presharedkey"`) {
			t.Errorf("%s leaks the preshared key: %s", name, out)
		}
	}
}

// Lists clear Token and carry TokenHint; the empty token is not serialized.
func TestEnrollmentTokenListShape(t *testing.T) {
	a := EnrollmentToken{TokenHint: secretHint(respFixture + "abcd")}
	c := ConnectEnrollmentToken{TokenHint: a.TokenHint}
	for _, out := range []string{mustJSON(t, a), mustJSON(t, c)} {
		if strings.Contains(out, `"token":`) || !strings.Contains(out, `"token_hint":"...abcd"`) {
			t.Errorf("list token shape: %s", out)
		}
	}
}

// Without a template id, or with a password the form sent, nothing is
// looked up (the gateway has no database here, so a lookup would fail).
func TestFillFromTemplateCredentials_NoLookup(t *testing.T) {
	g := &Gateway{}
	user, pw := "", ""
	if err := g.fillFromTemplateCredentials(context.Background(), 0, &user, &pw); err != nil || pw != "" {
		t.Fatalf("id 0: %v %q", err, pw)
	}
	user, pw = "u", "typed"
	if err := g.fillFromTemplateCredentials(context.Background(), 7, &user, &pw); err != nil || pw != "typed" {
		t.Fatalf("typed password replaced: %v %q", err, pw)
	}
}
