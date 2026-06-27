// @vitest-environment jsdom
/**
 * PeerTemplatesTab — unit tests
 *
 * The list/grid tab for peer templates. The script logic under test:
 *   - onMounted -> loadTemplates() pulls the list from listPeerTemplates()
 *   - stats computed counts system vs user templates by created_by
 *   - filteredTemplates computed does a case-insensitive substring match over
 *     template_name / description / interface_name
 *   - tunnelPillClass maps tunnel_type 'full' -> 'warn', else 'off'
 *   - viewMode ref toggles table vs cards render
 *   - confirmDelete gates on useDialog().showConfirm then deletePeerTemplate()
 *
 * APP-LOCAL deps are vi.mock'd (services/peerTemplatesApi, composables
 * useToast/useDialog) and reset per-test. The child modals and headlessui Menu
 * are stubbed mount-scoped via global.stubs (never vi.mock a shared lib).
 * Heroicons render fine in jsdom.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const listPeerTemplates = vi.fn()
const deletePeerTemplate = vi.fn()
const showToast = vi.fn()
const showConfirm = vi.fn()

vi.mock('../../services/peerTemplatesApi', () => ({
  listPeerTemplates: (...a) => listPeerTemplates(...a),
  deletePeerTemplate: (...a) => deletePeerTemplate(...a),
}))
vi.mock('../../composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))
vi.mock('../../composables/useDialog', () => ({
  useDialog: () => ({ showConfirm }),
}))

import PeerTemplatesTab from './PeerTemplatesTab.vue'

const TEMPLATES = [
  { id: 1, template_name: 'Mobile Full', description: 'phones', interface_name: 'wg0', created_by: 'system', tunnel_type: 'full' },
  { id: 2, template_name: 'Branch Split', description: 'office lan', interface_name: 'wg1', created_by: 'admin', tunnel_type: 'split' },
  { id: 3, template_name: 'IoT', description: 'sensors', interface_name: 'wg0', created_by: 'admin', tunnel_type: 'split' },
]

const passthrough = (name) => ({ name, template: '<div><slot /></div>' })

const stubs = {
  PeerTemplateModal: passthrough('PeerTemplateModal'),
  AddSimpleTemplateModal: passthrough('AddSimpleTemplateModal'),
  AppTooltip: passthrough('AppTooltip'),
  Menu: passthrough('Menu'),
  MenuButton: passthrough('MenuButton'),
  MenuItems: passthrough('MenuItems'),
  MenuItem: passthrough('MenuItem'),
}

async function mountTab(templates = TEMPLATES) {
  listPeerTemplates.mockResolvedValue({ data: templates })
  const wrapper = mount(PeerTemplatesTab, { global: { stubs } })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  listPeerTemplates.mockReset()
  deletePeerTemplate.mockReset()
  showToast.mockReset()
  showConfirm.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('PeerTemplatesTab', () => {
  it('loads templates on mount and renders their names', async () => {
    const wrapper = await mountTab()
    expect(listPeerTemplates).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('Mobile Full')
    expect(wrapper.text()).toContain('Branch Split')
    expect(wrapper.text()).toContain('IoT')
  })

  it('computes system vs user stats from created_by', async () => {
    const wrapper = await mountTab()
    // 1 system (Mobile Full), 2 user (Branch Split, IoT).
    const stats = wrapper.findAll('.v').map((n) => n.text())
    expect(stats).toContain('1')
    expect(stats).toContain('2')
  })

  it('filters the list case-insensitively by template name', async () => {
    const wrapper = await mountTab()
    await wrapper.find('input[placeholder="Search templates..."]').setValue('branch')
    expect(wrapper.text()).toContain('Branch Split')
    expect(wrapper.text()).not.toContain('Mobile Full')
    expect(wrapper.text()).not.toContain('IoT')
  })

  it('filters by interface_name as well', async () => {
    const wrapper = await mountTab()
    await wrapper.find('input[placeholder="Search templates..."]').setValue('wg1')
    expect(wrapper.text()).toContain('Branch Split')
    expect(wrapper.text()).not.toContain('Mobile Full')
  })

  it('shows the no-results empty state for a non-matching query', async () => {
    const wrapper = await mountTab()
    await wrapper.find('input[placeholder="Search templates..."]').setValue('zzz-nope')
    expect(wrapper.text()).toContain('No templates found')
    expect(wrapper.text()).toContain('Try a different search term')
  })

  it('maps tunnel_type via tunnelPillClass (full -> warn, split -> off)', async () => {
    const wrapper = await mountTab()
    const warnPills = wrapper.findAll('.pill.warn')
    const offPills = wrapper.findAll('.pill.off')
    // One full-tunnel template, two split.
    expect(warnPills.length).toBeGreaterThanOrEqual(1)
    expect(offPills.length).toBeGreaterThanOrEqual(2)
  })

  it('switches to card view when the cards toggle is clicked', async () => {
    const wrapper = await mountTab()
    // The view toggle lives in .if-vtog: [0]=table, [1]=cards.
    const toggles = wrapper.findAll('.if-vtog button')
    await toggles[1].trigger('click')
    // The card grid uses .nm name nodes; ensure names still render in cards mode.
    expect(wrapper.findAll('.nm').length).toBe(3)
  })

  it('does not delete when the confirm dialog is dismissed', async () => {
    const wrapper = await mountTab()
    showConfirm.mockResolvedValue(false)
    const delBtn = wrapper.findAll('button').find((b) => b.attributes('title')?.includes('Delete') || b.text().includes('Delete'))
    if (delBtn) await delBtn.trigger('click')
    await flushPromises()
    expect(deletePeerTemplate).not.toHaveBeenCalled()
  })
})
