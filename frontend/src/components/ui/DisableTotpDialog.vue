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
                <span class="gi"><ShieldExclamationIcon aria-hidden="true" /></span>
                <div style="padding-right:36px">
                  <span class="k"><span class="br">[</span> TWO-FACTOR AUTH <span class="br">]</span></span>
                  <DialogTitle as="h3">Disable Two-Factor Authentication</DialogTitle>
                  <p class="sub">Are you sure you want to disable two-factor authentication? This will reduce your account security.</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <template v-if="external">
                  <label for="disable-totp-code" class="flabel">6-digit code</label>
                  <input id="disable-totp-code" v-model="proof" class="inp mono" inputmode="numeric" maxlength="6" autocomplete="one-time-code" placeholder="000000" />
                  <p class="fhint">Enter a current code from your authenticator app to confirm.</p>
                </template>
                <template v-else>
                  <label for="disable-totp-password" class="flabel">Current password</label>
                  <input id="disable-totp-password" v-model="proof" class="inp" type="password" autocomplete="current-password" />
                </template>
                <p v-if="error" class="fhint fhint-err" role="alert">{{ error }}</p>
              </div>

              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button type="button" class="btn btn-ghost" @click="$emit('close')">Cancel</button>
                  <button type="submit" class="btn btn-danger" :disabled="busy || !ready || !proof">Disable</button>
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
// Asks for proof before the second factor is switched off: the password, or a
// current code when a directory or single sign-on service holds the password.
import { ref, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ShieldExclamationIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import { tr } from '@/i18n'

const props = defineProps({ show: { type: Boolean, default: false } })
const emit = defineEmits(['close', 'disabled'])

const external = ref(false)
const ready = ref(false)
const proof = ref('')
const error = ref('')
const busy = ref(false)

watch(() => props.show, async (show) => {
  proof.value = ''
  error.value = ''
  ready.value = false
  if (!show) return
  try {
    const data = await apiRequest('/api/v1/self/profile')
    external.value = data.profile?.password_change_allowed === false
    ready.value = true
  } catch (e) {
    error.value = tr('Your security settings could not be loaded: {0}', [apiErrorText(e)])
  }
}, { immediate: true })

async function confirm() {
  if (busy.value || !ready.value || !proof.value) return
  busy.value = true
  error.value = ''
  try {
    const data = await apiRequest('/api/v1/user/mfa/totp/disable', {
      method: 'POST',
      data: external.value ? { code: proof.value } : { current_password: proof.value },
    })
    if (!data.success) throw new Error(data.message || tr('Failed to disable'))
    emit('disabled')
    emit('close')
  } catch (e) {
    error.value = apiErrorText(e) || tr('Failed to disable')
  } finally {
    proof.value = ''
    busy.value = false
  }
}
</script>
