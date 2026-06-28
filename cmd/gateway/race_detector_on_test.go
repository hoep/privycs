//go:build race

package main

// raceEnabled is true when the test binary is built with the -race detector.
// Race instrumentation adds heavy overhead that makes wall-clock timing
// assertions meaningless, so timing-sensitive tests skip themselves when set.
const raceEnabled = true
