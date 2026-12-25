<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ SYSTEM ]</span>
        <h2>Email &amp; SMTP</h2>
        <p>SMTP settings for system notifications and email delivery.</p>
      </div>
    </div>

    <div class="scard">
      <div class="scard-h">
        <span class="ci"><svg viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="14" rx="2" /><path d="M3 7l9 6 9-6" /></svg></span>
        <div><b>SMTP Configuration</b><div class="sub">Outgoing mail server for system notifications</div></div>
        <span class="st" :class="config.enabled ? 'active' : ''" style="margin-left:auto">{{ config.enabled ? 'Enabled' : 'Disabled' }}</span>
      </div>
      <div class="scard-b">
        <div class="setrow" style="padding-top:0">
          <div><div class="t">Enable Email Notifications</div><div class="d">Send system notifications via email.</div></div>
          <AppSwitch v-model="config.enabled" size="md" />
        </div>

        <template v-if="config.enabled">
          <div class="sgrid3" style="margin-top:16px">
            <div style="grid-column:span 2">
              <label class="fl">SMTP Server</label>
              <input type="text" v-model="config.host" placeholder="smtp.gmail.com" class="inp mono" />
              <p class="fh">SMTP server hostname</p>
            </div>
            <div>
              <label class="fl">Port</label>
              <NumberInput v-model="config.port" placeholder="587" :min="1" :max="65535" inputClass="w-full" />
              <p class="fh">587, 465, 25</p>
            </div>
          </div>

          <div class="sgrid2" style="margin-top:14px">
            <div>
              <label class="fl">Username / Email</label>
              <input type="text" v-model="config.username" placeholder="your-email@gmail.com" class="inp mono" />
            </div>
            <div>
              <label class="fl">Password / App Password</label>
              <input type="password" v-model="config.password" :placeholder="config.passwordSet ? 'Stored - leave empty to keep' : 'Enter password'" class="inp mono" autocomplete="new-password" />
            </div>
          </div>

          <div class="sgrid3" style="margin-top:14px">
            <div>
              <label class="fl">Encryption</label>
              <AppListbox v-model="config.encryption" :options="encryptionOptions" />
            </div>
            <div>
              <label class="fl">From Address</label>
              <input type="email" v-model="config.fromEmail" placeholder="noreply@example.com" class="inp mono" />
            </div>
            <div>
              <label class="fl">From Name</label>
              <input type="text" v-model="config.fromName" placeholder="Privycs System" class="inp" />
            </div>
          </div>

          <div v-if="message" class="p-3 rounded-lg text-sm mt-4" :class="messageType === 'success'
            ? 'bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-300 border border-success-200 dark:border-success-800'
            : 'bg-error-50 dark:bg-error-900/20 text-error-700 dark:text-error-300 border border-error-200 dark:border-error-800'">
            {{ message }}
          </div>

          <div class="btnbar" style="margin-top:18px">
            <button @click="testConfiguration" :disabled="isTesting || !config.enabled" class="btn btn-ghost btn-sm">
              <ArrowPathIcon v-if="isTesting" class="animate-spin h-4 w-4" />
              {{ isTesting ? 'Testing…' : 'Test Configuration' }}
            </button>
            <span class="sp"></span>
            <button @click="saveConfiguration" :disabled="isLoading" class="btn btn-primary btn-sm">
              <ArrowPathIcon v-if="isLoading" class="animate-spin h-4 w-4" />
              {{ isLoading ? 'Saving…' : 'Save Configuration' }}
            </button>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, reactive, onMounted } from 'vue'
import { ArrowPathIcon } from '@heroicons/vue/24/outline'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { API_ENDPOINTS, apiRequest } from '@/config/api'
import AppListbox from '@/components/ui/AppListbox.vue'
import NumberInput from '@/components/ui/NumberInput.vue'

const encryptionOptions = [
  { value: 'TLS', label: tr('TLS') },
  { value: 'SSL', label: tr('SSL') },
  { value: 'NONE', label: tr('None') }
]

const config = reactive({
  enabled: false,
  host: '',
  port: 587,
  username: '',
  password: '',
  encryption: 'TLS',
  fromEmail: '',
  fromName: '',
  // Set by the gateway; the stored password itself is never sent.
  passwordSet: false
})

const isLoading = ref(false)
const isTesting = ref(false)
const message = ref('')
const messageType = ref('')

// Load SMTP configuration on mount
onMounted(async () => {
  await loadConfiguration()
})

const loadConfiguration = async () => {
  try {
    const response = await apiRequest(API_ENDPOINTS.EMAIL_CONFIG, {
      method: 'GET'
    })
    if (response.success && response.config) {
      Object.assign(config, response.config)
    }
  } catch (error) {
    console.error('Failed to load SMTP configuration:', error)
  }
}

const testConfiguration = async () => {
  isTesting.value = true
  message.value = ''

  try {
    const response = await apiRequest(API_ENDPOINTS.EMAIL_TEST, {
      method: 'POST',
      data: config
    })
    if (response.success) {
      message.value = tr('SMTP test successful! Configuration is working correctly.')
      messageType.value = 'success'
    } else {
      throw new Error(response.message || tr('SMTP test failed'))
    }
  } catch (error) {
    message.value = error.message || tr('Failed to test SMTP configuration')
    messageType.value = 'error'
  } finally {
    isTesting.value = false
    setTimeout(() => {
      message.value = ''
    }, 5000)
  }
}

const saveConfiguration = async () => {
  isLoading.value = true
  message.value = ''

  try {
    const response = await apiRequest(API_ENDPOINTS.EMAIL_CONFIG, {
      method: 'POST',
      data: config
    })
    if (response.success) {
      message.value = tr('SMTP configuration saved successfully')
      messageType.value = 'success'
    } else {
      throw new Error(response.message || tr('Failed to save configuration'))
    }
  } catch (error) {
    message.value = error.message || tr('Failed to save SMTP configuration')
    messageType.value = 'error'
  } finally {
    isLoading.value = false
    setTimeout(() => {
      message.value = ''
    }, 5000)
  }
}
</script>
