<template>
  <TransitionRoot as="template" :show="open" @after-leave="$emit('close')">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 ax-backdrop transition-opacity" />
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
            <DialogPanel class="set-scope ax-panel relative transform text-left transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <div class="ax-head">
                <div class="ax-icon">
                  <svg class="ax-proto-ipsec" viewBox="0 0 80 50" aria-hidden="true">
                    <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                  </svg>
                </div>
                <div class="ax-headtext">
                  <span class="kick">IPSec Overlay</span>
                  <DialogTitle as="h3" class="ttl ax-title">
                    Add IPSec Overlay Exit
                  </DialogTitle>
                </div>
                <button
                  @click="$emit('close')"
                  type="button"
                  class="ax-close"
                >
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- Loading -->
              <div v-if="loading" class="ax-state">
                <div class="inline-flex items-center gap-2">
                  <svg class="ax-spin" viewBox="0 0 24 24" fill="none">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                  </svg>
                  Loading interfaces...
                </div>
              </div>

              <!-- No providers -->
              <div v-else-if="providers.length === 0" class="ax-state">
                No IPSec overlay providers configured. Create a provider first.
              </div>

              <form v-else @submit.prevent="handleSubmit" class="ax-body">
                <!-- Interface Selection Dropdown -->
                <div v-if="overlayInterfaces.length > 0">
                  <label class="fl">
                    Provider Interface <span class="ax-req">*</span>
                  </label>
                  <AppListbox
                    :model-value="selectedInterfaceId"
                    :options="sortedOverlayInterfaces.map(i => ({ value: i.id, label: `${i.interface_name} (${i.agent_id})` }))"
                    placeholder="Select Interface"
                    @update:model-value="onSelectInterface"
                  />
                </div>

                <!-- Provider info (fallback when no overlay_providers interfaces exist) -->
                <div v-else-if="providers.length > 1">
                  <label class="fl">
                    Provider <span class="ax-req">*</span>
                  </label>
                  <AppListbox
                    v-model="selectedProviderId"
                    :options="sortedProviders.map(p => ({ value: p.id, label: `${p.name || p.provider_name} (${p.agent_id})` }))"
                    placeholder="Select Provider"
                  />
                </div>
                <div v-else class="ax-providerline">
                  <span class="txt">Provider:</span>
                  <span class="ttl">{{ providers[0].name || providers[0].provider_name }}</span>
                  <span class="fh ax-providerline-id">({{ providers[0].agent_id }})</span>
                </div>

                <!-- Exit Name -->
                <div>
                  <label class="fl">
                    Exit Name <span class="ax-req">*</span>
                  </label>
                  <input
                    v-model="form.exit_name"
                    type="text"
                    required
                    class="inp"
                    placeholder="e.g., US-NYC-Exit-01"
                  />
                </div>

                <!-- Server Hostname & Port -->
                <div class="sgrid2">
                  <div>
                    <label class="fl">
                      Server Hostname <span class="ax-req">*</span>
                    </label>
                    <input
                      v-model="form.server_hostname"
                      type="text"
                      required
                      class="inp"
                      placeholder="vpn.example.com"
                    />
                  </div>
                  <div>
                    <label class="fl">
                      Server Port
                    </label>
                    <NumberInput
                      v-model="form.server_port"
                      :min="1"
                      :max="65535"
                      placeholder="500"
                    />
                  </div>
                </div>

                <!-- Country & City -->
                <div class="sgrid2">
                  <div>
                    <label class="fl">
                      Country Code
                    </label>
                    <input
                      v-model="form.country_code"
                      type="text"
                      maxlength="2"
                      class="inp ax-upper"
                      placeholder="US"
                    />
                  </div>
                  <div>
                    <label class="fl">
                      City
                    </label>
                    <input
                      v-model="form.city"
                      type="text"
                      class="inp"
                      placeholder="New York"
                    />
                  </div>
                </div>

                <!-- Weight -->
                <div>
                  <label class="fl">
                    Weight
                  </label>
                  <NumberInput
                    v-model="form.weight"
                    :min="0"
                    :max="1000"
                  />
                  <p class="fh">Higher weight = more traffic (0-1000)</p>
                </div>

                <!-- Actions -->
                <div class="ax-btnbar">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="submitting || !form.exit_name || !form.server_hostname"
                    class="btn btn-primary btn-sm"
                  >
                    <span v-if="submitting">Creating...</span>
                    <span v-else>Create Exit</span>
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { getIPSecOverlayProviders, createIPSecOverlayExit, getIPSecInterfaces } from '@/services/ipsecApi'

const props = defineProps({
  open: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'created'])

const loading = ref(true)
const submitting = ref(false)
const providers = ref([])
const overlayInterfaces = ref([])
const selectedProviderId = ref(null)
const selectedInterfaceId = ref(null)

const selectedInterface = computed(() => {
  if (!selectedInterfaceId.value) return null
  return overlayInterfaces.value.find(i => i.id === selectedInterfaceId.value) || null
})

// Alphabetically-sorted copies of the entity dropdown collections (A->Z,
// case-insensitive), sorted by the same expression shown as the label.
const sortedOverlayInterfaces = computed(() =>
  [...(overlayInterfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)
const sortedProviders = computed(() =>
  [...(providers.value ?? [])].sort((a, b) =>
    String(a.name || a.provider_name).localeCompare(String(b.name || b.provider_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedProviderName = computed(() => {
  if (!selectedProviderId.value) return ''
  const p = providers.value.find(p => p.id === selectedProviderId.value)
  return p ? `${p.name || p.provider_name} (${p.agent_id})` : ''
})

function selectInterface(iface) {
  selectedInterfaceId.value = iface.id
  // Auto-select the provider that belongs to this interface's agent
  const matchingProvider = providers.value.find(p => p.agent_id === iface.agent_id)
  if (matchingProvider) {
    selectedProviderId.value = matchingProvider.id
  }
}

function onSelectInterface(id) {
  const iface = overlayInterfaces.value.find(i => i.id === id)
  if (iface) selectInterface(iface)
}

const form = ref({
  exit_name: '',
  server_hostname: '',
  server_port: 500,
  country_code: '',
  city: '',
  weight: 100
})

async function loadData() {
  loading.value = true
  try {
    const [providerData, ifaceData] = await Promise.all([
      getIPSecOverlayProviders(),
      getIPSecInterfaces()
    ])
    providers.value = providerData.providers || providerData || []
    const allIfaces = Array.isArray(ifaceData) ? ifaceData : (ifaceData.interfaces || [])
    overlayInterfaces.value = allIfaces.filter(i => i.interface_role === 'overlay_providers')

    // Auto-select first interface and its matching provider
    if (overlayInterfaces.value.length > 0) {
      selectInterface(overlayInterfaces.value[0])
    } else if (providers.value.length > 0) {
      selectedProviderId.value = providers.value[0].id
    }
  } catch (error) {
    console.error('Failed to load IPSec data:', error)
    providers.value = []
    overlayInterfaces.value = []
  } finally {
    loading.value = false
  }
}

async function handleSubmit() {
  if (!selectedProviderId.value) return
  submitting.value = true

  try {
    const provider = providers.value.find(p => p.id === selectedProviderId.value)
    await createIPSecOverlayExit({
      agent_id: provider?.agent_id,
      provider_id: selectedProviderId.value,
      name: form.value.exit_name,
      exit_name: form.value.exit_name,
      server_hostname: form.value.server_hostname,
      server_port: form.value.server_port || 500,
      country_code: form.value.country_code || undefined,
      city: form.value.city || undefined,
      weight: form.value.weight || 100
    })

    emit('created')
    emit('close')
  } catch (error) {
    console.error('Failed to create IPSec exit:', error)
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.ax-backdrop {
  background: rgba(0, 0, 0, .55);
}

.ax-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
  box-shadow: 0 18px 50px -12px rgba(0, 0, 0, 0.45);
}

.ax-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.ax-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: rgb(var(--color-proto-ipsec) / 0.10);
  border: 1px solid rgb(var(--color-proto-ipsec) / 0.30);
}

.ax-proto-ipsec {
  width: 22px;
  height: 22px;
  fill: rgb(var(--color-proto-ipsec) / 1);
}

.ax-headtext {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.ax-title {
  color: var(--fg);
}

.ax-close {
  margin-left: auto;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: .16s;
}

.ax-close:hover {
  color: var(--fg);
}

.ax-state {
  margin-top: 22px;
  padding: 24px 0;
  text-align: center;
  font-size: 13px;
  color: var(--fg-2);
}

.ax-spin {
  width: 20px;
  height: 20px;
  animation: ax-spin 1s linear infinite;
}

@keyframes ax-spin {
  to { transform: rotate(360deg); }
}

.ax-body {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.ax-req {
  color: var(--danger-fg);
}

.ax-upper {
  text-transform: uppercase;
}

.ax-providerline {
  display: flex;
  align-items: center;
  gap: 6px;
}

.ax-providerline-id {
  margin-top: 0;
}

.ax-btnbar {
  margin-top: 4px;
  padding-top: 18px;
  border-top: 1px solid var(--line);
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
