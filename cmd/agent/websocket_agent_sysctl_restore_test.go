package main

import (
	"errors"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// Tests for the sysctl original-value bookkeeping in
// websocket_agent_system_config.go. readSysctlFile, readSysctlValue and
// execCommand are faked; cp/chmod/sysctl/rm never run for real, so nothing is
// written to /etc. Process-global swaps, so no t.Parallel.

func sysctlRestoreSwapFile(t *testing.T, content string, err error) {
	t.Helper()
	orig := readSysctlFile
	t.Cleanup(func() { readSysctlFile = orig })
	readSysctlFile = func() ([]byte, error) { return []byte(content), err }
}

func TestSysctlRestore_parseAgentSysctlFile(t *testing.T) {
	sysctlRestoreSwapFile(t, strings.Join([]string{
		"# Privycs Agent sysctl configuration",
		"# Generated: 2026-12-22T00:00:00Z",
		"",
		"net.test.a = 1",
		"  net.test.multi =  4096   87380 ",
		"; a semicolon comment = 9",
		"not a setting",
		"# Values before Privycs changed them (restored when a key is removed)",
		"# original: net.test.b = 0",
		"# original: net.test.multi = 1 2 3",
	}, "\n"), nil)

	values, originals := parseAgentSysctlFile()
	wantValues := map[string]string{"net.test.a": "1", "net.test.multi": "4096   87380"}
	wantOrig := map[string]string{"net.test.b": "0", "net.test.multi": "1 2 3"}
	if !reflect.DeepEqual(values, wantValues) {
		t.Fatalf("values = %#v, want %#v", values, wantValues)
	}
	if !reflect.DeepEqual(originals, wantOrig) {
		t.Fatalf("originals = %#v, want %#v", originals, wantOrig)
	}
}

func TestSysctlRestore_parseMissingFile(t *testing.T) {
	sysctlRestoreSwapFile(t, "", os.ErrNotExist)
	values, originals := parseAgentSysctlFile()
	if len(values) != 0 || len(originals) != 0 || values == nil || originals == nil {
		t.Fatalf("expected empty non-nil maps, got %#v %#v", values, originals)
	}
}

func TestSysctlRestore_removedKeyRestoredAndNewOriginalRecorded(t *testing.T) {
	sysctlRestoreSwapFile(t, "net.test.a = 1\nnet.test.b = 2\n\n# original: net.test.b = 0\n", nil)

	origRead := readSysctlValue
	var readKeys []string
	t.Cleanup(func() { readSysctlValue = origRead })
	readSysctlValue = func(key string) (string, error) {
		readKeys = append(readKeys, key)
		if key == "net.test.c" {
			return "3", nil
		}
		return "", errors.New("unexpected key")
	}

	var mu sync.Mutex
	var calls [][]string
	var written string
	var cpDest string
	origExec, origApply := execCommand, sysctlHostApplyEnabled
	t.Cleanup(func() {
		execCommand = origExec
		sysctlHostApplyEnabled = origApply
	})
	execCommand = func(name string, args ...string) *exec.Cmd {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, append([]string{name}, args...))
		if name == "cp" && len(args) == 2 {
			data, err := os.ReadFile(args[0])
			if err != nil {
				t.Errorf("reading temp file: %v", err)
			}
			written, cpDest = string(data), args[1]
		}
		return exec.Command("true")
	}
	sysctlHostApplyEnabled = true // only together with the faked execCommand

	w := &WebSocketAgent{}
	applied, err := w.applySysctlParameters(map[string]interface{}{"net.test.a": 1, "net.test.c": 5})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !reflect.DeepEqual(applied, map[string]string{"net.test.a": "1", "net.test.c": "5"}) {
		t.Fatalf("applied = %#v", applied)
	}
	if !reflect.DeepEqual(readKeys, []string{"net.test.c"}) {
		t.Fatalf("current value must be read only for the newly managed key, read %v", readKeys)
	}

	has := func(want ...string) bool {
		for _, c := range calls {
			if reflect.DeepEqual(c, want) {
				return true
			}
		}
		return false
	}
	if !has("/sbin/sysctl", "-w", "net.test.b=0") {
		t.Fatalf("removed key not restored to its original; calls=%v", calls)
	}
	if !has("/sbin/sysctl", "-w", "net.test.a=1") || !has("/sbin/sysctl", "-w", "net.test.c=5") {
		t.Fatalf("params not applied; calls=%v", calls)
	}
	if cpDest != agentSysctlFile {
		t.Fatalf("cp destination = %q, want %q", cpDest, agentSysctlFile)
	}
	for _, want := range []string{"net.test.a = 1\n", "net.test.c = 5\n", sysctlOriginalPrefix + "net.test.c = 3\n"} {
		if !strings.Contains(written, want) {
			t.Fatalf("file content lacks %q:\n%s", want, written)
		}
	}
	if strings.Contains(written, "net.test.b") {
		t.Fatalf("removed key must leave the file (value and original):\n%s", written)
	}
	if strings.Index(written, "net.test.a = 1") > strings.Index(written, "net.test.c = 5") {
		t.Fatalf("keys must be sorted:\n%s", written)
	}
}

// When every key of a save fails, a removed key must still leave the file,
// while the failed (still listed) keys keep their lines.
func TestSysctlRestore_allFailStillDropsRemovedKey(t *testing.T) {
	sysctlRestoreSwapFile(t, "net.test.a = 1\nnet.test.b = 2\n\n# original: net.test.b = 0\n", nil)
	origRead := readSysctlValue
	t.Cleanup(func() { readSysctlValue = origRead })
	readSysctlValue = func(string) (string, error) { return "", errors.New("unused") }

	var written string
	origExec, origApply := execCommand, sysctlHostApplyEnabled
	t.Cleanup(func() { execCommand = origExec; sysctlHostApplyEnabled = origApply })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "/sbin/sysctl" && len(args) == 2 && args[0] == "-w" && strings.HasPrefix(args[1], "net.test.a=") {
			return exec.Command("false") // the only listed key fails
		}
		if name == "cp" && len(args) == 2 {
			data, _ := os.ReadFile(args[0])
			written = string(data)
		}
		return exec.Command("true")
	}
	sysctlHostApplyEnabled = true

	w := &WebSocketAgent{}
	if _, err := w.applySysctlParameters(map[string]interface{}{"net.test.a": 1}); err == nil {
		t.Fatal("expected an error when every key fails")
	}
	if !strings.Contains(written, "net.test.a = 1\n") {
		t.Fatalf("failed key must keep its line:\n%s", written)
	}
	if strings.Contains(written, "net.test.b") {
		t.Fatalf("removed key must leave the file:\n%s", written)
	}
}
