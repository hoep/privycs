<template>
  <div class="space-y-6">
    <!-- Telegram Configuration -->
    <div class="card">
      <div class="px-6 py-5 border-b border-border">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <PaperAirplaneIcon class="w-5 h-5 text-white" />
            </div>
            <div>
              <h2 class="text-lg font-semibold text-text">Telegram Notifications</h2>
              <p class="text-sm text-text-secondary">Receive alerts via Telegram bot</p>
            </div>
          </div>
          <button @click="telegram.enabled = !telegram.enabled; saveTelegram()" type="button"
            :class="[telegram.enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
            <span :class="[telegram.enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
          </button>
        </div>
      </div>
      <div v-if="telegram.enabled" class="p-6 space-y-4">
        <div>
          <label class="block text-sm font-medium text-text mb-1">Bot Token</label>
          <p class="text-xs text-text-tertiary mb-2">Create a bot via @BotFather on Telegram and paste the token here</p>
          <div class="flex gap-2">
            <input v-model="telegram.bot_token" type="password" placeholder="123456:ABC-DEF..."
              class="flex-1 rounded-lg border-0 py-2.5 px-3 text-sm text-text ring-1 ring-inset ring-border bg-background focus:ring-2 focus:ring-primary-600 font-mono" />
            <button @click="validateBot" :disabled="!telegram.bot_token || validating"
              class="px-3 py-2 text-sm font-medium text-primary-600 border border-primary-300 rounded-lg hover:bg-primary-50 dark:hover:bg-primary-900/20 whitespace-nowrap disabled:opacity-50">
              {{ validating ? 'Validating...' : 'Validate' }}
            </button>
          </div>
          <p v-if="botUsername" class="mt-1 text-xs text-success-600">Bot: @{{ botUsername }}</p>
        </div>
        <div>
          <label class="block text-sm font-medium text-text mb-1">Chat ID</label>
          <p class="text-xs text-text-tertiary mb-2">Send /start to your bot, then use @userinfobot to find your Chat ID</p>
          <input v-model="telegram.chat_id" type="text" placeholder="123456789"
            class="w-full max-w-xs rounded-lg border-0 py-2.5 px-3 text-sm text-text ring-1 ring-inset ring-border bg-background focus:ring-2 focus:ring-primary-600 font-mono" />
        </div>
        <div>
          <h3 class="text-sm font-medium text-text mb-3">Notification Categories</h3>
          <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
            <label v-for="cat in categories" :key="cat.key" class="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="telegram.notifications[cat.key]" @change="saveTelegram"
                class="rounded border-border text-primary-600 focus:ring-primary-500" />
              <span class="text-sm text-text">{{ cat.label }}</span>
            </label>
          </div>
        </div>
        <div class="flex gap-3">
          <button @click="saveTelegram" :disabled="saving" class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50">
            {{ saving ? 'Saving...' : 'Save' }}
          </button>
          <button @click="testTelegram" :disabled="testing" class="px-4 py-2 text-sm font-medium text-text border border-border rounded-lg hover:bg-surface-hover disabled:opacity-50">
            {{ testing ? 'Sending...' : 'Send Test Message' }}
          </button>
        </div>
        <p v-if="telegramStatus" class="text-sm" :class="telegramStatus.ok ? 'text-success-600' : 'text-danger-600'">{{ telegramStatus.msg }}</p>
      </div>
    </div>

    <!-- Webhook Configuration -->
    <div class="card">
      <div class="px-6 py-5 border-b border-border">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <LinkIcon class="w-5 h-5 text-white" />
            </div>
            <div>
              <h2 class="text-lg font-semibold text-text">Webhook Notifications</h2>
              <p class="text-sm text-text-secondary">Send events to any HTTP endpoint (Slack, Discord, custom)</p>
            </div>
          </div>
          <button @click="webhook.enabled = !webhook.enabled; saveWebhook()" type="button"
            :class="[webhook.enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
            <span :class="[webhook.enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
          </button>
        </div>
      </div>
      <div v-if="webhook.enabled" class="p-6 space-y-4">
        <div>
          <label class="block text-sm font-medium text-text mb-1">Webhook URL</label>
          <input v-model="webhook.url" type="url" placeholder="https://hooks.slack.com/services/... or https://example.com/webhook"
            class="w-full rounded-lg border-0 py-2.5 px-3 text-sm text-text ring-1 ring-inset ring-border bg-background focus:ring-2 focus:ring-primary-600 font-mono" />
        </div>
        <div>
          <label class="block text-sm font-medium text-text mb-1">HMAC Secret (optional)</label>
          <p class="text-xs text-text-tertiary mb-2">Signs payload with X-Privycs-Signature-256 header (sha256=...)</p>
          <input v-model="webhook.secret" type="password" placeholder="Leave empty to keep current"
            class="w-full max-w-md rounded-lg border-0 py-2.5 px-3 text-sm text-text ring-1 ring-inset ring-border bg-background focus:ring-2 focus:ring-primary-600 font-mono" />
          <p v-if="webhook.has_secret" class="mt-1 text-xs text-success-600">HMAC secret configured</p>
        </div>
        <div>
          <h3 class="text-sm font-medium text-text mb-3">Notification Categories</h3>
          <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
            <label v-for="cat in categories" :key="cat.key" class="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" v-model="webhook.notifications[cat.key]" @change="saveWebhook"
                class="rounded border-border text-primary-600 focus:ring-primary-500" />
              <span class="text-sm text-text">{{ cat.label }}</span>
            </label>
          </div>
        </div>
        <div class="flex gap-3">
          <button @click="saveWebhook" :disabled="saving" class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50">
            {{ saving ? 'Saving...' : 'Save' }}
          </button>
          <button @click="testWebhook" :disabled="testing" class="px-4 py-2 text-sm font-medium text-text border border-border rounded-lg hover:bg-surface-hover disabled:opacity-50">
            {{ testing ? 'Sending...' : 'Send Test Webhook' }}
          </button>
        </div>
        <p v-if="webhookStatus" class="text-sm" :class="webhookStatus.ok ? 'text-success-600' : 'text-danger-600'">{{ webhookStatus.msg }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { PaperAirplaneIcon, LinkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

const saving = ref(false)
const testing = ref(false)
const validating = ref(false)
const botUsername = ref('')
const telegramStatus = ref(null)
const webhookStatus = ref(null)

const categories = [
  { key: 'security_alerts', label: 'Security Alerts' },
  { key: 'server_status', label: 'Server Status' },
  { key: 'vpn_changes', label: 'VPN Changes' },
  { key: 'maintenance', label: 'Maintenance' },
  { key: 'health_alerts', label: 'Health Alerts' },
  { key: 'certificate_expiry', label: 'Certificate Expiry' },
]

const telegram = reactive({
  enabled: false, bot_token: '', chat_id: '',
  notifications: { security_alerts: true, server_status: true, vpn_changes: false, maintenance: true, health_alerts: true, certificate_expiry: true },
})

const webhook = reactive({
  enabled: false, url: '', secret: '', has_secret: false,
  notifications: { security_alerts: true, server_status: true, vpn_changes: false, maintenance: true, health_alerts: true, certificate_expiry: true },
})

async function loadConfigs() {
  try {
    const [tg, wh] = await Promise.all([
      apiRequest('/api/v1/user/notifications/telegram').catch(() => ({ config: {} })),
      apiRequest('/api/v1/user/notifications/webhook').catch(() => ({ config: {} }))
    ])
    if (tg.config) {
      telegram.enabled = tg.config.enabled || false
      telegram.chat_id = tg.config.chat_id || ''
      if (tg.config.notifications) Object.assign(telegram.notifications, tg.config.notifications)
    }
    if (wh.config) {
      webhook.enabled = wh.config.enabled || false
      webhook.url = wh.config.url || ''
      webhook.has_secret = wh.config.has_secret || false
      if (wh.config.notifications) Object.assign(webhook.notifications, wh.config.notifications)
    }
  } catch { /* ignore */ }
}

async function validateBot() {
  validating.value = true; telegramStatus.value = null
  try {
    const d = await apiRequest('/api/v1/user/notifications/telegram/validate', { method: 'POST', data: { bot_token: telegram.bot_token } })
    if (d.success) botUsername.value = d.bot_username
    else telegramStatus.value = { ok: false, msg: d.error || 'Invalid token' }
  } catch (e) { telegramStatus.value = { ok: false, msg: e.message } }
  finally { validating.value = false }
}

async function saveTelegram() {
  saving.value = true; telegramStatus.value = null
  try {
    await apiRequest('/api/v1/user/notifications/telegram', { method: 'PUT', data: telegram })
    telegramStatus.value = { ok: true, msg: 'Saved' }
  } catch (e) { telegramStatus.value = { ok: false, msg: e.message } }
  finally { saving.value = false }
}

async function testTelegram() {
  testing.value = true; telegramStatus.value = null
  try {
    const d = await apiRequest('/api/v1/user/notifications/telegram/test', { method: 'POST' })
    telegramStatus.value = { ok: d.success, msg: d.success ? 'Test sent' : (d.error || 'Failed') }
  } catch (e) { telegramStatus.value = { ok: false, msg: e.message } }
  finally { testing.value = false }
}

async function saveWebhook() {
  saving.value = true; webhookStatus.value = null
  try {
    await apiRequest('/api/v1/user/notifications/webhook', { method: 'PUT', data: webhook })
    webhookStatus.value = { ok: true, msg: 'Saved' }
  } catch (e) { webhookStatus.value = { ok: false, msg: e.message } }
  finally { saving.value = false }
}

async function testWebhook() {
  testing.value = true; webhookStatus.value = null
  try {
    const d = await apiRequest('/api/v1/user/notifications/webhook/test', { method: 'POST' })
    webhookStatus.value = { ok: d.success, msg: d.success ? 'Test sent' : (d.error || 'Failed') }
  } catch (e) { webhookStatus.value = { ok: false, msg: e.message } }
  finally { testing.value = false }
}

onMounted(loadConfigs)
</script>
