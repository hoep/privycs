package main

import "testing"

// TestCrowdSecParseInt verifies parseInt's type-switch conversions for the
// interface{} values returned from parsed JSON/metric payloads.
func TestCrowdSecParseInt(t *testing.T) {
	tests := []struct {
		name string
		in   interface{}
		want int
	}{
		{"int", 42, 42},
		{"int_negative", -7, -7},
		{"int64", int64(100), 100},
		{"int64_large", int64(9000000000), 9000000000},
		{"float64_whole", float64(3.0), 3},
		{"float64_truncates", float64(3.9), 3},
		{"float64_negative_truncates", float64(-2.9), -2},
		{"string_valid", "123", 123},
		{"string_negative", "-15", -15},
		{"string_invalid", "abc", 0},
		{"string_empty", "", 0},
		{"nil", nil, 0},
		{"bool_unsupported", true, 0},
		{"slice_unsupported", []int{1, 2}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseInt(tt.in); got != tt.want {
				t.Fatalf("parseInt(%#v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
