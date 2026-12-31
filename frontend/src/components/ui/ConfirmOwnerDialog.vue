<template>
  <TransitionRoot as="template" :show="show">
    <Dialog class="relative z-50" @close="$emit('close')">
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
          <DialogPanel class="dlg dlg--sm">
            <form @submit.prevent="confirm">
              <div class="dlg-head">
                <span class="gi"><component :is="danger ? ShieldExclamationIcon : ShieldCheckIcon" aria-hidden="true" /></span>
                <div style="padding-right:36px">
                  <span class="k"><span class="br">[</span> {{ caption }} <span class="br">]</span></span>
                  <DialogTitle as="h3">{{ title }}</DialogTitle>
                  <p class="sub">{{ message }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <OwnerProofField ref="field" v-model="proof" :field-id="fieldId" />
                <p v-if="error" class="fhint fhint-err" role="alert">{{ error }}</p>
                <slot />
              </div>

              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button type="button" class="btn btn-ghost" @click="$emit('close')">Cancel</button>
                  <button type="submit" class="btn" :class="danger ? 'btn-danger' : 'btn-primary'" :disabled="busy || !proof">{{ confirmText }}</button>
                </div>
              </div>
            </form>
          </DialogPanel>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
// Asks the owner of the account for proof and then runs an action with it. The
// dialog stays open and shows the reason when the action is refused.
import { ref, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ShieldCheckIcon, ShieldExclamationIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import OwnerProofField from '@/components/ui/OwnerProofField.vue'
import { apiErrorText } from '@/utils/apiErrorText'
import { tr } from '@/i18n'

const props = defineProps({
  show: { type: Boolean, default: false },
  fieldId: { type: String, required: true },
  caption: { type: String, required: true },
  title: { type: String, required: true },
  message: { type: String, required: true },
  confirmText: { type: String, required: true },
  danger: { type: Boolean, default: false },
  // Gets the proof to send along; what it returns goes out with "done".
  action: { type: Function, required: true },
})
const emit = defineEmits(['close', 'done'])

const field = ref(null)
const proof = ref(null)
const error = ref('')
const busy = ref(false)

watch(() => props.show, () => { error.value = '' })

async function confirm() {
  if (busy.value || !proof.value) return
  busy.value = true
  error.value = ''
  try {
    const result = await props.action(proof.value)
    emit('done', result)
    emit('close')
  } catch (e) {
    error.value = apiErrorText(e) || tr('This did not work. Please try again.')
    field.value?.clear()
  } finally {
    busy.value = false
  }
}
</script>
