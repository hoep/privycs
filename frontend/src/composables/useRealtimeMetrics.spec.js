// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { mount } from '@vue/test-utils'

// useRealtimeMetrics opens a metrics WebSocket on mount and shapes incoming
// messages into reactive computeds. To keep tests deterministic we install a
// controllable fake WebSocket constructor with snapshot+restore (never a bare
// global assignment that leaks). buildWSUrl is the app-local config helper; we
// mock it so no real URL resolution runs. No shared lib is mocked.

vi.mock('@/config/api.js', () => ({ buildWSUrl: () => 'ws://test/ws/metrics' }))

import { useRealtimeMetrics } from './useRealtimeMetrics'

// --- Fake WebSocket --------------------------------------------------------
const sockets = []
class FakeWebSocket {
  constructor (url) {
    this.url = url
    this.readyState = 0 // CONNECTING
    this.sent = []
    this.onopen = null
    this.onmessage = null
    this.onclose = null
    this.onerror = null
    sockets.push(this)
  }
  send (data) { this.sent.push(data) }
  close (code, reason) {
    this.readyState = 3
    this.onclose && this.onclose({ code: code ?? 1000, reason })
  }
  // helpers
  open () { this.readyState = 1; this.onopen && this.onopen() }
  message (obj) { this.onmessage && this.onmessage({ data: JSON.stringify(obj) }) }
  raw (str) { this.onmessage && this.onmessage({ data: str }) }
}
FakeWebSocket.CONNECTING = 0
FakeWebSocket.OPEN = 1
FakeWebSocket.CLOSING = 2
FakeWebSocket.CLOSED = 3

let savedWS

// Mount the composable in a host so onMounted/onUnmounted run.
function setup (options) {
  let api
  const Comp = defineComponent({
    setup () { api = useRealtimeMetrics(options); return () => h('div') }
  })
  const wrapper = mount(Comp)
  return { api, wrapper, socket: sockets[sockets.length - 1] }
}

// Standard gateway system-metrics message.
function gatewayMsg (over = {}) {
  return {
    type: 'metrics',
    timestamp: '2026-01-01T00:00:00Z',
    data: {
      active_connections: 10,
      hostname: 'gw',
      cpu_cores: 8,
      cpu_usage: 12,
      memory_usage: 40,
      disk_usage: 55,
      load_average: 1.2,
      uptime_seconds: 1000,
      connected_agents: 3,
      network_bytes_received: 2048,
      network_bytes_sent: 1024,
      ...over
    }
  }
}

describe('useRealtimeMetrics', () => {
  beforeEach(() => {
    sockets.length = 0
    savedWS = globalThis.WebSocket
    globalThis.WebSocket = FakeWebSocket
    // Clear window-scoped trend caches the module reads/writes.
    ;['realtimeMetricsPrevMeasurement', 'lastKnownLatency', 'lastKnownLatencyValue',
      'lastKnownThroughput', 'vpnThroughputTrend', 'vpnLatencyTrend'].forEach(k => { delete window[k] })
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.spyOn(console, 'warn').mockImplementation(() => {})
  })
  afterEach(() => {
    globalThis.WebSocket = savedWS
    vi.restoreAllMocks()
  })

  it('connects on mount and exposes connecting state', () => {
    const { api, socket } = setup()
    expect(socket).toBeInstanceOf(FakeWebSocket)
    expect(socket.url).toBe('ws://test/ws/metrics')
    expect(api.isConnecting.value).toBe(true)
    expect(api.connectionStatus.value).toBe('connecting')
  })

  it('marks connected on open and resets the error/attempts', async () => {
    const { api, socket } = setup()
    socket.open()
    await nextTick()
    expect(api.isConnected.value).toBe(true)
    expect(api.isConnecting.value).toBe(false)
    expect(api.connectionError.value).toBeNull()
    expect(api.reconnectAttempts.value).toBe(0)
    expect(api.connectionStatus.value).toBe('connected')
  })

  it('produces null metrics before any data arrives', () => {
    const { api } = setup()
    expect(api.metrics.value).toBeNull()
    expect(api.hasMetrics.value).toBe(false)
    expect(api.systemHealth.value).toBeNull()
    expect(api.performanceMetrics.value).toBeNull()
    expect(api.currentMetrics.value).toBeNull()
  })

  it('shapes gateway system metrics into the metrics computed', async () => {
    const { api, socket } = setup()
    socket.open()
    socket.message(gatewayMsg())
    await nextTick()
    const m = api.metrics.value
    expect(m).not.toBeNull()
    expect(m.system.cpu_usage).toBe(12)
    // cpu_cores is not persisted by the gateway-system handler -> default 4.
    expect(m.system.cpu.cores).toBe(4)
    expect(m.system.memory.used_percent).toBe(40)
    expect(m.system.disk.used_percent).toBe(55)
    // Top-level network sums rx + tx.
    expect(m.network.total_traffic).toBe(3072)
    expect(api.currentMetrics.value.system.connected_agents).toBe(3)
  })

  it('ignores absurd INT64-overflow memory values (keeps last good)', async () => {
    const { api, socket } = setup()
    socket.open()
    socket.message(gatewayMsg({ memory_usage: 40 }))
    await nextTick()
    expect(api.metrics.value.system.memory.used_percent).toBe(40)
    // Overflow value > 1000 must be discarded, keeping the previous 40.
    socket.message(gatewayMsg({ memory_usage: 9_999_999 }))
    await nextTick()
    expect(api.metrics.value.system.memory.used_percent).toBe(40)
  })

  it('derives systemHealth score/status from CPU and memory load', async () => {
    const { api, socket } = setup()
    socket.open()
    socket.message(gatewayMsg({ cpu_usage: 5, memory_usage: 10 }))
    // VPN data so active_connections > 0 (no -20 penalty).
    socket.message({
      type: 'metrics', timestamp: 't',
      data: { source: 'agent', connected_peers: 2, total_peers: 2, throughput: '1 KB/s' }
    })
    await nextTick()
    const healthy = api.systemHealth.value
    expect(healthy.score).toBeGreaterThan(80)
    expect(healthy.status).toBe('excellent')
    expect(api.isHealthy.value).toBe(true)

    // Now push CPU/memory into the critical band.
    socket.message(gatewayMsg({ cpu_usage: 95, memory_usage: 99 }))
    await nextTick()
    const stressed = api.systemHealth.value
    expect(stressed.score).toBeLessThan(healthy.score)
    expect(stressed.issues).toContain('High CPU usage')
    expect(stressed.issues).toContain('Critical memory usage')
  })

  it('extracts VPN metrics and parses string throughput/latency/packet_loss', async () => {
    const { api, socket } = setup()
    socket.open()
    socket.message(gatewayMsg())
    socket.message({
      type: 'metrics', timestamp: 't',
      data: {
        metric_type: 'agent_metrics',
        connected_peers: 4,
        total_peers: 5,
        vpn_interfaces: [{ name: 'wg0' }],
        throughput: '2.5 KB/s',
        latency: '12.5 ms',
        packet_loss: '1.5%'
      }
    })
    await nextTick()
    expect(api.vpnMetrics.value.connected_peers).toBe(4)
    expect(api.vpnMetrics.value.vpn_interfaces).toHaveLength(1)
    const perf = api.metrics.value.system.vpn.performance
    expect(perf.latency_ms).toBeCloseTo(12.5)
    expect(perf.packet_loss_percent).toBeCloseTo(1.5)
    // performanceMetrics surfaces the raw vpn strings
    expect(api.performanceMetrics.value.vpn.connections).toBe(4)
    expect(api.performanceMetrics.value.vpn.throughput).toBe('2.5 KB/s')
  })

  it('sends a heartbeat ping over an OPEN socket', async () => {
    const { socket } = setup({ heartbeatInterval: 10 })
    vi.useFakeTimers()
    socket.open() // startHeartbeat scheduled with the 10ms interval
    socket.readyState = 1
    vi.advanceTimersByTime(15)
    const ping = socket.sent.map(s => JSON.parse(s)).find(m => m.type === 'ping')
    expect(ping).toBeTruthy()
    expect(ping).toHaveProperty('timestamp')
    vi.useRealTimers()
  })

  it('auto-reconnects on an unexpected close (code != 1000)', async () => {
    const { api, socket } = setup()
    socket.open()
    await nextTick()
    expect(api.isConnected.value).toBe(true)
    socket.close(1006, 'abnormal')
    await nextTick()
    expect(api.isConnected.value).toBe(false)
    // A reconnect attempt was scheduled.
    expect(api.reconnectAttempts.value).toBeGreaterThanOrEqual(1)
  })

  it('disconnect() closes cleanly and tears down state', async () => {
    const { api, socket } = setup()
    socket.open()
    await nextTick()
    api.disconnect()
    expect(socket.readyState).toBe(3)
    expect(api.isConnected.value).toBe(false)
    expect(api.isConnecting.value).toBe(false)
  })

  it('swallows malformed JSON messages without throwing', async () => {
    const { api, socket } = setup()
    socket.open()
    expect(() => socket.raw('not-json{')).not.toThrow()
    await nextTick()
    expect(api.metrics.value).toBeNull()
  })

  it('getMetricColorClass maps thresholds to theme-token classes', () => {
    const { api } = setup()
    const f = api.getMetricColorClass
    expect(f('cpu', 95)).toBe('text-error-400')
    expect(f('cpu', 10)).toBe('')
    expect(f('memory', 99)).toBe('text-error-400')
    expect(f('disk', 85)).toBe('text-warning-400')
    expect(f('vpn_connections', 0)).toBe('text-error-400')
    expect(f('packet_loss', 10)).toBe('text-error-400')
    expect(f('latency', 200)).toBe('text-warning-400')
    expect(f('unknown', 1)).toBe('')
  })
})
