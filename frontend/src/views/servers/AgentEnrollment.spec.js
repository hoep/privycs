// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import AgentEnrollment from './AgentEnrollment.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const addToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast })
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

function tokenRow(over = {}) {
  return {
    id: 't1',
    description: 'Token A',
    expires_at: new Date(Date.now() + 86400000).toISOString(),
    use_count: 0,
    max_uses: 5,
    is_revoked: false,
    ...over
  }
}

async function mountView(response = { tokens: [], stats: {} }) {
  apiRequest.mockResolvedValueOnce(response)
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(AgentEnrollment, {
    global: {
      plugins: [router],
      stubs: {
        CreateTokenModal: true,
        InstallCommandModal: true,
        ConfirmationModal: true
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('AgentEnrollment.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    addToast.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads tokens and stats on mount', async () => {
    const wrapper = await mountView({
      tokens: [tokenRow()],
      stats: { active: 3, used: 1, expired: 2 }
    })
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/enrollment-tokens')
    expect(wrapper.vm.tokens).toHaveLength(1)
    expect(wrapper.vm.stats.active).toBe(3)
    expect(wrapper.vm.stats.expired).toBe(2)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('shows the tags a token was created with', async () => {
    const wrapper = await mountView({
      tokens: [tokenRow({ label: 'Edge', agent_tags: ['production', 'edge'] }), tokenRow({ id: 't2', label: 'Plain', agent_tags: [] })],
      stats: {}
    })
    const tags = wrapper.findAll('[data-testid="token-tags"]')
    expect(tags).toHaveLength(1)
    expect(tags[0].text()).toBe('production, edge')
  })

  it('getStatus classifies revoked, expired, used and active tokens', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getStatus(tokenRow({ is_revoked: true }))).toBe('Revoked')
    expect(wrapper.vm.getStatus(tokenRow({ expires_at: new Date(Date.now() - 1000).toISOString() }))).toBe('Expired')
    expect(wrapper.vm.getStatus(tokenRow({ use_count: 5, max_uses: 5 }))).toBe('Used')
    expect(wrapper.vm.getStatus(tokenRow())).toBe('Active')
  })

  it('sortBy cycles asc -> desc -> none for the same column', async () => {
    const wrapper = await mountView()
    wrapper.vm.sortBy('description')
    expect(wrapper.vm.sortColumn).toBe('description')
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortBy('description')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('description')
    expect(wrapper.vm.sortColumn).toBe(null)
    expect(wrapper.vm.sortOrder).toBe(null)
  })

  it('sortedTokens orders by description ascending when a sort is active', async () => {
    const wrapper = await mountView({
      tokens: [tokenRow({ id: 'b', description: 'Zebra' }), tokenRow({ id: 'a', description: 'Alpha' })],
      stats: {}
    })
    wrapper.vm.sortBy('description')
    await flushPromises()
    expect(wrapper.vm.sortedTokens.map(t => t.id)).toEqual(['a', 'b'])
  })

  it('pagination derives totalPages and slices the page', async () => {
    const many = Array.from({ length: 45 }, (_, i) => tokenRow({ id: `t${i}`, description: `T${i}` }))
    const wrapper = await mountView({ tokens: many, stats: {} })
    expect(wrapper.vm.totalPages).toBe(3)
    expect(wrapper.vm.paginatedTokens).toHaveLength(20)
    wrapper.vm.currentPage = 3
    await flushPromises()
    expect(wrapper.vm.paginatedTokens).toHaveLength(5)
  })

  it('formatExpiry summarizes remaining time and reports expired', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatExpiry(null)).toBe('Unknown')
    expect(wrapper.vm.formatExpiry(new Date(Date.now() - 1000).toISOString())).toBe('Expired')
    const inTwoHours = wrapper.vm.formatExpiry(new Date(Date.now() + 2 * 3600 * 1000 + 60000).toISOString())
    expect(inTwoHours).toContain('h left')
  })

  it('revokeToken calls DELETE and toasts success then reloads', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({}) // delete
    apiRequest.mockResolvedValueOnce({ tokens: [], stats: {} }) // reload
    await wrapper.vm.revokeToken('t9')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/enrollment-tokens/t9', { method: 'DELETE' })
    expect(addToast).toHaveBeenCalledWith('Token revoked successfully', 'success')
  })

  it('confirmDeleteToken purges with ?purge=true and toasts deletion', async () => {
    const wrapper = await mountView()
    wrapper.vm.deleteTargetId = 't7'
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({}) // delete
    apiRequest.mockResolvedValueOnce({ tokens: [], stats: {} }) // reload
    await wrapper.vm.confirmDeleteToken()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/enrollment-tokens/t7?purge=true', { method: 'DELETE' })
    expect(addToast).toHaveBeenCalledWith('Token permanently deleted', 'success')
    expect(wrapper.vm.showDeleteConfirm).toBe(false)
  })
})
