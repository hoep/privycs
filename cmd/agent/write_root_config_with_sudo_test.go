package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// The new content is written beside the file and renamed over it once it is on
// disk. Written in place, a power loss left a part of a config.
func TestWriteRootConfigWithSudo_ReplacesTheFileInOneStep(t *testing.T) {
	var got []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		got = append(got, name+" "+strings.Join(args, " "))
		return uc3WgHandlersTrue()
	})
	if err := writeRootConfigWithSudo("/etc/wireguard/ovl-x.conf", []byte("[Interface]\n")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tmp := "/etc/wireguard/.ovl-x.conf.privycs-new"
	want := []string{"install -m 600 /dev/null " + tmp, "tee " + tmp, "sync " + tmp, "mv -f " + tmp + " /etc/wireguard/ovl-x.conf"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("calls = %q, want %q", got, want)
	}
}

// Whatever step fails, the old file stays complete and nothing is left over.
func TestWriteRootConfigWithSudo_FailureKeepsTheOldFile(t *testing.T) {
	for _, failing := range []string{"install", "tee", "sync", "mv"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "wg9.conf")
		if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
			if name == failing {
				return uc3WgHandlersStderr("No space left on device")
			}
			return exec.Command(name, args...)
		})
		err := writeRootConfigWithSudo(path, []byte("new"))
		if err == nil || !strings.Contains(err.Error(), "No space left on device") {
			t.Errorf("%s: err = %v, want its message", failing, err)
		}
		if content, _ := os.ReadFile(path); string(content) != "old" {
			t.Errorf("%s: file now holds %q", failing, content)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 1 {
			t.Errorf("%s: %d files left, want 1", failing, len(entries))
		}
	}
}

// Two writers of one file prepare it under the same name. Without the lock they
// mixed their contents or took the prepared file away from each other.
func TestWriteFileWithSudo_ConcurrentWritersDoNotMix(t *testing.T) {
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd { return exec.Command(name, args...) })
	path := filepath.Join(t.TempDir(), "client")
	valid := map[string]bool{}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		content := strings.Repeat(string(rune('a'+i)), 5000)
		valid[content] = true
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			write := func() error { return writeFileWithSudo(path, []byte(content), 0o640) }
			if i%2 == 0 {
				write = func() error { return writeRootFile(path, []byte(content), 0o640) }
			}
			if err := write(); err != nil {
				t.Errorf("writer %d: %v", i, err)
			}
		}(i)
	}
	wg.Wait()
	got, err := os.ReadFile(path)
	if err != nil || !valid[string(got)] {
		t.Fatalf("file holds a mix (%d bytes), err %v", len(got), err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v", info.Mode().Perm())
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Errorf("%d files left, want 1", len(entries))
	}
}

// A name like "../x" would let the gateway steer a root write outside
// /etc/wireguard now that the write goes through sudo.
func TestOverlayConfigNames_RejectPathTraversal(t *testing.T) {
	w := &WebSocketAgent{}
	if _, _, _, err := w.parseSwitchEndpointArgs(map[string]interface{}{
		"interface_name": "../../etc/cron.d/x",
		"provider_id":    "p1",
		"provider":       map[string]interface{}{},
	}); err == nil || !strings.Contains(err.Error(), "invalid interface_name") {
		t.Fatalf("parseSwitchEndpointArgs err = %v, want invalid interface_name", err)
	}
	r := w.overlayNamespaceStartWireguardCommand(map[string]interface{}{"peer_name": "../x"})
	if r.Success || r.Error != "invalid peer_name" {
		t.Fatalf("start result = %+v, want invalid peer_name", r)
	}
}
