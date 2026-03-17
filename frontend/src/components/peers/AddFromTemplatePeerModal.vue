<template>
  <TransitionRoot as="template" :show="open">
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
                    <div class="w-10 h-10 rounded-full bg-[#88171A]/10 flex items-center justify-center">
                      <svg class="h-6 w-6" viewBox="0 0 24 24" fill="#88171A">
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956z"/>
                      </svg>
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-medium text-text">
                        Add WireGuard Peer from Template
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">Select a template to create a new peer</p>
                    </div>
                  </div>
                  <button @click="$emit('close')" class="text-text-secondary hover:text-text">
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Step 1: Template Selection -->
              <div v-if="!selectedTemplate" class="p-6">
                <div v-if="loading" class="flex items-center justify-center py-12">
                  <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-t-transparent"></div>
                </div>

                <div v-else-if="templates.length === 0" class="text-center py-12">
                  <DocumentDuplicateIcon class="mx-auto h-12 w-12 text-text-tertiary" />
                  <h3 class="mt-2 text-sm font-medium text-text">No templates available</h3>
                  <p class="mt-1 text-sm text-text-secondary">Create a template first to use this feature.</p>
                  <button
                    @click="$emit('close')"
                    class="mt-4 px-4 py-2 text-sm font-medium text-primary-600 hover:text-primary-700"
                  >
                    Close
                  </button>
                </div>

                <div v-else class="space-y-3">
                  <p class="text-sm text-text-secondary mb-4">Choose a template to create a new peer:</p>

                  <button
                    v-for="template in templates"
                    :key="template.id"
                    @click="selectTemplate(template)"
                    class="w-full p-4 rounded-lg border-2 border-border hover:border-primary-500 hover:bg-primary-500/5 transition-all text-left group"
                  >
                    <div class="flex items-start justify-between">
                      <div class="flex-1">
                        <div class="flex items-center gap-2">
                          <span class="font-medium text-text group-hover:text-primary-600">{{ template.template_name }}</span>
                          <span class="px-2 py-0.5 text-xs rounded-full" :class="template.tunnel_type === 'full' ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-400' : 'bg-info-100 text-info-700 dark:bg-info-900/30 dark:text-info-400'">
                            {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                          </span>
                        </div>
                        <p v-if="template.description" class="mt-1 text-sm text-text-secondary">{{ template.description }}</p>
                        <div class="mt-2 flex items-center gap-4 text-xs text-text-tertiary">
                          <span v-if="template.interface_name">Interface: {{ template.interface_name }}</span>
                          <span v-if="template.peer_type">Type: {{ template.peer_type }}</span>
                        </div>
                      </div>
                      <ChevronRightIcon class="h-5 w-5 text-text-tertiary group-hover:text-primary-500" />
                    </div>
                  </button>
                </div>
              </div>

              <!-- Step 2: Peer Creation Form -->
              <form v-else @submit.prevent="createPeer" class="p-6 space-y-4">
                <div class="flex items-center gap-2 mb-4 p-3 rounded-lg bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800">
                  <DocumentDuplicateIcon class="h-5 w-5 text-primary-600" />
                  <span class="text-sm text-primary-700 dark:text-primary-300">
                    Using template: <strong>{{ selectedTemplate.template_name }}</strong>
                  </span>
                  <button type="button" @click="selectedTemplate = null" class="ml-auto text-xs text-primary-600 hover:text-primary-700">
                    Change
                  </button>
                </div>

                <!-- Peer Name -->
                <div>
                  <label class="block text-sm font-medium text-text">
                    Peer Name <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <div class="mt-1">
                    <input
                      v-model="formData.peer_name"
                      type="text"
                      class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      placeholder="John's Laptop"
                    />
                  </div>
                </div>

                <!-- Interface (from template or select) -->
                <div>
                  <label class="block text-sm font-medium text-text">
                    Interface <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                        <span class="block truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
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
                              {{ iface.interface_name }}
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                </div>

                <!-- Summary of template settings -->
                <div class="rounded-lg bg-surface-secondary p-4 space-y-2">
                  <h4 class="text-sm font-medium text-text">Template Configuration</h4>
                  <div class="grid grid-cols-2 gap-2 text-sm">
                    <div class="text-text-secondary">Tunnel Type:</div>
                    <div class="text-text">{{ selectedTemplate.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}</div>

                    <div v-if="selectedTemplate.peer_type" class="text-text-secondary">Peer Type:</div>
                    <div v-if="selectedTemplate.peer_type" class="text-text">{{ selectedTemplate.peer_type }}</div>

                    <div v-if="selectedTemplate.allowed_ips?.length" class="text-text-secondary">Allowed IPs:</div>
                    <div v-if="selectedTemplate.allowed_ips?.length" class="text-text font-mono text-xs">{{ selectedTemplate.allowed_ips.join(', ') }}</div>
                  </div>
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
                  <p class="mt-1 text-xs text-text-tertiary">Peer will be automatically disconnected after this duration</p>
                </div>

                <!-- Actions -->
                <div class="flex justify-end gap-3 pt-4 border-t border-border">
                  <button
                    type="button"
                    @click="selectedTemplate = null"
                    class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text border border-border rounded-lg hover:bg-surface-secondary transition-colors"
                  >
                    Back
                  </button>
                  <button
                    type="submit"
                    :disabled="creating || !formData.interface_id"
                    class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors flex items-center gap-2"
                  >
                    <span v-if="creating" class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                    {{ creating ? 'Creating...' : 'Create Peer' }}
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
import { XMarkIcon, ChevronDownIcon, ChevronRightIcon, DocumentDuplicateIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import { listPeerTemplates } from '@/services/peerTemplatesApi'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  interfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'created'])

const { showToast } = useToast()

// State
const loading = ref(false)
const creating = ref(false)
const templates = ref([])
const selectedTemplate = ref(null)

const formData = ref({
  peer_name: '',
  interface_id: null,
  expires_in_hours: 0,
})

const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = props.interfaces.find(i => i.id === formData.value.interface_id)
  return iface?.interface_name || ''
})

const loadTemplates = async () => {
  loading.value = true
  try {
    const response = await listPeerTemplates()
    // API returns { data: [...] }
    templates.value = response?.data || []
    console.log('Loaded WG templates:', templates.value.length, templates.value)
  } catch (error) {
    console.error('Failed to load templates:', error)
    templates.value = []
  } finally {
    loading.value = false
  }
}

const selectTemplate = (template) => {
  selectedTemplate.value = template
  // Pre-fill interface if template has one
  if (template.interface_id) {
    formData.value.interface_id = template.interface_id
  }
}

const createPeer = async () => {
  if (!formData.value.interface_id || !selectedTemplate.value) return

  creating.value = true
  try {
    // Generate keys
    const keyResponse = await apiRequest('/api/v1/wireguard/generate-keypair', { method: 'POST' })
    if (!keyResponse.public_key) {
      throw new Error('Failed to generate keys')
    }

    const peerData = {
      peer_name: formData.value.peer_name || null,
      peer_type: selectedTemplate.value.peer_type || 'other',
      public_key: keyResponse.public_key,
      private_key_encrypted: keyResponse.private_key,
      tunnel_type: selectedTemplate.value.tunnel_type || 'full',
      allowed_ips: selectedTemplate.value.allowed_ips || [],
      server_networks: selectedTemplate.value.server_networks?.join(', ') || null,
      peer_networks: selectedTemplate.value.peer_networks?.join(', ') || null,
      persistent_keepalive: selectedTemplate.value.persistent_keepalive || 25,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : null,
    }

    const response = await apiRequest(
      `/api/v1/interfaces/${formData.value.interface_id}/peers`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(peerData)
      }
    )

    if (response.ok || response.id) {
      showToast('Peer created successfully from template', 'success')
      emit('created')
    } else {
      throw new Error(response.error || 'Failed to create peer')
    }
  } catch (error) {
    console.error('Failed to create peer:', error)
    showToast(error.message || 'Failed to create peer', 'error')
  } finally {
    creating.value = false
  }
}

const resetForm = () => {
  selectedTemplate.value = null
  formData.value = {
    peer_name: '',
    interface_id: null,
    expires_in_hours: 0,
  }
}

watch(() => props.open, (isOpen) => {
  if (isOpen) {
    resetForm()
    loadTemplates()
  }
})

onMounted(() => {
  if (props.open) {
    resetForm()
    loadTemplates()
  }
})
</script>
