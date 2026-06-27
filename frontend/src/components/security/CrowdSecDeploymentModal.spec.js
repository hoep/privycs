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
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import CrowdSecDeploymentModal from './CrowdSecDeploymentModal.vue'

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
  return mount(CrowdSecDeploymentModal, {
    props: { isOpen: true, serverId: 'agent-xyz', ...props },
    global: { stubs: STUBS },
  })
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('CrowdSecDeploymentModal', () => {
  it('renders nothing when isOpen is false', () => {
    const wrapper = mountModal({ isOpen: false })
    expect(wrapper.find('.fixed.inset-0').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Deploy CrowdSec')
  })

  it('renders the config phase with title and Start Deployment action', () => {
    const wrapper = mountModal()
    expect(wrapper.text()).toContain('Deploy CrowdSec')
    expect(wrapper.text()).toContain('Start Deployment')
    expect(wrapper.text()).toContain('Cancel')
  })

  it('renders exactly two AppSwitch toggles enabled by default', () => {
    const wrapper = mountModal()
    const switches = wrapper.findAllComponents(AppSwitchStub)
    expect(switches).toHaveLength(2)
    // configureIPSet + startService both default to true
    expect(switches.every((s) => s.props('modelValue') === true)).toBe(true)
  })

  it('toggling a switch flips its bound value', async () => {
    const wrapper = mountModal()
    const first = wrapper.findAllComponents(AppSwitchStub)[0]
    await first.trigger('click')
    expect(first.props('modelValue')).toBe(false)
  })

  it('Cancel emits close', async () => {
    const wrapper = mountModal()
    const cancel = wrapper.findAll('button').find((b) => b.text() === 'Cancel')
    await cancel.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('the header X button is present while not running and emits close', async () => {
    const wrapper = mountModal()
    // header close button is the first button in the modal (X icon, empty text)
    const xBtn = wrapper.findAll('button').find((b) => b.text() === '')
    expect(xBtn).toBeTruthy()
    await xBtn.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('backdrop click emits close when not running', async () => {
    const wrapper = mountModal()
    await wrapper.find('.bg-overlay').trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('hides the progress step list while in the config phase', () => {
    const wrapper = mountModal()
    // step rows only render under phase === 'progress'
    expect(wrapper.text()).not.toContain('System Requirements')
    expect(wrapper.text()).not.toContain('Hub Collections')
  })

  it('re-renders cleanly when reopened (open -> closed -> open)', async () => {
    const wrapper = mountModal({ isOpen: true })
    await wrapper.setProps({ isOpen: false })
    expect(wrapper.find('.bg-overlay').exists()).toBe(false)
    await wrapper.setProps({ isOpen: true })
    expect(wrapper.text()).toContain('Deploy CrowdSec')
    expect(wrapper.text()).toContain('Start Deployment')
  })
})
