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
 *
 * The modal is a Headless-UI `<Dialog>` (the .dlg design system), which
 * teleports its panel (and overlay) to document.body instead of rendering
 * inside the @vue/test-utils wrapper. Mounts use `attachTo: document.body`
 * and rendered-DOM assertions query `document.body` directly rather than
 * `wrapper`; `wrapper` is still used for `emitted(...)` checks.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// Headless-UI Dialog (the .dlg modal shell) needs ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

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
  // attachTo body so Headless-UI's Dialog can teleport its panel into a real
  // DOM node (the .dlg panel and overlay render in document.body, not inside
  // the wrapper).
  return mount(InstallCommandModal, {
    props: { open: true, token, ...props },
    attachTo: document.body,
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
  // Remove any teleported Headless-UI dialog nodes left in body between tests.
  document.body.innerHTML = ''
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
  it('does not render the dialog when open is false', async () => {
    mountModal({ open: false })
    await flushPromises()
    // Headless-UI teleports the panel to document.body; nothing when closed.
    expect(document.body.querySelector('.dlg')).toBeNull()
  })

  it('renders the token label and the curl install command', async () => {
    mountModal()
    await flushPromises()
    expect(document.body.textContent).toContain('edge-site')
    const pre = document.body.querySelector('pre').textContent
    expect(pre).toContain('curl -fsSL')
    expect(pre).toContain('/api/v1/admin/enrollment-tokens/tok-123/install-script?token=')
    expect(pre).toContain('" | sudo bash')
  })

  it('asks for OpenVPN and strongSwan by default and drops a protocol when switched off', async () => {
    mountModal()
    await flushPromises()
    const pre = () => document.body.querySelector('pre').textContent
    expect(pre()).toContain('&openvpn=1&ipsec=1"')
    const ipsec = document.body.querySelector('button[data-protocol="ipsec"]')
    expect(ipsec.getAttribute('aria-checked')).toBe('true')
    ipsec.click()
    await flushPromises()
    expect(ipsec.getAttribute('aria-checked')).toBe('false')
    expect(pre()).toContain('&openvpn=1&ipsec=0"')
    document.body.querySelector('button[data-protocol="openvpn"]').click()
    await flushPromises()
    expect(pre()).toContain('&openvpn=0&ipsec=0"')
  })

  it('produces an empty install command when no token is set', async () => {
    mountModal({ token: null })
    await flushPromises()
    expect(document.body.querySelector('pre').textContent.trim()).toBe('')
  })

  it('embeds the token and ws gateway url in the manual config when expanded', async () => {
    mountModal()
    await flushPromises()
    const toggle = [...document.body.querySelectorAll('button')].find((b) => b.textContent.includes('Or manual setup'))
    toggle.click()
    await flushPromises()
    expect(document.body.textContent).toContain('Download agent binary')
    const config = [...document.body.querySelectorAll('pre')].map((p) => p.textContent).join('\n')
    expect(config).toContain('secret-xyz')
    expect(config).toContain('ws://')
    expect(config).toContain('/ws/agent')
  })

  it('formatExpiry shows Unknown / Expired / remaining buckets', async () => {
    let wrapper = mountModal({ token: { ...token, expires_at: null } })
    await flushPromises()
    expect(document.body.textContent).not.toContain('remaining')
    wrapper.unmount()

    const past = new Date(Date.now() - 60 * 60 * 1000).toISOString()
    wrapper = mountModal({ token: { ...token, expires_at: past } })
    await flushPromises()
    expect(document.body.textContent).toContain('Expired')
    wrapper.unmount()

    const inHours = new Date(Date.now() + 5 * 60 * 60 * 1000).toISOString()
    wrapper = mountModal({ token: { ...token, expires_at: inHours } })
    await flushPromises()
    expect(document.body.textContent).toMatch(/\d+h remaining/)
    wrapper.unmount()

    const inDays = new Date(Date.now() + 49 * 60 * 60 * 1000).toISOString()
    wrapper = mountModal({ token: { ...token, expires_at: inDays } })
    await flushPromises()
    expect(document.body.textContent).toMatch(/\d+d \d+h remaining/)
    wrapper.unmount()
  })

  it('emits close from the close (x) button and the Done button', async () => {
    const wrapper = mountModal()
    await flushPromises()
    // Close path 1: the header X button (both it and the backdrop emit close;
    // jsdom can't faithfully replay Headless-UI's backdrop outside-click).
    document.body.querySelector('button.x').click()
    await flushPromises()
    // Close path 2: the explicit Done button.
    const done = [...document.body.querySelectorAll('button')].find((b) => b.textContent.trim() === 'Done')
    done.click()
    await flushPromises()
    expect(wrapper.emitted('close').length).toBe(2)
  })

  it('copies via the execCommand fallback and toggles the Copy label', async () => {
    // Force the non-secure-context fallback path.
    setInsecureContext()
    const execSpy = vi.fn(() => true)
    setExecCommand(execSpy)
    vi.useFakeTimers()

    mountModal()
    await flushPromises()
    const copyBtn = [...document.body.querySelectorAll('button')].find((b) => b.textContent.trim() === 'Copy')
    copyBtn.click()
    await flushPromises()

    expect(execSpy).toHaveBeenCalledWith('copy')
    expect(addToast).toHaveBeenCalledWith('Copied to clipboard', 'success')
    expect([...document.body.querySelectorAll('button')].some((b) => b.textContent.trim() === 'Copied')).toBe(true)
  })

  it('reports a failure toast when copying throws', async () => {
    setInsecureContext()
    setExecCommand(() => {
      throw new Error('denied')
    })

    mountModal()
    await flushPromises()
    const copyBtn = [...document.body.querySelectorAll('button')].find((b) => b.textContent.trim() === 'Copy')
    copyBtn.click()
    await flushPromises()

    expect(addToast).toHaveBeenCalledWith('Failed to copy to clipboard', 'error')
  })
})
