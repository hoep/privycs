package main

import (
	"strings"
	"testing"
)

func TestPgSafeText(t *testing.T) {
	cases := map[string]string{
		"plain":           "plain",
		"GET /\x00admin":  "GET /admin",
		"bad\xffutf8\x00": "bad\uFFFDutf8",
		"":                "",
	}
	for in, want := range cases {
		if got := pgSafeText(in); got != want {
			t.Errorf("pgSafeText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSanitizeAlertTextCoversTrafficFields(t *testing.T) {
	a := &SuricataAlert{HTTPURL: "/a\x00b", HTTPUserAgent: "ua\x00", HTTPHostname: "h\x00", PayloadPrintable: "p\x00", Signature: "s\x00"}
	sanitizeAlertText(a)
	for _, v := range []string{a.HTTPURL, a.HTTPUserAgent, a.HTTPHostname, a.PayloadPrintable, a.Signature} {
		if strings.IndexByte(v, 0) >= 0 {
			t.Fatalf("NUL left in %q", v)
		}
	}
	if a.HTTPURL != "/ab" {
		t.Fatalf("url %q", a.HTTPURL)
	}
}

func TestPgSafeJSON(t *testing.T) {
	clean := `{"a":"b","n":[1,"x"]}`
	if got, err := pgSafeJSON(clean); err != nil || got != clean {
		t.Fatalf("clean document changed: %q %v", got, err)
	}
	got, err := pgSafeJSON(`{"http":{"url":"/x\u0000y","list":["a\u0000",2]},"k\u0000":true}`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, `\u0000`) || !strings.Contains(got, `"/xy"`) || !strings.Contains(got, `"k":true`) {
		t.Fatalf("NUL left or content lost: %s", got)
	}
	if _, err := pgSafeJSON(`{"broken":"\u0000`); err == nil {
		t.Fatal("broken JSON must be rejected")
	}
}
