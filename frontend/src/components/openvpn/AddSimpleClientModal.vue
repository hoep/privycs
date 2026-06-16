<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-3xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ OPENVPN CLIENT ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Add OpenVPN Client
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">Create a new OpenVPN client connection</p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="handleClose"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <form @submit.prevent="submitCreate">
              <div class="px-6 pt-5">
                <div class="tabs2">
                  <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basics</button>
                  <button type="button" :class="{ active: page === 1 }" @click="page = 1">Configuration</button>
                  <button type="button" :class="{ active: page === 2 }" @click="page = 2">Options</button>
                </div>
              </div>
              <div class="px-6 pb-5 max-h-[75vh] overflow-y-auto">
                <div v-show="page === 0" class="space-y-4">
                <!-- Row 1: Client Name + Device Type -->
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Client Name <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.client_name"
                        type="text"
                        required
                        placeholder="John's Laptop"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Friendly name for this client</p>
                  </div>

                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Device Type</label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                          <span class="flex items-center">
                            <PeerAvatar :peer-type="formData.client_type" size="sm" class="mr-2" />
                            <span>{{ getClientTypeLabel(formData.client_type) }}</span>
                          </span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="type in clientTypes" :key="type.value" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.client_type = type.value"
                                :class="[
                                  active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left flex items-center'
                                ]"
                              >
                                <PeerAvatar :peer-type="type.value" size="sm" class="mr-2" />
                                {{ type.label }}
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>
                </div>

                <!-- Row 3: Interface Selection -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Interface <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                        <span class="block truncate">
                          {{ selectedInterface ? selectedInterface.interface_name : 'Select an interface' }}
                        </span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="formData.interface_id = iface.id"
                              :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              <span class="block truncate">{{ iface.interface_name }}</span>
                              <span class="block truncate text-xs" :class="active ? 'text-[var(--teal)]' : 'text-text-secondary'">
                                {{ iface.interface_role || 'server' }} - {{ iface.server_network || 'No network' }}
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                </div>
                </div>

                <div v-show="page === 1" class="space-y-4">
                <!-- Row 2: Template Selection -->
                <div v-if="availableTemplates.length > 0">
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Select Template <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                        <span class="block truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'No template (manual)' }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-slot="{ active }">
                            <button
                              type="button"
                              @click="clearTemplate"
                              :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic']"
                            >
                              No template (manual configuration)
                            </button>
                          </MenuItem>
                          <MenuItem v-for="template in sortedAvailableTemplates" :key="template.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="applyTemplate(template)"
                              :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              <span class="block truncate">{{ template.template_name }}</span>
                              <span class="block truncate text-xs" :class="active ? 'text-[var(--teal)]' : 'text-text-secondary'">
                                {{ template.tunnel_type === 'full' ? 'Full tunnel' : 'Split tunnel' }}
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                </div>

                <!-- Row 4: Tunnel Type -->
                <div>
                  <AppRadioGroup
                    v-model="formData.tunnel_type"
                    label="Tunnel Type"
                    layout="inline"
                    :options="[
                      { value: 'full', label: 'Full Tunnel' },
                      { value: 'split', label: 'Split Tunnel' },
                    ]"
                  />
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
                    {{ formData.tunnel_type === 'full' ? 'All traffic routed through VPN' : 'Only specific networks routed through VPN' }}
                  </p>
                </div>

                <!-- Client IP Address (next-free auto-suggested from the selected interface) -->
                <div class="space-y-4 rounded-lg bg-surface-secondary p-4">
                  <h4 class="text-sm font-semibold text-text">Client IP Address</h4>
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        IP Address (IPv4) <span class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.static_ip"
                          type="text"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          :placeholder="suggestedIP || '10.8.0.50'"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Leave blank to auto-assign the next free address</p>
                    </div>

                    <div v-if="selectedInterfaceHasIPv6">
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        IP Address (IPv6) <span class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.static_ip_ipv6"
                          type="text"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          :placeholder="suggestedIPv6 || 'fd00::2'"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Client's IPv6 address in the VPN tunnel</p>
                    </div>
                  </div>

                  <div v-if="selectedInterfaceNetwork" class="text-xs text-[var(--teal)] bg-[rgba(0,205,171,0.08)] p-2 rounded">
                    <p><span class="font-medium">Network:</span> {{ selectedInterfaceNetwork }} | <span class="font-medium">Next Free:</span> {{ suggestedIP }}</p>
                  </div>
                </div>
                </div>

                <div v-show="page === 2" class="space-y-4">
                <!-- Access Duration -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Access Duration <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <AppListbox
                    v-model="formData.expires_in_hours"
                    :options="EXPIRES_OPTIONS"
                    placeholder="Select duration..."
                    button-class="mt-1"
                  />
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Client will be automatically disconnected after this duration</p>
                </div>
                </div>

              </div>

                <!-- Actions -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 3</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost btn-sm">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost btn-sm">Back</button>
                    <button v-if="page < 2" type="button" @click="page++" class="btn btn-primary btn-sm">Continue</button>
                    <button
                      v-else
                      type="submit"
                      :disabled="creating || !formData.client_name || !formData.interface_id"
                      :style="(creating || !formData.client_name || !formData.interface_id) ? 'opacity:0.5;cursor:not-allowed' : ''"
                      class="btn btn-primary btn-sm flex items-center gap-2"
                    >
                      <span v-if="creating" class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                      {{ creating ? 'Creating...' : 'Create Client' }}
                    </button>
                  </div>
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
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import { useToast } from '@/composables/useToast'
import { getOpenVPNInterfaces, createOpenVPNClient } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api.js'
import { listClientTemplates } from '@/services/openvpnClientTemplatesApi'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'

// v0.9.0.16: shared duration options for expires_in_hours dropdown.
const EXPIRES_OPTIONS = [
  { value: 0, label: 'Permanent (no expiry)' },
  { value: 1, label: '1 hour' },
  { value: 4, label: '4 hours' },
  { value: 8, label: '8 hours' },
  { value: 24, label: '24 hours' },
  { value: 168, label: '7 days' },
  { value: 720, label: '30 days' },
]

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'created'])

const { showToast } = useToast()

// State
const creating = ref(false)
// Multi-page layout: 0 = Basics, 1 = Options.
const page = ref(0)
const interfaces = ref([])
const templates = ref([])
const selectedTemplate = ref(null)
// Next-free IP suggestions, derived from the selected interface (the key).
const suggestedIP = ref('')
const suggestedIPv6 = ref('')

const formData = ref({
  client_name: '',
  client_type: 'standard',
  interface_id: null,
  tunnel_type: 'full',
  static_ip: '',
  static_ip_ipv6: '',
  expires_in_hours: 0,
})

const clientTypes = [
  { value: 'standard', label: 'Standard Client' },
  { value: 'mobile', label: 'Mobile Device' },
  { value: 'router', label: 'Router' },
  { value: 'server', label: 'Server' },
  { value: 'site-to-site', label: 'Site-to-Site' }
]

const getClientTypeLabel = (type) => {
  const found = clientTypes.find(t => t.value === type)
  return found ? found.label : 'Standard Client'
}

const selectedInterface = computed(() => {
  return interfaces.value.find(i => i.id === formData.value.interface_id)
})

const selectedInterfaceNetwork = computed(() => {
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.server_network || ''
})

const selectedInterfaceHasIPv6 = computed(() => {
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return Boolean(iface?.server_network_ipv6)
})

// Suggest the next free IPv4 (and a matching IPv6) for the selected interface.
// Mirrors AddExtendedClientModal: the interface is the key — used IPs come from
// the interface's existing clients, and the IPv6 is derived from the same last
// octet so v4/v6 line up 1:1 with what the gateway derives server-side.
const suggestNextAvailableIP = async (interfaceId) => {
  try {
    const iface = interfaces.value.find(i => i.id === interfaceId)
    if (!iface?.server_network || typeof iface.server_network !== 'string') return

    const networkMatch = iface.server_network.match(/^(\d+\.\d+\.\d+)\.(\d+)\/(\d+)$/)
    if (!networkMatch) return

    const networkPrefix = networkMatch[1]
    const usedIPs = new Set()
    usedIPs.add(1) // .1 is typically the server

    try {
      const clients = await apiRequest(`/api/v1/openvpn/interfaces/${interfaceId}/clients`)
      if (clients) {
        const clientList = Array.isArray(clients) ? clients : (clients?.clients || [])
        clientList.forEach((client) => {
          const ip = client.assigned_ip || client.virtual_address || client.static_ip || ''
          const m = ip.match(new RegExp(`^${networkPrefix.replace(/\./g, '\\.')}\\.(\\d+)`))
          if (m) usedIPs.add(parseInt(m[1]))
        })
      }
    } catch (e) {
      // Fallback: leave the suggestion at the first free octet below.
    }

    let chosenLastOctet = 0
    for (let i = 2; i <= 254; i++) {
      if (!usedIPs.has(i)) {
        suggestedIP.value = `${networkPrefix}.${i}`
        formData.value.static_ip = suggestedIP.value
        chosenLastOctet = i
        break
      }
    }

    suggestedIPv6.value = ''
    if (chosenLastOctet > 0 && iface.server_network_ipv6) {
      const [v6Addr] = iface.server_network_ipv6.split('/')
      const colonIdx = v6Addr.indexOf('::')
      if (colonIdx >= 0) {
        const v6Prefix = v6Addr.substring(0, colonIdx)
        const candidate = `${v6Prefix}::${chosenLastOctet.toString(16)}`
        suggestedIPv6.value = candidate
        formData.value.static_ip_ipv6 = candidate
      }
    }
  } catch (error) {
    console.error('Failed to suggest IP:', error)
  }
}

const availableTemplates = computed(() => {
  if (!formData.value.interface_id) return templates.value
  return templates.value.filter(t => t.interface_id === formData.value.interface_id)
})

const localeSort = (a, b) =>
  String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true })

const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) => localeSort(a.interface_name, b.interface_name))
)

const sortedAvailableTemplates = computed(() =>
  [...(availableTemplates.value ?? [])].sort((a, b) => localeSort(a.template_name, b.template_name))
)

const applyTemplate = (template) => {
  selectedTemplate.value = template
  formData.value.tunnel_type = template.tunnel_type || 'full'
  if (template.interface_id) {
    formData.value.interface_id = template.interface_id
  }
}

const clearTemplate = () => {
  selectedTemplate.value = null
}

const handleClose = () => {
  resetForm()
  emit('close')
}

const resetForm = () => {
  formData.value = {
    client_name: '',
    client_type: 'standard',
    interface_id: null,
    tunnel_type: 'full',
    static_ip: '',
    static_ip_ipv6: '',
    expires_in_hours: 0,
  }
  selectedTemplate.value = null
  suggestedIP.value = ''
  suggestedIPv6.value = ''
  creating.value = false
}

// On interface select, suggest the next free IPv4/IPv6 (interface is the key).
watch(() => formData.value.interface_id, async (newInterfaceId) => {
  if (newInterfaceId) await suggestNextAvailableIP(newInterfaceId)
})

const loadData = async () => {
  try {
    const [ifacesResponse, templatesResponse] = await Promise.all([
      getOpenVPNInterfaces(),
      listClientTemplates()
    ])
    // API returns { interfaces: [...] } for interfaces - filter for server type
    if (ifacesResponse && ifacesResponse.interfaces) {
      interfaces.value = ifacesResponse.interfaces.filter(i => i.interface_type === 'server')
    } else {
      interfaces.value = []
    }

    // API returns { data: [...] } for templates
    templates.value = templatesResponse?.data || []
  } catch (error) {
    console.error('Failed to load data:', error)
  }
}

const submitCreate = async () => {
  if (!formData.value.client_name || !formData.value.interface_id) {
    showToast('Please fill in all required fields', 'error')
    return
  }

  creating.value = true
  try {
    await createOpenVPNClient(formData.value.interface_id, {
      client_name: formData.value.client_name,
      client_type: formData.value.client_type,
      tunnel_type: formData.value.tunnel_type,
      static_ip: formData.value.static_ip || undefined,
      static_ip_ipv6: formData.value.static_ip_ipv6 || undefined,
      template_id: selectedTemplate.value?.id,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : undefined,
    })
    showToast(`Client "${formData.value.client_name}" created successfully`, 'success')
    emit('created')
    handleClose()
  } catch (error) {
    console.error('Failed to create client:', error)
    showToast(error.message || 'Failed to create client', 'error')
  } finally {
    creating.value = false
  }
}

watch(() => props.open, (newVal) => {
  if (newVal) {
    page.value = 0
    loadData()
  }
})

onMounted(() => {
  if (props.open) {
    page.value = 0
    loadData()
  }
})
</script>

<style scoped>
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 18px; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: #04231d; background: var(--teal); }
</style>
