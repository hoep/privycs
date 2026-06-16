<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { TransitionRoot, Dialog, DialogPanel, DialogTitle, RadioGroup, RadioGroupOption, Switch, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import {
  ArrowsRightLeftIcon, DocumentDuplicateIcon, ArrowRightIcon,
  ExclamationTriangleIcon, CheckCircleIcon, XCircleIcon,
  ServerIcon, XMarkIcon, ChevronUpDownIcon, CheckIcon
} from '@heroicons/vue/24/outline'
import { previewMigration, executeMigration, getMigrationJobStatus, rollbackMigration } from '@/services/migrationApi'
import type { MigrationRequest, MigrationPreview, MigrationJob } from '@/services/migrationApi'
import { apiRequest } from '@/config/api'

const props = defineProps<{
  isOpen: boolean
  sourceAgentId: string
  protocol: string
  interfaceId: number
  interfaceName: string
  interfaceRole: string
}>()

const emit = defineEmits(['close', 'migrated'])

// Step management
const step = ref(1)
const isLoading = ref(false)
const error = ref('')

// Step 1: Target agent
const agents = ref<any[]>([])
const selectedAgent = ref('')

// Step 2: Options
const mode = ref<'clone' | 'move'>('clone')
const nameOverride = ref('')
const portOverride = ref(0)
const addressOverride = ref('')
const ipv6AddressOverride = ref('')
const regenerateKeys = ref(false)
const includeOverlay = ref(true)
const includeConnect = ref(true)
const includeTokens = ref(true)

// Step 3: Preview
const preview = ref<MigrationPreview | null>(null)

// Step 4: Progress
const job = ref<MigrationJob | null>(null)
const pollInterval = ref<any>(null)

const isOverlayRole = computed(() =>
  props.interfaceRole?.includes('overlay')
)
const isOverlayClientRole = computed(() =>
  props.interfaceRole === 'overlay_clients'
)

// Target agent overlay providers (for clone mode provider selection)
const targetProviders = ref<any[]>([])
const selectedTargetProvider = ref<any>(null)

// Load overlay providers when target agent changes (for overlay_clients clone)
watch(selectedAgent, async (agentId) => {
  targetProviders.value = []
  selectedTargetProvider.value = null
  if (!agentId || !isOverlayClientRole.value) return
  try {
    const data = await apiRequest(`/api/v1/interfaces?agent_id=${agentId}`)
    const ifaces = Array.isArray(data) ? data : (data.interfaces || [])
    targetProviders.value = ifaces
      .filter((i: any) => i.interface_role === 'overlay_providers')
      .map((i: any) => ({ id: i.id, interface_name: i.interface_name, exit_count: i.peers_count || 0 }))
  } catch (e) {
    targetProviders.value = []
  }
})

// Load agents when dialog opens
watch(() => props.isOpen, async (open) => {
  if (open) {
    step.value = 1
    error.value = ''
    preview.value = null
    job.value = null
    selectedAgent.value = ''
    mode.value = 'clone'
    nameOverride.value = ''
    portOverride.value = 0
    addressOverride.value = ''
    ipv6AddressOverride.value = ''
    regenerateKeys.value = false
    includeOverlay.value = true
    includeConnect.value = true
    includeTokens.value = true

    try {
      const data = await apiRequest('/api/v1/agents')
      agents.value = (Array.isArray(data) ? data : data.agents || [])
        .filter((a: any) => a.id !== props.sourceAgentId && a.authenticated)
    } catch (e) {
      agents.value = []
    }
  } else {
    if (pollInterval.value) clearInterval(pollInterval.value)
  }
})

function buildRequest(): MigrationRequest {
  return {
    source_agent_id: props.sourceAgentId,
    target_agent_id: selectedAgent.value,
    protocol: props.protocol,
    interface_id: props.interfaceId,
    mode: mode.value,
    name_override: nameOverride.value || undefined,
    port_override: portOverride.value || undefined,
    address_override: addressOverride.value || undefined,
    ipv6_address_override: ipv6AddressOverride.value || undefined,
    regenerate_keys: regenerateKeys.value,
    include_overlay_providers: includeOverlay.value,
    include_connect_clients: includeConnect.value,
    include_enrollment_tokens: includeTokens.value,
    target_overlay_provider_id: selectedTargetProvider.value?.id || undefined,
  }
}

async function loadPreview() {
  isLoading.value = true
  error.value = ''
  try {
    const result = await previewMigration(buildRequest())
    if (result.success) {
      preview.value = result.preview
      // Pre-fill name from preview suggestion if not already set
      if (!nameOverride.value && result.preview?.suggested_name) {
        nameOverride.value = result.preview.suggested_name
      }
      step.value = 4
    } else {
      error.value = (result as any).message || 'Preview failed'
    }
  } catch (e: any) {
    error.value = e.message || 'Failed to load preview'
  } finally {
    isLoading.value = false
  }
}

async function startMigration() {
  isLoading.value = true
  error.value = ''
  try {
    const result = await executeMigration(buildRequest())
    if (result.success) {
      job.value = result.job
      step.value = 5
      // Poll for progress
      pollInterval.value = setInterval(async () => {
        if (!job.value) return
        try {
          const status = await getMigrationJobStatus(job.value.id)
          if (status.success) {
            job.value = status.job
            if (['completed', 'failed', 'rolled_back'].includes(status.job.status)) {
              clearInterval(pollInterval.value)
              if (status.job.status === 'completed') {
                emit('migrated')
              }
            }
          }
        } catch { /* ignore poll errors */ }
      }, 2000)
    } else {
      error.value = (result as any).message || 'Migration failed to start'
    }
  } catch (e: any) {
    error.value = e.message || 'Failed to start migration'
  } finally {
    isLoading.value = false
  }
}

async function handleRollback() {
  if (!job.value) return
  isLoading.value = true
  try {
    await rollbackMigration(job.value.id)
    job.value.status = 'rolled_back'
  } catch (e: any) {
    error.value = e.message || 'Rollback failed'
  } finally {
    isLoading.value = false
  }
}

function close() {
  if (pollInterval.value) clearInterval(pollInterval.value)
  emit('close')
}

const selectedAgentName = computed(() => {
  const agent = agents.value.find(a => a.id === selectedAgent.value)
  return agent?.id || selectedAgent.value
})

// Alphabetically-sorted copies of the entity dropdown collections (A->Z,
// case-insensitive), sorted by the same expression shown as the label.
const sortedAgents = computed(() =>
  [...(agents.value ?? [])].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true })
  )
)
const sortedTargetProviders = computed(() =>
  [...(targetProviders.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

const modeOptions = [
  { value: 'clone', label: 'Clone', description: 'Copy interface to target agent. Source remains active.', icon: DocumentDuplicateIcon },
  { value: 'move', label: 'Move', description: 'Move interface to target agent. Source will be removed.', icon: ArrowRightIcon },
]

const progressPercent = computed(() => job.value?.progress || 0)
const statusColor = computed(() => {
  if (!job.value) return 'text-text-secondary'
  switch (job.value.status) {
    case 'completed': return 'text-success-600'
    case 'failed': return 'text-error-600'
    case 'rolled_back': return 'text-warning-600'
    default: return 'text-primary-600'
  }
})
</script>

<template>
  <TransitionRoot :show="isOpen" as="template">
    <Dialog @close="close" class="relative z-50">
      <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
      <div class="fixed inset-0 flex items-center justify-center p-4">
        <DialogPanel class="w-full max-w-2xl bg-surface rounded-2xl border border-border shadow-xl">
          <!-- Header -->
          <div class="flex items-center justify-between px-6 py-4 border-b border-border">
            <DialogTitle class="text-lg font-semibold text-text flex items-center gap-2">
              <ArrowsRightLeftIcon class="w-5 h-5 text-primary-600" />
              Clone / Move Interface
            </DialogTitle>
            <button @click="close" class="p-1 rounded-lg text-text-tertiary hover:bg-surface-hover">
              <XMarkIcon class="w-5 h-5" />
            </button>
          </div>

          <!-- Step indicator -->
          <div class="px-6 pt-4">
            <div class="flex items-center gap-2 text-xs text-text-tertiary">
              <span :class="step >= 1 ? 'text-primary-600 font-medium' : ''">1. Target</span>
              <span class="text-border">></span>
              <span :class="step >= 2 ? 'text-primary-600 font-medium' : ''">2. Options</span>
              <span class="text-border">></span>
              <span :class="step >= 3 ? 'text-primary-600 font-medium' : ''">3. Network</span>
              <span class="text-border">></span>
              <span :class="step >= 4 ? 'text-primary-600 font-medium' : ''">4. Preview</span>
              <span class="text-border">></span>
              <span :class="step >= 5 ? 'text-primary-600 font-medium' : ''">5. Execute</span>
            </div>
          </div>

          <div class="px-6 py-5 space-y-4 max-h-[75vh]" :class="step === 1 ? 'overflow-visible' : 'overflow-y-auto'">
            <!-- Error -->
            <div v-if="error" class="rounded-lg bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 p-3">
              <p class="text-sm text-error-700 dark:text-error-300">{{ error }}</p>
            </div>

            <!-- Step 1: Select Target Agent -->
            <div v-if="step === 1">
              <p class="text-sm text-text-secondary mb-4">
                Select the target agent for <span class="font-medium text-text">{{ interfaceName }}</span>
                ({{ protocol }}, {{ interfaceRole }})
              </p>

              <div v-if="agents.length === 0" class="text-center py-8 text-text-tertiary">
                <ServerIcon class="w-10 h-10 mx-auto mb-2 opacity-50" />
                <p class="text-sm">No other connected agents available</p>
              </div>

              <Listbox v-else v-model="selectedAgent">
                <div class="relative">
                  <ListboxButton class="relative w-full cursor-pointer rounded-lg border border-border bg-background py-3 pl-4 pr-10 text-left text-sm text-text shadow-sm hover:bg-surface-hover transition-colors">
                    <span v-if="selectedAgent" class="flex items-center gap-2">
                      <span class="w-2 h-2 rounded-full bg-success-500 flex-shrink-0" />
                      <span class="truncate">{{ selectedAgentName }}</span>
                    </span>
                    <span v-else class="text-text-tertiary">Select target agent...</span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                      <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                    </span>
                  </ListboxButton>
                  <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                    <ListboxOptions class="absolute z-50 mt-1 w-full overflow-auto rounded-lg bg-surface border border-border py-1 shadow-lg">
                      <ListboxOption v-for="agent in sortedAgents" :key="agent.id" :value="agent.id" v-slot="{ active, selected }">
                        <div class="relative cursor-pointer select-none py-2.5 pl-10 pr-4 transition-colors"
                          :class="active ? 'bg-[rgba(0,205,171,0.12)] text-text' : 'text-text'">
                          <div class="flex items-center gap-2">
                            <span class="w-2 h-2 rounded-full flex-shrink-0" :class="agent.authenticated ? 'bg-success-500' : 'bg-error-500'" />
                            <span class="truncate text-sm" :class="selected ? 'font-semibold' : 'font-normal'">{{ agent.id }}</span>
                            <span class="text-xs text-text-tertiary ml-auto">{{ agent.version }}</span>
                          </div>
                          <p class="text-xs text-text-tertiary mt-0.5 ml-4">{{ agent.location || agent.id }}</p>
                          <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
                            <CheckIcon class="h-4 w-4" />
                          </span>
                        </div>
                      </ListboxOption>
                    </ListboxOptions>
                  </transition>
                </div>
              </Listbox>
            </div>

            <!-- Step 2: Options -->
            <div v-if="step === 2" class="space-y-5">
              <!-- Mode selection -->
              <div>
                <label class="text-sm font-medium text-text mb-2 block">Migration Mode</label>
                <RadioGroup v-model="mode" class="grid grid-cols-2 gap-3">
                  <RadioGroupOption v-for="opt in modeOptions" :key="opt.value" :value="opt.value" v-slot="{ checked }">
                    <div class="cursor-pointer rounded-lg border p-3 transition-colors"
                      :class="checked ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border hover:bg-surface-hover'">
                      <div class="flex items-center gap-2 mb-1">
                        <component :is="opt.icon" class="w-4 h-4" :class="checked ? 'text-primary-600' : 'text-text-tertiary'" />
                        <span class="text-sm font-medium text-text">{{ opt.label }}</span>
                      </div>
                      <p class="text-xs text-text-tertiary">{{ opt.description }}</p>
                    </div>
                  </RadioGroupOption>
                </RadioGroup>
              </div>

              <!-- Interface Name -->
              <div>
                <label class="text-sm font-medium text-text mb-1.5 block">Interface Name</label>
                <input v-model="nameOverride" type="text" maxlength="15" placeholder="Auto-generated if empty"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-background text-sm font-mono" />
                <p class="mt-1 text-xs text-text-tertiary">Max 15 characters (Linux limit). Leave empty for auto-generated name.</p>
              </div>

              <!-- Toggles -->
              <div class="space-y-3">
                <div class="flex items-center justify-between">
                  <div>
                    <p class="text-sm text-text">Regenerate Keys</p>
                    <p class="text-xs text-text-tertiary">Generate new key pair (all peers need update)</p>
                  </div>
                  <Switch v-model="regenerateKeys"
                    :class="regenerateKeys ? 'bg-primary-600' : 'bg-border-secondary dark:bg-border'"
                    class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors">
                    <span :class="regenerateKeys ? 'translate-x-6' : 'translate-x-1'"
                      class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform" />
                  </Switch>
                </div>

                <div v-if="isOverlayRole" class="flex items-center justify-between">
                  <div>
                    <p class="text-sm text-text">Include Overlay Providers</p>
                    <p class="text-xs text-text-tertiary">Copy all exit nodes and namespaces</p>
                  </div>
                  <Switch v-model="includeOverlay"
                    :class="includeOverlay ? 'bg-primary-600' : 'bg-border-secondary dark:bg-border'"
                    class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors">
                    <span :class="includeOverlay ? 'translate-x-6' : 'translate-x-1'"
                      class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform" />
                  </Switch>
                </div>

                <!-- Overlay Client Info Banner -->
                <div v-if="isOverlayClientRole" class="rounded-lg border border-info-500/30 bg-info-500/5 p-3 space-y-3">
                  <div>
                    <p class="text-sm font-medium text-info-600 dark:text-info-400">
                      {{ mode === 'move' ? 'Overlay provider link will be preserved during move' : 'Cloned interface will reference the same overlay provider' }}
                    </p>
                    <p class="text-xs text-text-tertiary mt-1">
                      Bypass networks and routing rules will be copied automatically.
                    </p>
                  </div>

                  <!-- Clone: Target Provider Selection -->
                  <div v-if="mode === 'clone' && targetProviders.length > 0">
                    <p class="text-sm text-text mb-1">Target Overlay Provider</p>
                    <Listbox v-model="selectedTargetProvider">
                      <div class="relative">
                        <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedTargetProvider ? selectedTargetProvider.interface_name : 'Keep current provider' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                          </span>
                        </ListboxButton>
                        <ListboxOptions class="absolute z-10 mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-border focus:outline-none sm:text-sm">
                          <ListboxOption :value="null" v-slot="{ active, selected }" class="cursor-default select-none relative py-2 pl-3 pr-9" :class="active ? 'bg-primary-600 text-white' : 'text-text'">
                            <span :class="selected ? 'font-semibold' : ''">Keep current provider</span>
                            <span v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-4"><CheckIcon class="h-5 w-5" /></span>
                          </ListboxOption>
                          <ListboxOption v-for="p in sortedTargetProviders" :key="p.id" :value="p" v-slot="{ active, selected }" class="cursor-default select-none relative py-2 pl-3 pr-9" :class="active ? 'bg-primary-600 text-white' : 'text-text'">
                            <div>
                              <span :class="selected ? 'font-semibold' : ''">{{ p.interface_name }}</span>
                              <span class="text-xs ml-2" :class="active ? 'text-primary-200' : 'text-text-tertiary'">{{ p.exit_count }} exits</span>
                            </div>
                            <span v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-4"><CheckIcon class="h-5 w-5" /></span>
                          </ListboxOption>
                        </ListboxOptions>
                      </div>
                    </Listbox>
                    <p class="text-xs text-text-tertiary mt-1">Select which overlay provider on the target agent should be used</p>
                  </div>
                </div>

                <div class="flex items-center justify-between">
                  <div>
                    <p class="text-sm text-text">Include Connect Clients</p>
                    <p class="text-xs text-text-tertiary">Copy connect client credentials</p>
                  </div>
                  <Switch v-model="includeConnect"
                    :class="includeConnect ? 'bg-primary-600' : 'bg-border-secondary dark:bg-border'"
                    class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors">
                    <span :class="includeConnect ? 'translate-x-6' : 'translate-x-1'"
                      class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform" />
                  </Switch>
                </div>

                <div class="flex items-center justify-between">
                  <div>
                    <p class="text-sm text-text">Include Enrollment Tokens</p>
                    <p class="text-xs text-text-tertiary">Copy enrollment tokens for new devices</p>
                  </div>
                  <Switch v-model="includeTokens"
                    :class="includeTokens ? 'bg-primary-600' : 'bg-border-secondary dark:bg-border'"
                    class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors">
                    <span :class="includeTokens ? 'translate-x-6' : 'translate-x-1'"
                      class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform" />
                  </Switch>
                </div>
              </div>
            </div>

            <!-- Step 3: Preview -->
            <!-- Step 3: Network Configuration -->
            <div v-if="step === 3" class="space-y-5">
              <p class="text-sm text-text-secondary">Configure network settings for the cloned interface on the target agent.</p>

              <!-- IPv4 Address -->
              <div>
                <label class="text-sm font-medium text-text mb-1.5 block">IPv4 Address</label>
                <input v-model="addressOverride" type="text" placeholder="Keep source address"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-background text-sm font-mono" />
                <p class="mt-1 text-xs text-text-tertiary">CIDR notation, e.g. 10.100.115.254/24. Leave empty to keep source address.</p>
              </div>

              <!-- IPv6 Address -->
              <div>
                <label class="text-sm font-medium text-text mb-1.5 block">IPv6 Address <span class="text-text-tertiary font-normal">(optional)</span></label>
                <input v-model="ipv6AddressOverride" type="text" placeholder="No IPv6 address"
                  class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-background text-sm font-mono" />
                <p class="mt-1 text-xs text-text-tertiary">CIDR notation, e.g. fd42:42:45::1/64. Appended as secondary address.</p>
              </div>

              <!-- Port -->
              <div>
                <label class="text-sm font-medium text-text mb-1.5 block">Listen Port</label>
                <div class="relative">
                  <input v-model.number="portOverride" type="number" min="0" max="65535" placeholder="0 = auto-detect"
                    class="block w-full rounded-lg border-0 py-2.5 pl-3 pr-16 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-background text-sm [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none" />
                  <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                    <button type="button" @click="portOverride = Math.min(65535, (portOverride || 0) + 1)"
                      class="flex-1 flex items-center justify-center px-2 text-text-tertiary hover:text-text hover:bg-surface-hover rounded-tr-lg transition-colors">
                      <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5"><path stroke-linecap="round" stroke-linejoin="round" d="M4.5 15.75l7.5-7.5 7.5 7.5" /></svg>
                    </button>
                    <div class="border-t border-border" />
                    <button type="button" @click="portOverride = Math.max(0, (portOverride || 0) - 1)"
                      class="flex-1 flex items-center justify-center px-2 text-text-tertiary hover:text-text hover:bg-surface-hover rounded-br-lg transition-colors">
                      <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5"><path stroke-linecap="round" stroke-linejoin="round" d="M19.5 8.25l-7.5 7.5-7.5-7.5" /></svg>
                    </button>
                  </div>
                </div>
                <p class="mt-1 text-xs text-text-tertiary">Leave at 0 to auto-detect the next available port</p>
              </div>
            </div>

            <!-- Step 4: Preview -->
            <div v-if="step === 4 && preview" class="space-y-4">
              <div class="text-sm text-text-secondary">
                {{ mode === 'move' ? 'Moving' : 'Cloning' }}
                <span class="font-medium text-text">{{ preview.interface.name }}</span>
                to <span class="font-medium text-text">{{ selectedAgentName }}</span>
              </div>

              <!-- Summary cards -->
              <div class="grid grid-cols-3 gap-3">
                <div class="rounded-lg border border-border p-3 text-center">
                  <p class="text-2xl font-bold text-text">{{ preview.peers_count }}</p>
                  <p class="text-xs text-text-tertiary">Peers</p>
                </div>
                <div class="rounded-lg border border-border p-3 text-center">
                  <p class="text-2xl font-bold text-text">{{ preview.overlay_providers_count }}</p>
                  <p class="text-xs text-text-tertiary">Overlay Providers</p>
                </div>
                <div class="rounded-lg border border-border p-3 text-center">
                  <p class="text-2xl font-bold text-text">{{ preview.enrollment_tokens_count }}</p>
                  <p class="text-xs text-text-tertiary">Tokens</p>
                </div>
              </div>

              <div v-if="preview.target_port" class="text-sm text-text-secondary">
                Target port: <span class="font-mono font-medium text-text">{{ preview.target_port }}</span>
              </div>

              <!-- Conflicts -->
              <div v-for="conflict in preview.conflicts" :key="conflict.message"
                class="flex items-start gap-2 rounded-lg bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 p-3">
                <XCircleIcon class="w-4 h-4 text-error-500 mt-0.5 flex-shrink-0" />
                <p class="text-sm text-error-700 dark:text-error-300">{{ conflict.message }}</p>
              </div>

              <!-- Warnings -->
              <div v-for="warning in preview.warnings" :key="warning"
                class="flex items-start gap-2 rounded-lg bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800 p-3">
                <ExclamationTriangleIcon class="w-4 h-4 text-warning-500 mt-0.5 flex-shrink-0" />
                <p class="text-sm text-warning-700 dark:text-warning-300">{{ warning }}</p>
              </div>
            </div>

            <!-- Step 4: Progress -->
            <div v-if="step === 5 && job" class="space-y-4">
              <!-- Progress bar -->
              <div>
                <div class="flex justify-between text-sm mb-1">
                  <span class="font-medium" :class="statusColor">{{ job.status }}</span>
                  <span class="text-text-tertiary">{{ progressPercent }}%</span>
                </div>
                <div class="w-full bg-surface-hover dark:bg-surface-hover rounded-full h-2.5">
                  <div class="h-2.5 rounded-full transition-all duration-500"
                    :class="job.status === 'failed' ? 'bg-error-500' : job.status === 'completed' ? 'bg-success-500' : 'bg-primary-600'"
                    :style="{ width: progressPercent + '%' }" />
                </div>
              </div>

              <p class="text-sm text-text-secondary">{{ job.progress_detail }}</p>

              <!-- Success -->
              <div v-if="job.status === 'completed'" class="flex items-center gap-2 text-success-600">
                <CheckCircleIcon class="w-5 h-5" />
                <span class="text-sm font-medium">Migration completed successfully</span>
              </div>

              <!-- Error -->
              <div v-if="job.status === 'failed'" class="space-y-2">
                <div class="flex items-center gap-2 text-error-600">
                  <XCircleIcon class="w-5 h-5" />
                  <span class="text-sm font-medium">Migration failed</span>
                </div>
                <p class="text-sm text-error-600 dark:text-error-400">{{ job.error_message }}</p>
                <button @click="handleRollback" :disabled="isLoading"
                  class="px-4 py-2 text-sm font-medium text-white bg-warning-600 hover:bg-warning-700 rounded-lg">
                  Rollback Changes
                </button>
              </div>

              <!-- Rolled back -->
              <div v-if="job.status === 'rolled_back'" class="flex items-center gap-2 text-warning-600">
                <ExclamationTriangleIcon class="w-5 h-5" />
                <span class="text-sm font-medium">Migration rolled back</span>
              </div>
            </div>
          </div>

          <!-- Footer -->
          <div class="flex justify-between px-6 py-4 border-t border-border">
            <button v-if="step > 1 && step < 4" @click="step--"
              class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text rounded-lg border border-border hover:bg-surface-hover">
              Back
            </button>
            <div v-else />

            <div class="flex gap-2">
              <button @click="close"
                class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text rounded-lg border border-border hover:bg-surface-hover">
                {{ step === 5 ? 'Close' : 'Cancel' }}
              </button>

              <button v-if="step === 1" @click="step = 2" :disabled="!selectedAgent"
                class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg disabled:opacity-50">
                Next
              </button>

              <button v-if="step === 2" @click="step = 3"
                class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg">
                Next
              </button>

              <button v-if="step === 3" @click="loadPreview" :disabled="isLoading"
                class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg disabled:opacity-50">
                {{ isLoading ? 'Loading...' : 'Preview' }}
              </button>

              <button v-if="step === 4" @click="startMigration" :disabled="isLoading"
                class="px-4 py-2 text-sm font-medium text-white rounded-lg disabled:opacity-50"
                :class="mode === 'move' ? 'bg-warning-600 hover:bg-warning-700' : 'bg-primary-600 hover:bg-primary-700'">
                {{ isLoading ? 'Starting...' : (mode === 'move' ? 'Move Interface' : 'Clone Interface') }}
              </button>
            </div>
          </div>
        </DialogPanel>
      </div>
    </Dialog>
  </TransitionRoot>
</template>
