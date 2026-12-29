<template>
  <div class="scard">
    <div class="scard-h">
      <span class="ci"><DevicePhoneMobileIcon /></span>
      <div><b>VPN Device Certificates</b><div class="sub">OpenVPN and IPSec devices</div></div>
    </div>
    <div class="scard-b">
      <label class="fl">Certificate validity</label>
      <div class="btnbar" style="margin-top:0">
        <NumberInput v-model="years" :min="1" :max="10" class="w-24" />
        <span class="fh" style="margin:0">years</span>
        <button class="btn btn-primary btn-sm" :disabled="saving || !loaded || years === savedYears" @click="save">
          {{ saving ? 'Saving...' : 'Save' }}
        </button>
      </div>
      <p class="fh">Applies to certificates issued from now on. A certificate never lasts longer than its certificate authority.</p>
      <p class="fh">Certificates are renewed 30 days before they expire. You get a message when a device needs the new profile; the old one keeps working until it expires.</p>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted } from 'vue'
import { DevicePhoneMobileIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import { useToast } from '@/composables/useToast'
import NumberInput from '@/components/ui/NumberInput.vue'

const URL = '/api/v1/settings/device-certificates'
const { showToast } = useToast()

const years = ref(5)
const savedYears = ref(5)
const loaded = ref(false)
const saving = ref(false)

const apply = (config) => {
  years.value = savedYears.value = config.validity_years
}

onMounted(async () => {
  try {
    apply((await apiRequest(URL)).config)
    loaded.value = true
  } catch (error) {
    showToast(apiErrorText(error, tr('Failed to load configuration')), 'error')
  }
})

const save = async () => {
  saving.value = true
  try {
    apply((await apiRequest(URL, { method: 'PUT', data: { validity_years: years.value } })).config)
    showToast(tr('Certificate validity saved'), 'success')
  } catch (error) {
    showToast(apiErrorText(error, tr('Failed to save configuration')), 'error')
  } finally {
    saving.value = false
  }
}
</script>
