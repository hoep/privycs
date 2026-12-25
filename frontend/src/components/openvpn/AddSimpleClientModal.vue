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
            <DialogPanel class="dlg dlg--lg">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <UserPlusIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> OPENVPN CLIENT <span class="br">]</span></span>
                  <DialogTitle as="h3">Add OpenVPN Client</DialogTitle>
                  <p class="sub">Create a new OpenVPN client connection</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="submitCreate">
                <div class="dlg-body">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basics</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Configuration</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Options</button>
                  </div>

                  <!-- PAGE 0: Basics -->
                  <div v-show="page === 0" class="pg">
                    <div class="f2">
                      <div>
                        <label class="flabel">Client Name <span class="req">*</span></label>
                        <input
                          v-model="formData.client_name"
                          type="text"
                          required
                          placeholder="John's Laptop"
                          class="inp"
                        />
                        <div class="fhint">Friendly name for this client</div>
                      </div>

                      <div>
                        <label class="flabel">Device Type</label>
                        <Menu as="div" class="relative">
                          <MenuButton class="sel selbtn">
                            <span class="flex items-center gap-2 truncate">
                              <PeerAvatar :peer-type="formData.client_type" size="sm" />
                              <span class="truncate">{{ getClientTypeLabel(formData.client_type) }}</span>
                            </span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </MenuButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <MenuItems class="seldrop">
                              <MenuItem v-for="type in clientTypes" :key="type.value" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.client_type = type.value"
                                  :class="['selopt', active ? 'selopt-active' : '', formData.client_type === type.value ? 'selopt-sel' : '']"
                                >
                                  <span class="flex items-center gap-2 truncate">
                                    <PeerAvatar :peer-type="type.value" size="sm" />
                                    <span class="truncate">{{ type.label }}</span>
                                  </span>
                                </button>
                              </MenuItem>
                            </MenuItems>
                          </transition>
                        </Menu>
                      </div>
                    </div>

                    <div style="margin-top:18px">
                      <label class="flabel">Interface <span class="req">*</span></label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ selectedInterface ? selectedInterface.interface_name : 'Select an interface' }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <MenuItems class="seldrop">
                            <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.interface_id = iface.id"
                                :class="['selopt', active ? 'selopt-active' : '', formData.interface_id === iface.id ? 'selopt-sel' : '']"
                              >
                                <span class="flex flex-col items-start truncate">
                                  <span class="truncate">{{ iface.interface_name }}</span>
                                  <span class="truncate" style="font-size:11px;color:var(--fg-4)">
                                    {{ iface.interface_role || 'server' }} - {{ iface.server_network || 'No network' }}
                                  </span>
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- PAGE 1: Configuration -->
                  <div v-show="page === 1" class="pg">
                    <div v-if="availableTemplates.length > 0">
                      <label class="flabel">Select Template <span class="opt">(Optional)</span></label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'No template (manual)' }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }">
                              <button
                                type="button"
                                @click="clearTemplate"
                                :class="['selopt', active ? 'selopt-active' : '']"
                                style="font-style:italic"
                              >
                                No template (manual configuration)
                              </button>
                            </MenuItem>
                            <MenuItem v-for="template in sortedAvailableTemplates" :key="template.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="applyTemplate(template)"
                                :class="['selopt', active ? 'selopt-active' : '', selectedTemplate?.id === template.id ? 'selopt-sel' : '']"
                              >
                                <span class="flex flex-col items-start truncate">
                                  <span class="truncate">{{ template.template_name }}</span>
                                  <span class="truncate" style="font-size:11px;color:var(--fg-4)">
                                    {{ template.tunnel_type === 'full' ? 'Full tunnel' : 'Split tunnel' }}
                                  </span>
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <div :style="availableTemplates.length > 0 ? 'margin-top:18px' : ''">
                      <div class="flabel">Tunnel Type</div>
                      <AppRadioGroup
                        v-model="formData.tunnel_type"
                        layout="inline"
                        :options="[
                          { value: 'full', label: 'Full Tunnel' },
                          { value: 'split', label: 'Split Tunnel' },
                        ]"
                      />
                      <div class="fhint">
                        {{ formData.tunnel_type === 'full' ? 'All traffic routed through VPN' : 'Only specific networks routed through VPN' }}
                      </div>
                    </div>

                    <div class="dlg-sec">
                      <div class="sec-t">Client IP Address</div>
                      <div class="sec-d">Leave blank to auto-assign the next free address.</div>
                      <div class="f2">
                        <div>
                          <label class="flabel">IP Address (IPv4) <span class="opt">(Optional)</span></label>
                          <input
                            v-model="formData.static_ip"
                            type="text"
                            class="inp mono"
                            :placeholder="suggestedIP || '10.8.0.50'"
                          />
                        </div>

                        <div v-if="selectedInterfaceHasIPv6">
                          <label class="flabel">IP Address (IPv6) <span class="opt">(Optional)</span></label>
                          <input
                            v-model="formData.static_ip_ipv6"
                            type="text"
                            class="inp mono"
                            :placeholder="suggestedIPv6 || 'fd00::2'"
                          />
                        </div>
                      </div>

                      <div v-if="selectedInterfaceNetwork" class="fhint">
                        <span class="teal">Network: {{ selectedInterfaceNetwork }} | Next Free: {{ suggestedIP }}</span>
                      </div>
                    </div>
                  </div>

                  <!-- PAGE 2: Options -->
                  <div v-show="page === 2" class="pg">
                    <label class="flabel">Access Duration <span class="opt">(Optional)</span></label>
                    <AppListbox
                      v-model="formData.expires_in_hours"
                      :options="EXPIRES_OPTIONS"
                      placeholder="Select duration..."
                    />
                    <div class="fhint">Client will be automatically disconnected after this duration</div>
                  </div>
                </div>

                <!-- Footer -->
                <div class="dlg-foot">
                  <span class="foot-hint">step {{ page + 1 }} of 3</span>
                  <div class="foot-btns">
                    <button v-if="page === 0" type="button" class="btn btn-ghost" @click="handleClose">Cancel</button>
                    <button v-else type="button" class="btn btn-ghost" @click="page--">Back</button>
                    <button v-if="page < 2" type="button" class="btn btn-primary" @click="page++">Continue</button>
                    <button
                      v-else
                      type="submit"
                      :disabled="creating || !formData.client_name || !formData.interface_id"
                      :class="['btn', 'btn-primary', (creating || !formData.client_name || !formData.interface_id) ? 'btn-disabled' : '']"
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
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon, UserPlusIcon } from '@heroicons/vue/24/outline'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import { useToast } from '@/composables/useToast'
import { saveNewPeerNetworks } from '@/utils/newPeer.js'
import { getOpenVPNInterfaces, createOpenVPNClient } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api.js'
import { listClientTemplates } from '@/services/openvpnClientTemplatesApi'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'

// v0.9.0.16: shared duration options for expires_in_hours dropdown.
const EXPIRES_OPTIONS = [
  { value: 0, label: tr('Permanent (no expiry)') },
  { value: 1, label: tr('1 hour') },
  { value: 4, label: tr('4 hours') },
  { value: 8, label: tr('8 hours') },
  { value: 24, label: tr('24 hours') },
  { value: 168, label: tr('7 days') },
  { value: 720, label: tr('30 days') },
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
  { value: 'standard', label: tr('Standard Client') },
  { value: 'mobile', label: tr('Mobile Device') },
  { value: 'router', label: tr('Router') },
  { value: 'server', label: tr('Server') },
  { value: 'site-to-site', label: tr('Site-to-Site') }
]

const getClientTypeLabel = (type) => {
  const found = clientTypes.find(t => t.value === type)
  return found ? found.label : tr('Standard Client')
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
  if (template.client_type) formData.value.client_type = template.client_type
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
    showToast(tr('Please fill in all required fields'), 'error')
    return
  }

  creating.value = true
  try {
    // This form shows no networks: they come from the template.
    const template = selectedTemplate.value
    const shield = selectedInterface.value?.interface_role === 'overlay_clients'
    const created = await createOpenVPNClient(formData.value.interface_id, {
      client_name: formData.value.client_name,
      client_type: formData.value.client_type,
      tunnel_type: formData.value.tunnel_type,
      static_ip: formData.value.static_ip || undefined,
      static_ip_ipv6: formData.value.static_ip_ipv6 || undefined,
      push_routes: template?.push_routes?.length ? template.push_routes : undefined,
      iroutes: !shield && template?.iroute?.length ? template.iroute : undefined,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : undefined,
    })
    if (template) {
      await saveNewPeerNetworks(created?.id, shield ? template.bypass_networks : [], template.excluded_networks, 'openvpn')
    }
    showToast(tr('Client "{0}" created successfully', [formData.value.client_name]), 'success')
    emit('created')
    handleClose()
  } catch (error) {
    console.error('Failed to create client:', error)
    showToast(error.message || tr('Failed to create client'), 'error')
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
