<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="closeWizard">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="scrim" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-start justify-center p-4 sm:p-6">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="dlg">
              <!-- Header -->
              <div class="wiz-head">
                <span class="gi">
                  <Cog6ToothIcon />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> VPN · NEW INTERFACE <span class="br">]</span></span>
                  <h2 class="wiz-title">Create WireGuard Interface</h2>
                  <p class="wiz-sub">A guided 4-step setup — pick a use case and we'll recommend the right configuration.</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeWizard">
                  <XMarkIcon />
                </button>
              </div>

              <!-- Rail -->
              <div ref="railEl" class="rail">
                <div
                  v-for="(step, stepIdx) in steps"
                  :key="step.id"
                  class="rstep"
                  :class="{ active: stepIdx === currentStep, done: stepIdx < currentStep }"
                  @click="(stepIdx <= currentStep || (stepIdx === 1 && wizardData.useCase !== null)) && goToStep(stepIdx)"
                >
                  <span class="dot">
                    <CheckIcon v-if="stepIdx < currentStep" />
                    <template v-else>{{ stepIdx + 1 }}</template>
                  </span>
                  <span class="lab">{{ step.name }}</span>
                </div>
                <div class="rline" :style="railLineStyle"></div>
                <div class="rline fill" :style="railFillStyle"></div>
              </div>

              <!-- Step Content -->
              <div class="body">
                <!-- Step 1: Use Case Selection -->
                <div v-if="currentStep === 0" class="pane on">
                  <div class="step-h">
                    <h2>What do you want to achieve?</h2>
                    <p>Select your primary use case to help us configure the interface correctly.</p>
                  </div>

                  <div class="uc-grid">
                    <div
                      v-for="useCase in useCases"
                      :key="useCase.id"
                      class="uc"
                      :class="{ sel: wizardData.useCase === useCase.id }"
                      @click="selectUseCase(useCase.id)"
                    >
                      <span class="chk"><CheckIcon /></span>
                      <div class="ti">
                        <component :is="useCase.icon" />
                      </div>
                      <h4>{{ useCase.title }}</h4>
                      <p>{{ useCase.description }}</p>
                      <span class="tag" :class="useCase.tagClass">{{ useCase.badge }}</span>
                    </div>
                  </div>
                </div>

                <!-- Step 2: Configuration Explanation -->
                <div v-if="currentStep === 1" class="pane on">
                  <div class="step-h">
                    <h2>Recommended Configuration</h2>
                    <p>Based on your use case, we recommend the following configuration. You can adjust these settings if needed.</p>
                  </div>

                  <!-- Manual Role Selection -->
                  <div class="lab-s">Interface Role</div>
                  <div class="opt-row">
                    <div
                      v-for="role in roles"
                      :key="role.id"
                      class="ocard"
                      :class="{ sel: wizardData.role === role.id }"
                      @click="wizardData.role = role.id"
                    >
                      <h4>{{ role.name }}</h4>
                      <p>{{ role.description }}</p>
                    </div>
                  </div>

                  <!-- Manual Mode Selection -->
                  <div class="lab-s">Interface Mode</div>
                  <div class="opt-row">
                    <div
                      v-for="mode in modes"
                      :key="mode.id"
                      class="ocard"
                      :class="{ sel: wizardData.mode === mode.id }"
                      @click="selectMode(mode.id)"
                    >
                      <h4>{{ mode.name }}</h4>
                      <p>{{ mode.description }}</p>
                    </div>
                  </div>

                  <!-- Configuration Summary -->
                  <div class="summary">
                    <div class="st">Selected Configuration</div>
                    <p class="sl">Role: <b>{{ recommendedConfig.roleName }}</b> &nbsp;|&nbsp; Mode: <b>{{ recommendedConfig.modeName }}</b></p>
                    <div class="hr"></div>
                    <div class="nt">NAT Configuration: <span :style="{ color: recommendedConfig.natEnabled ? 'var(--teal)' : 'var(--fg-3)' }">{{ recommendedConfig.natStatus }}</span></div>
                    <p class="nd">{{ recommendedConfig.natExplanation }}</p>
                  </div>

                  <!-- What this means -->
                  <div class="explain">
                    <div class="eh">
                      <InformationCircleIcon /> What this means:
                    </div>
                    <ul>
                      <li v-for="point in recommendedConfig.keyPoints" :key="point">{{ point }}</li>
                    </ul>
                  </div>
                </div>

                <!-- Step 3: Network Configuration -->
                <div v-if="currentStep === 2" class="pane on">
                  <div class="step-h">
                    <h2>Network Configuration</h2>
                    <p>Configure the network settings for your interface.</p>
                  </div>

                  <!-- Agent Selection (Headless UI dropdown, restyled .dd) -->
                  <div class="nf">
                    <label class="flabel">Target Agent</label>
                    <Menu v-slot="{ open: ddOpen }" as="div" class="dd" :class="{ open: ddOpen, chosen: !!wizardData.agentId }">
                      <MenuButton class="dd-btn">
                        <span class="dd-val">{{ wizardData.agentId || 'Select an agent' }}</span>
                        <ChevronDownIcon class="dd-ar" aria-hidden="true" />
                      </MenuButton>
                      <transition
                        enter-active-class="transition ease-out duration-100"
                        enter-from-class="transform opacity-0 scale-95"
                        enter-to-class="transform opacity-100 scale-100"
                        leave-active-class="transition ease-in duration-75"
                        leave-from-class="transform opacity-100 scale-100"
                        leave-to-class="transform opacity-0 scale-95"
                      >
                        <MenuItems class="dd-menu" role="listbox">
                          <MenuItem v-for="agent in sortedAgents" :key="agent" v-slot="{ active }">
                            <div
                              role="option"
                              class="dd-opt"
                              :class="{ sel: wizardData.agentId === agent, 'dd-active': active }"
                              @click="wizardData.agentId = agent"
                            >
                              <span class="dd-dot"></span>
                              <span><b>{{ agent }}</b></span>
                              <CheckIcon class="dd-ck" aria-hidden="true" />
                            </div>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                    <div class="fhint">Agent where this interface will be created</div>
                  </div>

                  <div class="nf2">
                    <div class="nf">
                      <label class="flabel">Interface Name</label>
                      <input
                        id="interface-name"
                        v-model="wizardData.interfaceName"
                        type="text"
                        class="inp mono"
                        :class="{ err: wizardErrors.interfaceName }"
                        placeholder="wg0"
                        @blur="wizardErrors.interfaceName = validateInterfaceName(wizardData.interfaceName)"
                      />
                      <div v-if="!wizardErrors.interfaceName" class="fhint">
                        <span class="teal">{{ suggestAvailableInterfaceName() ? `Suggested: ${suggestAvailableInterfaceName()}` : 'Example: wg0, wg1, vpn0' }}</span>
                      </div>
                      <div v-else class="fhint err-text">{{ wizardErrors.interfaceName }}</div>
                    </div>

                    <div class="nf">
                      <label class="flabel">Listen Port</label>
                      <NumberInput
                        id="listen-port"
                        v-model="wizardData.listenPort"
                        placeholder="51820"
                        :min="0"
                        :max="65535"
                        :disabled="wizardData.mode === 'client'"
                        @blur="wizardErrors.listenPort = validateListenPort(wizardData.listenPort)"
                      />
                      <div v-if="!wizardErrors.listenPort" class="fhint">
                        <span class="teal">{{ wizardData.mode === 'client' ? 'Not required for client mode' : `Suggested: ${suggestedPort}` }}</span>
                      </div>
                      <div v-else class="fhint err-text">{{ wizardErrors.listenPort }}</div>
                    </div>
                  </div>

                  <div class="nf2">
                    <div class="nf">
                      <label class="flabel">IPv4 Interface Address (CIDR)</label>
                      <input
                        id="ipv4-address"
                        v-model="wizardData.ipv4Address"
                        type="text"
                        class="inp mono"
                        :class="{ err: wizardErrors.ipv4Address }"
                        placeholder="10.8.0.1/24"
                        @blur="wizardErrors.ipv4Address = validateIPv4Address(wizardData.ipv4Address)"
                      />
                      <div v-if="!wizardErrors.ipv4Address" class="fhint">Private IPv4 range for the VPN network</div>
                      <div v-else class="fhint err-text">{{ wizardErrors.ipv4Address }}</div>
                      <SubnetWarning :cidr="wizardData.ipv4Address" />
                    </div>

                    <div class="nf">
                      <label class="flabel">IPv6 Interface Address (CIDR) <span class="opt">(Optional)</span></label>
                      <input
                        id="ipv6-address"
                        v-model="wizardData.ipv6Address"
                        type="text"
                        class="inp mono"
                        :class="{ err: wizardErrors.ipv6Address }"
                        placeholder="fd00:cafe::/64"
                        @blur="wizardErrors.ipv6Address = wizardData.ipv6Address ? validateIPv6Address(wizardData.ipv6Address) : ''"
                      />
                      <div v-if="!wizardErrors.ipv6Address" class="fhint">Dual-stack VPN range (e.g. fd00::/64)</div>
                      <div v-else class="fhint err-text">{{ wizardErrors.ipv6Address }}</div>
                    </div>
                  </div>

                  <div class="nf" style="max-width: 380px;">
                    <label class="flabel">MTU (Maximum Transmission Unit)</label>
                    <div @focusout="wizardErrors.mtu = validateMTU(wizardData.mtu)">
                      <NumberInput
                        id="mtu"
                        v-model="wizardData.mtu"
                        :min="1280"
                        :max="9000"
                        :step="10"
                        placeholder="1420"
                      />
                    </div>
                    <div v-if="!wizardErrors.mtu" class="fhint">Recommended: 1420 bytes (1280–9000)</div>
                    <div v-else class="fhint warn-text">{{ wizardErrors.mtu }}</div>
                  </div>

                  <div class="divider"></div>

                  <div class="nf2">
                    <!-- Description -->
                    <div class="nf">
                      <label class="flabel">Description</label>
                      <input
                        v-model="wizardData.description"
                        type="text"
                        class="inp"
                        placeholder="Optional interface notes"
                      />
                      <div class="fhint">Optional notes for this interface</div>
                    </div>

                    <!-- Auto-Start -->
                    <div class="nf">
                      <label class="flabel">Auto-Start on Boot</label>
                      <div class="autorow">
                        <span
                          class="tg"
                          :class="{ on: wizardData.autostart }"
                          role="switch"
                          :aria-checked="wizardData.autostart"
                          @click="wizardData.autostart = !wizardData.autostart"
                        ></span>
                        <b>{{ wizardData.autostart ? 'Enabled' : 'Disabled' }}</b>
                      </div>
                      <div class="fhint">Automatically start this interface when the system boots</div>
                    </div>
                  </div>

                  <!-- AmneziaWG (DPI bypass) — self-contained section. Capability
                       gating uses the agent's awg_capable flag persisted at auth. -->
                  <div class="dpi-wrap">
                    <ObfuscationSection
                      v-model="wizardData.obfuscation"
                      :awg-capable="selectedAgentAWGCapable"
                    />
                  </div>
                </div>

                <!-- Step 4 (overlay-provider only): Provider Import -->
                <div v-if="currentStep === 3 && wizardData.role === 'overlay-provider'" class="pane on space-y-6">
                  <div class="step-h">
                    <h2>Overlay Providers</h2>
                    <p>Configure external VPN providers for multi-hop routing. Add at least one provider.</p>
                  </div>

                  <!-- Provider List Placeholder -->
                  <div class="rounded-lg border-2 border-dashed border-border p-6 text-center">
                    <ShareIcon class="mx-auto h-12 w-12 text-text-tertiary" />
                    <h3 class="mt-2 text-sm font-medium text-text">No providers configured</h3>
                    <p class="mt-1 text-sm text-text-secondary">
                      Overlay provider management will be available in the full implementation.
                    </p>
                    <div class="mt-4">
                      <button
                        type="button"
                        class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
                        @click="wizardData.overlayProviders = [{id: 'placeholder', name: 'Example Provider', country: 'US'}]"
                      >
                        Add Placeholder Provider
                      </button>
                    </div>
                  </div>

                  <!-- Selected Providers -->
                  <div v-if="wizardData.overlayProviders.length > 0" class="space-y-2">
                    <h4 class="text-sm font-medium text-text">Selected Providers</h4>
                    <div class="space-y-2">
                      <div
                        v-for="provider in wizardData.overlayProviders"
                        :key="provider.id"
                        class="flex items-center justify-between rounded-lg border border-border p-3"
                      >
                        <div>
                          <p class="text-sm font-medium text-text">{{ provider.name }}</p>
                          <p class="text-xs text-text-secondary">{{ provider.country }}</p>
                        </div>
                        <button
                          type="button"
                          @click="wizardData.overlayProviders = []"
                          class="text-error-600 hover:text-error-800 dark:text-error-400 dark:hover:text-error-300 text-sm"
                        >
                          Remove
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Step 5 (overlay-provider only): Routing Policy -->
                <div v-if="currentStep === 4 && wizardData.role === 'overlay-provider'" class="pane on space-y-6">
                  <div class="step-h">
                    <h2>Routing Policy</h2>
                    <p>Configure how providers are selected for routing your traffic.</p>
                  </div>

                  <!-- Selection Strategy -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-3">
                      Selection Strategy
                    </label>
                    <div class="space-y-2">
                      <div
                        v-for="strategy in ['manual', 'lowest_latency', 'country_preference', 'round_robin', 'random']"
                        :key="strategy"
                        class="relative flex cursor-pointer rounded-lg border p-3 hover:bg-surface-secondary/50 transition-colors"
                        :class="[
                          wizardData.routingPolicy.selectionStrategy === strategy
                            ? 'border-primary-600 dark:border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                            : 'border-border'
                        ]"
                        @click="wizardData.routingPolicy.selectionStrategy = strategy"
                      >
                        <div class="flex flex-1 items-center justify-between">
                          <span class="text-sm font-medium text-text capitalize">
                            {{ strategy.replace('_', ' ') }}
                          </span>
                          <CheckIcon
                            v-if="wizardData.routingPolicy.selectionStrategy === strategy"
                            class="h-5 w-5 text-primary-600 dark:text-primary-400"
                          />
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Rotation Interval -->
                  <div>
                    <label for="rotation-interval" class="block text-sm font-medium text-text">
                      Rotation Interval (minutes, 0 = disabled)
                    </label>
                    <div class="mt-1">
                      <NumberInput
                        id="rotation-interval"
                        v-model="wizardData.routingPolicy.rotationIntervalMinutes"
                        :min="0"
                        :max="1440"
                        placeholder="0"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-secondary">
                      Automatically rotate providers every N minutes (0 to disable)
                    </p>
                  </div>
                </div>

                <!-- Review Step (always last) -->
                <div v-if="currentStep === steps.length - 1" class="pane on">
                  <div class="step-h">
                    <h2>Review Configuration</h2>
                    <p>Please review your configuration before creating the interface.</p>
                  </div>

                  <div class="rev">
                    <div class="r">
                      <div class="k">Use Case</div>
                      <div class="v">{{ useCases.find(uc => uc.id === wizardData.useCase)?.title || '—' }}</div>
                    </div>
                    <div class="r">
                      <div class="k">Target Agent</div>
                      <div class="v">{{ wizardData.agentId || '—' }}</div>
                    </div>
                    <div class="r">
                      <div class="k">Interface Role</div>
                      <div class="v">{{ recommendedConfig.roleName }}</div>
                    </div>
                    <div class="r">
                      <div class="k">Interface Mode</div>
                      <div class="v">{{ recommendedConfig.modeName }}</div>
                    </div>
                    <div class="r">
                      <div class="k">Interface Name</div>
                      <div class="v">{{ wizardData.interfaceName }}</div>
                    </div>
                    <div class="r">
                      <div class="k">Listen Port</div>
                      <div class="v">{{ wizardData.listenPort || 'Not set (client mode)' }}</div>
                    </div>
                    <div class="r">
                      <div class="k">IPv4 Address</div>
                      <div class="v">{{ wizardData.ipv4Address }}</div>
                    </div>
                    <div v-if="wizardData.ipv6Address" class="r">
                      <div class="k">IPv6 Address</div>
                      <div class="v">{{ wizardData.ipv6Address }}</div>
                    </div>
                    <div class="r">
                      <div class="k">MTU</div>
                      <div class="v">{{ wizardData.mtu }} bytes</div>
                    </div>
                    <div class="r">
                      <div class="k">NAT Status</div>
                      <div class="v"><span class="badge">{{ recommendedConfig.natStatus }}</span></div>
                    </div>
                    <div class="r">
                      <div class="k">Auto-Start</div>
                      <div class="v"><span class="badge">{{ wizardData.autostart ? 'Enabled' : 'Disabled' }}</span></div>
                    </div>
                    <div class="r">
                      <div class="k">Obfuscation</div>
                      <div class="v"><span class="badge">{{ wizardData.obfuscation.obfuscation_enabled ? 'AmneziaWG' : 'Disabled' }}</span></div>
                    </div>
                    <div v-if="wizardData.description" class="r">
                      <div class="k">Description</div>
                      <div class="v">{{ wizardData.description }}</div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="foot">
                <span class="left">step <b>{{ currentStep + 1 }}</b> of {{ steps.length }} · {{ steps[currentStep]?.name }}</span>
                <div class="btns">
                  <button
                    v-if="currentStep === 0"
                    type="button"
                    class="btn btn-ghost"
                    @click="closeWizard"
                  >
                    Cancel
                  </button>
                  <button
                    v-if="currentStep > 0"
                    type="button"
                    class="btn btn-ghost"
                    @click="prevStep"
                  >
                    Back
                  </button>
                  <button
                    v-if="currentStep < steps.length - 1"
                    type="button"
                    class="btn btn-primary"
                    :disabled="!canProceed"
                    @click="nextStep"
                  >
                    Continue
                  </button>
                  <button
                    v-else
                    type="button"
                    class="btn btn-primary"
                    @click="completeWizard"
                  >
                    <CheckIcon /> Create Interface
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
import { ref, computed, onMounted, onBeforeUnmount, nextTick, watch } from 'vue'
import { Dialog, DialogPanel, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  CheckIcon,
  InformationCircleIcon,
  GlobeAltIcon,
  ServerIcon,
  ShareIcon,
  ArrowsRightLeftIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  Cog6ToothIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { useInterfaceValidation } from '@/composables/useInterfaceValidation.js'
import NumberInput from '@/components/ui/NumberInput.vue'
import SubnetWarning from '@/components/ui/SubnetWarning.vue'
import ObfuscationSection from '@/components/interfaces/ObfuscationSection.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    // String-array of agent IDs, used to render the picker.
    type: Array,
    default: () => []
  },
  agentDetails: {
    // Array of full agent objects, each carrying { id, name, awg_capable, ... }.
    // Used to look up the selected agent's AmneziaWG capability and disable
    // the obfuscation toggle when the kernel module is not loaded on that host.
    // Optional — if empty, the wizard falls back to optimistic-true (toggle
    // remains operable; server-side validates on apply).
    type: Array,
    default: () => []
  },
  existingInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'complete'])

// Alphabetically-sorted copy of the agent list for the picker (A->Z,
// case-insensitive). Copies first so the prop array is never mutated.
const sortedAgents = computed(() =>
  [...(props.agents ?? [])].sort((a, b) =>
    String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true })
  )
)

// AmneziaWG capability for the currently-selected agent.
//
// `agents` is a string-array (just IDs, used to render the picker list).
// `agentDetails` carries the full agent objects from the parent, including
// `awg_capable`. We look up the selected agent's capability and propagate
// it to the ObfuscationSection — the toggle is interactive only on hosts
// where the AmneziaWG kernel module is loaded. If no detail is available
// for the selected ID we fall back to `false` (safe default: disabled
// toggle, tooltip explaining the host requirement).
const selectedAgentAWGCapable = computed(() => {
  const selected = wizardData.value.agentId
  if (!selected) return false
  if (!Array.isArray(props.agentDetails) || props.agentDetails.length === 0) {
    // No detail array passed → fall back to optimistic true so the toggle
    // remains operable. Server-side adapter still rejects non-capable agents.
    return true
  }
  const match = props.agentDetails.find(a => (a?.id || a?.name) === selected)
  if (!match) return false
  return match.awg_capable === true
})

const currentStep = ref(0)
// Dynamic steps based on interface role
// Dynamic steps - extra steps only for overlay-provider
const steps = computed(() => {
  const baseSteps = [
    { id: 'use-case', name: tr('Use Case') },
    { id: 'config', name: tr('Configuration') },
    { id: 'network', name: tr('Network') }
  ]

  // Add overlay-specific steps ONLY for overlay-provider role
  if (wizardData.value.role === 'overlay-provider') {
    baseSteps.push(
      { id: 'providers', name: tr('Providers') },
      { id: 'policy', name: tr('Policy') }
    )
  }

  baseSteps.push({ id: 'review', name: tr('Review') })
  return baseSteps
})

// Initialize validation composable FIRST. The current-agent accessor is
// a function (wizardData is defined below — function evaluates lazily).
const existingInterfacesRef = computed(() => props.existingInterfaces)
const {
  errors,
  suggestAvailablePort,
  suggestAvailableInterfaceName,
  validateInterfaceName,
  validateListenPort,
  validateIPv4Address,
  validateIPv6Address,
  validateMTU,
  validateDNS
} = useInterfaceValidation(existingInterfacesRef, () => wizardData.value?.agentId || null)

// Computed: Suggested port (reactive to interface changes)
const suggestedPort = computed(() => suggestAvailablePort() || 51820)

// Now we can use suggestAvailablePort
const wizardData = ref({
  useCase: null,
  agentId: '',
  role: 'server',
  mode: 'server',
  interfaceName: 'wg0',
  listenPort: suggestedPort.value,
  ipv4Address: '10.8.0.1/24',
  ipv6Address: '',
  mtu: 1420,
  natConfig: {
    enableIPv4NAT: true,
    enableIPv6NAT: false
  },
  // Overlay-specific fields (only used for overlay-provider role)
  overlayProviders: [],
  routingPolicy: {
    selectionStrategy: 'manual',
    preferredCountries: [],
    rotationIntervalMinutes: 0
  },
  // Essential advanced options
  description: '',
  autostart: true,
  // AmneziaWG obfuscation (DPI bypass). When obfuscation_enabled=false
  // the agent runs vanilla wg-quick; when true it runs awg-quick with
  // the rendered AWG fields inside the [Interface] block. obfuscation
  // is the v-model shape ObfuscationSection expects.
  obfuscation: {
    obfuscation_enabled: false,
    obfuscation_config: null,
  },
})

// Track validation errors for wizard fields
const wizardErrors = ref({
  interfaceName: '',
  listenPort: '',
  ipv4Address: '',
  ipv6Address: '',
  mtu: '',
  dns: ''
})

const roles = [
  {
    id: 'server',
    name: tr('Server'),
    description: tr('VPN server accepting client connections')
  },
  {
    id: 'routing',
    name: tr('Routing'),
    description: tr('Network router forwarding traffic')
  },
  {
    id: 'overlay',
    name: tr('Overlay'),
    description: tr('Mesh network participant')
  }
]

const modes = [
  {
    id: 'server',
    name: tr('Server'),
    description: tr('Accepts incoming connections only')
  },
  {
    id: 'client',
    name: tr('Client'),
    description: tr('Initiates outgoing connections only')
  },
  {
    id: 'hybrid',
    name: tr('Hybrid'),
    description: tr('Both accepts and initiates connections')
  }
]

const useCases = [
  {
    id: 'vpn-server',
    title: tr('VPN Server'),
    description: tr('Provide VPN access to remote clients for secure internet browsing'),
    icon: GlobeAltIcon,
    badge: tr('Most Common'),
    badgeClass: 'bg-primary-50 dark:bg-primary-900/20 text-info-700 dark:text-info-400 ring-info-600/20',
    tagClass: 'common',
    role: 'server',
    mode: 'server'
  },
  {
    id: 'site-to-site',
    title: tr('Site-to-Site VPN'),
    description: tr('Connect two office networks transparently without NAT'),
    icon: ArrowsRightLeftIcon,
    badge: tr('Enterprise'),
    badgeClass: 'bg-primary-50 dark:bg-primary-900/20 text-secondary-700 dark:text-secondary-400 ring-secondary-600/20',
    tagClass: 'enterprise',
    role: 'routing',
    mode: 'hybrid'
  },
  {
    id: 'mesh-network',
    title: tr('Mesh Network Node'),
    description: tr('Join a mesh VPN as a peer node for distributed networking'),
    icon: ShareIcon,
    badge: tr('Advanced'),
    badgeClass: 'bg-primary-50 dark:bg-primary-900/20 text-success-700 dark:text-success-400 ring-success-600/20',
    tagClass: 'advanced',
    role: 'overlay',
    mode: 'hybrid'
  },
  {
    id: 'exit-node',
    title: tr('Exit Node'),
    description: tr('Route traffic from mesh network to internet as exit point'),
    icon: ServerIcon,
    badge: tr('Specialized'),
    badgeClass: 'bg-primary-50 dark:bg-primary-900/20 text-warning-700 dark:text-warning-400 ring-warning-600/20',
    tagClass: 'special',
    role: 'overlay',
    mode: 'client'
  },
  {
    id: 'overlay-provider',
    title: tr('Overlay VPN Provider'),
    description: tr('Multi-hop VPN with automatic provider selection and rotation'),
    icon: ShareIcon,
    badge: tr('Multi-Hop'),
    badgeClass: 'bg-primary-50 dark:bg-primary-900/20 text-secondary-700 dark:text-secondary-400 ring-secondary-600/20',
    tagClass: 'multihop',
    role: 'overlay-provider',
    mode: 'client'
  }
]

const recommendedConfig = computed(() => {
  const role = wizardData.value.role
  const mode = wizardData.value.mode

  // Role names and explanations
  const roleInfo = {
    server: {
      name: tr('Server'),
      explanation: tr('Acts as a VPN server, accepting connections from clients and providing internet access.')
    },
    routing: {
      name: tr('Routing'),
      explanation: tr('Functions as a network router, forwarding traffic between sites without modification.')
    },
    overlay: {
      name: tr('Overlay'),
      explanation: tr('Participates in a mesh network, forwarding traffic between peers.')
    },
    'overlay-provider': {
      name: tr('Overlay Provider'),
      explanation: tr('Uses external VPN providers for multi-hop routing with automatic provider selection.')
    }
  }

  // Mode names and explanations
  const modeInfo = {
    server: {
      name: tr('Server Mode'),
      explanation: tr('Listens on a port for incoming client connections. Clients will connect to this interface.')
    },
    client: {
      name: tr('Client Mode'),
      explanation: tr('Initiates outgoing connections only. Does not accept incoming connections.')
    },
    hybrid: {
      name: tr('Hybrid Mode'),
      explanation: tr('Both listens for connections and connects to remote peers. Enables bidirectional communication.')
    }
  }

  // NAT configuration based on Role+Mode
  let natEnabled = false
  let natExplanation = ''
  let keyPoints = []

  if (role === 'server') {
    // Server role: Always NAT (all modes)
    natEnabled = true
    natExplanation = tr('NAT is enabled to route client traffic to the internet. All client traffic appears to come from the server.')
    keyPoints = [
      tr('Clients can browse the internet through this server'),
      tr('Server IP masquerades client traffic'),
      tr('Ideal for remote work and secure browsing')
    ]
  } else if (role === 'routing') {
    // Routing role: Never NAT (all modes)
    natEnabled = false
    natExplanation = tr('NAT is disabled to preserve source IPs. Networks can communicate transparently as if on same LAN.')
    keyPoints = [
      tr('Connects networks directly'),
      tr('Preserves original source IP addresses'),
      tr('Networks appear as one unified network')
    ]
  } else if (role === 'overlay') {
    // Overlay role: Selective NAT (only client mode)
    if (mode === 'client') {
      natEnabled = true
      natExplanation = tr('NAT is enabled for internet routing. Mesh traffic destined for internet is masqueraded through this node.')
      keyPoints = [
        tr('Provides internet access to mesh'),
        tr('Acts as gateway node'),
        tr('Selective NAT only for internet traffic')
      ]
    } else {
      natEnabled = false
      natExplanation = tr('No NAT for peer-to-peer mesh communication. Peers communicate directly using their VPN addresses.')
      keyPoints = [
        tr('Equal peer in mesh network'),
        tr('Can forward traffic between peers'),
        tr('No central authority or server')
      ]
    }
  } else if (role === 'overlay-provider') {
    // Overlay Provider: NAT enabled for multi-hop routing
    natEnabled = true
    natExplanation = tr('NAT is enabled to route traffic through external VPN providers. Multi-hop connection for enhanced privacy.')
    keyPoints = [
      tr('Routes traffic through multiple VPN hops'),
      tr('Automatic provider selection and rotation'),
      tr('Enhanced privacy and anonymity')
    ]
  }

  return {
    roleName: roleInfo[role]?.name || role,
    roleExplanation: roleInfo[role]?.explanation || '',
    modeName: modeInfo[mode]?.name || mode,
    modeExplanation: modeInfo[mode]?.explanation || '',
    natStatus: natEnabled ? tr('Enabled') : tr('Disabled'),
    natEnabled,
    natExplanation,
    keyPoints
  }
})

const canProceed = computed(() => {
  if (currentStep.value === 0) {
    return wizardData.value.useCase !== null
  }
  if (currentStep.value === 2) {
    // Check that all required fields are filled AND no validation errors exist
    const hasRequiredFields = wizardData.value.agentId && wizardData.value.interfaceName && wizardData.value.ipv4Address
    const hasNoErrors = !wizardErrors.value.interfaceName &&
                        !wizardErrors.value.listenPort &&
                        !wizardErrors.value.ipv4Address &&
                        !wizardErrors.value.ipv6Address
    return hasRequiredFields && hasNoErrors
  }
  // Step 3: Providers (only for overlay-provider)
  if (currentStep.value === 3 && wizardData.value.role === 'overlay-provider') {
    return wizardData.value.overlayProviders.length > 0
  }
  // Step 4: Policy (only for overlay-provider) - always can proceed
  if (currentStep.value === 4 && wizardData.value.role === 'overlay-provider') {
    return true
  }
  return true
})

const selectUseCase = (useCaseId) => {
  wizardData.value.useCase = useCaseId
  const useCase = useCases.find(uc => uc.id === useCaseId)
  if (useCase) {
    wizardData.value.role = useCase.role
    wizardData.value.mode = useCase.mode

    // Update listen port based on mode
    if (useCase.mode === 'client') {
      wizardData.value.listenPort = 0
    } else if (!wizardData.value.listenPort) {
      wizardData.value.listenPort = suggestedPort.value
    }
  }
}

const selectMode = (modeId) => {
  wizardData.value.mode = modeId

  // Update listen port based on mode
  if (modeId === 'client') {
    wizardData.value.listenPort = 0
  } else if (!wizardData.value.listenPort || wizardData.value.listenPort === 0) {
    wizardData.value.listenPort = suggestedPort.value
  }
}

const nextStep = () => {
  if (canProceed.value && currentStep.value < steps.value.length - 1) {
    currentStep.value++
  }
}

const prevStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

// Allow jumping back to an already-visited step (or step 1 once a use case is
// chosen) by clicking the rail. Never skips forward past unvisited steps.
const goToStep = (stepIdx) => {
  if (stepIdx <= currentStep.value || (stepIdx === 1 && wizardData.value.useCase !== null)) {
    currentStep.value = stepIdx
  }
}

// ---- Rail progress line geometry --------------------------------------------
// The rail draws a base line and a teal "fill" line that grows as steps advance.
// The mockup insets the line 60px on each side (matching the .rstep centers).
const railEl = ref(null)
const railWidth = ref(0)
const RAIL_INSET = 60

const measureRail = () => {
  if (railEl.value) {
    railWidth.value = railEl.value.clientWidth
  }
}

onMounted(() => {
  measureRail()
  window.addEventListener('resize', measureRail)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', measureRail)
})

// Re-measure when the dialog opens (it mounts inside TransitionRoot, so the
// panel may have had zero width at onMounted) and whenever the step set or the
// current step changes (overlay-provider role adds/removes rail steps).
watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      nextTick(measureRail)
    }
  }
)
watch(
  () => steps.value.length,
  () => nextTick(measureRail)
)

const railLineStyle = computed(() => ({
  left: `${RAIL_INSET}px`,
  right: `${RAIL_INSET}px`
}))

const railFillStyle = computed(() => {
  const lastIdx = steps.value.length - 1
  const usable = Math.max(railWidth.value - RAIL_INSET * 2, 0)
  const frac = lastIdx > 0 ? currentStep.value / lastIdx : 0
  return {
    left: `${RAIL_INSET}px`,
    width: `${usable * frac}px`
  }
})

const closeWizard = () => {
  currentStep.value = 0
  wizardData.value = {
    useCase: null,
    agentId: '',
    role: 'server',
    mode: 'server',
    interfaceName: 'wg0',
    listenPort: suggestedPort.value,
    ipv4Address: '10.8.0.1/24',
    ipv6Address: '',
    mtu: 1420,
    natConfig: {
      enableIPv4NAT: true,
      enableIPv6NAT: false
    },
    overlayProviders: [],
    routingPolicy: {
      selectionStrategy: 'manual',
      preferredCountries: [],
      rotationIntervalMinutes: 0
    },
    description: '',
    autostart: true,
    // Must be restored too: completeWizard reads obfuscation.* and the
    // second interface created in the same session crashed without it.
    obfuscation: {
      obfuscation_enabled: false,
      obfuscation_config: null,
    },
  }
  emit('close')
}

const completeWizard = () => {
  // Build address array with IPv4 and optionally IPv6
  const addresses = [wizardData.value.ipv4Address]
  if (wizardData.value.ipv6Address) {
    addresses.push(wizardData.value.ipv6Address)
  }

  // Map overlay-provider to overlay for backend compatibility
  // Backend only supports: server, routing, overlay
  const backendRole = wizardData.value.role === 'overlay-provider' ? 'overlay' : wizardData.value.role

  emit('complete', {
    agent_id: wizardData.value.agentId,
    interface_name: wizardData.value.interfaceName,
    interface_role: backendRole,
    interface_mode: wizardData.value.mode,
    listen_port: wizardData.value.listenPort,
    address: addresses,
    dns: [],
    mtu: wizardData.value.mtu,
    // A NAT role with an IPv6 range needs IPv6 NAT too, otherwise IPv6
    // clients get an address but no route out. The wizard has no separate
    // switch for it, so the IPv6 address decides.
    nat_config: recommendedConfig.value.natEnabled ? {
      enable_ipv4_nat: wizardData.value.natConfig.enableIPv4NAT,
      enable_ipv6_nat: wizardData.value.natConfig.enableIPv6NAT || !!wizardData.value.ipv6Address
    } : {
      enable_ipv4_nat: false,
      enable_ipv6_nat: false
    },
    // Essential advanced options
    description: wizardData.value.description || '',
    autostart: wizardData.value.autostart,
    // AmneziaWG (DPI bypass) — flat in the payload as the gateway API
    // expects. When obfuscation_enabled is false, the agent runs the
    // vanilla wg-quick path (byte-identical to pre-AWG behaviour).
    obfuscation_enabled: wizardData.value.obfuscation.obfuscation_enabled,
    obfuscation_config: wizardData.value.obfuscation.obfuscation_config,
  })
  closeWizard()
}
</script>

<style scoped>
/* Console "wizard" reskin. Most design tokens (--teal, --line, --card, etc.)
   come from the global admin-kit theme. These three are not globally defined,
   so they are hardcoded here per the design spec. */
.dlg {
  --surface-3: rgba(127, 127, 127, .10);
  --ink-2: #0c1418;
  --teal-2: #19e0bd;
}

/* ===== SCRIM ===== */
.scrim {
  position: fixed;
  inset: 0;
  background: rgba(4, 8, 11, .7);
  backdrop-filter: blur(4px);
}

/* ===== DIALOG ===== */
.dlg {
  position: relative;
  z-index: 1;
  width: 1100px;
  max-width: 100%;
  border: 1px solid var(--line-2);
  border-radius: 22px;
  background: var(--card);
  box-shadow: 0 50px 120px -40px rgba(0, 0, 0, .9), 0 0 0 1px rgba(0, 205, 171, .05);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  text-align: left;
}

/* ===== HEADER ===== */
.wiz-head {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 24px 40px;
  border-bottom: 1px solid var(--line);
  position: relative;
  background: radial-gradient(120% 200% at 92% 0%, rgba(0, 205, 171, .06), transparent 55%);
}
.wiz-head::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: linear-gradient(90deg, var(--teal), transparent 70%);
  opacity: .7;
}
.wiz-head .gi {
  width: 46px;
  height: 46px;
  border-radius: 12px;
  background: rgba(0, 205, 171, .1);
  border: 1px solid var(--line-teal);
  color: var(--teal);
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.wiz-head .gi :deep(svg) { width: 24px; height: 24px; }
.wiz-head .k {
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: .16em;
  text-transform: uppercase;
  color: var(--teal);
  display: block;
  margin-bottom: 7px;
}
.wiz-head .k .br { color: var(--fg-4); }
.wiz-title {
  font-size: 21px;
  font-weight: 700;
  letter-spacing: -.015em;
  margin: 0;
  line-height: 1.15;
  color: var(--fg);
}
.wiz-sub {
  font-size: 13.5px;
  color: var(--fg-2);
  margin: 6px 0 0;
  line-height: 1.5;
}
.wiz-head .x {
  position: absolute;
  top: 22px;
  right: 24px;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  border: 1px solid var(--line-2);
  background: transparent;
  color: var(--fg-3);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}
.wiz-head .x:hover { border-color: var(--line-teal); color: var(--teal); }
.wiz-head .x :deep(svg) { width: 17px; height: 17px; }

/* ===== RAIL ===== */
.rail {
  position: relative;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  padding: 26px 60px 22px;
  border-bottom: 1px solid var(--line);
  background: radial-gradient(120% 200% at 50% -40%, rgba(0, 205, 171, .06), transparent 55%);
}
.rstep {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 9px;
  flex: 1;
  z-index: 2;
  cursor: pointer;
}
.rstep .dot {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  border: 2px solid var(--line-2);
  background: var(--card);
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: var(--mono);
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-4);
  transition: .3s;
}
.rstep .lab {
  font-size: 13px;
  color: var(--fg-4);
  font-weight: 500;
  transition: .3s;
}
.rstep.active .dot {
  border-color: var(--teal);
  color: var(--teal);
  box-shadow: 0 0 0 4px rgba(0, 205, 171, .14);
}
.rstep.active .lab { color: var(--fg); }
.rstep.done .dot {
  border-color: var(--teal);
  background: var(--teal);
  color: var(--ink-2);
}
.rstep.done .lab { color: var(--fg-2); }
.rstep .dot :deep(svg) { width: 17px; height: 17px; }
.rline {
  position: absolute;
  top: 43px;
  height: 2px;
  background: var(--line-2);
  z-index: 1;
  transition: .4s;
}
.rline.fill { background: var(--teal); }

/* ===== BODY ===== */
.body {
  padding: 28px 40px;
  min-height: 440px;
}
.step-h h2 {
  font-size: 23px;
  font-weight: 700;
  letter-spacing: -.018em;
  margin: 0;
  color: var(--fg);
}
.step-h p {
  font-size: 14px;
  color: var(--fg-2);
  margin: 8px 0 26px;
  max-width: 70ch;
}
.pane.on { animation: fade .35s ease; }
@keyframes fade {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: none; }
}

/* use-case cards */
.uc-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}
.uc {
  position: relative;
  border: 1px solid var(--line-2);
  border-radius: 16px;
  background: var(--surface-2);
  padding: 22px;
  cursor: pointer;
  transition: .22s;
}
.uc:hover { border-color: var(--line-teal); transform: translateY(-2px); }
.uc.sel {
  border-color: var(--teal);
  background: rgba(0, 205, 171, .06);
  box-shadow: 0 0 0 1px var(--teal), 0 16px 36px -22px rgba(0, 205, 171, .5);
}
.uc .ti {
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: rgba(0, 205, 171, .1);
  color: var(--teal);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 14px;
}
.uc .ti :deep(svg) { width: 24px; height: 24px; }
.uc h4 {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: -.01em;
  margin: 0 0 7px;
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--fg);
}
.uc p {
  font-size: 13px;
  line-height: 1.5;
  color: var(--fg-3);
  margin: 0 0 14px;
}
.uc .tag {
  display: inline-block;
  font-family: var(--mono);
  font-size: 11px;
  font-weight: 600;
  padding: 4px 11px;
  border-radius: 8px;
  border: 1px solid;
}
.tag.common { color: var(--teal); background: rgba(0, 205, 171, .1); border-color: var(--line-teal); }
.tag.enterprise { color: #7fd0ff; background: rgba(59, 130, 246, .12); border-color: rgba(59, 130, 246, .3); }
.tag.advanced { color: var(--teal); background: rgba(0, 205, 171, .08); border-color: var(--line-teal); }
.tag.special { color: var(--warn-fg); background: rgba(245, 158, 11, .12); border-color: rgba(245, 158, 11, .32); }
.tag.multihop { color: #9b9df5; background: rgba(99, 102, 241, .12); border-color: rgba(99, 102, 241, .3); }
.uc .chk {
  position: absolute;
  top: 18px;
  right: 18px;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: var(--teal);
  color: var(--ink-2);
  display: none;
  align-items: center;
  justify-content: center;
}
.uc.sel .chk { display: flex; }
.uc .chk :deep(svg) { width: 14px; height: 14px; }

/* option cards (role/mode) */
.lab-s {
  font-size: 14px;
  font-weight: 700;
  margin: 0 0 12px;
  color: var(--fg);
}
.opt-row {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 14px;
  margin-bottom: 26px;
}
.ocard {
  position: relative;
  border: 1px solid var(--line-2);
  border-radius: 13px;
  background: var(--surface-2);
  padding: 16px 18px;
  cursor: pointer;
  transition: .2s;
}
.ocard:hover { border-color: var(--line-teal); }
.ocard.sel {
  border-color: var(--teal);
  background: rgba(0, 205, 171, .07);
  box-shadow: 0 0 0 1px var(--teal);
}
.ocard h4 {
  font-size: 15px;
  font-weight: 600;
  margin: 0 0 5px;
  color: var(--fg);
}
.ocard p {
  font-size: 12.5px;
  line-height: 1.45;
  color: var(--fg-3);
  margin: 0;
}

/* summary + explainer */
.summary {
  border: 1px solid var(--line-teal);
  border-radius: 16px;
  background: rgba(0, 205, 171, .05);
  padding: 22px 24px;
  margin-bottom: 18px;
}
.summary .st {
  font-size: 15px;
  font-weight: 700;
  margin: 0 0 8px;
  color: var(--fg);
}
.summary .sl {
  font-family: var(--mono);
  font-size: 13px;
  color: var(--fg-2);
  margin: 0;
}
.summary .sl b { color: var(--teal); font-weight: 600; }
.summary .hr { height: 1px; background: var(--line); margin: 18px 0; }
.summary .nt {
  font-size: 14px;
  font-weight: 700;
  margin: 0 0 6px;
  color: var(--fg);
}
.summary .nd {
  font-size: 13px;
  color: var(--fg-2);
  line-height: 1.55;
  margin: 0;
}
.explain {
  border: 1px solid var(--line);
  border-radius: 16px;
  background: var(--surface-2);
  padding: 20px 24px;
}
.explain .eh {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 12px;
  color: var(--fg);
}
.explain .eh :deep(svg) { width: 18px; height: 18px; color: var(--teal); }
.explain ul {
  margin: 0;
  padding-left: 4px;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 9px;
}
.explain li {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  font-size: 13.5px;
  color: var(--teal);
  line-height: 1.45;
}
.explain li::before {
  content: "";
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--teal);
  margin-top: 7px;
  flex: none;
}

/* network form */
.flabel {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: var(--fg);
  margin-bottom: 8px;
}
.flabel .opt { color: var(--fg-4); font-weight: 400; }
.fhint {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
  margin-top: 7px;
}
.fhint .teal { color: var(--teal); }
.fhint.err-text { color: var(--danger-fg); }
.fhint.warn-text { color: var(--warn-fg); }
.inp {
  width: 100%;
  font-family: var(--sans);
  font-size: 14.5px;
  color: var(--fg);
  background: var(--surface-2);
  border: 1px solid var(--line-2);
  border-radius: 11px;
  padding: 12px 14px;
  outline: none;
  transition: .2s;
}
.inp.mono { font-family: var(--mono); font-size: 13.5px; }
.inp::placeholder { color: var(--fg-4); }
.inp:focus { border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.inp.err { border-color: var(--danger); box-shadow: 0 0 0 3px rgba(238, 66, 61, .14); }
.nf { margin-bottom: 22px; }
.nf2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 22px;
}
.tg {
  width: 44px;
  height: 25px;
  border-radius: 9999px;
  background: var(--surface-3);
  position: relative;
  cursor: pointer;
  transition: .2s;
  border: 1px solid var(--line);
  flex: none;
  display: inline-block;
  vertical-align: middle;
}
.tg.on { background: var(--teal); border-color: var(--teal); }
.tg::after {
  content: "";
  position: absolute;
  top: 2px;
  left: 2px;
  width: 19px;
  height: 19px;
  border-radius: 50%;
  background: #fff;
  transition: .2s;
  box-shadow: 0 1px 3px rgba(0, 0, 0, .4);
}
.tg.on::after { left: 21px; }
.autorow { display: flex; align-items: center; gap: 12px; }
.autorow b { font-size: 14px; color: var(--fg); }
.divider { height: 1px; background: var(--line); margin: 24px 0; }
.dpi-wrap { margin-top: 24px; }

/* review table */
.rev {
  border: 1px solid var(--line);
  border-radius: 16px;
  overflow: hidden;
  background: var(--surface-2);
}
.rev .r {
  display: grid;
  grid-template-columns: 230px 1fr;
  border-bottom: 1px solid var(--line);
}
.rev .r:last-child { border-bottom: 0; }
.rev .k {
  padding: 15px 22px;
  font-size: 14px;
  font-weight: 600;
  color: var(--fg-2);
}
.rev .v {
  padding: 15px 22px;
  font-family: var(--mono);
  font-size: 14px;
  color: var(--fg);
}
.rev .v .badge {
  font-family: var(--mono);
  font-size: 11px;
  font-weight: 600;
  color: var(--teal);
  background: rgba(0, 205, 171, .12);
  border: 1px solid var(--line-teal);
  border-radius: 7px;
  padding: 4px 10px;
}

/* footer */
.foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 40px;
  border-top: 1px solid var(--line);
  background: var(--surface-2);
}
.foot .left {
  font-family: var(--mono);
  font-size: 11.5px;
  color: var(--fg-4);
}
.foot .left b { color: var(--teal); }
.foot .btns { display: flex; gap: 12px; }
.btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-family: var(--sans);
  font-weight: 600;
  font-size: 14px;
  border: 0;
  cursor: pointer;
  border-radius: 11px;
  padding: 11px 22px;
  transition: .2s;
}
.btn-ghost { background: transparent; color: var(--fg); border: 1px solid var(--line-2); }
.btn-ghost:hover { border-color: var(--line-teal); }
.btn-primary {
  background: var(--teal);
  color: var(--ink-2);
  box-shadow: 0 10px 24px -10px rgba(0, 205, 171, .6);
}
.btn-primary:hover { background: var(--teal-2); transform: translateY(-1px); }
.btn-primary:disabled { opacity: .45; cursor: not-allowed; box-shadow: none; transform: none; }
.btn :deep(svg) { width: 16px; height: 16px; }

/* ===== HEADLESS DROPDOWN (.dd) ===== */
.dd { position: relative; }
.dd-btn {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-family: var(--sans);
  font-size: 14.5px;
  color: var(--fg);
  background: var(--surface-2);
  border: 1px solid var(--line-2);
  border-radius: 11px;
  padding: 12px 14px;
  cursor: pointer;
  transition: .2s;
  text-align: left;
}
.dd-btn:hover { border-color: var(--line-teal); }
.dd.open .dd-btn { border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.dd-val { color: var(--fg-4); font-family: var(--mono); font-size: 13.5px; }
.dd.chosen .dd-val { color: var(--fg); }
.dd-ar { width: 15px; height: 15px; color: var(--fg-3); flex: none; transition: transform .2s; }
.dd.open .dd-ar { transform: rotate(180deg); color: var(--teal); }
.dd-menu {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  right: 0;
  z-index: 20;
  background: var(--card);
  border: 1px solid var(--line-2);
  border-radius: 13px;
  padding: 6px;
  box-shadow: 0 24px 50px -20px rgba(0, 0, 0, .85), 0 0 0 1px rgba(0, 205, 171, .04);
  max-height: 260px;
  overflow: auto;
}
.dd-opt {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 11px 12px;
  border-radius: 9px;
  cursor: pointer;
  transition: .15s;
}
.dd-opt:hover,
.dd-opt.dd-active { background: rgba(0, 205, 171, .08); }
.dd-opt .dd-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--ok-fg);
  box-shadow: 0 0 6px var(--ok-fg);
  flex: none;
}
.dd-opt b { font-family: var(--mono); font-size: 13px; font-weight: 600; color: var(--fg); display: block; }
.dd-opt small { font-family: var(--mono); font-size: 11px; color: var(--fg-4); }
.dd-opt .dd-ck { width: 16px; height: 16px; color: var(--teal); margin-left: auto; flex: none; opacity: 0; transition: .15s; }
.dd-opt.sel { background: rgba(0, 205, 171, .1); }
.dd-opt.sel .dd-ck { opacity: 1; }

@media (max-width: 820px) {
  .uc-grid, .opt-row, .nf2 { grid-template-columns: 1fr; }
  .rail { padding: 22px 24px 18px; }
  .body { padding: 24px; }
  .wiz-head, .foot { padding-left: 24px; padding-right: 24px; }
}
</style>
