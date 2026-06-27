// @vitest-environment jsdom
/**
 * ToastContainer — unit tests
 *
 * ToastContainer reads from the module-singleton `useToast()` store. We drive
 * it by pushing toasts through the real composable, then assert the rendered
 * panels, the per-type icon branch, the accent/background style helpers, and
 * the close button -> removeToast wiring. We use fake timers so the
 * composable's auto-dismiss setTimeout never fires mid-assertion.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import ToastContainer from './ToastContainer.vue'
import { useToast } from '@/composables/useToast'

function mountContainer() {
  return mount(ToastContainer)
}

describe('ToastContainer', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    // Clean the shared singleton before each test for determinism.
    useToast().clearAllToasts()
  })

  afterEach(() => {
    useToast().clearAllToasts()
    vi.useRealTimers()
  })

  it('renders no toast panels when the store is empty', () => {
    const wrapper = mountContainer()
    expect(wrapper.findAll('.pointer-events-auto').length).toBe(0)
  })

  it('renders a panel per toast in the store', async () => {
    const { addToast } = useToast()
    addToast({ message: 'one', persistent: true })
    addToast({ message: 'two', persistent: true })
    const wrapper = mountContainer()
    await nextTick()
    expect(wrapper.findAll('.pointer-events-auto').length).toBe(2)
    expect(wrapper.text()).toContain('one')
    expect(wrapper.text()).toContain('two')
  })

  it('renders the title and message when both are present', async () => {
    const { addToast } = useToast()
    addToast({ title: 'Saved', message: 'Profile updated', type: 'success', persistent: true })
    const wrapper = mountContainer()
    await nextTick()
    expect(wrapper.text()).toContain('Saved')
    expect(wrapper.text()).toContain('Profile updated')
  })

  it('shows the success icon (teal) for a success toast and the info icon for default type', async () => {
    const { addToast } = useToast()
    addToast({ message: 'done', type: 'success', persistent: true })
    addToast({ message: 'fyi', persistent: true }) // default -> info
    const wrapper = mountContainer()
    await nextTick()
    // The per-type leading icon is colored via an inline style unique to its
    // branch (success -> var(--teal), default/info -> var(--info)).
    const html = wrapper.html()
    expect(html).toContain('color: var(--teal)')
    expect(html).toContain('color: var(--info)')
  })

  it('applies the per-type accent color in the panel border style', async () => {
    const { addToast } = useToast()
    addToast({ message: 'boom', type: 'error', persistent: true })
    const wrapper = mountContainer()
    await nextTick()
    const panel = wrapper.find('.pointer-events-auto')
    expect(panel.attributes('style')).toContain('var(--danger-fg)')
  })

  it('removes the toast from the store when the close button is clicked', async () => {
    const { addToast, toasts } = useToast()
    addToast({ message: 'closable', persistent: true })
    const wrapper = mountContainer()
    await nextTick()
    expect(toasts.value.length).toBe(1)

    await wrapper.find('.toast-close').trigger('click')
    await nextTick()

    expect(toasts.value.length).toBe(0)
    expect(wrapper.findAll('.pointer-events-auto').length).toBe(0)
  })
})
