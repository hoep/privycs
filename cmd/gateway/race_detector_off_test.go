//go:build !race

package main

// raceEnabled is false in normal (non -race) test builds. See the //go:build race
// counterpart for why timing-sensitive tests gate on this.
const raceEnabled = false
