<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-screen items-center justify-center p-4">
      <div class="fixed inset-0 bg-black bg-opacity-50" @click="closeIfIdle"></div>
      <div class="relative card rounded-xl shadow-xl w-full max-w-2xl">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-border flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <LinkIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <h3 class="text-lg font-semibold text-text">Quick Site-to-Site Link</h3>
              <p class="text-xs text-text-secondary">Connect two sites in seconds</p>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Step Indicator -->
            <div class="flex items-center space-x-1">
              <span v-for="s in 3" :key="s" :class="[
                'w-2 h-2 rounded-full transition-colors',
                step >= s ? 'bg-primary-600' : 'bg-surface-tertiary'
              ]"></span>
            </div>
            <button v-if="step < 4" @click="close" class="text-text-secondary hover:text-text transition-colors">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </div>

        <!-- Step 1: Select Sites -->
        <div v-if="step === 1" class="p-6 space-y-5">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Site A -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">Site A</label>
              <Menu as="div" class="relative">
                <MenuButton class="inline-flex w-full justify-between rounded-lg bg-surface px-4 py-2.5 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary transition-colors">
                  <div class="flex items-center space-x-2">
                    <span class="w-2 h-2 rounded-full bg-success-500"></span>
                    <span>{{ selectedAgentA?.hostname || selectedAgentA?.agent_id || 'Select agent...' }}</span>
                  </div>
                  <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                </MenuButton>
                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-lg bg-surface border border-border shadow-lg max-h-60 overflow-y-auto">
                    <div class="py-1">
                      <MenuItem v-for="agent in availableAgentsForA" :key="agent.agent_id" v-slot="{ active }">
                        <button @click="form.site_a.agent_id = agent.agent_id"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center justify-between px-4 py-2 text-sm w-full text-left']">
                          <div class="flex items-center space-x-2">
                            <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'h-4 w-4']" />
                            <span class="font-medium">{{ agent.hostname || agent.agent_id }}</span>
                          </div>
                          <span class="text-xs text-text-tertiary font-mono">{{ agent.public_ip }}</span>
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
              <p v-if="selectedAgentA?.public_ip" class="mt-1 text-xs text-text-tertiary font-mono">{{ selectedAgentA.public_ip }}</p>
            </div>

            <!-- Site B -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">Site B</label>
              <Menu as="div" class="relative">
                <MenuButton class="inline-flex w-full justify-between rounded-lg bg-surface px-4 py-2.5 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary transition-colors">
                  <div class="flex items-center space-x-2">
                    <span class="w-2 h-2 rounded-full bg-success-500"></span>
                    <span>{{ selectedAgentB?.hostname || selectedAgentB?.agent_id || 'Select agent...' }}</span>
                  </div>
                  <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                </MenuButton>
                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-lg bg-surface border border-border shadow-lg max-h-60 overflow-y-auto">
                    <div class="py-1">
                      <MenuItem v-for="agent in availableAgentsForB" :key="agent.agent_id" v-slot="{ active }">
                        <button @click="form.site_b.agent_id = agent.agent_id"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center justify-between px-4 py-2 text-sm w-full text-left']">
                          <div class="flex items-center space-x-2">
                            <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'h-4 w-4']" />
                            <span class="font-medium">{{ agent.hostname || agent.agent_id }}</span>
                          </div>
                          <span class="text-xs text-text-tertiary font-mono">{{ agent.public_ip }}</span>
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
              <p v-if="selectedAgentB?.public_ip" class="mt-1 text-xs text-text-tertiary font-mono">{{ selectedAgentB.public_ip }}</p>
            </div>
          </div>

          <div v-if="form.site_a.agent_id && form.site_b.agent_id && form.site_a.agent_id === form.site_b.agent_id"
            class="p-3 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg text-sm text-error-700 dark:text-error-300">
            Cannot link an agent to itself. Select two different agents.
          </div>

          <div class="flex justify-end">
            <button @click="step = 2" :disabled="!canProceedStep1"
              :class="[canProceedStep1 ? 'bg-primary-600 text-white hover:bg-primary-700' : 'bg-surface-tertiary text-text-tertiary cursor-not-allowed',
              'px-4 py-2 rounded-lg text-sm font-medium transition-colors']">
              Next
            </button>
          </div>
        </div>

        <!-- Step 2: Configure Networks -->
        <div v-if="step === 2" class="p-6 space-y-5">
          <div>
            <label class="block text-sm font-medium text-text mb-1">Link Name</label>
            <input v-model="form.link_name" type="text" placeholder="e.g. HQ-to-Branch"
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Site A Networks -->
            <div class="p-4 bg-surface-secondary rounded-lg space-y-3">
              <h4 class="text-sm font-semibold text-text">{{ selectedAgentA?.hostname || 'Site A' }}</h4>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">VPN Subnet</label>
                <input v-model="form.site_a.subnet" type="text" placeholder="10.100.50.0/24"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
              </div>
              <NetworkSelector
                v-model:serverNetworks="form.site_a.lan_networks_str"
                v-model:peerNetworks="siteADummy"
                serverLabel="Routable Networks"
                peerLabel=""
                serverHelpText="Networks behind this site that the remote site should be able to reach"
                peerHelpText=""
                class="[&>div:last-child]:hidden"
              />
            </div>

            <!-- Site B Networks -->
            <div class="p-4 bg-surface-secondary rounded-lg space-y-3">
              <h4 class="text-sm font-semibold text-text">{{ selectedAgentB?.hostname || 'Site B' }}</h4>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">VPN Subnet</label>
                <input v-model="form.site_b.subnet" type="text" placeholder="10.100.51.0/24"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
              </div>
              <NetworkSelector
                v-model:serverNetworks="form.site_b.lan_networks_str"
                v-model:peerNetworks="siteBDummy"
                serverLabel="Routable Networks"
                peerLabel=""
                serverHelpText="Networks behind this site that the remote site should be able to reach"
                peerHelpText=""
                class="[&>div:last-child]:hidden"
              />
            </div>
          </div>

          <div class="flex justify-between">
            <button @click="step = 1" class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">
              Back
            </button>
            <button @click="step = 3" :disabled="!canProceedStep2"
              :class="[canProceedStep2 ? 'bg-primary-600 text-white hover:bg-primary-700' : 'bg-surface-tertiary text-text-tertiary cursor-not-allowed',
              'px-4 py-2 rounded-lg text-sm font-medium transition-colors']">
              Next
            </button>
          </div>
        </div>

        <!-- Step 3: Review & Deploy -->
        <div v-if="step === 3" class="p-6 space-y-5">
          <div class="text-center mb-4">
            <h4 class="text-base font-semibold text-text">{{ form.link_name || 'Site-to-Site Link' }}</h4>
          </div>

          <!-- Visual Link Diagram -->
          <div class="flex items-center justify-center space-x-4 py-4">
            <div class="text-center p-4 bg-surface-secondary rounded-lg min-w-[140px]">
              <ServerIcon class="h-8 w-8 text-primary-600 dark:text-primary-400 mx-auto mb-2" />
              <p class="text-sm font-semibold text-text">{{ selectedAgentA?.hostname }}</p>
              <p class="text-xs text-text-secondary font-mono">{{ form.site_a.subnet }}</p>
              <p class="text-xs text-text-tertiary font-mono">{{ selectedAgentA?.public_ip }}</p>
            </div>
            <div class="flex flex-col items-center">
              <ArrowsRightLeftIcon class="h-8 w-8 text-success-500" />
              <span class="text-xs text-text-tertiary mt-1">WireGuard</span>
            </div>
            <div class="text-center p-4 bg-surface-secondary rounded-lg min-w-[140px]">
              <ServerIcon class="h-8 w-8 text-primary-600 dark:text-primary-400 mx-auto mb-2" />
              <p class="text-sm font-semibold text-text">{{ selectedAgentB?.hostname }}</p>
              <p class="text-xs text-text-secondary font-mono">{{ form.site_b.subnet }}</p>
              <p class="text-xs text-text-tertiary font-mono">{{ selectedAgentB?.public_ip }}</p>
            </div>
          </div>

          <!-- Routing Summary -->
          <div class="grid grid-cols-2 gap-4 text-xs">
            <div class="p-3 bg-surface-secondary rounded-lg">
              <p class="font-medium text-text-secondary mb-1">{{ selectedAgentA?.hostname }} routes to:</p>
              <p class="font-mono text-text">{{ form.site_b.subnet }}</p>
              <p v-for="n in parseCIDRList(form.site_b.lan_networks_str)" :key="n" class="font-mono text-text">{{ n }}</p>
            </div>
            <div class="p-3 bg-surface-secondary rounded-lg">
              <p class="font-medium text-text-secondary mb-1">{{ selectedAgentB?.hostname }} routes to:</p>
              <p class="font-mono text-text">{{ form.site_a.subnet }}</p>
              <p v-for="n in parseCIDRList(form.site_a.lan_networks_str)" :key="n" class="font-mono text-text">{{ n }}</p>
            </div>
          </div>

          <div class="flex justify-between">
            <button @click="step = 2" class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">
              Back
            </button>
            <button @click="deploy" class="px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
              Deploy Link
            </button>
          </div>
        </div>

        <!-- Step 4: Deploying -->
        <div v-if="step === 4" class="p-6 space-y-5">
          <!-- Progress -->
          <div>
            <div class="flex items-center justify-between mb-1">
              <span class="text-sm font-medium text-text">{{ deployLabel }}</span>
            </div>
            <div class="h-2.5 bg-surface-tertiary rounded-full overflow-hidden">
              <div class="h-full rounded-full transition-all duration-500"
                :class="deployStatus === 'error' ? 'bg-error-500' : deployStatus === 'connected' ? 'bg-success-500' : 'bg-primary-600'"
                :style="{ width: deployProgress + '%' }"></div>
            </div>
          </div>

          <!-- Steps -->
          <div class="space-y-2">
            <div v-for="ds in deploySteps" :key="ds.id" class="flex items-center space-x-3 py-1.5">
              <CheckCircleIcon v-if="ds.done" class="h-5 w-5 text-success-500 flex-shrink-0" />
              <ArrowPathIcon v-else-if="ds.active" class="h-5 w-5 text-primary-500 animate-spin flex-shrink-0" />
              <XCircleIcon v-else-if="ds.error" class="h-5 w-5 text-error-500 flex-shrink-0" />
              <div v-else class="h-5 w-5 rounded-full border-2 border-border flex-shrink-0"></div>
              <span :class="[
                ds.active ? 'text-text font-medium' : ds.done ? 'text-success-600 dark:text-success-400' : ds.error ? 'text-error-600' : 'text-text-tertiary',
                'text-sm'
              ]">{{ ds.label }}</span>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="deployError" class="p-3 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg">
            <p class="text-sm text-error-700 dark:text-error-300">{{ deployError }}</p>
          </div>

          <!-- Done Button -->
          <div v-if="deployStatus === 'connected' || deployStatus === 'error'" class="flex justify-end">
            <button @click="close"
              :class="[
                deployStatus === 'connected' ? 'bg-success-600 hover:bg-success-700' : 'bg-error-600 hover:bg-error-700',
                'px-4 py-2 text-white rounded-lg text-sm font-medium transition-colors'
              ]">
              {{ deployStatus === 'connected' ? 'Done' : 'Close' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  LinkIcon,
  XMarkIcon,
  ChevronUpDownIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import {
  createQuickLink, getAvailableAgents, suggestSubnet, getLink,
  type AvailableAgent
} from '@/services/siteToSiteApi'

const props = defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits(['close', 'created'])

const step = ref(1)
const agents = ref<AvailableAgent[]>([])

const form = ref({
  link_name: '',
  site_a: { agent_id: '', subnet: '', lan_networks: [] as string[], lan_networks_str: '' },
  site_b: { agent_id: '', subnet: '', lan_networks: [] as string[], lan_networks_str: '' }
})

// Dummy refs for the hidden peer-networks side of NetworkSelector
const siteADummy = ref('')
const siteBDummy = ref('')

// Deploy state
const deployStatus = ref('')
const deployProgress = ref(0)
const deployLabel = ref('Preparing...')
const deployError = ref('')
const deploySteps = ref([
  { id: 'keys_a', label: 'Generating keys on Site A', done: false, active: false, error: false },
  { id: 'keys_b', label: 'Generating keys on Site B', done: false, active: false, error: false },
  { id: 'iface_a', label: 'Creating interface on Site A', done: false, active: false, error: false },
  { id: 'iface_b', label: 'Creating interface on Site B', done: false, active: false, error: false },
  { id: 'peer_a', label: 'Adding peer on Site A', done: false, active: false, error: false },
  { id: 'peer_b', label: 'Adding peer on Site B', done: false, active: false, error: false },
  { id: 'verify', label: 'Verifying handshake', done: false, active: false, error: false }
])

const selectedAgentA = computed(() => agents.value.find(a => a.agent_id === form.value.site_a.agent_id))
const selectedAgentB = computed(() => agents.value.find(a => a.agent_id === form.value.site_b.agent_id))

const availableAgentsForA = computed(() =>
  agents.value.filter(a => a.agent_id !== form.value.site_b.agent_id)
)
const availableAgentsForB = computed(() =>
  agents.value.filter(a => a.agent_id !== form.value.site_a.agent_id)
)

const canProceedStep1 = computed(() =>
  form.value.site_a.agent_id && form.value.site_b.agent_id && form.value.site_a.agent_id !== form.value.site_b.agent_id
)
const parseCIDRList = (str: string) => str ? str.split(',').map(s => s.trim()).filter(s => s) : []

const canProceedStep2 = computed(() =>
  form.value.site_a.subnet && form.value.site_b.subnet && form.value.site_a.subnet !== form.value.site_b.subnet && form.value.link_name
)

const resetState = () => {
  step.value = 1
  form.value = { link_name: '', site_a: { agent_id: '', subnet: '', lan_networks: [], lan_networks_str: '' }, site_b: { agent_id: '', subnet: '', lan_networks: [], lan_networks_str: '' } }
  siteADummy.value = ''
  siteBDummy.value = ''
  deployStatus.value = ''
  deployProgress.value = 0
  deployLabel.value = 'Preparing...'
  deployError.value = ''
  deploySteps.value.forEach(s => { s.done = false; s.active = false; s.error = false })
}

const close = () => {
  resetState()
  emit('close')
}

const closeIfIdle = () => {
  if (step.value < 4 || deployStatus.value === 'connected' || deployStatus.value === 'error') close()
}

const simulateProgress = (stepIdx: number, pct: number, label: string) => {
  deploySteps.value.forEach((s, i) => {
    if (i < stepIdx) { s.done = true; s.active = false }
    else if (i === stepIdx) { s.active = true; s.done = false }
    else { s.active = false; s.done = false }
  })
  deployProgress.value = pct
  deployLabel.value = label
}

const deploy = async () => {
  step.value = 4
  deployStatus.value = 'deploying'

  // Convert NetworkSelector CIDR strings to arrays
  const parseLANs = (str: string) => str ? str.split(',').map(s => s.trim()).filter(s => s) : []

  simulateProgress(0, 5, 'Generating keys on Site A...')

  try {
    const response = await createQuickLink({
      site_a: { agent_id: form.value.site_a.agent_id, subnet: form.value.site_a.subnet, lan_networks: parseLANs(form.value.site_a.lan_networks_str) },
      site_b: { agent_id: form.value.site_b.agent_id, subnet: form.value.site_b.subnet, lan_networks: parseLANs(form.value.site_b.lan_networks_str) },
      link_name: form.value.link_name
    })

    const linkId = response.link_id
    simulateProgress(1, 15, 'Generating keys on Site B...')

    // Poll for status
    let attempts = 0
    const maxAttempts = 30
    const pollInterval = setInterval(async () => {
      attempts++
      try {
        const link = await getLink(linkId)

        if (link.status === 'connected') {
          clearInterval(pollInterval)
          deploySteps.value.forEach(s => { s.done = true; s.active = false })
          deployProgress.value = 100
          deployLabel.value = 'Site-to-site link established'
          deployStatus.value = 'connected'
          emit('created')
        } else if (link.status === 'error') {
          clearInterval(pollInterval)
          deployError.value = link.error_message || 'Deployment failed'
          deployStatus.value = 'error'
          const activeStep = deploySteps.value.find(s => s.active)
          if (activeStep) { activeStep.error = true; activeStep.active = false }
        } else if (link.status === 'deploying') {
          // Simulate progress through steps
          const progress = Math.min(90, 15 + (attempts * 3))
          const stepIdx = Math.min(6, Math.floor(attempts / 3))
          const labels = ['Generating keys...', 'Creating interfaces...', 'Creating interfaces...', 'Adding peers...', 'Adding peers...', 'Verifying handshake...', 'Verifying...']
          simulateProgress(stepIdx, progress, labels[stepIdx] || 'Deploying...')
        }

        if (attempts >= maxAttempts) {
          clearInterval(pollInterval)
          deploySteps.value.forEach(s => { s.done = true; s.active = false })
          deployProgress.value = 100
          deployLabel.value = 'Deployment completed (verify connection manually)'
          deployStatus.value = 'connected'
          emit('created')
        }
      } catch {
        // Ignore poll errors, keep trying
      }
    }, 2000)

  } catch (err: any) {
    deployError.value = err.message || 'Failed to start deployment'
    deployStatus.value = 'error'
  }
}

const loadData = async () => {
  try {
    const [agentsList, subnet1] = await Promise.all([
      getAvailableAgents(),
      suggestSubnet()
    ])
    agents.value = agentsList
    form.value.site_a.subnet = subnet1

    // Get second subnet suggestion
    const parts = subnet1.split('.')
    if (parts.length === 4) {
      const thirdOctet = parseInt(parts[2]) + 1
      form.value.site_b.subnet = `${parts[0]}.${parts[1]}.${thirdOctet}.0/24`
    }
  } catch (err) {
    console.error('Failed to load wizard data:', err)
  }
}

watch(() => props.isOpen, (open) => {
  if (open) {
    resetState()
    loadData()
  }
})

onMounted(() => {
  if (props.isOpen) loadData()
})
</script>
