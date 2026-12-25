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
            <DialogPanel class="dlg dlg--md">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <DocumentDuplicateIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> OPENVPN TEMPLATE <span class="br">]</span></span>
                  <DialogTitle as="h3">Create Simple OpenVPN Template</DialogTitle>
                  <p class="sub">Quick template creation with essential configuration only</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="saveTemplate">
                <div class="dlg-body">
                  <!-- Template Name -->
                  <div>
                    <label class="flabel">Template Name <span class="req">*</span></label>
                    <input
                      v-model="formData.template_name"
                      type="text"
                      required
                      class="inp"
                      placeholder="Remote Access Template"
                    />
                    <div class="fhint">A descriptive name for this template</div>
                  </div>

                  <!-- Description -->
                  <div style="margin-top:18px">
                    <label class="flabel">Description <span class="opt">(Optional)</span></label>
                    <textarea
                      v-model="formData.description"
                      rows="2"
                      class="inp"
                      placeholder="Template for remote access clients with full tunnel routing"
                    ></textarea>
                  </div>

                  <!-- Interface Selection -->
                  <div style="margin-top:18px">
                    <label class="flabel">Interface <span class="req">*</span></label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span class="truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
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
                              <span class="truncate">{{ iface.interface_name }}</span>
                            </button>
                          </MenuItem>
                          <div v-if="interfaces.length === 0" class="fhint" style="padding:9px 11px">
                            No OpenVPN interfaces available
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Tunnel Type Selector -->
                  <div style="margin-top:18px">
                    <div class="flabel">Tunnel Type <span class="req">*</span></div>
                    <div class="opt-col">
                      <div
                        :class="['ocard', formData.tunnel_type === 'full' ? 'sel' : '']"
                        @click="formData.tunnel_type = 'full'"
                      >
                        <span class="radio"></span>
                        <h4>Full Tunnel</h4>
                        <p>Route all traffic</p>
                      </div>
                      <div
                        :class="['ocard', formData.tunnel_type === 'split' ? 'sel' : '']"
                        @click="formData.tunnel_type = 'split'"
                      >
                        <span class="radio"></span>
                        <h4>Split Tunnel</h4>
                        <p>Specific networks only</p>
                      </div>
                    </div>
                  </div>

                  <!-- Push Routes (for split tunnel) -->
                  <div v-if="formData.tunnel_type === 'split'" style="margin-top:18px">
                    <label class="flabel">Push Routes <span class="opt">(Comma-separated CIDR)</span></label>
                    <input
                      v-model="formData.push_routes"
                      type="text"
                      class="inp mono"
                      placeholder="10.0.0.0/8, 192.168.0.0/16"
                    />
                    <div class="fhint">Networks to push to clients (routed through VPN)</div>
                  </div>

                  <!-- DNS Settings -->
                  <div style="margin-top:18px">
                    <label class="flabel">Push DNS Servers <span class="opt">(Optional, comma-separated)</span></label>
                    <input
                      v-model="formData.push_dns"
                      type="text"
                      class="inp mono"
                      placeholder="8.8.8.8, 1.1.1.1"
                    />
                    <div class="fhint">DNS servers to push to clients</div>
                  </div>

                  <!-- Keepalive Settings -->
                  <div class="f2" style="margin-top:18px">
                    <div>
                      <label class="flabel">Keepalive Ping <span class="opt">(seconds)</span></label>
                      <NumberInput
                        v-model="formData.keepalive_ping"
                        :min="0"
                        :max="300"
                        placeholder="10"
                        inputClass="w-full"
                      />
                    </div>
                    <div>
                      <label class="flabel">Keepalive Timeout <span class="opt">(seconds)</span></label>
                      <NumberInput
                        v-model="formData.keepalive_timeout"
                        :min="0"
                        :max="3600"
                        placeholder="120"
                        inputClass="w-full"
                      />
                    </div>
                  </div>
                  <div class="fhint">{{ keepaliveDescription }}</div>

                  <!-- Error Message -->
                  <div v-if="formError" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4" style="margin-top:18px">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-200">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Footer -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="$emit('close')">Cancel</button>
                    <button
                      type="submit"
                      :disabled="saving || !isFormValid"
                      :class="['btn', 'btn-primary', (saving || !isFormValid) ? 'btn-disabled' : '']"
                    >
                      <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                      {{ saving ? 'Creating...' : 'Create Template' }}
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

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { ChevronDownIcon, ExclamationCircleIcon, XMarkIcon, DocumentDuplicateIcon } from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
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
  if (ping === 0 && timeout === 0) return tr('Keepalive disabled')
  return tr('Ping every {0}s, timeout after {1}s of inactivity', [ping, timeout])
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
    toast.error(tr('Failed to load OpenVPN interfaces'))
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
      toast.success(tr('OpenVPN template created successfully'))
      emit('created')
    } else {
      formError.value = result.error || tr('Failed to create template')
    }
  } catch (error: any) {
    console.error('Save template failed:', error)
    formError.value = error.message || tr('Failed to create template')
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
