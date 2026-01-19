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
            <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-2xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border flex items-center justify-between">
                <div>
                  <DialogTitle as="h3" class="text-lg font-semibold text-text">
                    Edit OpenVPN Interface
                  </DialogTitle>
                  <p class="text-sm text-text-secondary">{{ interfaceData?.interface_name }}</p>
                </div>
                <button
                  type="button"
                  class="rounded-md text-text-tertiary hover:text-text-secondary transition-colors"
                  @click="$emit('close')"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Form -->
              <form @submit.prevent="handleSubmit" class="p-6 space-y-6">
                <!-- Protocol -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Protocol <span class="text-error-500">*</span>
                  </label>
                  <select
                    v-model="formData.protocol"
                    class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                  >
                    <option value="udp">UDP (Recommended)</option>
                    <option value="tcp">TCP</option>
                  </select>
                </div>

                <!-- Listen Port -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Listen Port <span class="text-error-500">*</span>
                  </label>
                  <input
                    v-model="formData.listen_port"
                    type="number"
                    min="1"
                    max="65535"
                    required
                    placeholder="1194"
                    class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Port 1-65535</p>
                </div>

                <!-- Server Network -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Server Network <span class="text-error-500">*</span>
                  </label>
                  <input
                    v-model="formData.subnet"
                    type="text"
                    required
                    placeholder="10.8.0.254/24"
                    class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Interface IP with CIDR notation</p>
                </div>

                <!-- DNS Servers -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    DNS Servers
                  </label>
                  <input
                    v-model="formData.dns"
                    type="text"
                    placeholder="8.8.8.8, 8.8.4.4"
                    class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Comma-separated DNS servers</p>
                </div>

                <!-- Push Routes -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Push Routes
                  </label>
                  <textarea
                    v-model="formData.push_routes"
                    rows="3"
                    placeholder="route 192.168.1.0 255.255.255.0"
                    class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono text-sm"
                  ></textarea>
                  <p class="mt-1 text-xs text-text-secondary">One route per line</p>
                </div>

                <!-- Actions -->
                <div class="flex justify-end space-x-3 pt-4 border-t border-border">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-tertiary"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="saving"
                    class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50"
                  >
                    {{ saving ? 'Saving...' : 'Save Changes' }}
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
import { ref, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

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

const emit = defineEmits(['close', 'updated'])

const saving = ref(false)
const formData = ref({
  protocol: 'udp',
  listen_port: 1194,
  subnet: '',
  dns: '',
  push_routes: ''
})

// Watch for modal open to populate form
watch(() => props.open, (isOpen) => {
  if (isOpen && props.interfaceData) {
    formData.value = {
      protocol: props.interfaceData.protocol || 'udp',
      listen_port: props.interfaceData.listen_port || 1194,
      subnet: props.interfaceData.server_network || '',
      dns: props.interfaceData.push_dns ? props.interfaceData.push_dns.join(', ') : '',
      push_routes: props.interfaceData.push_routes ? props.interfaceData.push_routes.join('\n') : ''
    }
  }
}, { immediate: true })

const handleSubmit = async () => {
  if (!props.interfaceData?.id) return

  saving.value = true
  try {
    const payload = {
      protocol: formData.value.protocol,
      listen_port: parseInt(formData.value.listen_port),
      server_network: formData.value.subnet,
      push_dns: formData.value.dns ? formData.value.dns.split(',').map(d => d.trim()).filter(d => d) : [],
      push_routes: formData.value.push_routes ? formData.value.push_routes.split(/[\n,]/).map(r => r.trim()).filter(r => r) : []
    }

    await apiRequest(`/api/v1/openvpn/interfaces/${props.interfaceData.id}`, {
      method: 'PUT',
      body: JSON.stringify(payload)
    })

    emit('updated')
    emit('close')
  } catch (err) {
    console.error('Failed to update OpenVPN interface:', err)
  } finally {
    saving.value = false
  }
}
</script>
