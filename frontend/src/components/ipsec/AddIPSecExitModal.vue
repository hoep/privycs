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
            <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 border border-border">
              <div>
                <div class="flex items-center justify-between mb-4">
                  <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-full bg-proto-ipsec/10 flex items-center justify-center">
                      <svg class="h-6 w-6 fill-proto-ipsec" viewBox="0 0 80 50" >
                        <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                      </svg>
                    </div>
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      Add IPSec Overlay Exit
                    </DialogTitle>
                  </div>
                  <button
                    @click="$emit('close')"
                    class="text-text-tertiary hover:text-text-secondary"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <!-- Loading -->
                <div v-if="loading" class="py-8 text-center">
                  <div class="inline-flex items-center gap-2 text-text-secondary">
                    <svg class="animate-spin h-5 w-5" viewBox="0 0 24 24" fill="none">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                    </svg>
                    Loading interfaces...
                  </div>
                </div>

                <!-- No providers -->
                <div v-else-if="providers.length === 0" class="py-8 text-center text-text-secondary">
                  No IPSec overlay providers configured. Create a provider first.
                </div>

                <form v-else @submit.prevent="handleSubmit" class="space-y-4">
                  <!-- Interface Selection Dropdown -->
                  <div v-if="overlayInterfaces.length > 0">
                    <label class="block text-sm font-medium text-text">
                      Provider Interface <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedInterface ? `${selectedInterface.interface_name} (${selectedInterface.agent_id})` : 'Select Interface' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="iface in sortedOverlayInterfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectInterface(iface)"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  selectedInterfaceId === iface.id ? 'font-semibold' : '',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span class="block truncate">{{ iface.interface_name }}</span>
                                <span class="block truncate text-xs" :class="active ? 'text-primary-200' : 'text-text-tertiary'">
                                  {{ iface.agent_id }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Provider info (fallback when no overlay_providers interfaces exist) -->
                  <div v-else-if="providers.length > 1">
                    <label class="block text-sm font-medium text-text">
                      Provider <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedProviderName || 'Select Provider' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="p in sortedProviders" :key="p.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectedProviderId = p.id"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  selectedProviderId === p.id ? 'font-semibold' : '',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span class="block truncate">{{ p.name || p.provider_name }}</span>
                                <span class="block truncate text-xs" :class="active ? 'text-primary-200' : 'text-text-tertiary'">
                                  {{ p.agent_id }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>
                  <div v-else class="mb-0">
                    <div class="text-sm text-text-secondary">
                      Provider: <span class="font-medium text-text">{{ providers[0].name || providers[0].provider_name }}</span>
                      <span class="text-text-tertiary ml-1">({{ providers[0].agent_id }})</span>
                    </div>
                  </div>

                  <!-- Exit Name -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Exit Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="form.exit_name"
                      type="text"
                      required
                      class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                      placeholder="e.g., US-NYC-Exit-01"
                    />
                  </div>

                  <!-- Server Hostname & Port -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Server Hostname <span class="text-error-500">*</span>
                      </label>
                      <input
                        v-model="form.server_hostname"
                        type="text"
                        required
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                        placeholder="vpn.example.com"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Server Port
                      </label>
                      <NumberInput
                        v-model="form.server_port"
                        :min="1"
                        :max="65535"
                        placeholder="500"
                        class="mt-1"
                      />
                    </div>
                  </div>

                  <!-- Country & City -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Country Code
                      </label>
                      <input
                        v-model="form.country_code"
                        type="text"
                        maxlength="2"
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm uppercase"
                        placeholder="US"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        City
                      </label>
                      <input
                        v-model="form.city"
                        type="text"
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                        placeholder="New York"
                      />
                    </div>
                  </div>

                  <!-- Weight -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Weight
                    </label>
                    <NumberInput
                      v-model="form.weight"
                      :min="0"
                      :max="1000"
                      class="mt-1"
                    />
                    <p class="mt-1 text-xs text-text-tertiary">Higher weight = more traffic (0-1000)</p>
                  </div>

                  <!-- Actions -->
                  <div class="flex justify-end gap-3 pt-4 border-t border-border">
                    <button
                      type="button"
                      @click="$emit('close')"
                      class="rounded-md px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="submitting || !form.exit_name || !form.server_hostname"
                      class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50"
                    >
                      <span v-if="submitting">Creating...</span>
                      <span v-else>Create Exit</span>
                    </button>
                  </div>
                </form>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { XMarkIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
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
