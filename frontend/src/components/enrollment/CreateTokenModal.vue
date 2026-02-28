<template>
  <div v-if="open" class="fixed inset-0 z-50 overflow-y-auto" role="dialog">
    <div class="fixed inset-0 bg-black bg-opacity-50" @click="$emit('close')"></div>
    <div class="flex min-h-full items-center justify-center p-4">
      <div class="relative w-full max-w-lg transform rounded-lg bg-surface shadow-xl border border-border">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border">
          <h3 class="text-lg font-semibold text-text">Create Enrollment Token</h3>
          <p class="mt-1 text-sm text-text-secondary">Generate a token for automated agent installation</p>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="px-6 py-4 space-y-4">
          <div>
            <label class="block text-sm font-medium text-text mb-1">Label *</label>
            <input
              v-model="form.label"
              type="text"
              required
              placeholder="e.g., NYC Edge Server"
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-1">Pre-assigned Location (optional)</label>
            <input
              v-model="form.location"
              type="text"
              placeholder="e.g., NYC, EU-West, Data Center 1"
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
            />
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Token Validity</label>
              <select
                v-model="form.expiry_hours"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option :value="1">1 hour</option>
                <option :value="12">12 hours</option>
                <option :value="24">24 hours</option>
                <option :value="168">7 days</option>
                <option :value="720">30 days</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1">Max Uses</label>
              <select
                v-model="form.max_uses"
                class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option :value="1">Single use (1)</option>
                <option :value="5">5 uses</option>
                <option :value="10">10 uses</option>
                <option :value="100">Unlimited (100)</option>
              </select>
            </div>
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-1">Tags (optional, comma-separated)</label>
            <input
              v-model="form.tagsInput"
              type="text"
              placeholder="e.g., production, edge, vpn"
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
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
            :disabled="!form.label || submitting"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ submitting ? 'Creating...' : 'Create Token' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false }
})

const emit = defineEmits(['close', 'created'])
const { addToast } = useToast()
const submitting = ref(false)

const form = reactive({
  label: '',
  location: '',
  expiry_hours: 24,
  max_uses: 1,
  tagsInput: ''
})

const handleSubmit = async () => {
  if (!form.label || submitting.value) return
  submitting.value = true

  try {
    const tags = form.tagsInput
      ? form.tagsInput.split(',').map(t => t.trim()).filter(Boolean)
      : []

    const result = await apiRequest('/api/v1/admin/enrollment-tokens', {
      method: 'POST',
      data: {
        label: form.label,
        location: form.location,
        expiry_hours: form.expiry_hours,
        max_uses: form.max_uses,
        tags
      }
    })

    addToast('Enrollment token created successfully', 'success')
    emit('created', result)

    // Reset form
    form.label = ''
    form.location = ''
    form.expiry_hours = 24
    form.max_uses = 1
    form.tagsInput = ''
  } catch (err) {
    addToast(`Failed to create token: ${err.message}`, 'error')
  } finally {
    submitting.value = false
  }
}
</script>
