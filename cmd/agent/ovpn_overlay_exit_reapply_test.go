package main

import "testing"

// The OpenVPN overlay-exit update path ends here.
//
// cmd/gateway/openvpn_overlay_exits_api.go: HandleUpdateOpenVPNOverlayExit saves
// the new settings, and -- only when the exit is ACTIVE -- calls
// sendOpenVPNOverlayExitUpdate -> activateOpenVPNOverlayExitByID, which sends
// "ovpn_overlay_activate" with the regenerated config and reports
// {"re_applied": true, "live_config": "current"} when the agent replies success.
//
// The agent's handler reaches OvpnOverlayStartupManager.ActivateExit, whose
// "already running" shortcut used to fire whenever the namespace and the OpenVPN
// process were up -- which is the definition of an active exit. It returned
// success WITHOUT writing the new config or restarting OpenVPN, so the live exit
// kept running the old configuration while the API said otherwise.
//
// ovpnLiveExitIsCurrent is the gate that decides this. It may only answer "leave
// it alone" when the running exit is provably on the config being applied.

func TestOvpnLiveExitIsCurrent_ConfigChangedForcesReapply(t *testing.T) {
	// The exact production shape: exit is fully up, and its settings were just
	// changed (a different server, port, cipher -> a different config hash).
	entry := &OvpnOverlayExitEntry{
		ExitName:   "exit-nl-1",
		ConfigHash: CalculateConfigHash("client\nremote old.example.net 1194\n"),
	}
	desired := CalculateConfigHash("client\nremote new.example.net 443\n")

	if ovpnLiveExitIsCurrent(entry, true, true, desired) {
		t.Fatal("a running exit whose config changed must NOT be preserved: " +
			"ActivateExit would return success without writing the new config or " +
			"restarting OpenVPN, and the gateway would report the update as live")
	}
}

func TestOvpnLiveExitIsCurrent_UnchangedConfigPreservesConnection(t *testing.T) {
	// Re-sending the identical config (bulk retry, re-activate) must not drop a
	// working tunnel.
	config := "client\nremote nl.example.net 1194\n"
	entry := &OvpnOverlayExitEntry{
		ExitName:   "exit-nl-1",
		ConfigHash: CalculateConfigHash(config),
	}

	if !ovpnLiveExitIsCurrent(entry, true, true, CalculateConfigHash(config)) {
		t.Fatal("a running exit already on the requested config must be preserved")
	}
}

func TestOvpnLiveExitIsCurrent_NotFullyUpIsNeverCurrent(t *testing.T) {
	config := "client\nremote nl.example.net 1194\n"
	hash := CalculateConfigHash(config)
	entry := &OvpnOverlayExitEntry{ExitName: "exit-nl-1", ConfigHash: hash}

	cases := []struct {
		name             string
		namespaceRunning bool
		openvpnUp        bool
	}{
		{"namespace gone", false, true},
		{"openvpn dead", true, false},
		{"both down", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if ovpnLiveExitIsCurrent(entry, tc.namespaceRunning, tc.openvpnUp, hash) {
				t.Fatal("an exit that is not fully up is never current and must be re-applied")
			}
		})
	}
}

func TestOvpnLiveExitIsCurrent_UnknownHashIsNotCurrent(t *testing.T) {
	// A state entry without a recorded hash cannot prove what the live exit runs.
	// Claiming it is current would be the same unverified success this gate exists
	// to prevent.
	entry := &OvpnOverlayExitEntry{ExitName: "exit-nl-1"}

	if ovpnLiveExitIsCurrent(entry, true, true, CalculateConfigHash("client\n")) {
		t.Fatal("an exit with no recorded config hash must be re-applied, not assumed current")
	}
	if ovpnLiveExitIsCurrent(nil, true, true, "") {
		t.Fatal("a missing state entry is never current")
	}
}
