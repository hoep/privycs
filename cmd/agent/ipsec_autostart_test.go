package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestWithAutostart(t *testing.T) {
	got := withAutostart([]string{"b", "a"}, "c", false)
	if !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("add: %v", got)
	}
	got = withAutostart(got, "b", true)
	if !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Fatalf("remove: %v", got)
	}
	got = withAutostart(got, "a", false)
	if !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Fatalf("no duplicates: %v", got)
	}
}

// runBootScript runs the real boot script against a temporary conf.d.
func runBootScript(t *testing.T, root string) {
	t.Helper()
	script := strings.NewReplacer(
		"/run/privycs-ipsec-boot-applied", filepath.Join(root, "marker"),
		"/etc/swanctl/conf.d", filepath.Join(root, "conf.d"),
		"/etc/swanctl/privycs-autostart-off", filepath.Join(root, "off-list"),
	).Replace(ipsecBootScript)
	path := filepath.Join(root, "boot.sh")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("/bin/sh", path).CombinedOutput(); err != nil {
		t.Fatalf("boot script: %v %s", err, out)
	}
}

func listDir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

// At boot each interface follows its autostart: a stopped one with autostart
// on runs again, a running one with autostart off does not; other conf.d
// files are left alone. A second run in the same boot changes nothing.
func TestIPSecBootScript_AppliesAutostartOncePerBoot(t *testing.T) {
	root := t.TempDir()
	confd := filepath.Join(root, "conf.d")
	if err := os.MkdirAll(confd, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"stopped-on.conf.off", "running-off.conf", "stopped-off.conf.off", "running-on.conf", "secrets_x.conf", "overlay-a.conf"} {
		if err := os.WriteFile(filepath.Join(confd, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "off-list"), []byte("running-off\nstopped-off\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	runBootScript(t, root)
	want := []string{"overlay-a.conf", "running-off.conf.off", "running-on.conf", "secrets_x.conf", "stopped-off.conf.off", "stopped-on.conf"}
	if got := listDir(t, confd); !reflect.DeepEqual(got, want) {
		t.Fatalf("after boot:\n got %v\nwant %v", got, want)
	}

	// Started by hand later in the same boot: a strongSwan restart keeps it.
	if err := os.Rename(filepath.Join(confd, "running-off.conf.off"), filepath.Join(confd, "running-off.conf")); err != nil {
		t.Fatal(err)
	}
	runBootScript(t, root)
	if _, err := os.Stat(filepath.Join(confd, "running-off.conf")); err != nil {
		t.Fatalf("a strongSwan restart in the same boot must keep a manual start: %v", err)
	}
}

// Without an off list every parked interface starts at boot (autostart on is
// the default for interfaces the console never turned off).
func TestIPSecBootScript_NoListMeansAllStart(t *testing.T) {
	root := t.TempDir()
	confd := filepath.Join(root, "conf.d")
	if err := os.MkdirAll(confd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(confd, "a.conf.off"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	runBootScript(t, root)
	if got := listDir(t, confd); !reflect.DeepEqual(got, []string{"a.conf"}) {
		t.Fatalf("got %v", got)
	}
}

func TestIPSecConfigGenerator_ListConfigsIncludesStopped(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.conf", "b.conf.off", "c.conf", "c.conf.off", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := (&IPSecConfigGenerator{configDir: dir}).ListConfigs()
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("got %v", got)
	}
}

func TestSetIPSecAutostart_RefusesInTests(t *testing.T) {
	if err := setIPSecAutostart("x", false); err == nil {
		t.Fatal("must not write the host's off list from a test")
	}
	if err := ensureIPSecBootHook(); err != nil {
		t.Fatalf("hook install must be a no-op in tests: %v", err)
	}
}
