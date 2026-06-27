import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// useOpenVPNWebSocket subscribes to the singleton WS via the app-local
// ./useWebSocket and surfaces handler logic over reactive Maps. We mock ONLY
// app-local collaborators:
//   - ./useWebSocket : capture (type -> handler) registrations from on()
//   - ./useToast     : observe notification side-effects
// No shared lib (vue, pinia, axios, ...) is mocked.
const handlers = new Map()
const onMock = vi.fn((type, fn) => {
  handlers.set(type, fn)
  return () => handlers.delete(type)
})
vi.mock('./useWebSocket', () => ({
  useWebSocket: () => ({ connected: { value: false }, on: onMock })
}))

const toast = { success: vi.fn(), info: vi.fn(), warning: vi.fn(), error: vi.fn() }
vi.mock('./useToast', () => ({ useToast: () => toast }))

import { useOpenVPNWebSocket } from './useOpenVPNWebSocket'

// Dispatch a message to the registered handler for a given event type.
function emit (type, data) {
  const fn = handlers.get(type)
  if (!fn) throw new Error(`no handler registered for ${type}`)
  fn(data)
}

describe('useOpenVPNWebSocket', () => {
  let api
  beforeEach(() => {
    handlers.clear()
    onMock.mockClear()
    Object.values(toast).forEach(fn => fn.mockReset())
    api = useOpenVPNWebSocket({ showToasts: true })
    api.clearState()
    api.subscribe()
  })
  afterEach(() => {
    api.unsubscribe()
    vi.clearAllMocks()
  })

  it('subscribes to all six OpenVPN event types', () => {
    const types = onMock.mock.calls.map(c => c[0]).sort()
    expect(types).toEqual([
      'openvpn_client_connected',
      'openvpn_client_disconnected',
      'openvpn_client_stats',
      'openvpn_interface_status',
      'openvpn_metrics',
      'openvpn_status_sync'
    ])
    expect(api.isSubscribed.value).toBe(true)
  })

  it('records interface status updates and fires a success toast when active', () => {
    emit('openvpn_interface_status', {
      interface_id: 7,
      interface_name: 'ovpn0',
      agent_id: 'a1',
      status: 'active',
      connected_client_count: 2
    })
    const iface = api.getInterface(7)
    expect(iface.interfaceName).toBe('ovpn0')
    expect(iface.status).toBe('active')
    expect(iface.connectedClients).toBe(2)
    expect(api.activeInterfacesCount.value).toBe(1)
    expect(toast.success).toHaveBeenCalledOnce()
  })

  it('ignores interface status updates without an interface_id', () => {
    emit('openvpn_interface_status', { status: 'active' })
    expect(api.interfaceList.value).toHaveLength(0)
  })

  it('adds a connected client and increments the interface client count', () => {
    emit('openvpn_interface_status', { interface_id: 1, interface_name: 'ovpn0', status: 'active' })
    emit('openvpn_client_connected', {
      interface_id: 1,
      interface_name: 'ovpn0',
      client_id: 50,
      client_name: 'laptop',
      common_name: 'laptop',
      real_address: '1.2.3.4',
      virtual_address: '10.8.0.2'
    })
    expect(api.totalConnectedClients.value).toBe(1)
    expect(api.connectedClients.value[0].clientName).toBe('laptop')
    expect(api.getInterface(1).connectedClients).toBe(1)
    expect(toast.success).toHaveBeenCalled()
  })

  it('marks a client disconnected and decrements the interface count', () => {
    emit('openvpn_interface_status', { interface_id: 1, interface_name: 'ovpn0', status: 'active' })
    emit('openvpn_client_connected', { interface_id: 1, client_id: 50, client_name: 'laptop' })
    emit('openvpn_client_disconnected', {
      interface_id: 1,
      interface_name: 'ovpn0',
      client_id: 50,
      client_name: 'laptop',
      bytes_received: 999,
      bytes_sent: 111,
      duration: 60
    })
    expect(api.totalConnectedClients.value).toBe(0)
    expect(api.getInterface(1).connectedClients).toBe(0)
    const client = api.clientList.value.find(c => c.id === 50)
    expect(client.isConnected).toBe(false)
    expect(client.bytesReceived).toBe(999)
    expect(toast.info).toHaveBeenCalled()
  })

  it('updates per-client traffic stats from a stats batch', () => {
    emit('openvpn_client_connected', { interface_id: 2, client_name: 'phone' })
    emit('openvpn_client_stats', {
      interface_id: 2,
      clients: [{ client_name: 'phone', bytes_received: 1000, bytes_sent: 2000 }]
    })
    const client = api.getInterfaceClients(2).find(c => c.clientName === 'phone')
    expect(client.bytesReceived).toBe(1000)
    expect(client.bytesSent).toBe(2000)
  })

  it('processes a full status sync: disconnects absent clients and upserts interfaces', () => {
    emit('openvpn_client_connected', { interface_id: 3, client_name: 'alpha' })
    emit('openvpn_client_connected', { interface_id: 3, client_name: 'beta' })
    emit('openvpn_status_sync', {
      connected_clients: ['alpha'],
      interfaces: [{ id: 3, name: 'ovpn3', status: 'active', connected_clients: ['alpha'] }]
    })
    const beta = api.getInterfaceClients(3).find(c => c.clientName === 'beta')
    const alpha = api.getInterfaceClients(3).find(c => c.clientName === 'alpha')
    expect(beta.isConnected).toBe(false)
    expect(alpha.isConnected).toBe(true)
    expect(api.getInterface(3).interfaceName).toBe('ovpn3')
    expect(api.getInterface(3).connectedClients).toBe(1)
  })

  it('stores interface metrics keyed by interface id', () => {
    emit('openvpn_metrics', {
      interface_id: 9,
      throughput: 500,
      latency_ms: 12,
      packet_loss: 0.1,
      bytes_in: 100,
      bytes_out: 200,
      connected_clients: 4
    })
    const m = api.getInterfaceMetrics(9)
    expect(m.throughput).toBe(500)
    expect(m.latencyMs).toBe(12)
    expect(m.connectedClients).toBe(4)
  })

  it('updateInterfaceState / updateClientState upsert manually and clearState wipes all', () => {
    api.updateInterfaceState({ id: 11, interface_name: 'ovpnX', agent_id: 'z', status: 'stopped', connected_clients: 0 })
    api.updateClientState({ id: 77, interface_id: 11, client_name: 'mgr', is_connected: true, bytes_received: 5 })
    expect(api.getInterface(11).interfaceName).toBe('ovpnX')
    expect(api.clientList.value.find(c => c.id === 77).isConnected).toBe(true)

    api.clearState()
    expect(api.interfaceList.value).toHaveLength(0)
    expect(api.clientList.value).toHaveLength(0)
    expect(api.lastUpdate.value).toBeNull()
  })

  it('unsubscribe removes all registered handlers', () => {
    api.unsubscribe()
    expect(handlers.size).toBe(0)
    expect(api.isSubscribed.value).toBe(false)
  })
})
