package main

import "strings"

// detectIsContainer reports whether the agent runs inside a container
// (LXC / docker / ...) that shares the host kernel and therefore cannot
// load kernel modules.
//
// `systemd-detect-virt --container` prints the container type (e.g. "lxc",
// "docker") or "none" on bare metal and inside a VM. On any error we
// conservatively assume host/VM (false) — fewer false "container"
// positives, and consistent with the container guard already used in
// installAmneziaWG (vpn_software_commands.go).
func detectIsContainer() bool {
	out, err := runCommand("systemd-detect-virt", "--container")
	if err != nil {
		return false
	}
	v := strings.TrimSpace(out)
	return v != "" && v != "none"
}
