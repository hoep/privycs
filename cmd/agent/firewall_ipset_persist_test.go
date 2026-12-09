package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ipsetPersistSandbox points every path at a temp dir, enables the persist
// code and fakes the commands: tee/mv/mkdir run unprivileged on the temp
// paths only, ipset and systemctl are faked. Nothing touches /etc.
func ipsetPersistSandbox(t *testing.T, withUnit bool, ipsetOut string) (dir string, calls *[]string) {
	t.Helper()
	dir = t.TempDir()
	oldSave, oldUnit, oldDir, oldOn := ipsetSaveFile, iptablesRestoreUnit, ipsetRestoreDropInDir, ipsetPersistEnabled
	t.Cleanup(func() {
		ipsetSaveFile, iptablesRestoreUnit, ipsetRestoreDropInDir, ipsetPersistEnabled = oldSave, oldUnit, oldDir, oldOn
	})
	ipsetSaveFile = filepath.Join(dir, "ipsets")
	iptablesRestoreUnit = filepath.Join(dir, "iptables-restore.service")
	ipsetRestoreDropInDir = filepath.Join(dir, "iptables-restore.service.d")
	ipsetPersistEnabled = true
	if withUnit {
		if err := os.WriteFile(iptablesRestoreUnit, []byte("[Service]\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var log []string
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		log = append(log, name+" "+strings.Join(args, " "))
		for _, a := range args {
			if strings.HasPrefix(a, "/") && !strings.HasPrefix(a, dir) {
				t.Fatalf("command outside the sandbox: %s %v", name, args)
			}
		}
		switch name {
		case "ipset":
			return uc2CrowdsecFakeCmd(ipsetOut)
		case "tee", "mv", "mkdir":
			return exec.Command(name, args...)
		default: // systemctl
			return uc2CrowdsecFakeCmd("")
		}
	})
	return dir, &log
}

func TestPersistIPSetsSavesSetsAndAddsDropIn(t *testing.T) {
	sets := "create dr-1 hash:ip family inet\nadd dr-1 10.0.0.1\n"
	dir, calls := ipsetPersistSandbox(t, true, sets)

	persistIPSets()

	got, err := os.ReadFile(filepath.Join(dir, "ipsets"))
	if err != nil || string(got) != sets {
		t.Fatalf("saved sets = %q, %v; want %q", got, err, sets)
	}
	if _, err := os.Stat(filepath.Join(dir, "ipsets.tmp")); !os.IsNotExist(err) {
		t.Errorf("temporary file left behind: %v", err)
	}
	dropIn, err := os.ReadFile(filepath.Join(dir, "iptables-restore.service.d", ipsetRestoreDropInName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dropIn), "ExecStartPre=-") || !strings.Contains(string(dropIn), "restore -exist -file "+filepath.Join(dir, "ipsets")) {
		t.Errorf("drop-in = %q", dropIn)
	}
	if !strings.Contains(strings.Join(*calls, "\n"), "systemctl daemon-reload") {
		t.Errorf("no daemon-reload after writing the drop-in: %v", *calls)
	}

	// Second run: drop-in unchanged, so no further daemon-reload.
	*calls = nil
	persistIPSets()
	if strings.Contains(strings.Join(*calls, "\n"), "daemon-reload") {
		t.Errorf("daemon-reload on an unchanged drop-in: %v", *calls)
	}
}

func TestPersistIPSetsWithoutRestoreUnit(t *testing.T) {
	dir, calls := ipsetPersistSandbox(t, false, "create x hash:ip\n")
	persistIPSets()
	if _, err := os.Stat(filepath.Join(dir, "ipsets")); err != nil {
		t.Fatalf("sets not saved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "iptables-restore.service.d")); !os.IsNotExist(err) {
		t.Errorf("drop-in dir created without the unit: %v", err)
	}
	if strings.Contains(strings.Join(*calls, "\n"), "systemctl") {
		t.Errorf("systemctl called without the unit: %v", *calls)
	}
}

func TestPersistIPSetsKeepsOldFileWhenSaveFails(t *testing.T) {
	dir, _ := ipsetPersistSandbox(t, true, "")
	old := filepath.Join(dir, "ipsets")
	if err := os.WriteFile(old, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd { return uc2CrowdsecFailCmd() })
	persistIPSets()
	if got, _ := os.ReadFile(old); string(got) != "old" {
		t.Fatalf("sets file changed after a failed ipset save: %q", got)
	}
}

// Under go test the persist code is off by default: a test that reaches it
// without the sandbox must not write to /etc.
func TestPersistIPSetsDisabledUnderTest(t *testing.T) {
	if ipsetPersistEnabled {
		t.Fatal("ipsetPersistEnabled must be false under go test")
	}
	called := false
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		called = true
		return uc2CrowdsecFakeCmd("")
	})
	persistIPSets()
	if called {
		t.Fatal("persistIPSets ran a command while disabled")
	}
}
