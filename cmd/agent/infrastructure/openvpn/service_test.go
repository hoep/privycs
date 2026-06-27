package openvpn

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests exercise the non-exec branches of the service-control surface:
// the instance-lookup guards, state guards, and the in-memory status/clients
// readers. The systemd/openvpn/kill exec paths are intentionally not invoked.

func TestStartInstance_Guards(t *testing.T) {
	m := newTestManager()

	t.Run("not found", func(t *testing.T) {
		res := m.StartInstance("ghost")
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not found")
	})

	t.Run("already running", func(t *testing.T) {
		m.instances["up"] = &Instance{Name: "up", Status: "active"}
		res := m.StartInstance("up")
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "already running")
	})
}

func TestStopInstance_NotFound(t *testing.T) {
	m := newTestManager()
	res := m.StopInstance("ghost")
	assert.False(t, res.Success)
	assert.Contains(t, res.Error, "not found")
}

func TestStopInstance_DirectAlreadyStopped(t *testing.T) {
	m := newTestManager()
	// No SystemdUnit -> stopDirect; ProcessID<=0 and no PID file -> already stopped.
	m.instances["idle"] = &Instance{Name: "idle", ProcessID: 0}
	res := m.StopInstance("idle")
	require.True(t, res.Success)
	assert.Equal(t, "inactive", m.instances["idle"].Status)
}

func TestRestartInstance_NotFound(t *testing.T) {
	m := newTestManager()
	res := m.RestartInstance("ghost")
	assert.False(t, res.Success)
	assert.Contains(t, res.Error, "not found")
}

func TestReloadInstance_Guards(t *testing.T) {
	m := newTestManager()

	t.Run("not found", func(t *testing.T) {
		res := m.ReloadInstance("ghost")
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not found")
	})

	t.Run("not running when no pid", func(t *testing.T) {
		m.instances["noproc"] = &Instance{Name: "noproc", ProcessID: 0}
		res := m.ReloadInstance("noproc")
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not running")
	})
}

func TestEnableAutostart_NotFound(t *testing.T) {
	m := newTestManager()
	res := m.EnableAutostart("ghost")
	assert.False(t, res.Success)
	assert.Contains(t, res.Error, "not found")
}

func TestDisableAutostart_Guards(t *testing.T) {
	m := newTestManager()

	t.Run("not found", func(t *testing.T) {
		res := m.DisableAutostart("ghost")
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not found")
	})

	t.Run("no unit is already disabled", func(t *testing.T) {
		m.instances["nounit"] = &Instance{Name: "nounit", SystemdUnit: ""}
		res := m.DisableAutostart("nounit")
		assert.True(t, res.Success)
	})
}

func TestKillClient_Guards(t *testing.T) {
	m := newTestManager()

	t.Run("instance not found", func(t *testing.T) {
		res := m.KillClient(&KillClientCommand{InterfaceName: "ghost", CommonName: "c"})
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not found")
	})

	t.Run("management interface not configured", func(t *testing.T) {
		m.instances["vpn0"] = &Instance{Name: "vpn0", ManagementPort: 0}
		res := m.KillClient(&KillClientCommand{InterfaceName: "vpn0", CommonName: "c"})
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "management interface not configured")
	})

	t.Run("propagates management send failure", func(t *testing.T) {
		// Management Send is an unimplemented stub returning a failure; a
		// configured port routes through it and surfaces that error.
		m.instances["vpn1"] = &Instance{
			Name: "vpn1", ManagementPort: 7505, ManagementAddress: "127.0.0.1",
		}
		res := m.KillClient(&KillClientCommand{InterfaceName: "vpn1", CommonName: "c"})
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not implemented")
	})
}

func TestManagementClientSend_StubReturnsNotImplemented(t *testing.T) {
	mc := &ManagementClient{Address: "127.0.0.1", Port: 7505}
	resp := mc.Send(&ManagementCommand{Command: "kill", Args: []string{"c"}})
	require.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "not implemented")
}

func TestGetStatus_ReturnsCopy(t *testing.T) {
	m := newTestManager()
	m.instanceStatuses["vpn0"] = &InstanceStatus{Name: "vpn0", Status: "active"}
	m.instanceStatuses["vpn1"] = &InstanceStatus{Name: "vpn1", Status: "inactive"}

	status := m.GetStatus()
	require.Len(t, status, 2)
	assert.Equal(t, "active", status["vpn0"].Status)
	assert.Equal(t, "inactive", status["vpn1"].Status)

	// Mutating the returned map must not affect internal tracking.
	delete(status, "vpn0")
	assert.Contains(t, m.instanceStatuses, "vpn0")
}

func TestGetStatus_Empty(t *testing.T) {
	m := newTestManager()
	assert.Empty(t, m.GetStatus())
}

func TestGetClients_GroupsByInstance(t *testing.T) {
	m := newTestManager()
	m.instanceStatuses["vpn0"] = &InstanceStatus{
		Name: "vpn0",
		Clients: map[string]*ClientStatus{
			"a": {CommonName: "a"},
			"b": {CommonName: "b"},
		},
	}
	m.instanceStatuses["vpn1"] = &InstanceStatus{Name: "vpn1", Clients: map[string]*ClientStatus{}}

	clients := m.GetClients()
	require.Len(t, clients, 2)
	assert.Len(t, clients["vpn0"], 2)
	assert.Empty(t, clients["vpn1"])
}

func TestCheckSystemdStatus_NotFound(t *testing.T) {
	m := newTestManager()
	_, err := m.CheckSystemdStatus("ghost")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}
