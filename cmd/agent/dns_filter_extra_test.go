package main

import (
	"strings"
	"testing"
)

func TestToDnsmasqFormat_MixedInputs(t *testing.T) {
	in := []byte(strings.Join([]string{
		"# a comment",
		"! adblock comment",
		"",
		"address=/already-dnsmasq.com/", // native -> passthrough
		"0.0.0.0 hosts-style.com",       // hosts -> address=
		"127.0.0.1 another.example.org", // hosts -> address=
		"bare-domain.net",               // bare -> address=
		"not a domain line with spaces", // junk -> dropped
	}, "\n"))
	out := string(toDnsmasqFormat(in))
	for _, want := range []string{
		"address=/already-dnsmasq.com/",
		"address=/hosts-style.com/",
		"address=/another.example.org/",
		"address=/bare-domain.net/",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in output:\n%s", want, out)
		}
	}
	if strings.Contains(out, "comment") || strings.Contains(out, "not a domain") {
		t.Errorf("junk leaked into output:\n%s", out)
	}
}

func TestParseCustomSourceURLs_OnlyHTTP(t *testing.T) {
	got := parseCustomSourceURLs("https://a.com/list.txt\nhttp://b.com/x\nftp://nope\n  \nhttps://a.com/list.txt")
	if len(got) != 2 {
		t.Fatalf("want 2 (https+http, deduped, ftp dropped), got %d: %v", len(got), got)
	}
}

func TestParseAllowlistDomains_NormalizesAndValidates(t *testing.T) {
	got := parseAllowlistDomains("Example.COM, *.wild.org\ninvalid_no_dot\nexample.com")
	// example.com (lowered, deduped), wild.org (wildcard stripped); junk dropped.
	if len(got) != 2 {
		t.Fatalf("want 2, got %d: %v", len(got), got)
	}
	joined := strings.Join(got, ",")
	if !strings.Contains(joined, "example.com") || !strings.Contains(joined, "wild.org") {
		t.Errorf("unexpected: %v", got)
	}
}
