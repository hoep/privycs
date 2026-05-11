package main

// ============================================================================
// WG / AWG variant-aware tool dispatch
// ============================================================================
//
// `wg show` and `awg show` use separate netlink families: each tool is blind
// to the other variant's interfaces and returns "Operation not supported"
// when asked about an interface of the wrong type.
//
// For per-interface state queries (endpoint IP, handshake check, peer dump,
// etc.) callers don't usually know the variant in advance. The helpers below
// dispatch transparently by trying wg first and falling back to awg if wg
// reports the interface as unsupported.
//
// Cost: one extra subprocess call for AWG interfaces (which are rare today).
// If profiling ever shows this matters, a per-interface variant cache could
// be layered in front. For now simplicity wins.

// wgShowInterface runs `wg show <iface> [args...]` and falls back to
// `awg show <iface> [args...]` if wg returns an error. Returns the output of
// whichever tool succeeded, or the original wg error if both failed.
//
// If namespace is non-empty the call is wrapped in `ip netns exec <ns> ...`.
func wgShowInterface(namespace, iface string, extraArgs ...string) ([]byte, error) {
	// Build base args: [show, iface, ...extraArgs]
	baseArgs := make([]string, 0, 2+len(extraArgs))
	baseArgs = append(baseArgs, "show", iface)
	baseArgs = append(baseArgs, extraArgs...)

	// First attempt: wg
	wgOut, wgErr := runShowTool(namespace, "wg", baseArgs)
	if wgErr == nil {
		return wgOut, nil
	}

	// Fallback: awg (silent on systems without awg binary)
	awgOut, awgErr := runShowTool(namespace, "awg", baseArgs)
	if awgErr == nil {
		return awgOut, nil
	}

	// Neither matched. Return wg error and output as the canonical failure.
	return wgOut, wgErr
}

// runShowTool wraps execCommand with optional `ip netns exec <ns> ...` prefix.
// tool is "wg" or "awg".
func runShowTool(namespace, tool string, args []string) ([]byte, error) {
	if namespace == "" {
		cmdArgs := append([]string{}, args...)
		c := execCommand(tool, cmdArgs...) // #nosec G204 -- args are from controlled callers
		return c.Output()
	}
	// "ip netns exec <ns> <tool> <args...>"
	full := []string{"netns", "exec", namespace, tool}
	full = append(full, args...)
	c := execCommand("ip", full...) // #nosec G204 -- args are from controlled callers
	return c.Output()
}
