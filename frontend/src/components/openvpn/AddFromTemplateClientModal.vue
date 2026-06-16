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
                      Add OpenVPN Client from Template
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">Select a template to create a new client</p>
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

              <!-- Step 1: Template Selection -->
              <div v-if="!selectedTemplate" class="px-6 py-5">
                <div v-if="loading" class="flex items-center justify-center py-12">
                  <div class="h-8 w-8 animate-spin rounded-full border-4 border-[var(--teal)] border-t-transparent"></div>
                </div>

                <div v-else-if="templates.length === 0" class="text-center py-12">
                  <DocumentDuplicateIcon class="mx-auto h-12 w-12 text-text-tertiary" />
                  <h3 class="mt-2 text-sm font-medium text-text">No templates available</h3>
                  <p class="mt-1 text-sm text-text-secondary">Create a template first to use this feature.</p>
                  <button
                    @click="$emit('close')"
                    class="mt-4 px-4 py-2 text-sm font-medium text-[var(--teal)] hover:text-[var(--line-teal)]"
                  >
                    Close
                  </button>
                </div>

                <div v-else class="space-y-3">
                  <p class="text-sm text-text-secondary mb-4">Choose a template to create a new client:</p>

                  <button
                    v-for="template in sortedTemplates"
                    :key="template.id"
                    @click="selectTemplate(template)"
                    class="w-full p-4 rounded-lg border-2 border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.08)] transition-all text-left group"
                  >
                    <div class="flex items-start justify-between">
                      <div class="flex-1">
                        <div class="flex items-center gap-2">
                          <span class="font-medium text-text group-hover:text-[var(--teal)]">{{ template.template_name }}</span>
                          <span class="px-2 py-0.5 text-xs rounded-full" :class="template.tunnel_type === 'full' ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'bg-info-100 text-info-700 dark:bg-info-900/30 dark:text-info-400'">
                            {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                          </span>
                        </div>
                        <p v-if="template.description" class="mt-1 text-sm text-text-secondary">{{ template.description }}</p>
                        <div class="mt-2 flex items-center gap-4 text-xs text-text-tertiary">
                          <span v-if="template.interface_name">Interface: {{ template.interface_name }}</span>
                          <span v-if="template.client_type">Type: {{ template.client_type }}</span>
                        </div>
                      </div>
                      <ChevronRightIcon class="h-5 w-5 text-text-tertiary group-hover:text-[var(--teal)]" />
                    </div>
                  </button>
                </div>
              </div>

              <!-- Step 2: Client Creation Form -->
              <form v-else @submit.prevent="createClient">
                <div class="px-6 pt-5">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basics</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Options</button>
                  </div>
                </div>
                <div class="px-6 pb-5 max-h-[75vh] overflow-y-auto">
                  <div v-show="page===0" class="space-y-4">
                <div class="flex items-center gap-2 mb-4 p-3 rounded-lg bg-[rgba(0,205,171,0.08)] border border-[var(--line-teal)]">
                  <DocumentDuplicateIcon class="h-5 w-5 text-[var(--teal)]" />
                  <span class="text-sm text-[var(--teal)]">
                    Using template: <strong>{{ selectedTemplate.template_name }}</strong>
                  </span>
                  <button type="button" @click="selectedTemplate = null" class="ml-auto text-xs text-[var(--teal)] hover:opacity-80">
                    Change
                  </button>
                </div>

                <!-- Client Name -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Client Name <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <input
                      v-model="formData.client_name"
                      type="text"
                      required
                      class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      placeholder="John's Laptop"
                    />
                  </div>
                </div>

                <!-- Interface (from template or select) -->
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
                              :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              {{ iface.interface_name }}
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                </div>
                  </div>

                  <div v-show="page===1" class="space-y-4">
                <!-- Summary of template settings -->
                <div class="rounded-lg bg-surface-secondary p-4 space-y-2">
                  <h4 class="text-sm font-medium text-text">Template Configuration</h4>
                  <div class="grid grid-cols-2 gap-2 text-sm">
                    <div class="text-text-secondary">Tunnel Type:</div>
                    <div class="text-text">{{ selectedTemplate.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}</div>

                    <div v-if="selectedTemplate.client_type" class="text-text-secondary">Client Type:</div>
                    <div v-if="selectedTemplate.client_type" class="text-text">{{ selectedTemplate.client_type }}</div>

                    <div v-if="selectedTemplate.push_routes?.length" class="text-text-secondary">Push Routes:</div>
                    <div v-if="selectedTemplate.push_routes?.length" class="text-text font-mono text-xs">{{ selectedTemplate.push_routes.join(', ') }}</div>

                    <div v-if="selectedTemplate.iroute?.length" class="text-text-secondary">Client Routes:</div>
                    <div v-if="selectedTemplate.iroute?.length" class="text-text font-mono text-xs">{{ selectedTemplate.iroute.join(', ') }}</div>
                  </div>
                </div>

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

                <!-- Footer -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 2</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="selectedTemplate = null" class="btn btn-ghost btn-sm">Back</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost btn-sm">Back</button>
                    <button v-if="page < 1" type="button" @click="page++" class="btn btn-primary btn-sm">Continue</button>
                    <button
                      v-else
                      type="submit"
                      :disabled="creating || !formData.interface_id || !formData.client_name"
                      class="btn btn-primary btn-sm flex items-center gap-2"
                      :style="(creating || !formData.interface_id || !formData.client_name) ? 'opacity:.5;cursor:not-allowed' : ''"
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
import { XMarkIcon, ChevronDownIcon, ChevronRightIcon, DocumentDuplicateIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { getOpenVPNInterfaces, createOpenVPNClient } from '@/services/openvpnApi'
import { listClientTemplates } from '@/services/openvpnClientTemplatesApi'
import AppListbox from '@/components/ui/AppListbox.vue'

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
const loading = ref(false)
const creating = ref(false)
const page = ref(0)
const templates = ref([])
const interfaces = ref([])
const selectedTemplate = ref(null)

const formData = ref({
  client_name: '',
  interface_id: null,
  expires_in_hours: 0,
})

const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_name || ''
})

const localeSort = (a, b) =>
  String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true })

const sortedTemplates = computed(() =>
  [...(templates.value ?? [])].sort((a, b) => localeSort(a.template_name, b.template_name))
)

const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) => localeSort(a.interface_name, b.interface_name))
)

const loadData = async () => {
  loading.value = true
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
    templates.value = []
    interfaces.value = []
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

const createClient = async () => {
  if (!formData.value.interface_id || !formData.value.client_name || !selectedTemplate.value) return

  creating.value = true
  try {
    const payload = {
      client_name: formData.value.client_name,
      client_type: selectedTemplate.value.client_type || 'laptop',
      push_routes: selectedTemplate.value.push_routes || [],
      iroutes: selectedTemplate.value.iroute || [],
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : undefined,
    }

    await createOpenVPNClient(formData.value.interface_id, payload)
    showToast('Client created successfully from template', 'success')
    emit('created')
  } catch (error) {
    console.error('Failed to create client:', error)
    showToast(error.message || 'Failed to create client', 'error')
  } finally {
    creating.value = false
  }
}

const resetForm = () => {
  selectedTemplate.value = null
  formData.value = {
    client_name: '',
    interface_id: null,
    expires_in_hours: 0,
  }
}

watch(() => props.open, (isOpen) => {
  if (isOpen) {
    page.value = 0
    resetForm()
    loadData()
  }
})

onMounted(() => {
  if (props.open) {
    page.value = 0
    resetForm()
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
