package main

import (
	"strings"
	"testing"
)

func TestFitAlertToColumns(t *testing.T) {
	a := &SuricataAlert{HTTPMethod: "ÄÄÄÄÄÄÄÄÄÄÄÄ", HTTPHostname: strings.Repeat("h", 300), HTTPURL: "/a\x00b", PayloadPrintable: "x\x00", Proto: "TCP"}
	fitAlertToColumns(a)
	if a.HTTPMethod != "ÄÄÄÄÄÄÄÄÄÄ" || len(a.HTTPHostname) != 255 || a.HTTPURL != "/ab" || a.PayloadPrintable != "x" || a.Proto != "TCP" {
		t.Errorf("got %+v", a)
	}
}
