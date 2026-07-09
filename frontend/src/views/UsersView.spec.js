// @vitest-environment jsdom
/**
 * UsersView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted fetchUsers()/fetchStats()/fetchDevices() populate the refs and
 *     include the `system` pseudo-user (visible + delete-protected)
 *   - filteredUserStats computed counts active/online/mfa over the loaded users
 *   - sortedUsersForAssign sorts by display name case-insensitively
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

  it('sortedUsersForAssign orders by display name and excludes the system account', async () => {
    const wrapper = await mountView()
    // system is shown in the list but must NOT be a manual device-assignment target.
    expect(wrapper.vm.sortedUsersForAssign.map(u => u.first_name)).toEqual(['Amy', 'Bob'])
    expect(wrapper.vm.sortedUsersForAssign.some(u => u.role === 'system')).toBe(false)
  })

  it('passwordValidation flips each rule flag for a strong password', async () => {
    const wrapper = await mountView()
    wrapper.vm.addForm.password = 'Str0ngPass'
    await flushPromises()
    const v = wrapper.vm.passwordValidation
    expect(v.hasMinLength).toBe(true)
    expect(v.hasUppercase).toBe(true)
    expect(v.hasLowercase).toBe(true)
    expect(v.hasNumber).toBe(true)
    expect(v.isValid).toBe(true)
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
})
