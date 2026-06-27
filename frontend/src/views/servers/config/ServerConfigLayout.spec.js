// @vitest-environment jsdom
/**
 * ServerConfigLayout — unit tests
 *
 * Logic under test (read from source):
 *   - serverId computed reads route.params.serverId
 *   - filteredGroups returns all three groups untouched with an empty query,
 *     and decorates each item with a /sites/:id/config/:itemId `to` link
 *   - a query filters groups by item name (and drops non-matching groups)
 *   - keyword/deep matches surface as `matches[]` when the name doesn't hit
 *   - isActive matches the trailing /config/<id> segment
 *   - the search query is persisted to sessionStorage
 *
 * Real memory router (serverId pushed before mount) with a child route to
 * satisfy <router-view>. The `virtual:config-search-index` module is provided
 * by the project's own vite plugin (shared with the build) — not mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ServerConfigLayout from './ServerConfigLayout.vue'

const Child = { template: '<div class="child" />' }

const routes = [
  {
    path: '/sites/:serverId/config',
    component: ServerConfigLayout,
    children: [
      { path: '', name: 'cfg-root', component: Child },
      { path: ':section', name: 'cfg-section', component: Child },
    ],
  },
]

async function mountView(serverId = 'agent-1', section = 'dns') {
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push(`/sites/${serverId}/config/${section}`)
  await router.isReady()
  const wrapper = mount(ServerConfigLayout, {
    global: { plugins: [router] },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('ServerConfigLayout.vue', () => {
  beforeEach(() => {
    sessionStorage.clear()
  })
  afterEach(() => {
    vi.restoreAllMocks()
    sessionStorage.clear()
  })

  it('derives serverId from the route params', async () => {
    const { wrapper } = await mountView('agent-77', 'endpoints')
    expect(wrapper.vm.serverId).toBe('agent-77')
  })

  it('returns all three groups untouched for an empty query', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.q).toBe('')
    const groups = wrapper.vm.filteredGroups
    expect(groups.map(g => g.name)).toEqual(['Network', 'VPN & Security', 'System'])
    groups.forEach(g => g.items.forEach(it => expect(it.matches).toEqual([])))
  })

  it('decorates each item with a /sites/:id/config/:itemId link', async () => {
    const { wrapper } = await mountView('agent-5')
    const dns = wrapper.vm.filteredGroups[0].items.find(it => it.id === 'dns')
    expect(dns.to).toBe('/sites/agent-5/config/dns')
  })

  it('filters groups by item name and drops non-matching groups', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.q = 'firewall'
    await flushPromises()
    const groups = wrapper.vm.filteredGroups
    const allItems = groups.flatMap(g => g.items.map(it => it.id))
    expect(allItems).toContain('firewall')
    // 'Network' group has no "firewall" named item -> should be dropped
    expect(groups.map(g => g.name)).not.toContain('Network')
  })

  it('surfaces curated keyword matches when the item name does not hit', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.q = 'coredns'
    await flushPromises()
    const dns = wrapper.vm.filteredGroups
      .flatMap(g => g.items)
      .find(it => it.id === 'dns')
    expect(dns).toBeTruthy()
    expect(dns.matches.length).toBeGreaterThan(0)
  })

  it('isActive matches the trailing /config/<id> segment', async () => {
    const { wrapper } = await mountView('agent-1', 'routing')
    expect(wrapper.vm.isActive('routing')).toBe(true)
    expect(wrapper.vm.isActive('dns')).toBe(false)
  })

  it('persists the search query to sessionStorage', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.q = 'cache'
    await flushPromises()
    expect(sessionStorage.getItem('privycs:agent-config-search')).toBe('cache')
  })
})
