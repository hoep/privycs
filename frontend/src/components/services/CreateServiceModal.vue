<template>
  <div v-if="open" class="fixed inset-0 z-50 overflow-y-auto" role="dialog">
    <div class="fixed inset-0 bg-black bg-opacity-50" @click="$emit('close')"></div>
    <div class="flex min-h-full items-center justify-center p-4">
      <div class="relative w-full max-w-lg transform rounded-lg bg-surface shadow-xl border border-border">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border">
          <h3 class="text-lg font-semibold text-text">Add Service</h3>
          <p class="mt-1 text-sm text-text-secondary">Register a service for health monitoring and split-DNS</p>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="px-6 py-4 space-y-4 max-h-[60vh] overflow-y-auto">
          <div>
            <label class="block text-sm font-medium text-text mb-1">Network *</label>
            <select
              v-model="form.network_id"
              required
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
            >
              <option value="" disabled>Select a network</option>
              <option v-for="net in networks" :key="net.id" :value="net.id">
                {{ net.name }} ({{ net.cidr }})
              </option>
            </select>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Service Name *</label>
              <input
                v-model="form.service_name"
                type="text"
                required
                placeholder="e.g., GitLab"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1">Protocol *</label>
              <select
                v-model="form.protocol"
                required
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="tcp">TCP</option>
                <option value="udp">UDP</option>
                <option value="http">HTTP</option>
                <option value="https">HTTPS</option>
                <option value="grpc">gRPC</option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Internal IP *</label>
              <input
                v-model="form.internal_ip"
                type="text"
                required
                placeholder="e.g., 10.0.1.50"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1">Port *</label>
              <input
                v-model.number="form.port"
                type="number"
                required
                min="1"
                max="65535"
                placeholder="443"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
          </div>

          <!-- Auto-generated DNS name preview -->
          <div v-if="dnsPreview">
            <label class="block text-sm font-medium text-text mb-1">DNS Name (auto-generated)</label>
            <div class="px-3 py-2 bg-surface-tertiary border border-border rounded-lg text-sm text-text-secondary font-mono">
              {{ dnsPreview }}
            </div>
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-1">Description</label>
            <input
              v-model="form.description"
              type="text"
              placeholder="Optional description"
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
            />
          </div>

          <!-- Health Check Section -->
          <div class="border-t border-border pt-4">
            <p class="text-sm font-medium text-text mb-3">Health Check</p>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Check Type</label>
                <select
                  v-model="form.health_check_type"
                  class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                >
                  <option value="none">None</option>
                  <option value="tcp_port">TCP Port</option>
                  <option value="http_get">HTTP GET</option>
                  <option value="http_head">HTTP HEAD</option>
                  <option value="icmp_ping">ICMP Ping</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Interval</label>
                <select
                  v-model.number="form.health_check_interval_seconds"
                  class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                >
                  <option :value="15">15 seconds</option>
                  <option :value="30">30 seconds</option>
                  <option :value="60">1 minute</option>
                  <option :value="300">5 minutes</option>
                </select>
              </div>
            </div>

            <div v-if="form.health_check_type === 'http_get' || form.health_check_type === 'http_head'" class="mt-3">
              <label class="block text-xs font-medium text-text-secondary mb-1">Health Check Path</label>
              <input
                v-model="form.health_check_path"
                type="text"
                placeholder="/healthz"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-1">Tags (optional, comma-separated)</label>
            <input
              v-model="form.tagsInput"
              type="text"
              placeholder="e.g., production, critical"
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
            />
          </div>
        </form>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex justify-end space-x-3">
          <button
            @click="$emit('close')"
            class="px-4 py-2 text-sm font-medium text-text-secondary bg-surface border border-border rounded-lg hover:bg-surface-tertiary transition-colors"
          >
            Cancel
          </button>
          <button
            @click="handleSubmit"
            :disabled="!isValid || submitting"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ submitting ? 'Creating...' : 'Create Service' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false }
})

const emit = defineEmits(['close', 'created'])
const { addToast } = useToast()
const submitting = ref(false)
const networks = ref([])

const form = reactive({
  network_id: '',
  service_name: '',
  protocol: 'https',
  internal_ip: '',
  port: 443,
  description: '',
  health_check_type: 'none',
  health_check_path: '/healthz',
  health_check_interval_seconds: 30,
  tagsInput: ''
})

const isValid = computed(() => {
  return form.network_id && form.service_name && form.internal_ip && form.port > 0
})

const dnsPreview = computed(() => {
  if (!form.service_name || !form.network_id) return ''
  const net = networks.value.find(n => n.id === form.network_id)
  if (!net) return ''
  const svc = form.service_name.toLowerCase().replace(/[^a-z0-9-]/g, '-').replace(/-+/g, '-').replace(/^-|-$/g, '')
  const netName = net.name.toLowerCase().replace(/[^a-z0-9-]/g, '-').replace(/-+/g, '-').replace(/^-|-$/g, '')
  return `${svc}.${netName}.privycs.internal`
})

const loadNetworks = async () => {
  try {
    const response = await apiRequest('/api/v1/networks')
    networks.value = response.networks || response || []
  } catch (err) {
    console.error('Failed to load networks:', err)
  }
}

const handleSubmit = async () => {
  if (!isValid.value || submitting.value) return
  submitting.value = true

  try {
    const tags = form.tagsInput
      ? form.tagsInput.split(',').map(t => t.trim()).filter(Boolean)
      : []

    await apiRequest('/api/v1/services', {
      method: 'POST',
      data: {
        network_id: form.network_id,
        service_name: form.service_name,
        description: form.description,
        protocol: form.protocol,
        port: form.port,
        internal_ip: form.internal_ip,
        health_check_type: form.health_check_type,
        health_check_path: form.health_check_path,
        health_check_interval_seconds: form.health_check_interval_seconds,
        health_check_timeout_seconds: 5,
        tags
      }
    })

    addToast('Service created successfully', 'success')
    emit('created')
    emit('close')

    // Reset form
    form.service_name = ''
    form.description = ''
    form.internal_ip = ''
    form.port = 443
    form.tagsInput = ''
    form.health_check_type = 'none'
  } catch (err) {
    addToast(`Failed to create service: ${err.message}`, 'error')
  } finally {
    submitting.value = false
  }
}

onMounted(loadNetworks)
</script>
