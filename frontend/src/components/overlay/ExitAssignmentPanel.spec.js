// @vitest-environment jsdom
/**
 * ExitAssignmentPanel — unit tests
 *
 * The panel lists exit assignments for a provider interface and exposes several
 * pure presentational helpers: a health-status -> badge class map, a VPN-type
 * filter label, and an `filteredAvailableExits` computed that removes already
 * assigned exits, applies the type filter + free-text search, and sorts by name.
 * It also tracks a selection set via isExitSelected/toggleExitSelection.
 *
 * We mock ONLY the app-local @/services/exitAssignmentApi so the on-mount loads
 * resolve with controllable fixtures; the shared @headlessui/vue + @heroicons/*
 * and the small UI children are stubbed via mount-scoped global.stubs.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const api = vi.hoisted(() => ({
  assignments: [],
  exits: [],
}))
vi.mock('@/services/exitAssignmentApi', () => ({
  getExitAssignments: () => Promise.resolve({ assignments: api.assignments }),
  getAvailableExits: () => Promise.resolve({ exits: api.exits }),
  createExitAssignment: vi.fn(() => Promise.resolve({})),
  updateExitAssignment: vi.fn(() => Promise.resolve({})),
  deleteExitAssignment: vi.fn(() => Promise.resolve({})),
}))

import ExitAssignmentPanel from './ExitAssignmentPanel.vue'

const stubs = {
  AppTooltip: { template: '<div><slot /></div>' },
  AppCheckbox: { template: '<input type="checkbox" />' },
  ConfirmationModal: { template: '<div class="stub-confirm" />' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<div><slot /></div>' },
  TransitionRoot: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' },
  Menu: { template: '<div><slot /></div>' },
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: { template: '<div><slot /></div>' },
  MenuItem: { template: '<div><slot :active="false" /></div>' },
}

function assignment(over = {}) {
  return {
    id: over.id ?? Math.floor(Math.random() * 1e6),
    exit_id: 1,
    exit_vpn_type: 'wireguard',
    exit_name: 'WG Exit',
    health_status: 'healthy',
    priority: 100,
    weight: 100,
    enabled: true,
    ...over,
  }
}

function exit(over = {}) {
  return {
    exit_id: 1,
    exit_vpn_type: 'wireguard',
    exit_name: 'WG Exit',
    health_status: 'healthy',
    ...over,
  }
}

async function mountPanel(over = {}) {
  api.assignments = over.assignments ?? []
  api.exits = over.exits ?? []
  const wrapper = mount(ExitAssignmentPanel, {
    props: { interfaceId: 5, vpnType: 'wireguard', ...over.props },
    global: { stubs },
  })
  await flushPromises()
  return wrapper
}

describe('ExitAssignmentPanel', () => {
  beforeEach(() => { api.assignments = []; api.exits = [] })
  afterEach(() => { vi.restoreAllMocks() })

  it('shows the empty state when no exits are assigned', async () => {
    const wrapper = await mountPanel({ assignments: [] })
    expect(wrapper.text()).toContain('No exits assigned')
    expect(wrapper.text()).toContain('Assign First Exit')
  })

  it('renders one assignment row per assignment with the exit name', async () => {
    const wrapper = await mountPanel({
      assignments: [assignment({ exit_name: 'Frankfurt' }), assignment({ id: 2, exit_id: 2, exit_name: 'Paris' })],
    })
    expect(wrapper.text()).toContain('Frankfurt')
    expect(wrapper.text()).toContain('Paris')
    expect(wrapper.text()).toContain('2 exits assigned')
  })

  it('singularizes the assigned-count label for exactly one exit', async () => {
    const wrapper = await mountPanel({ assignments: [assignment()] })
    expect(wrapper.text()).toContain('1 exit assigned')
    expect(wrapper.text()).not.toContain('1 exits assigned')
  })

  it('labels WireGuard vs OpenVPN assignments from exit_vpn_type', async () => {
    const wrapper = await mountPanel({
      assignments: [
        assignment({ exit_vpn_type: 'wireguard' }),
        assignment({ id: 2, exit_id: 2, exit_vpn_type: 'openvpn', exit_name: 'OVPN Exit' }),
      ],
    })
    expect(wrapper.text()).toContain('WireGuard')
    expect(wrapper.text()).toContain('OpenVPN')
  })

  it('maps health_status to the success badge class for a healthy exit', async () => {
    const wrapper = await mountPanel({ assignments: [assignment({ health_status: 'healthy' })] })
    expect(wrapper.html()).toContain('bg-success-100')
  })

  it('filteredAvailableExits removes exits already assigned', async () => {
    const wrapper = await mountPanel({
      assignments: [assignment({ exit_id: 1, exit_vpn_type: 'wireguard' })],
      exits: [
        exit({ exit_id: 1, exit_vpn_type: 'wireguard', exit_name: 'Already' }),
        exit({ exit_id: 2, exit_vpn_type: 'wireguard', exit_name: 'Fresh' }),
      ],
    })
    const list = wrapper.vm.filteredAvailableExits
    expect(list.map(e => e.exit_name)).toEqual(['Fresh'])
  })

  it('filteredAvailableExits applies the free-text search over name/country', async () => {
    const wrapper = await mountPanel({
      exits: [
        exit({ exit_id: 2, exit_name: 'Berlin', country_code: 'DE' }),
        exit({ exit_id: 3, exit_name: 'Tokyo', country_code: 'JP' }),
      ],
    })
    wrapper.vm.exitFilter = 'berl'
    await flushPromises()
    expect(wrapper.vm.filteredAvailableExits.map(e => e.exit_name)).toEqual(['Berlin'])
  })

  it('toggleExitSelection adds then removes an exit from the selection set', async () => {
    const wrapper = await mountPanel({})
    const e = exit({ exit_id: 9, exit_vpn_type: 'openvpn' })
    expect(wrapper.vm.isExitSelected(e)).toBe(false)
    wrapper.vm.toggleExitSelection(e)
    expect(wrapper.vm.isExitSelected(e)).toBe(true)
    wrapper.vm.toggleExitSelection(e)
    expect(wrapper.vm.isExitSelected(e)).toBe(false)
  })
})
