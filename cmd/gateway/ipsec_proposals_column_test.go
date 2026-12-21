package main

import "testing"

func TestProposalsFromColumn(t *testing.T) {
	cases := map[string]string{
		`{"aes256gcm16-sha384-ecp384"}`:                      "aes256gcm16-sha384-ecp384",
		`{aes256gcm16-sha384-ecp384,aes256-sha256-modp2048}`: "aes256gcm16-sha384-ecp384,aes256-sha256-modp2048",
		"aes256-sha256-modp2048":                             "aes256-sha256-modp2048",
		"":                                                   "",
		"{}":                                                 "",
	}
	for in, want := range cases {
		if got := proposalsFromColumn(in); got != want {
			t.Errorf("proposalsFromColumn(%q) = %q, want %q", in, got, want)
		}
	}
}
