package openvpn

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTempManager returns a manager whose config/PKI directories live inside a
// fresh temp dir so the filesystem-touching methods can be exercised without
// root or polluting the host.
func newTempManager(t *testing.T) *OpenVPNManager {
	t.Helper()
	root := t.TempDir()
	return NewOpenVPNManager("agent-temp",
		filepath.Join(root, "openvpn"),
		filepath.Join(root, "pki"))
}

// recordingWS captures metric pushes so sendMetricsToGateway can be asserted on
// without a real WebSocket.
type recordingWS struct {
	metrics map[string]int
	events  map[string]int
}

func newRecordingWS() *recordingWS {
	return &recordingWS{metrics: map[string]int{}, events: map[string]int{}}
}

func (r *recordingWS) SendMetrics(metricsType string, _ interface{}) error {
	r.metrics[metricsType]++
	return nil
}

func (r *recordingWS) SendEvent(eventType string, _ interface{}) error {
	r.events[eventType]++
	return nil
}

func TestEnsureDirectories(t *testing.T) {
	m := newTempManager(t)
	require.NoError(t, m.ensureDirectories())

	for _, dir := range []string{
		m.configDir,
		filepath.Join(m.configDir, "server"),
		filepath.Join(m.configDir, "client"),
		m.pkiDir,
	} {
		info, err := os.Stat(dir)
		require.NoError(t, err, "directory %s should exist", dir)
		assert.True(t, info.IsDir())
	}

	// Idempotent: calling again succeeds.
	require.NoError(t, m.ensureDirectories())
}

func TestLoadExistingInstances(t *testing.T) {
	t.Run("missing server dir is a noop", func(t *testing.T) {
		m := newTempManager(t)
		require.NoError(t, m.loadExistingInstances())
		assert.Empty(t, m.instances)
	})

	t.Run("loads only .conf files", func(t *testing.T) {
		m := newTempManager(t)
		serverDir := filepath.Join(m.configDir, "server")
		require.NoError(t, os.MkdirAll(serverDir, 0750))
		require.NoError(t, os.WriteFile(filepath.Join(serverDir, "vpn0.conf"), []byte("dev tun\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(serverDir, "vpn1.conf"), []byte("dev tun\n"), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(serverDir, "notes.txt"), []byte("ignore"), 0600))
		require.NoError(t, os.MkdirAll(filepath.Join(serverDir, "subdir"), 0750))

		require.NoError(t, m.loadExistingInstances())
		assert.Len(t, m.instances, 2)
		require.Contains(t, m.instances, "vpn0")
		assert.Equal(t, "unknown", m.instances["vpn0"].Status)
		assert.Equal(t, filepath.Join(serverDir, "vpn0.conf"), m.instances["vpn0"].ConfigFilePath)
		assert.Contains(t, m.instances, "vpn1")
		assert.NotContains(t, m.instances, "notes")
	})
}

func TestWritePKIFiles(t *testing.T) {
	m := newTempManager(t)
	cmd := &CreateInstanceCommand{
		Name:        "vpn0",
		CACert:      "CA-CERT",
		ServerCert:  "SERVER-CERT",
		ServerKey:   "SERVER-KEY",
		DHParams:    "DH",
		TLSAuthKey:  "TA",
		TLSCryptKey: "TC",
		CRL:         "CRL",
	}

	require.NoError(t, m.writePKIFiles(cmd))

	base := filepath.Join(m.pkiDir, "vpn0")
	cases := map[string]string{
		filepath.Join(base, "ca.crt"):     "CA-CERT",
		filepath.Join(base, "server.crt"): "SERVER-CERT",
		filepath.Join(base, "server.key"): "SERVER-KEY",
		filepath.Join(base, "dh.pem"):     "DH",
		filepath.Join(base, "ta.key"):     "TA",
		filepath.Join(base, "tc.key"):     "TC",
		filepath.Join(base, "crl.pem"):    "CRL",
	}
	for path, want := range cases {
		got, err := os.ReadFile(path) // #nosec G304 -- test-controlled temp path
		require.NoError(t, err)
		assert.Equal(t, want, string(got))
	}

	// Config paths back-filled on the command.
	assert.Equal(t, filepath.Join(base, "ca.crt"), cmd.Config.CACertPath)
	assert.Equal(t, filepath.Join(base, "server.crt"), cmd.Config.ServerCertPath)
	assert.Equal(t, filepath.Join(base, "server.key"), cmd.Config.ServerKeyPath)
	assert.Equal(t, filepath.Join(base, "dh.pem"), cmd.Config.DHParamsPath)
	assert.Equal(t, filepath.Join(base, "ta.key"), cmd.Config.TLSAuthKeyPath)
	assert.Equal(t, filepath.Join(base, "tc.key"), cmd.Config.TLSCryptKeyPath)
	assert.Equal(t, filepath.Join(base, "crl.pem"), cmd.Config.CRLPath)
}

func TestWritePKIFiles_OmitsEmptyMaterial(t *testing.T) {
	m := newTempManager(t)
	cmd := &CreateInstanceCommand{Name: "bare", CACert: "CA"}
	require.NoError(t, m.writePKIFiles(cmd))

	base := filepath.Join(m.pkiDir, "bare")
	_, err := os.Stat(filepath.Join(base, "ca.crt"))
	require.NoError(t, err)
	// Absent material leaves no file and no back-filled path.
	_, err = os.Stat(filepath.Join(base, "server.key"))
	assert.True(t, os.IsNotExist(err))
	assert.Empty(t, cmd.Config.ServerKeyPath)
}

func TestGenerateConfigFile_ServerAndClientLocations(t *testing.T) {
	m := newTempManager(t)
	require.NoError(t, m.ensureDirectories())

	serverPath, err := m.generateConfigFile(&CreateInstanceCommand{
		Name:   "srv",
		Config: Instance{Name: "srv", Type: "server", Protocol: "udp", DeviceType: "tun"},
	})
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(m.configDir, "server", "srv.conf"), serverPath)
	content, err := os.ReadFile(serverPath) // #nosec G304 -- test-controlled temp path
	require.NoError(t, err)
	assert.Contains(t, string(content), "dev tun")

	clientPath, err := m.generateConfigFile(&CreateInstanceCommand{
		Name:   "cli",
		Config: Instance{Name: "cli", Type: "client", Protocol: "tcp", DeviceType: "tun"},
	})
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(m.configDir, "client", "cli.conf"), clientPath)
}

func TestCreateInstance(t *testing.T) {
	m := newTempManager(t)
	require.NoError(t, m.ensureDirectories())

	t.Run("rejects empty name", func(t *testing.T) {
		res := m.CreateInstance(&CreateInstanceCommand{Name: ""})
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "name required")
	})

	t.Run("creates and tracks instance", func(t *testing.T) {
		res := m.CreateInstance(&CreateInstanceCommand{
			Name:       "vpn0",
			CACert:     "CA",
			ServerCert: "CERT",
			ServerKey:  "KEY",
			Config: Instance{
				Type: "server", Protocol: "udp", DeviceType: "tun", ListenPort: 1194,
			},
		})
		require.True(t, res.Success, res.Error)
		data := res.Data.(map[string]interface{})
		assert.Equal(t, "vpn0", data["name"])

		inst, ok := m.GetInstance("vpn0")
		require.True(t, ok)
		assert.Equal(t, "inactive", inst.Status)
		assert.NotEmpty(t, inst.ConfigFilePath)
		// PKI paths back-filled and config file written.
		assert.Contains(t, inst.CACertPath, "ca.crt")
		_, err := os.Stat(inst.ConfigFilePath)
		assert.NoError(t, err)
	})

	t.Run("rejects duplicate", func(t *testing.T) {
		res := m.CreateInstance(&CreateInstanceCommand{
			Name:   "vpn0",
			Config: Instance{Type: "server", Protocol: "udp", DeviceType: "tun"},
		})
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "already exists")
	})
}

func TestUpdateInstance(t *testing.T) {
	m := newTempManager(t)
	m.instances["vpn0"] = &Instance{Name: "vpn0", MaxClients: 10}

	t.Run("not found", func(t *testing.T) {
		res := m.UpdateInstance(&UpdateInstanceCommand{Name: "ghost"})
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not found")
	})

	t.Run("applies updates and flags restart", func(t *testing.T) {
		res := m.UpdateInstance(&UpdateInstanceCommand{
			Name: "vpn0",
			Config: map[string]interface{}{
				"max_clients":   float64(50),
				"log_verbosity": float64(4),
				"push_routes":   []interface{}{"10.0.0.0 255.0.0.0"},
				"push_dns":      []interface{}{"1.1.1.1"},
			},
		})
		require.True(t, res.Success, res.Error)
		data := res.Data.(map[string]interface{})
		assert.Equal(t, true, data["restart_needed"])

		inst, _ := m.GetInstance("vpn0")
		assert.Equal(t, 50, inst.MaxClients)
		assert.Equal(t, 4, inst.LogVerbosity)
		assert.Equal(t, []string{"10.0.0.0 255.0.0.0"}, inst.PushRoutes)
		assert.Equal(t, []string{"1.1.1.1"}, inst.PushDNS)
	})
}

func TestApplyConfigUpdates_IgnoresUnknownAndWrongTypes(t *testing.T) {
	m := newTempManager(t)
	inst := &Instance{MaxClients: 7, KeepaliveInterval: 1, KeepaliveTimeout: 2}
	err := m.applyConfigUpdates(inst, map[string]interface{}{
		"max_clients":        "not-a-number", // wrong type ignored
		"keepalive_interval": float64(11),
		"keepalive_timeout":  float64(22),
		"unknown_field":      float64(99), // unknown key ignored
	})
	require.NoError(t, err)
	assert.Equal(t, 7, inst.MaxClients) // unchanged: wrong type
	assert.Equal(t, 11, inst.KeepaliveInterval)
	assert.Equal(t, 22, inst.KeepaliveTimeout)
}

func TestDeleteInstance(t *testing.T) {
	m := newTempManager(t)
	require.NoError(t, m.ensureDirectories())

	t.Run("not found", func(t *testing.T) {
		res := m.DeleteInstance("ghost")
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not found")
	})

	t.Run("refuses while active", func(t *testing.T) {
		m.instances["running"] = &Instance{Name: "running", Status: "active"}
		res := m.DeleteInstance("running")
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "stop it first")
		_, ok := m.GetInstance("running")
		assert.True(t, ok, "instance must remain tracked")
	})

	t.Run("removes inactive instance and config file", func(t *testing.T) {
		cfgPath := filepath.Join(m.configDir, "server", "gone.conf")
		require.NoError(t, os.WriteFile(cfgPath, []byte("dev tun\n"), 0600))
		m.instances["gone"] = &Instance{Name: "gone", Status: "inactive", ConfigFilePath: cfgPath}
		m.instanceStatuses["gone"] = &InstanceStatus{Name: "gone"}

		res := m.DeleteInstance("gone")
		require.True(t, res.Success)
		_, ok := m.GetInstance("gone")
		assert.False(t, ok)
		_, ok = m.GetInstanceStatus("gone")
		assert.False(t, ok)
		_, err := os.Stat(cfgPath)
		assert.True(t, os.IsNotExist(err))
	})
}

func TestUpdateClientCCD(t *testing.T) {
	m := newTempManager(t)

	t.Run("instance not found", func(t *testing.T) {
		res := m.UpdateClientCCD(&UpdateClientCCDCommand{InterfaceName: "ghost"})
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "not found")
	})

	t.Run("ccd dir not configured", func(t *testing.T) {
		m.instances["noccd"] = &Instance{Name: "noccd"}
		res := m.UpdateClientCCD(&UpdateClientCCDCommand{InterfaceName: "noccd"})
		assert.False(t, res.Success)
		assert.Contains(t, res.Error, "CCD directory not configured")
	})

	t.Run("writes ccd file", func(t *testing.T) {
		ccdDir := filepath.Join(t.TempDir(), "ccd")
		require.NoError(t, os.MkdirAll(ccdDir, 0750))
		m.instances["vpn0"] = &Instance{Name: "vpn0", CCDDir: ccdDir}

		res := m.UpdateClientCCD(&UpdateClientCCDCommand{
			InterfaceName: "vpn0",
			Config: ClientConfig{
				CommonName:   "client-a",
				IfconfigPush: "10.8.0.5 255.255.255.0",
			},
		})
		require.True(t, res.Success, res.Error)
		data := res.Data.(map[string]interface{})
		ccdPath := data["ccd_path"].(string)
		content, err := os.ReadFile(ccdPath) // #nosec G304 -- test-controlled temp path
		require.NoError(t, err)
		assert.Contains(t, string(content), "ifconfig-push 10.8.0.5 255.255.255.0")
	})
}

func TestGetInstanceStatusInternal(t *testing.T) {
	m := newTempManager(t)

	t.Run("no pid stays unknown", func(t *testing.T) {
		st := m.getInstanceStatusInternal(&Instance{Name: "x"})
		assert.Equal(t, "unknown", st.Status)
		assert.NotNil(t, st.Clients)
	})

	t.Run("dead pid becomes inactive and is cleared", func(t *testing.T) {
		// PID 0x7FFFFFFE is exceedingly unlikely to be a live process; the
		// running-process probe (Signal(nil)) reports it as not running.
		inst := &Instance{Name: "dead", ProcessID: 2147483646}
		st := m.getInstanceStatusInternal(inst)
		assert.Equal(t, "inactive", st.Status)
		assert.Equal(t, 0, inst.ProcessID)
	})
}

func TestIsProcessRunning(t *testing.T) {
	m := newTempManager(t)
	// Non-positive PIDs short-circuit to false before any syscall.
	assert.False(t, m.isProcessRunning(0))
	assert.False(t, m.isProcessRunning(-5))
	// A PID that is not a live process is reported as not running.
	assert.False(t, m.isProcessRunning(2147483646))
}

func TestUpdateAllInstanceStatuses(t *testing.T) {
	m := newTempManager(t)
	m.instances["a"] = &Instance{Name: "a"}
	m.instances["b"] = &Instance{Name: "b", ProcessID: 2147483646}

	m.updateAllInstanceStatuses()

	require.Contains(t, m.instanceStatuses, "a")
	require.Contains(t, m.instanceStatuses, "b")
	// No live process => "a" stays unknown (no pid), "b" reads inactive.
	assert.Equal(t, "unknown", m.instanceStatuses["a"].Status)
	assert.Equal(t, "inactive", m.instanceStatuses["b"].Status)
	assert.Equal(t, 0, m.instances["b"].ProcessID)
}

func TestCollectTrafficMetrics(t *testing.T) {
	m := newTempManager(t)
	since := time.Now().Add(-time.Hour)
	m.instanceStatuses["vpn0"] = &InstanceStatus{
		Name: "vpn0",
		Clients: map[string]*ClientStatus{
			"client-a": {
				CommonName: "client-a", RealAddress: "203.0.113.1:1194",
				VirtualAddress: "10.8.0.5", BytesReceived: 100, BytesSent: 200,
				ConnectedSince: since,
			},
		},
	}
	// Instance with nil Clients map must be skipped without panic.
	m.instanceStatuses["vpn1"] = &InstanceStatus{Name: "vpn1"}

	metrics := m.CollectTrafficMetrics()
	require.Len(t, metrics, 1)
	assert.Equal(t, "agent-temp", metrics[0].AgentID)
	assert.Equal(t, "vpn0", metrics[0].InterfaceName)
	assert.Equal(t, "client-a", metrics[0].CommonName)
	assert.Equal(t, int64(100), metrics[0].BytesReceived)
	assert.True(t, metrics[0].IsConnected)
	require.NotNil(t, metrics[0].ConnectedSince)
}

func TestCollectInterfaceMetrics(t *testing.T) {
	m := newTempManager(t)
	m.instanceStatuses["vpn0"] = &InstanceStatus{
		Name: "vpn0", Status: "active", ConnectedClients: 2,
		TotalBytesIn: 1000, TotalBytesOut: 2000, UptimeSeconds: 42,
		Clients: map[string]*ClientStatus{"a": {}, "b": {}},
	}

	metrics := m.CollectInterfaceMetrics()
	require.Len(t, metrics, 1)
	assert.Equal(t, "vpn0", metrics[0].InterfaceName)
	assert.Equal(t, "active", metrics[0].Status)
	assert.Equal(t, 2, metrics[0].ConnectedClients)
	assert.Equal(t, 2, metrics[0].TotalClients)
	assert.Equal(t, int64(1000), metrics[0].TotalBytesIn)
	assert.Equal(t, 42, metrics[0].UptimeSeconds)
}

func TestSendMetricsToGateway(t *testing.T) {
	t.Run("no ws agent is a noop", func(t *testing.T) {
		m := newTempManager(t)
		assert.NotPanics(t, func() { m.sendMetricsToGateway() })
	})

	t.Run("pushes traffic and interface metrics", func(t *testing.T) {
		m := newTempManager(t)
		ws := newRecordingWS()
		m.SetWebSocketAgent(ws)
		m.instanceStatuses["vpn0"] = &InstanceStatus{
			Name: "vpn0", Status: "active",
			Clients: map[string]*ClientStatus{"a": {CommonName: "a"}},
		}
		m.sendMetricsToGateway()
		assert.Equal(t, 1, ws.metrics["openvpn_traffic"])
		assert.Equal(t, 1, ws.metrics["openvpn_interface"])
	})

	t.Run("no instances pushes nothing", func(t *testing.T) {
		m := newTempManager(t)
		ws := newRecordingWS()
		m.SetWebSocketAgent(ws)
		m.sendMetricsToGateway()
		assert.Equal(t, 0, ws.metrics["openvpn_traffic"])
		assert.Equal(t, 0, ws.metrics["openvpn_interface"])
	})
}

func TestCheckClientChanges_NoPanic(t *testing.T) {
	m := newTempManager(t)
	assert.NotPanics(t, m.checkClientChanges)
}

func TestSetWebSocketAgentStoresInterface(t *testing.T) {
	m := newTempManager(t)
	ws := newRecordingWS()
	m.SetWebSocketAgent(ws)
	assert.NotNil(t, m.wsAgent)
}
