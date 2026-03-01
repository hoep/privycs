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
            <!-- Token Validity Dropdown -->
            <div>
              <label class="block text-sm font-medium text-text mb-1">Token Validity</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="block truncate">{{ selectedExpiryLabel }}</span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                  </span>
                </MenuButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-for="opt in expiryOptions" :key="opt.value" v-slot="{ active }">
                      <button
                        type="button"
                        @click="form.expiry_hours = opt.value"
                        :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                      >
                        {{ opt.label }}
                        <span v-if="form.expiry_hours === opt.value" class="absolute inset-y-0 right-0 flex items-center pr-4" :class="[active ? 'text-white' : 'text-primary-600']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
            </div>

            <!-- Max Uses Dropdown -->
            <div>
              <label class="block text-sm font-medium text-text mb-1">Max Uses</label>
              <Menu as="div" class="relative mt-1">
                <MenuButton class="relative w-full cursor-default rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="block truncate">{{ selectedMaxUsesLabel }}</span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                  </span>
                </MenuButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-for="opt in maxUsesOptions" :key="opt.value" v-slot="{ active }">
                      <button
                        type="button"
                        @click="form.max_uses = opt.value"
                        :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                      >
                        {{ opt.label }}
                        <span v-if="form.max_uses === opt.value" class="absolute inset-y-0 right-0 flex items-center pr-4" :class="[active ? 'text-white' : 'text-primary-600']">
                          <CheckIcon class="h-5 w-5" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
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
import { ref, reactive, computed } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/20/solid'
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
