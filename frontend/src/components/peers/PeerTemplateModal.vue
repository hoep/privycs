<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-50" @close="closeModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl sm:p-6">
              <!-- Header -->
              <div class="sm:flex sm:items-start mb-6">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/20 sm:mx-0 sm:h-10 sm:w-10">
                  <DocumentDuplicateIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                    {{ isEditMode ? 'Edit Peer Template' : 'Create Peer Template' }}
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      {{ isEditMode ? 'Update template configuration for WireGuard peers' : 'Create a reusable configuration template for WireGuard peers' }}
                    </p>
                  </div>
                </div>
              </div>

              <!-- Form -->
              <form @submit.prevent="handleSubmit" class="mt-0">
                <div class="space-y-6">
                  <!-- Template Name & Interface -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Template Name -->
                    <div>
                      <label for="template-name" class="block text-sm font-medium text-gray-900 dark:text-white">
                        Template Name
                        <span class="text-red-500">*</span>
                      </label>
                      <input
                        id="template-name"
                        v-model="formData.template_name"
                        type="text"
                        required
                        maxlength="100"
                        placeholder="e.g., Mobile Device Template"
                        class="mt-1 block w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                      />
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Descriptive name for this template (max 100 characters)
                      </p>
                    </div>

                    <!-- Interface Selection -->
                    <div>
                      <label for="interface" class="block text-sm font-medium text-gray-900 dark:text-white">
                        Interface
                        <span class="text-red-500">*</span>
                      </label>
                      <Listbox v-model="formData.interface_id" :disabled="isEditMode">
                        <div class="relative mt-1">
                          <ListboxButton class="relative w-full cursor-pointer rounded-md bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left shadow-sm border border-gray-300 dark:border-gray-600 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed">
                            <span class="block truncate text-gray-900 dark:text-white">
                              {{ selectedInterfaceName || 'Select an interface' }}
                            </span>
                            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                              <ChevronDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                            </span>
                          </ListboxButton>
                          <transition
                            leave-active-class="transition ease-in duration-100"
                            leave-from-class="opacity-100"
                            leave-to-class="opacity-0"
                          >
                            <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                              <ListboxOption
                                v-for="iface in interfaces"
                                :key="iface.id"
                                v-slot="{ active, selected }"
                                :value="iface.id"
                                as="template"
                              >
                                <li :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-white',
                                  'relative cursor-pointer select-none py-2 pl-3 pr-9'
                                ]">
                                  <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">
                                    {{ iface.interface_name }}
                                  </span>
                                  <span v-if="selected" :class="[
                                    active ? 'text-white' : 'text-primary-600 dark:text-primary-400',
                                    'absolute inset-y-0 right-0 flex items-center pr-4'
                                  ]">
                                    <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                  </span>
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        {{ isEditMode ? 'Interface cannot be changed after creation' : 'Select the interface for this template' }}
                      </p>
                    </div>
                  </div>

                  <!-- Tunnel Type & Peer Type -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Tunnel Type -->
                    <div>
                      <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">
                        Tunnel Type
                        <span class="text-red-500">*</span>
                      </label>
                      <div class="space-y-2">
                        <label class="flex items-center p-3 border rounded-md cursor-pointer" :class="[
                          formData.tunnel_type === 'full'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700'
                        ]">
                          <input
                            v-model="formData.tunnel_type"
                            type="radio"
                            value="full"
                            class="h-4 w-4 text-primary-600 focus:ring-primary-500"
                          />
                          <span class="ml-3">
                            <span class="block text-sm font-medium text-gray-900 dark:text-white">Full Tunnel</span>
                            <span class="block text-xs text-gray-500 dark:text-gray-400">Route all traffic through VPN (0.0.0.0/0)</span>
                          </span>
                        </label>
                        <label class="flex items-center p-3 border rounded-md cursor-pointer" :class="[
                          formData.tunnel_type === 'split'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700'
                        ]">
                          <input
                            v-model="formData.tunnel_type"
                            type="radio"
                            value="split"
                            class="h-4 w-4 text-primary-600 focus:ring-primary-500"
                          />
                          <span class="ml-3">
                            <span class="block text-sm font-medium text-gray-900 dark:text-white">Split Tunnel</span>
                            <span class="block text-xs text-gray-500 dark:text-gray-400">Route only specific networks</span>
                          </span>
                        </label>
                      </div>
                    </div>

                    <!-- Peer Type -->
                    <div>
                      <label for="peer-type" class="block text-sm font-medium text-gray-900 dark:text-white">
                        Peer Type
                      </label>
                      <select
                        id="peer-type"
                        v-model="formData.peer_type"
                        class="mt-1 block w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                      >
                        <option value="client">Client</option>
                        <option value="server">Server</option>
                        <option value="other">Other</option>
                      </select>
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        Type of peer this template is designed for
                      </p>
                    </div>
                  </div>

                  <!-- Networks (only for split tunnel) -->
                  <div v-if="formData.tunnel_type === 'split'" class="space-y-6">
                    <!-- Server Networks -->
                    <NetworkListInput
                      v-model="formData.server_networks"
                      label="Networks Behind Server"
                      help-text="Networks accessible through the VPN server (CIDR notation)"
                      placeholder="e.g., 10.0.0.0/8"
                      example="10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16"
                    />

                    <!-- Peer Networks -->
                    <NetworkListInput
                      v-model="formData.peer_networks"
                      label="Networks Behind Peer"
                      help-text="Local networks that should be routed (CIDR notation)"
                      placeholder="e.g., 192.168.1.0/24"
                      example="192.168.1.0/24, 10.100.0.0/16"
                    />

                    <div v-if="formData.server_networks.length === 0 && formData.peer_networks.length === 0" class="p-3 bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 rounded-md">
                      <p class="text-sm text-amber-800 dark:text-amber-200">
                        Split tunnel requires at least one server or peer network
                      </p>
                    </div>
                  </div>

                  <!-- Persistent Keepalive -->
                  <div>
                    <label for="keepalive" class="block text-sm font-medium text-gray-900 dark:text-white">
                      Persistent Keepalive (seconds)
                    </label>
                    <div class="mt-2 flex items-center gap-4">
                      <input
                        id="keepalive"
                        v-model.number="formData.persistent_keepalive"
                        type="range"
                        min="0"
                        max="300"
                        step="5"
                        class="flex-1 h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                      />
                      <input
                        v-model.number="formData.persistent_keepalive"
                        type="number"
                        min="0"
                        max="300"
                        class="w-20 rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                      />
                    </div>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      {{ keepaliveDescription }}
                    </p>
                  </div>

                  <!-- Description -->
                  <div>
                    <label for="description" class="block text-sm font-medium text-gray-900 dark:text-white">
                      Description
                    </label>
                    <textarea
                      id="description"
                      v-model="formData.description"
                      rows="3"
                      placeholder="Template description and use case..."
                      class="mt-1 block w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-3 py-2 text-sm text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-500 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                    ></textarea>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      Optional description to help identify this template's purpose
                    </p>
                  </div>
                </div>

                <!-- Actions -->
                <div class="mt-6 flex items-center justify-end gap-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="rounded-md bg-white dark:bg-gray-700 px-4 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="!isFormValid || isSubmitting"
                    class="inline-flex justify-center items-center rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-gray-800 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <span v-if="!isSubmitting">{{ isEditMode ? 'Update Template' : 'Create Template' }}</span>
                    <span v-else class="flex items-center gap-2">
                      <svg class="animate-spin h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Saving...
                    </span>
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
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Listbox,
  ListboxButton,
  ListboxOption,
  ListboxOptions
} from '@headlessui/vue'
import {
  DocumentDuplicateIcon,
  ChevronDownIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import NetworkListInput from '../ui/NetworkListInput.vue'
import { getInterfaces } from '../../services/interfacesApi'
import { createPeerTemplate, updatePeerTemplate } from '../../services/peerTemplatesApi'
import { useToast } from '../../composables/useToast'

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  },
  template: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'saved'])
const toast = useToast()

// State
const interfaces = ref([])
const isSubmitting = ref(false)
const isEditMode = computed(() => props.template !== null)

// Form data
const formData = ref({
  template_name: '',
  interface_id: null,
  tunnel_type: 'full',
  server_networks: [],
  peer_networks: [],
  persistent_keepalive: 0,
  peer_type: 'client',
  description: ''
})

// Computed
const selectedInterfaceName = computed(() => {
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface ? iface.interface_name : ''
})

const keepaliveDescription = computed(() => {
  const value = formData.value.persistent_keepalive
  if (value === 0) return 'Disabled (no keepalive packets)'
  if (value <= 25) return `${value}s (recommended for mobile devices and NAT traversal)`
  return `${value}s (custom keepalive interval)`
})

const isFormValid = computed(() => {
  if (!formData.value.template_name.trim()) return false
  if (!formData.value.interface_id) return false
  if (formData.value.tunnel_type === 'split') {
    if (formData.value.server_networks.length === 0 && formData.value.peer_networks.length === 0) {
      return false
    }
  }
  return true
})

// Methods
const loadInterfaces = async () => {
  try {
    const response = await getInterfaces()
    interfaces.value = response.data || []
  } catch (error) {
    console.error('Failed to load interfaces:', error)
    toast.error('Failed to load interfaces')
  }
}

const loadTemplateData = () => {
  if (props.template) {
    formData.value = {
      template_name: props.template.template_name,
      interface_id: props.template.interface_id,
      tunnel_type: props.template.tunnel_type,
      server_networks: [...(props.template.server_networks || [])],
      peer_networks: [...(props.template.peer_networks || [])],
      persistent_keepalive: props.template.persistent_keepalive || 0,
      peer_type: props.template.peer_type || 'client',
      description: props.template.description || ''
    }
  }
}

const resetForm = () => {
  formData.value = {
    template_name: '',
    interface_id: null,
    tunnel_type: 'full',
    server_networks: [],
    peer_networks: [],
    persistent_keepalive: 0,
    peer_type: 'client',
    description: ''
  }
}

const handleSubmit = async () => {
  if (!isFormValid.value || isSubmitting.value) return

  isSubmitting.value = true
  try {
    if (isEditMode.value) {
      await updatePeerTemplate(props.template.id, formData.value)
      toast.success('Template updated successfully')
    } else {
      await createPeerTemplate(formData.value)
      toast.success('Template created successfully')
    }
    emit('saved')
    closeModal()
  } catch (error) {
    console.error('Failed to save template:', error)
    toast.error(error.response?.data?.message || 'Failed to save template')
  } finally {
    isSubmitting.value = false
  }
}

const closeModal = () => {
  if (!isSubmitting.value) {
    resetForm()
    emit('close')
  }
}

// Watchers
watch(() => props.isOpen, (newValue) => {
  if (newValue) {
    loadInterfaces()
    if (isEditMode.value) {
      loadTemplateData()
    } else {
      resetForm()
    }
  }
})

// Lifecycle
onMounted(() => {
  loadInterfaces()
})
</script>
