// @vitest-environment jsdom
/**
 * RealtimeAlertsPanel — unit tests
 *
 * The panel renders an alerts feed and drives several pure presentational
 * helpers off each alert: severity-based row/icon classes, an icon map keyed by
 * `alert.icon`, a relative-time formatter, and a unit-aware value formatter. The
 * empty state shows "All systems operational"; the menu toggles open on click.
 *
 * We mock ONLY the app-local @/composables/useRealtimeAlerts composable, feeding
 * it controllable refs so each branch is reachable; the shared @heroicons/* and
 * the AppTooltip child are stubbed via mount-scoped global.stubs, never vi.mock.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'
import { mount } from '@vue/test-utils'

const state = vi.hoisted(() => ({ value: null }))
vi.mock('@/composables/useRealtimeAlerts', () => ({
  useRealtimeAlerts: () => state.value,
}))

import RealtimeAlertsPanel from './RealtimeAlertsPanel.vue'

function makeAlerts(activeAlerts = [], over = {}) {
  return {
    alerts: ref(over.alerts ?? []),
    activeAlerts: ref(activeAlerts),
    alertStats: ref({ total: activeAlerts.length, last24h: 0, lastHour: 0, resolved: 0, ...(over.alertStats || {}) }),
    systemStatus: ref(over.systemStatus ?? 'healthy'),
    monitorMetrics: vi.fn(),
    acknowledgeAlert: vi.fn(),
    dismissAlert: vi.fn(),
    clearAllAlerts: vi.fn(),
    clearResolvedAlerts: vi.fn(),
    hasActiveAlerts: ref(activeAlerts.length > 0),
    criticalAlertCount: ref(over.criticalAlertCount ?? 0),
    warningAlertCount: ref(over.warningAlertCount ?? 0),
  }
}

function alert(over = {}) {
  return {
    id: `a-${Math.random()}`,
    title: 'CPU high',
    message: 'cpu over threshold',
    severity: 'warning',
    category: 'system',
    type: 'cpu_high',
    icon: 'cpu',
    timestamp: Date.now() - 5000,
    ...over,
  }
}

function mountPanel(composable) {
  state.value = composable
  return mount(RealtimeAlertsPanel, {
    props: { metrics: null },
    global: { stubs: { AppTooltip: { template: '<div><slot /></div>' } } },
  })
}

describe('RealtimeAlertsPanel', () => {
  beforeEach(() => { state.value = null })
  afterEach(() => { vi.restoreAllMocks() })

  it('shows the operational empty state when there are no active alerts', () => {
    const wrapper = mountPanel(makeAlerts([]))
    expect(wrapper.text()).toContain('All systems operational')
    expect(wrapper.text()).toContain('No active alerts')
  })

  it('renders one row per active alert with its title and message', () => {
    const wrapper = mountPanel(makeAlerts([alert({ title: 'Disk full', message: 'disk 95%' })]))
    expect(wrapper.findAll('.alert-item').length).toBe(1)
    expect(wrapper.text()).toContain('Disk full')
    expect(wrapper.text()).toContain('disk 95%')
  })

  it('applies the critical left-border accent for a critical alert', () => {
    const wrapper = mountPanel(makeAlerts([alert({ severity: 'critical' })]))
    expect(wrapper.find('.alert-item').classes()).toContain('border-error-500')
  })

  it('uses the warning icon-chip class for a warning severity alert', () => {
    const wrapper = mountPanel(makeAlerts([alert({ severity: 'warning' })]))
    // alertIconClass -> warning palette.
    expect(wrapper.html()).toContain('text-warning-600')
  })

  it('renders the per-category icon from the alert.icon map (memory -> ServerIcon)', () => {
    const wrapper = mountPanel(makeAlerts([alert({ icon: 'memory' })]))
    // getAlertIcon maps 'memory' to a component that renders an <svg>.
    expect(wrapper.find('.alert-item svg').exists()).toBe(true)
  })

  it('formats a recent timestamp as a relative "Ns ago" label', () => {
    const wrapper = mountPanel(makeAlerts([alert({ timestamp: Date.now() - 8000 })]))
    expect(wrapper.text()).toMatch(/\d+s ago/)
  })

  it('formats a cpu alert value as a percentage with one decimal', () => {
    const wrapper = mountPanel(makeAlerts([alert({ type: 'cpu_high', value: 91.27 })]))
    expect(wrapper.text()).toContain('91.3%')
  })

  it('formats a latency alert value with a ms suffix', () => {
    const wrapper = mountPanel(makeAlerts([alert({ type: 'latency_spike', value: 142.4, icon: 'latency' })]))
    expect(wrapper.text()).toContain('142.4ms')
  })

  it('toggles the alert menu open when the kebab button is clicked', async () => {
    const wrapper = mountPanel(makeAlerts([]))
    expect(wrapper.text()).not.toContain('Clear Resolved')
    // The kebab is the first button in the header actions.
    await wrapper.findAll('button')[0].trigger('click')
    expect(wrapper.text()).toContain('Clear Resolved')
    expect(wrapper.text()).toContain('Clear All')
  })
})
