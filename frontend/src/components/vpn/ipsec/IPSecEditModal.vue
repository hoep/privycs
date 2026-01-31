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
        <div class="fixed inset-0 bg-black/50 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-2xl max-h-[90vh] flex flex-col">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border flex items-center justify-between flex-shrink-0">
                <div class="flex items-center space-x-3">
                  <div class="w-10 h-10 bg-info-600 rounded-lg flex items-center justify-center">
                    <StrongSwanIcon class="w-6 h-6 text-white" />
                  </div>
                  <div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Edit IPSec Interface
                    </DialogTitle>
                    <p class="text-sm text-text-secondary">{{ interfaceData?.interface_name }}</p>
                  </div>
                </div>
                <button
                  type="button"
                  class="rounded-md text-text-tertiary hover:text-text-secondary transition-colors"
                  @click="$emit('close')"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Form - Scrollable -->
              <form @submit.prevent="handleSubmit" class="flex-1 overflow-y-auto">
                <div class="p-6 space-y-6">
                  <!-- Basic Info (Read-only) -->
                  <div class="bg-surface-secondary rounded-lg p-4">
                    <h4 class="text-sm font-medium text-text mb-3">Interface Information</h4>
                    <div class="grid grid-cols-2 gap-4 text-sm">
                      <div>
                        <span class="text-text-secondary">Agent:</span>
                        <span class="ml-2 text-text">{{ interfaceData?.agent_id }}</span>
                      </div>
                      <div>
                        <span class="text-text-secondary">Type:</span>
                        <span class="ml-2 text-text">{{ getTypeDisplayName(interfaceData?.interface_type) }}</span>
                      </div>
                      <div>
                        <span class="text-text-secondary">IKE Version:</span>
                        <span class="ml-2 text-text">IKEv{{ interfaceData?.ike_version || 2 }}</span>
                      </div>
                      <div>
                        <span class="text-text-secondary">Auth Method:</span>
                        <span class="ml-2 text-text">{{ getAuthDisplayName(interfaceData?.auth_method) }}</span>
                      </div>
                    </div>
                  </div>

                  <!-- Network Configuration -->
                  <div>
                    <h4 class="text-sm font-medium text-text mb-4">Network Configuration</h4>

                    <!-- Address (Server VPN Address) -->
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        Server Address (CIDR)
                      </label>
                      <input
                        v-model="formData.address"
                        type="text"
                        placeholder="10.100.125.254/24"
                        class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                      <p class="mt-1 text-xs text-text-tertiary">Gateway IP and network pool (e.g., 10.100.125.254/24)</p>
                    </div>

                    <!-- Listen Port -->
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        Listen Port
                      </label>
                      <input
                        v-model.number="formData.listen_port"
                        type="number"
                        min="1"
                        max="65535"
                        placeholder="500"
                        class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                    </div>

                    <!-- Local ID -->
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        Local ID
                      </label>
                      <input
                        v-model="formData.local_id"
                        type="text"
                        placeholder="@vpn.example.com"
                        class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                    </div>

                    <!-- Remote ID -->
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        Remote ID
                      </label>
                      <input
                        v-model="formData.remote_id"
                        type="text"
                        placeholder="%any"
                        class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                    </div>

                    <!-- Virtual IP Pool -->
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        Virtual IP Pool
                      </label>
                      <input
                        v-model="formData.virtual_ip_pool"
                        type="text"
                        placeholder="10.100.125.0/24"
                        class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                    </div>
                  </div>

                  <!-- DNS Configuration -->
                  <div>
                    <h4 class="text-sm font-medium text-text mb-4">DNS Configuration</h4>
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        Push DNS Servers
                      </label>
                      <input
                        v-model="formData.push_dns_string"
                        type="text"
                        placeholder="1.1.1.1, 8.8.8.8"
                        class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                      <p class="mt-1 text-xs text-text-tertiary">Comma-separated DNS servers to push to clients</p>
                    </div>
                  </div>

                  <!-- IKE/ESP Configuration -->
                  <div>
                    <h4 class="text-sm font-medium text-text mb-4">Security Configuration</h4>

                    <!-- IKE Proposals -->
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        IKE Proposals
                      </label>
                      <input
                        v-model="formData.ike_proposals_string"
                        type="text"
                        placeholder="aes256-sha256-modp2048"
                        class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                    </div>

                    <!-- ESP Proposals -->
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        ESP Proposals
                      </label>
                      <input
                        v-model="formData.esp_proposals_string"
                        type="text"
                        placeholder="aes256-sha256"
                        class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                      />
                    </div>

                    <!-- DPD Configuration -->
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">
                          DPD Delay
                        </label>
                        <input
                          v-model="formData.dpd_delay"
                          type="text"
                          placeholder="30s"
                          class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                        />
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">
                          DPD Timeout
                        </label>
                        <input
                          v-model="formData.dpd_timeout"
                          type="text"
                          placeholder="150s"
                          class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                        />
                      </div>
                    </div>
                  </div>

                  <!-- Options -->
                  <div>
                    <h4 class="text-sm font-medium text-text mb-4">Options</h4>
                    <div class="flex items-center">
                      <input
                        id="autostart"
                        v-model="formData.autostart"
                        type="checkbox"
                        class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500"
                      />
                      <label for="autostart" class="ml-2 text-sm text-text">
                        Autostart on boot
                      </label>
                    </div>
                  </div>
                </div>
              </form>

              <!-- Footer -->
              <div class="px-6 py-4 border-t border-border flex justify-end space-x-3 flex-shrink-0">
                <button
                  type="button"
                  @click="$emit('close')"
                  class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-secondary transition-colors"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  @click="handleSubmit"
                  :disabled="saving"
                  class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 transition-colors"
                >
                  <span v-if="saving">Saving...</span>
                  <span v-else>Save Changes</span>
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, reactive, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { updateIPSecInterface } from '@/services/ipsecApi'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  interfaceData: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'saved'])

const toast = useToast()
const saving = ref(false)

const formData = reactive({
  address: '',
  listen_port: 500,
  local_id: '',
  remote_id: '',
  virtual_ip_pool: '',
  push_dns_string: '',
  ike_proposals_string: '',
  esp_proposals_string: '',
  dpd_delay: '',
  dpd_timeout: '',
  autostart: false
})

// Watch for interface data changes to populate form
watch(() => props.interfaceData, (data) => {
  if (data) {
    formData.address = data.address || ''
    formData.listen_port = data.listen_port || 500
    formData.local_id = data.local_id || ''
    formData.remote_id = data.remote_id || ''
    formData.virtual_ip_pool = data.virtual_ip_pool || ''
    formData.push_dns_string = Array.isArray(data.push_dns) ? data.push_dns.join(', ') : ''
    formData.ike_proposals_string = Array.isArray(data.ike_proposals) ? data.ike_proposals.join(', ') : ''
    formData.esp_proposals_string = Array.isArray(data.esp_proposals) ? data.esp_proposals.join(', ') : ''
    formData.dpd_delay = data.dpd_delay || ''
    formData.dpd_timeout = data.dpd_timeout || ''
    formData.autostart = data.autostart || false
  }
}, { immediate: true })

function getTypeDisplayName(type) {
  const names = {
    roadwarrior: 'Road Warrior',
    site_to_site: 'Site-to-Site',
    'site-to-site': 'Site-to-Site',
    overlay_exit: 'Overlay Exit',
    overlay_providers: 'Overlay Providers',
    overlay_clients: 'Overlay Clients'
  }
  return names[type] || type
}

function getAuthDisplayName(method) {
  const names = {
    psk: 'Pre-Shared Key',
    pubkey: 'Certificate',
    'eap-mschapv2': 'EAP-MSCHAPv2',
    'eap-tls': 'EAP-TLS',
    'eap-radius': 'EAP-RADIUS'
  }
  return names[method] || method
}

async function handleSubmit() {
  if (!props.interfaceData?.id) {
    toast.error('No interface selected')
    return
  }

  saving.value = true
  try {
    // Build update payload
    const updateData = {
      address: formData.address || null,
      listen_port: formData.listen_port,
      local_id: formData.local_id || null,
      remote_id: formData.remote_id || null,
      virtual_ip_pool: formData.virtual_ip_pool || null,
      dpd_delay: formData.dpd_delay || null,
      dpd_timeout: formData.dpd_timeout || null,
      autostart: formData.autostart
    }

    // Parse comma-separated arrays
    if (formData.push_dns_string) {
      updateData.push_dns = formData.push_dns_string.split(',').map(s => s.trim()).filter(Boolean)
    }
    if (formData.ike_proposals_string) {
      updateData.ike_proposals = formData.ike_proposals_string.split(',').map(s => s.trim()).filter(Boolean)
    }
    if (formData.esp_proposals_string) {
      updateData.esp_proposals = formData.esp_proposals_string.split(',').map(s => s.trim()).filter(Boolean)
    }

    await updateIPSecInterface(props.interfaceData.id, updateData)
    toast.success('Interface updated successfully')
    emit('saved')
    emit('close')
  } catch (error) {
    console.error('Failed to update interface:', error)
    toast.error(`Failed to update interface: ${error.message}`)
  } finally {
    saving.value = false
  }
}
</script>
