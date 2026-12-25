<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="close">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="dlg dlg--md">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <Square2StackIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> DIGITAL TWIN <span class="br">]</span></span>
                  <DialogTitle as="h3">Add Digital Twin</DialogTitle>
                  <p class="sub">
                    Clone an existing interface (incl. all peers) onto another agent. Addresses
                    are re-homed into the target subnet; the clone becomes a managed read-only
                    mirror of the source.
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="close">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <!-- Source interface -->
                <div>
                  <label class="flabel">Source interface</label>
                  <Listbox v-model="sourceId">
                    <div class="relative">
                      <ListboxButton class="sel selbtn">
                        <span class="truncate">{{ sourceLabel || 'Select source interface…' }}</span>
                        <ChevronUpDownIcon class="selchev" aria-hidden="true" />
                      </ListboxButton>
                      <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                        <ListboxOptions class="seldrop">
                          <ListboxOption v-for="i in sourceOptions" :key="i.key" :value="i.key" v-slot="{ active, selected }">
                            <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                              <span class="truncate">{{ i.label }}</span>
                              <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                            </li>
                          </ListboxOption>
                          <li v-if="sourceOptions.length === 0" class="fhint" style="padding:9px 11px">No interfaces available.</li>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>

                <!-- Target agent -->
                <div style="margin-top:18px">
                  <label class="flabel">Target agent</label>
                  <Listbox v-model="targetAgentId" :disabled="!sourceId">
                    <div class="relative">
                      <ListboxButton class="sel selbtn" :class="!sourceId ? 'opacity-50' : ''">
                        <span class="truncate">{{ targetAgentId || (sourceId ? 'Select target agent…' : 'Pick a source first') }}</span>
                        <ChevronUpDownIcon class="selchev" aria-hidden="true" />
                      </ListboxButton>
                      <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                        <ListboxOptions class="seldrop">
                          <ListboxOption v-for="a in targetAgentOptions" :key="a" :value="a" v-slot="{ active, selected }">
                            <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                              <span class="truncate">{{ a }}</span>
                              <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                            </li>
                          </ListboxOption>
                          <li v-if="targetAgentOptions.length === 0" class="fhint" style="padding:9px 11px">No other agent available.</li>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>

                <!-- New interface name -->
                <div style="margin-top:18px">
                  <label class="flabel">New interface name</label>
                  <input v-model="nameOverride" type="text" class="inp mono" maxlength="15" placeholder="Leave empty for a unique name based on the source" />
                  <div class="fhint">Interface names are unique across all sites. Without a name the twin gets a numbered variant of the source's name (for example wg0 becomes wg2).</div>
                </div>

                <!-- Optional subnet overrides -->
                <div class="f2" style="margin-top:18px">
                  <div>
                    <label class="flabel">IPv4 subnet override</label>
                    <input v-model="addressOverride" type="text" class="inp mono" placeholder="e.g. 10.101.114.0/24" />
                  </div>
                  <div>
                    <label class="flabel">IPv6 subnet override</label>
                    <input v-model="ipv6Override" type="text" class="inp mono" placeholder="e.g. fd55:43:45::/64" />
                  </div>
                </div>

                <!-- Overlay-provider override (only when target has 2+ candidates) -->
                <div v-if="overlayProviderOptions.length > 0" style="margin-top:18px">
                  <label class="flabel">
                    Overlay provider on target
                    <span class="opt">(auto-detected — override only if ambiguous)</span>
                  </label>
                  <Listbox v-model="overlayProviderId">
                    <div class="relative">
                      <ListboxButton class="sel selbtn">
                        <span class="truncate">{{ overlayProviderLabel || 'Auto-detect (recommended)' }}</span>
                        <ChevronUpDownIcon class="selchev" aria-hidden="true" />
                      </ListboxButton>
                      <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                        <ListboxOptions class="seldrop">
                          <ListboxOption :value="0" v-slot="{ active, selected }">
                            <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                              <span class="truncate">Auto-detect (recommended)</span>
                              <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                            </li>
                          </ListboxOption>
                          <ListboxOption v-for="p in overlayProviderOptions" :key="p.id" :value="p.id" v-slot="{ active, selected }">
                            <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                              <span class="truncate">{{ p.label }}</span>
                              <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>

                <div class="flex items-center gap-3" style="margin-top:18px">
                  <AppSwitch v-model="autosync" />
                  <span class="text-sm text-text">Autosync (keep the clone continuously matching the source)</span>
                </div>

                <p v-if="errorMessage" class="fhint fhint-err" style="margin-top:14px">{{ errorMessage }}</p>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button type="button" :disabled="busy" class="btn btn-ghost" :class="busy ? 'btn-disabled' : ''" @click="close">
                    Cancel
                  </button>
                  <button type="button" :disabled="busy || !canSubmit" class="btn btn-primary" :class="(busy || !canSubmit) ? 'btn-disabled' : ''" @click="submit">
                    <ArrowPathIcon v-if="busy" class="h-4 w-4 animate-spin" />
                    {{ busy ? 'Starting clone…' : 'Create twin' }}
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
  Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild,
  Listbox, ListboxButton, ListboxOptions, ListboxOption,
} from '@headlessui/vue'
import { CheckIcon, ChevronUpDownIcon, ArrowPathIcon, Square2StackIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import AppSwitch from '@/components/ui/AppSwitch.vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  agents: { type: Array, default: () => [] },          // [{id|agent_id, ...}] or [string]
  interfaces: { type: Array, default: () => [] },       // [{id, interface_name|name, agent_id, protocol}]
  protocolFilter: { type: String, default: '' },        // '' = all
})
const emit = defineEmits(['close', 'created'])
const toast = useToast()

const sourceId = ref(null)        // key = `${protocol}:${id}`
const targetAgentId = ref(null)
const nameOverride = ref('')
const addressOverride = ref('')
const ipv6Override = ref('')
const autosync = ref(false)
const busy = ref(false)
const errorMessage = ref('')
// 0 = let the backend auto-resolve via resolveTwinOverlayProvider().
// Non-zero values are sent through as TargetOverlayProviderID and bypass
// the auto-match — required when the target agent runs multiple
// overlay-providers and the heuristic would otherwise refuse to guess.
const overlayProviderId = ref(0)
const overlayProvidersOnTarget = ref([])

// Fresh interface list fetched on modal-open. Replaces the props.interfaces
// fallback once loaded -- callers (parent views) often pass a stale snapshot
// from their own initial mount, which made twin-create operate on phantom
// interfaces that had since been renamed or deleted. The watch on props.open
// below kicks off the refetch each time the modal opens, so the operator
// always sees the live picture without needing to remount the parent view.
const freshInterfaces = ref(null)
const refreshError = ref('')

const fetchFreshInterfaces = async () => {
  try {
    // /api/v1/vpn/interfaces is the protocol-agnostic list — WireGuard,
    // OpenVPN, IPSec are all unioned into a single response with a
    // `protocol` field per row. The legacy /api/v1/interfaces only
    // queries wireguard_interfaces, which is why OpenVPN/IPSec sources
    // never showed up in the twin modal. page_size=100 is the backend
    // cap; total/total_pages comes back in the envelope if a future
    // deployment exceeds that.
    const resp = await apiRequest('/api/v1/vpn/interfaces?page_size=100')
    const list = Array.isArray(resp) ? resp : (resp?.interfaces || resp?.data?.interfaces || resp?.data || [])
    freshInterfaces.value = list
    refreshError.value = ''
  } catch (e) {
    console.warn('AddTwinModal: failed to refresh interfaces, falling back to props', e)
    freshInterfaces.value = null
    refreshError.value = ''
  }
}

const sourceOptions = computed(() => {
  // Prefer fresh fetch over the prop-passed snapshot (which can be stale).
  const source = freshInterfaces.value !== null ? freshInterfaces.value : (props.interfaces || [])
  return source
    .filter(i => !props.protocolFilter || (i.protocol || 'wireguard') === props.protocolFilter)
    .map(i => {
      const proto = i.protocol || 'wireguard'
      return {
        key: `${proto}:${i.id}`,
        id: i.id,
        protocol: proto,
        agent: i.agent_id || i.agent_hostname || '',
        label: `${i.interface_name || i.name || ('iface ' + i.id)} — ${i.agent_id || '?'} (${proto})`,
      }
    })
    .sort((a, b) => String(a.label).localeCompare(String(b.label), undefined, { sensitivity: 'base', numeric: true }))
})
const selectedSource = computed(() => sourceOptions.value.find(o => o.key === sourceId.value) || null)
const sourceLabel = computed(() => selectedSource.value?.label || '')

const agentIds = computed(() => {
  const explicit = (props.agents || []).map(a => (typeof a === 'string' ? a : (a.id || a.agent_id))).filter(Boolean)
  if (explicit.length) return [...new Set(explicit)]
  // Fallback when the host view does not supply an agents list: derive
  // candidate target agents from the interfaces themselves.
  return [...new Set((props.interfaces || []).map(i => i.agent_id || i.agent_hostname).filter(Boolean))]
})
const targetAgentOptions = computed(() => {
  const src = selectedSource.value
  return agentIds.value
    .filter(a => !src || a !== src.agent)
    .slice()
    .sort((a, b) => String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true }))
})

const canSubmit = computed(() => !!selectedSource.value && !!targetAgentId.value)

const overlayProviderOptions = computed(() => {
  return (overlayProvidersOnTarget.value || []).map(i => ({
    id: i.id,
    label: `${i.interface_name || i.name || ('iface ' + i.id)} (${i.protocol || 'wireguard'})`,
  }))
    .sort((a, b) => String(a.label).localeCompare(String(b.label), undefined, { sensitivity: 'base', numeric: true }))
})
const overlayProviderLabel = computed(() => {
  if (!overlayProviderId.value) return ''
  return overlayProviderOptions.value.find(o => o.id === overlayProviderId.value)?.label || ''
})

const fetchOverlayProvidersOnTarget = async (agentId) => {
  if (!agentId) { overlayProvidersOnTarget.value = []; return }
  try {
    const resp = await apiRequest(`/api/v1/vpn/interfaces?agent_id=${encodeURIComponent(agentId)}&role=overlay_providers&page_size=100`)
    const list = Array.isArray(resp) ? resp : (resp?.interfaces || resp?.data?.interfaces || resp?.data || [])
    overlayProvidersOnTarget.value = list
  } catch (e) {
    console.warn('AddTwinModal: failed to fetch overlay-providers on target', e)
    overlayProvidersOnTarget.value = []
  }
}

watch(() => props.open, (o) => {
  if (o) {
    sourceId.value = null; targetAgentId.value = null
    nameOverride.value = ''; addressOverride.value = ''; ipv6Override.value = ''
    autosync.value = false; errorMessage.value = ''; busy.value = false
    overlayProviderId.value = 0; overlayProvidersOnTarget.value = []
    // Always fetch a fresh interface list when the modal opens — see
    // freshInterfaces docstring above. Fire-and-forget; the source list
    // shows up the moment the request completes.
    fetchFreshInterfaces()
  }
})
watch(sourceId, () => { targetAgentId.value = null; overlayProviderId.value = 0; overlayProvidersOnTarget.value = [] })
// Refresh the overlay-provider candidate list whenever the operator
// picks (or changes) the target agent. Only providers from THAT agent
// are valid override candidates — picking one from a different agent
// would leave the clone routing via a non-existent local pool.
watch(targetAgentId, (a) => { overlayProviderId.value = 0; fetchOverlayProvidersOnTarget(a) })

const close = () => { if (!busy.value) emit('close') }

const submit = async () => {
  const src = selectedSource.value
  if (!src || !targetAgentId.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    const resp = await apiRequest('/api/v1/interfaces/twin', {
      method: 'POST',
      data: {
        interface_id: src.id,
        source_agent_id: src.agent,
        target_agent_id: targetAgentId.value,
        protocol: src.protocol,
        name_override: nameOverride.value.trim(),
        address_override: addressOverride.value.trim(),
        ipv6_address_override: ipv6Override.value.trim(),
        autosync: autosync.value,
        // 0 -> backend auto-resolves; non-zero overrides the heuristic.
        target_overlay_provider_id: overlayProviderId.value || 0,
      },
    })
    const ok = resp?.success ?? resp?.data?.success
    if (ok === false) {
      errorMessage.value = resp?.message || resp?.data?.message || tr('Twin clone failed to start')
      return
    }
    toast.success(tr('Digital twin clone started — track progress in Migration Jobs'))
    for (const warning of (resp?.job || resp?.data?.job)?.warnings || []) toast.warning(warning, 15000)
    emit('created')
    emit('close')
  } catch (err) {
    errorMessage.value = tr('Request failed: {0}', [err.message || err])
  } finally {
    busy.value = false
  }
}
</script>
