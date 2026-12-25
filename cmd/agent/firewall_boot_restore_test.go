package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const firewallCopyExample = `*filter
:INPUT ACCEPT [0:0]
:FORWARD ACCEPT [0:0]
:DOCKER - [0:0]
:PRIVYCS-ACCESS - [0:0]
-A INPUT -s 10.0.0.0/8 -p udp -m udp --dport 53 -j ACCEPT
-A INPUT -p udp -m udp --dport 53 -j DROP
-A INPUT -p tcp -m tcp --dport 22 -j ACCEPT
-A INPUT -m set --match-set crowdsec-blacklists src -j DROP
-A FORWARD -m comment --comment privycs-posture-block -j DROP
-A FORWARD -j PRIVYCS-ACCESS
-A FORWARD -i wg0 -j ACCEPT
-A FORWARD -j DOCKER
-A DOCKER -i docker0 -j ACCEPT
-A PRIVYCS-ACCESS -s 10.8.0.2/32 -j DROP
COMMIT
`

func TestMergeFilterTables(t *testing.T) {
	live := `*filter
:INPUT ACCEPT [1:2]
:FORWARD ACCEPT [1:2]
-A INPUT -i lo -j ACCEPT
-A FORWARD -i wg0 -j ACCEPT
-A FORWARD -i wg0 -j ACCEPT
COMMIT
`
	got, sets, count := mergeFilterTables(firewallCopyExample, live)
	want := `*filter
:PRIVYCS-ACCESS - [0:0]
-F INPUT
-A INPUT -s 10.0.0.0/8 -p udp -m udp --dport 53 -j ACCEPT
-A INPUT -p udp -m udp --dport 53 -j DROP
-A INPUT -m set --match-set crowdsec-blacklists src -j DROP
-A INPUT -i lo -j ACCEPT
-F FORWARD
-A FORWARD -m comment --comment privycs-posture-block -j DROP
-A FORWARD -j PRIVYCS-ACCESS
-A FORWARD -i wg0 -j ACCEPT
-A FORWARD -i wg0 -j ACCEPT
-A PRIVYCS-ACCESS -s 10.8.0.2/32 -j DROP
COMMIT
`
	if got != want {
		t.Errorf("got:\n%s", got)
	}
	if count != 6 || len(sets) != 1 || !sets["crowdsec-blacklists"] {
		t.Errorf("count %d, sets %v", count, sets)
	}
	if _, _, count := mergeFilterTables(firewallCopyExample, firewallCopyExample); count != 0 {
		t.Errorf("%d rules restored although all are there", count)
	}
}

type firewallBench struct {
	dir, live, sets, state string
	failRestore            bool
	calls                  []string
}

func newFirewallBench(t *testing.T) *firewallBench {
	t.Helper()
	b := &firewallBench{dir: t.TempDir(), live: "*filter\n:INPUT ACCEPT [0:0]\n:FORWARD ACCEPT [0:0]\nCOMMIT\n", state: "running"}
	oldDir, oldOn, oldUnits, oldMark := firewallCopyDir, firewallCopyEnabled, hostFirewallRestoreUnits, firewallRestoredMark
	t.Cleanup(func() {
		firewallCopyDir, firewallCopyEnabled, hostFirewallRestoreUnits, firewallRestoredMark = oldDir, oldOn, oldUnits, oldMark
	})
	firewallRestoredMark = filepath.Join(b.dir, "restored")
	firewallCopyDir = filepath.Join(b.dir, "copy")
	firewallCopyEnabled = true
	hostFirewallRestoreUnits = []string{filepath.Join(b.dir, "unit")}
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		b.calls = append(b.calls, line)
		switch name {
		case "iptables-save", "ip6tables-save":
			return uc2CrowdsecFakeCmd(b.live)
		case "iptables-restore", "ip6tables-restore":
			if b.failRestore {
				return exec.Command("false")
			}
			return exec.Command("tee", filepath.Join(b.dir, name))
		case "systemctl":
			return uc2CrowdsecFakeCmd(b.state)
		case "ipset":
			switch args[0] {
			case "save":
				return uc2CrowdsecFakeCmd(b.sets)
			case "restore":
				return exec.Command("tee", filepath.Join(b.dir, "ipset-restore"))
			}
			return uc2CrowdsecFakeCmd("")
		case "tee", "mv", "touch", "install":
			if !strings.HasPrefix(args[len(args)-1], b.dir) {
				t.Fatalf("command outside the sandbox: %s", line)
			}
			return exec.Command(name, args...)
		}
		t.Fatalf("unexpected command: %s", line)
		return nil
	})
	return b
}

func (b *firewallBench) read(name string) string {
	data, _ := os.ReadFile(filepath.Join(b.dir, name))
	return string(data)
}

// booted is a host that has just booted and has a copy of the last run.
func (b *firewallBench) booted() {
	b.live, b.sets = firewallCopyExample, "create crowdsec-blacklists hash:ip timeout 0\nadd crowdsec-blacklists 192.0.2.1\ncreate dr-1 hash:ip\n"
	saveFirewallCopy()
	b.live = "*filter\n:INPUT ACCEPT [0:0]\n:FORWARD ACCEPT [0:0]\nCOMMIT\n"
	b.calls = nil
}

func TestFirewallRestoredOncePerBoot(t *testing.T) {
	b := newFirewallBench(t)
	b.booted()

	restoreFirewallAfterBoot()
	if got := b.read("iptables-restore"); !strings.Contains(got, "-A PRIVYCS-ACCESS -s 10.8.0.2/32 -j DROP") {
		t.Fatalf("got:\n%s", got)
	}
	if got := b.read("ip6tables-restore"); got == "" {
		t.Fatal("IPv6 not restored")
	}
	if got := b.read("ipset-restore"); got != "create crowdsec-blacklists hash:ip timeout 0\nadd crowdsec-blacklists 192.0.2.1\n" {
		t.Fatalf("got:\n%s", got)
	}
	// The gateway has removed the rules; the agent starts again.
	b.calls = nil
	restoreFirewallAfterBoot()
	if len(b.calls) != 0 {
		t.Fatalf("restored twice: %v", b.calls)
	}
}

func TestFirewallNotRestored(t *testing.T) {
	t.Run("agent starts again", func(t *testing.T) {
		b := newFirewallBench(t)
		restoreFirewallAfterBoot() // nothing saved yet
		b.booted()
		restoreFirewallAfterBoot()
		if len(b.calls) != 0 {
			t.Fatalf("got %v", b.calls)
		}
	})
	t.Run("host does it", func(t *testing.T) {
		b := newFirewallBench(t)
		b.booted()
		if err := os.WriteFile(hostFirewallRestoreUnits[0], nil, 0o600); err != nil {
			t.Fatal(err)
		}
		restoreFirewallAfterBoot()
		saveFirewallCopy()
		if len(b.calls) != 0 {
			t.Fatalf("got %v", b.calls)
		}
	})
	t.Run("failed, tried again at the next start", func(t *testing.T) {
		b := newFirewallBench(t)
		b.booted()
		b.failRestore = true
		restoreFirewallAfterBoot()
		saveFirewallCopy() // the gateway is still out of reach
		b.failRestore = false
		restoreFirewallAfterBoot()
		if b.read("iptables-restore") == "" {
			t.Fatal("not tried again")
		}
	})
}

func TestSaveFirewallCopy(t *testing.T) {
	b := newFirewallBench(t)
	b.live = "# Generated\n*filter\n:INPUT ACCEPT [12:34]\nCOMMIT\n# Completed\n"
	saveFirewallCopy()
	if got := b.read("copy/filter.v4"); got != "*filter\n:INPUT ACCEPT [0:0]\nCOMMIT\n" {
		t.Fatalf("got:\n%s", got)
	}
	if info, err := os.Stat(firewallCopyDir); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("directory: %v %v", info, err)
	}
	b.calls = nil
	b.live = strings.Replace(b.live, "12:34", "56:78", 1)
	saveFirewallCopy()
	for _, call := range b.calls {
		if strings.HasPrefix(call, "tee") || strings.HasPrefix(call, "ipset") {
			t.Fatalf("written although nothing changed: %s", call)
		}
	}
	// The interfaces go down one by one and take their rules with them.
	b.state = "stopping"
	b.live = "*filter\nCOMMIT\n"
	saveFirewallCopy()
	if got := b.read("copy/filter.v4"); !strings.Contains(got, "INPUT") {
		t.Fatal("copy of a host that shuts down")
	}
}
