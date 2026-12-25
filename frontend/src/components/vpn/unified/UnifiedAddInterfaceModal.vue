<template>
  <TransitionRoot as="template" :show="open && !showSubModal">
    <Dialog as="div" class="relative z-50" @close="closeModal">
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
                  <Cog6ToothIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> VPN INTERFACE <span class="br">]</span></span>
                  <DialogTitle as="h3">Create VPN Interface</DialogTitle>
                  <p class="sub">{{ currentStepDescription }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeModal">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- ================= CONTENT ================= -->
              <div class="dlg-body">
                <!-- Step 1: Protocol Selection -->
                <div v-if="currentStep === 'protocol'">
                  <div class="sec-t">Select VPN Protocol</div>
                  <div class="grid grid-cols-3 gap-4" style="margin-top:16px">
                    <!-- WireGuard -->
                    <button
                      type="button"
                      @click="selectProtocol('wireguard')"
                      class="relative flex flex-col items-center p-5 rounded-xl border transition-all"
                      :class="selectedProtocol === 'wireguard'
                        ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                        : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                    >
                      <ProtocolLogo protocol="wireguard" class="h-10 w-10 mb-2" />
                      <span class="text-sm font-semibold text-text">WireGuard</span>
                      <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Modern, fast</span>
                      <div v-if="selectedProtocol === 'wireguard'" class="absolute top-2 right-2">
                        <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                      </div>
                    </button>

                    <!-- OpenVPN -->
                    <button
                      type="button"
                      @click="selectProtocol('openvpn')"
                      class="relative flex flex-col items-center p-5 rounded-xl border transition-all"
                      :class="selectedProtocol === 'openvpn'
                        ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                        : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                    >
                      <ProtocolLogo protocol="openvpn" class="h-10 w-10 mb-2" />
                      <span class="text-sm font-semibold text-text">OpenVPN</span>
                      <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Proven, flexible</span>
                      <div v-if="selectedProtocol === 'openvpn'" class="absolute top-2 right-2">
                        <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                      </div>
                    </button>

                    <!-- IPSec/IKEv2 -->
                    <button
                      type="button"
                      @click="selectProtocol('ipsec')"
                      class="relative flex flex-col items-center p-5 rounded-xl border transition-all"
                      :class="selectedProtocol === 'ipsec'
                        ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                        : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                    >
                      <ProtocolLogo protocol="ipsec" class="h-10 w-10 mb-2" />
                      <span class="text-sm font-semibold text-text">IPSec/IKEv2</span>
                      <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Enterprise, native</span>
                      <div v-if="selectedProtocol === 'ipsec'" class="absolute top-2 right-2">
                        <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                      </div>
                    </button>
                  </div>
                </div>

                <!-- Step 2: Mode Selection -->
                <div v-if="currentStep === 'mode'">
                  <div class="sec-t">Select Configuration Mode</div>
                  <div class="grid grid-cols-2 gap-4" style="margin-top:16px">
                    <!-- Setup Wizard -->
                    <button
                      type="button"
                      @click="selectMode('wizard')"
                      class="relative flex flex-col items-center p-6 rounded-xl border transition-all text-left"
                      :class="selectedMode === 'wizard'
                        ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                        : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                    >
                      <div class="flex items-center justify-center h-12 w-12 rounded-full bg-[rgba(0,205,171,0.1)] text-[var(--teal)] mb-3">
                        <SparklesIcon class="h-6 w-6" />
                      </div>
                      <span class="text-base font-semibold text-text">Setup Wizard</span>
                      <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Guided step-by-step configuration with recommendations</span>
                      <span class="mt-2 inline-flex items-center rounded-[8px] px-2 py-1 text-xs font-medium" style="background:rgba(0,205,171,0.12);color:var(--teal);border:1px solid var(--line-teal)">
                        Recommended
                      </span>
                      <div v-if="selectedMode === 'wizard'" class="absolute top-2 right-2">
                        <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                      </div>
                    </button>

                    <!-- Expert Mode -->
                    <button
                      type="button"
                      @click="selectMode('expert')"
                      class="relative flex flex-col items-center p-6 rounded-xl border transition-all text-left"
                      :class="selectedMode === 'expert'
                        ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] shadow-[0_0_0_3px_rgba(0,205,171,0.14)]'
                        : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.04)]'"
                    >
                      <div class="flex items-center justify-center h-12 w-12 rounded-full mb-3" style="background:var(--surface-2);color:var(--fg-3)">
                        <Cog6ToothIcon class="h-6 w-6" />
                      </div>
                      <span class="text-base font-semibold text-text">Expert Mode</span>
                      <span class="mt-1 text-xs text-center" style="color:var(--fg-3)">Full control over all configuration options</span>
                      <span class="mt-2 inline-flex items-center rounded-[8px] px-2 py-1 text-xs font-medium" style="background:var(--surface-2);color:var(--fg-3);border:1px solid var(--line)">
                        Advanced
                      </span>
                      <div v-if="selectedMode === 'expert'" class="absolute top-2 right-2">
                        <CheckCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                      </div>
                    </button>
                  </div>
                </div>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot">
                <button
                  v-if="currentStep !== 'protocol'"
                  type="button"
                  class="btn btn-ghost"
                  @click="goBack"
                >
                  <ArrowLeftIcon class="h-4 w-4" />
                  Back
                </button>
                <div v-else></div>

                <div class="foot-btns">
                  <button
                    type="button"
                    class="btn btn-ghost"
                    @click="closeModal"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    :disabled="!canProceed"
                    class="btn btn-primary"
                    :class="!canProceed ? 'btn-disabled' : ''"
                    @click="proceed"
                  >
                    {{ currentStep === 'mode' ? 'Continue' : 'Next' }}
                    <ArrowRightIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- WireGuard Setup Wizard Modal -->
  <InterfaceSetupWizard
    v-if="selectedProtocol === 'wireguard' && selectedMode === 'wizard'"
    :open="showSubModal"
    :agents="wireguardAgentIds"
    :agent-details="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleWireGuardWizardComplete"
  />

  <!-- WireGuard Expert Mode Modal -->
  <InterfaceRoleModeModal
    v-if="selectedProtocol === 'wireguard' && selectedMode === 'expert'"
    :open="showSubModal"
    :agents="wireguardAgentIds"
    :agent-details="agents"
    :existing-interfaces="allInterfaces"
    :initial-data="{}"
    @close="handleSubModalClose"
    @submit="handleWireGuardExpertComplete"
  />

  <!-- OpenVPN Setup Wizard Modal -->
  <OpenVPNSetupWizardModal
    v-if="selectedProtocol === 'openvpn' && selectedMode === 'wizard'"
    :open="showSubModal"
    :agents="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleOpenVPNComplete"
  />

  <!-- OpenVPN Expert Mode Modal -->
  <OpenVPNExpertModeModal
    v-if="selectedProtocol === 'openvpn' && selectedMode === 'expert'"
    :open="showSubModal"
    :agents="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleOpenVPNComplete"
  />

  <!-- IPSec Setup Wizard Modal -->
  <IPSecSetupWizardModal
    v-if="selectedProtocol === 'ipsec' && selectedMode === 'wizard'"
    :open="showSubModal"
    :agents="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleIPSecComplete"
  />

  <!-- IPSec Expert Mode Modal -->
  <IPSecExpertModeModal
    v-if="selectedProtocol === 'ipsec' && selectedMode === 'expert'"
    :open="showSubModal"
    :agents="agents"
    :existing-interfaces="allInterfaces"
    @close="handleSubModalClose"
    @complete="handleIPSecComplete"
  />
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, watch } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import {
  XMarkIcon,
  CheckCircleIcon,
  SparklesIcon,
  Cog6ToothIcon,
  ArrowLeftIcon,
  ArrowRightIcon
} from '@heroicons/vue/24/outline'

import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

// Import existing WireGuard components
import InterfaceSetupWizard from '@/components/interfaces/InterfaceSetupWizard.vue'
import InterfaceRoleModeModal from '@/components/interfaces/InterfaceRoleModeModal.vue'

// Import OpenVPN components
import OpenVPNSetupWizardModal from '@/components/vpn/openvpn/OpenVPNSetupWizardModal.vue'
import OpenVPNExpertModeModal from '@/components/vpn/openvpn/OpenVPNExpertModeModal.vue'

// Import IPSec components
import IPSecSetupWizardModal from '@/components/vpn/ipsec/IPSecSetupWizardModal.vue'
import IPSecExpertModeModal from '@/components/vpn/ipsec/IPSecExpertModeModal.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    type: Array,
    default: () => []
  },
  wireguardInterfaces: {
    type: Array,
    default: () => []
  },
  openvpnInterfaces: {
    type: Array,
    default: () => []
  },
  ipsecInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'complete'])

// WireGuard InterfaceRoleModeModal expects agent IDs as strings
const wireguardAgentIds = computed(() => {
  return props.agents.map(agent => agent.id || agent.name || agent)
})

// Merge all interfaces across protocols so sub-modals can detect
// cross-protocol port and CIDR conflicts. Each entry is tagged with its
// protocol for downstream display logic.
const allInterfaces = computed(() => [
  ...props.wireguardInterfaces.map(i => ({ ...i, protocol: 'wireguard' })),
  ...props.openvpnInterfaces.map(i => ({ ...i, protocol: 'openvpn' })),
  ...props.ipsecInterfaces.map(i => ({ ...i, protocol: 'ipsec' }))
])

// State
const currentStep = ref('protocol') // 'protocol' | 'mode'
const selectedProtocol = ref(null) // 'wireguard' | 'openvpn'
const selectedMode = ref(null) // 'wizard' | 'expert'
const showSubModal = ref(false)

// Computed
const currentStepDescription = computed(() => {
  if (currentStep.value === 'protocol') {
    return tr('Choose the VPN protocol for your new interface')
  }
  if (currentStep.value === 'mode') {
    const protocolNames = {
      wireguard: tr('WireGuard'),
      openvpn: tr('OpenVPN'),
      ipsec: tr('IPSec/IKEv2')
    }
    const protocolName = protocolNames[selectedProtocol.value] || selectedProtocol.value
    return tr('Configure your {0} interface', [protocolName])
  }
  return ''
})

const canProceed = computed(() => {
  if (currentStep.value === 'protocol') {
    return selectedProtocol.value !== null
  }
  if (currentStep.value === 'mode') {
    return selectedMode.value !== null
  }
  return false
})

// Methods
const selectProtocol = (protocol) => {
  selectedProtocol.value = protocol
}

const selectMode = (mode) => {
  selectedMode.value = mode
}

const proceed = () => {
  if (currentStep.value === 'protocol' && selectedProtocol.value) {
    currentStep.value = 'mode'
  } else if (currentStep.value === 'mode' && selectedMode.value) {
    // Open the appropriate sub-modal
    showSubModal.value = true
  }
}

const goBack = () => {
  if (currentStep.value === 'mode') {
    currentStep.value = 'protocol'
    selectedMode.value = null
  }
}

const closeModal = () => {
  resetState()
  emit('close')
}

const resetState = () => {
  currentStep.value = 'protocol'
  selectedProtocol.value = null
  selectedMode.value = null
  showSubModal.value = false
}

const handleSubModalClose = () => {
  showSubModal.value = false
  // Return to mode selection when sub-modal is closed without completing
  currentStep.value = 'mode'
}

const handleWireGuardWizardComplete = (data) => {
  showSubModal.value = false
  emit('complete', { protocol: 'wireguard', mode: 'wizard', data })
  resetState()
}

const handleWireGuardExpertComplete = (data) => {
  showSubModal.value = false
  emit('complete', { protocol: 'wireguard', mode: 'expert', data })
  resetState()
}

const handleOpenVPNComplete = (data) => {
  showSubModal.value = false
  emit('complete', { protocol: 'openvpn', mode: selectedMode.value, data })
  resetState()
}

const handleIPSecComplete = (data) => {
  showSubModal.value = false
  emit('complete', { protocol: 'ipsec', mode: selectedMode.value, data })
  resetState()
}

// Reset state when modal opens
watch(() => props.open, (newVal) => {
  if (newVal) {
    resetState()
  }
})

// Reset transient mode/sub-modal state when the user switches protocols
// mid-flow (e.g., picked WireGuard, came back, picked OpenVPN). Keeps the
// currently-selected protocol but drops any stale wizard/expert pick so
// the next step always starts from a clean Mode selection.
watch(selectedProtocol, (newProtocol, oldProtocol) => {
  if (oldProtocol && newProtocol !== oldProtocol) {
    selectedMode.value = null
    showSubModal.value = false
  }
})
</script>
