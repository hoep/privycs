package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestDetectBulkProtocol(t *testing.T) {
	tests := []struct {
		name       string
		entries    []string
		wantProto  string
		wantFiles  []string
		wantErrSub string // non-empty => expect an error containing this substring
	}{
		{
			name:      "homogeneous wireguard",
			entries:   []string{"us.conf", "de.conf"},
			wantProto: "wireguard",
			wantFiles: []string{"de.conf", "us.conf"}, // sorted
		},
		{
			name:      "homogeneous openvpn",
			entries:   []string{"fr-paris.ovpn"},
			wantProto: "openvpn",
			wantFiles: []string{"fr-paris.ovpn"},
		},
		{
			// IPSec overlay exits were removed; .sswan is no longer a bulk profile.
			name:       "sswan profiles no longer recognised",
			entries:    []string{"a.sswan", "b.sswan"},
			wantErrSub: "no recognised",
		},
		{
			name:      "subdirectory paths are kept",
			entries:   []string{"profiles/uk.conf", "profiles/se.conf"},
			wantProto: "wireguard",
			wantFiles: []string{"profiles/se.conf", "profiles/uk.conf"},
		},
		{
			name:      "ignores macosx, dirs, dotfiles and unknown extensions",
			entries:   []string{"__MACOSX/x.conf", "sub/", ".hidden.conf", "readme.txt", "real.conf"},
			wantProto: "wireguard",
			wantFiles: []string{"real.conf"},
		},
		{
			name:       "mixed protocols rejected",
			entries:    []string{"a.conf", "b.ovpn"},
			wantErrSub: "mixed-protocol",
		},
		{
			name:       "mixed protocols rejected, sswan ignored",
			entries:    []string{"a.conf", "b.ovpn", "c.sswan"},
			wantErrSub: "mixed-protocol",
		},
		{
			name:       "no recognised profiles rejected",
			entries:    []string{"readme.txt", "notes.md"},
			wantErrSub: "no recognised",
		},
		{
			name:       "empty archive rejected",
			entries:    []string{},
			wantErrSub: "no recognised",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			proto, files, err := detectBulkProtocol(tc.entries)
			if tc.wantErrSub != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil (proto=%q files=%v)", tc.wantErrSub, proto, files)
				}
				if !strings.Contains(err.Error(), tc.wantErrSub) {
					t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErrSub)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if proto != tc.wantProto {
				t.Errorf("protocol = %q, want %q", proto, tc.wantProto)
			}
			if !reflect.DeepEqual(files, tc.wantFiles) {
				t.Errorf("configFiles = %v, want %v", files, tc.wantFiles)
			}
		})
	}
}

func TestSanitizeExitName(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"us-newyork.conf", "US-NEWYORK"},
		{"de_berlin.ovpn", "DE_BERLIN"},
		{"fr-paris-01.sswan", "FR-PARIS-01"},
		{"profiles/uk-london.conf", "UK-LONDON"}, // directory stripped
		{"nl 003.conf", "NL_003"},                // space -> underscore
		{"weird@@name!.conf", "WEIRD_NAME"},      // invalid run collapsed to single _
		{"AlreadyUPPER.ovpn", "ALREADYUPPER"},
		{"servers/CH-Zürich.conf", "CH-Z_RICH"}, // hyphen kept, non-ascii letter -> _
		{"__edge__.conf", "EDGE"},               // leading/trailing separators trimmed
		{".conf", "EXIT"},                       // no stem -> fallback
		{"", "EXIT"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			if got := sanitizeExitName(tc.in); got != tc.want {
				t.Errorf("sanitizeExitName(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestIsBulkConfigEntry(t *testing.T) {
	cases := map[string]bool{
		"us.conf":             true,
		"sub/de.ovpn":         true,
		"":                    false,
		"dir/":                false,
		"__MACOSX/a.conf":     false,
		"sub/__MACOSX/a.ovpn": false,
		".hidden":             false,
		"sub/.hidden.conf":    false,
	}
	for name, want := range cases {
		if got := isBulkConfigEntry(name); got != want {
			t.Errorf("isBulkConfigEntry(%q) = %v, want %v", name, got, want)
		}
	}
}
