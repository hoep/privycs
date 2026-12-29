package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeFirewall keeps rules per "tool table" and carries out the deletions that
// trimRules hands to iptables-restore, as iptables does: the first match goes.
type fakeFirewall struct {
	t     *testing.T
	dir   string
	rules map[string][]string
	files map[string]string
}

func newFakeFirewall(t *testing.T) *fakeFirewall {
	f := &fakeFirewall{t: t, dir: t.TempDir(), rules: map[string][]string{}, files: map[string]string{}}
	origExec, origRead, origWrite, origRemove := execCommand, readFileWithSudo, writeFileWithSudo, removeFilesWithSudo
	t.Cleanup(func() {
		execCommand, readFileWithSudo, writeFileWithSudo, removeFilesWithSudo = origExec, origRead, origWrite, origRemove
	})
	execCommand = f.command
	readFileWithSudo = func(path string) ([]byte, error) {
		if content, ok := f.files[path]; ok {
			return []byte(content), nil
		}
		return nil, errors.New("no such file")
	}
	removeFilesWithSudo = func(paths ...string) error {
		for _, p := range paths {
			delete(f.files, p)
		}
		return nil
	}
	return f
}

func (f *fakeFirewall) command(name string, args ...string) *exec.Cmd {
	switch {
	case strings.HasSuffix(name, "-save"):
		return exec.Command("printf", "%s\n", strings.Join(f.rules[strings.TrimSuffix(name, "-save")+" "+args[1]], "\n"))
	case strings.HasSuffix(name, "-restore"):
		return exec.Command("tee", filepath.Join(f.dir, strings.TrimSuffix(name, "-restore")))
	case name == "find":
		var confs []string
		for path := range f.files {
			if strings.HasSuffix(path, ".conf") {
				confs = append(confs, path)
			}
		}
		return exec.Command("printf", "%s\n", strings.Join(confs, "\n"))
	}
	return exec.Command("true")
}

// deleted returns the transaction the tool received last, "" when none.
func (f *fakeFirewall) deleted(tool string) string {
	out, _ := exec.Command("cat", filepath.Join(f.dir, tool)).Output() // #nosec G204 -- test path
	return string(out)
}

const (
	natRuleA   = "-A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE"
	natRuleB   = "-A POSTROUTING -s 10.8.0.0/16 -o eth0 -j MASQUERADE"
	tunForward = "-A FORWARD -i tun+ -o eth0 -j ACCEPT"
	oldScript  = "#!/bin/bash\niptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE\niptables -A FORWARD -i tun+ -o eth0 -j ACCEPT\nexit 0\n"
)

func TestTrimRules(t *testing.T) {
	f := newFakeFirewall(t)
	f.rules["iptables nat"] = []string{natRuleA, natRuleB, natRuleA, natRuleB, natRuleA}
	if err := trimRules("iptables", "nat", isNATRuleOf("10.8.0.0/24"), 1); err != nil {
		t.Fatal(err)
	}
	drop := "-D" + strings.TrimPrefix(natRuleA, "-A") + "\n"
	if got, want := f.deleted("iptables"), "*nat\n"+drop+drop+"COMMIT\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestOnlyOnceScript(t *testing.T) {
	fixed := onlyOnceScript(oldScript)
	for _, want := range []string{
		"\niptables -t nat -C POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE 2>/dev/null || iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE\n",
		"\niptables -C FORWARD -i tun+ -o eth0 -j ACCEPT 2>/dev/null || iptables -A FORWARD -i tun+ -o eth0 -j ACCEPT\n",
	} {
		if !strings.Contains(fixed, want) {
			t.Errorf("missing %q in\n%s", want, fixed)
		}
	}
	if again := onlyOnceScript(fixed); again != fixed {
		t.Errorf("changed again:\n%s", again)
	}
}

func TestRepairOpenVPNNATRules(t *testing.T) {
	f := newFakeFirewall(t)
	up, _ := natScriptPaths("ovpn1")
	f.files[up] = oldScript
	f.files[openVPNServerConfigDir+"/ovpn1.conf"] = "script-security 2\nup " + up + "\n"
	f.files[openVPNServerConfigDir+"/shield.conf"] = "dev tun\n"
	f.rules["iptables filter"] = []string{tunForward, "-A FORWARD -i wg0 -j ACCEPT", tunForward, "-A FORWARD -i wg0 -j ACCEPT"}
	var written string
	writeFileWithSudo = func(path string, data []byte, _ os.FileMode) error { written = path + "\n" + string(data); return nil }
	repairOpenVPNNATRulesOnHost()
	if got := f.deleted("iptables"); got != "*filter\n-D FORWARD -i tun+ -o eth0 -j ACCEPT\nCOMMIT\n" {
		t.Errorf("deleted %q", got)
	}
	if !strings.HasPrefix(written, up) || !strings.Contains(written, " -C POSTROUTING") {
		t.Errorf("script not updated: %q", written)
	}
}

func TestRemoveNATRules(t *testing.T) {
	for name, tc := range map[string]struct {
		otherServer bool
		want        string
	}{
		"last server":          {false, "*filter\n-D FORWARD -i tun+ -o eth0 -j ACCEPT\nCOMMIT\n"},
		"another one uses tun": {true, "*nat\n-D" + strings.TrimPrefix(natRuleA, "-A") + "\nCOMMIT\n"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFakeFirewall(t)
			up, down := natScriptPaths("ovpn1")
			f.files[up], f.files[down] = oldScript, "x"
			f.rules["iptables nat"] = []string{natRuleA, natRuleB}
			f.rules["iptables filter"] = []string{tunForward}
			if tc.otherServer {
				otherUp, _ := natScriptPaths("ovpn2")
				f.files[openVPNServerConfigDir+"/ovpn2.conf"] = "up " + otherUp + "\n"
			}
			removeNATRules("ovpn1")
			if got := f.deleted("iptables"); got != tc.want {
				t.Errorf("last transaction %q, want %q", got, tc.want)
			}
			if _, left := f.files[up]; left {
				t.Error("script left behind")
			}
		})
	}
}
