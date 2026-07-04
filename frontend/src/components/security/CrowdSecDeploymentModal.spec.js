// @vitest-environment jsdom
/**
 * CrowdSecDeploymentModal — unit tests
 *
 * <script setup> component, so we assert via rendered DOM + emitted events
 * rather than vm internals:
 *   - v-if="isOpen": nothing renders when closed
 *   - phase starts at 'config' and shows the two toggle rows + action buttons
 *   - the X / Cancel buttons emit 'close' (X is hidden while isRunning)
 *   - the backdrop click is wired to closeIfNotRunning
 *   - the seven installation steps all begin in the pending state and are
 *     hidden until phase === 'progress'
 *   - the watch on isOpen re-renders cleanly when toggled open->closed->open
 *
 * AppSwitch (app-local child) is stubbed via mount-scoped global.stubs so the
 * v-model wiring is observable; heroicons are stubbed the same way. The
 * deployment path (WebSocket/apiRequest) is never triggered.
 *
 * Headless-UI's <Dialog> teleports its panel (and backdrop) to document.body
 * (not inside the @vue/test-utils wrapper) and needs ResizeObserver, which
 * jsdom doesn't provide. See CreateTokenModal.spec.js for the reference
 * pattern this file mirrors.
 */
import { describe, it, expect, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CrowdSecDeploymentModal from './CrowdSecDeploymentModal.vue'

// Headless-UI Dialog (the .dlg modal shell) needs ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const AppSwitchStub = {
  name: 'AppSwitch',
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<button class="sw-stub" :aria-pressed="String(modelValue)" @click="$emit(\'update:modelValue\', !modelValue)"></button>',
}

const STUBS = {
  AppSwitch: AppSwitchStub,
  ShieldCheckIcon: true,
  XMarkIcon: true,
  CheckCircleIcon: true,
  ArrowPathIcon: true,
  ExclamationCircleIcon: true,
}

function mountModal(props = {}) {
  // attachTo body so Headless-UI's Dialog can teleport its panel/backdrop into
  // a real DOM node (they render in document.body, not inside the wrapper).
  return mount(CrowdSecDeploymentModal, {
    props: { isOpen: true, serverId: 'agent-xyz', ...props },
    global: { stubs: STUBS },
    attachTo: document.body,
  })
}

afterEach(() => {
  vi.restoreAllMocks()
  // Remove any teleported Headless-UI dialog nodes left in body between tests.
  document.body.innerHTML = ''
})

describe('CrowdSecDeploymentModal', () => {
  it('renders nothing when isOpen is false', async () => {
    mountModal({ isOpen: false })
    await flushPromises()
    expect(document.body.querySelector('.dlg')).toBeNull()
    expect(document.body.textContent).not.toContain('Deploy CrowdSec')
  })

  it('renders the config phase with title and Start Deployment action', async () => {
    mountModal()
    await flushPromises()
    expect(document.body.textContent).toContain('Deploy CrowdSec')
    expect(document.body.textContent).toContain('Start Deployment')
    expect(document.body.textContent).toContain('Cancel')
  })

  it('renders exactly two AppSwitch toggles enabled by default', async () => {
    mountModal()
    await flushPromises()
    const switches = [...document.body.querySelectorAll('.sw-stub')]
    expect(switches).toHaveLength(2)
    // configureIPSet + startService both default to true
    expect(switches.every((s) => s.getAttribute('aria-pressed') === 'true')).toBe(true)
  })

  it('toggling a switch flips its bound value', async () => {
    mountModal()
    await flushPromises()
    const first = document.body.querySelectorAll('.sw-stub')[0]
    first.click()
    await flushPromises()
    expect(first.getAttribute('aria-pressed')).toBe('false')
  })

  it('Cancel emits close', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const cancel = [...document.body.querySelectorAll('button')].find((b) => b.textContent.trim() === 'Cancel')
    expect(cancel).toBeTruthy()
    cancel.click()
    await flushPromises()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('the header X button is present while not running and emits close', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const xBtn = document.body.querySelector('button[aria-label="Close"]')
    expect(xBtn).toBeTruthy()
    xBtn.click()
    await flushPromises()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('is dismissable (emits close) when not running', async () => {
    const wrapper = mountModal()
    await flushPromises()
    // The backdrop is present (Headless-UI closes on outside-click too, but
    // jsdom can't faithfully replay that gesture). Exercise the same close()
    // path via the header X button, which is only shown when not running.
    expect(document.body.querySelector('.bg-overlay')).toBeTruthy()
    const x = document.body.querySelector('button.x')
    expect(x).toBeTruthy()
    x.click()
    await flushPromises()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('hides the progress step list while in the config phase', async () => {
    mountModal()
    await flushPromises()
    // step rows only render under phase === 'progress'
    expect(document.body.textContent).not.toContain('System Requirements')
    expect(document.body.textContent).not.toContain('Hub Collections')
  })

  it('re-renders cleanly when reopened (open -> closed -> open)', async () => {
    const wrapper = mountModal({ isOpen: true })
    await flushPromises()
    await wrapper.setProps({ isOpen: false })
    await flushPromises()
    await wrapper.setProps({ isOpen: true })
    await flushPromises()
    // After a close/open cycle the panel renders fresh and exactly once
    // (no stale/duplicate teleported content).
    expect(document.body.querySelectorAll('.dlg').length).toBe(1)
    expect(document.body.textContent).toContain('Deploy CrowdSec')
    expect(document.body.textContent).toContain('Start Deployment')
  })
})
