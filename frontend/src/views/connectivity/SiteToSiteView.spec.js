// @vitest-environment jsdom
/**
 * SiteToSiteView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted calls listLinks() and clears `loading`
 *   - sortedLinks sorts case-insensitively by the active field/direction
 *   - toggleSort flips direction on the same field, resets to asc on a new
 *     field, and rewinds to page 1
 *   - paginatedLinks / s2sTotalPages page the sorted list (pageSize 20)
 *   - formatTime returns '-' for empty input, a date string otherwise
 *   - confirmDelete opens the modal with the target; executeDelete calls
 *     deleteLink(id) then re-fetches
 *   - onLinkCreated schedules a refetch
 *
 * The app-local '@/services/siteToSiteApi' module is mocked (NOT a shared lib).
 * Wizard / modal / tooltip children are stubbed mount-scoped.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/services/siteToSiteApi', () => ({
  listLinks: vi.fn(),
  deleteLink: vi.fn(),
}))

import { listLinks, deleteLink } from '@/services/siteToSiteApi'
import SiteToSiteView from './SiteToSiteView.vue'

function makeLink(over = {}) {
  return {
    id: 'id-' + (over.link_name || 'x'),
    link_name: 'link',
    site_a_hostname: 'a',
    site_a_subnet: '10.0.0.0/24',
    site_b_hostname: 'b',
    site_b_subnet: '10.0.1.0/24',
    status: 'connected',
    created_at: '2026-01-01T00:00:00Z',
    ...over,
  }
}

const stubChildren = {
  SiteToSiteLinkWizard: { template: '<div class="wizard-stub" />' },
  ConfirmationModal: { template: '<div class="modal-stub" />' },
  AppTooltip: { template: '<span><slot /></span>' },
}

async function mountView(links = []) {
  listLinks.mockResolvedValue(links)
  const wrapper = mount(SiteToSiteView, {
    global: { stubs: stubChildren },
  })
  await flushPromises()
  return wrapper
}

describe('SiteToSiteView', () => {
  beforeEach(() => {
    listLinks.mockReset()
    deleteLink.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('fetches links on mount and clears loading', async () => {
    const wrapper = await mountView([makeLink({ link_name: 'alpha' })])
    expect(listLinks).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.links).toHaveLength(1)
  })

  it('sortedLinks sorts case-insensitively by link_name asc by default', async () => {
    const wrapper = await mountView([
      makeLink({ link_name: 'Zulu' }),
      makeLink({ link_name: 'alpha' }),
      makeLink({ link_name: 'Mike' }),
    ])
    expect(wrapper.vm.sortedLinks.map((l) => l.link_name)).toEqual([
      'alpha',
      'Mike',
      'Zulu',
    ])
  })

  it('toggleSort flips direction on the same field and resets page', async () => {
    const wrapper = await mountView([
      makeLink({ link_name: 'a' }),
      makeLink({ link_name: 'b' }),
    ])
    wrapper.vm.s2sCurrentPage = 1
    wrapper.vm.toggleSort('link_name') // same field -> desc
    await flushPromises()
    expect(wrapper.vm.s2sSortDirection).toBe('desc')
    expect(wrapper.vm.sortedLinks.map((l) => l.link_name)).toEqual(['b', 'a'])
    expect(wrapper.vm.s2sCurrentPage).toBe(1)
  })

  it('toggleSort on a new field switches field and uses asc', async () => {
    const wrapper = await mountView([makeLink()])
    wrapper.vm.toggleSort('status')
    await flushPromises()
    expect(wrapper.vm.s2sSortField).toBe('status')
    expect(wrapper.vm.s2sSortDirection).toBe('asc')
  })

  it('paginates the sorted list with pageSize 20', async () => {
    const many = Array.from({ length: 45 }, (_, i) =>
      makeLink({ link_name: 'l' + String(i).padStart(2, '0') })
    )
    const wrapper = await mountView(many)
    expect(wrapper.vm.s2sTotalPages).toBe(3)
    expect(wrapper.vm.paginatedLinks).toHaveLength(20)
    wrapper.vm.s2sCurrentPage = 3
    await flushPromises()
    expect(wrapper.vm.paginatedLinks).toHaveLength(5)
  })

  it('formatTime returns "-" for empty and a string for a date', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.formatTime('')).toBe('-')
    expect(typeof wrapper.vm.formatTime('2026-01-01T00:00:00Z')).toBe('string')
    expect(wrapper.vm.formatTime('2026-01-01T00:00:00Z').length).toBeGreaterThan(0)
  })

  it('confirmDelete opens the modal with the target', async () => {
    const wrapper = await mountView([makeLink({ link_name: 'target' })])
    const link = makeLink({ link_name: 'target', id: 'del-1' })
    wrapper.vm.confirmDelete(link)
    await flushPromises()
    expect(wrapper.vm.deleteConfirmOpen).toBe(true)
    expect(wrapper.vm.deleteTarget.id).toBe('del-1')
  })

  it('executeDelete deletes by id and re-fetches', async () => {
    const wrapper = await mountView([makeLink({ link_name: 'x', id: 'del-2' })])
    deleteLink.mockResolvedValue(undefined)
    listLinks.mockResolvedValue([])
    wrapper.vm.confirmDelete(makeLink({ id: 'del-2' }))
    await wrapper.vm.executeDelete()
    await flushPromises()
    expect(deleteLink).toHaveBeenCalledWith('del-2')
    expect(listLinks).toHaveBeenCalledTimes(2) // mount + refetch
    expect(wrapper.vm.deleteConfirmOpen).toBe(false)
    expect(wrapper.vm.deleteTarget).toBeNull()
  })
})
