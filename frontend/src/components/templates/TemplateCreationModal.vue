<template>
  <TransitionRoot as="template" :show="isOpen">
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
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <DocumentDuplicateIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> VPN TEMPLATE <span class="br">]</span></span>
                  <DialogTitle as="h3">Create Template</DialogTitle>
                  <p class="sub">
                    {{ currentStepDescription }}
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeModal">
                  <XMarkIcon />
                </button>
              </div>

              <!-- Content -->
              <div class="dlg-body">
                <!-- Step 1: Protocol Selection -->
                <div v-if="currentStep === 'protocol'">
                  <div class="sec-t">Select VPN Protocol</div>
                  <div class="grid grid-cols-3 gap-4" style="margin-top:14px">
                    <!-- WireGuard -->
                    <button
                      type="button"
                      @click="selectProtocol('wireguard')"
                      :class="['ocard', selectedProtocol === 'wireguard' ? 'sel' : '']"
                      style="padding:20px 16px;display:flex;flex-direction:column;align-items:center;text-align:center"
                    >
                      <ProtocolLogo protocol="wireguard" class="h-10 w-10 mb-2" />
                      <h4>WireGuard</h4>
                      <p>Peer template</p>
                      <CheckCircleIcon
                        v-if="selectedProtocol === 'wireguard'"
                        style="position:absolute;top:10px;right:10px;width:20px;height:20px;color:var(--teal)"
                      />
                    </button>

                    <!-- OpenVPN -->
                    <button
                      type="button"
                      @click="selectProtocol('openvpn')"
                      :class="['ocard', selectedProtocol === 'openvpn' ? 'sel' : '']"
                      style="padding:20px 16px;display:flex;flex-direction:column;align-items:center;text-align:center"
                    >
                      <ProtocolLogo protocol="openvpn" class="h-10 w-10 mb-2" />
                      <h4>OpenVPN</h4>
                      <p>Client template</p>
                      <CheckCircleIcon
                        v-if="selectedProtocol === 'openvpn'"
                        style="position:absolute;top:10px;right:10px;width:20px;height:20px;color:var(--teal)"
                      />
                    </button>

                    <!-- IPSec/IKEv2 -->
                    <button
                      type="button"
                      @click="selectProtocol('ipsec')"
                      :class="['ocard', selectedProtocol === 'ipsec' ? 'sel' : '']"
                      style="padding:20px 16px;display:flex;flex-direction:column;align-items:center;text-align:center"
                    >
                      <ProtocolLogo protocol="ipsec" class="h-10 w-10 mb-2" />
                      <h4>IPSec/IKEv2</h4>
                      <p>Connection template</p>
                      <CheckCircleIcon
                        v-if="selectedProtocol === 'ipsec'"
                        style="position:absolute;top:10px;right:10px;width:20px;height:20px;color:var(--teal)"
                      />
                    </button>
                  </div>
                </div>

                <!-- Step 2: Mode Selection -->
                <div v-if="currentStep === 'mode'">
                  <div class="sec-t">Select Template Type</div>
                  <div class="grid grid-cols-2 gap-4" style="margin-top:14px">
                    <!-- Simple -->
                    <button
                      type="button"
                      @click="selectMode('simple')"
                      :class="['ocard', selectedMode === 'simple' ? 'sel' : '']"
                      style="padding:24px 16px;display:flex;flex-direction:column;align-items:center;text-align:center"
                    >
                      <div style="display:flex;align-items:center;justify-content:center;height:48px;width:48px;border-radius:9999px;background:rgba(0,205,171,.1);color:var(--teal);margin-bottom:12px">
                        <SparklesIcon class="h-6 w-6" />
                      </div>
                      <h4>Simple</h4>
                      <p>Quick setup with essential options only</p>
                      <span style="margin-top:8px;display:inline-flex;align-items:center;border-radius:8px;padding:4px 8px;font-size:12px;font-weight:500;background:rgba(0,205,171,.12);color:var(--teal);border:1px solid var(--line-teal)">
                        Recommended
                      </span>
                      <CheckCircleIcon
                        v-if="selectedMode === 'simple'"
                        style="position:absolute;top:10px;right:10px;width:20px;height:20px;color:var(--teal)"
                      />
                    </button>

                    <!-- Extended -->
                    <button
                      type="button"
                      @click="selectMode('extended')"
                      :class="['ocard', selectedMode === 'extended' ? 'sel' : '']"
                      style="padding:24px 16px;display:flex;flex-direction:column;align-items:center;text-align:center"
                    >
                      <div style="display:flex;align-items:center;justify-content:center;height:48px;width:48px;border-radius:9999px;background:var(--surface-3);color:var(--fg-3);margin-bottom:12px">
                        <Cog6ToothIcon class="h-6 w-6" />
                      </div>
                      <h4>Extended</h4>
                      <p>Full control with network routing options</p>
                      <span style="margin-top:8px;display:inline-flex;align-items:center;border-radius:8px;padding:4px 8px;font-size:12px;font-weight:500;background:var(--surface-2);color:var(--fg-3);border:1px solid var(--line)">
                        Advanced
                      </span>
                      <CheckCircleIcon
                        v-if="selectedMode === 'extended'"
                        style="position:absolute;top:10px;right:10px;width:20px;height:20px;color:var(--teal)"
                      />
                    </button>
                  </div>

                  <!-- Mode description -->
                  <div style="margin-top:16px;padding:16px;border-radius:13px;background:var(--surface-2);border:1px solid var(--line)">
                    <div v-if="selectedMode === 'simple'" class="fhint" style="font-family:var(--sans);font-size:13px">
                      <p style="font-weight:600;color:var(--fg);margin-bottom:8px">Simple Template includes:</p>
                      <ul class="list-disc list-inside" style="display:flex;flex-direction:column;gap:4px">
                        <li>Template name and description</li>
                        <li v-if="selectedProtocol !== 'ipsec'">Interface selection</li>
                        <li v-if="selectedProtocol !== 'ipsec'">Tunnel type (Full / Split)</li>
                        <li v-if="selectedProtocol !== 'ipsec'">Basic keepalive settings</li>
                        <li v-if="selectedProtocol === 'ipsec'">Template type (Site-to-Site / Road Warrior / Hub-Spoke)</li>
                        <li v-if="selectedProtocol === 'ipsec'">Tunnel mode (Full / Split)</li>
                        <li v-if="selectedProtocol === 'ipsec'">Authentication method</li>
                      </ul>
                    </div>
                    <div v-else-if="selectedMode === 'extended'" class="fhint" style="font-family:var(--sans);font-size:13px">
                      <p style="font-weight:600;color:var(--fg);margin-bottom:8px">Extended Template includes everything in Simple, plus:</p>
                      <ul class="list-disc list-inside" style="display:flex;flex-direction:column;gap:4px">
                        <li v-if="selectedProtocol === 'wireguard'">Networks behind server (AllowedIPs)</li>
                        <li v-if="selectedProtocol === 'wireguard'">Networks behind peer (client routes)</li>
                        <li v-if="selectedProtocol === 'openvpn'">Push routes (networks to client)</li>
                        <li v-if="selectedProtocol === 'openvpn'">iRoute (networks from client)</li>
                        <li v-if="selectedProtocol === 'openvpn'">DNS server configuration</li>
                        <li v-if="selectedProtocol === 'ipsec'">IKE/ESP encryption proposals</li>
                        <li v-if="selectedProtocol === 'ipsec'">Dead Peer Detection (DPD) settings</li>
                        <li v-if="selectedProtocol === 'ipsec'">Connection behavior (start/close actions)</li>
                        <li v-if="selectedProtocol === 'ipsec'">Lifetime and rekeying configuration</li>
                        <li v-if="selectedProtocol !== 'ipsec'">VPN exit routing settings (for overlay interfaces)</li>
                        <li v-if="selectedProtocol !== 'ipsec'">Bypass network configuration</li>
                      </ul>
                    </div>
                    <div v-else class="fhint" style="font-style:italic">
                      Select a template type to see details
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="dlg-foot">
                <button
                  v-if="currentStep !== 'protocol'"
                  type="button"
                  @click="goBack"
                  class="btn btn-ghost"
                >
                  <ArrowLeftIcon class="h-4 w-4" />
                  Back
                </button>
                <div v-else></div>

                <div class="foot-btns">
                  <button
                    type="button"
                    @click="closeModal"
                    class="btn btn-ghost"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="proceed"
                    :disabled="!canProceed"
                    :class="['btn', 'btn-primary', !canProceed ? 'btn-disabled' : '']"
                  >
                    {{ currentStep === 'mode' ? 'Create Template' : 'Next' }}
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
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed } from 'vue'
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
  ArrowRightIcon,
  DocumentDuplicateIcon
} from '@heroicons/vue/24/outline'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'create'])

// State
const currentStep = ref('protocol')
const selectedProtocol = ref(null)
const selectedMode = ref(null)

// Computed
const currentStepDescription = computed(() => {
  switch (currentStep.value) {
    case 'protocol':
      return tr('Choose the VPN protocol for your template')
    case 'mode':
      const protocolNames = {
        wireguard: tr('WireGuard'),
        openvpn: tr('OpenVPN'),
        ipsec: tr('IPSec/IKEv2')
      }
      return tr('Configure {0} template settings', [protocolNames[selectedProtocol.value] || ''])
    default:
      return ''
  }
})

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 'protocol':
      return selectedProtocol.value !== null
    case 'mode':
      return selectedMode.value !== null
    default:
      return false
  }
})

// Methods
const selectProtocol = (protocol) => {
  selectedProtocol.value = protocol
}

const selectMode = (mode) => {
  selectedMode.value = mode
}

const goBack = () => {
  if (currentStep.value === 'mode') {
    currentStep.value = 'protocol'
    selectedMode.value = null
  }
}

const proceed = () => {
  if (currentStep.value === 'protocol' && selectedProtocol.value) {
    currentStep.value = 'mode'
  } else if (currentStep.value === 'mode' && selectedMode.value) {
    // Emit the selection and close
    emit('create', {
      protocol: selectedProtocol.value,
      mode: selectedMode.value
    })
    closeModal()
  }
}

const closeModal = () => {
  // Reset state
  currentStep.value = 'protocol'
  selectedProtocol.value = null
  selectedMode.value = null
  emit('close')
}
</script>
