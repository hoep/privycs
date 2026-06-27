// @vitest-environment jsdom
/**
 * FirewallRulesView — unit tests
 *
 * Read-only firewall-rules table. Logic under test (script-side):
 *   - stats computed: total/active/users counts + lastSync formatting
 *   - uniqueUsers / sortedUniqueUsers derive distinct users from rules
 *   - filteredRules: user/action/search filtering + 3-state sort
 *   - totalPages / paginatedRules: 20/page paging
 *   - sortBy(): asc -> desc -> clear cycle
 *   - getUserName: name -> email -> id-prefix fallback
 *   - fetchData / syncAllFirewalls drive the lazily-imported @/config/api
 *
 * `@/config/api` is APP-LOCAL → vi.mock'd, reset per-test. @headlessui Menu/*
 * children are pass-through stubs via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const buildApiUrl = vi.fn((p) => p)

vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
  buildApiUrl: (...a) => buildApiUrl(...a),
}))

import FirewallRulesView from './FirewallRulesView.vue'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false }) : [])
  },
})

function makeRule(over = {}) {
  return {
    user_id: 'user-1',
    source_ip: '10.0.0.1',
    destination_cidr: '10.0.0.0/24',
    rule_content: 'ACCEPT',
    action: 'accept',
    is_applied: true,
    applied_at: '2026-01-01T00:00:00Z',
    ...over,
  }
}

const USERS = [
  { id: 'user-1', first_name: 'Ada', last_name: 'Lovelace', email: 'ada@example.com' },
  { id: 'user-2', first_name: '', last_name: '', email: 'grace@example.com' },
]

function mountView() {
  return mount(FirewallRulesView, {
    global: {
      stubs: {
        Menu: passthrough('Menu'),
        MenuButton: passthrough('MenuButton'),
        MenuItems: passthrough('MenuItems'),
        MenuItem: passthrough('MenuItem'),
      },
    },
  })
}

beforeEach(() => {
  // onMounted → fetchData (rules + users in parallel).
  apiRequest.mockReset()
  apiRequest.mockImplementation((url) => {
    if (String(url).includes('/users')) return Promise.resolve({ data: USERS })
    return Promise.resolve({ data: [] })
  })
  buildApiUrl.mockClear()
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('FirewallRulesView', () => {
  it('mounts and loads rules + users on mount without unhandled errors', async () => {
    apiRequest.mockImplementation((url) => {
      if (String(url).includes('/users')) return Promise.resolve({ data: USERS })
      return Promise.resolve({ data: [makeRule()] })
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.exists()).toBe(true)
    expect(wrapper.vm.rules).toHaveLength(1)
    expect(wrapper.vm.users).toHaveLength(2)
  })

  it('stats computes total / active / user counts', async () => {
    apiRequest.mockImplementation((url) => {
      if (String(url).includes('/users')) return Promise.resolve({ data: USERS })
      return Promise.resolve({
        data: [
          makeRule({ user_id: 'user-1', is_applied: true }),
          makeRule({ user_id: 'user-2', is_applied: false }),
        ],
      })
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.vm.stats.total).toBe(2)
    expect(wrapper.vm.stats.active).toBe(1)
    expect(wrapper.vm.stats.users).toBe(2)
  })

  it('getUserName falls back name -> email -> id-prefix', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.vm.getUserName('user-1')).toBe('Ada Lovelace')
    expect(wrapper.vm.getUserName('user-2')).toBe('grace@example.com')
    expect(wrapper.vm.getUserName('deadbeef-aaaa')).toBe('deadbeef')
  })

  it('filteredRules applies action + search filters', async () => {
    apiRequest.mockImplementation((url) => {
      if (String(url).includes('/users')) return Promise.resolve({ data: USERS })
      return Promise.resolve({
        data: [
          makeRule({ action: 'accept', destination_cidr: '10.1.0.0/24' }),
          makeRule({ action: 'drop', destination_cidr: '10.2.0.0/24' }),
        ],
      })
    })
    const wrapper = mountView()
    await flushPromises()

    wrapper.vm.filters.action = 'drop'
    await flushPromises()
    expect(wrapper.vm.filteredRules).toHaveLength(1)
    expect(wrapper.vm.filteredRules[0].action).toBe('drop')

    wrapper.vm.filters.action = null
    wrapper.vm.filters.search = '10.1.0.0'
    await flushPromises()
    expect(wrapper.vm.filteredRules).toHaveLength(1)
    expect(wrapper.vm.filteredRules[0].destination_cidr).toBe('10.1.0.0/24')
  })

  it('sortBy cycles asc -> desc -> clear', async () => {
    const wrapper = mountView()
    await flushPromises()
    wrapper.vm.sortBy('action')
    expect(wrapper.vm.sortColumn).toBe('action')
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortBy('action')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('action')
    expect(wrapper.vm.sortColumn).toBe(null)
    expect(wrapper.vm.sortOrder).toBe(null)
  })

  it('paginatedRules limits to 20 items and totalPages reflects count', async () => {
    apiRequest.mockImplementation((url) => {
      if (String(url).includes('/users')) return Promise.resolve({ data: USERS })
      const rules = Array.from({ length: 23 }, (_, i) => makeRule({ source_ip: `10.0.0.${i}` }))
      return Promise.resolve({ data: rules })
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.vm.totalPages).toBe(2)
    expect(wrapper.vm.paginatedRules).toHaveLength(20)
  })

  it('syncAllFirewalls POSTs then reloads data', async () => {
    const wrapper = mountView()
    await flushPromises()
    apiRequest.mockClear()
    await wrapper.vm.syncAllFirewalls()
    await flushPromises()
    const calls = apiRequest.mock.calls.map(c => String(c[0]))
    expect(calls.some(u => u.includes('/network-access/sync'))).toBe(true)
  })

  it('fetchData surfaces an error message on rejection', async () => {
    apiRequest.mockReset().mockRejectedValue(new Error('boom'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.vm.error).toBe('boom')
  })
})
