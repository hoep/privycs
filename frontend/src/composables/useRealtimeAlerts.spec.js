import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// useRealtimeAlerts is pure threshold/alerting logic. Its only collaborator is
// the app-local useToast composable (we mock that, NOT any shared lib). All
// alert state is created INSIDE the composable per call, so each useRealtimeAlerts()
// instance is independent (no module singleton to reset).
const addToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast })
}))

import { useRealtimeAlerts } from './useRealtimeAlerts'

// Build a metrics payload shaped the way monitorMetrics expects.
function metrics ({ cpu = 0, mem = 0, vpn = null, network = null } = {}) {
  const system = {
    cpu: { usage: cpu },
    memory: { used_percent: mem }
  }
  if (vpn) system.vpn = vpn
  if (network) system.network = network
  return { system }
}

describe('useRealtimeAlerts', () => {
  beforeEach(() => {
    addToast.mockReset()
  })
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('exposes the documented public surface with default thresholds', () => {
    const a = useRealtimeAlerts()
    expect(typeof a.monitorMetrics).toBe('function')
    expect(typeof a.acknowledgeAlert).toBe('function')
    expect(typeof a.dismissAlert).toBe('function')
    expect(a.config.cpuWarningThreshold).toBe(75)
    expect(a.config.cpuCriticalThreshold).toBe(90)
    expect(a.alerts.value).toEqual([])
    expect(a.systemStatus.value).toBe('healthy')
    expect(a.hasActiveAlerts.value).toBe(false)
  })

  it('honours overridden thresholds', () => {
    const a = useRealtimeAlerts({ cpuWarningThreshold: 10, memoryCriticalThreshold: 50 })
    expect(a.config.cpuWarningThreshold).toBe(10)
    expect(a.config.memoryCriticalThreshold).toBe(50)
    // override applies: cpu 12 now crosses the warning threshold
    a.monitorMetrics(metrics({ cpu: 12 }))
    expect(a.alertStats.value.warning).toBe(1)
  })

  it('raises a critical CPU alert above the critical threshold', () => {
    const a = useRealtimeAlerts()
    a.monitorMetrics(metrics({ cpu: 95 }))
    expect(a.alerts.value).toHaveLength(1)
    const alert = a.alerts.value[0]
    expect(alert.severity).toBe('critical')
    expect(alert.type).toBe('cpu_usage')
    expect(alert.message).toContain('95.0%')
    expect(a.systemStatus.value).toBe('critical')
    expect(a.criticalAlertCount.value).toBe(1)
    // critical alerts notify via toast (error type)
    expect(addToast).toHaveBeenCalledTimes(1)
    expect(addToast.mock.calls[0][0].type).toBe('error')
  })

  it('raises a warning CPU alert between thresholds and reflects it in stats', () => {
    const a = useRealtimeAlerts()
    a.monitorMetrics(metrics({ cpu: 80 }))
    expect(a.alerts.value[0].severity).toBe('warning')
    expect(a.systemStatus.value).toBe('warning')
    expect(a.alertStats.value.warning).toBe(1)
    expect(a.alertStats.value.critical).toBe(0)
    expect(a.warningAlertCount.value).toBe(1)
  })

  it('suppresses repeat alerts of the same type during the cooldown window', () => {
    const a = useRealtimeAlerts()
    a.monitorMetrics(metrics({ cpu: 95 }))
    a.monitorMetrics(metrics({ cpu: 96 }))
    // second crossing is inside cooldown -> no new alert
    expect(a.alerts.value).toHaveLength(1)
  })

  it('resolves an active alert when the metric returns below threshold', () => {
    const a = useRealtimeAlerts()
    a.monitorMetrics(metrics({ cpu: 95 }))
    expect(a.hasActiveAlerts.value).toBe(true)
    a.monitorMetrics(metrics({ cpu: 10 }))
    // active map cleared on resolution; the historical alert stays in alerts[]
    expect(a.hasActiveAlerts.value).toBe(false)
    expect(a.systemStatus.value).toBe('healthy')
    expect(a.alerts.value[0].resolved).toBe(true)
  })

  it('monitors VPN latency, packet loss and availability', () => {
    const a = useRealtimeAlerts()
    a.monitorMetrics(metrics({
      vpn: {
        active_connections: 3,
        performance: { latency: 250, packet_loss: 6, availability: 90 }
      }
    }))
    const types = a.alerts.value.map(x => x.type).sort()
    expect(types).toEqual(['vpn_high_latency', 'vpn_low_availability', 'vpn_packet_loss'])
    expect(a.alerts.value.every(x => x.severity === 'critical')).toBe(true)
  })

  it('raises a warning per down network interface and resolves when restored', () => {
    const a = useRealtimeAlerts()
    a.monitorMetrics(metrics({
      network: { interfaces: [{ name: 'eth0', status: 'down' }, { name: 'eth1', status: 'up' }] }
    }))
    expect(a.alerts.value).toHaveLength(1)
    expect(a.alerts.value[0].type).toBe('network_interface_down_eth0')
    // both back up -> resolves
    a.monitorMetrics(metrics({
      network: { interfaces: [{ name: 'eth0', status: 'up' }, { name: 'eth1', status: 'up' }] }
    }))
    expect(a.hasActiveAlerts.value).toBe(false)
  })

  it('acknowledges, dismisses and clears alerts', () => {
    const a = useRealtimeAlerts()
    a.monitorMetrics(metrics({ cpu: 95 }))
    const id = a.alerts.value[0].id

    a.acknowledgeAlert(id)
    expect(a.alerts.value[0].acknowledgedAt).toBeTypeOf('number')

    a.dismissAlert(id)
    expect(a.alerts.value).toHaveLength(0)
    expect(a.hasActiveAlerts.value).toBe(false)

    // clearAllAlerts wipes everything
    a.monitorMetrics(metrics({ mem: 99 }))
    expect(a.alerts.value.length).toBeGreaterThan(0)
    a.clearAllAlerts()
    expect(a.alerts.value).toHaveLength(0)
    expect(a.activeAlerts.value).toEqual([])
  })

  it('ignores malformed metrics payloads without throwing', () => {
    const a = useRealtimeAlerts()
    expect(() => a.monitorMetrics(null)).not.toThrow()
    expect(() => a.monitorMetrics({})).not.toThrow()
    expect(a.alerts.value).toHaveLength(0)
  })
})
