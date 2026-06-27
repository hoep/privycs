package main

import (
	"strings"
	"testing"
)

// agent_pure_helpers7_test.go -- SEVENTH batch of pure-function unit tests for the
// cmd/agent package (package main). Covers input->output helpers only: parsers,
// text editors, and config builders. No exec, no os.Exit, no goroutines, no DB/HTTP,
// no sudo file reads. All names use the ph7/Ph7 prefix to avoid collisions with the
// prior batches.

// ----------------------------------------------------------------------------
// suricata_tuning_manager.go: parseCpuList
// ----------------------------------------------------------------------------

func TestPh7ParseCpuList(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"single", "0", 1},
		{"single_high", "7", 1},
		{"comma_list", "0,3,7,8", 4},
		{"range", "0-2", 3},
		{"range_full", "0-15", 16},
		{"mixed", "0-2,5-7", 6},
		{"trailing_comma", "0,1,", 2},
		{"spaces", " 0 , 1 ", 2},
		{"inverted_range_ignored", "5-2", 0},
		{"non_numeric_ignored", "a,b", 0},
		{"non_numeric_range_ignored", "x-y", 0},
		{"single_element_range", "4-4", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := parseCpuList(c.in); got != c.want {
				t.Errorf("parseCpuList(%q) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// suricata_stream_suppression.go: stripBetweenMarkers
// ----------------------------------------------------------------------------

func TestPh7StripBetweenMarkers(t *testing.T) {
	const begin = "# BEGIN"
	const end = "# END"

	cases := []struct {
		name  string
		in    string
		begin string
		end   string
		want  string
	}{
		{
			name:  "no_begin_returns_unchanged",
			in:    "alpha\nbeta\n",
			begin: begin,
			end:   end,
			want:  "alpha\nbeta\n",
		},
		{
			name:  "begin_without_end_truncates_at_begin",
			in:    "keep\n# BEGIN\nblock\nmore",
			begin: begin,
			end:   end,
			want:  "keep\n",
		},
		{
			name:  "end_before_begin_truncates_at_begin",
			in:    "# END\nkeep\n# BEGIN\ntail",
			begin: begin,
			end:   end,
			// strings.Index(end) < strings.Index(begin) -> returns s[:bi]
			want: "# END\nkeep\n",
		},
		{
			name:  "removes_block_between_markers",
			in:    "head\n# BEGIN\ndrop me\n# END\ntail",
			begin: begin,
			end:   end,
			want:  "head\n\ntail",
		},
		{
			name:  "empty_input",
			in:    "",
			begin: begin,
			end:   end,
			want:  "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := stripBetweenMarkers(c.in, c.begin, c.end); got != c.want {
				t.Errorf("stripBetweenMarkers(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// suricata_yaml_editor.go: ApplyTuningToYAML
// ----------------------------------------------------------------------------

func TestPh7ApplyTuningToYAMLInvalidThreads(t *testing.T) {
	_, changed, err := ApplyTuningToYAML("af-packet:\n", SuricataTuningParams{Threads: 0})
	if err == nil {
		t.Fatal("expected error for threads < 1")
	}
	if changed {
		t.Error("changed should be false on error")
	}
}

func TestPh7ApplyTuningToYAMLReplacesExistingKeys(t *testing.T) {
	in := strings.Join([]string{
		"%YAML 1.1",
		"---",
		"af-packet:",
		"  - interface: eth0",
		"    cluster-id: 99",
		"    cluster-type: cluster_flow",
		"    threads: auto",
		"    ring-size: 2048",
		"    block-size: 32768",
		"  - interface: default",
		"    threads: auto",
	}, "\n") + "\n"

	out, changed, err := ApplyTuningToYAML(in, SuricataTuningParams{Threads: 4, RingSize: 4096, BlockSize: 65536})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !changed {
		t.Fatal("expected changed=true")
	}
	if !strings.Contains(out, "    threads: 4\n") {
		t.Errorf("expected replaced threads line, got:\n%s", out)
	}
	if !strings.Contains(out, "    ring-size: 4096\n") {
		t.Errorf("expected replaced ring-size line, got:\n%s", out)
	}
	if !strings.Contains(out, "    block-size: 65536\n") {
		t.Errorf("expected replaced block-size line, got:\n%s", out)
	}
	// The second interface (default) must be untouched: it still has "threads: auto".
	if !strings.Contains(out, "  - interface: default\n    threads: auto") {
		t.Errorf("default interface block was modified, got:\n%s", out)
	}
	// cluster-id outside our managed keys must be preserved byte-faithfully.
	if !strings.Contains(out, "    cluster-id: 99\n") {
		t.Errorf("unrelated key cluster-id was lost, got:\n%s", out)
	}
}

func TestPh7ApplyTuningToYAMLIdempotentNoOp(t *testing.T) {
	// Input already matches the desired params -> changed must be false and
	// output byte-identical.
	in := strings.Join([]string{
		"af-packet:",
		"  - interface: eth0",
		"    cluster-type: cluster_flow",
		"    threads: 2",
		"    ring-size: 1024",
		"    block-size: 4096",
		"  - interface: default",
	}, "\n") + "\n"

	out, changed, err := ApplyTuningToYAML(in, SuricataTuningParams{Threads: 2, RingSize: 1024, BlockSize: 4096})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if changed {
		t.Errorf("expected no change for matching params, but changed=true. out:\n%s", out)
	}
	if out != in {
		t.Errorf("expected byte-identical output.\n got: %q\nwant: %q", out, in)
	}
}

func TestPh7ApplyTuningToYAMLInsertsMissingKeys(t *testing.T) {
	// eth0 block lacks threads/ring-size/block-size: they get inserted before the
	// next "- interface:" boundary.
	in := strings.Join([]string{
		"af-packet:",
		"  - interface: eth0",
		"    cluster-id: 1",
		"    cluster-type: cluster_flow",
		"  - interface: default",
	}, "\n") + "\n"

	out, changed, err := ApplyTuningToYAML(in, SuricataTuningParams{Threads: 8, RingSize: 8192, BlockSize: 131072})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !changed {
		t.Fatal("expected changed=true when keys are inserted")
	}
	// Inserted keys use the eth0 sub-key indent (4 spaces here).
	for _, want := range []string{"    threads: 8\n", "    ring-size: 8192\n", "    block-size: 131072\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected inserted line %q, got:\n%s", want, out)
		}
	}
	// They must be inserted before the "default" interface starts.
	idxThreads := strings.Index(out, "threads: 8")
	idxDefault := strings.Index(out, "- interface: default")
	if idxThreads < 0 || idxDefault < 0 || idxThreads > idxDefault {
		t.Errorf("inserted keys not before default interface. out:\n%s", out)
	}
}

func TestPh7ApplyTuningToYAMLNoAfPacketUnchanged(t *testing.T) {
	in := "outputs:\n  - eve-log:\n      enabled: yes\n"
	out, changed, err := ApplyTuningToYAML(in, SuricataTuningParams{Threads: 4, RingSize: 1, BlockSize: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if changed {
		t.Error("expected no change when there is no af-packet block")
	}
	if out != in {
		t.Errorf("output should be byte-identical, got %q", out)
	}
}

func TestPh7ApplyTuningToYAMLPreservesNoTrailingNewline(t *testing.T) {
	// Original has no trailing newline; output must also lack one.
	in := "af-packet:\n  - interface: eth0\n    cluster-type: cluster_flow\n    threads: auto"
	out, _, err := ApplyTuningToYAML(in, SuricataTuningParams{Threads: 3, RingSize: 2048, BlockSize: 8192})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.HasSuffix(out, "\n") {
		t.Errorf("output should not end with newline when input did not, got %q", out)
	}
}

// ----------------------------------------------------------------------------
// suricata_yaml_editor.go: ParseCurrentTuningFromYAML
// ----------------------------------------------------------------------------

func TestPh7ParseCurrentTuningFromYAMLRoundTrip(t *testing.T) {
	in := strings.Join([]string{
		"af-packet:",
		"  - interface: eth0",
		"    cluster-type: cluster_flow",
		"    threads: 6",
		"    ring-size: 4096",
		"    block-size: 16384",
		"  - interface: default",
		"    threads: 1",
	}, "\n") + "\n"

	p := ParseCurrentTuningFromYAML(in)
	if p.Threads != 6 || p.RingSize != 4096 || p.BlockSize != 16384 {
		t.Errorf("parsed = %+v, want {6 4096 16384}", p)
	}
}

func TestPh7ParseCurrentTuningFromYAMLCommentedAndAbsent(t *testing.T) {
	// Commented threads line is NOT matched by the strict parser regex, so the
	// value stays zero. ring-size/block-size absent -> zero.
	in := strings.Join([]string{
		"af-packet:",
		"  - interface: eth0",
		"    cluster-type: cluster_flow",
		"    #threads: auto",
	}, "\n") + "\n"

	p := ParseCurrentTuningFromYAML(in)
	if p.Threads != 0 || p.RingSize != 0 || p.BlockSize != 0 {
		t.Errorf("parsed = %+v, want all-zero for commented/absent keys", p)
	}
}

func TestPh7ParseCurrentTuningFromYAMLNoAfPacket(t *testing.T) {
	p := ParseCurrentTuningFromYAML("threads: 9\nring-size: 9\n")
	if p.Threads != 0 || p.RingSize != 0 || p.BlockSize != 0 {
		t.Errorf("parsed = %+v, want all-zero when no af-packet block", p)
	}
}

// ----------------------------------------------------------------------------
// overlay_endpoint_routes.go: extractEndpointIPFromConfig / isIPAddress
// ----------------------------------------------------------------------------

func TestPh7IsIPAddress(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"1.2.3.4", true},
		{"255.255.255.255", true},
		{"10.0.0.1", true},
		{"1.2.3", false},       // only 3 octets
		{"1.2.3.4.5", false},   // 5 octets
		{"1.2.3.", false},      // empty last part
		{"a.b.c.d", false},     // non-numeric
		{"1.2.3.x", false},     // mixed
		{"example.com", false}, // hostname
		{"", false},
	}
	for _, c := range cases {
		if got := isIPAddress(c.in); got != c.want {
			t.Errorf("isIPAddress(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestPh7ExtractEndpointIPFromConfig(t *testing.T) {
	t.Run("ipv4_endpoint", func(t *testing.T) {
		cfg := "[Peer]\nEndpoint = 203.0.113.7:51820\n"
		if got := extractEndpointIPFromConfig(cfg); got != "203.0.113.7" {
			t.Errorf("got %q, want 203.0.113.7", got)
		}
	})
	t.Run("hostname_endpoint_returns_empty", func(t *testing.T) {
		cfg := "[Peer]\nEndpoint = vpn.example.com:51820\n"
		if got := extractEndpointIPFromConfig(cfg); got != "" {
			t.Errorf("got %q, want empty for hostname", got)
		}
	})
	t.Run("no_endpoint_returns_empty", func(t *testing.T) {
		cfg := "[Interface]\nPrivateKey = abc\n"
		if got := extractEndpointIPFromConfig(cfg); got != "" {
			t.Errorf("got %q, want empty when no Endpoint", got)
		}
	})
}

// ----------------------------------------------------------------------------
// overlay_endpoint_routes.go: AddEndpointRouteToConfig
// ----------------------------------------------------------------------------

func TestPh7AddEndpointRouteToConfig(t *testing.T) {
	t.Run("hostname_endpoint_returns_unchanged", func(t *testing.T) {
		cfg := "[Interface]\nTable = off\n[Peer]\nEndpoint = host.example.com:51820\n"
		if got := AddEndpointRouteToConfig(cfg, 5, "peer5", "10.200.220.128/28"); got != cfg {
			t.Errorf("expected unchanged config for hostname endpoint, got:\n%s", got)
		}
	})

	t.Run("inserts_postup_after_table_off_and_predown_before_peer", func(t *testing.T) {
		cfg := strings.Join([]string{
			"[Interface]",
			"Address = 10.8.0.2/32",
			"Table = off",
			"[Peer]",
			"Endpoint = 198.51.100.10:51820",
		}, "\n") + "\n"

		// vethSubnet 10.200.220.128/28 -> gateway IP = .129 (network+1).
		got := AddEndpointRouteToConfig(cfg, 7, "peer7", "10.200.220.128/28")

		wantPostUp := "PostUp = ip route add 198.51.100.10 via 10.200.220.129 dev v1-7 2>/dev/null || true"
		wantPreDown := "PreDown = ip route del 198.51.100.10 2>/dev/null || true"
		if !strings.Contains(got, wantPostUp) {
			t.Errorf("missing PostUp line %q in:\n%s", wantPostUp, got)
		}
		if !strings.Contains(got, wantPreDown) {
			t.Errorf("missing PreDown line %q in:\n%s", wantPreDown, got)
		}
		// PostUp must appear right after the "Table = off" line.
		idxTable := strings.Index(got, "Table = off")
		idxPostUp := strings.Index(got, wantPostUp)
		idxPeer := strings.Index(got, "[Peer]")
		if !(idxTable < idxPostUp && idxPostUp < idxPeer) {
			t.Errorf("PostUp not placed between Table=off and [Peer]. out:\n%s", got)
		}
		// PreDown must be inserted before the [Peer] section.
		idxPreDown := strings.Index(got, wantPreDown)
		if !(idxPreDown < idxPeer) {
			t.Errorf("PreDown not before [Peer]. out:\n%s", got)
		}
	})

	t.Run("already_present_route_returns_unchanged", func(t *testing.T) {
		cfg := strings.Join([]string{
			"[Interface]",
			"Table = off",
			"PostUp = ip route add 198.51.100.10 via 10.200.220.129 dev v1-7 2>/dev/null || true",
			"[Peer]",
			"Endpoint = 198.51.100.10:51820",
		}, "\n") + "\n"
		if got := AddEndpointRouteToConfig(cfg, 7, "peer7", "10.200.220.128/28"); got != cfg {
			t.Errorf("expected unchanged config when route already present, got:\n%s", got)
		}
	})

	t.Run("reorders_existing_predown_before_peer", func(t *testing.T) {
		cfg := strings.Join([]string{
			"[Interface]",
			"Table = off",
			"PreDown = echo existing",
			"[Peer]",
			"Endpoint = 198.51.100.10:51820",
		}, "\n") + "\n"

		got := AddEndpointRouteToConfig(cfg, 7, "peer7", "10.200.220.128/28")
		// Our endpoint PreDown is emitted first, then the collected existing PreDown,
		// both before [Peer].
		idxEndpointPreDown := strings.Index(got, "PreDown = ip route del 198.51.100.10")
		idxExisting := strings.Index(got, "PreDown = echo existing")
		idxPeer := strings.Index(got, "[Peer]")
		if idxEndpointPreDown < 0 || idxExisting < 0 {
			t.Fatalf("missing a PreDown line. out:\n%s", got)
		}
		if !(idxEndpointPreDown < idxExisting && idxExisting < idxPeer) {
			t.Errorf("PreDown ordering wrong (endpoint then existing, before peer). out:\n%s", got)
		}
	})
}
