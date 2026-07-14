package wireguard

import (
	"os"
	"os/exec"
)

// privCommand runs a privileged command. When the agent already runs as root,
// it executes directly; otherwise it prepends sudo. Wrapping in sudo as root is
// not only unnecessary but triggers sudo's hostname resolution ("unable to
// resolve host"), which on slow DNS blocks past command timeouts and corrupts
// metric/monitor output. Mirrors cmd/agent/exec_helper.go.
//
// A var, not a func, so tests can swap it -- same as execCommand in cmd/agent.
var privCommand = func(name string, args ...string) *exec.Cmd {
	if os.Geteuid() == 0 {
		return exec.Command(name, args...) // #nosec G204 -- internal command + validated args
	}
	return exec.Command("sudo", append([]string{name}, args...)...) // #nosec G204
}
