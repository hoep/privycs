package main

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

// =============================================================================
// SURICATA YAML EDITOR
// =============================================================================
// Targeted line-by-line edit of /etc/suricata/suricata.yaml scoped to the
// FIRST `af-packet:` block + its FIRST named interface (eth0, ens18, ...).
//
// Why line-edits, not yaml.v3 round-trip:
//   - suricata.yaml is ~1700 lines with ~70% being comments / documentation
//   - yaml.v3 Marshal strips comments, would gut the user-facing template
//   - The settings we touch (threads, ring-size, block-size) are well-defined
//     keys that appear at predictable nesting depths
//
// Scope safety:
//   - Only the FIRST af-packet block is edited (Suricata processes the first)
//   - Only the FIRST named interface (the live one) — the pcap section repeats it
//   - State machine ensures we never replace keys outside the eth0 block
//
// Idempotency:
//   - Output is byte-identical when desired values already match current YAML
//   - This lets the agent skip the suricata restart on no-op apply

// SuricataTuningParams holds the three values we manage in the af-packet block.
type SuricataTuningParams struct {
	Threads   int
	RingSize  int
	BlockSize int
}

// editor state machine
type editorState int

const (
	stateBeforeAfPacket editorState = iota // before "af-packet:" key seen
	stateInAfPacket                        // inside af-packet, before first eth0
	stateInEth0                            // inside the first eth0 block
	stateAfterEth0                         // already finished eth0, no more edits
)

// Match key lines like `    threads: auto`, `    #threads: auto`, `    threads: 6`.
// Tolerant of leading whitespace, optional comment marker, and any value.
var (
	rxThreads   = regexp.MustCompile(`^(\s*)#?\s*threads\s*:\s*\S.*$`)
	rxRingSize  = regexp.MustCompile(`^(\s*)#?\s*ring-size\s*:\s*\S.*$`)
	rxBlockSize = regexp.MustCompile(`^(\s*)#?\s*block-size\s*:\s*\S.*$`)
)

// isCaptureInterfaceLine reports whether a trimmed line names the interface
// Suricata captures on, whatever the host calls it (eth0, ens18, enp1s0). The
// "default" entry only holds fallback values for interfaces not listed.
func isCaptureInterfaceLine(trim string) bool {
	name, ok := strings.CutPrefix(trim, "- interface:")
	if !ok {
		return false
	}
	name, _, _ = strings.Cut(name, "#")
	name = strings.TrimSpace(name)
	return name != "" && name != "default"
}

// ApplyTuningToYAML edits the content (string of suricata.yaml) and returns
// the new content with threads/ring-size/block-size set in the af-packet eth0
// block. Lines outside the scope are passed through byte-identically.
//
// If a target key is not present in the eth0 block at all, it is INSERTED
// on a fresh line right after the `cluster-type:` line (which is reliably
// the first non-comment key in every distribution's default suricata.yaml).
//
// Returns (newContent, changed, error). `changed` is false when the input
// already matches the desired state (idempotent no-op).
func ApplyTuningToYAML(content string, params SuricataTuningParams) (string, bool, error) {
	if params.Threads < 1 {
		return "", false, fmt.Errorf("invalid threads: %d", params.Threads)
	}

	var out strings.Builder
	out.Grow(len(content) + 256)

	state := stateBeforeAfPacket
	insertedThreads := false
	insertedRing := false
	insertedBlock := false
	eth0Indent := "    " // fallback, refined when we see the actual indent

	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024) // suricata.yaml lines can be long

	for scanner.Scan() {
		line := scanner.Text()

		switch state {
		case stateBeforeAfPacket:
			if strings.HasPrefix(line, "af-packet:") {
				state = stateInAfPacket
			}
			out.WriteString(line)
			out.WriteByte('\n')

		case stateInAfPacket:
			// Look for the first named interface at any indent
			trim := strings.TrimSpace(line)
			if isCaptureInterfaceLine(trim) {
				state = stateInEth0
				// Derive sub-key indent: the line is "  - interface: ...",
				// nested keys use the column of `interface:` (2 spaces further).
				dashIdx := strings.Index(line, "-")
				if dashIdx >= 0 {
					eth0Indent = strings.Repeat(" ", dashIdx+2)
				}
				out.WriteString(line)
				out.WriteByte('\n')
				continue
			}
			// Also detect block exit: a new top-level key terminates af-packet
			if len(line) > 0 && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "af-packet:") {
				state = stateAfterEth0
			}
			out.WriteString(line)
			out.WriteByte('\n')

		case stateInEth0:
			// Detect exit from eth0 block:
			//   - another "- interface:" at the same dash-indent → next interface
			//   - a top-level key (no indent)
			trim := strings.TrimSpace(line)
			isDashInterface := strings.HasPrefix(trim, "- interface:")
			isTopLevel := len(line) > 0 && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#")
			if isDashInterface || isTopLevel {
				// Insert any missing keys BEFORE emitting the line that ends the block
				if !insertedThreads {
					fmt.Fprintf(&out, "%sthreads: %d\n", eth0Indent, params.Threads)
					insertedThreads = true
				}
				if !insertedRing {
					fmt.Fprintf(&out, "%sring-size: %d\n", eth0Indent, params.RingSize)
					insertedRing = true
				}
				if !insertedBlock {
					fmt.Fprintf(&out, "%sblock-size: %d\n", eth0Indent, params.BlockSize)
					insertedBlock = true
				}
				state = stateAfterEth0
				out.WriteString(line)
				out.WriteByte('\n')
				continue
			}

			// Try to replace existing key lines (commented or not)
			if rxThreads.MatchString(line) && !insertedThreads {
				m := rxThreads.FindStringSubmatch(line)
				fmt.Fprintf(&out, "%sthreads: %d\n", m[1], params.Threads)
				insertedThreads = true
				continue
			}
			if rxRingSize.MatchString(line) && !insertedRing {
				m := rxRingSize.FindStringSubmatch(line)
				fmt.Fprintf(&out, "%sring-size: %d\n", m[1], params.RingSize)
				insertedRing = true
				continue
			}
			if rxBlockSize.MatchString(line) && !insertedBlock {
				m := rxBlockSize.FindStringSubmatch(line)
				fmt.Fprintf(&out, "%sblock-size: %d\n", m[1], params.BlockSize)
				insertedBlock = true
				continue
			}

			// Default: pass through
			out.WriteString(line)
			out.WriteByte('\n')

		case stateAfterEth0:
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}

	if err := scanner.Err(); err != nil {
		return "", false, fmt.Errorf("scan suricata.yaml: %w", err)
	}

	// Edge case: file ended while still inside eth0 block — append any missing inserts
	if state == stateInEth0 {
		if !insertedThreads {
			fmt.Fprintf(&out, "%sthreads: %d\n", eth0Indent, params.Threads)
		}
		if !insertedRing {
			fmt.Fprintf(&out, "%sring-size: %d\n", eth0Indent, params.RingSize)
		}
		if !insertedBlock {
			fmt.Fprintf(&out, "%sblock-size: %d\n", eth0Indent, params.BlockSize)
		}
	}

	newContent := out.String()
	// Preserve absence of trailing newline if original didn't have one
	if !strings.HasSuffix(content, "\n") && strings.HasSuffix(newContent, "\n") {
		newContent = strings.TrimSuffix(newContent, "\n")
	}

	return newContent, newContent != content, nil
}

// ParseCurrentTuningFromYAML extracts the currently-active threads/ring-size/block-size
// from the af-packet eth0 block. Returns zero-valued params if a key is absent or commented.
// Used for idempotency check + audit reporting.
func ParseCurrentTuningFromYAML(content string) SuricataTuningParams {
	var p SuricataTuningParams
	state := stateBeforeAfPacket
	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	keyRx := regexp.MustCompile(`^\s*(threads|ring-size|block-size)\s*:\s*(\S+)\s*(?:#.*)?$`)

	for scanner.Scan() {
		line := scanner.Text()
		switch state {
		case stateBeforeAfPacket:
			if strings.HasPrefix(line, "af-packet:") {
				state = stateInAfPacket
			}
		case stateInAfPacket:
			trim := strings.TrimSpace(line)
			if isCaptureInterfaceLine(trim) {
				state = stateInEth0
			} else if len(line) > 0 && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "af-packet:") {
				return p
			}
		case stateInEth0:
			trim := strings.TrimSpace(line)
			if strings.HasPrefix(trim, "- interface:") || (len(line) > 0 && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#")) {
				return p
			}
			if m := keyRx.FindStringSubmatch(line); m != nil {
				val := 0
				_, _ = fmt.Sscanf(m[2], "%d", &val)
				switch m[1] {
				case "threads":
					if p.Threads == 0 {
						p.Threads = val
					}
				case "ring-size":
					if p.RingSize == 0 {
						p.RingSize = val
					}
				case "block-size":
					if p.BlockSize == 0 {
						p.BlockSize = val
					}
				}
			}
		}
	}
	return p
}
