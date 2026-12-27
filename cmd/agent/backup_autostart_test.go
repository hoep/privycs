package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A restored server must start its interfaces at boot again. The links are
// dangling here, as on a new server without the unit files in the same place.
func TestAgentBackupContainsAutostart(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"wg-quick@wg0", "awg-quick@awg0", "openvpn-server@ovn", "other"} {
		if err := os.Symlink("/nowhere/"+name, filepath.Join(dir, name+".service")); err != nil {
			t.Fatal(err)
		}
	}
	found := 0
	for _, pattern := range agentBackupGlobs {
		if filepath.Dir(pattern)+"/" != systemdMultiUserWants {
			continue
		}
		matches, err := filepath.Glob(filepath.Join(dir, filepath.Base(pattern)))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range matches {
			if !isAllowedRestorePath(systemdMultiUserWants + filepath.Base(m)) {
				t.Errorf("%s is saved but not restored", m)
			}
			found++
		}
	}
	if found != 3 {
		t.Errorf("%d links saved, want 3", found)
	}
}
