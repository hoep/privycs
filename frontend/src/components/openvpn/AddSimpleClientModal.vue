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
        <div class="fixed inset-0 bg-black/50 backdrop-blur-sm" />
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
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all">
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-full bg-[#EA7E20]/10 flex items-center justify-center">
                      <svg class="h-6 w-6" viewBox="0 0 24 24" fill="#EA7E20">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-medium text-text">
                        Add OpenVPN Client
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">Create a new OpenVPN client connection</p>
                    </div>
                  </div>
                  <button @click="handleClose" class="text-text-secondary hover:text-text">
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <form @submit.prevent="submitCreate" class="p-6 space-y-4">
                <!-- Row 1: Client Name + Device Type -->
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Client Name <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.client_name"
                        type="text"
                        required
                        placeholder="John's Laptop"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Friendly name for this client</p>
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-text">Device Type</label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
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
                                  active ? 'bg-primary-600 text-white' : 'text-text',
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

                <!-- Row 2: Template Selection -->
                <div v-if="availableTemplates.length > 0">
                  <label class="block text-sm font-medium text-text">
                    Select Template <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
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
                              :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic']"
                            >
                              No template (manual configuration)
                            </button>
                          </MenuItem>
                          <MenuItem v-for="template in availableTemplates" :key="template.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="applyTemplate(template)"
                              :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              <span class="block truncate">{{ template.template_name }}</span>
                              <span class="block truncate text-xs" :class="active ? 'text-info-200' : 'text-text-secondary'">
                                {{ template.tunnel_type === 'full' ? 'Full tunnel' : 'Split tunnel' }}
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                </div>

                <!-- Row 3: Interface Selection -->
                <div>
                  <label class="block text-sm font-medium text-text">
                    Interface <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                        <span class="block truncate">
                          {{ selectedInterface ? selectedInterface.interface_name : 'Select an interface' }}
                        </span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="iface in interfaces" :key="iface.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="formData.interface_id = iface.id"
                              :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              <span class="block truncate">{{ iface.interface_name }}</span>
                              <span class="block truncate text-xs" :class="active ? 'text-info-200' : 'text-text-secondary'">
                                {{ iface.interface_role || 'server' }} - {{ iface.server_network || 'No network' }}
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
                  <label class="block text-sm font-medium text-text">Tunnel Type</label>
                  <div class="mt-2 flex gap-4">
                    <label class="flex items-center">
                      <input
                        v-model="formData.tunnel_type"
                        type="radio"
                        value="full"
                        class="h-4 w-4 border-border text-primary-600 focus:ring-primary-600"
                      />
                      <span class="ml-2 text-sm text-text">Full Tunnel</span>
                    </label>
                    <label class="flex items-center">
                      <input
                        v-model="formData.tunnel_type"
                        type="radio"
                        value="split"
                        class="h-4 w-4 border-border text-primary-600 focus:ring-primary-600"
                      />
                      <span class="ml-2 text-sm text-text">Split Tunnel</span>
                    </label>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">
                    {{ formData.tunnel_type === 'full' ? 'All traffic routed through VPN' : 'Only specific networks routed through VPN' }}
                  </p>
                </div>

                <!-- Access Duration -->
                <div>
                  <label class="block text-sm font-medium text-text">
                    Access Duration <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <select v-model="formData.expires_in_hours"
                    class="mt-1 block w-full rounded-md bg-background py-2 pl-3 pr-10 text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                    <option :value="0">Permanent (no expiry)</option>
                    <option :value="1">1 hour</option>
                    <option :value="4">4 hours</option>
                    <option :value="8">8 hours</option>
                    <option :value="24">24 hours</option>
                    <option :value="168">7 days</option>
                    <option :value="720">30 days</option>
                  </select>
                  <p class="mt-1 text-xs text-text-tertiary">Client will be automatically disconnected after this duration</p>
                </div>

                <!-- Actions -->
                <div class="flex justify-end gap-3 pt-4 border-t border-border">
                  <button
                    type="button"
                    @click="handleClose"
                    class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text border border-border rounded-lg hover:bg-surface-secondary transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="creating || !formData.client_name || !formData.interface_id"
                    class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors flex items-center gap-2"
                  >
                    <span v-if="creating" class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                    {{ creating ? 'Creating...' : 'Create Client' }}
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
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import { useToast } from '@/composables/useToast'
import { getOpenVPNInterfaces, createOpenVPNClient } from '@/services/openvpnApi'
import { listClientTemplates } from '@/services/openvpnClientTemplatesApi'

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
const interfaces = ref([])
const templates = ref([])
const selectedTemplate = ref(null)

const formData = ref({
  client_name: '',
  client_type: 'standard',
  interface_id: null,
  tunnel_type: 'full',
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

const availableTemplates = computed(() => {
  if (!formData.value.interface_id) return templates.value
  return templates.value.filter(t => t.interface_id === formData.value.interface_id)
})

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
    expires_in_hours: 0,
  }
  selectedTemplate.value = null
  creating.value = false
}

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
    loadData()
  }
})

onMounted(() => {
  if (props.open) {
    loadData()
  }
})
</script>
