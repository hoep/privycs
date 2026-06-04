package services

import (
	"strings"
	"testing"
)

func TestWrapBase64(t *testing.T) {
	// Non-positive width or short input -> unchanged.
	if got := WrapBase64("abcdef", 0); got != "abcdef" {
		t.Errorf("width 0 should pass through, got %q", got)
	}
	if got := WrapBase64("abc", 10); got != "abc" {
		t.Errorf("short input should pass through, got %q", got)
	}
	// Exact multiple: 6 chars at width 3 -> "abc\ndef" (no trailing newline).
	if got := WrapBase64("abcdef", 3); got != "abc\ndef" {
		t.Errorf("WrapBase64(abcdef,3) = %q, want %q", got, "abc\ndef")
	}
	// Non-multiple: 7 chars at width 3 -> "abc\ndef\ng".
	if got := WrapBase64("abcdefg", 3); got != "abc\ndef\ng" {
		t.Errorf("WrapBase64(abcdefg,3) = %q, want %q", got, "abc\ndef\ng")
	}
	// Width == len -> unchanged (the <= short-circuit).
	if got := WrapBase64("abcdef", 6); got != "abcdef" {
		t.Errorf("width==len should pass through, got %q", got)
	}
}

func TestComputeIPv4ComplementCIDRs(t *testing.T) {
	// Empty -> full space.
	if got := ComputeIPv4ComplementCIDRs(nil); len(got) != 1 || got[0] != "0.0.0.0/0" {
		t.Errorf("empty -> %v, want [0.0.0.0/0]", got)
	}
	// Only-unparseable / only-IPv6 -> full space (no v4 excludes).
	if got := ComputeIPv4ComplementCIDRs([]string{"garbage", "2001:db8::/32"}); len(got) != 1 || got[0] != "0.0.0.0/0" {
		t.Errorf("no v4 excludes -> %v, want [0.0.0.0/0]", got)
	}
	// Subtracting 10.0.0.0/8 must yield a complement that does NOT contain
	// 10.0.0.0/8 and DOES still cover 0.0.0.0/8.
	got := ComputeIPv4ComplementCIDRs([]string{"10.0.0.0/8"})
	joined := strings.Join(got, ",")
	if strings.Contains(joined, "10.0.0.0/8") {
		t.Errorf("complement must exclude 10.0.0.0/8, got %v", got)
	}
	// Binary subtraction covers the low octets as 0.0.0.0/5 (0-7) + 8.0.0.0/7
	// (8-9) + 11.0.0.0/8, and the whole upper half as 128.0.0.0/1.
	if !strings.Contains(joined, "0.0.0.0/5") {
		t.Errorf("complement should cover 0.0.0.0/5, got %v", got)
	}
	if !strings.Contains(joined, "128.0.0.0/1") {
		t.Errorf("complement should cover the upper half 128.0.0.0/1, got %v", got)
	}
}
