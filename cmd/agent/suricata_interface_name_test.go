package main

import (
	"strings"
	"testing"
)

// Hosts name their interface ens18 or enp1s0 as often as eth0; the tuning has
// to reach the interface Suricata captures on, not only one called eth0.
func TestTuningAppliesToAnyInterfaceName(t *testing.T) {
	const yaml = `af-packet:
  - interface: %IF%
    #threads: auto
    cluster-id: 99
  - interface: default
    #threads: auto
pcap:
  - interface: %IF%
    #threads: auto
`
	for _, name := range []string{"eth0", "ens18", "enp1s0"} {
		in := strings.ReplaceAll(yaml, "%IF%", name)
		out, changed, err := ApplyTuningToYAML(in, SuricataTuningParams{Threads: 3, RingSize: 2048, BlockSize: 65536})
		if err != nil || !changed {
			t.Fatalf("%s: changed=%v err=%v", name, changed, err)
		}
		if got := ParseCurrentTuningFromYAML(out); got.Threads != 3 || got.RingSize != 2048 || got.BlockSize != 65536 {
			t.Errorf("%s: tuning read back as %+v", name, got)
		}
		if strings.Count(out, "threads: 3") != 1 {
			t.Errorf("%s: tuning must touch one interface only:\n%s", name, out)
		}
	}
}

func TestIsCaptureInterfaceLine(t *testing.T) {
	for line, want := range map[string]bool{
		"- interface: eth0": true, "- interface: ens18 # uplink": true,
		"- interface: default": false, "- interface:": false, "#- interface: eth1": false, "threads: 2": false,
	} {
		if got := isCaptureInterfaceLine(line); got != want {
			t.Errorf("%q: got %v, want %v", line, got, want)
		}
	}
}

func TestSuricataBinaryPathIsAbsolute(t *testing.T) {
	if p := suricataBinaryPath(); !strings.HasPrefix(p, "/") || !strings.HasSuffix(p, "/suricata") {
		t.Errorf("systemd needs an absolute path, got %q", p)
	}
}
