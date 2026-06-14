<template>
  <div v-if="open" class="fixed inset-0 z-50 overflow-y-auto" role="dialog">
    <div class="fixed inset-0 bg-overlay" @click="$emit('close')"></div>
    <div class="flex min-h-full items-center justify-center p-4">
      <div class="relative w-full max-w-2xl transform rounded-lg bg-surface shadow-xl border border-border">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border">
          <h3 class="text-lg font-semibold text-text">Agent Installation Command</h3>
          <p class="mt-1 text-sm text-text-secondary">
            Token: <span class="font-medium text-text">{{ token?.label }}</span>
          </p>
          <p v-if="token" class="text-xs text-text-tertiary mt-1">
            Expires: {{ formatExpiry(token.expires_at) }}
          </p>
        </div>

        <!-- Content -->
        <div class="px-6 py-4 space-y-4">
          <!-- One-liner -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">One-liner Install:</label>
            <div class="relative">
              <pre class="bg-surface-tertiary border border-border rounded-lg p-4 text-sm text-text font-mono overflow-x-auto whitespace-pre-wrap break-all">{{ installCommand }}</pre>
              <button
                @click="copyToClipboard(installCommand)"
                class="absolute top-2 right-2 px-3 py-1 text-xs font-medium text-primary-600 bg-primary-50 dark:bg-primary-900/20 rounded-md hover:bg-[rgba(0,205,171,0.12)] hover:bg-[rgba(0,205,171,0.12)] transition-colors"
              >
                {{ copied ? 'Copied' : 'Copy' }}
              </button>
            </div>
          </div>

          <!-- Manual setup (collapsible) -->
          <div>
            <button
              @click="showManual = !showManual"
              class="flex items-center space-x-2 text-sm text-text-secondary hover:text-text transition-colors"
            >
              <svg :class="['h-4 w-4 transition-transform', showManual ? 'rotate-90' : '']" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
              </svg>
              <span>Or manual setup</span>
            </button>

            <div v-if="showManual" class="mt-3 space-y-3 pl-6">
              <div>
                <p class="text-sm font-medium text-text">1. Download agent binary</p>
                <p class="text-xs text-text-secondary mt-1">Place at /opt/privycs/bin/privycs-agent</p>
              </div>
              <div>
                <p class="text-sm font-medium text-text">2. Write /etc/privycs/privycs.json:</p>
                <pre class="mt-1 bg-surface-tertiary border border-border rounded-lg p-3 text-xs text-text font-mono overflow-x-auto">{{ manualConfig }}</pre>
              </div>
              <div>
                <p class="text-sm font-medium text-text">3. Enable and start:</p>
                <pre class="mt-1 bg-surface-tertiary border border-border rounded-lg p-3 text-xs text-text font-mono">systemctl enable --now privycs-agent</pre>
              </div>
            </div>
          </div>
        </div>

        <!-- Footer -->
        <div class="px-6 py-4 border-t border-border flex justify-end">
          <button
            @click="$emit('close')"
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 transition-colors"
          >
            Done
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  token: { type: Object, default: null }
})

defineEmits(['close'])
const { addToast } = useToast()
const copied = ref(false)
const showManual = ref(false)

const gatewayBaseUrl = computed(() => {
  const protocol = window.location.protocol
  const host = window.location.hostname
  return `${protocol}//${host}`
})

const wsUrl = computed(() => {
  const wsProtocol = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const host = window.location.hostname
  return `${wsProtocol}://${host}/ws/agent`
})

const installCommand = computed(() => {
  if (!props.token) return ''
  return `curl -fsSL ${gatewayBaseUrl.value}/api/v1/admin/enrollment-tokens/${props.token.id}/install-script | sudo bash`
})

const manualConfig = computed(() => {
  if (!props.token) return ''
  return JSON.stringify({
    agent: {
      enrollment_token: props.token.token,
      gateway_url: wsUrl.value
    }
  }, null, 2)
})

const formatExpiry = (dateStr) => {
  if (!dateStr) return 'Unknown'
  const date = new Date(dateStr)
  const now = new Date()
  const diff = date.getTime() - now.getTime()
  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(hours / 24)

  if (diff <= 0) return 'Expired'
  if (days > 0) return `${days}d ${hours % 24}h remaining`
  return `${hours}h remaining`
}

const copyToClipboard = async (text) => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      // HTTP fallback
      const textarea = document.createElement('textarea')
      textarea.value = text
      textarea.style.position = 'fixed'
      textarea.style.left = '-9999px'
      document.body.appendChild(textarea)
      textarea.select()
      document.execCommand('copy')
      document.body.removeChild(textarea)
    }
    copied.value = true
    addToast('Copied to clipboard', 'success')
    setTimeout(() => { copied.value = false }, 2000)
  } catch (err) {
    addToast('Failed to copy to clipboard', 'error')
  }
}
</script>
