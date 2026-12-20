package main

import (
	"net/http"
	"testing"
)

func TestStripPrivycsCredentialCookies(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want string // "" = no Cookie header at all
	}{
		{"only privycs", []string{"auth-token=jwt; refresh-token=r"}, ""},
		{"mixed keeps order", []string{"unifises=abc; auth-token=jwt; csrf_token=x; lang=de"}, "unifises=abc; csrf_token=x; lang=de"},
		{"privycs csrf stays", []string{"csrf-token=c; auth-token=jwt"}, "csrf-token=c"},
		{"several headers", []string{"a=1", "auth-token=jwt", "b=2"}, "a=1; b=2"},
		{"none", nil, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := http.Header{}
			for _, v := range c.in {
				h.Add("Cookie", v)
			}
			stripPrivycsCredentialCookies(h)
			got := h.Get("Cookie")
			if got != c.want || (c.want == "" && len(h.Values("Cookie")) != 0) {
				t.Fatalf("got %q (%d headers), want %q", got, len(h.Values("Cookie")), c.want)
			}
		})
	}
}
