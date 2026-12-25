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
            <DialogPanel class="dlg dlg--sm">
              <div class="dlg-head">
                <span class="gi">
                  <TicketIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> ENROLLMENT <span class="br">]</span></span>
                  <DialogTitle as="h3">Create Enrollment Token</DialogTitle>
                  <p class="sub">Generate a token for automated agent installation</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="handleSubmit">
                <div class="dlg-body">
                  <div>
                    <label class="flabel">Label <span class="req">*</span></label>
                    <input v-model="form.label" type="text" required class="inp" placeholder="e.g., NYC Edge Server" />
                  </div>

                  <div style="margin-top:18px">
                    <label class="flabel">Pre-assigned Location <span class="opt">(optional)</span></label>
                    <input v-model="form.location" type="text" class="inp" placeholder="e.g., NYC, EU-West, Data Center 1" />
                  </div>

                  <div class="f2" style="margin-top:18px">
                    <div>
                      <label class="flabel">Token Validity</label>
                      <AppListbox v-model="form.expiry_hours" :options="expiryOptions" />
                    </div>
                    <div>
                      <label class="flabel">Max Uses</label>
                      <AppListbox v-model="form.max_uses" :options="maxUsesOptions" />
                    </div>
                  </div>

                  <div style="margin-top:18px">
                    <label class="flabel">Tags <span class="opt">(optional, comma-separated)</span></label>
                    <input v-model="form.tagsInput" type="text" class="inp" placeholder="e.g., production, edge, vpn" />
                  </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="$emit('close')">Cancel</button>
                    <button
                      type="submit"
                      class="btn btn-primary"
                      :disabled="!form.label || submitting"
                      :class="(!form.label || submitting) ? 'btn-disabled' : ''"
                    >
                      {{ submitting ? 'Creating...' : 'Create Token' }}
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
import { tr } from '@/i18n'
import { ref, reactive, computed } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { TicketIcon, XMarkIcon } from '@heroicons/vue/24/outline'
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
  { value: 1, label: tr('1 hour') },
  { value: 12, label: tr('12 hours') },
  { value: 24, label: tr('24 hours') },
  { value: 168, label: tr('7 days') },
  { value: 720, label: tr('30 days') }
]

const maxUsesOptions = [
  { value: 1, label: tr('Single use (1)') },
  { value: 5, label: tr('5 uses') },
  { value: 10, label: tr('10 uses') },
  { value: 100, label: tr('Unlimited (100)') }
]

const selectedExpiryLabel = computed(() => {
  const opt = expiryOptions.find(o => o.value === form.expiry_hours)
  return opt ? opt.label : tr('24 hours')
})

const selectedMaxUsesLabel = computed(() => {
  const opt = maxUsesOptions.find(o => o.value === form.max_uses)
  return opt ? opt.label : tr('Single use (1)')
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

    addToast(tr('Enrollment token created successfully'), 'success')
    emit('created', result)

    // Reset form
    form.label = ''
    form.location = ''
    form.expiry_hours = 24
    form.max_uses = 1
    form.tagsInput = ''
  } catch (err) {
    addToast(tr('Failed to create token: {0}', [err.message]), 'error')
  } finally {
    submitting.value = false
  }
}
</script>
