<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">Settings</h1>
      <p class="page-subtitle">Configure your system preferences and account settings</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-4 gap-6">
      <!-- Settings Navigation -->
      <div class="lg:col-span-1">
        <div class="card">
          <div class="card-content">
            <nav class="space-y-1">
              <button
                v-for="tab in settingsTabs"
                :key="tab.id"
                @click="activeTab = tab.id"
                :class="[
                  'w-full flex items-center px-3 py-2 text-sm rounded-md transition-colors text-left',
                  activeTab === tab.id
                    ? 'bg-primary-100 text-primary-700 border border-primary-200'
                    : 'text-text-secondary hover:text-text hover:bg-surface-secondary'
                ]"
              >
                <component :is="tab.icon" class="h-5 w-5 mr-3" />
                {{ tab.name }}
              </button>
            </nav>
          </div>
        </div>
      </div>

      <!-- Settings Content -->
      <div class="lg:col-span-3">
        <!-- General Settings -->
        <div v-if="activeTab === 'general'" class="card">
          <div class="card-header">
            <h2 class="card-title">General Settings</h2>
          </div>
          <div class="card-content space-y-6">
            <div class="setting-group">
              <label class="setting-label">Theme</label>
              <div class="flex items-center space-x-4">
                <button
                  @click="toggleTheme"
                  :class="[
                    'flex items-center space-x-2 px-3 py-2 rounded-md border transition-colors',
                    isDark
                      ? 'border-primary-300 bg-primary-50 text-primary-700'
                      : 'border-border hover:bg-surface-secondary'
                  ]"
                >
                  <MoonIcon v-if="!isDark" class="h-4 w-4" />
                  <SunIcon v-else class="h-4 w-4" />
                  <span>{{ isDark ? 'Dark Mode' : 'Light Mode' }}</span>
                </button>
              </div>
            </div>

            <div class="setting-group">
              <label class="setting-label">Language</label>
              <ThemedSelect
                :options="languageOptions"
                model-value="en"
                placeholder="Select language"
              />
            </div>

            <div class="setting-group">
              <label class="setting-label">Timezone</label>
              <ThemedSelect
                :options="timezoneOptions"
                model-value="UTC"
                placeholder="Select timezone"
              />
            </div>
          </div>
        </div>

        <!-- Account Settings -->
        <div v-if="activeTab === 'account'" class="card">
          <div class="card-header">
            <h2 class="card-title">Account Settings</h2>
          </div>
          <div class="card-content space-y-6">
            <div class="setting-group">
              <label class="setting-label">Full Name</label>
              <input type="text" class="form-input" :value="user?.firstName + ' ' + user?.lastName" />
            </div>

            <div class="setting-group">
              <label class="setting-label">Email Address</label>
              <input type="email" class="form-input" :value="user?.email" />
            </div>

            <div class="setting-group">
              <label class="setting-label">Username</label>
              <input type="text" class="form-input" :value="user?.username" />
            </div>

            <div class="setting-group">
              <label class="setting-label">Change Password</label>
              <button class="btn btn-secondary">Change Password</button>
            </div>
          </div>
        </div>

        <!-- Security Settings -->
        <div v-if="activeTab === 'security'" class="card">
          <div class="card-header">
            <h2 class="card-title">Security Settings</h2>
          </div>
          <div class="card-content space-y-6">
            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Two-Factor Authentication</label>
                  <p class="text-sm text-text-muted">Add an extra layer of security to your account</p>
                </div>
                <button class="btn btn-primary">Enable 2FA</button>
              </div>
            </div>

            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Login Notifications</label>
                  <p class="text-sm text-text-muted">Get notified when your account is accessed</p>
                </div>
                <input type="checkbox" checked class="toggle" />
              </div>
            </div>

            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Session Timeout</label>
                  <p class="text-sm text-text-muted">Automatically log out after inactivity</p>
                </div>
                <div class="w-40">
                  <ThemedSelect
                    :options="sessionTimeoutOptions"
                    model-value="60"
                    placeholder="Select timeout"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- SSL Configuration -->
        <div v-if="activeTab === 'ssl'">
          <SSLConfiguration />
        </div>

        <!-- Email Settings -->
        <div v-if="activeTab === 'email'" class="card">
          <div class="card-header">
            <h2 class="card-title">Email Settings</h2>
            <p class="text-sm text-text-secondary">Configure SMTP settings for system notifications</p>
          </div>
          <div class="card-content space-y-6">
            <!-- Enable Email -->
            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Enable Email Notifications</label>
                  <p class="text-sm text-text-muted">Send system notifications via email</p>
                </div>
                <label class="relative inline-flex items-center cursor-pointer">
                  <input
                    type="checkbox"
                    v-model="smtpConfig.enabled"
                    class="sr-only peer"
                  />
                  <div class="w-11 h-6 bg-border peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-primary-600"></div>
                </label>
              </div>
            </div>

            <div v-if="smtpConfig.enabled" class="space-y-6">
              <!-- SMTP Server -->
              <div class="setting-group">
                <label class="setting-label">SMTP Server</label>
                <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                  <div class="md:col-span-2">
                    <input
                      type="text"
                      v-model="smtpConfig.host"
                      placeholder="smtp.gmail.com"
                      class="form-input"
                    />
                    <p class="text-xs text-text-muted mt-1">SMTP server hostname</p>
                  </div>
                  <div>
                    <NumberInput
                      v-model="smtpConfig.port"
                      placeholder="587"
                      :min="1"
                      :max="65535"
                    />
                    <p class="text-xs text-text-muted mt-1">Port (587, 465, 25)</p>
                  </div>
                </div>
              </div>

              <!-- Authentication -->
              <div class="setting-group">
                <label class="setting-label">Authentication</label>
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <input
                      type="text"
                      v-model="smtpConfig.username"
                      placeholder="your-email@gmail.com"
                      class="form-input"
                    />
                    <p class="text-xs text-text-muted mt-1">Username/Email</p>
                  </div>
                  <div>
                    <input
                      type="password"
                      v-model="smtpConfig.password"
                      placeholder="••••••••••••••••"
                      class="form-input"
                    />
                    <p class="text-xs text-text-muted mt-1">Password/App Password</p>
                  </div>
                </div>
              </div>

              <!-- Encryption -->
              <div class="setting-group">
                <label class="setting-label">Encryption</label>
                <div class="w-40">
                  <ThemedSelect
                    v-model="smtpConfig.encryption"
                    :options="encryptionOptions"
                    placeholder="Select encryption"
                  />
                </div>
                <p class="text-xs text-text-muted mt-1">Connection encryption method</p>
              </div>

              <!-- From Address -->
              <div class="setting-group">
                <label class="setting-label">From Address</label>
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <input
                      type="email"
                      v-model="smtpConfig.fromEmail"
                      placeholder="noreply@privycs.com"
                      class="form-input"
                    />
                    <p class="text-xs text-text-muted mt-1">From email address</p>
                  </div>
                  <div>
                    <input
                      type="text"
                      v-model="smtpConfig.fromName"
                      placeholder="Privycs System"
                      class="form-input"
                    />
                    <p class="text-xs text-text-muted mt-1">From display name</p>
                  </div>
                </div>
              </div>

              <!-- Status Message -->
              <div v-if="smtpMessage" class="setting-group">
                <div
                  :class="[
                    'p-4 rounded-md',
                    smtpMessageType === 'success'
                      ? 'bg-success-50 dark:bg-success-900/20 text-success-800 dark:text-success-200 border border-success-200 dark:border-success-800'
                      : 'bg-danger-50 dark:bg-danger-900/20 text-danger-800 dark:text-danger-200 border border-danger-200 dark:border-danger-800'
                  ]"
                >
                  {{ smtpMessage }}
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="setting-group">
                <div class="flex space-x-3">
                  <button
                    @click="testSmtpConfiguration"
                    :disabled="smtpTestLoading || !smtpConfig.host || !smtpConfig.username"
                    class="btn btn-secondary"
                    :class="{ 'opacity-50 cursor-not-allowed': smtpTestLoading || !smtpConfig.host || !smtpConfig.username }"
                  >
                    <svg
                      v-if="smtpTestLoading"
                      class="animate-spin -ml-1 mr-2 h-4 w-4"
                      xmlns="http://www.w3.org/2000/svg"
                      fill="none"
                      viewBox="0 0 24 24"
                    >
                      <circle
                        class="opacity-25"
                        cx="12"
                        cy="12"
                        r="10"
                        stroke="currentColor"
                        stroke-width="4"
                      ></circle>
                      <path
                        class="opacity-75"
                        fill="currentColor"
                        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                      ></path>
                    </svg>
                    {{ smtpTestLoading ? 'Testing...' : 'Test Configuration' }}
                  </button>
                  <button
                    @click="saveSmtpConfiguration"
                    :disabled="smtpLoading"
                    class="btn btn-primary"
                    :class="{ 'opacity-50 cursor-not-allowed': smtpLoading }"
                  >
                    <svg
                      v-if="smtpLoading"
                      class="animate-spin -ml-1 mr-2 h-4 w-4 text-white"
                      xmlns="http://www.w3.org/2000/svg"
                      fill="none"
                      viewBox="0 0 24 24"
                    >
                      <circle
                        class="opacity-25"
                        cx="12"
                        cy="12"
                        r="10"
                        stroke="currentColor"
                        stroke-width="4"
                      ></circle>
                      <path
                        class="opacity-75"
                        fill="currentColor"
                        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                      ></path>
                    </svg>
                    {{ smtpLoading ? 'Saving...' : 'Save Configuration' }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Notification Settings -->
        <div v-if="activeTab === 'notifications'" class="card">
          <div class="card-header">
            <h2 class="card-title">Notification Settings</h2>
          </div>
          <div class="card-content space-y-6">
            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Email Notifications</label>
                  <p class="text-sm text-text-muted">Receive notifications via email</p>
                </div>
                <input type="checkbox" checked class="toggle" />
              </div>
            </div>

            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Security Alerts</label>
                  <p class="text-sm text-text-muted">Get notified about security events</p>
                </div>
                <input type="checkbox" checked class="toggle" />
              </div>
            </div>

            <div class="setting-group">
              <div class="flex items-center justify-between">
                <div>
                  <label class="setting-label">Server Status Updates</label>
                  <p class="text-sm text-text-muted">Notifications about server status changes</p>
                </div>
                <input type="checkbox" class="toggle" />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import {
  Cog6ToothIcon,
  UserIcon,
  ShieldCheckIcon,
  BellIcon,
  MoonIcon,
  SunIcon,
  LockClosedIcon,
  EnvelopeIcon
} from '@heroicons/vue/24/outline'
import SSLConfiguration from './settings/SSLConfiguration.vue'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { reactive, onMounted } from 'vue'
import { apiRequest } from '@/config/api'

// Select options
const languageOptions = [
  { value: 'en', label: 'English' },
  { value: 'de', label: 'Deutsch' },
  { value: 'fr', label: 'Francais' }
]

const timezoneOptions = [
  { value: 'UTC', label: 'UTC' },
  { value: 'Europe/Berlin', label: 'Europe/Berlin' },
  { value: 'America/New_York', label: 'America/New_York' }
]

const sessionTimeoutOptions = [
  { value: '30', label: '30 minutes' },
  { value: '60', label: '1 hour' },
  { value: '240', label: '4 hours' },
  { value: 'never', label: 'Never' }
]

const encryptionOptions = [
  { value: 'TLS', label: 'TLS' },
  { value: 'SSL', label: 'SSL' },
  { value: 'NONE', label: 'None' }
]

const authStore = useAuthStore()
const { isDark, toggleTheme } = useTheme()

const user = authStore.user
const activeTab = ref('general')

// SMTP Configuration
const smtpConfig = reactive({
  enabled: false,
  host: '',
  port: 587,
  username: '',
  password: '',
  encryption: 'TLS',
  fromEmail: '',
  fromName: ''
})

const smtpLoading = ref(false)
const smtpTestLoading = ref(false)
const smtpMessage = ref('')
const smtpMessageType = ref('')

// Load SMTP configuration on mount
onMounted(async () => {
  await loadSmtpConfiguration()
})

// SMTP Configuration Methods
const loadSmtpConfiguration = async () => {
  try {
    const response = await apiRequest('/api/v1/email/config')
    if (response.success && response.config) {
      Object.assign(smtpConfig, response.config)
    }
  } catch (error) {
    console.error('Failed to load SMTP configuration:', error)
  }
}

const saveSmtpConfiguration = async () => {
  smtpLoading.value = true
  smtpMessage.value = ''

  try {
    const response = await apiRequest('/api/v1/email/config', {
      method: 'POST',
      data: smtpConfig
    })
    if (response.success) {
      smtpMessage.value = 'SMTP configuration saved successfully'
      smtpMessageType.value = 'success'
    } else {
      throw new Error(response.message || 'Failed to save configuration')
    }
  } catch (error) {
    smtpMessage.value = error.message || 'Failed to save SMTP configuration'
    smtpMessageType.value = 'error'
  } finally {
    smtpLoading.value = false
    setTimeout(() => {
      smtpMessage.value = ''
    }, 5000)
  }
}

const testSmtpConfiguration = async () => {
  smtpTestLoading.value = true
  smtpMessage.value = ''

  try {
    const response = await apiRequest('/api/v1/email/test', {
      method: 'POST',
      data: smtpConfig
    })
    if (response.success) {
      smtpMessage.value = 'Test email sent successfully! Check your inbox.'
      smtpMessageType.value = 'success'
    } else {
      throw new Error(response.message || 'Test failed')
    }
  } catch (error) {
    smtpMessage.value = error.message || 'SMTP test failed'
    smtpMessageType.value = 'error'
  } finally {
    smtpTestLoading.value = false
    setTimeout(() => {
      smtpMessage.value = ''
    }, 5000)
  }
}

const settingsTabs = [
  {
    id: 'general',
    name: 'General',
    icon: Cog6ToothIcon
  },
  {
    id: 'account',
    name: 'Account',
    icon: UserIcon
  },
  {
    id: 'security',
    name: 'Security',
    icon: ShieldCheckIcon
  },
  {
    id: 'ssl',
    name: 'SSL Configuration',
    icon: LockClosedIcon
  },
  {
    id: 'email',
    name: 'Email Settings',
    icon: EnvelopeIcon
  },
  {
    id: 'notifications',
    name: 'Notifications',
    icon: BellIcon
  }
]
</script>

<style scoped>
.setting-group {
  @apply border-b border-border pb-6 last:border-b-0 last:pb-0;
}

.setting-label {
  @apply block text-sm font-medium text-text mb-1;
}

.form-input {
  @apply block w-full px-3 py-2 border border-border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 bg-background text-text;
}

.form-select {
  @apply block px-3 py-2 border border-border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 bg-background text-text;
}

.toggle {
  @apply form-checkbox h-5 w-5 text-primary-600 rounded border-border focus:ring-primary-500;
}
</style>
