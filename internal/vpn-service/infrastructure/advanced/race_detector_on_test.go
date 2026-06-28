//go:build race

package advanced

// raceEnabled is true when the test binary is built with the -race detector,
// whose instrumentation overhead makes wall-clock timing assertions meaningless.
const raceEnabled = true
