package main

import (
	"testing"
)

// TestParsePrometheusMetrics verifies the pure Prometheus text-format parser in
// security_metrics_collector.go. It asserts the ACTUAL parsed types and values:
//   - integer values are stored as int
//   - float values are stored as float64
//   - comment (#) and blank lines are skipped
//   - lines with fewer than 2 whitespace fields are skipped
//   - values that parse as neither int nor float cause the metric to be dropped
func TestParsePrometheusMetrics(t *testing.T) {
	// Collector instance is only needed as a receiver; parsePrometheusMetrics
	// touches no collector state, so a zero-value struct is sufficient.
	c := &SecurityMetricsCollector{}

	tests := []struct {
		name string
		text string
		// want maps the expected key -> expected value (exact type-asserted).
		want map[string]interface{}
		// absent lists keys that MUST NOT appear in the result map.
		absent []string
		// wantLen is the expected total number of entries in the map.
		wantLen int
	}{
		{
			name:    "empty input",
			text:    "",
			want:    map[string]interface{}{},
			wantLen: 0,
		},
		{
			name:    "single integer metric",
			text:    "cs_lapi_machine_requests_total 42",
			want:    map[string]interface{}{"cs_lapi_machine_requests_total": int(42)},
			wantLen: 1,
		},
		{
			name:    "single float metric",
			text:    "cs_cpu_seconds 3.5",
			want:    map[string]interface{}{"cs_cpu_seconds": float64(3.5)},
			wantLen: 1,
		},
		{
			name: "comments and HELP/TYPE lines skipped",
			text: "# HELP cs_active total active\n# TYPE cs_active gauge\ncs_active 7",
			want: map[string]interface{}{"cs_active": int(7)},
			// the comment lines must not leak into the map
			absent:  []string{"#", "HELP", "TYPE"},
			wantLen: 1,
		},
		{
			name: "blank and whitespace-only lines skipped",
			text: "\n   \nmetric_a 1\n\nmetric_b 2\n",
			want: map[string]interface{}{
				"metric_a": int(1),
				"metric_b": int(2),
			},
			wantLen: 2,
		},
		{
			name: "line with only a name (one field) is skipped",
			text: "lonely_metric\nvalid_metric 9",
			want: map[string]interface{}{"valid_metric": int(9)},
			// fewer than 2 fields -> no entry created
			absent:  []string{"lonely_metric"},
			wantLen: 1,
		},
		{
			name: "non-numeric value drops the metric",
			text: "string_metric NaNvalue\nokay_metric 5",
			want: map[string]interface{}{"okay_metric": int(5)},
			// "NaNvalue" parses as neither int nor float -> dropped entirely
			absent:  []string{"string_metric"},
			wantLen: 1,
		},
		{
			name: "literal NaN is a valid float (ParseFloat accepts it)",
			text: "nan_metric NaN",
			// strconv.ParseFloat("NaN") succeeds; value stored as float64 NaN.
			// We cannot equality-compare NaN, so assert presence + type below.
			want:    map[string]interface{}{}, // checked specially
			wantLen: 1,
		},
		{
			name: "negative and zero integers",
			text: "neg_metric -3\nzero_metric 0",
			want: map[string]interface{}{
				"neg_metric":  int(-3),
				"zero_metric": int(0),
			},
			wantLen: 2,
		},
		{
			name: "extra trailing fields ignored, only parts[1] used",
			text: "labeled_metric 11 extra junk",
			want: map[string]interface{}{"labeled_metric": int(11)},
			// strings.Fields gives [name, "11", "extra", "junk"]; parser uses parts[1]
			wantLen: 1,
		},
		{
			name:    "leading and trailing whitespace trimmed",
			text:    "   indented_metric   77   ",
			want:    map[string]interface{}{"indented_metric": int(77)},
			wantLen: 1,
		},
		{
			name:    "scientific notation float",
			text:    "sci_metric 1e3",
			want:    map[string]interface{}{"sci_metric": float64(1000)},
			wantLen: 1,
		},
		{
			name:    "duplicate metric name keeps last value",
			text:    "dup 1\ndup 2",
			want:    map[string]interface{}{"dup": int(2)},
			wantLen: 1,
		},
		{
			name: "mixed realistic block",
			text: "# HELP cs_info build info\n" +
				"cs_lapi_decisions_total 5\n" +
				"cs_parser_hits_total 1234\n" +
				"cs_uptime_seconds 86400.5\n" +
				"broken_line\n" +
				"text_value abc\n",
			want: map[string]interface{}{
				"cs_lapi_decisions_total": int(5),
				"cs_parser_hits_total":    int(1234),
				"cs_uptime_seconds":       float64(86400.5),
			},
			absent:  []string{"broken_line", "text_value", "#"},
			wantLen: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.parsePrometheusMetrics(tt.text)
			if err != nil {
				t.Fatalf("parsePrometheusMetrics() unexpected error: %v", err)
			}

			if len(got) != tt.wantLen {
				t.Errorf("parsePrometheusMetrics() len = %d, want %d (got=%v)", len(got), tt.wantLen, got)
			}

			for key, wantVal := range tt.want {
				gotVal, ok := got[key]
				if !ok {
					t.Errorf("missing key %q in result", key)
					continue
				}
				if gotVal != wantVal {
					t.Errorf("key %q = %v (%T), want %v (%T)", key, gotVal, gotVal, wantVal, wantVal)
				}
			}

			for _, key := range tt.absent {
				if _, ok := got[key]; ok {
					t.Errorf("key %q must NOT be present, but was: %v", key, got[key])
				}
			}

			// Special-case the literal-NaN test: assert presence and float64 type
			// (NaN != NaN, so we cannot use equality).
			if tt.name == "literal NaN is a valid float (ParseFloat accepts it)" {
				v, ok := got["nan_metric"]
				if !ok {
					t.Errorf("expected nan_metric to be present")
				} else if _, isFloat := v.(float64); !isFloat {
					t.Errorf("nan_metric type = %T, want float64", v)
				}
			}
		})
	}
}

// TestParsePrometheusMetricsValueTypePriority confirms the int-before-float
// precedence: a value that fits an int64 is stored as int, never float64.
func TestParsePrometheusMetricsValueTypePriority(t *testing.T) {
	c := &SecurityMetricsCollector{}

	got, err := c.parsePrometheusMetrics("whole_number 100")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	v, ok := got["whole_number"]
	if !ok {
		t.Fatalf("whole_number not parsed")
	}
	if _, isInt := v.(int); !isInt {
		t.Errorf("whole_number type = %T, want int (int parse must take priority over float)", v)
	}
}
