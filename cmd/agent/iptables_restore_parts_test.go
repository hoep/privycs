package main

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// restoreRecorder stands in for iptables. It refuses a restore with more than
// limit rules like the kernel of a container, and any that contains refuse.
type restoreRecorder struct {
	limit   int
	refuse  string
	current string // answer to "-S PRIVYCS-ACCESS"
	calls   []string
}

func (r *restoreRecorder) install(t *testing.T) {
	uc3NetAccessSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if !strings.HasSuffix(name, "-restore") {
			call := name + " " + strings.Join(args, " ")
			r.calls = append(r.calls, call)
			if len(args) > 0 && args[0] == "-S" {
				return exec.Command("printf", "%s", r.current)
			}
			if r.refuse != "" && strings.Contains(call, r.refuse) {
				return exec.Command("sh", "-c", "echo refused; exit 1")
			}
			return exec.Command("true")
		}
		// The input is only known once the command runs, so the shell judges it
		// and the recorder reads it back from the output of a copy.
		return exec.Command("sh", "-c", `
in=$(cat); n=$(printf '%s\n' "$in" | grep -c '^-A')
if [ "$n" -gt "$1" ]; then echo "sendmsg() failed: Message too long"; exit 1; fi
if [ -n "$2" ] && printf '%s\n' "$in" | grep -qF -- "$2"; then echo "bad rule"; exit 2; fi
printf '%s\n@@\n' "$in" >> "$3"`, "sh", fmt.Sprint(r.limit), r.refuse, r.file(t))
	})
}

var restoreRecorderFile string

func (r *restoreRecorder) file(t *testing.T) string {
	if restoreRecorderFile == "" {
		restoreRecorderFile = t.TempDir() + "/restores"
		t.Cleanup(func() { restoreRecorderFile = "" })
	}
	return restoreRecorderFile
}

func (r *restoreRecorder) applied(t *testing.T) []string {
	out, err := exec.Command("cat", r.file(t)).Output()
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(out), "\n@@\n"), "\n@@\n")
}

func accessLines(n int) []string {
	var lines []string
	for i := range n - 1 {
		lines = append(lines, fmt.Sprintf("-A %s -s 10.8.%d.%d/32 -j DROP", privycsAccessChain, i/250, i%250))
	}
	return append(lines, "-A "+privycsAccessChain+" -j RETURN")
}

func TestAccessRulesInParts(t *testing.T) {
	r := &restoreRecorder{limit: restorePartRules, current: "-N PRIVYCS-ACCESS\n-A PRIVYCS-ACCESS -j PRIVYCS-ACCESS-A1\n-A PRIVYCS-ACCESS -j PRIVYCS-ACCESS-A2\n"}
	r.install(t)
	lines := accessLines(2*restorePartRules + 10)
	if err := (&WebSocketAgent{}).applyAccessRules("ip6tables", lines); err != nil {
		t.Fatal(err)
	}
	got := r.applied(t)
	if len(got) != 4 {
		t.Fatalf("%d restores, want three parts and the jumps", len(got))
	}
	// All rules, in their order, in chains that are not in use.
	var rules []string
	for i, part := range got[:3] {
		chain := fmt.Sprintf("PRIVYCS-ACCESS-B%d", i+1)
		if !strings.Contains(part, ":"+chain+" - [0:0]") || strings.Contains(part, ":PRIVYCS-ACCESS -") {
			t.Errorf("part %d fills the wrong chain:\n%.200s", i, part)
		}
		for _, line := range strings.Split(part, "\n") {
			if rest, ok := strings.CutPrefix(line, "-A "+chain); ok {
				rules = append(rules, "-A PRIVYCS-ACCESS"+rest)
			}
		}
	}
	if !slices.Equal(rules, lines) {
		t.Errorf("%d rules in the parts, want the %d given ones in their order", len(rules), len(lines))
	}
	want := "*filter\n:PRIVYCS-ACCESS - [0:0]\n-A PRIVYCS-ACCESS -j PRIVYCS-ACCESS-B1\n-A PRIVYCS-ACCESS -j PRIVYCS-ACCESS-B2\n-A PRIVYCS-ACCESS -j PRIVYCS-ACCESS-B3\nCOMMIT"
	if got[3] != want {
		t.Errorf("last step:\n%s\nwant:\n%s", got[3], want)
	}
	for _, call := range []string{"ip6tables -X PRIVYCS-ACCESS-A1", "ip6tables -X PRIVYCS-ACCESS-A2"} {
		if !slices.Contains(r.calls, call) {
			t.Errorf("%q missing in %v", call, r.calls)
		}
	}
	if slices.Contains(r.calls, "ip6tables -F PRIVYCS-ACCESS") {
		t.Error("the chain in use was emptied")
	}
}

func TestAccessRulesFewRulesStayInOneStep(t *testing.T) {
	r := &restoreRecorder{limit: 1000}
	r.install(t)
	if err := (&WebSocketAgent{}).applyAccessRules("iptables", accessLines(300)); err != nil {
		t.Fatal(err)
	}
	if got := r.applied(t); len(got) != 1 || len(r.calls) != 0 {
		t.Errorf("%d restores and calls %v, want one restore", len(got), r.calls)
	}
}

func TestAccessRulesRefusedRuleIsAnError(t *testing.T) {
	r := &restoreRecorder{limit: 1000, refuse: "10.8.0.3/32"}
	r.install(t)
	err := (&WebSocketAgent{}).applyAccessRules("ip6tables", accessLines(8))
	if err == nil || !strings.Contains(err.Error(), "1 of 8") {
		t.Errorf("err = %v, want one of eight rules refused", err)
	}
	added := 0
	for _, call := range r.calls {
		if strings.HasPrefix(call, "ip6tables -A ") {
			added++
		}
	}
	if added != 8 {
		t.Errorf("%d rules tried, want all 8", added)
	}
}

func TestRestoreMergedInParts(t *testing.T) {
	input := "*filter\n:PRIVYCS-ACCESS - [0:0]\n-F FORWARD\n-A FORWARD -j PRIVYCS-ACCESS\n" + strings.Join(accessLines(restorePartRules+5), "\n") + "\nCOMMIT\n"
	r := &restoreRecorder{limit: restorePartRules}
	r.install(t)
	if err := restoreMergedInParts("iptables-restore", input); err != nil {
		t.Fatal(err)
	}
	got := r.applied(t)
	if len(got) != 4 || !strings.Contains(got[3], "-F FORWARD\n-A FORWARD -j PRIVYCS-ACCESS") {
		t.Errorf("restores: %d, the built-in chains must come last and together", len(got))
	}
	for i, part := range got[1:] {
		if strings.Contains(part, ":PRIVYCS") {
			t.Errorf("part %d empties the chain again", i+1)
		}
	}
}

func TestRestoreMergedInPartsEmptiesChainsAfterAFailure(t *testing.T) {
	input := "*filter\n:PRIVYCS-ACCESS - [0:0]\n-A FORWARD -j PRIVYCS-ACCESS\n" + strings.Join(accessLines(restorePartRules+5), "\n") + "\nCOMMIT\n"
	r := &restoreRecorder{limit: 1000, refuse: "-j RETURN"}
	r.install(t)
	if err := restoreMergedInParts("iptables-restore", input); err == nil {
		t.Fatal("no error")
	}
	got := r.applied(t)
	if last := got[len(got)-1]; last != "*filter\n:PRIVYCS-ACCESS - [0:0]\nCOMMIT" {
		t.Errorf("last step:\n%.200s", last)
	}
}

func TestAccessPartsBelongToNetworkAccess(t *testing.T) {
	if !isAccessPart("PRIVYCS-ACCESS-B12") || isAccessPart("PRIVYCS-ACCESS") || isAccessPart("PRIVYCS-INET") {
		t.Error("wrong chains counted as parts")
	}
}

func TestLogNotSent(t *testing.T) {
	logged := 0
	log := func(string, ...interface{}) { logged++ }
	logNotSent(log, "x: %v", fmt.Errorf("failed to send: %w", errNotLoggedIn))
	if logged != 0 {
		t.Error("a missing connection was logged as a failure")
	}
	logNotSent(log, "x: %v", errors.New("channel full"))
	if logged != 1 {
		t.Error("a real failure was not logged")
	}
}

func TestCoreDNSInstallationIsNotTriedOnEverySync(t *testing.T) {
	tries := 0
	uc3NetAccessSwapExec(t, func(name string, _ ...string) *exec.Cmd {
		if name == "apt-get" {
			tries++
		}
		return exec.Command("false")
	})
	m := &CoreDNSManager{binaryPath: "/nonexistent/coredns"}
	if m.IsInstalled() {
		t.Skip("CoreDNS is installed on this host")
	}
	for range 3 {
		if err := m.EnsureInstalled(); !errors.Is(err, errCoreDNSNotInstalled) {
			t.Errorf("err = %v", err)
		}
	}
	if tries != 1 {
		t.Errorf("%d attempts, want 1", tries)
	}
}
