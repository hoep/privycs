//go:build !windows

package main

// getWindowsTrafficStats is a no-op on non-Windows platforms.
// Linux/macOS get traffic stats from protocol-specific tools (wg show, etc.)
func getWindowsTrafficStats(adapterName string) (rx, tx int64) {
	return 0, 0
}
