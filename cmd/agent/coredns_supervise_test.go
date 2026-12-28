package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// superviseHost fakes systemd and the interface list around a real Corefile.
type superviseHost struct {
	state  string // what systemctl is-active prints
	links  string // what "ip -o addr show" prints
	starts int
	other  []string // stop, restart and reload of the unit
}

func newSuperviseHost(t *testing.T) (*superviseHost, *CoreDNSManager) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "coredns")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0600); err != nil {
		t.Fatal(err)
	}
	h := &superviseHost{state: "active"}
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		switch {
		case strings.Contains(line, "is-active"):
			return exec.Command("printf", "%s", h.state)
		case strings.Contains(line, "systemctl start"):
			h.starts++
			h.state = "active"
		case strings.Contains(line, "systemctl stop"), strings.Contains(line, "systemctl restart"), strings.Contains(line, "systemctl reload"):
			h.other = append(h.other, line)
		case strings.HasSuffix(line, "-version"):
			return exec.Command("printf", "CoreDNS-1.14.7")
		case strings.HasSuffix(line, "addr show"):
			return exec.Command("printf", "%s", h.links)
		}
		return exec.Command("true")
	}
	return h, &CoreDNSManager{configPath: filepath.Join(dir, "Corefile"), binaryPath: bin, dataDir: dir, logPath: filepath.Join(dir, "log")}
}

func (h *superviseHost) veths(names ...string) {
	h.links = ""
	for i, n := range names {
		h.links += string(rune('1'+i)) + ": " + n + "    inet6 fe80::1/64 scope link \n"
	}
}

func corefileOf(t *testing.T, m *CoreDNSManager) string {
	t.Helper()
	b, err := os.ReadFile(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSuperviseCoreDNS_BringsItBackAfterAReboot(t *testing.T) {
	for _, state := range []string{"failed", "activating"} {
		h, m := newSuperviseHost(t)
		h.veths("v0-10")
		if err := m.WriteCorefile(&CoreDNSConfig{BindMode: "internal", ConfigVersion: 1}); err != nil {
			t.Fatal(err)
		}
		h.state = state
		h.veths("v0-20", "v0-21")
		m.superviseCoreDNS(&corefileWatch{})
		c := corefileOf(t, m)
		if h.starts != 1 || strings.Contains(c, "v0-10") || !strings.Contains(c, "v0-20 v0-21") {
			t.Errorf("%s: starts=%d\n%s", state, h.starts, c)
		}
	}
}

func TestSuperviseCoreDNS_LeavesAStoppedOneAlone(t *testing.T) {
	h, m := newSuperviseHost(t)
	h.veths("v0-10")
	m.superviseCoreDNS(&corefileWatch{}) // no config received yet
	if err := m.WriteCorefile(&CoreDNSConfig{BindMode: "internal"}); err != nil {
		t.Fatal(err)
	}
	h.state = "inactive"
	h.veths("v0-20")
	m.superviseCoreDNS(&corefileWatch{})
	if h.starts != 0 || strings.Contains(corefileOf(t, m), "v0-20") {
		t.Errorf("starts=%d\n%s", h.starts, corefileOf(t, m))
	}
}

func TestSuperviseCoreDNS_WritesANewListOnceItIsComplete(t *testing.T) {
	h, m := newSuperviseHost(t)
	watch := &corefileWatch{}
	h.veths("v0-10")
	if err := m.WriteCorefile(&CoreDNSConfig{BindMode: "internal"}); err != nil {
		t.Fatal(err)
	}
	h.veths("v0-10", "v0-11")
	m.superviseCoreDNS(watch)
	h.veths("v0-10", "v0-11", "v0-12")
	m.superviseCoreDNS(watch)
	if strings.Contains(corefileOf(t, m), "v0-11") {
		t.Error("written while the list was still growing")
	}
	m.superviseCoreDNS(watch)
	if !strings.Contains(corefileOf(t, m), "v0-10 v0-11 v0-12") {
		t.Errorf("not written:\n%s", corefileOf(t, m))
	}
	if h.starts != 0 || len(h.other) != 0 {
		t.Errorf("a running CoreDNS was touched: %d %v", h.starts, h.other)
	}
}

// Container networks that come and go must not put the write off for good.
func TestSuperviseCoreDNS_WritesAListThatNeverSettles(t *testing.T) {
	h, m := newSuperviseHost(t)
	watch := &corefileWatch{}
	h.veths("v0-10")
	if err := m.WriteCorefile(&CoreDNSConfig{BindMode: "internal"}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i <= corefileMaxWait; i++ {
		if strings.Contains(corefileOf(t, m), "v0-20") {
			t.Fatalf("written at check %d already", i)
		}
		h.veths("v0-20", "v0-3"+string(rune('0'+i)))
		m.superviseCoreDNS(watch)
	}
	if !strings.Contains(corefileOf(t, m), "v0-20") {
		t.Errorf("never written:\n%s", corefileOf(t, m))
	}
	if *watch != (corefileWatch{}) {
		t.Errorf("watch not reset: %+v", *watch)
	}
}
