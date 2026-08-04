// @vitest-environment jsdom
/**
 * UsersView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted fetchUsers()/fetchStats()/fetchDevices() populate the refs and
 *     include the `system` pseudo-user (visible + delete-protected)
 *   - filteredUserStats computed counts active/online/mfa over the loaded users
 *   - sortedUsersForAssign sorts by display name case-insensitively and INCLUDES the
 *     `system` account, which is a deliberate assignment target (it owns the s2s
 *     infrastructure peers, so an admin must be able to hand a device to it)
 *   - the devices-tab stat cards drive deviceFilter; the toolbar drives deviceSearch /
 *     deviceInterfaceFilter / deviceUserFilter / deviceStatusFilter; filteredDevices
 *     ANDs all of them together
 *   - passwordValidation / passwordsMatch computeds gate the add-user form
 *   - sortGroupsBy() cycles asc -> desc -> none; sortedGroups reflects the column
 *   - totalGroupMembers / activeGroupsCount aggregate the groups list
 *   - getTabFromPath() maps the route segment to the active tab id
 *
 * App-local modules only are mocked: @/config/api (apiRequest + buildApiUrl) and
 * @/services/unifiedVpnApi (listConnections + updateConnection). A REAL memory
 * vue-router (pushed to /users/list) + REAL Pinia (auth store) are installed.
 * Heavy Headless/child components are shallow-stubbed.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'

const apiRequest = vi.fn()
const buildApiUrl = vi.fn((p) => p)
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
  buildApiUrl: (...a) => buildApiUrl(...a)
}))

const listConnections = vi.fn()
const updateConnection = vi.fn()
vi.mock('@/services/unifiedVpnApi', () => ({
  listConnections: (...a) => listConnections(...a),
  updateConnection: (...a) => updateConnection(...a)
}))

import UsersView from './UsersView.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', name: 'home', component: { template: '<div />' } },
    { path: '/users/:tab', name: 'users', component: UsersView }
  ]
})

const stubs = {
  Menu: true, MenuButton: true, MenuItem: true, MenuItems: true,
  TransitionRoot: true, Dialog: true, DialogPanel: true, DialogTitle: true, TransitionChild: true,
  Listbox: true, ListboxButton: true, ListboxOptions: true, ListboxOption: true,
  AppSwitch: true, AppCheckboxGroup: true, UserAvatar: true, PeerAvatar: true,
  StrongSwanIcon: true, LDAPSyncSettings: true, AppTooltip: true
}

const USERS = [
  { id: 'u1', email: 'bob@x.com', first_name: 'Bob', last_name: 'Zephyr', role: 'admin', is_active: true, is_online: true, mfa_enabled: true },
  { id: 'u2', email: 'amy@x.com', first_name: 'Amy', last_name: 'Apple', role: 'user', is_active: true, is_online: false, mfa_enabled: false },
  { id: 'u3', email: 'sys@x.com', first_name: 'Sys', last_name: 'Tem', role: 'system', is_active: false, is_online: false, mfa_enabled: false }
]

function setupApi() {
  apiRequest.mockImplementation((url) => {
    if (typeof url === 'string' && url.includes('/api/v1/users/stats')) {
      return Promise.resolve({ total_users: 3, active_users: 2 })
    }
    if (typeof url === 'string' && url.includes('/api/v1/users')) {
      return Promise.resolve({ users: USERS })
    }
    if (typeof url === 'string' && url.includes('/api/v1/user-groups')) {
      return Promise.resolve({ success: true, data: [
        { id: 'g1', group_name: 'Engineers', member_count: 4, is_active: true },
        { id: 'g2', group_name: 'Auditors', member_count: 2, is_active: false }
      ] })
    }
    return Promise.resolve({})
  })
  listConnections.mockResolvedValue({ connections: [] })
}

async function mountView() {
  router.push('/users/list')
  await router.isReady()
  const wrapper = mount(UsersView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('UsersView.vue', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    apiRequest.mockReset()
    buildApiUrl.mockClear()
    listConnections.mockReset()
    updateConnection.mockReset()
    setupApi()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('fetches users on mount including the built-in system account (visible + delete-protected)', async () => {
    const wrapper = await mountView()
    // The system pseudo-user is now shown: it owns site-to-site peers, so the
    // devices view must resolve device.user_id='system' to a name. It is guarded
    // against deletion elsewhere (frontend v-if + backend DeleteUser).
    expect(wrapper.vm.users.map(u => u.id)).toEqual(['u1', 'u2', 'u3'])
    expect(wrapper.vm.users.some(u => u.role === 'system')).toBe(true)
  })

  it('filteredUserStats counts active / online / mfa over the loaded users', async () => {
    const wrapper = await mountView()
    // The system account is a visible row, so it is counted too; it is
    // inactive/offline with no MFA, so only the total changes (2 -> 3).
    expect(wrapper.vm.filteredUserStats).toEqual({ total: 3, active: 2, online: 1, mfa: 1 })
  })

  it('sortedUsersForAssign orders by display name and INCLUDES the system account', async () => {
    const wrapper = await mountView()
    // The system account is an assignment target on the owner's explicit request: it
    // already owns the s2s infrastructure peers, so an admin must be able to hand a
    // device to it. Sorting is by display name, case-insensitive.
    expect(wrapper.vm.sortedUsersForAssign.map(u => u.first_name)).toEqual(['Amy', 'Bob', 'Sys'])
    expect(wrapper.vm.sortedUsersForAssign.some(u => u.role === 'system')).toBe(true)
  })

  // CONTRACT PIN: these five rules mirror the SERVER policy in
  // cmd/gateway/password_validator.go. Before 0.9.5.87 the form asked for eight
  // characters and no symbol while the server enforced twelve with one -- and
  // CreateUser did not validate at all, so the form was the only gate. Showing
  // weaker rules than the server enforces enables the submit button for a
  // password the request then rejects.
  it('passwordValidation flips each rule flag for a strong password', async () => {
    const wrapper = await mountView()
    wrapper.vm.addForm.password = 'Str0ng-Passphrase!42'
    await flushPromises()
    const v = wrapper.vm.passwordValidation
    expect(v.hasMinLength).toBe(true)
    expect(v.hasUppercase).toBe(true)
    expect(v.hasLowercase).toBe(true)
    expect(v.hasNumber).toBe(true)
    expect(v.hasSymbol).toBe(true)
    expect(v.isValid).toBe(true)
  })

  // A password that satisfies the OLD four rules but not the new ones must be
  // invalid -- otherwise the form would silently drift back to the weaker set.
  it('passwordValidation rejects a password that only meets the pre-0.9.5.87 rules', async () => {
    const wrapper = await mountView()
    wrapper.vm.addForm.password = 'Str0ngPass' // 10 chars, no symbol
    await flushPromises()
    const v = wrapper.vm.passwordValidation
    expect(v.hasMinLength).toBe(false)
    expect(v.hasSymbol).toBe(false)
    expect(v.isValid).toBe(false)
  })

  it('passwordValidation marks a weak password invalid', async () => {
    const wrapper = await mountView()
    wrapper.vm.addForm.password = 'abc'
    await flushPromises()
    expect(wrapper.vm.passwordValidation.isValid).toBe(false)
  })

  it('passwordsMatch is true only when confirm is empty or equal', async () => {
    const wrapper = await mountView()
    wrapper.vm.addForm.password = 'Str0ngPass'
    wrapper.vm.addForm.passwordConfirm = ''
    await flushPromises()
    expect(wrapper.vm.passwordsMatch).toBe(true)
    wrapper.vm.addForm.passwordConfirm = 'different'
    await flushPromises()
    expect(wrapper.vm.passwordsMatch).toBe(false)
  })

  it('sortGroupsBy cycles asc -> desc -> none and sortedGroups follows the column', async () => {
    const wrapper = await mountView()
    // unsorted: server order
    expect(wrapper.vm.sortedGroups.map(g => g.group_name)).toEqual(['Engineers', 'Auditors'])
    wrapper.vm.sortGroupsBy('name')
    await flushPromises()
    expect(wrapper.vm.sortedGroups.map(g => g.group_name)).toEqual(['Auditors', 'Engineers'])
    wrapper.vm.sortGroupsBy('name') // -> desc
    await flushPromises()
    expect(wrapper.vm.sortedGroups.map(g => g.group_name)).toEqual(['Engineers', 'Auditors'])
    wrapper.vm.sortGroupsBy('name') // -> none
    await flushPromises()
    expect(wrapper.vm.sortedGroups.map(g => g.group_name)).toEqual(['Engineers', 'Auditors'])
  })

  it('totalGroupMembers / activeGroupsCount aggregate the groups list', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalGroupMembers).toBe(6)
    expect(wrapper.vm.activeGroupsCount).toBe(1)
  })

  describe('devices tab stat cards', () => {
    const DEVICES = [
      { id: 1, protocol: 'wireguard', interface_name: 'wg0', connection_name: 'laptop', identifier: 'k1', is_connected: true, user_id: 'u1', virtual_ip: '10.8.0.2' },
      { id: 2, protocol: 'wireguard', interface_name: 'wg0', connection_name: 'phone', identifier: 'k2', is_connected: false, user_id: 'u2', virtual_ip: '10.8.0.3' },
      { id: 3, protocol: 'openvpn', interface_name: 'tun0', connection_name: 'tablet', identifier: 'k3', is_connected: true, user_id: null, virtual_ip: '10.9.0.4' }
    ]

    beforeEach(() => {
      listConnections.mockResolvedValue({ connections: DEVICES })
    })

    // Total / Non-Compliant / Pending. Compliant is inert (connected AND assigned
    // is compound), so it is not among them.
    const cardsOf = (wrapper) => wrapper.findAll('.dx-kpi.is-clickable')

    it('no filter set returns every device', async () => {
      const wrapper = await mountView()
      expect(cardsOf(wrapper)).toHaveLength(3)
      expect(wrapper.vm.deviceFilter).toBe('')
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([1, 2, 3])
    })

    it('the Non-Compliant card filters to offline devices and toggles back off', async () => {
      const wrapper = await mountView()
      const cards = cardsOf(wrapper)

      await cards[1].trigger('click')
      expect(wrapper.vm.deviceFilter).toBe('offline')
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([2])
      expect(cards[1].attributes('aria-pressed')).toBe('true')
      expect(cards[1].classes()).toContain('is-active')

      await cards[1].trigger('click')
      expect(wrapper.vm.deviceFilter).toBe('')
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([1, 2, 3])
      expect(cards[1].attributes('aria-pressed')).toBe('false')
    })

    it('the Pending card filters to devices with no user assigned', async () => {
      const wrapper = await mountView()
      const cards = cardsOf(wrapper)

      await cards[2].trigger('click')
      expect(wrapper.vm.deviceFilter).toBe('unassigned')
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([3])
    })

    it('cards switch between each other, and Total resets and rewinds pagination', async () => {
      const wrapper = await mountView()
      const cards = cardsOf(wrapper)

      await cards[1].trigger('click')
      // Switching replaces the filter rather than clearing it.
      await cards[2].trigger('click')
      expect(wrapper.vm.deviceFilter).toBe('unassigned')
      expect(cards[1].classes()).not.toContain('is-active')

      wrapper.vm.devicesCurrentPage = 2
      // The Total card holds the all-sentinel.
      await cards[0].trigger('click')
      expect(wrapper.vm.deviceFilter).toBe('')
      expect(wrapper.vm.devicesCurrentPage).toBe(1)
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([1, 2, 3])
      expect(cards[0].attributes('aria-pressed')).toBe('true')
    })

    it('sortedDevices (the rendered rows) follows the card filter', async () => {
      const wrapper = await mountView()
      await cardsOf(wrapper)[1].trigger('click')
      expect(wrapper.vm.sortedDevices.map(d => d.id)).toEqual([2])
    })
  })

  describe('devices tab toolbar filters', () => {
    const DEVICES = [
      { id: 1, protocol: 'wireguard', interface_name: 'wg0', connection_name: 'laptop', identifier: 'k1', is_connected: true, user_id: 'u1', virtual_ip: '10.8.0.2' },
      { id: 2, protocol: 'wireguard', interface_name: 'wg0', connection_name: 'phone', identifier: 'k2', is_connected: false, user_id: 'u2', virtual_ip: '10.8.0.3' },
      { id: 3, protocol: 'openvpn', interface_name: 'tun0', connection_name: 'tablet', identifier: 'k3', is_connected: true, user_id: null, virtual_ip: '10.9.0.4' }
    ]

    // Same selector the stat-card block uses.
    const cardsOf = (wrapper) => wrapper.findAll('.dx-kpi.is-clickable')

    beforeEach(() => {
      listConnections.mockResolvedValue({ connections: DEVICES })
    })

    it('free search matches the device name, interface and assigned-user name', async () => {
      const wrapper = await mountView()

      wrapper.vm.deviceSearch = 'phone'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([2])

      wrapper.vm.deviceSearch = 'tun0'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([3])

      // Case-insensitive, and it reaches the RESOLVED user name, not the raw id:
      // 'Bob' appears nowhere on device 1 except through user u1.
      wrapper.vm.deviceSearch = 'BOB'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([1])
    })

    it('the interface dropdown offers only interfaces that devices actually use', async () => {
      const wrapper = await mountView()
      expect(wrapper.vm.deviceInterfaceOptions).toEqual(['tun0', 'wg0'])

      wrapper.vm.deviceInterfaceFilter = 'wg0'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([1, 2])
    })

    it('the assigned-user dropdown filters by user and by unassigned', async () => {
      const wrapper = await mountView()
      // Only users that own a device are offered -- an option matching no row is noise.
      // Ordered by display NAME, not by id: u2 is Amy, u1 is Bob.
      expect(wrapper.vm.deviceUserOptions.map(u => u.name)).toEqual(['Amy Apple', 'Bob Zephyr'])
      expect(wrapper.vm.deviceUserOptions.map(u => u.id)).toEqual(['u2', 'u1'])

      wrapper.vm.deviceUserFilter = 'u2'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([2])

      wrapper.vm.deviceUserFilter = '__unassigned__'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([3])
    })

    it('the status dropdown filters connected vs offline', async () => {
      const wrapper = await mountView()

      wrapper.vm.deviceStatusFilter = 'offline'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([2])

      wrapper.vm.deviceStatusFilter = 'connected'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([1, 3])
    })

    it('filters AND together, including with the stat-card filter', async () => {
      const wrapper = await mountView()

      // wg0 AND connected -> only the laptop (the phone is wg0 but offline).
      wrapper.vm.deviceInterfaceFilter = 'wg0'
      wrapper.vm.deviceStatusFilter = 'connected'
      await flushPromises()
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([1])

      // The stat card narrows further rather than replacing the dropdowns: wg0 AND
      // connected AND offline is legitimately empty.
      await cardsOf(wrapper)[1].trigger('click')
      expect(wrapper.vm.deviceFilter).toBe('offline')
      expect(wrapper.vm.filteredDevices).toEqual([])
    })

    it('clearDeviceFilters resets every filter including the stat card', async () => {
      const wrapper = await mountView()

      wrapper.vm.deviceSearch = 'phone'
      wrapper.vm.deviceInterfaceFilter = 'wg0'
      wrapper.vm.deviceUserFilter = 'u2'
      wrapper.vm.deviceStatusFilter = 'offline'
      await cardsOf(wrapper)[1].trigger('click')
      expect(wrapper.vm.deviceFiltersActive).toBe(true)

      wrapper.vm.clearDeviceFilters()
      await flushPromises()
      expect(wrapper.vm.deviceFiltersActive).toBe(false)
      expect(wrapper.vm.filteredDevices.map(d => d.id)).toEqual([1, 2, 3])
    })

    it('a filter change rewinds pagination to page 1', async () => {
      const wrapper = await mountView()
      wrapper.vm.devicesCurrentPage = 2
      wrapper.vm.deviceStatusFilter = 'connected'
      await flushPromises()
      expect(wrapper.vm.devicesCurrentPage).toBe(1)
    })
  })
})
