<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog as="div" class="relative z-50" @close="close">
      <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>
      <div class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
            <DialogPanel class="dlg dlg--md">

              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <ArrowsRightLeftIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> CLONE / MOVE PEER <span class="br">]</span></span>
                  <DialogTitle as="h2">
                    {{ peerIds.length === 1 ? 'Clone / Move Peer' : `Clone / Move ${peerIds.length} Peers` }}
                  </DialogTitle>
                  <p class="sub">
                    Transfer {{ protocolLabel }} {{ peerIds.length === 1 ? 'peer' : 'peers' }} to another interface
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="close">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <div class="dlg-body">

                <!-- Step 1: Configuration -->
                <div v-if="step === 'config'" class="space-y-5">

                  <!-- Mode Selection (RadioGroup) -->
                  <div>
                    <label class="flabel">Operation</label>
                    <RadioGroup v-model="mode">
                      <div class="grid grid-cols-2 gap-3">
                        <RadioGroupOption v-slot="{ checked }" value="clone">
                          <div :class="['ocard', checked ? 'sel' : '']">
                            <span class="radio"></span>
                            <h4 class="flex items-center gap-1.5">
                              <DocumentDuplicateIcon class="h-4 w-4" />
                              Clone
                            </h4>
                            <p>Copy to target, keep source</p>
                          </div>
                        </RadioGroupOption>
                        <RadioGroupOption v-slot="{ checked }" value="move">
                          <div :class="['ocard', checked ? 'sel' : '']">
                            <span class="radio"></span>
                            <h4 class="flex items-center gap-1.5">
                              <ArrowRightIcon class="h-4 w-4" />
                              Move
                            </h4>
                            <p>Transfer to target, remove source</p>
                          </div>
                        </RadioGroupOption>
                      </div>
                    </RadioGroup>
                  </div>

                  <!-- Target Interface Selection (Menu-based to avoid overflow clipping in modals) -->
                  <div>
                    <label class="flabel">Target Interface</label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span v-if="selectedTarget" class="truncate">
                          {{ selectedTarget.interface_name }}
                          <span style="opacity:.55">— {{ selectedTarget.agent_id }}</span>
                        </span>
                        <span v-else class="truncate" style="color:var(--fg-4)">Select target interface...</span>
                        <ChevronUpDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="seldrop">
                          <MenuItem v-for="iface in sortedAvailableInterfaces" :key="iface.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="targetInterfaceId = iface.id"
                              class="selopt"
                              :class="[active ? 'selopt-active' : '', targetInterfaceId === iface.id ? 'selopt-sel' : '']"
                              style="flex-direction: column; align-items: stretch; gap: 3px;"
                            >
                              <span class="flex items-center justify-between gap-2">
                                <span class="truncate">
                                  {{ iface.interface_name }}
                                  <span v-if="iface.interface_role" style="opacity:.55">· {{ iface.interface_role }}</span>
                                </span>
                                <CheckIcon v-if="targetInterfaceId === iface.id" class="selopt-check" />
                              </span>
                              <span class="flex items-center gap-2" style="font-size:11px;opacity:.55">
                                <span>{{ iface.agent_id }}</span>
                                <span v-if="iface.address">{{ iface.address?.split(',')[0] }}</span>
                              </span>
                            </button>
                          </MenuItem>
                          <div v-if="availableInterfaces.length === 0" class="fhint" style="padding:10px;text-align:center">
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
                    <AppSwitch v-model="allowReassign" size="md" />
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
                <div v-else-if="step === 'preview'">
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
                <div v-else-if="step === 'result'">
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

              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot">
                <button type="button" class="btn btn-ghost" @click="close">
                  <XMarkIcon class="h-4 w-4" />
                  {{ step === 'result' ? 'Close' : 'Cancel' }}
                </button>
                <div class="foot-btns">
                  <button
                    v-if="step === 'preview'"
                    type="button"
                    class="btn btn-ghost"
                    @click="step = 'config'"
                  >
                    <ChevronLeftIcon class="h-4 w-4" />
                    Back
                  </button>
                  <button
                    v-if="step === 'config'"
                    type="button"
                    class="btn btn-primary"
                    :class="!targetInterfaceId ? 'btn-disabled' : ''"
                    :disabled="!targetInterfaceId"
                    @click="loadPreview"
                  >
                    Preview
                    <ChevronRightIcon class="h-4 w-4" />
                  </button>
                  <button
                    v-if="step === 'preview' && !previewLoading && previewOkCount > 0"
                    type="button"
                    class="btn btn-primary"
                    :class="mode === 'move' ? 'btn-warn' : ''"
                    @click="execute"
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
import { tr } from '@/i18n'
import { ref, computed, watch } from 'vue'
import {
  Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot,
  RadioGroup, RadioGroupOption,
  Menu, MenuButton, MenuItems, MenuItem,
  SwitchGroup, SwitchLabel
} from '@headlessui/vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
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
  const labels = { wireguard: tr('WireGuard'), openvpn: tr('OpenVPN'), ipsec: tr('IPSec') }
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
    previewData.value = { peers: [{ peer_id: 0, peer_name: tr('Error'), source_ip: '', target_ip: '', status: 'error', error: e.message || String(e) }] }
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
      results: [{ source_peer_id: 0, peer_name: tr('Error'), source_ip: '', target_ip: '', status: 'error', error: e.message || String(e) }],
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

<style scoped>
/* Move is a destructive-ish operation (removes the source peer) — keep a
   warning accent on its execute button instead of the kit's default teal
   primary, mirroring the semantics of the old bg-warning-600 button. */
.dlg .btn-warn {
  background: var(--warn-fg);
  color: #2b1400;
  box-shadow: 0 10px 24px -10px rgba(245, 158, 11, .5);
}
.dlg .btn-warn:hover {
  filter: brightness(1.08);
  transform: translateY(-1px);
}
</style>
