<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog as="div" class="relative z-50" @close="closeIfNotRunning">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="dlg dlg--md">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <ShieldCheckIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> SECURITY · CROWDSEC <span class="br">]</span></span>
                  <DialogTitle as="h3">Deploy CrowdSec</DialogTitle>
                  <p class="sub">Community-powered IPS with real-time threat blocking.</p>
                </div>
                <button v-if="!isRunning" type="button" class="x" aria-label="Close" @click="close">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- ================= BODY ================= -->
              <div class="dlg-body">
                <!-- Configuration Phase -->
                <div v-if="phase === 'config'" class="dlg-sec" style="margin:0;padding:0;border:0">
                  <!-- IPSet Mode Toggle -->
                  <div class="flex items-center justify-between p-4 rounded-lg" style="background:var(--surface-2);border:1px solid var(--line-2)">
                    <div>
                      <p class="text-sm font-medium text-text">IPSet Mode</p>
                      <p class="text-xs text-text-secondary">Use ipset for efficient IP blocking (recommended)</p>
                    </div>
                    <AppSwitch v-model="configureIPSet" />
                  </div>

                  <!-- Auto-Start Toggle -->
                  <div class="flex items-center justify-between p-4 rounded-lg mt-4" style="background:var(--surface-2);border:1px solid var(--line-2)">
                    <div>
                      <p class="text-sm font-medium text-text">Start Service</p>
                      <p class="text-xs text-text-secondary">Automatically start CrowdSec after installation</p>
                    </div>
                    <AppSwitch v-model="startService" />
                  </div>

                  <!-- Collections Info -->
                  <div class="p-4 rounded-lg mt-4" style="background:rgba(0,205,171,.06);border:1px solid var(--line-teal)">
                    <p class="text-sm font-medium" style="color:var(--teal)">Collections to install:</p>
                    <ul class="mt-1 text-xs text-text-secondary space-y-0.5">
                      <li>crowdsecurity/linux -- Linux system log parsing</li>
                      <li>crowdsecurity/sshd -- SSH brute-force detection</li>
                      <li>crowdsecurity/iptables -- Firewall log analysis</li>
                      <li>crowdsecurity/base-http-scenarios -- HTTP attack detection</li>
                    </ul>
                  </div>
                </div>

                <!-- Progress Phase -->
                <div v-else-if="phase === 'progress'" class="dlg-sec" style="margin:0;padding:0;border:0">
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
                  <div class="space-y-2 mt-4">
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
                </div>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <template v-if="phase === 'config'">
                    <button type="button" class="btn btn-ghost" @click="close">Cancel</button>
                    <button type="button" class="btn btn-primary" @click="startDeploy">Start Deployment</button>
                  </template>
                  <template v-else-if="phase === 'progress' && isCompleted">
                    <button
                      type="button"
                      :class="['btn', installStatus === 'error' ? 'btn-danger' : 'btn-primary']"
                      @click="close"
                    >
                      {{ installStatus === 'error' ? 'Close' : 'Done' }}
                    </button>
                  </template>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, nextTick, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  ShieldCheckIcon,
  XMarkIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import AppSwitch from '@/components/ui/AppSwitch.vue'

const props = defineProps<{
  isOpen: boolean
  serverId: string
}>()

const emit = defineEmits(['close', 'deployed'])

const phase = ref<'config' | 'progress'>('config')
const configureIPSet = ref(true)
const startService = ref(true)
const progress = ref(0)
const progressLabel = ref(tr('Starting deployment...'))
const logOutput = ref('')
const installStatus = ref('')
const isCompleted = ref(false)
const isRunning = ref(false)
const logContainer = ref<HTMLElement | null>(null)

const installationSteps = ref([
  { id: 'check', name: tr('System Requirements'), status: 'pending', message: '' },
  { id: 'packages', name: tr('Package Installation'), status: 'pending', message: '' },
  { id: 'bouncer', name: tr('Firewall Bouncer'), status: 'pending', message: '' },
  { id: 'config', name: tr('Configuration'), status: 'pending', message: '' },
  { id: 'collections', name: tr('Hub Collections'), status: 'pending', message: '' },
  { id: 'service', name: tr('Service Setup'), status: 'pending', message: '' },
  { id: 'verify', name: tr('Verification'), status: 'pending', message: '' }
])

const resetState = () => {
  phase.value = 'config'
  progress.value = 0
  progressLabel.value = tr('Starting deployment...')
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
      throw new Error(tr('No session_id returned from deploy API'))
    }

    // Connect to WebSocket progress stream. Auth is the httpOnly auth-token cookie,
    // sent automatically by the browser on the same-origin handshake; no token in
    // the URL (avoids leaking the JWT into access logs / browser history).
    const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${wsProtocol}//${window.location.host}/api/v1/admin/crowdsec/stream/${sessionId}`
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
      logOutput.value += tr('WebSocket connection error\n')
      installStatus.value = 'error'
      isCompleted.value = true
      isRunning.value = false
    }

    ws.onclose = () => {
      if (!isCompleted.value) {
        // Connection closed before completion -- may still be running
        logOutput.value += tr('Connection closed. Check agent logs for status.\n')
        isRunning.value = false
      }
    }

  } catch (err: any) {
    logOutput.value += tr("Failed to start deployment: {0}\n", [(err.message || err)])
    installStatus.value = 'error'
    isCompleted.value = true
    isRunning.value = false
  }
}

watch(() => props.isOpen, (open) => {
  if (open) resetState()
})
</script>
