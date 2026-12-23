package main

import (
	"math"
	"testing"
)

func TestStorableCPUPercent(t *testing.T) {
	for in, want := range map[float64]float64{3.4: 3.4, 0: 0, -5: 0, 12345: maxStorableCPUPercent, math.Inf(1): maxStorableCPUPercent} {
		if got := storableCPUPercent(in); got != want {
			t.Errorf("storableCPUPercent(%v) = %v, want %v", in, got, want)
		}
	}
	if storableCPUPercent(math.NaN()) != 0 {
		t.Error("NaN must become 0")
	}
}
