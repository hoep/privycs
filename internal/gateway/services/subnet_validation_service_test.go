package services

// Tests for subnet_validation_service.go (extracted from cmd/gateway) -- the 6 pure (non-Gateway-bound)
// funcs were at 0%%. Skipped: the 5 (g *Gateway) validate*/check*
// methods that hit the DB (need real connection + agent_configurations
// rows).
// Covered:
//   - SubnetsOverlap (the heart of cross-protocol VPN subnet collision
//     detection; pinned IPv4-only, IPv6-only, mixed family, host-form
//     normalisation, malformed inputs).
//   - DecodeJSONStringSlice (thin json.Unmarshal wrapper -- happy +
//     malformed cases).
//   - ValidateSubnetNotLocal (gateway-local interface overlap defence;
//     pinned empty-input, malformed-CIDR, best-effort skip on system
//     errors, and the actual overlap detection against the host's
//     interface addresses).
//   - SplitAndTrim / splitComma / trimSpace -- custom string utilities
//     used to avoid importing strings.Split everywhere.

import (
	"net"
	"reflect"
	"strings"
	"testing"
)

// ============================================================================
// SubnetsOverlap -- the core collision detector
// ============================================================================

func TestSubnetsOverlap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		a, b string
		want bool
	}{
		// Identical
		{"10.0.0.0/24", "10.0.0.0/24", true},
		// One contains the other (parent vs subnet)
		{"10.0.0.0/16", "10.0.1.0/24", true},
		{"10.0.1.0/24", "10.0.0.0/16", true},
		// Adjacent but non-overlapping
		{"10.0.0.0/24", "10.0.1.0/24", false},
		// Different /16s
		{"10.0.0.0/16", "192.168.0.0/16", false},
		// CONTRACT PIN: host-form vs network-form must canonicalise.
		// 10.100.130.254/24 lives in 10.100.130.0/24 -- both must be
		// detected as the same subnet.
		{"10.100.130.254/24", "10.100.130.0/24", true},
		{"10.100.130.5/24", "10.100.130.200/24", true},
		// IPv6 overlap
		{"fd00::/48", "fd00::/64", true},
		// CONTRACT PIN: mixed address families never overlap, even if
		// numerically the bytes might appear to.
		{"10.0.0.0/8", "fd00::/8", false},
		// Malformed inputs return false (never panic)
		{"garbage", "10.0.0.0/24", false},
		{"10.0.0.0/24", "garbage", false},
		{"", "", false},
	}
	for _, c := range cases {
		got := SubnetsOverlap(c.a, c.b)
		if got != c.want {
			t.Errorf("SubnetsOverlap(%q,%q) = %v want %v", c.a, c.b, got, c.want)
		}
	}
}

// ============================================================================
// DecodeJSONStringSlice
// ============================================================================

func TestDecodeJSONStringSlice_Happy(t *testing.T) {
	t.Parallel()
	var out []string
	if err := DecodeJSONStringSlice(`["a","b","c"]`, &out); err != nil {
		t.Fatal(err)
	}
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(out, want) {
		t.Errorf("got %+v want %+v", out, want)
	}
}

func TestDecodeJSONStringSlice_Empty(t *testing.T) {
	t.Parallel()
	var out []string
	if err := DecodeJSONStringSlice(`[]`, &out); err != nil {
		t.Fatal(err)
	}
	if len(out) != 0 {
		t.Errorf("empty array should decode to empty slice, got %+v", out)
	}
}

func TestDecodeJSONStringSlice_Malformed(t *testing.T) {
	t.Parallel()
	var out []string
	// CONTRACT PIN: malformed JSON returns the error (caller downgrades
	// to best-effort). This must NOT panic.
	if err := DecodeJSONStringSlice(`not-json`, &out); err == nil {
		t.Error("malformed JSON should return an error")
	}
}

// ============================================================================
// ValidateSubnetNotLocal
// ============================================================================

func TestValidateSubnetNotLocal_EmptyIsAllowed(t *testing.T) {
	t.Parallel()
	if err := ValidateSubnetNotLocal(""); err != nil {
		t.Errorf("empty subnet should be allowed (no check), got: %v", err)
	}
}

func TestValidateSubnetNotLocal_MalformedSurfacesNil(t *testing.T) {
	t.Parallel()
	// CONTRACT PIN: format errors surface elsewhere -- here we return
	// nil because subnet-format validation is a different concern.
	if err := ValidateSubnetNotLocal("not-a-cidr"); err != nil {
		t.Errorf("malformed CIDR should NOT error (format checked elsewhere), got: %v", err)
	}
}

func TestValidateSubnetNotLocal_NonOverlappingIsAllowed(t *testing.T) {
	t.Parallel()
	// Use a documentation-only CIDR (RFC 5737) that should never overlap
	// with a real test host's interfaces.
	if err := ValidateSubnetNotLocal("203.0.113.0/24"); err != nil {
		t.Errorf("documentation CIDR should not overlap local, got: %v", err)
	}
}

// CONTRACT PIN: if a local interface is detected and a tunnel subnet
// matches it, the function MUST return an error. Build a CIDR that
// covers one of the actual interface addresses on this test host.
func TestValidateSubnetNotLocal_OverlapDetected(t *testing.T) {
	t.Parallel()
	addrs, err := net.InterfaceAddrs()
	if err != nil || len(addrs) == 0 {
		t.Skip("no interface addresses on this host to base the test on")
	}
	// Pick the first non-loopback, non-link-local IPv4 address.
	var pickedCIDR string
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		if ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() || ipNet.IP.IsLinkLocalMulticast() {
			continue
		}
		if ipNet.IP.To4() == nil {
			continue
		}
		pickedCIDR = ipNet.String()
		break
	}
	if pickedCIDR == "" {
		t.Skip("no usable non-loopback IPv4 interface address")
	}
	err = ValidateSubnetNotLocal(pickedCIDR)
	if err == nil {
		t.Errorf("subnet %q overlaps a local interface -- should have errored", pickedCIDR)
	}
	if err != nil && !strings.Contains(err.Error(), "overlaps with local interface") {
		t.Errorf("error message doesn't mention the contract: %v", err)
	}
}

// ============================================================================
// splitComma + trimSpace + SplitAndTrim
// ============================================================================

func TestSplitComma(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want []string
	}{
		{"a,b,c", []string{"a", "b", "c"}},
		{"a", []string{"a"}},
		{"", []string{}},
		// Trailing comma drops the empty element (current behavior pin).
		{"a,", []string{"a"}},
		// Leading comma yields an empty leading element (current behavior pin).
		{",b", []string{"", "b"}},
		// Whitespace is NOT trimmed by splitComma -- that's SplitAndTrim's job.
		{"a, b ,c", []string{"a", " b ", "c"}},
	}
	for _, c := range cases {
		got := splitComma(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitComma(%q) = %+v want %+v", c.in, got, c.want)
		}
	}
}

func TestTrimSpace(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"  hi  ", "hi"},
		{"hi", "hi"},
		{"\t\thi\t", "hi"},
		{" \t mixed \t ", "mixed"},
		{"", ""},
		// CONTRACT PIN: only space and tab are trimmed -- newlines / CRs
		// are PRESERVED (they're meaningful in some textual fields).
		{"\nhi\n", "\nhi\n"},
		{"\r\nhi\r\n", "\r\nhi\r\n"},
	}
	for _, c := range cases {
		got := trimSpace(c.in)
		if got != c.want {
			t.Errorf("trimSpace(%q) = %q want %q", c.in, got, c.want)
		}
	}
}

func TestSplitAndTrim(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want []string
	}{
		{"a,b,c", []string{"a", "b", "c"}},
		{"a, b, c", []string{"a", "b", "c"}},
		{" a , b , c ", []string{"a", "b", "c"}},
		// Empty input returns nil (not [], pinning current behavior).
		{"", nil},
		// Empty elements after trim are dropped.
		{"a,,b", []string{"a", "b"}},
		{",,,a,,,", []string{"a"}},
		// CONTRACT PIN: empty-input ('') returns nil, but non-empty input
		// with all-whitespace elements returns an empty []string{} (NOT
		// nil). The distinction lets callers tell 'nothing to consider'
		// from 'considered nothing kept'.
		{"   ,   ,   ", []string{}},
	}
	for _, c := range cases {
		got := SplitAndTrim(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("SplitAndTrim(%q) = %+v want %+v", c.in, got, c.want)
		}
	}
}
