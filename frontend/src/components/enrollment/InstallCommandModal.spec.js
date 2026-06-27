// @vitest-environment jsdom
/**
 * InstallCommandModal — unit tests
 *
 * Real logic:
 *   - v-if="open" gates the whole dialog.
 *   - installCommand: builds the curl one-liner from window.location + token id;
 *     empty string when no token.
 *   - manualConfig: JSON config embedding the token + ws gateway url.
 *   - formatExpiry: Unknown / Expired / "Nd Nh remaining" / "Nh remaining".
 *   - copyToClipboard: toggles the Copy/Copied label and calls addToast; uses
 *     the execCommand fallback when window.isSecureContext is false.
 *
 * useToast is an app-local composable -> mocked (reset in afterEach).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const addToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast }),
}))

import InstallCommandModal from './InstallCommandModal.vue'

const token = {
  id: 'tok-123',
  label: 'edge-site',
  token: 'secret-xyz',
  expires_at: null,
}

function mountModal(props = {}) {
  return mount(InstallCommandModal, {
    props: { open: true, token, ...props },
  })
}

// Snapshot navigator.clipboard / window.isSecureContext so we can drive the
// non-secure-context execCommand fallback and always restore originals.
const origClipboard = navigator.clipboard
const origSecureDesc = Object.getOwnPropertyDescriptor(window, 'isSecureContext')
const origExecDesc = Object.getOwnPropertyDescriptor(document, 'execCommand')

function setInsecureContext() {
  Object.defineProperty(window, 'isSecureContext', {
    value: false,
    configurable: true,
    writable: true,
  })
}

// jsdom does not implement document.execCommand; install a controllable stub.
function setExecCommand(fn) {
  Object.defineProperty(document, 'execCommand', {
    value: fn,
    configurable: true,
    writable: true,
  })
}

beforeEach(() => {
  addToast.mockClear()
})

afterEach(() => {
  vi.useRealTimers()
  if (origSecureDesc) {
    Object.defineProperty(window, 'isSecureContext', origSecureDesc)
  } else {
    delete window.isSecureContext
  }
  Object.defineProperty(navigator, 'clipboard', {
    value: origClipboard,
    configurable: true,
    writable: true,
  })
  if (origExecDesc) {
    Object.defineProperty(document, 'execCommand', origExecDesc)
  } else {
    delete document.execCommand
  }
})

describe('InstallCommandModal', () => {
  it('does not render the dialog when open is false', () => {
    const wrapper = mountModal({ open: false })
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('renders the token label and the curl install command', () => {
    const wrapper = mountModal()
    expect(wrapper.text()).toContain('edge-site')
    const pre = wrapper.get('pre').text()
    expect(pre).toContain('curl -fsSL')
    expect(pre).toContain('/api/v1/admin/enrollment-tokens/tok-123/install-script')
    expect(pre).toContain('| sudo bash')
  })

  it('produces an empty install command when no token is set', () => {
    const wrapper = mountModal({ token: null })
    expect(wrapper.get('pre').text().trim()).toBe('')
  })

  it('embeds the token and ws gateway url in the manual config when expanded', async () => {
    const wrapper = mountModal()
    const toggle = wrapper.findAll('button').find((b) => b.text().includes('Or manual setup'))
    await toggle.trigger('click')
    expect(wrapper.text()).toContain('Download agent binary')
    const config = wrapper.findAll('pre').map((p) => p.text()).join('\n')
    expect(config).toContain('secret-xyz')
    expect(config).toContain('ws://')
    expect(config).toContain('/ws/agent')
  })

  it('formatExpiry shows Unknown / Expired / remaining buckets', () => {
    expect(mountModal({ token: { ...token, expires_at: null } }).text()).not.toContain('remaining')

    const past = new Date(Date.now() - 60 * 60 * 1000).toISOString()
    expect(mountModal({ token: { ...token, expires_at: past } }).text()).toContain('Expired')

    const inHours = new Date(Date.now() + 5 * 60 * 60 * 1000).toISOString()
    expect(mountModal({ token: { ...token, expires_at: inHours } }).text()).toMatch(/\d+h remaining/)

    const inDays = new Date(Date.now() + 49 * 60 * 60 * 1000).toISOString()
    expect(mountModal({ token: { ...token, expires_at: inDays } }).text()).toMatch(/\d+d \d+h remaining/)
  })

  it('emits close from the overlay and the Done button', async () => {
    const wrapper = mountModal()
    await wrapper.get('.bg-overlay').trigger('click')
    const done = wrapper.findAll('button').find((b) => b.text().trim() === 'Done')
    await done.trigger('click')
    expect(wrapper.emitted('close').length).toBe(2)
  })

  it('copies via the execCommand fallback and toggles the Copy label', async () => {
    // Force the non-secure-context fallback path.
    setInsecureContext()
    const execSpy = vi.fn(() => true)
    setExecCommand(execSpy)
    vi.useFakeTimers()

    const wrapper = mountModal()
    const copyBtn = wrapper.findAll('button').find((b) => b.text().trim() === 'Copy')
    await copyBtn.trigger('click')
    await flushPromises()

    expect(execSpy).toHaveBeenCalledWith('copy')
    expect(addToast).toHaveBeenCalledWith('Copied to clipboard', 'success')
    expect(wrapper.findAll('button').some((b) => b.text().trim() === 'Copied')).toBe(true)
  })

  it('reports a failure toast when copying throws', async () => {
    setInsecureContext()
    setExecCommand(() => {
      throw new Error('denied')
    })

    const wrapper = mountModal()
    const copyBtn = wrapper.findAll('button').find((b) => b.text().trim() === 'Copy')
    await copyBtn.trigger('click')
    await flushPromises()

    expect(addToast).toHaveBeenCalledWith('Failed to copy to clipboard', 'error')
  })
})
