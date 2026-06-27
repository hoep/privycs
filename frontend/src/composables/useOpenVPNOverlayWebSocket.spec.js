import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// useOpenVPNOverlayWebSocket manages OpenVPN exit/health/unified-routing state.
// We mock ONLY the app-local collaborators (./useWebSocket, ./useToast); no
// shared lib is mocked. on() registers (type -> handler) so the test can emit.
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

import { useOpenVPNOverlayWebSocket } from './useOpenVPNOverlayWebSocket'

function emit (type, data) {
  const fn = handlers.get(type)
  if (!fn) throw new Error(`no handler registered for ${type}`)
  fn(data)
}

describe('useOpenVPNOverlayWebSocket', () => {
  let api
  beforeEach(() => {
    handlers.clear()
    onMock.mockClear()
    Object.values(toast).forEach(fn => fn.mockReset())
    api = useOpenVPNOverlayWebSocket({ showToasts: true })
    api.clearState()
    api.subscribe()
  })
  afterEach(() => {
    api.unsubscribe()
    vi.clearAllMocks()
  })

  it('subscribes to the five overlay event types', () => {
    const types = onMock.mock.calls.map(c => c[0]).sort()
    expect(types).toEqual([
      'ovpn_overlay_activation_result',
      'ovpn_overlay_deactivation_result',
      'ovpn_overlay_exit_status',
      'ovpn_overlay_full_sync',
      'ovpn_overlay_health_check'
    ])
  })

  it('derives healthy status from status+namespace+openvpn flags and populates unified routing', () => {
    emit('ovpn_overlay_exit_status', {
      exit_id: 1, exit_name: 'us-east', status: 'active',
      namespace_up: true, openvpn_up: true, latency_ms: 25
    })
    const exit = api.getExit(1)
    expect(exit.isHealthy).toBe(true)
    expect(api.getHealthStatus(1).status).toBe('healthy')
    expect(api.allUnifiedExits.value.find(e => e.id === 1).protocol).toBe('openvpn')
    expect(api.healthyExitCount.value).toBe(1)
    expect(toast.success).toHaveBeenCalledOnce()
  })

  it('flags an exit degraded when openvpn is down despite active status', () => {
    emit('ovpn_overlay_exit_status', {
      exit_id: 2, exit_name: 'eu-west', status: 'active',
      namespace_up: true, openvpn_up: false, latency_ms: 40
    })
    expect(api.getExit(2).isHealthy).toBe(false)
    expect(api.getHealthStatus(2).status).toBe('degraded')
    expect(api.unhealthyExits.value.map(e => e.id)).toContain(2)
  })

  it('full sync upserts many exits and tracks active/healthy counts', () => {
    emit('ovpn_overlay_full_sync', {
      exits: [
        { exit_id: 10, exit_name: 'a', status: 'active', namespace_up: true, openvpn_up: true, provider_id: 5 },
        { exit_id: 11, exit_name: 'b', status: 'inactive', namespace_up: false, openvpn_up: false, provider_id: 5 }
      ]
    })
    expect(api.exitList.value).toHaveLength(2)
    expect(api.activeExitCount.value).toBe(1)
    expect(api.healthyExitCount.value).toBe(1)
    expect(api.getExitsByProvider(5)).toHaveLength(2)
    expect(api.exitsByProvider.value.get(5)).toHaveLength(2)
  })

  it('activation result success marks active, failure marks error with lastError', () => {
    emit('ovpn_overlay_activation_result', { exit_id: 3, exit_name: 'x', success: true })
    expect(api.getExit(3).status).toBe('active')
    expect(toast.success).toHaveBeenCalled()

    emit('ovpn_overlay_activation_result', { exit_id: 4, exit_name: 'y', success: false, error: 'boom' })
    expect(api.getExit(4).status).toBe('error')
    expect(api.getExit(4).lastError).toBe('boom')
    expect(toast.error).toHaveBeenCalled()
  })

  it('deactivation result success marks inactive and clears health flags', () => {
    emit('ovpn_overlay_exit_status', { exit_id: 5, exit_name: 'z', status: 'active', namespace_up: true, openvpn_up: true })
    emit('ovpn_overlay_deactivation_result', { exit_id: 5, exit_name: 'z', success: true })
    const exit = api.getExit(5)
    expect(exit.status).toBe('inactive')
    expect(exit.namespaceUp).toBe(false)
    expect(exit.isHealthy).toBe(false)
    expect(toast.info).toHaveBeenCalled()
  })

  it('health check updates health status and the exit health flag', () => {
    emit('ovpn_overlay_exit_status', { exit_id: 6, exit_name: 'h', status: 'active', namespace_up: true, openvpn_up: true })
    emit('ovpn_overlay_health_check', { exit_id: 6, exit_name: 'h', healthy: false, latency_ms: 300, error: 'timeout' })
    expect(api.getHealthStatus(6).status).toBe('unhealthy')
    expect(api.getHealthStatus(6).error).toBe('timeout')
    expect(api.getExit(6).isHealthy).toBe(false)
  })

  it('addWireGuardExit and getBestExit pick the lowest-latency healthy exit across protocols', () => {
    emit('ovpn_overlay_exit_status', { exit_id: 20, exit_name: 'ov', status: 'active', namespace_up: true, openvpn_up: true, latency_ms: 80 })
    api.addWireGuardExit({ id: 99, peerName: 'wg', status: 'active', latencyMs: 20 })

    const best = api.getBestExit('any')
    expect(best.id).toBe(99)
    expect(best.protocol).toBe('wireguard')

    const bestOvpn = api.getBestExit('openvpn')
    expect(bestOvpn.id).toBe(20)
  })

  it('getBestExit returns null when no healthy exits exist', () => {
    expect(api.getBestExit('any')).toBeNull()
  })

  it('updateExitState upserts from API shape and clearState wipes everything', () => {
    api.updateExitState({ id: 30, exit_name: 'api', provider_id: 1, is_active: true, health_status: 'healthy', namespace_name: 'ns0', latency_ms: 10 })
    const exit = api.getExit(30)
    expect(exit.status).toBe('active')
    expect(exit.isHealthy).toBe(true)
    expect(api.allUnifiedExits.value.find(e => e.id === 30)).toBeDefined()

    api.clearState()
    expect(api.exitList.value).toHaveLength(0)
    expect(api.allUnifiedExits.value).toHaveLength(0)
    expect(api.lastUpdate.value).toBeNull()
  })

  it('ignores malformed payloads and unsubscribe clears handlers', () => {
    expect(() => emit('ovpn_overlay_exit_status', {})).not.toThrow()
    expect(() => emit('ovpn_overlay_full_sync', null)).not.toThrow()
    expect(api.exitList.value).toHaveLength(0)

    api.unsubscribe()
    expect(handlers.size).toBe(0)
    expect(api.isSubscribed.value).toBe(false)
  })
})
