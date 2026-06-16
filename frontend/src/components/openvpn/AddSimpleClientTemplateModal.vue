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
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ OPENVPN TEMPLATE ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Create Simple OpenVPN Template
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      Quick template creation with essential configuration only
                    </p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="$emit('close')"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <form @submit.prevent="saveTemplate">
                <div class="px-6 py-5 space-y-4">
                  <!-- Template Name -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Template Name <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.template_name"
                        type="text"
                        required
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        placeholder="Remote Access Template"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">A descriptive name for this template</p>
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Description <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <textarea
                        v-model="formData.description"
                        rows="2"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        placeholder="Template for remote access clients with full tunnel routing"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Interface Selection -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Interface <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                          <span class="block truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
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
                                :class="[
                                  active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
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
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-2">
                      Tunnel Type <span class="text-error-500">*</span>
                    </label>
                    <div class="grid grid-cols-2 gap-4">
                      <button
                        type="button"
                        @click="formData.tunnel_type = 'full'"
                        :class="[
                          formData.tunnel_type === 'full'
                            ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] text-[var(--teal)]'
                            : 'border-border hover:border-[var(--line-teal)] text-text-secondary',
                          'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <h3 class="text-sm font-semibold">Full Tunnel</h3>
                          <div v-if="formData.tunnel_type === 'full'" class="flex h-5 w-5 items-center justify-center rounded-full bg-[var(--teal)]">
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
                            ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] text-[var(--teal)]'
                            : 'border-border hover:border-[var(--line-teal)] text-text-secondary',
                          'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <h3 class="text-sm font-semibold">Split Tunnel</h3>
                          <div v-if="formData.tunnel_type === 'split'" class="flex h-5 w-5 items-center justify-center rounded-full bg-[var(--teal)]">
                            <CheckIcon class="h-3 w-3 text-white" />
                          </div>
                        </div>
                        <p class="mt-1 text-xs text-left">Specific networks only</p>
                      </button>
                    </div>
                  </div>

                  <!-- Push Routes (for split tunnel) -->
                  <div v-if="formData.tunnel_type === 'split'">
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Push Routes <span class="text-xs text-text-tertiary">(Comma-separated CIDR)</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.push_routes"
                        type="text"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        placeholder="10.0.0.0/8, 192.168.0.0/16"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Networks to push to clients (routed through VPN)</p>
                  </div>

                  <!-- DNS Settings -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Push DNS Servers <span class="text-xs text-text-tertiary">(Optional, comma-separated)</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.push_dns"
                        type="text"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        placeholder="8.8.8.8, 1.1.1.1"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">DNS servers to push to clients</p>
                  </div>

                  <!-- Keepalive Settings -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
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
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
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
                <div class="px-6 py-4 border-t border-border flex justify-end gap-3">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="saving || !isFormValid"
                    class="btn btn-primary btn-sm"
                    :style="(saving || !isFormValid) ? 'opacity:.5;cursor:not-allowed' : ''"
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
import { ChevronDownIcon, ExclamationCircleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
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

const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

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
