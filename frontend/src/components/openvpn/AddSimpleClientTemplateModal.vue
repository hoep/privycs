<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="handleDialogClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" />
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
            <DialogPanel class="relative transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div>
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-500/10">
                  <BoltIcon class="h-6 w-6 text-primary-600" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Create Simple OpenVPN Template
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Quick template creation with essential configuration only
                    </p>
                  </div>
                </div>
              </div>

              <form @submit.prevent="saveTemplate" class="mt-5 sm:mt-6">
                <div class="space-y-4">
                  <!-- Template Name -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Template Name <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.template_name"
                        type="text"
                        required
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        placeholder="Remote Access Template"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">A descriptive name for this template</p>
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Description <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <textarea
                        v-model="formData.description"
                        rows="2"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        placeholder="Template for remote access clients with full tunnel routing"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Interface Selection -->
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
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                {{ iface.interface_name }}
                              </button>
                            </MenuItem>
                            <div v-if="interfaces.length === 0" class="px-4 py-2 text-sm text-text-secondary">
                              No OpenVPN interfaces available
                            </div>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Tunnel Type Selector -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Tunnel Type <span class="text-error-500">*</span>
                    </label>
                    <div class="grid grid-cols-2 gap-4">
                      <button
                        type="button"
                        @click="formData.tunnel_type = 'full'"
                        :class="[
                          formData.tunnel_type === 'full'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                            : 'border-border hover:border-primary-300 dark:hover:border-primary-600 text-text-secondary',
                          'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <h3 class="text-sm font-semibold">Full Tunnel</h3>
                          <div v-if="formData.tunnel_type === 'full'" class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 dark:bg-primary-500">
                            <CheckIcon class="h-3 w-3 text-white" />
                          </div>
                        </div>
                        <p class="mt-1 text-xs text-left">Route all traffic</p>
                      </button>

                      <button
                        type="button"
                        @click="formData.tunnel_type = 'split'"
                        :class="[
                          formData.tunnel_type === 'split'
                            ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                            : 'border-border hover:border-primary-300 dark:hover:border-primary-600 text-text-secondary',
                          'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <h3 class="text-sm font-semibold">Split Tunnel</h3>
                          <div v-if="formData.tunnel_type === 'split'" class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 dark:bg-primary-500">
                            <CheckIcon class="h-3 w-3 text-white" />
                          </div>
                        </div>
                        <p class="mt-1 text-xs text-left">Specific networks only</p>
                      </button>
                    </div>
                  </div>

                  <!-- Push Routes (for split tunnel) -->
                  <div v-if="formData.tunnel_type === 'split'">
                    <label class="block text-sm font-medium text-text">
                      Push Routes <span class="text-xs text-text-tertiary">(Comma-separated CIDR)</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.push_routes"
                        type="text"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        placeholder="10.0.0.0/8, 192.168.0.0/16"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Networks to push to clients (routed through VPN)</p>
                  </div>

                  <!-- DNS Settings -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Push DNS Servers <span class="text-xs text-text-tertiary">(Optional, comma-separated)</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.push_dns"
                        type="text"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        placeholder="8.8.8.8, 1.1.1.1"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">DNS servers to push to clients</p>
                  </div>

                  <!-- Keepalive Settings -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Keepalive Ping <span class="text-xs text-text-tertiary">(seconds)</span>
                      </label>
                      <div class="mt-1">
                        <NumberInput
                          v-model="formData.keepalive_ping"
                          :min="0"
                          :max="300"
                          placeholder="10"
                          inputClass="w-full"
                        />
                      </div>
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Keepalive Timeout <span class="text-xs text-text-tertiary">(seconds)</span>
                      </label>
                      <div class="mt-1">
                        <NumberInput
                          v-model="formData.keepalive_timeout"
                          :min="0"
                          :max="3600"
                          placeholder="120"
                          inputClass="w-full"
                        />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-text-tertiary">
                    {{ keepaliveDescription }}
                  </p>

                  <!-- Error Message -->
                  <div v-if="formError" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-200">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="mt-6 flex justify-end gap-3">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="rounded-md bg-surface px-4 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="saving || !isFormValid"
                    class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                    {{ saving ? 'Creating...' : 'Create Template' }}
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

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { BoltIcon, ChevronDownIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import { CheckIcon } from '@heroicons/vue/20/solid'
import { getOpenVPNInterfaces } from '@/services/openvpnApi'
import { createClientTemplate } from '@/services/openvpnClientTemplatesApi'
import { useToast } from '@/composables/useToast'

interface OpenVPNInterface {
  id: number
  interface_name: string
  interface_role?: string
}

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'created'): void
}>()

const toast = useToast()

// State
const interfaces = ref<OpenVPNInterface[]>([])
const saving = ref(false)
const formError = ref('')

// Form data
const formData = ref({
  template_name: '',
  description: '',
  interface_id: null as number | null,
  tunnel_type: 'full',
  push_routes: '',
  push_dns: '',
  keepalive_ping: 10,
  keepalive_timeout: 120
})

// Computed
const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_name || ''
})

const keepaliveDescription = computed(() => {
  const ping = formData.value.keepalive_ping
  const timeout = formData.value.keepalive_timeout
  if (ping === 0 && timeout === 0) return 'Keepalive disabled'
  return `Ping every ${ping}s, timeout after ${timeout}s of inactivity`
})

const isFormValid = computed(() => {
  return formData.value.template_name.trim() &&
         formData.value.interface_id
})

// Watch for modal open
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    resetForm()
    await loadInterfaces()
  }
})

// Methods
const resetForm = () => {
  formData.value = {
    template_name: '',
    description: '',
    interface_id: null,
    tunnel_type: 'full',
    push_routes: '',
    push_dns: '',
    keepalive_ping: 10,
    keepalive_timeout: 120
  }
  formError.value = ''
}

const loadInterfaces = async () => {
  try {
    const response = await getOpenVPNInterfaces()
    let interfaceList: OpenVPNInterface[] = []
    if (Array.isArray(response)) {
      interfaceList = response
    } else if (response && response.data && Array.isArray(response.data)) {
      interfaceList = response.data
    } else if (response && Array.isArray(response.interfaces)) {
      interfaceList = response.interfaces
    }
    // Filter out overlay_providers interfaces for simple template (they need extended template)
    interfaces.value = interfaceList.filter(i => i.interface_role !== 'overlay_providers')
  } catch (error) {
    console.error('Failed to load OpenVPN interfaces:', error)
    toast.error('Failed to load OpenVPN interfaces')
  }
}

const handleDialogClose = () => {
  emit('close')
}

const saveTemplate = async () => {
  if (!isFormValid.value) return

  saving.value = true
  formError.value = ''

  try {
    // Parse comma-separated values to arrays
    const parseList = (str: string): string[] => {
      if (!str) return []
      return str.split(',').map(n => n.trim()).filter(n => n)
    }

    const templateData = {
      template_name: formData.value.template_name,
      description: formData.value.description || '',
      interface_id: formData.value.interface_id,
      tunnel_type: formData.value.tunnel_type,
      redirect_gateway: formData.value.tunnel_type === 'full',
      push_routes: formData.value.tunnel_type === 'split' ? parseList(formData.value.push_routes) : [],
      push_dns: parseList(formData.value.push_dns),
      keepalive_ping: formData.value.keepalive_ping,
      keepalive_timeout: formData.value.keepalive_timeout,
      client_type: 'standard'
    }

    const result = await createClientTemplate(templateData)

    if (result.success || result.id) {
      toast.success('OpenVPN template created successfully')
      emit('created')
    } else {
      formError.value = result.error || 'Failed to create template'
    }
  } catch (error: any) {
    console.error('Save template failed:', error)
    formError.value = error.message || 'Failed to create template'
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  if (props.open) {
    loadInterfaces()
  }
})
</script>
