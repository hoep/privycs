package main

import (
	"reflect"
	"testing"
)

func TestParseLoadedConns(t *testing.T) {
	out := `ips-office: IKEv2, no reauthentication, rekeying every 14400s
  local:  %any
  remote: %any
  ips-office-net: TUNNEL, rekeying every 3600s
overlay-de1: IKEv2, reauthentication every 10800s
  local public key authentication:
`
	if got := parseLoadedConns(out); !reflect.DeepEqual(got, []string{"ips-office", "overlay-de1"}) {
		t.Fatalf("got %v", got)
	}
	if got := parseLoadedConns(""); len(got) != 0 {
		t.Fatalf("empty output: %v", got)
	}
}
