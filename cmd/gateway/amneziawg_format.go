package main

import (
	"fmt"
	"strings"
)

// FormatAWGFields renders the AmneziaWG-specific lines that belong inside
// the [Interface] block of a wg-quick / awg-quick configuration file. The
// caller is responsible for emitting [Interface] / [Peer] section headers
// and the standard WireGuard fields (PrivateKey, Address, ListenPort,
// DNS, MTU, etc.); this helper appends ONLY the AWG extensions.
//
// Field order matches the AmneziaWG documentation (Junk → Padding →
// Headers → Mimicry) so a hand-edited or diff-reviewed config is
// predictable across deployments.
//
// Zero / empty fields are deliberately omitted rather than emitted as
// "Jc = 0". The AWG userspace tool treats an absent field as "fall back
// to the AWG-default behaviour for that dimension"; an explicit zero
// instead actively disables that obfuscation step. For the Privycs use
// case (operator wants either AWG or vanilla-WG), the fall-back semantics
// are what we want — never emit a line that turns off a feature the
// operator did not deliberately turn off.
//
// The trailing newline after each emitted line keeps the helper composable
// with strings.Builder concatenation in the higher-level config renderer.
//
// Example output for cfg{Jc:7, Jmin:16, Jmax:80, S1:24, H1:1234567890}:
//
//	Jc = 7
//	Jmin = 16
//	Jmax = 80
//	S1 = 24
//	H1 = 1234567890
//
// (S2-S4, H2-H4, I1-I5 are skipped because they are zero/empty.)
func FormatAWGFields(cfg AWGObfuscationConfig) string {
	var b strings.Builder

	// Junk packets — Jc/Jmin/Jmax. These are the only fields that may
	// also appear per-peer (see MergeObfuscation in amneziawg_types.go).
	if cfg.Jc > 0 {
		fmt.Fprintf(&b, "Jc = %d\n", cfg.Jc)
	}
	if cfg.Jmin > 0 {
		fmt.Fprintf(&b, "Jmin = %d\n", cfg.Jmin)
	}
	if cfg.Jmax > 0 {
		fmt.Fprintf(&b, "Jmax = %d\n", cfg.Jmax)
	}

	// Padding — random bytes appended to message types. Tunnel-wide.
	if cfg.S1 > 0 {
		fmt.Fprintf(&b, "S1 = %d\n", cfg.S1)
	}
	if cfg.S2 > 0 {
		fmt.Fprintf(&b, "S2 = %d\n", cfg.S2)
	}
	if cfg.S3 > 0 {
		fmt.Fprintf(&b, "S3 = %d\n", cfg.S3)
	}
	if cfg.S4 > 0 {
		fmt.Fprintf(&b, "S4 = %d\n", cfg.S4)
	}

	// Dynamic magic headers — replace the fixed 0x01..0x04 identifiers
	// vanilla WG uses for Init/Response/Cookie/Data. Tunnel-wide.
	if cfg.H1 > 0 {
		fmt.Fprintf(&b, "H1 = %d\n", cfg.H1)
	}
	if cfg.H2 > 0 {
		fmt.Fprintf(&b, "H2 = %d\n", cfg.H2)
	}
	if cfg.H3 > 0 {
		fmt.Fprintf(&b, "H3 = %d\n", cfg.H3)
	}
	if cfg.H4 > 0 {
		fmt.Fprintf(&b, "H4 = %d\n", cfg.H4)
	}

	// Optional mimicry packets — hex-encoded blobs imitating QUIC/DNS/SIP
	// framing. Most deployments leave these empty.
	if cfg.I1 != "" {
		fmt.Fprintf(&b, "I1 = %s\n", cfg.I1)
	}
	if cfg.I2 != "" {
		fmt.Fprintf(&b, "I2 = %s\n", cfg.I2)
	}
	if cfg.I3 != "" {
		fmt.Fprintf(&b, "I3 = %s\n", cfg.I3)
	}
	if cfg.I4 != "" {
		fmt.Fprintf(&b, "I4 = %s\n", cfg.I4)
	}
	if cfg.I5 != "" {
		fmt.Fprintf(&b, "I5 = %s\n", cfg.I5)
	}

	return b.String()
}
