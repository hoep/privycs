<template>
  <ConfirmOwnerDialog
    :show="show"
    field-id="disable-totp"
    caption="TWO-FACTOR AUTH"
    title="Disable Two-Factor Authentication"
    message="Are you sure you want to disable two-factor authentication? This will reduce your account security."
    confirm-text="Disable"
    danger
    :action="disable"
    @done="$emit('disabled')"
    @close="$emit('close')"
  />
</template>

<script setup>
import ConfirmOwnerDialog from '@/components/ui/ConfirmOwnerDialog.vue'
import { apiRequest } from '@/config/api'
import { tr } from '@/i18n'

defineProps({ show: { type: Boolean, default: false } })
defineEmits(['close', 'disabled'])

async function disable(proof) {
  const data = await apiRequest('/api/v1/user/mfa/totp/disable', { method: 'POST', data: proof })
  if (!data.success) throw new Error(data.message || tr('Failed to disable'))
}
</script>
