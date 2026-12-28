package main

import (
	"strings"
	"testing"
)

func eapRequest(ifaceType, auth, user, password string) *CreateIPSecInterfaceRequest {
	return &CreateIPSecInterfaceRequest{InterfaceType: ifaceType, AuthMethod: auth, EAPIdentity: &user, EAPSecret: &password}
}

func TestPrepareEAP(t *testing.T) {
	for _, tc := range []struct {
		name     string
		req      *CreateIPSecInterfaceRequest
		wantAuth string
		wantEAP  bool
		wantErr  string
	}{
		{"password", eapRequest("roadwarrior", "eap-mschapv2", "device", "long-enough"), "pubkey", true, ""},
		{"without a first user", eapRequest("overlay_clients", "eap-mschapv2", "", ""), "pubkey", true, ""},
		{"short password", eapRequest("roadwarrior", "eap-mschapv2", "device", "abc"), "", false, "at least 6"},
		{"password without user", eapRequest("roadwarrior", "eap-mschapv2", "", "long-enough"), "", false, "Username"},
		{"between sites", eapRequest("site_to_site", "eap-mschapv2", "device", "long-enough"), "", false, "between sites"},
		{"client certificate", eapRequest("roadwarrior", "eap-tls", "", ""), "eap-tls", false, ""},
		{"certificate", eapRequest("site_to_site", "pubkey", "", ""), "pubkey", false, ""},
	} {
		err := tc.req.prepareEAP()
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("%s: error %v, want %q", tc.name, err, tc.wantErr)
			}
			continue
		}
		if err != nil || tc.req.AuthMethod != tc.wantAuth || tc.req.EAPEnabled != tc.wantEAP {
			t.Errorf("%s: auth=%s eap=%v err=%v", tc.name, tc.req.AuthMethod, tc.req.EAPEnabled, err)
		}
	}
}

func TestCheckExpertOptions(t *testing.T) {
	p := func(s string) *string { return &s }
	ok := &CreateIPSecInterfaceRequest{StartAction: p("trap"), CloseAction: p("restart"), DPDAction: p(""), RekeyTime: p("4h"), LocalPort: 500}
	if err := ok.checkExpertOptions(); err != nil || ptrToString(ok.IKELifetime) != "4h" || ok.DPDAction != nil {
		t.Fatalf("valid options: err=%v ike_lifetime=%s", err, ptrToString(ok.IKELifetime))
	}
	for name, bad := range map[string]*CreateIPSecInterfaceRequest{
		"port":        {RemotePort: 4711},
		"action":      {CloseAction: p("trap\n}")},
		"two rekeys":  {IKELifetime: p("2h"), RekeyTime: p("4h")},
		"dpd unknown": {DPDAction: p("start")},
	} {
		if bad.checkExpertOptions() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	iface := &IPSecInterface{}
	iface.StartAction, iface.CloseAction = p("none"), p("trap")
	data := map[string]interface{}{}
	addIPSecActions(data, iface)
	if len(data) != 2 || data["start_action"] != "none" || data["close_action"] != "trap" {
		t.Errorf("actions sent to the site: %v", data)
	}
	if joinWarnings("a", "b") != "a; b" || joinWarnings("", "b") != "b" || joinWarnings("a", "") != "a" {
		t.Error("joinWarnings")
	}
}
