package main

import (
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestWithoutGeneratedLine_IgnoresOnlyTheTime(t *testing.T) {
	a := "# Generated: " + time.Now().Format(time.RFC3339) + "\n# Entries: 1\nx"
	b := "# Generated: 2020-01-01T00:00:00Z\n# Entries: 1\nx"
	if withoutGeneratedLine(a) != withoutGeneratedLine(b) {
		t.Error("the time of writing must not make a difference")
	}
	if withoutGeneratedLine(a) == withoutGeneratedLine(strings.Replace(b, "Entries: 1", "Entries: 2", 1)) {
		t.Error("different entries must make a difference")
	}
}

func TestWhitelistParserUnchanged_NothingToWrite(t *testing.T) {
	w := newParserWriterAt(t, t.TempDir()+"/absent.yaml")
	if !w.WhitelistParserUnchanged(nil) {
		t.Error("no file and no entries: CrowdSec must not be reloaded")
	}
}

func TestIsOwnWhitelistFile(t *testing.T) {
	content := NewCrowdSecParserWriter().generateParserYAML([]WhitelistEntry{{CIDRNotation: "192.0.2.1/32"}})
	ownWhitelistFile.Store(withoutGeneratedLine(content))
	if !isOwnWhitelistFile(strings.Replace(content, "# Generated: ", "# Generated: later ", 1)) {
		t.Error("the file of the last sync must be recognised")
	}
	if isOwnWhitelistFile(content + "    - \"IpInRange(evt.Meta.source_ip, '192.0.2.2/32')\"\n") {
		t.Error("a line added by hand must be noticed")
	}
}

func TestMergeHomeNet_KeepsWhatWasEntered(t *testing.T) {
	got := mergeHomeNet("[10.0.0.0/8, 192.168.0.0/16]", []WhitelistEntry{{CIDRNotation: "192.0.2.1/32"}, {CIDRNotation: "10.0.0.0/8"}, {}})
	if want := []string{"10.0.0.0/8", "192.168.0.0/16", "192.0.2.1/32"}; !reflect.DeepEqual(got, want) {
		t.Errorf("mergeHomeNet = %v, want %v", got, want)
	}
	if got := mergeHomeNet("", nil); len(got) != 0 {
		t.Errorf("nothing entered, nothing whitelisted: %v", got)
	}
}

// bouncerSync runs the exclusion sync against a config and returns what was
// written ("" when nothing) and whether the bouncer was restarted.
func bouncerSync(t *testing.T, config string, entries []WhitelistEntry) (written string, restarted bool) {
	t.Helper()
	origWrite := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origWrite })
	writeFileWithSudo = func(_ string, data []byte, _ os.FileMode) error {
		written = string(data)
		return nil
	}
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		switch {
		case strings.HasPrefix(line, "cat "):
			return uc5CrowdsecOK(config)
		case strings.Contains(line, "restart crowdsec-firewall-bouncer"):
			restarted = true
		}
		return uc5CrowdsecOK("")
	})
	if err := (&WebSocketAgent{}).syncWhitelistToBouncerExcludeCIDRs(entries); err != nil {
		t.Fatalf("sync: %v", err)
	}
	return written, restarted
}

func TestBouncerExcludes_EmptyWhitelistEndsTheExemption(t *testing.T) {
	config := "deny_action: DROP\n# Privycs managed bouncer whitelist\nexclude_cidrs:\n  - \"192.0.2.1/32\"\nlog_level: info\n"
	written, restarted := bouncerSync(t, config, nil)
	if strings.Contains(written, "192.0.2.1") || strings.Contains(written, "exclude_cidrs") || !strings.Contains(written, "log_level: info") {
		t.Errorf("written config: %q", written)
	}
	if !restarted {
		t.Error("the bouncer must be restarted for the change")
	}
}

func TestBouncerExcludes_CurrentListDoesNotRestart(t *testing.T) {
	config := "deny_action: DROP\n# Privycs managed bouncer whitelist\nexclude_cidrs:\n  - \"192.0.2.1/32\"\nlog_level: info\n"
	written, restarted := bouncerSync(t, config, []WhitelistEntry{{CIDRNotation: "192.0.2.1/32"}})
	if written != "" || restarted {
		t.Errorf("nothing changed, but written=%q restarted=%v", written, restarted)
	}
}

func TestUnblock_Network(t *testing.T) {
	var got string
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if line := name + " " + strings.Join(args, " "); strings.Contains(line, "decisions delete") {
			got = line
		}
		return uc5CrowdsecOK("/usr/bin/cscli")
	})
	res := (&WebSocketAgent{}).crowdsecUnblockIP(map[string]interface{}{"ip_address": "198.51.100.0/24"})
	if !res.Success || !strings.Contains(got, "--range 198.51.100.0/24") {
		t.Errorf("success=%v error=%q command=%q", res.Success, res.Error, got)
	}
}
