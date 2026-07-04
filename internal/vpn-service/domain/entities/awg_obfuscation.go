package entities

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// AWGObfuscationConfig holds the AmneziaWG (AWG) obfuscation parameter set
// for a single WireGuard interface. It is persisted as a JSONB column on
// wireguard_interfaces.obfuscation_config.
//
// Field semantics (see https://docs.amnezia.org/documentation/amnezia-wg/):
//
//	Jc / Jmin / Jmax — number and size of "junk" packets sent before the
//	    handshake. These three are the ONLY parameters the AWG spec allows
//	    to differ between server and individual peers; everything else
//	    must match exactly tunnel-wide.
//	S1..S4          — random padding lengths for Init/Response/Cookie/Data.
//	H1..H4          — dynamic uint32 magic-header values that replace the
//	                  fixed 0x01..0x04 identifiers vanilla WireGuard uses.
//	I1..I5          — optional hex-encoded mimicry packets imitating
//	                  QUIC/DNS/SIP framing. Empty string means "not used".
//
// All numeric fields default to 0. A value of 0 means "send the standard
// vanilla-WireGuard encoding for this byte/field" — i.e. no obfuscation
// for that specific dimension. The renderer (formatAWGFields in the
// gateway package) skips zero-valued fields rather than writing them,
// because writing "Jc = 0" actively disables junk packets even on
// AWG-enabled interfaces.
//
// Range validation lives in Validate(); the DB has no CHECK constraints
// on the JSONB shape, so this Go type is the source of truth.
//
// Lives in domain/entities so the rendering, persistence, agent-side and
// API layers can all share one type without the dependency graph having
// to cross outward (Clean Architecture: outer layers may import domain
// types, never the reverse).
type AWGObfuscationConfig struct {
	Jc   int    `json:"jc"`
	Jmin int    `json:"jmin"`
	Jmax int    `json:"jmax"`
	S1   int    `json:"s1"`
	S2   int    `json:"s2"`
	S3   int    `json:"s3"`
	S4   int    `json:"s4"`
	H1   uint32 `json:"h1"`
	H2   uint32 `json:"h2"`
	H3   uint32 `json:"h3"`
	H4   uint32 `json:"h4"`
	I1   string `json:"i1,omitempty"`
	I2   string `json:"i2,omitempty"`
	I3   string `json:"i3,omitempty"`
	I4   string `json:"i4,omitempty"`
	I5   string `json:"i5,omitempty"`
}

// Validate checks all fields against the AmneziaWG specification ranges.
// Returns the first violation as a human-readable error or nil on success.
// Spec source: docs.amnezia.org (obfuscation table archived in the
// privycs-vpn-private-docs repo).
func (c AWGObfuscationConfig) Validate() error {
	if c.Jc < 0 || c.Jc > 128 {
		return fmt.Errorf("Jc out of range [0,128]: %d", c.Jc)
	}
	if c.Jmin < 0 || c.Jmin > 1280 {
		return fmt.Errorf("Jmin out of range [0,1280]: %d", c.Jmin)
	}
	if c.Jmax < 0 || c.Jmax > 1280 {
		return fmt.Errorf("Jmax out of range [0,1280]: %d", c.Jmax)
	}
	if c.Jmax < c.Jmin {
		return fmt.Errorf("Jmax (%d) must be >= Jmin (%d)", c.Jmax, c.Jmin)
	}
	if c.S1 < 0 || c.S1 > 64 {
		return fmt.Errorf("S1 out of range [0,64]: %d", c.S1)
	}
	if c.S2 < 0 || c.S2 > 64 {
		return fmt.Errorf("S2 out of range [0,64]: %d", c.S2)
	}
	if c.S3 < 0 || c.S3 > 64 {
		return fmt.Errorf("S3 out of range [0,64]: %d", c.S3)
	}
	if c.S4 < 0 || c.S4 > 32 {
		return fmt.Errorf("S4 out of range [0,32]: %d", c.S4)
	}
	// H1-H4 are uint32 — full range is valid. No bounds check.
	// I1-I5 are free-form hex blobs; the AWG userspace tool parses them.
	// We do not constrain length here because the spec allows arbitrary blobs.
	return nil
}

// AWGPeerObfuscationOverrides holds the per-peer override of Jc/Jmin/Jmax.
// These are the ONLY AWG fields that may legitimately differ between the
// interface (server) and an individual peer per the AmneziaWG spec. All
// other fields (H/S/I) are tunnel-wide and any attempt to override them
// is rejected at JSON-decode time by UnmarshalJSON below.
//
// Pointers are used so we can distinguish three states for each field:
//
//	nil pointer    — peer inherits the interface default
//	*int with 0    — peer explicitly disables junk packets (valid)
//	*int with N>0  — peer uses custom value
//
// A non-pointer int with sentinel 0 cannot express the difference between
// "inherit" and "explicitly disable", so we use pointers.
type AWGPeerObfuscationOverrides struct {
	Jc   *int `json:"jc,omitempty"`
	Jmin *int `json:"jmin,omitempty"`
	Jmax *int `json:"jmax,omitempty"`
}

// UnmarshalJSON enforces the AWG spec invariant that ONLY Jc/Jmin/Jmax may
// be overridden per peer. Any other key (h1, s1, i1, etc.) in the input
// payload is treated as an operator error and rejected. This is a defense-
// in-depth measure against UI/API drift; the frontend already only sends
// the three permitted fields, but a hand-crafted curl could otherwise
// silently corrupt tunnel-wide config.
func (o *AWGPeerObfuscationOverrides) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	type aliasOverrides AWGPeerObfuscationOverrides
	var aux aliasOverrides
	if err := dec.Decode(&aux); err != nil {
		return fmt.Errorf("AWGPeerObfuscationOverrides: %w (only Jc/Jmin/Jmax allowed per AmneziaWG spec — H/S/I are tunnel-wide)", err)
	}
	*o = AWGPeerObfuscationOverrides(aux)
	return o.Validate()
}

// Validate checks the override values against the AWG spec ranges. Nil
// pointer fields are not validated (they mean "inherit").
func (o AWGPeerObfuscationOverrides) Validate() error {
	if o.Jc != nil && (*o.Jc < 0 || *o.Jc > 128) {
		return fmt.Errorf("Jc override out of range [0,128]: %d", *o.Jc)
	}
	if o.Jmin != nil && (*o.Jmin < 0 || *o.Jmin > 1280) {
		return fmt.Errorf("Jmin override out of range [0,1280]: %d", *o.Jmin)
	}
	if o.Jmax != nil && (*o.Jmax < 0 || *o.Jmax > 1280) {
		return fmt.Errorf("Jmax override out of range [0,1280]: %d", *o.Jmax)
	}
	if o.Jmin != nil && o.Jmax != nil && *o.Jmax < *o.Jmin {
		return fmt.Errorf("Jmax override (%d) must be >= Jmin override (%d)", *o.Jmax, *o.Jmin)
	}
	return nil
}

// IsEmpty returns true when no field is set (i.e. the peer inherits 100%
// from the interface). Callers should persist NULL in DB instead of an
// empty JSON object in this case.
func (o AWGPeerObfuscationOverrides) IsEmpty() bool {
	return o.Jc == nil && o.Jmin == nil && o.Jmax == nil
}

// RenderInterfaceFields renders the AmneziaWG-specific lines that belong
// inside the [Interface] block of a wg-quick / awg-quick configuration
// file. The caller emits [Interface] / [Peer] section headers and the
// standard WireGuard fields (PrivateKey, Address, ListenPort, DNS, MTU,
// etc.); this method appends ONLY the AWG extensions.
//
// Field order matches the AmneziaWG documentation (Junk → Padding →
// Headers → Mimicry) so a hand-edited or diff-reviewed config is
// predictable across deployments.
//
// Zero / empty fields are deliberately omitted rather than emitted as
// "Jc = 0". The AWG userspace tool treats an absent field as "fall back
// to the AWG-default behaviour"; an explicit zero instead actively
// disables that obfuscation step. For the Privycs use case (operator
// wants either AWG or vanilla-WG), the fall-back semantics are correct.
//
// Each emitted line ends with "\n" so the helper composes with
// strings.Builder concatenation in higher-level config writers.
func (c AWGObfuscationConfig) RenderInterfaceFields() string {
	var b strings.Builder

	// Junk packets — the only fields that may also appear per-peer.
	if c.Jc > 0 {
		fmt.Fprintf(&b, "Jc = %d\n", c.Jc)
	}
	if c.Jmin > 0 {
		fmt.Fprintf(&b, "Jmin = %d\n", c.Jmin)
	}
	if c.Jmax > 0 {
		fmt.Fprintf(&b, "Jmax = %d\n", c.Jmax)
	}

	// Padding — random bytes appended to message types. Tunnel-wide.
	if c.S1 > 0 {
		fmt.Fprintf(&b, "S1 = %d\n", c.S1)
	}
	if c.S2 > 0 {
		fmt.Fprintf(&b, "S2 = %d\n", c.S2)
	}
	if c.S3 > 0 {
		fmt.Fprintf(&b, "S3 = %d\n", c.S3)
	}
	if c.S4 > 0 {
		fmt.Fprintf(&b, "S4 = %d\n", c.S4)
	}

	// Dynamic magic headers — replace the fixed 0x01..0x04 identifiers
	// vanilla WG uses for Init/Response/Cookie/Data. Tunnel-wide.
	if c.H1 > 0 {
		fmt.Fprintf(&b, "H1 = %d\n", c.H1)
	}
	if c.H2 > 0 {
		fmt.Fprintf(&b, "H2 = %d\n", c.H2)
	}
	if c.H3 > 0 {
		fmt.Fprintf(&b, "H3 = %d\n", c.H3)
	}
	if c.H4 > 0 {
		fmt.Fprintf(&b, "H4 = %d\n", c.H4)
	}

	// Optional mimicry packets — hex-encoded blobs imitating QUIC/DNS/
	// SIP framing. Most deployments leave these empty.
	if c.I1 != "" {
		fmt.Fprintf(&b, "I1 = %s\n", c.I1)
	}
	if c.I2 != "" {
		fmt.Fprintf(&b, "I2 = %s\n", c.I2)
	}
	if c.I3 != "" {
		fmt.Fprintf(&b, "I3 = %s\n", c.I3)
	}
	if c.I4 != "" {
		fmt.Fprintf(&b, "I4 = %s\n", c.I4)
	}
	if c.I5 != "" {
		fmt.Fprintf(&b, "I5 = %s\n", c.I5)
	}

	return b.String()
}

// MergeAWGObfuscation returns the effective AWG config for a peer, applying
// any per-peer overrides on top of the interface-wide config. Per AWG
// spec only Jc/Jmin/Jmax can be overridden; all other fields come from
// the interface unchanged.
//
// If overrides is nil the interface config is returned unchanged.
func MergeAWGObfuscation(iface AWGObfuscationConfig, overrides *AWGPeerObfuscationOverrides) AWGObfuscationConfig {
	merged := iface
	if overrides == nil {
		return merged
	}
	if overrides.Jc != nil {
		merged.Jc = *overrides.Jc
	}
	if overrides.Jmin != nil {
		merged.Jmin = *overrides.Jmin
	}
	if overrides.Jmax != nil {
		merged.Jmax = *overrides.Jmax
	}
	return merged
}
