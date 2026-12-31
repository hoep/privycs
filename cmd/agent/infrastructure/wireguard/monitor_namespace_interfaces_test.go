package wireguard

import (
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// The list for the exits comes from NamespaceInterfaces. The interfaces outside
// of namespaces, on which the outage notification depends, do not.
func TestEnumerateUsesNamespaceInterfaces(t *testing.T) {
	orig := privCommand
	t.Cleanup(func() { privCommand = orig })
	var netnsCalls int
	mainFails := false
	privCommand = func(name string, args ...string) *exec.Cmd {
		switch call := name + " " + strings.Join(args, " "); {
		case call == "wg show interfaces" && mainFails:
			return exec.Command("false")
		case call == "wg show interfaces":
			return exec.Command("echo", "wgHost")
		case call == "ip netns list":
			netnsCalls++
			return exec.Command("echo", "ns-a (id: 1)")
		case call == "ip netns exec ns-a wg show interfaces":
			netnsCalls++
			return exec.Command("echo", "wgA")
		}
		return exec.Command("true")
	}
	fromHelper := func() ([]string, error) { return []string{"ns-a:wgA"}, nil }
	failing := func() ([]string, error) { return nil, errors.New("helper ended") }

	for _, c := range []struct {
		name      string
		helper    func() ([]string, error)
		mainFails bool
		programs  bool
	}{
		{"helper answers", fromHelper, false, false},
		{"helper fails", failing, false, true},
		{"no helper", nil, false, true},
		{"main namespace fails", fromHelper, true, false},
	} {
		netnsCalls, mainFails = 0, c.mainFails
		got, complete := (&WireGuardMonitor{NamespaceInterfaces: c.helper}).enumerateActiveInterfaces()
		if !slices.Contains(got, "ns-a:wgA") || slices.Contains(got, "wgHost") == c.mainFails {
			t.Errorf("%s: got %v", c.name, got)
		}
		if complete == c.mainFails {
			t.Errorf("%s: complete = %v", c.name, complete)
		}
		if (netnsCalls > 0) != c.programs {
			t.Errorf("%s: %d programs started for the namespaces", c.name, netnsCalls)
		}
	}
}
