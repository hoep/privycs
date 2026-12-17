package main

import (
	"reflect"
	"testing"
)

// Seen on the demo: a rule with the comment "ui fw test" was read back as
// "ui", so "Adopt to Config" would have stored the shortened comment.
func TestParseIptablesRuleKeepsQuotedComment(t *testing.T) {
	w := &WebSocketAgent{}
	r := w.parseIptablesRule(`-A INPUT -p tcp -m tcp --dport 18999 -m comment --comment "ui fw test" -j ACCEPT`)
	if r == nil || r.Comment != "ui fw test" || r.DestinationPort != "18999" || r.Action != "ACCEPT" || r.Chain != "INPUT" {
		t.Fatalf("parsed %+v", r)
	}
}

func TestSplitIptablesArgs(t *testing.T) {
	got := splitIptablesArgs(`INPUT  -m comment --comment "a \"b\" c" -j DROP`)
	want := []string{"INPUT", "-m", "comment", "--comment", `"a "b" c"`, "-j", "DROP"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
