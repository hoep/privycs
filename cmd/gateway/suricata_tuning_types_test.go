package main

// Coverage tests for suricata_tuning_types.go (Phase F-138).
//
// Covers:
//   SuricataTuningConfig.Validate -- per-design bounds check.
//
// The validation is the only gate between a misconfigured admin form
// and a busted /etc/suricata/suricata.yaml on every agent. Pin every
// branch:
//   * !Enabled       -> nil (validation off)
//   * Threads bounds (only when !AutoDetectCores)
//   * RingSize bounds [1024, 65536]
//   * BlockSize bounds [4096, 1048576] + multiple-of-4096
//   * ClusterType -> only "cluster_flow" is allowed

import (
	"strings"
	"testing"
)

// CONTRACT PIN: when Suricata tuning is disabled, validation is a
// no-op (returns nil). This is the cold-boot path where the form
// values are all zero -- without this guard, the zero RingSize
// would fail "must be >= 1024" and block save.
func TestSuricataTuningConfig_DisabledSkipsValidation(t *testing.T) {
	t.Parallel()
	c := &SuricataTuningConfig{Enabled: false}
	if err := c.Validate(); err != nil {
		t.Errorf("disabled must validate: %v", err)
	}
}

// CONTRACT PIN: with AutoDetectCores=true, Threads is NOT bounded.
// The agent will probe the cpuset at apply time and pick the right
// number. Pinning Threads=0 here is the standard form default.
func TestSuricataTuningConfig_AutoDetectCoresSkipsThreadsCheck(t *testing.T) {
	t.Parallel()
	c := validDefaults()
	c.AutoDetectCores = true
	c.Threads = 0 // would be invalid if checked
	if err := c.Validate(); err != nil {
		t.Errorf("AutoDetect should skip threads bounds: %v", err)
	}
}

// CONTRACT PIN: with manual threads (AutoDetectCores=false), the
// bounds are [1, 64]. Values outside this range must be rejected
// with a wording that mentions "threads" so the form can highlight
// the right field.
func TestSuricataTuningConfig_ManualThreadsBounds(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, -1, 65, 100} {
		c := validDefaults()
		c.AutoDetectCores = false
		c.Threads = n
		err := c.Validate()
		if err == nil {
			t.Errorf("Threads=%d should fail", n)
			continue
		}
		if !strings.Contains(err.Error(), "threads must be between") {
			t.Errorf("wording for Threads=%d should mention 'threads must be between', got %v", n, err)
		}
	}
	// In-range values pass.
	c := validDefaults()
	c.AutoDetectCores = false
	c.Threads = 8
	if err := c.Validate(); err != nil {
		t.Errorf("Threads=8 must pass: %v", err)
	}
}

func TestSuricataTuningConfig_RingSizeBounds(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, 1023, 65537, 999999} {
		c := validDefaults()
		c.RingSize = n
		err := c.Validate()
		if err == nil || !strings.Contains(err.Error(), "ring_size") {
			t.Errorf("RingSize=%d should fail with ring_size error, got %v", n, err)
		}
	}
}

// CONTRACT PIN: block_size MUST be a multiple of the page size
// (4096). tpacket-v3 silently truncates to the nearest page on
// the kernel side; an admin-provided value that ISN'T a multiple
// would create a measurable mismatch between the configured and
// effective size.
func TestSuricataTuningConfig_BlockSizeMustBeMultipleOf4096(t *testing.T) {
	t.Parallel()
	c := validDefaults()
	c.BlockSize = 131073 // not a multiple of 4096
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), "multiple of 4096") {
		t.Errorf("expected multiple-of-4096 error, got %v", err)
	}
}

func TestSuricataTuningConfig_BlockSizeBounds(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, 1024, 4095, 1048577, 9999999} {
		c := validDefaults()
		c.BlockSize = n
		err := c.Validate()
		if err == nil {
			t.Errorf("BlockSize=%d should fail", n)
		}
	}
}

// CONTRACT PIN: only "cluster_flow" is allowed in v1. Other
// cluster modes either break TCP reassembly (cluster_cpu /
// cluster_ebpf) or need NIC RSS that veth setups don't have
// (cluster_qm). All three must be rejected with specific wording
// so the form can guide the admin to the right choice.
func TestSuricataTuningConfig_ClusterTypeAllowList(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		ct         string
		wantSubstr string
	}{
		{"empty rejected", "", "invalid cluster_type"},
		{"random rejected", "weird", "invalid cluster_type"},
		{"cpu rejected", "cluster_cpu", "not supported in v1"},
		{"ebpf rejected", "cluster_ebpf", "not supported in v1"},
		{"qm rejected", "cluster_qm", "requires NIC RSS"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg := validDefaults()
			cfg.ClusterType = c.ct
			err := cfg.Validate()
			if err == nil {
				t.Errorf("expected reject for %q", c.ct)
				return
			}
			if !strings.Contains(err.Error(), c.wantSubstr) {
				t.Errorf("wording mismatch for %q: want substring %q, got %v",
					c.ct, c.wantSubstr, err)
			}
		})
	}

	// cluster_flow passes.
	cfg := validDefaults()
	cfg.ClusterType = "cluster_flow"
	if err := cfg.Validate(); err != nil {
		t.Errorf("cluster_flow must pass: %v", err)
	}
}

// validDefaults returns a SuricataTuningConfig that is just
// barely valid: every bounds-checked field is in range and the
// cluster type is the allowed value. Individual tests mutate
// one field at a time to isolate the branch under test.
func validDefaults() *SuricataTuningConfig {
	return &SuricataTuningConfig{
		Enabled:         true,
		AutoDetectCores: true,
		Threads:         0,
		RingSize:        8192,
		BlockSize:       131072,
		ClusterType:     "cluster_flow",
	}
}
