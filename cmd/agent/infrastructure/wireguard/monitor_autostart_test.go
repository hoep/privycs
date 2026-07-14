package wireguard

import (
	"os/exec"
	"testing"
)

// swapPrivCommand installs a fake `systemctl is-enabled <unit>` whose answer is
// looked up per unit name, and restores the real one afterwards.
func swapPrivCommand(t *testing.T, answers map[string]string) {
	t.Helper()
	orig := privCommand
	t.Cleanup(func() { privCommand = orig })

	privCommand = func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) == 2 && args[0] == "is-enabled" {
			return exec.Command("printf", "%s", answers[args[1]]) // "" when absent
		}
		return exec.Command("true")
	}
}

// unitAutostartEnabled must report an AmneziaWG interface as enabled even though
// the wg-quick@ probe answers first and answers "disabled".
//
// wg-quick@ and awg-quick@ are systemd TEMPLATE units: an instance always
// resolves while the template is installed, and wireguard-tools is present on
// every host that runs AmneziaWG. So `is-enabled wg-quick@awgShield1` returns
// "disabled" -- NOT the empty output that would mean "no such unit". Stopping at
// that first non-empty answer reported every AmneziaWG interface as
// autostart=false while its awg-quick@ unit was in fact enabled, and the gateway
// wrote that lie into wireguard_interfaces.autostart.
func TestUnitAutostartEnabled(t *testing.T) {
	tests := []struct {
		name    string
		iface   string
		answers map[string]string
		want    bool
	}{
		{
			name:  "AmneziaWG: wg-quick@ says disabled, awg-quick@ says enabled",
			iface: "awgShield1",
			answers: map[string]string{
				"wg-quick@awgShield1":  "disabled\n",
				"awg-quick@awgShield1": "enabled\n",
			},
			want: true,
		},
		{
			name:  "vanilla WireGuard: wg-quick@ enabled",
			iface: "wgShield1",
			answers: map[string]string{
				"wg-quick@wgShield1":  "enabled\n",
				"awg-quick@wgShield1": "disabled\n",
			},
			want: true,
		},
		{
			name:  "genuinely disabled: neither variant enabled",
			iface: "wgShield1",
			answers: map[string]string{
				"wg-quick@wgShield1":  "disabled\n",
				"awg-quick@wgShield1": "disabled\n",
			},
			want: false,
		},
		{
			name:  "awg-quick@ template absent (empty output) and wg-quick@ enabled",
			iface: "wgMobile1",
			answers: map[string]string{
				"wg-quick@wgMobile1": "enabled\n",
			},
			want: true,
		},
		{
			name:    "no unit at all",
			iface:   "wg9",
			answers: map[string]string{},
			want:    false,
		},
		{
			name:  "enabled-runtime and alias count as enabled",
			iface: "awgShield2",
			answers: map[string]string{
				"wg-quick@awgShield2":  "disabled\n",
				"awg-quick@awgShield2": "enabled-runtime\n",
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			swapPrivCommand(t, tt.answers)
			m := &WireGuardMonitor{}
			if got := m.unitAutostartEnabled(tt.iface); got != tt.want {
				t.Errorf("unitAutostartEnabled(%q) = %v, want %v", tt.iface, got, tt.want)
			}
		})
	}
}
