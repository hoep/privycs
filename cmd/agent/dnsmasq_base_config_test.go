package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// On 2026-07-13 agent-privycs-edge2 served REFUSED for every domain outside the
// privycs server=/domain/... lists: /etc/dnsmasq.d/00-privycs-base.conf was gone, so
// dnsmasq had no default upstream and no "no-resolv", and fell back to the resolv-file
// Debian starts it with (-r /run/dnsmasq/resolv.conf) -- which resolvconf never wrote.
// dnsmasq still reported "active" and listened on :53, so nothing flagged it. Shielded
// clients resolved nothing, so they sent no traffic at all and the tunnel looked dead.
//
// The base config was only ever written by installDnsmasq(), which runs solely when the
// dnsmasq BINARY is missing. These tests pin the repair path that now re-asserts it.

func TestDnsmasqHasDefaultUpstream(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   bool
	}{
		{
			name:   "empty config has no upstream",
			config: "",
			want:   false,
		},
		{
			name: "domain-scoped servers alone are NOT a default upstream",
			// This was edge2's exact state: hundreds of server=/domain/ip lines
			// (blocklists, split-DNS, domain routing) and not one default upstream.
			config: "server=/netflix.com/8.8.8.8\n" +
				"server=/privycs.vpn/127.0.0.1#5353\n" +
				"server=/orf.at/8.8.8.8\n",
			want: false,
		},
		{
			name:   "a bare server= line is a default upstream",
			config: "server=10.100.10.8\nserver=10.100.11.8\n",
			want:   true,
		},
		{
			name: "a default upstream still counts among domain-scoped ones",
			config: "server=/netflix.com/8.8.8.8\n" +
				"server=10.100.10.8\n",
			want: true,
		},
		{
			name:   "server= with an empty value is not an upstream",
			config: "server=\n",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dnsmasqHasDefaultUpstream(tt.config); got != tt.want {
				t.Errorf("dnsmasqHasDefaultUpstream() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildDnsmasqBaseConfigCarriesUpstreamsAndNoResolv(t *testing.T) {
	config := buildDnsmasqBaseConfig([]string{"10.100.10.8", "10.100.11.8"})

	if !dnsmasqHasDefaultUpstream(config) {
		t.Error("generated base config has no default upstream")
	}
	for _, want := range []string{"server=10.100.10.8", "server=10.100.11.8", "no-resolv"} {
		if !strings.Contains(config, want) {
			t.Errorf("generated base config is missing %q", want)
		}
	}
}

func TestEnsureDnsmasqBaseConfigRestoresMissingUpstream(t *testing.T) {
	origRead, origWrite, origExec := readFileWithSudo, writeFileWithSudo, execCommand
	t.Cleanup(func() {
		readFileWithSudo, writeFileWithSudo, execCommand = origRead, origWrite, origExec
	})

	tests := []struct {
		name        string
		existing    string
		readErr     error
		wantRepair  bool
		wantRestart bool
	}{
		{
			name:        "missing file is restored",
			readErr:     os.ErrNotExist,
			wantRepair:  true,
			wantRestart: true,
		},
		{
			name:        "file without a default upstream is restored",
			existing:    "server=/netflix.com/8.8.8.8\nbind-dynamic\n",
			wantRepair:  true,
			wantRestart: true,
		},
		{
			name:        "healthy file is left alone -- no rewrite, no restart loop",
			existing:    "server=10.100.10.8\nno-resolv\n",
			wantRepair:  false,
			wantRestart: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var written []byte
			var restarted bool

			readFileWithSudo = func(string) ([]byte, error) {
				if tt.readErr != nil {
					return nil, tt.readErr
				}
				return []byte(tt.existing), nil
			}
			writeFileWithSudo = func(_ string, data []byte, _ os.FileMode) error {
				written = data
				return nil
			}
			execCommand = func(name string, args ...string) *exec.Cmd {
				if name == "systemctl" && len(args) > 0 && args[0] == "restart" {
					restarted = true
				}
				return exec.Command("true")
			}

			w := &WebSocketAgent{}
			if err := w.ensureDnsmasqBaseConfig(); err != nil {
				t.Fatalf("ensureDnsmasqBaseConfig() error = %v", err)
			}

			if gotRepair := written != nil; gotRepair != tt.wantRepair {
				t.Errorf("config rewritten = %v, want %v", gotRepair, tt.wantRepair)
			}
			if restarted != tt.wantRestart {
				t.Errorf("dnsmasq restarted = %v, want %v", restarted, tt.wantRestart)
			}
			if tt.wantRepair && !dnsmasqHasDefaultUpstream(string(written)) {
				t.Error("repaired config still has no default upstream")
			}
		})
	}
}
