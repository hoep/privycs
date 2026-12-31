<template>
  <p v-if="loadError" class="fhint fhint-err" role="alert">{{ loadError }}</p>
  <template v-else-if="kind === 'code'">
    <label :for="`${fieldId}-code`" class="flabel">6-digit code</label>
    <input :id="`${fieldId}-code`" v-model="value" class="inp mono" inputmode="numeric" maxlength="6" autocomplete="one-time-code" placeholder="000000" />
    <p class="fhint">Enter a current code from your authenticator app to confirm.</p>
  </template>
  <template v-else-if="kind === 'password'">
    <label :for="`${fieldId}-password`" class="flabel">Current password</label>
    <input :id="`${fieldId}-password`" v-model="value" class="inp" type="password" autocomplete="current-password" />
  </template>
</template>

<script setup>
// The proof of the account's owner: the password, or a current code when a
// directory or single sign-on service holds the password. Such an account has
// nothing to enter until an authenticator app is set up. The model is the data
// to send along, null as long as something is missing.
import { onMounted, ref, watch } from 'vue'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import { tr } from '@/i18n'

defineProps({
  modelValue: { type: Object, default: null },
  fieldId: { type: String, required: true },
})
const emit = defineEmits(['update:modelValue'])

const kind = ref('') // password | code | none, empty until known
const value = ref('')
const loadError = ref('')

watch([kind, value], () => {
  let proof = null
  if (kind.value === 'none') proof = {}
  else if (value.value && kind.value === 'code') proof = { code: value.value }
  else if (value.value && kind.value === 'password') proof = { current_password: value.value }
  emit('update:modelValue', proof)
}, { immediate: true })

onMounted(async () => {
  try {
    const { profile } = await apiRequest('/api/v1/self/profile')
    if (profile?.password_change_allowed !== false) kind.value = 'password'
    else kind.value = profile.totp_enabled ? 'code' : 'none'
  } catch (e) {
    loadError.value = tr('Your security settings could not be loaded: {0}', [apiErrorText(e)])
  }
})

defineExpose({ clear: () => { value.value = '' } })
</script>
