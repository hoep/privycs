// @vitest-environment jsdom
/**
 * RetentionConfigModal — unit tests
 *
 * Preset-vs-custom retention editor. Logic under test (all in the script):
 *   - mode toggle (preset/custom) drives which block renders + the isValid rule
 *     (preset → a preset must be selected; custom → a change reason is required)
 *   - the Apply button is disabled until isValid (and while loading)
 *   - applyConfiguration() branches: preset → applyPreset + agent-logs policy;
 *     custom → updateConfig (without agent_logs_retention_days) + an agent-logs
 *     policy update — then emits 'applied'
 *   - a thrown service error is captured into `error` (no 'applied' emit)
 *
 * The `../../services/dataRetentionApi` module is APP-LOCAL → vi.mock'd and
 * reset per-test. Headless Dialog/Transition + the NumberInput child are
 * pass-through stubs via global.stubs (never module-level) so they cannot leak.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import RetentionConfigModal from './RetentionConfigModal.vue'

const applyPreset = vi.fn()
const updateConfig = vi.fn()
const updateRetentionPolicy = vi.fn()

// Auth store: the modal stamps the current user's email onto updated_by.
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ user: { email: 'admin@example.com' } }),
}))

vi.mock('../../services/dataRetentionApi', () => ({
  applyPreset: (...a) => applyPreset(...a),
  updateConfig: (...a) => updateConfig(...a),
  updateRetentionPolicy: (...a) => updateRetentionPolicy(...a),
}))

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

const NumberInputStub = {
  name: 'NumberInput',
  props: ['modelValue'],
  emits: ['update:modelValue'],
  render() {
    return h('input', {
      class: 'ni-stub',
      value: this.modelValue,
      onInput: (e) => this.$emit('update:modelValue', Number(e.target.value)),
    })
  },
}

const PRESETS = [
  {
    preset: 'balanced',
    name: 'Balanced',
    description: 'Good default',
    raw_hours: 12,
    one_min_days: 7,
    five_min_days: 30,
    hourly_days: 90,
    daily_days: 730,
    non_aggregated_days: 730,
    estimated_size_mb: 500,
    estimated_savings_percent: 60,
  },
  {
    preset: 'minimal',
    name: 'Minimal',
    description: 'Tight storage',
    raw_hours: 6,
    one_min_days: 3,
    five_min_days: 7,
    hourly_days: 0,
    daily_days: 90,
    non_aggregated_days: 30,
    estimated_size_mb: 80,
    estimated_savings_percent: 90,
  },
]

function mountModal(props = {}) {
  return mount(RetentionConfigModal, {
    props: { presets: PRESETS, currentConfig: {}, ...props },
    global: {
      stubs: {
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        NumberInput: NumberInputStub,
      },
    },
  })
}

beforeEach(() => {
  applyPreset.mockReset().mockResolvedValue({})
  updateConfig.mockReset().mockResolvedValue({})
  updateRetentionPolicy.mockReset().mockResolvedValue({})
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('RetentionConfigModal', () => {
  it('renders one selectable tile per preset in preset mode', () => {
    const wrapper = mountModal()
    expect(wrapper.text()).toContain('Balanced')
    expect(wrapper.text()).toContain('Minimal')
  })

  it('disables Apply until a preset is selected (isValid)', async () => {
    const wrapper = mountModal()
    const applyBtn = wrapper.findAll('button').find((b) => b.text().includes('Apply Configuration'))
    expect(applyBtn.attributes('disabled')).toBeDefined()
    // Select a preset tile.
    const tile = wrapper.findAll('.rc-preset').find((t) => t.text().includes('Balanced'))
    await tile.trigger('click')
    expect(applyBtn.attributes('disabled')).toBeUndefined()
  })

  it('switching to custom mode reveals the change-reason field and requires it', async () => {
    const wrapper = mountModal()
    await wrapper.findAll('button').find((b) => b.text().includes('Custom Configuration')).trigger('click')
    expect(wrapper.find('textarea').exists()).toBe(true)
    const applyBtn = wrapper.findAll('button').find((b) => b.text().includes('Apply Configuration'))
    // Empty reason → invalid.
    expect(applyBtn.attributes('disabled')).toBeDefined()
    await wrapper.find('textarea').setValue('compliance update')
    expect(applyBtn.attributes('disabled')).toBeUndefined()
  })

  it('applying a preset calls only applyPreset (the backend sets agent_logs) and emits applied', async () => {
    const wrapper = mountModal()
    await wrapper.findAll('.rc-preset').find((t) => t.text().includes('Minimal')).trigger('click')
    await wrapper.findAll('button').find((b) => b.text().includes('Apply Configuration')).trigger('click')
    await flushPromises()
    expect(applyPreset).toHaveBeenCalledTimes(1)
    expect(applyPreset.mock.calls[0][0].preset).toBe('minimal')
    // The preset's own agent-log period is written server-side; the dialog
    // used to force 30 days here for every preset.
    expect(updateRetentionPolicy).not.toHaveBeenCalled()
    expect(wrapper.emitted('applied')).toBeTruthy()
  })

  it('custom save keeps the cleanup schedule and test mode of the current config', async () => {
    const wrapper = mountModal({
      currentConfig: { cleanup_enabled: true, cleanup_interval_hours: 12, dry_run: true, hourly_retention_days: 0, daily_retention_days: 0 },
    })
    await wrapper.findAll('button').find((b) => b.text().includes('Custom Configuration')).trigger('click')
    await wrapper.find('textarea').setValue('keep schedule')
    await wrapper.findAll('button').find((b) => b.text().includes('Apply Configuration')).trigger('click')
    await flushPromises()
    const payload = updateConfig.mock.calls[0][0]
    expect(payload.cleanup_enabled).toBe(true)
    expect(payload.cleanup_interval_hours).toBe(12)
    expect(payload.dry_run).toBe(true)
    // 0 means keep forever and must not turn into a default on save.
    expect(payload.hourly_retention_days).toBe(0)
    expect(payload.daily_retention_days).toBe(0)
  })

  it('applying custom config calls updateConfig without agent_logs_retention_days', async () => {
    const wrapper = mountModal({ currentConfig: { agent_logs_retention_days: 45 } })
    await wrapper.findAll('button').find((b) => b.text().includes('Custom Configuration')).trigger('click')
    await wrapper.find('textarea').setValue('tighten storage')
    await wrapper.findAll('button').find((b) => b.text().includes('Apply Configuration')).trigger('click')
    await flushPromises()
    expect(updateConfig).toHaveBeenCalledTimes(1)
    const payload = updateConfig.mock.calls[0][0]
    expect(payload).not.toHaveProperty('agent_logs_retention_days')
    expect(payload.change_reason).toBe('tighten storage')
    // agent_logs handled via the per-table policy update instead.
    expect(updateRetentionPolicy).toHaveBeenCalledWith(
      expect.objectContaining({ table_name: 'agent_logs', retention_days: 45 }),
    )
    expect(wrapper.emitted('applied')).toBeTruthy()
  })

  it('captures a service error into the error banner and does NOT emit applied', async () => {
    applyPreset.mockRejectedValueOnce(new Error('backend exploded'))
    const wrapper = mountModal()
    await wrapper.findAll('.rc-preset').find((t) => t.text().includes('Balanced')).trigger('click')
    await wrapper.findAll('button').find((b) => b.text().includes('Apply Configuration')).trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('backend exploded')
    expect(wrapper.emitted('applied')).toBeFalsy()
  })

  it('emits close when Cancel is clicked', async () => {
    const wrapper = mountModal()
    await wrapper.findAll('button').find((b) => b.text().trim() === 'Cancel').trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('does nothing when applyConfiguration runs while invalid (no service calls)', async () => {
    const wrapper = mountModal()
    // Nothing selected → isValid false → early return.
    wrapper.vm.applyConfiguration()
    await flushPromises()
    expect(applyPreset).not.toHaveBeenCalled()
    expect(updateConfig).not.toHaveBeenCalled()
  })
})
