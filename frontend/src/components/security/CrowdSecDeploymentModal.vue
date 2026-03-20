<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-screen items-center justify-center p-4">
      <div class="fixed inset-0 bg-black bg-opacity-50" @click="closeIfNotRunning"></div>
      <div class="relative card rounded-xl shadow-xl w-full max-w-lg">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <ShieldCheckIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <h3 class="text-lg font-semibold text-text">Deploy CrowdSec</h3>
              <p class="text-xs text-text-secondary">Community-powered IPS with real-time threat blocking</p>
            </div>
          </div>
          <button v-if="!isRunning" @click="close" class="text-text-secondary hover:text-text transition-colors">
            <XMarkIcon class="h-5 w-5" />
          </button>
        </div>

        <!-- Configuration Phase -->
        <div v-if="phase === 'config'" class="p-6 space-y-4">
          <!-- IPSet Mode Toggle -->
          <div class="flex items-center justify-between p-4 bg-surface-secondary rounded-lg">
            <div>
              <p class="text-sm font-medium text-text">IPSet Mode</p>
              <p class="text-xs text-text-secondary">Use ipset for efficient IP blocking (recommended)</p>
            </div>
            <button @click="configureIPSet = !configureIPSet" :class="[
              'relative inline-flex h-6 w-11 items-center rounded-full transition-colors',
              configureIPSet ? 'bg-primary-600' : 'bg-surface-tertiary'
            ]">
              <span :class="[
                'inline-block h-4 w-4 transform rounded-full bg-white transition-transform',
                configureIPSet ? 'translate-x-6' : 'translate-x-1'
              ]" />
            </button>
          </div>

          <!-- Auto-Start Toggle -->
          <div class="flex items-center justify-between p-4 bg-surface-secondary rounded-lg">
            <div>
              <p class="text-sm font-medium text-text">Start Service</p>
              <p class="text-xs text-text-secondary">Automatically start CrowdSec after installation</p>
            </div>
            <button @click="startService = !startService" :class="[
              'relative inline-flex h-6 w-11 items-center rounded-full transition-colors',
              startService ? 'bg-primary-600' : 'bg-surface-tertiary'
            ]">
              <span :class="[
                'inline-block h-4 w-4 transform rounded-full bg-white transition-transform',
                startService ? 'translate-x-6' : 'translate-x-1'
              ]" />
            </button>
          </div>

          <!-- Collections Info -->
          <div class="p-4 bg-info-50 dark:bg-info-900/10 border border-info-200 dark:border-info-800 rounded-lg">
            <p class="text-sm font-medium text-info-700 dark:text-info-300">Collections to install:</p>
            <ul class="mt-1 text-xs text-info-600 dark:text-info-400 space-y-0.5">
              <li>crowdsecurity/linux -- Linux system log parsing</li>
              <li>crowdsecurity/sshd -- SSH brute-force detection</li>
              <li>crowdsecurity/iptables -- Firewall log analysis</li>
              <li>crowdsecurity/base-http-scenarios -- HTTP attack detection</li>
            </ul>
          </div>

          <!-- Start Button -->
          <div class="flex justify-end space-x-3 pt-2">
            <button @click="close"
              class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">
              Cancel
            </button>
            <button @click="startDeploy"
              class="px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
              Start Deployment
            </button>
          </div>
        </div>

        <!-- Progress Phase -->
        <div v-else-if="phase === 'progress'" class="p-6 space-y-4">
          <!-- Progress Bar -->
          <div>
            <div class="flex items-center justify-between mb-1">
              <span class="text-sm font-medium text-text">{{ progressLabel }}</span>
              <span class="text-sm text-text-secondary tabular-nums">{{ progress }}%</span>
            </div>
            <div class="h-2.5 bg-surface-tertiary rounded-full overflow-hidden">
              <div class="h-full rounded-full transition-all duration-300"
                :class="installStatus === 'error' ? 'bg-error-500' : 'bg-primary-600'"
                :style="{ width: progress + '%' }"></div>
            </div>
          </div>

          <!-- Installation Steps -->
          <div class="space-y-2">
            <div v-for="step in installationSteps" :key="step.id"
              class="flex items-center space-x-3 py-1.5">
              <!-- Step Icon -->
              <CheckCircleIcon v-if="step.status === 'success'" class="h-5 w-5 text-success-500 flex-shrink-0" />
              <ArrowPathIcon v-else-if="step.status === 'in_progress'" class="h-5 w-5 text-primary-500 animate-spin flex-shrink-0" />
              <ExclamationCircleIcon v-else-if="step.status === 'error'" class="h-5 w-5 text-error-500 flex-shrink-0" />
              <div v-else class="h-5 w-5 rounded-full border-2 border-border flex-shrink-0"></div>
              <!-- Step Info -->
              <div class="flex-1 min-w-0">
                <p :class="[
                  'text-sm font-medium truncate',
                  step.status === 'in_progress' ? 'text-text' :
                  step.status === 'success' ? 'text-success-600 dark:text-success-400' :
                  step.status === 'error' ? 'text-error-600 dark:text-error-400' :
                  'text-text-tertiary'
                ]">{{ step.name }}</p>
                <p v-if="step.message" class="text-xs text-text-secondary truncate">{{ step.message }}</p>
              </div>
            </div>
          </div>

          <!-- Log Output -->
          <div class="mt-3">
            <p class="text-xs font-medium text-text-secondary mb-1">Installation Log</p>
            <pre ref="logContainer"
              class="bg-surface-secondary text-xs text-text-secondary p-3 rounded-lg max-h-40 overflow-y-auto font-mono whitespace-pre-wrap">{{ logOutput || 'Waiting for progress...' }}</pre>
          </div>

          <!-- Completion -->
          <div v-if="isCompleted" class="flex justify-end pt-2">
            <button @click="close"
              :class="[
                'px-4 py-2 rounded-lg text-sm font-medium transition-colors',
                installStatus === 'error'
                  ? 'bg-error-600 text-white hover:bg-error-700'
                  : 'bg-success-600 text-white hover:bg-success-700'
              ]">
              {{ installStatus === 'error' ? 'Close' : 'Done' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, watch } from 'vue'
import {
  ShieldCheckIcon,
  XMarkIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

const props = defineProps<{
  isOpen: boolean
  serverId: string
}>()

const emit = defineEmits(['close', 'deployed'])

const phase = ref<'config' | 'progress'>('config')
const configureIPSet = ref(true)
const startService = ref(true)
const progress = ref(0)
const progressLabel = ref('Starting deployment...')
const logOutput = ref('')
const installStatus = ref('')
const isCompleted = ref(false)
const isRunning = ref(false)
const logContainer = ref<HTMLElement | null>(null)

const installationSteps = ref([
  { id: 'check', name: 'System Requirements', status: 'pending', message: '' },
  { id: 'packages', name: 'Package Installation', status: 'pending', message: '' },
  { id: 'bouncer', name: 'Firewall Bouncer', status: 'pending', message: '' },
  { id: 'config', name: 'Configuration', status: 'pending', message: '' },
  { id: 'collections', name: 'Hub Collections', status: 'pending', message: '' },
  { id: 'service', name: 'Service Setup', status: 'pending', message: '' },
  { id: 'verify', name: 'Verification', status: 'pending', message: '' }
])

const resetState = () => {
  phase.value = 'config'
  progress.value = 0
  progressLabel.value = 'Starting deployment...'
  logOutput.value = ''
  installStatus.value = ''
  isCompleted.value = false
  isRunning.value = false
  installationSteps.value.forEach(s => { s.status = 'pending'; s.message = '' })
}

const close = () => {
  resetState()
  emit('close')
}

const closeIfNotRunning = () => {
  if (!isRunning.value) close()
}

const scrollLogToBottom = async () => {
  await nextTick()
  if (logContainer.value) {
    logContainer.value.scrollTop = logContainer.value.scrollHeight
  }
}

const startDeploy = async () => {
  phase.value = 'progress'
  isRunning.value = true

  try {
    // Start deployment via API - returns session_id
    const response = await apiRequest('/api/v1/admin/crowdsec/deploy', {
      method: 'POST',
      body: JSON.stringify({
        agent_id: props.serverId,
        configure_ipset: configureIPSet.value,
        start_service: startService.value
      })
    })

    const sessionId = response.session_id
    if (!sessionId) {
      throw new Error('No session_id returned from deploy API')
    }

    // Connect to WebSocket progress stream
    const token = localStorage.getItem('auth-token')
    const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${wsProtocol}//${window.location.host}/api/v1/admin/crowdsec/stream/${sessionId}?token=${encodeURIComponent(token || '')}`
    const ws = new WebSocket(wsUrl)

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)

        if (data.type === 'connected') return

        // Update progress
        if (data.progress) {
          progress.value = data.progress
        }

        // Update step status
        const step = installationSteps.value.find(s => s.id === data.step)
        if (step) {
          step.status = data.status
          step.message = data.log || ''

          // Mark previous steps as completed
          const idx = installationSteps.value.indexOf(step)
          for (let i = 0; i < idx; i++) {
            if (installationSteps.value[i].status !== 'error') {
              installationSteps.value[i].status = 'success'
            }
          }
        }

        // Update label
        if (data.log) {
          progressLabel.value = data.log
          logOutput.value += data.log + '\n'
          scrollLogToBottom()
        }

        // Handle completion
        if (data.status === 'success' && data.progress >= 100) {
          installStatus.value = 'success'
          isCompleted.value = true
          isRunning.value = false
          installationSteps.value.forEach(s => {
            if (s.status !== 'error') s.status = 'success'
          })
          ws.close()
          emit('deployed')
        }

        if (data.status === 'error') {
          installStatus.value = 'error'
          isCompleted.value = true
          isRunning.value = false
          ws.close()
        }
      } catch (e) {
        console.error('Failed to parse CrowdSec progress message:', e)
      }
    }

    ws.onerror = () => {
      logOutput.value += 'WebSocket connection error\n'
      installStatus.value = 'error'
      isCompleted.value = true
      isRunning.value = false
    }

    ws.onclose = () => {
      if (!isCompleted.value) {
        // Connection closed before completion -- may still be running
        logOutput.value += 'Connection closed. Check agent logs for status.\n'
        isRunning.value = false
      }
    }

  } catch (err: any) {
    logOutput.value += 'Failed to start deployment: ' + (err.message || err) + '\n'
    installStatus.value = 'error'
    isCompleted.value = true
    isRunning.value = false
  }
}

watch(() => props.isOpen, (open) => {
  if (open) resetState()
})
</script>
