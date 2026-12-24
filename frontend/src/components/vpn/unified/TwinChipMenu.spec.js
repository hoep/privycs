// @vitest-environment jsdom
/**
 * TwinChipMenu — unit tests
 *
 * The pill reads source (left) ∞ clone (right). All the interesting logic
 * is computed: which side is bold, the left/right labels (with the
 * "N clones" collapse for a 1:N source), the autosync-all dot, the header
 * title/subtitle, and the pair resolution that the open/toggle/unlink
 * emits key on. We stub the Headless Menu primitives so MenuItem buttons
 * render eagerly, then assert labels, computed branches and the emits.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import TwinChipMenu from './TwinChipMenu.vue'

// Local Headless-Menu stubs via global.stubs (NOT a module-level vi.mock,
// which would leak a stripped-down @headlessui/vue into sibling specs that
// rely on the real primitives). Each renders its default slot eagerly.
const menuSlotStub = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false }) : [])
  },
})

const headlessStubs = {
  Menu: menuSlotStub('Menu'),
  MenuButton: menuSlotStub('MenuButton'),
  MenuItems: menuSlotStub('MenuItems'),
  MenuItem: menuSlotStub('MenuItem'),
}

function sourceLink(overrides = {}) {
  return {
    role: 'source',
    protocol: 'wireguard',
    selfId: 10,
    selfName: 'wg-home',
    counterparts: [{ interfaceId: 20, interfaceName: 'wg-clone', autosync: true, twinId: 't1' }],
    ...overrides,
  }
}

function cloneLink(overrides = {}) {
  return {
    role: 'clone',
    protocol: 'wireguard',
    selfId: 20,
    selfName: 'wg-clone',
    counterparts: [{ interfaceId: 10, interfaceName: 'wg-home', autosync: true, twinId: 't1' }],
    ...overrides,
  }
}

const mountChip = (link) =>
  mount(TwinChipMenu, { props: { link }, global: { stubs: { ...headlessStubs, teleport: true }, directives: { floatMenu: {} } } })

describe('TwinChipMenu', () => {
  it('puts the source on the left (bold) and clone on the right for a source role', () => {
    const wrapper = mountChip(sourceLink())
    const labels = wrapper.findAll('span[title]')
    // The first span with a title is the left label (selfName for source).
    expect(wrapper.text()).toContain('wg-home')
    expect(wrapper.text()).toContain('wg-clone')
    // Source side is the bold one.
    const boldLeft = wrapper.findAll('span').some(
      (s) => s.classes().includes('font-semibold') && s.text() === 'wg-home',
    )
    expect(boldLeft).toBe(true)
  })

  it('bolds the clone side (right) when the role is clone', () => {
    const wrapper = mountChip(cloneLink())
    const boldRight = wrapper.findAll('span').some(
      (s) => s.classes().includes('font-semibold') && s.text() === 'wg-clone',
    )
    expect(boldRight).toBe(true)
  })

  it('collapses a 1:N source right side to an "N clones" count', () => {
    const link = sourceLink({
      counterparts: [
        { interfaceId: 21, interfaceName: 'c1', autosync: true, twinId: 't1' },
        { interfaceId: 22, interfaceName: 'c2', autosync: false, twinId: 't2' },
      ],
    })
    const wrapper = mountChip(link)
    expect(wrapper.text()).toContain('2 clones')
    expect(wrapper.text()).toContain('Source of 2 managed clones')
  })

  it('marks the autosync dot active only when every counterpart syncs', () => {
    const allOn = mountChip(sourceLink())
    expect(allOn.html()).toContain('bg-success-500')

    const mixed = mountChip(sourceLink({
      counterparts: [
        { interfaceId: 21, interfaceName: 'c1', autosync: true, twinId: 't1' },
        { interfaceId: 22, interfaceName: 'c2', autosync: false, twinId: 't2' },
      ],
    }))
    // The header pill dot uses the text-tertiary fallback when not all sync.
    expect(mixed.html()).toContain('bg-text-tertiary/50')
  })

  it('renders the clone header copy for a clone role', () => {
    const wrapper = mountChip(cloneLink())
    expect(wrapper.text()).toContain('Managed twin clone')
    expect(wrapper.text()).toContain('Read-only mirror of wg-home')
  })

  it('emits open with the resolved parent/clone pair for a source', async () => {
    const wrapper = mountChip(sourceLink())
    const openBtn = wrapper.findAll('button').find((b) => b.text().includes('Open Gap Analyzer'))
    await openBtn.trigger('click')
    expect(wrapper.emitted('open')[0][0]).toEqual({ protocol: 'wireguard', parentId: 10, cloneId: 20 })
  })

  it('emits toggle-autosync with the negated next flag', async () => {
    const wrapper = mountChip(sourceLink())
    const toggleBtn = wrapper.findAll('button').find((b) => b.text().includes('autosync'))
    await toggleBtn.trigger('click')
    const payload = wrapper.emitted('toggle-autosync')[0][0]
    expect(payload).toEqual({ protocol: 'wireguard', cloneId: 20, next: false })
  })

  it('emits unlink keyed by the clone interface id', async () => {
    const wrapper = mountChip(cloneLink())
    const unlinkBtn = wrapper.findAll('button').find((b) => b.text().includes('Unlink twin'))
    await unlinkBtn.trigger('click')
    // For a clone role, the clone id is selfId (20).
    expect(wrapper.emitted('unlink')[0][0]).toEqual({ protocol: 'wireguard', cloneId: 20 })
  })
})
