<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog as="div" class="relative z-50" @close="close">
      <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
        <div class="fixed inset-0 bg-black/40 backdrop-blur-sm transition-opacity" />
      </TransitionChild>
      <div class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
            <DialogPanel class="relative transform rounded-xl bg-surface-primary shadow-2xl ring-1 ring-border transition-all w-full max-w-2xl">

              <!-- Header -->
              <div class="flex items-center gap-3 border-b border-border px-6 py-4">
                <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary-50 dark:bg-primary-900/30">
                  <ArrowsRightLeftIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                </div>
                <div>
                  <DialogTitle class="text-lg font-semibold text-text-primary">
                    {{ peerIds.length === 1 ? 'Clone / Move Peer' : `Clone / Move ${peerIds.length} Peers` }}
                  </DialogTitle>
                  <p class="text-sm text-text-secondary">Transfer peers to another WireGuard interface</p>
                </div>
              </div>

              <!-- Step 1: Configuration -->
              <div v-if="step === 'config'" class="px-6 py-5 space-y-5">
                <!-- Mode Selection -->
                <div>
                  <label class="block text-sm font-medium text-text-primary mb-2">Operation</label>
                  <div class="grid grid-cols-2 gap-3">
                    <button
                      @click="mode = 'clone'"
                      :class="[
                        'flex items-center gap-3 rounded-lg border-2 p-3 text-left transition-all',
                        mode === 'clone' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border hover:border-text-secondary'
                      ]"
                    >
                      <DocumentDuplicateIcon class="h-5 w-5 text-primary-600 dark:text-primary-400 shrink-0" />
                      <div>
                        <div class="text-sm font-medium text-text-primary">Clone</div>
                        <div class="text-xs text-text-secondary">Copy to target, keep source</div>
                      </div>
                    </button>
                    <button
                      @click="mode = 'move'"
                      :class="[
                        'flex items-center gap-3 rounded-lg border-2 p-3 text-left transition-all',
                        mode === 'move' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border hover:border-text-secondary'
                      ]"
                    >
                      <ArrowRightIcon class="h-5 w-5 text-warning-600 dark:text-warning-400 shrink-0" />
                      <div>
                        <div class="text-sm font-medium text-text-primary">Move</div>
                        <div class="text-xs text-text-secondary">Transfer to target, remove source</div>
                      </div>
                    </button>
                  </div>
                </div>

                <!-- Target Interface Selection -->
                <div>
                  <label class="block text-sm font-medium text-text-primary mb-2">Target Interface</label>
                  <select
                    v-model="targetInterfaceId"
                    class="block w-full rounded-lg border border-border bg-surface-primary px-3 py-2 text-sm text-text-primary shadow-sm focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                  >
                    <option :value="0" disabled>Select target interface...</option>
                    <option
                      v-for="iface in availableInterfaces"
                      :key="iface.id"
                      :value="iface.id"
                    >
                      {{ iface.interface_name }} ({{ iface.agent_id }}) — {{ iface.address }}
                    </option>
                  </select>
                  <p v-if="targetInterfaceId && selectedTarget" class="mt-1 text-xs text-text-secondary">
                    Agent: {{ selectedTarget.agent_id }} | Subnet: {{ selectedTarget.address }}
                  </p>
                </div>

                <!-- Allow Reassign Toggle (WireGuard only - IP remapping) -->
                <div v-if="protocol === 'wireguard'" class="flex items-center justify-between">
                  <div>
                    <label class="text-sm font-medium text-text-primary">Auto-reassign on IP conflict</label>
                    <p class="text-xs text-text-secondary">Assign next free IP if mapped IP is already in use</p>
                  </div>
                  <button
                    @click="allowReassign = !allowReassign"
                    :class="[
                      'relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2',
                      allowReassign ? 'bg-primary-600' : 'bg-gray-300 dark:bg-gray-600'
                    ]"
                  >
                    <span :class="[allowReassign ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                  </button>
                </div>

                <!-- Selected Peers Summary -->
                <div class="rounded-lg bg-surface-secondary p-3">
                  <div class="text-xs font-medium text-text-secondary uppercase tracking-wider mb-2">Selected Peers ({{ peerIds.length }})</div>
                  <div class="space-y-1 max-h-32 overflow-y-auto">
                    <div v-for="peer in selectedPeers" :key="peer.id" class="flex items-center justify-between text-sm">
                      <span class="text-text-primary">{{ peer.peer_name || peer.public_key?.substring(0, 12) + '...' }}</span>
                      <span class="text-text-secondary text-xs font-mono">{{ peer.allowed_ips?.split(',')[0] }}</span>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Step 2: Preview -->
              <div v-else-if="step === 'preview'" class="px-6 py-5">
                <div v-if="previewLoading" class="flex items-center justify-center py-8">
                  <ArrowPathIcon class="h-6 w-6 animate-spin text-primary-600" />
                  <span class="ml-2 text-sm text-text-secondary">Loading preview...</span>
                </div>
                <div v-else-if="previewData" class="space-y-4">
                  <div class="text-sm text-text-secondary">
                    Target: <span class="font-medium text-text-primary">{{ previewData.target_interface }}</span>
                    on <span class="font-medium text-text-primary">{{ previewData.target_agent }}</span>
                  </div>
                  <div class="overflow-hidden rounded-lg border border-border">
                    <table class="min-w-full divide-y divide-border">
                      <thead class="bg-surface-secondary">
                        <tr>
                          <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary">Peer</th>
                          <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary">Source IP</th>
                          <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary">Target IP</th>
                          <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary">Status</th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-border">
                        <tr v-for="item in previewData.peers" :key="item.peer_id" class="hover:bg-surface-secondary/50">
                          <td class="px-3 py-2 text-sm text-text-primary">{{ item.peer_name }}</td>
                          <td class="px-3 py-2 text-xs font-mono text-text-secondary">{{ item.source_ip?.split(',')[0] }}</td>
                          <td class="px-3 py-2 text-xs font-mono text-text-secondary">{{ item.target_ip?.split(',')[0] }}</td>
                          <td class="px-3 py-2">
                            <span v-if="item.status === 'ok'" class="inline-flex items-center rounded-full bg-success-50 px-2 py-0.5 text-xs font-medium text-success-700 dark:bg-success-400/10 dark:text-success-400">OK</span>
                            <span v-else-if="item.status === 'reassigned'" class="inline-flex items-center rounded-full bg-warning-50 px-2 py-0.5 text-xs font-medium text-warning-700 dark:bg-warning-400/10 dark:text-warning-400" :title="item.error">Reassigned</span>
                            <span v-else-if="item.status === 'ip_conflict'" class="inline-flex items-center rounded-full bg-warning-50 px-2 py-0.5 text-xs font-medium text-warning-700 dark:bg-warning-400/10 dark:text-warning-400" :title="item.error">IP Conflict</span>
                            <span v-else class="inline-flex items-center rounded-full bg-error-50 px-2 py-0.5 text-xs font-medium text-error-700 dark:bg-error-400/10 dark:text-error-400" :title="item.error">Error</span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                  <div v-if="previewHasErrors" class="rounded-lg bg-warning-50 dark:bg-warning-900/20 p-3 text-sm text-warning-700 dark:text-warning-400">
                    Some peers have conflicts. Review the errors above before proceeding.
                  </div>
                </div>
              </div>

              <!-- Step 3: Result -->
              <div v-else-if="step === 'result'" class="px-6 py-5">
                <div v-if="executing" class="flex items-center justify-center py-8">
                  <ArrowPathIcon class="h-6 w-6 animate-spin text-primary-600" />
                  <span class="ml-2 text-sm text-text-secondary">Deploying peers to agent...</span>
                </div>
                <div v-else-if="resultData" class="space-y-4">
                  <div class="flex items-center gap-2">
                    <CheckCircleIcon v-if="resultData.summary.failed === 0" class="h-6 w-6 text-success-500" />
                    <ExclamationTriangleIcon v-else class="h-6 w-6 text-warning-500" />
                    <span class="text-sm font-medium text-text-primary">
                      {{ resultData.summary.success }}/{{ resultData.summary.total }} peers {{ mode === 'clone' ? 'cloned' : 'moved' }} successfully
                    </span>
                  </div>
                  <div class="overflow-hidden rounded-lg border border-border">
                    <table class="min-w-full divide-y divide-border">
                      <thead class="bg-surface-secondary">
                        <tr>
                          <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary">Peer</th>
                          <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary">Target IP</th>
                          <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary">Status</th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-border">
                        <tr v-for="item in resultData.results" :key="item.source_peer_id" class="hover:bg-surface-secondary/50">
                          <td class="px-3 py-2 text-sm text-text-primary">{{ item.peer_name }}</td>
                          <td class="px-3 py-2 text-xs font-mono text-text-secondary">{{ item.target_ip?.split(',')[0] }}</td>
                          <td class="px-3 py-2">
                            <span v-if="item.status === 'ok'" class="inline-flex items-center rounded-full bg-success-50 px-2 py-0.5 text-xs font-medium text-success-700 dark:bg-success-400/10 dark:text-success-400">OK</span>
                            <span v-else class="inline-flex items-center rounded-full bg-error-50 px-2 py-0.5 text-xs font-medium text-error-700 dark:bg-error-400/10 dark:text-error-400" :title="item.error">Failed</span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="flex items-center justify-between border-t border-border px-6 py-4">
                <button @click="close" class="rounded-lg border border-border px-4 py-2 text-sm font-medium text-text-secondary hover:bg-surface-secondary transition-colors">
                  {{ step === 'result' ? 'Close' : 'Cancel' }}
                </button>
                <div class="flex gap-2">
                  <button
                    v-if="step === 'preview'"
                    @click="step = 'config'"
                    class="rounded-lg border border-border px-4 py-2 text-sm font-medium text-text-secondary hover:bg-surface-secondary transition-colors"
                  >
                    Back
                  </button>
                  <button
                    v-if="step === 'config'"
                    @click="loadPreview"
                    :disabled="!targetInterfaceId"
                    :class="[
                      'rounded-lg px-4 py-2 text-sm font-medium text-white transition-colors',
                      targetInterfaceId ? 'bg-primary-600 hover:bg-primary-700' : 'bg-gray-300 dark:bg-gray-600 cursor-not-allowed'
                    ]"
                  >
                    Preview
                  </button>
                  <button
                    v-if="step === 'preview' && !previewLoading && previewOkCount > 0"
                    @click="execute"
                    :class="[
                      'rounded-lg px-4 py-2 text-sm font-medium text-white transition-colors',
                      mode === 'move' ? 'bg-warning-600 hover:bg-warning-700' : 'bg-primary-600 hover:bg-primary-700'
                    ]"
                  >
                    {{ mode === 'clone' ? 'Clone' : 'Move' }} {{ previewOkCount }} Peer{{ previewOkCount !== 1 ? 's' : '' }}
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
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  ArrowsRightLeftIcon,
  ArrowRightIcon,
  ArrowPathIcon,
  DocumentDuplicateIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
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

const selectedTarget = computed(() => availableInterfaces.value.find(i => i.id === targetInterfaceId.value))

const previewOkCount = computed(() => {
  if (!previewData.value?.peers) return 0
  return previewData.value.peers.filter(p => p.status === 'ok' || p.status === 'reassigned').length
})

const previewHasErrors = computed(() => {
  if (!previewData.value?.peers) return false
  return previewData.value.peers.some(p => p.status === 'error' || p.status === 'ip_conflict')
})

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
    availableInterfaces.value = list.filter(i => i.id !== props.sourceInterfaceId)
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
    resultData.value = { results: [{ source_peer_id: 0, peer_name: 'Error', source_ip: '', target_ip: '', status: 'error', error: e.message || String(e) }], summary: { total: props.peerIds.length, success: 0, failed: props.peerIds.length } }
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
