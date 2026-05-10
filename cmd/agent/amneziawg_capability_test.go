package main

import (
	"strings"
	"testing"
	"time"
)

func TestAWGCapability_Capable(t *testing.T) {
	cases := []struct {
		name string
		cap  AWGCapability
		want bool
	}{
		{
			name: "all three present",
			cap:  AWGCapability{KernelModuleLoaded: true, AWGQuickPath: "/usr/bin/awg-quick", AWGPath: "/usr/bin/awg"},
			want: true,
		},
		{
			name: "module missing",
			cap:  AWGCapability{KernelModuleLoaded: false, AWGQuickPath: "/usr/bin/awg-quick", AWGPath: "/usr/bin/awg"},
			want: false,
		},
		{
			name: "awg-quick missing",
			cap:  AWGCapability{KernelModuleLoaded: true, AWGQuickPath: "", AWGPath: "/usr/bin/awg"},
			want: false,
		},
		{
			name: "awg missing",
			cap:  AWGCapability{KernelModuleLoaded: true, AWGQuickPath: "/usr/bin/awg-quick", AWGPath: ""},
			want: false,
		},
		{
			name: "all missing",
			cap:  AWGCapability{},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cap.Capable(); got != tc.want {
				t.Errorf("Capable() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAWGCapability_Reason(t *testing.T) {
	t.Run("all present says ready", func(t *testing.T) {
		cap := AWGCapability{KernelModuleLoaded: true, AWGQuickPath: "/usr/bin/awg-quick", AWGPath: "/usr/bin/awg"}
		if r := cap.Reason(); r != "AmneziaWG ready" {
			t.Errorf("Reason() = %q, want %q", r, "AmneziaWG ready")
		}
	})
	t.Run("module missing reason mentions kernel", func(t *testing.T) {
		cap := AWGCapability{AWGQuickPath: "/usr/bin/awg-quick", AWGPath: "/usr/bin/awg"}
		r := cap.Reason()
		if !strings.Contains(r, "kernel module") {
			t.Errorf("Reason() = %q, expected kernel mention", r)
		}
	})
	t.Run("multiple missing concatenated", func(t *testing.T) {
		cap := AWGCapability{}
		r := cap.Reason()
		// All three should be mentioned.
		for _, want := range []string{"kernel", "awg-quick", "awg"} {
			if !strings.Contains(r, want) {
				t.Errorf("Reason() = %q, missing %q", r, want)
			}
		}
	})
}

func TestDetectAWGCapability_Cache(t *testing.T) {
	// Force a re-detect so the test does not depend on prior calls.
	InvalidateAWGCapabilityCache()

	first := DetectAWGCapability()
	if first.DetectedAt.IsZero() {
		t.Fatal("DetectedAt should be populated on first call")
	}

	// Immediately call again — should hit cache, returning same DetectedAt.
	second := DetectAWGCapability()
	if !second.DetectedAt.Equal(first.DetectedAt) {
		t.Errorf("expected cached DetectedAt unchanged, got first=%v second=%v", first.DetectedAt, second.DetectedAt)
	}
}

func TestInvalidateAWGCapabilityCache(t *testing.T) {
	_ = DetectAWGCapability() // populate
	InvalidateAWGCapabilityCache()

	awgCapabilityMu.Lock()
	dt := awgCapabilityCache.DetectedAt
	awgCapabilityMu.Unlock()

	if !dt.IsZero() {
		t.Errorf("after Invalidate, DetectedAt should be zero, got %v", dt)
	}

	// Next call must re-populate.
	got := DetectAWGCapability()
	if got.DetectedAt.IsZero() {
		t.Error("DetectedAt should be set after re-detection")
	}
	if time.Since(got.DetectedAt) > 5*time.Second {
		t.Error("DetectedAt should be recent")
	}
}

func TestLookupBinaryPath(t *testing.T) {
	// `sh` is on PATH on every Linux test environment.
	if path := lookupBinaryPath("sh"); path == "" {
		t.Error("expected sh to be found on PATH")
	}
	if path := lookupBinaryPath("definitely-not-a-real-binary-xyz123"); path != "" {
		t.Errorf("expected empty path for missing binary, got %q", path)
	}
}
