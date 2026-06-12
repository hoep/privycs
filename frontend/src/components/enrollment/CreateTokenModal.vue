<template>
  <div v-if="open" class="fixed inset-0 z-50 overflow-y-auto" role="dialog">
    <div class="fixed inset-0 bg-overlay" @click="$emit('close')"></div>
    <div class="flex min-h-full items-center justify-center p-4">
      <div class="relative w-full max-w-lg rounded-2xl bg-surface border border-border shadow-2xl overflow-hidden">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border">
          <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ ENROLLMENT ]</div>
          <h3 class="text-lg font-semibold text-text">Create Enrollment Token</h3>
          <p class="mt-1 text-sm text-text-secondary">Generate a token for automated agent installation</p>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="px-6 py-5 space-y-4">
          <div class="field">
            <label>Label *</label>
            <input v-model="form.label" type="text" required placeholder="e.g., NYC Edge Server" />
          </div>

          <div class="field">
            <label>Pre-assigned Location (optional)</label>
            <input v-model="form.location" type="text" placeholder="e.g., NYC, EU-West, Data Center 1" />
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div class="field">
              <label>Token Validity</label>
              <AppListbox v-model="form.expiry_hours" :options="expiryOptions" />
            </div>
            <div class="field">
              <label>Max Uses</label>
              <AppListbox v-model="form.max_uses" :options="maxUsesOptions" />
            </div>
          </div>

          <div class="field">
            <label>Tags (optional, comma-separated)</label>
            <input v-model="form.tagsInput" type="text" placeholder="e.g., production, edge, vpn" />
          </div>
        </form>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex justify-end gap-3">
          <button type="button" @click="$emit('close')" class="btn btn-ghost btn-sm">Cancel</button>
          <button
            type="button"
            @click="handleSubmit"
            :disabled="!form.label || submitting"
            class="btn btn-primary btn-sm"
            :style="(!form.label || submitting) ? 'opacity:.5;cursor:not-allowed' : ''"
          >
            {{ submitting ? 'Creating...' : 'Create Token' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue'
import AppListbox from '@/components/ui/AppListbox.vue'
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

const expiryOptions = [
  { value: 1, label: '1 hour' },
  { value: 12, label: '12 hours' },
  { value: 24, label: '24 hours' },
  { value: 168, label: '7 days' },
  { value: 720, label: '30 days' }
]

const maxUsesOptions = [
  { value: 1, label: 'Single use (1)' },
  { value: 5, label: '5 uses' },
  { value: 10, label: '10 uses' },
  { value: 100, label: 'Unlimited (100)' }
]

const selectedExpiryLabel = computed(() => {
  const opt = expiryOptions.find(o => o.value === form.expiry_hours)
  return opt ? opt.label : '24 hours'
})

const selectedMaxUsesLabel = computed(() => {
  const opt = maxUsesOptions.find(o => o.value === form.max_uses)
  return opt ? opt.label : 'Single use (1)'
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
