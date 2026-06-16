<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog as="div" class="relative z-50" @close="close">
      <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm transition-opacity" />
      </TransitionChild>
      <div class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
            <DialogPanel class="relative transform overflow-visible rounded-xl bg-surface shadow-2xl ring-1 ring-border transition-all w-full max-w-2xl">

              <!-- Header -->
              <div class="flex items-center gap-3 border-b border-border px-6 py-4">
                <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary-50 dark:bg-primary-900/30">
                  <ArrowsRightLeftIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                </div>
                <div>
                  <DialogTitle class="text-lg font-semibold text-text">
                    {{ peerIds.length === 1 ? 'Clone / Move Peer' : `Clone / Move ${peerIds.length} Peers` }}
                  </DialogTitle>
                  <p class="text-sm text-text-secondary">
                    Transfer {{ protocolLabel }} {{ peerIds.length === 1 ? 'peer' : 'peers' }} to another interface
                  </p>
                </div>
              </div>

              <!-- Step 1: Configuration -->
              <div v-if="step === 'config'" class="px-6 py-5 space-y-5 overflow-visible">

                <!-- Mode Selection (RadioGroup) -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">Operation</label>
                  <RadioGroup v-model="mode">
                    <div class="grid grid-cols-2 gap-3">
                      <RadioGroupOption v-slot="{ checked }" value="clone">
                        <div :class="[
                          'flex items-center gap-3 rounded-lg border-2 p-3 cursor-pointer transition-all',
                          checked ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border hover:border-text-tertiary'
                        ]">
                          <DocumentDuplicateIcon class="h-5 w-5 text-primary-600 dark:text-primary-400 shrink-0" />
                          <div>
                            <div class="text-sm font-medium text-text">Clone</div>
                            <div class="text-xs text-text-secondary">Copy to target, keep source</div>
                          </div>
                          <span v-if="checked" class="ml-auto">
                            <CheckIcon class="h-4 w-4 text-primary-600" />
                          </span>
                        </div>
                      </RadioGroupOption>
                      <RadioGroupOption v-slot="{ checked }" value="move">
                        <div :class="[
                          'flex items-center gap-3 rounded-lg border-2 p-3 cursor-pointer transition-all',
                          checked ? 'border-warning-500 bg-warning-50 dark:bg-warning-900/20' : 'border-border hover:border-text-tertiary'
                        ]">
                          <ArrowRightIcon class="h-5 w-5 text-warning-600 dark:text-warning-400 shrink-0" />
                          <div>
                            <div class="text-sm font-medium text-text">Move</div>
                            <div class="text-xs text-text-secondary">Transfer to target, remove source</div>
                          </div>
                          <span v-if="checked" class="ml-auto">
                            <CheckIcon class="h-4 w-4 text-warning-600" />
                          </span>
                        </div>
                      </RadioGroupOption>
                    </div>
                  </RadioGroup>
                </div>

                <!-- Target Interface Selection (Listbox) -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">Target Interface</label>
                  <!-- Custom Interface Dropdown (Menu-based to avoid overflow clipping in modals) -->
                  <Menu as="div" class="relative">
                    <MenuButton class="relative w-full cursor-pointer rounded-lg border border-border bg-background py-3 pl-4 pr-10 text-left text-sm text-text shadow-sm hover:bg-surface-hover transition-colors">
                      <span v-if="selectedTarget" class="flex items-center gap-2">
                        <span class="w-2 h-2 rounded-full bg-success-500 flex-shrink-0" />
                        <span class="truncate font-medium">{{ selectedTarget.interface_name }}</span>
                        <span class="text-text-tertiary text-xs">{{ selectedTarget.agent_id }}</span>
                      </span>
                      <span v-else class="text-text-tertiary">Select target interface...</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                        <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                      </span>
                    </MenuButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                      <MenuItems class="absolute z-[100] mt-1 max-h-64 w-full overflow-auto rounded-lg bg-surface border border-border py-1 shadow-xl focus:outline-none">
                        <MenuItem v-for="iface in sortedAvailableInterfaces" :key="iface.id" v-slot="{ active }">
                          <button
                            @click="targetInterfaceId = iface.id"
                            class="w-full text-left relative select-none py-2.5 pl-10 pr-4 transition-colors"
                            :class="active ? 'bg-[rgba(0,205,171,0.12)] text-text' : 'text-text'"
                          >
                            <div class="flex items-center gap-2">
                              <span class="w-2 h-2 rounded-full bg-success-500 flex-shrink-0" />
                              <span class="truncate text-sm" :class="targetInterfaceId === iface.id ? 'font-semibold' : 'font-normal'">
                                {{ iface.interface_name }}
                              </span>
                              <span v-if="iface.interface_role" class="rounded-full bg-surface-tertiary px-1.5 py-0.5 text-[10px] font-medium text-text-tertiary">
                                {{ iface.interface_role }}
                              </span>
                            </div>
                            <div class="flex items-center gap-2 ml-4 mt-0.5">
                              <span class="text-xs text-text-tertiary">{{ iface.agent_id }}</span>
                              <span v-if="iface.address" class="text-xs text-text-tertiary font-mono">{{ iface.address?.split(',')[0] }}</span>
                            </div>
                            <span v-if="targetInterfaceId === iface.id" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
                              <CheckIcon class="h-4 w-4" />
                            </span>
                          </button>
                        </MenuItem>
                        <div v-if="availableInterfaces.length === 0" class="py-4 text-center text-sm text-text-tertiary">
                          No other {{ protocolLabel }} interfaces available
                        </div>
                      </MenuItems>
                    </transition>
                  </Menu>
                </div>

                <!-- Allow Reassign Toggle (WireGuard only, HeadlessUI Switch) -->
                <SwitchGroup v-if="protocol === 'wireguard'" as="div" class="flex items-center justify-between">
                  <SwitchLabel as="div" class="cursor-pointer">
                    <div class="text-sm font-medium text-text">Auto-reassign on IP conflict</div>
                    <div class="text-xs text-text-secondary">Assign next free IP if mapped IP is already in use</div>
                  </SwitchLabel>
                  <Switch
                    v-model="allowReassign"
                    :class="[
                      allowReassign ? 'bg-primary-600' : 'bg-border-secondary dark:bg-border',
                      'relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800'
                    ]"
                  >
                    <span :class="[allowReassign ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                  </Switch>
                </SwitchGroup>

                <!-- Selected Peers Summary -->
                <div class="rounded-lg border border-border bg-surface-secondary/50 p-4">
                  <div class="flex items-center gap-2 mb-3">
                    <UsersIcon class="h-4 w-4 text-text-tertiary" />
                    <span class="text-xs font-medium text-text-secondary uppercase tracking-wider">
                      Selected {{ peerIds.length === 1 ? 'Peer' : `${peerIds.length} Peers` }}
                    </span>
                  </div>
                  <div class="space-y-1.5 max-h-36 overflow-y-auto">
                    <div v-for="peer in selectedPeers" :key="peer.id" class="flex items-center justify-between rounded-md bg-background/50 px-3 py-1.5">
                      <span class="text-sm text-text truncate">{{ peer.peer_name || peer.public_key?.substring(0, 12) + '...' }}</span>
                      <span class="text-xs text-text-tertiary font-mono ml-2 shrink-0">{{ Array.isArray(peer.allowed_ips) ? peer.allowed_ips[0] : peer.allowed_ips?.split(',')[0] || '-' }}</span>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Step 2: Preview -->
              <div v-else-if="step === 'preview'" class="px-6 py-5">
                <div v-if="previewLoading" class="flex flex-col items-center justify-center py-10">
                  <ArrowPathIcon class="h-8 w-8 animate-spin text-primary-500" />
                  <span class="mt-3 text-sm text-text-secondary">Calculating preview...</span>
                </div>
                <div v-else-if="previewData" class="space-y-4">
                  <div class="flex items-center gap-2 text-sm text-text-secondary">
                    <ServerIcon class="h-4 w-4" />
                    <span>Target:</span>
                    <span class="font-medium text-text">{{ previewData.target_interface }}</span>
                    <span class="text-text-tertiary">on</span>
                    <span class="font-medium text-text">{{ previewData.target_agent }}</span>
                  </div>
                  <div class="overflow-hidden rounded-lg border border-border">
                    <table class="min-w-full divide-y divide-border">
                      <thead class="bg-surface-secondary">
                        <tr>
                          <th class="px-4 py-2.5 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Peer</th>
                          <th class="px-4 py-2.5 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Source IP</th>
                          <th class="px-4 py-2.5 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Target IP</th>
                          <th class="px-4 py-2.5 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-border bg-background">
                        <tr v-for="item in previewData.peers" :key="item.peer_id" class="hover:bg-surface-secondary/50 transition-colors">
                          <td class="px-4 py-2.5 text-sm text-text">{{ item.peer_name }}</td>
                          <td class="px-4 py-2.5 text-xs font-mono text-text-secondary">{{ formatIP(item.source_ip) }}</td>
                          <td class="px-4 py-2.5 text-xs font-mono text-text-secondary">{{ formatIP(item.target_ip) }}</td>
                          <td class="px-4 py-2.5 text-right">
                            <span v-if="item.status === 'ok'" class="inline-flex items-center gap-1 rounded-full bg-success-50 px-2.5 py-0.5 text-xs font-medium text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30">
                              <CheckCircleIcon class="h-3 w-3" /> OK
                            </span>
                            <span v-else-if="item.status === 'reassigned'" class="inline-flex items-center gap-1 rounded-full bg-info-50 px-2.5 py-0.5 text-xs font-medium text-info-700 ring-1 ring-inset ring-info-600/20 dark:bg-info-400/10 dark:text-info-400 dark:ring-info-400/30" :title="item.error">
                              <ArrowPathIcon class="h-3 w-3" /> Reassigned
                            </span>
                            <span v-else-if="item.status === 'ip_conflict'" class="inline-flex items-center gap-1 rounded-full bg-warning-50 px-2.5 py-0.5 text-xs font-medium text-warning-700 ring-1 ring-inset ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30" :title="item.error">
                              <ExclamationTriangleIcon class="h-3 w-3" /> Conflict
                            </span>
                            <span v-else class="inline-flex items-center gap-1 rounded-full bg-error-50 px-2.5 py-0.5 text-xs font-medium text-error-700 ring-1 ring-inset ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30" :title="item.error">
                              <XCircleIcon class="h-3 w-3" /> Error
                            </span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                  <!-- Error detail -->
                  <div v-for="item in previewData.peers.filter(p => p.error)" :key="'err-' + item.peer_id" class="rounded-lg bg-warning-50 dark:bg-warning-900/20 px-4 py-2.5 text-xs text-warning-700 dark:text-warning-400">
                    <span class="font-medium">{{ item.peer_name }}:</span> {{ item.error }}
                  </div>
                </div>
              </div>

              <!-- Step 3: Result -->
              <div v-else-if="step === 'result'" class="px-6 py-5">
                <div v-if="executing" class="flex flex-col items-center justify-center py-10">
                  <ArrowPathIcon class="h-8 w-8 animate-spin text-primary-500" />
                  <span class="mt-3 text-sm text-text-secondary">Deploying peers to agent...</span>
                  <span class="mt-1 text-xs text-text-tertiary">This may take a moment per peer</span>
                </div>
                <div v-else-if="resultData" class="space-y-4">
                  <!-- Summary Banner -->
                  <div :class="[
                    'flex items-center gap-3 rounded-lg p-4',
                    resultData.summary.failed === 0
                      ? 'bg-success-50 dark:bg-success-900/20'
                      : resultData.summary.success > 0
                        ? 'bg-warning-50 dark:bg-warning-900/20'
                        : 'bg-error-50 dark:bg-error-900/20'
                  ]">
                    <CheckCircleIcon v-if="resultData.summary.failed === 0" class="h-6 w-6 text-success-600 dark:text-success-400" />
                    <ExclamationTriangleIcon v-else class="h-6 w-6 text-warning-600 dark:text-warning-400" />
                    <div>
                      <div class="text-sm font-semibold text-text">
                        {{ resultData.summary.success }}/{{ resultData.summary.total }} {{ mode === 'clone' ? 'cloned' : 'moved' }} successfully
                      </div>
                      <div v-if="resultData.summary.failed > 0" class="text-xs text-text-secondary mt-0.5">
                        {{ resultData.summary.failed }} peer{{ resultData.summary.failed !== 1 ? 's' : '' }} failed
                      </div>
                    </div>
                  </div>
                  <!-- Results Table -->
                  <div class="overflow-hidden rounded-lg border border-border">
                    <table class="min-w-full divide-y divide-border">
                      <thead class="bg-surface-secondary">
                        <tr>
                          <th class="px-4 py-2.5 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Peer</th>
                          <th class="px-4 py-2.5 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Target IP</th>
                          <th class="px-4 py-2.5 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-border bg-background">
                        <tr v-for="item in resultData.results" :key="item.source_peer_id" class="hover:bg-surface-secondary/50 transition-colors">
                          <td class="px-4 py-2.5 text-sm text-text">{{ item.peer_name }}</td>
                          <td class="px-4 py-2.5 text-xs font-mono text-text-secondary">{{ formatIP(item.target_ip) }}</td>
                          <td class="px-4 py-2.5 text-right">
                            <span v-if="item.status === 'ok'" class="inline-flex items-center gap-1 rounded-full bg-success-50 px-2.5 py-0.5 text-xs font-medium text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30">
                              <CheckCircleIcon class="h-3 w-3" /> Done
                            </span>
                            <span v-else class="inline-flex items-center gap-1 rounded-full bg-error-50 px-2.5 py-0.5 text-xs font-medium text-error-700 ring-1 ring-inset ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30" :title="item.error">
                              <XCircleIcon class="h-3 w-3" /> Failed
                            </span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="flex items-center justify-between border-t border-border px-6 py-4">
                <button
                  @click="close"
                  class="inline-flex items-center gap-1.5 rounded-lg border border-border px-4 py-2 text-sm font-medium text-text-secondary hover:bg-surface-tertiary transition-colors"
                >
                  <XMarkIcon class="h-4 w-4" />
                  {{ step === 'result' ? 'Close' : 'Cancel' }}
                </button>
                <div class="flex gap-2">
                  <button
                    v-if="step === 'preview'"
                    @click="step = 'config'"
                    class="inline-flex items-center gap-1.5 rounded-lg border border-border px-4 py-2 text-sm font-medium text-text-secondary hover:bg-surface-tertiary transition-colors"
                  >
                    <ChevronLeftIcon class="h-4 w-4" />
                    Back
                  </button>
                  <button
                    v-if="step === 'config'"
                    @click="loadPreview"
                    :disabled="!targetInterfaceId"
                    :class="[
                      'inline-flex items-center gap-1.5 rounded-lg px-4 py-2 text-sm font-medium transition-colors',
                      targetInterfaceId
                        ? 'bg-primary-600 text-white hover:bg-primary-700 shadow-sm'
                        : 'bg-surface-hover dark:bg-surface-hover text-text-tertiary dark:text-text-tertiary cursor-not-allowed'
                    ]"
                  >
                    Preview
                    <ChevronRightIcon class="h-4 w-4" />
                  </button>
                  <button
                    v-if="step === 'preview' && !previewLoading && previewOkCount > 0"
                    @click="execute"
                    :class="[
                      'inline-flex items-center gap-1.5 rounded-lg px-4 py-2 text-sm font-medium text-white shadow-sm transition-colors',
                      mode === 'move' ? 'bg-warning-600 hover:bg-warning-700' : 'bg-primary-600 hover:bg-primary-700'
                    ]"
                  >
                    <DocumentDuplicateIcon v-if="mode === 'clone'" class="h-4 w-4" />
                    <ArrowRightIcon v-else class="h-4 w-4" />
                    {{ mode === 'clone' ? 'Clone' : 'Move' }} {{ previewOkCount }} {{ previewOkCount === 1 ? 'Peer' : 'Peers' }}
                  </button>
                </div>
              </div>

            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import {
  Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot,
  RadioGroup, RadioGroupOption,
  Menu, MenuButton, MenuItems, MenuItem,
  Switch, SwitchGroup, SwitchLabel
} from '@headlessui/vue'
import {
  ArrowsRightLeftIcon,
  ArrowRightIcon,
  ArrowPathIcon,
  DocumentDuplicateIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  XMarkIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronUpDownIcon,
  UsersIcon,
  ServerIcon
} from '@heroicons/vue/24/outline'
import { CheckIcon } from '@heroicons/vue/20/solid'
import { getInterfaces } from '@/services/interfacesApi.js'
import { previewPeerCloneMove, executePeerCloneMove } from '@/services/peerCloneMoveApi'

const props = defineProps({
  isOpen: { type: Boolean, default: false },
  peerIds: { type: Array, default: () => [] },
  selectedPeers: { type: Array, default: () => [] },
  sourceInterfaceId: { type: Number, default: 0 },
  protocol: { type: String, default: 'wireguard' }
})

const emit = defineEmits(['close', 'completed'])

const step = ref('config')
const mode = ref('clone')
const targetInterfaceId = ref(0)
const allowReassign = ref(false)
const availableInterfaces = ref([])
const previewData = ref(null)
const previewLoading = ref(false)
const resultData = ref(null)
const executing = ref(false)

const protocolLabel = computed(() => {
  const labels = { wireguard: 'WireGuard', openvpn: 'OpenVPN', ipsec: 'IPSec' }
  return labels[props.protocol] || props.protocol
})

// Alphabetically sorted target-interface dropdown (A->Z, case-insensitive).
const sortedAvailableInterfaces = computed(() =>
  [...(availableInterfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name || '').localeCompare(String(b.interface_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedTarget = computed(() => availableInterfaces.value.find(i => i.id === targetInterfaceId.value))

const previewOkCount = computed(() => {
  if (!previewData.value?.peers) return 0
  return previewData.value.peers.filter(p => p.status === 'ok' || p.status === 'reassigned').length
})

const formatIP = (ip) => {
  if (!ip) return '-'
  return ip.split(',')[0]
}

watch(() => props.isOpen, async (open) => {
  if (open) {
    step.value = 'config'
    mode.value = 'clone'
    targetInterfaceId.value = 0
    allowReassign.value = false
    previewData.value = null
    resultData.value = null
    await loadInterfaces()
  }
})

async function loadInterfaces() {
  try {
    const data = await getInterfaces({ vpn_type: props.protocol })
    const list = data.interfaces || data || []
    // Normalize address field (API returns array, we need string for display)
    availableInterfaces.value = list
      .filter(i => i.id !== props.sourceInterfaceId)
      .map(i => ({
        ...i,
        address: Array.isArray(i.address) ? i.address.join(', ') : (i.address || '')
      }))
  } catch (e) {
    console.error('Failed to load interfaces:', e)
  }
}

async function loadPreview() {
  previewLoading.value = true
  step.value = 'preview'
  try {
    previewData.value = await previewPeerCloneMove({
      peer_ids: props.peerIds,
      target_interface_id: targetInterfaceId.value,
      mode: mode.value,
      protocol: props.protocol,
      allow_reassign: allowReassign.value
    })
  } catch (e) {
    previewData.value = { peers: [{ peer_id: 0, peer_name: 'Error', source_ip: '', target_ip: '', status: 'error', error: e.message || String(e) }] }
  } finally {
    previewLoading.value = false
  }
}

async function execute() {
  executing.value = true
  step.value = 'result'
  try {
    resultData.value = await executePeerCloneMove({
      peer_ids: props.peerIds,
      target_interface_id: targetInterfaceId.value,
      mode: mode.value,
      protocol: props.protocol,
      allow_reassign: allowReassign.value
    })
  } catch (e) {
    resultData.value = {
      results: [{ source_peer_id: 0, peer_name: 'Error', source_ip: '', target_ip: '', status: 'error', error: e.message || String(e) }],
      summary: { total: props.peerIds.length, success: 0, failed: props.peerIds.length }
    }
  } finally {
    executing.value = false
  }
}

function close() {
  if (step.value === 'result' && resultData.value?.summary?.success > 0) {
    emit('completed')
  }
  emit('close')
}
</script>
