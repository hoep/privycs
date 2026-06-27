// @vitest-environment jsdom
/**
 * InterfaceMigrationDialog — unit tests
 *
 * Clone/Move interface wizard. We mount it closed (isOpen=false) so the
 * TransitionRoot (:show="isOpen") renders nothing and the open-watcher's agent
 * fetch never fires — leaving the pure logic under test:
 *   - isOverlayRole / isOverlayClientRole: derived from the interfaceRole prop
 *   - buildRequest: assembles the MigrationRequest from props + vm form state,
 *     mapping empty overrides to undefined
 *   - selectedAgentName: resolves the picked agent id
 *   - sortedAgents / sortedTargetProviders: case-insensitive A->Z sort
 *   - progressPercent / statusColor: derived from the job ref
 *
 * APP-LOCAL deps (@/services/migrationApi, @/config/api) are vi.mock'd and reset
 * per-test. Headless UI + AppSwitch are mount-scoped stubs; no SHARED lib is
 * vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const apiRequest = vi.fn()

vi.mock('@/services/migrationApi', () => ({
  previewMigration: vi.fn(),
  executeMigration: vi.fn(),
  getMigrationJobStatus: vi.fn(),
  rollbackMigration: vi.fn(),
}))
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import InterfaceMigrationDialog from './InterfaceMigrationDialog.vue'

const passthrough = (tag = 'div') => ({ template: `<${tag}><slot /></${tag}>` })

const stubs = {
  Dialog: passthrough(),
  DialogPanel: passthrough(),
  DialogTitle: { template: '<h3><slot /></h3>' },
  TransitionRoot: { props: ['show'], template: '<div v-if="show"><slot /></div>' },
  RadioGroup: passthrough(),
  RadioGroupOption: passthrough(),
  Listbox: passthrough(),
  ListboxButton: { template: '<button><slot /></button>' },
  ListboxOptions: passthrough(),
  ListboxOption: passthrough(),
  AppSwitch: {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template: '<button class="app-switch" @click="$emit(\'update:modelValue\', !modelValue)" />',
  },
}

const baseProps = {
  isOpen: false,
  sourceAgentId: 'agent-src',
  protocol: 'wireguard',
  interfaceId: 42,
  interfaceName: 'wg0',
  interfaceRole: 'server',
}

function mountDialog(props = {}) {
  return mount(InterfaceMigrationDialog, {
    props: { ...baseProps, ...props },
    global: { stubs },
  })
}

describe('InterfaceMigrationDialog', () => {
  let wrapper
  beforeEach(async () => {
    apiRequest.mockResolvedValue({ agents: [] })
    wrapper = mountDialog()
    await flushPromises()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('does not fetch agents while closed', () => {
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('derives overlay-role flags from interfaceRole', () => {
    expect(wrapper.vm.isOverlayRole).toBe(false)
    expect(wrapper.vm.isOverlayClientRole).toBe(false)

    const clients = mountDialog({ interfaceRole: 'overlay_clients' })
    expect(clients.vm.isOverlayRole).toBe(true)
    expect(clients.vm.isOverlayClientRole).toBe(true)

    const providers = mountDialog({ interfaceRole: 'overlay_providers' })
    expect(providers.vm.isOverlayRole).toBe(true)
    expect(providers.vm.isOverlayClientRole).toBe(false)
  })

  it('buildRequest maps props + form state and empties to undefined', () => {
    wrapper.vm.selectedAgent = 'agent-tgt'
    wrapper.vm.mode = 'move'
    const req = wrapper.vm.buildRequest()
    expect(req.source_agent_id).toBe('agent-src')
    expect(req.target_agent_id).toBe('agent-tgt')
    expect(req.protocol).toBe('wireguard')
    expect(req.interface_id).toBe(42)
    expect(req.mode).toBe('move')
    expect(req.name_override).toBeUndefined()
    expect(req.port_override).toBeUndefined()
  })

  it('buildRequest carries non-empty overrides', () => {
    wrapper.vm.selectedAgent = 'agent-tgt'
    wrapper.vm.nameOverride = 'wg9'
    wrapper.vm.portOverride = 51900
    wrapper.vm.regenerateKeys = true
    const req = wrapper.vm.buildRequest()
    expect(req.name_override).toBe('wg9')
    expect(req.port_override).toBe(51900)
    expect(req.regenerate_keys).toBe(true)
  })

  it('selectedAgentName resolves to the picked agent id', async () => {
    wrapper.vm.agents = [{ id: 'agent-tgt', authenticated: true }]
    wrapper.vm.selectedAgent = 'agent-tgt'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.selectedAgentName).toBe('agent-tgt')
  })

  it('sortedAgents and sortedTargetProviders sort case-insensitively', async () => {
    wrapper.vm.agents = [{ id: 'agent-Z' }, { id: 'agent-a' }]
    wrapper.vm.targetProviders = [
      { id: 2, interface_name: 'Prov10' },
      { id: 1, interface_name: 'prov2' },
    ]
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedAgents.map(a => a.id)).toEqual(['agent-a', 'agent-Z'])
    expect(wrapper.vm.sortedTargetProviders.map(p => p.interface_name)).toEqual(['prov2', 'Prov10'])
  })

  it('progressPercent and statusColor reflect the job ref', async () => {
    expect(wrapper.vm.progressPercent).toBe(0)
    expect(wrapper.vm.statusColor).toBe('text-text-secondary')

    wrapper.vm.job = { progress: 70, status: 'completed' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.progressPercent).toBe(70)
    expect(wrapper.vm.statusColor).toBe('text-success-600')

    wrapper.vm.job = { progress: 10, status: 'failed' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.statusColor).toBe('text-error-600')
  })

  it('close emits close', () => {
    wrapper.vm.close()
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
