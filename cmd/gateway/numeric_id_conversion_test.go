package main

// Pins the two numeric-to-string conversions that were written as
// string(rune(n)).
//
// string(rune(n)) reads n as a UNICODE CODE POINT, not as digits. It is a
// silent trap: it compiles, it produces a string, and for a few values it even
// looks right -- rune(50) is '2' because 50 is the code point of "2". For every
// other value it emits a control character or a foreign letter:
//
//	rune(2)    -> "\x02"   (STX)
//	rune(10)   -> "\n"     (a NEWLINE inside an identifier)
//	rune(30)   -> "\x1e"   (RS)
//	rune(300)  -> "Ĭ"
//	rune(3600) -> "ฐ"
//
// Both sites now use strconv.Itoa. These tests assert the produced VALUE, not
// just that the line ran -- the pre-existing corefile test set CacheTTLSeconds
// and never looked at the cache line, which is exactly how the bug survived.

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// A user ID suffix must be digits. The registration handler appends one when
// two people produce the same first_last identifier.
func TestUserIDSuffix_IsDigitsNotACodePoint(t *testing.T) {
	src, err := os.ReadFile("auth_endpoints.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	s := string(src)

	if strings.Contains(s, "string(rune(counter))") {
		t.Error("user ID suffix built with string(rune(counter)) -- the 2nd collision would get \"\\x02\" and the 10th a newline in their ID")
	}
	if !strings.Contains(s, "strconv.Itoa(counter)") {
		t.Error("user ID suffix no longer uses strconv.Itoa(counter)")
	}

	// Demonstrate the difference the fix makes, so the intent survives a reader.
	for _, n := range []int{2, 3, 10, 42} {
		got := strconv.Itoa(n)
		if got != strings.TrimSpace(got) || got == "" {
			t.Fatalf("strconv.Itoa(%d) = %q, not a clean numeric suffix", n, got)
		}
		if bad := string(rune(n)); bad == got {
			t.Fatalf("test is vacuous for n=%d: both conversions agree", n)
		}
	}
}

// The CoreDNS cache directive takes a TTL in seconds. A code point there
// produces a Corefile CoreDNS cannot parse.
func TestCorefileCacheTTL_IsDigitsNotACodePoint(t *testing.T) {
	src, err := os.ReadFile("dns_domain.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	s := string(src)

	if strings.Contains(s, "string(rune(c.CacheTTLSeconds))") {
		t.Error("cache TTL built with string(rune(...)) -- \"cache 3600\" would render as \"cache ฐ\"")
	}
	if !strings.Contains(s, "strconv.Itoa(c.CacheTTLSeconds)") {
		t.Error("cache TTL no longer uses strconv.Itoa")
	}
}

// The renderer must actually emit the TTL. This is the assertion the original
// corefile test was missing: it set CacheTTLSeconds: 30 and then checked only
// unrelated lines, so the broken cache line was executed but never inspected.
func TestCorefileCacheTTL_RendersTheNumber(t *testing.T) {
	for _, ttl := range []int{30, 60, 300, 3600} {
		c := &DNSConfiguration{
			CacheEnabled:    true,
			CacheTTLSeconds: ttl,
		}
		out := c.ToCorefile()
		want := "cache " + strconv.Itoa(ttl)
		if !strings.Contains(out, want) {
			t.Errorf("corefile missing %q for TTL %d\n---\n%s", want, ttl, out)
		}
		// A control character in a Corefile is invalid and hard to see in a diff.
		for _, r := range out {
			if r < 32 && r != '\n' && r != '\t' {
				t.Errorf("corefile contains control character %q for TTL %d", r, ttl)
				break
			}
		}
	}
}

// Cache disabled must emit no cache directive at all.
func TestCorefileCacheTTL_OmittedWhenDisabled(t *testing.T) {
	c := &DNSConfiguration{CacheEnabled: false, CacheTTLSeconds: 300}
	if strings.Contains(c.ToCorefile(), "cache ") {
		t.Error("cache directive emitted although caching is disabled")
	}
}
