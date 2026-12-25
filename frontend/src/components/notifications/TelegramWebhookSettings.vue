<template>
  <div class="set-scope space-y-6">
    <div v-if="loadError" class="scard">
      <div class="scard-b flex items-center gap-3">
        <span class="txt" style="color:var(--danger-fg)">The Telegram and webhook settings could not be loaded: {{ loadError }}</span>
        <button class="btn btn-ghost btn-sm" @click="loadConfigs">Try again</button>
      </div>
    </div>
    <!-- Telegram Configuration -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><PaperAirplaneIcon class="h-5 w-5" /></span>
        <div><b>Telegram Notifications</b><div class="sub">Receive alerts via Telegram bot</div></div>
        <span class="st" :class="{ active: telegram.enabled }">{{ telegram.enabled ? 'ENABLED' : 'OFF' }}</span>
        <div style="margin-left:12px">
          <AppSwitch v-model="telegram.enabled" :disabled="!loaded" size="md" @update:model-value="saveTelegram()" />
        </div>
      </div>
      <div v-if="telegram.enabled" class="scard-b">
        <div class="space-y-6">
          <div class="sgrid2">
            <div>
              <label class="fl">Bot Token</label>
              <p class="fh" style="margin-top:0;margin-bottom:8px">Create a bot via @BotFather on Telegram and paste the token here</p>
              <div class="flex gap-2">
                <input v-model="telegram.bot_token" type="password" placeholder="123456:ABC-DEF..."
                  class="inp mono" />
                <button @click="validateBot" :disabled="!telegram.bot_token || validating"
                  class="btn btn-ghost btn-sm whitespace-nowrap">
                  {{ validating ? 'Validating...' : 'Validate' }}
                </button>
              </div>
              <p v-if="botUsername" class="mt-1 text-xs text-success-600">Bot: @{{ botUsername }}</p>
            </div>
            <div>
              <label class="fl">Chat ID</label>
              <p class="fh" style="margin-top:0;margin-bottom:8px">Send /start to your bot, then use @userinfobot to find your Chat ID</p>
              <input v-model="telegram.chat_id" type="text" placeholder="123456789"
                class="inp mono" />
            </div>
          </div>
          <div>
            <h3 class="ttl" style="margin-bottom:14px">Notification Categories</h3>
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <AppSwitch
                v-for="cat in categories" :key="cat.key"
                v-model="telegram.notifications[cat.key]"
                @update:model-value="saveTelegram"
                :label="cat.label"
              />
            </div>
          </div>
          <div class="btnbar" style="border-top:1px solid var(--line);padding-top:16px">
            <button @click="testTelegram" :disabled="testing" class="btn btn-ghost btn-sm">
              {{ testing ? 'Sending...' : 'Send Test Message' }}
            </button>
            <span class="sp"></span>
            <button @click="saveTelegram" :disabled="saving" class="btn btn-primary btn-sm">
              {{ saving ? 'Saving...' : 'Save' }}
            </button>
          </div>
          <p v-if="telegramStatus" class="text-sm" :class="telegramStatus.ok ? 'text-success-600' : 'text-danger-600'">{{ telegramStatus.msg }}</p>
        </div>
      </div>
    </div>

    <!-- Webhook Configuration -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><LinkIcon class="h-5 w-5" /></span>
        <div><b>Webhook Notifications</b><div class="sub">Send events to any HTTP endpoint (Slack, Discord, custom)</div></div>
        <span class="st" :class="{ active: webhook.enabled }">{{ webhook.enabled ? 'ENABLED' : 'OFF' }}</span>
        <div style="margin-left:12px">
          <AppSwitch v-model="webhook.enabled" :disabled="!loaded" size="md" @update:model-value="saveWebhook()" />
        </div>
      </div>
      <div v-if="webhook.enabled" class="scard-b">
        <div class="space-y-6">
          <div>
            <label class="fl">Webhook URL</label>
            <input v-model="webhook.url" type="url" placeholder="https://hooks.slack.com/services/... or https://example.com/webhook"
              class="inp mono" />
          </div>
          <div>
            <label class="fl">HMAC Secret (optional)</label>
            <p class="fh" style="margin-top:0;margin-bottom:8px">Signs payload with X-Privycs-Signature-256 header (sha256=...)</p>
            <input v-model="webhook.secret" type="password" placeholder="Leave empty to keep current"
              class="inp mono" />
            <p v-if="webhook.has_secret" class="mt-1 text-xs text-success-600">HMAC secret configured</p>
          </div>
          <div>
            <h3 class="ttl" style="margin-bottom:14px">Notification Categories</h3>
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <AppSwitch
                v-for="cat in categories" :key="cat.key"
                v-model="webhook.notifications[cat.key]"
                @update:model-value="saveWebhook"
                :label="cat.label"
              />
            </div>
          </div>
          <div class="btnbar" style="border-top:1px solid var(--line);padding-top:16px">
            <button @click="testWebhook" :disabled="testing" class="btn btn-ghost btn-sm">
              {{ testing ? 'Sending...' : 'Send Test Webhook' }}
            </button>
            <span class="sp"></span>
            <button @click="saveWebhook" :disabled="saving" class="btn btn-primary btn-sm">
              {{ saving ? 'Saving...' : 'Save' }}
            </button>
          </div>
          <p v-if="webhookStatus" class="text-sm" :class="webhookStatus.ok ? 'text-success-600' : 'text-danger-600'">{{ webhookStatus.msg }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, reactive, onMounted } from 'vue'
import { PaperAirplaneIcon, LinkIcon } from '@heroicons/vue/24/outline'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'

// Saving is possible only once the stored settings are here; the empty
// defaults would replace them.
const loaded = ref(false)
const loadError = ref('')
const saving = ref(false)
const testing = ref(false)
const validating = ref(false)
const botUsername = ref('')
const telegramStatus = ref(null)
const webhookStatus = ref(null)

const categories = [
  { key: 'security_alerts', label: tr('Security Alerts') },
  { key: 'server_status', label: tr('Server Status') },
  { key: 'vpn_changes', label: tr('VPN Changes') },
  { key: 'peer_status', label: tr('Peer Connect/Disconnect') },
  { key: 'maintenance', label: tr('Maintenance') },
  { key: 'health_alerts', label: tr('Health Alerts') },
  { key: 'certificate_expiry', label: tr('Certificate Expiry') },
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
      apiRequest('/api/v1/user/notifications/telegram'),
      apiRequest('/api/v1/user/notifications/webhook')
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
    loaded.value = true
    loadError.value = ''
  } catch (e) { loadError.value = apiErrorText(e) }
}

async function validateBot() {
  validating.value = true; telegramStatus.value = null
  try {
    const d = await apiRequest('/api/v1/user/notifications/telegram/validate', { method: 'POST', data: { bot_token: telegram.bot_token } })
    if (d.success) botUsername.value = d.bot_username
    else telegramStatus.value = { ok: false, msg: d.error || tr('Invalid token') }
  } catch (e) { telegramStatus.value = { ok: false, msg: apiErrorText(e) } }
  finally { validating.value = false }
}

async function saveTelegram() {
  saving.value = true; telegramStatus.value = null
  try {
    await apiRequest('/api/v1/user/notifications/telegram', { method: 'PUT', data: telegram })
    telegramStatus.value = { ok: true, msg: tr('Saved') }
  } catch (e) { telegramStatus.value = { ok: false, msg: apiErrorText(e) } }
  finally { saving.value = false }
}

async function testTelegram() {
  testing.value = true; telegramStatus.value = null
  try {
    const d = await apiRequest('/api/v1/user/notifications/telegram/test', { method: 'POST' })
    telegramStatus.value = { ok: d.success, msg: d.success ? tr('Test sent') : (d.error || tr('Failed')) }
  } catch (e) { telegramStatus.value = { ok: false, msg: apiErrorText(e) } }
  finally { testing.value = false }
}

async function saveWebhook() {
  saving.value = true; webhookStatus.value = null
  try {
    await apiRequest('/api/v1/user/notifications/webhook', { method: 'PUT', data: webhook })
    webhookStatus.value = { ok: true, msg: tr('Saved') }
  } catch (e) { webhookStatus.value = { ok: false, msg: apiErrorText(e) } }
  finally { saving.value = false }
}

async function testWebhook() {
  testing.value = true; webhookStatus.value = null
  try {
    const d = await apiRequest('/api/v1/user/notifications/webhook/test', { method: 'POST' })
    webhookStatus.value = { ok: d.success, msg: d.success ? tr('Test sent') : (d.error || tr('Failed')) }
  } catch (e) { webhookStatus.value = { ok: false, msg: apiErrorText(e) } }
  finally { testing.value = false }
}

onMounted(loadConfigs)
</script>
