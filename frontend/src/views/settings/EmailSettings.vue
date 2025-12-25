<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Email & SMTP Configuration</h2>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
        Configure SMTP settings for system notifications and email delivery
      </p>
    </div>

    <div class="space-y-6">
      <!-- Enable Email -->
      <div class="flex items-center justify-between py-4 border-b border-gray-200 dark:border-gray-700">
        <div>
          <label class="block text-sm font-medium text-gray-900 dark:text-white">Enable Email Notifications</label>
          <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">Send system notifications via email</p>
        </div>
        <label class="relative inline-flex items-center cursor-pointer">
          <input
            type="checkbox"
            v-model="config.enabled"
            class="sr-only peer"
          />
          <div class="w-11 h-6 bg-gray-200 dark:bg-gray-700 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-info-300 dark:peer-focus:ring-info-800 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-info-600"></div>
        </label>
      </div>

      <div v-if="config.enabled" class="space-y-6">
        <!-- SMTP Server -->
        <div>
          <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">SMTP Server</label>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div class="md:col-span-2">
              <input
                type="text"
                v-model="config.host"
                placeholder="smtp.gmail.com"
                class="w-full rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">SMTP server hostname</p>
            </div>
            <div>
              <input
                type="number"
                v-model="config.port"
                placeholder="587"
                class="w-full rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Port (587, 465, 25)</p>
            </div>
          </div>
        </div>

        <!-- Authentication -->
        <div>
          <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">Authentication</label>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <input
                type="text"
                v-model="config.username"
                placeholder="your-email@gmail.com"
                class="w-full rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Username/Email</p>
            </div>
            <div>
              <input
                type="password"
                v-model="config.password"
                placeholder="••••••••••••••••"
                class="w-full rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Password/App Password</p>
            </div>
          </div>
        </div>

        <!-- Encryption -->
        <div>
          <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">Encryption</label>
          <select
            v-model="config.encryption"
            class="w-40 rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500"
          >
            <option value="TLS">TLS</option>
            <option value="SSL">SSL</option>
            <option value="NONE">None</option>
          </select>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Connection encryption method</p>
        </div>

        <!-- From Address -->
        <div>
          <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">From Address</label>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <input
                type="email"
                v-model="config.fromEmail"
                placeholder="noreply@privycs.com"
                class="w-full rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">From email address</p>
            </div>
            <div>
              <input
                type="text"
                v-model="config.fromName"
                placeholder="Privycs System"
                class="w-full rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500"
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">From display name</p>
            </div>
          </div>
        </div>

        <!-- Status Message -->
        <div v-if="message" class="p-4 rounded-lg" :class="[
          messageType === 'success'
            ? 'bg-success-50 dark:bg-success-900/20 text-success-800 dark:text-success-200 border border-success-200 dark:border-success-800'
            : 'bg-error-50 dark:bg-error-900/20 text-error-800 dark:text-error-200 border border-error-200 dark:border-error-800'
        ]">
          {{ message }}
        </div>

        <!-- Action Buttons -->
        <div class="flex items-center space-x-3 pt-4">
          <button
            @click="testConfiguration"
            :disabled="isTesting || !config.enabled"
            class="inline-flex items-center px-4 py-2.5 bg-gray-600 hover:bg-gray-700 text-white text-sm font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-gray-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ArrowPathIcon v-if="isTesting" class="animate-spin -ml-1 mr-2 h-4 w-4" />
            {{ isTesting ? 'Testing...' : 'Test Configuration' }}
          </button>
          <button
            @click="saveConfiguration"
            :disabled="isLoading"
            class="inline-flex items-center px-4 py-2.5 bg-info-600 hover:bg-info-700 text-white text-sm font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ArrowPathIcon v-if="isLoading" class="animate-spin -ml-1 mr-2 h-4 w-4" />
            {{ isLoading ? 'Saving...' : 'Save Configuration' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ArrowPathIcon } from '@heroicons/vue/24/outline'
import { API_ENDPOINTS, apiRequest } from '@/config/api'

const config = reactive({
  enabled: false,
  host: '',
  port: 587,
  username: '',
  password: '',
  encryption: 'TLS',
  fromEmail: '',
  fromName: ''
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
      message.value = 'SMTP test successful! Configuration is working correctly.'
      messageType.value = 'success'
    } else {
      throw new Error(response.message || 'SMTP test failed')
    }
  } catch (error) {
    message.value = error.message || 'Failed to test SMTP configuration'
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
      message.value = 'SMTP configuration saved successfully'
      messageType.value = 'success'
    } else {
      throw new Error(response.message || 'Failed to save configuration')
    }
  } catch (error) {
    message.value = error.message || 'Failed to save SMTP configuration'
    messageType.value = 'error'
  } finally {
    isLoading.value = false
    setTimeout(() => {
      message.value = ''
    }, 5000)
  }
}
</script>
