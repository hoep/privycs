package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// The gateway sends the whole list of a client's bypass networks. Lists that
// arrive at the same time must not mix: at the end the rules are exactly one
// of the lists. The rules are lines of a file here; no command runs on the host.
func TestSimultaneousBypassListsDoNotMix(t *testing.T) {
	rules := filepath.Join(t.TempDir(), "rules")
	if err := os.WriteFile(rules, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		field := func(key string) string {
			for i, a := range args {
				if a == key && i+1 < len(args) {
					return strings.TrimSuffix(args[i+1], "/32")
				}
			}
			return ""
		}
		rule := fmt.Sprintf("500:\tfrom %s to %s lookup 50", field("from"), field("to"))
		script := "true"
		switch {
		case strings.Contains(line, "-6"):
		case strings.Contains(line, "rule add"):
			script = `flock "$1" sh -c 'echo "$2" >> "$1"' x "$1" "$2"`
		case strings.Contains(line, "rule del"):
			script = `flock "$1" sh -c 'grep -qxF "$2" "$1" || exit 2; grep -vxF "$2" "$1" > "$1.new"; cat "$1.new" > "$1"' x "$1" "$2"`
		case strings.Contains(line, "rule list"), strings.Contains(line, "rule show"):
			script = `flock "$1" cat "$1"`
		}
		// #nosec G204 -- fixed scripts on a file of the test
		return exec.Command("sh", "-c", script, "x", rules, rule)
	}

	w := &WebSocketAgent{}
	for round := 0; round < 3; round++ {
		var wg sync.WaitGroup
		for list := 1; list <= 4; list++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				networks := []interface{}{}
				for n := 1; n <= 3; n++ {
					networks = append(networks, fmt.Sprintf("198.51.%d.%d/32", list, n))
				}
				w.updatePeerBypassNetworksCommand(map[string]interface{}{"peer_id": float64(7), "interface_name": "wgTest",
					"peer_allowed_ip": "10.62.0.2/32", "networks": networks})
			}()
		}
		wg.Wait()
		// #nosec G304 -- file of the test
		data, err := os.ReadFile(rules)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		lists := map[string]int{}
		for _, l := range lines {
			_, to, _ := strings.Cut(l, " to 198.51.")
			lists[strings.Split(to, ".")[0]]++
		}
		if len(lines) != 3 || len(lists) != 1 {
			t.Fatalf("round %d: the lists are mixed:\n%s", round, data)
		}
	}
}
