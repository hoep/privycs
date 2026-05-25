<template>
  <TransitionRoot :show="open" as="template">
    <Dialog as="div" class="relative z-50" @close="close">
      <TransitionChild as="template" enter="duration-150 ease-out" enter-from="opacity-0" enter-to="opacity-100" leave="duration-100 ease-in" leave-from="opacity-100" leave-to="opacity-0">
        <div class="fixed inset-0 bg-black/40" />
      </TransitionChild>
      <div class="fixed inset-0 flex items-center justify-center p-4">
        <TransitionChild as="template" enter="duration-150 ease-out" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100" leave="duration-100 ease-in" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95">
          <DialogPanel class="w-full max-w-xl rounded-lg bg-surface border border-border shadow-xl">
            <div class="p-6 space-y-5">
              <div>
                <DialogTitle class="text-base font-semibold text-text">Add Digital Twin</DialogTitle>
                <p class="mt-1 text-sm text-text-secondary">
                  Clone an existing interface (incl. all peers) onto another agent. Addresses
                  are re-homed into the target subnet; the clone becomes a managed read-only
                  mirror of the source.
                </p>
              </div>

              <!-- Source interface -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">Source interface</label>
                <Listbox v-model="sourceId">
                  <div class="relative">
                    <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-text shadow-sm hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500">
                      <span class="block truncate">{{ sourceLabel || 'Select source interface…' }}</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2"><ChevronUpDownIcon class="h-5 w-5 text-text-secondary" /></span>
                    </ListboxButton>
                    <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                      <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                        <ListboxOption v-for="i in sourceOptions" :key="i.key" :value="i.key" v-slot="{ active, selected }">
                          <li :class="[active ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                            <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ i.label }}</span>
                            <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600"><CheckIcon class="h-5 w-5" /></span>
                          </li>
                        </ListboxOption>
                        <li v-if="sourceOptions.length === 0" class="py-2 pl-4 text-text-secondary text-sm">No interfaces available.</li>
                      </ListboxOptions>
                    </transition>
                  </div>
                </Listbox>
              </div>

              <!-- Target agent -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">Target agent</label>
                <Listbox v-model="targetAgentId" :disabled="!sourceId">
                  <div class="relative">
                    <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-text shadow-sm hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 disabled:opacity-50">
                      <span class="block truncate">{{ targetAgentId || (sourceId ? 'Select target agent…' : 'Pick a source first') }}</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2"><ChevronUpDownIcon class="h-5 w-5 text-text-secondary" /></span>
                    </ListboxButton>
                    <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                      <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                        <ListboxOption v-for="a in targetAgentOptions" :key="a" :value="a" v-slot="{ active, selected }">
                          <li :class="[active ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                            <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ a }}</span>
                            <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600"><CheckIcon class="h-5 w-5" /></span>
                          </li>
                        </ListboxOption>
                        <li v-if="targetAgentOptions.length === 0" class="py-2 pl-4 text-text-secondary text-sm">No other agent available.</li>
                      </ListboxOptions>
                    </transition>
                  </div>
                </Listbox>
              </div>

              <!-- New interface name -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">New interface name</label>
                <input v-model="nameOverride" type="text" placeholder="Leave empty to keep the source name"
                  class="w-full rounded-md bg-surface-secondary border border-border py-2.5 px-3 text-text shadow-sm focus:outline-none focus:ring-2 focus:ring-primary-500" />
                <p class="mt-1 text-xs text-text-secondary">The cloned interface is created with this name on the target agent.</p>
              </div>

              <!-- Optional subnet overrides -->
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label class="block text-xs font-medium text-text-secondary mb-1">IPv4 subnet override</label>
                  <input v-model="addressOverride" type="text" placeholder="e.g. 10.101.114.0/24"
                    class="w-full rounded-md bg-surface-secondary border border-border px-2 py-1.5 text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500" />
                </div>
                <div>
                  <label class="block text-xs font-medium text-text-secondary mb-1">IPv6 subnet override</label>
                  <input v-model="ipv6Override" type="text" placeholder="e.g. fd55:43:45::/64"
                    class="w-full rounded-md bg-surface-secondary border border-border px-2 py-1.5 text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500" />
                </div>
              </div>

              <!-- Overlay-provider override (only when target has 2+ candidates) -->
              <div v-if="overlayProviderOptions.length > 0">
                <label class="block text-sm font-medium text-text mb-2">
                  Overlay provider on target
                  <span class="text-xs font-normal text-text-secondary">(auto-detected — override only if ambiguous)</span>
                </label>
                <Listbox v-model="overlayProviderId">
                  <div class="relative">
                    <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-text shadow-sm hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500">
                      <span class="block truncate">{{ overlayProviderLabel || 'Auto-detect (recommended)' }}</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2"><ChevronUpDownIcon class="h-5 w-5 text-text-secondary" /></span>
                    </ListboxButton>
                    <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                      <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                        <ListboxOption :value="0" v-slot="{ active, selected }">
                          <li :class="[active ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                            <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">Auto-detect (recommended)</span>
                            <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600"><CheckIcon class="h-5 w-5" /></span>
                          </li>
                        </ListboxOption>
                        <ListboxOption v-for="p in overlayProviderOptions" :key="p.id" :value="p.id" v-slot="{ active, selected }">
                          <li :class="[active ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                            <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ p.label }}</span>
                            <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600"><CheckIcon class="h-5 w-5" /></span>
                          </li>
                        </ListboxOption>
                      </ListboxOptions>
                    </transition>
                  </div>
                </Listbox>
              </div>

              <div class="flex items-center gap-2">
                <Switch v-model="autosync" :class="[autosync ? 'bg-primary-600' : 'bg-surface-tertiary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2']">
                  <span :class="[autosync ? 'translate-x-6' : 'translate-x-1', 'inline-block h-4 w-4 transform rounded-full bg-white transition']" />
                </Switch>
                <span class="text-sm text-text">Autosync (keep the clone continuously matching the source)</span>
              </div>

              <p v-if="errorMessage" class="text-sm text-error-600 dark:text-error-400">{{ errorMessage }}</p>

              <div class="flex justify-end gap-3 pt-1">
                <button type="button" :disabled="busy" @click="close"
                  class="px-4 py-2 rounded-md text-sm font-medium bg-surface-tertiary text-text hover:bg-surface-secondary disabled:opacity-50 transition-colors">
                  Cancel
                </button>
                <button type="button" :disabled="busy || !canSubmit" @click="submit" :class="[
                  busy || !canSubmit ? 'bg-surface-tertiary text-text-secondary cursor-not-allowed' : 'bg-primary-600 hover:bg-primary-700 text-white',
                  'inline-flex items-center px-4 py-2 rounded-md text-sm font-medium transition-colors']">
                  <ArrowPathIcon v-if="busy" class="h-4 w-4 mr-2 animate-spin" />
                  {{ busy ? 'Starting clone…' : 'Create twin' }}
                </button>
              </div>
            </div>
          </DialogPanel>
        </TransitionChild>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import {
  Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild,
  Listbox, ListboxButton, ListboxOptions, ListboxOption, Switch,
} from '@headlessui/vue'
import { CheckIcon, ChevronUpDownIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'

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
  return agentIds.value.filter(a => !src || a !== src.agent)
})

const canSubmit = computed(() => !!selectedSource.value && !!targetAgentId.value)

const overlayProviderOptions = computed(() => {
  return (overlayProvidersOnTarget.value || []).map(i => ({
    id: i.id,
    label: `${i.interface_name || i.name || ('iface ' + i.id)} (${i.protocol || 'wireguard'})`,
  }))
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
      errorMessage.value = resp?.message || resp?.data?.message || 'Twin clone failed to start'
      return
    }
    toast.success('Digital twin clone started — track progress in Migration Jobs')
    emit('created')
    emit('close')
  } catch (err) {
    errorMessage.value = `Request failed: ${err.message || err}`
  } finally {
    busy.value = false
  }
}
</script>
