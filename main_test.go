package main

import "testing"

// TestBasic is a basic test to ensure the test framework works
func TestBasic(t *testing.T) {
	if 1+1 != 2 {
		t.Error("Basic math test failed")
	}
}

// BenchmarkBasic is a basic benchmark
func BenchmarkBasic(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = 1 + 1
	}
}
