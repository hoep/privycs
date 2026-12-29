package main

import (
	"os/exec"
	"reflect"
	"testing"
)

func TestIPSecRemoveCreds(t *testing.T) {
	origRemove, origExec := removeFilesWithSudo, execCommand
	t.Cleanup(func() { removeFilesWithSudo, execCommand = origRemove, origExec })
	var removed, reload []string
	removeFilesWithSudo = func(paths ...string) error { removed = append(removed, paths...); return nil }
	execCommand = func(name string, args ...string) *exec.Cmd {
		reload = append([]string{name}, args...)
		return exec.Command("true")
	}
	w := &WebSocketAgent{}

	for _, bad := range []map[string]interface{}{
		{}, {"ca_names": []interface{}{"../x"}}, {"cert_names": []interface{}{"a/b"}}, {"cert_names": []interface{}{""}},
	} {
		if res := w.ipsecRemoveCredsCommand(bad); res.Success {
			t.Errorf("%v accepted", bad)
		}
	}
	if len(removed) != 0 {
		t.Fatalf("removed %v on invalid input", removed)
	}

	res := w.ipsecRemoveCredsCommand(map[string]interface{}{
		"ca_names": []interface{}{"Old_CA"}, "cert_names": []interface{}{"old-server"},
	})
	want := []string{"/etc/swanctl/x509ca/Old_CA.pem", "/etc/swanctl/x509/old-server.pem", "/etc/swanctl/private/old-server.pem"}
	if !res.Success || !reflect.DeepEqual(removed, want) {
		t.Fatalf("success=%v (%s) removed=%v", res.Success, res.Error, removed)
	}
	if !reflect.DeepEqual(reload, []string{"swanctl", "--load-creds", "--clear"}) {
		t.Errorf("reload = %v", reload)
	}
}
