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
                  <StrongSwanIcon />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> IPSEC / IKEV2 · SETUP WIZARD <span class="br">]</span></span>
                  <h2 class="wiz-title">Create IPSec/IKEv2 Interface</h2>
                  <p class="wiz-sub">Guided strongSwan setup with a live swanctl.conf preview.</p>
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
                  @click="stepIdx <= currentStep && goToStep(stepIdx)"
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

              <!-- Grid: form pane + live preview pane -->
              <div class="dlg-grid">
                <div class="form-pane">
                  <!-- STEP 1: BASIC -->
                  <div v-if="currentStep === 0" class="pane on">
                    <div class="step-h">
                      <h3>Basic Configuration</h3>
                      <p>Choose interface type and agent.</p>
                    </div>

                    <div class="lab-s">Interface Type <HelpTooltip :text="helpTexts.interfaceType" /></div>
                    <div class="type-grid">
                      <div
                        v-for="type in interfaceTypes"
                        :key="type.id"
                        class="tc"
                        :class="{ sel: formData.interface_type === type.id }"
                        @click="formData.interface_type = type.id"
                      >
                        <span class="ti"><component :is="type.icon" /></span>
                        <h4>{{ type.name }}</h4>
                        <p>{{ type.description }}</p>
                      </div>
                    </div>

                    <!-- Overlay Client Parent Selection -->
                    <div v-if="formData.interface_type === 'overlay_clients'" class="overlay-box">
                      <div class="ob-h">
                        <GlobeAltIcon /> Parent Overlay Provider <span class="req">*</span>
                        <HelpTooltip :text="helpTexts.overlayParent" />
                      </div>
                      <p class="ob-d">Select the overlay provider interface that will route traffic from this client (WireGuard, OpenVPN, or IPSec).</p>

                      <div v-if="loadingOverlayProviders" class="fhint" style="display:flex;align-items:center;gap:8px;">
                        <svg class="animate-spin" style="width:16px;height:16px;color:var(--teal)" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle style="opacity:.25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path style="opacity:.75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                        </svg>
                        Loading overlay providers...
                      </div>

                      <div v-else-if="overlayProviderInterfaces.length === 0" class="fhint err-text" style="display:flex;align-items:center;gap:7px;">
                        <ExclamationTriangleIcon style="width:15px;height:15px;" />
                        No overlay provider interfaces found. Create a WireGuard, OpenVPN, or IPSec overlay provider first.
                      </div>

                      <p v-if="!formData.overlay_provider_interface_id && overlayProviderInterfaces.length > 0" class="fhint err-text">
                        Overlay clients must link to a provider interface.
                      </p>
                      <div v-if="overlayProviderInterfaces.length > 0" class="ob-list">
                        <div
                          v-for="provider in overlayProviderInterfaces"
                          :key="`${provider.vpn_type}-${provider.id}`"
                          class="ob-item"
                          :class="{ sel: isSelectedOverlayParent(provider) }"
                          @click="selectOverlayParent(provider)"
                        >
                          <span class="ob-badge" :style="vpnTypeBadgeStyle(provider.vpn_type)">{{ getVpnTypeShort(provider.vpn_type) }}</span>
                          <div class="ob-meta">
                            <b>{{ provider.name || provider.interface_name }}</b>
                            <small>{{ provider.agent_id }} — {{ getVpnTypeName(provider.vpn_type) }}</small>
                          </div>
                          <CheckCircleIcon v-if="isSelectedOverlayParent(provider)" class="ob-check" />
                        </div>
                      </div>
                    </div>

                    <!-- Agent -->
                    <div class="nf">
                      <label class="flabel">Target Agent <span class="req">*</span> <HelpTooltip :text="helpTexts.targetAgent" /></label>
                      <Menu v-slot="{ open: ddOpen }" as="div" class="dd" :class="{ open: ddOpen, chosen: !!selectedAgent }">
                        <MenuButton class="dd-btn">
                          <span class="dd-val">{{ agentLabel(selectedAgent) || 'Select Agent' }}</span>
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
                            <MenuItem v-for="agent in sortedAgents" :key="agent.agent_id || agent.id" v-slot="{ active }">
                              <div
                                role="option"
                                class="dd-opt"
                                :class="{ sel: formData.agent_id === (agent.agent_id || agent.id), 'dd-active': active }"
                                @click="selectAgent(agent)"
                              >
                                <span class="dd-dot" :class="{ off: agent.status !== 'connected' }"></span>
                                <span><b>{{ agentLabel(agent) }}</b></span>
                                <CheckIcon class="dd-ck" aria-hidden="true" />
                              </div>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Interface Name -->
                    <div class="nf">
                      <label class="flabel">Interface Name <span class="req">*</span> <HelpTooltip :text="helpTexts.interfaceName" /></label>
                      <input v-model="formData.interface_name" type="text" class="inp mono" placeholder="e.g., vpn-provider-us" />
                      <div class="fhint">Used in swanctl configuration (lowercase, no spaces)</div>
                    </div>

                    <!-- IKE Version -->
                    <div class="nf">
                      <label class="flabel">IKE Version <HelpTooltip :text="helpTexts.ikeVersion" /></label>
                      <div class="rrow">
                        <span class="rr" :class="{ on: formData.ike_version === 2 }" @click="formData.ike_version = 2"><span class="rd"></span>IKEv2 (Recommended)</span>
                        <span class="rr" :class="{ on: formData.ike_version === 1 }" @click="formData.ike_version = 1"><span class="rd"></span>IKEv1 (Legacy)</span>
                      </div>
                    </div>

                    <!-- PQ-Safe -->
                    <div class="ftcard" :class="{ on: formData.pq_safe }">
                      <span class="tg" :class="{ on: formData.pq_safe }" role="switch" :aria-checked="formData.pq_safe" @click="formData.pq_safe = !formData.pq_safe"></span>
                      <div class="ftb">
                        <b>PQ-Safe (Post-Quantum Resistant)</b>
                        <p>Generates a 256-bit RFC 8784 Postquantum Preshared Key (PPK) and mixes it into every IKE_AUTH exchange. The tunnel stays confidential against future quantum attacks as long as either the classical (EC)DH agreement or the PPK remains unbroken.</p>
                        <p v-if="formData.pq_safe" class="ftwarn">Starts in <b>optional</b> mode: every client gets its own key in its profile; clients that cannot use it (Windows IKEv2, the native iOS/macOS profile) still connect without it. Switch to <b>required</b> in the interface settings once all clients have a fresh profile.</p>
                      </div>
                    </div>
                  </div>

                  <!-- STEP 2: NETWORK -->
                  <div v-if="currentStep === 1" class="pane on">
                    <div class="step-h">
                      <h3>Network Configuration</h3>
                      <p>Configure endpoints and traffic selectors.</p>
                    </div>

                    <div v-if="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'" class="nf">
                      <label class="flabel">Server VPN Address <span class="req">*</span> <HelpTooltip :text="helpTexts.serverAddress" /></label>
                      <input v-model="formData.address" type="text" class="inp mono" placeholder="e.g., 10.100.125.254/24" />
                      <div class="fhint">Server's IP in CIDR notation. Defines gateway and client pool network.</div>
                    </div>

                    <div v-if="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'" class="nf2">
                      <div class="nf">
                        <label class="flabel">IPv6 Virtual IP Pool</label>
                        <input v-model="formData.virtual_ip_pool_ipv6" type="text" class="inp mono" :placeholder="suggestedV6Pool || 'fd00::/112 (auto-derived)'" />
                        <div class="fhint">Clients lease a v6 address from this pool at connect. Blank = auto-derive from the IPv4 pool.</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">DNS Servers <span class="opt">(pushed to clients)</span></label>
                        <input v-model="formData.push_dns" type="text" class="inp mono" placeholder="e.g., 10.100.10.150, 2001:db8::1" />
                        <div class="fhint">Comma-separated. Blank = agent default DNS.</div>
                      </div>
                    </div>

                    <div class="nf">
                      <label class="flabel">
                        Remote Address
                        <span v-if="formData.interface_type !== 'roadwarrior' && formData.interface_type !== 'overlay_clients'" class="req">*</span>
                        <HelpTooltip :text="remoteAddressHelpText" />
                      </label>
                      <input
                        v-model="formData.remote_addrs"
                        type="text"
                        class="inp mono"
                        :class="{ disabled: formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients' }"
                        :placeholder="remoteAddressPlaceholder"
                        :disabled="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'"
                      />
                      <div class="fhint">{{ remoteAddressDescription }}</div>
                    </div>

                    <div class="nf">
                      <label class="flabel">Local Address <HelpTooltip :text="helpTexts.localAddress" /></label>
                      <input v-model="formData.local_addrs" type="text" class="inp mono" placeholder="%any (default - all interfaces)" />
                      <div class="fhint">Leave empty for %any (recommended)</div>
                    </div>

                    <div class="nf2">
                      <div class="nf">
                        <label class="flabel">Local Traffic Selector <HelpTooltip :text="helpTexts.localTrafficSelector" /></label>
                        <input v-model="formData.local_ts" type="text" class="inp mono" placeholder="0.0.0.0/0" />
                        <div class="fhint">Networks to send through tunnel</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Remote Traffic Selector <HelpTooltip :text="helpTexts.remoteTrafficSelector" /></label>
                        <input v-model="formData.remote_ts" type="text" class="inp mono" placeholder="dynamic" />
                        <div class="fhint">Networks reachable via tunnel</div>
                      </div>
                    </div>

                    <div class="ftcard" :class="{ on: formData.encap }">
                      <span class="tg" :class="{ on: formData.encap }" role="switch" :aria-checked="formData.encap" @click="formData.encap = !formData.encap"></span>
                      <div class="ftb">
                        <b>Force UDP encapsulation (NAT-T)</b>
                        <p>Forces UDP encapsulation on port 4500 even when no NAT is detected — useful behind restrictive firewalls.</p>
                      </div>
                    </div>
                  </div>

                  <!-- STEP 3: AUTHENTICATION -->
                  <div v-if="currentStep === 2" class="pane on">
                    <div class="step-h">
                      <h3>Authentication</h3>
                      <p>Configure authentication method and credentials.</p>
                    </div>

                    <div class="lab-s">Authentication Method <HelpTooltip :text="helpTexts.authMethod" /></div>
                    <div class="auth-grid">
                      <div
                        v-for="method in authMethods"
                        :key="method.id"
                        class="ac"
                        :class="{ sel: formData.auth_method === method.id }"
                        @click="formData.auth_method = method.id"
                      >
                        <span class="ti"><component :is="method.icon" /></span>
                        <h4>{{ method.name }}</h4>
                        <p>{{ method.description }}</p>
                      </div>
                    </div>

                    <div class="infobox">
                      <span class="ii"><ShieldCheckIcon /></span>
                      <div>
                        <b>Connection Identities — Critical for Differentiation</b>
                        <p><span class="w">Local Identity</span> and <span class="w">Remote Identity</span> are the primary fields strongSwan uses to distinguish between multiple IPSec connections. All connections share UDP ports 500/4500 — these identities determine which tunnel handles which traffic.</p>
                        <p v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="w-line">
                          For {{ formData.interface_type === 'overlay_providers' ? 'Overlay Provider' : 'Site-to-Site' }} connections, both identities are required for security verification and connection routing.
                        </p>
                      </div>
                    </div>

                    <div class="nf">
                      <label class="flabel">Local Identity <span class="req">*</span> <span class="kd">Key Differentiator</span> <HelpTooltip :text="helpTexts.localIdentity" /></label>
                      <input v-model="formData.local_id" type="text" class="inp mono" placeholder="e.g., user@provider.com or my-gateway.example.com" />
                      <div class="fhint">Your unique identity for this connection (email, FQDN, or certificate DN). Must be unique per interface!</div>
                    </div>

                    <div class="nf">
                      <label class="flabel">
                        Remote Identity
                        <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="req">*</span>
                        <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="kd">Key Differentiator</span>
                        <HelpTooltip :text="(formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site') ? helpTexts.remoteIdentity : helpTexts.remoteIdentityOptional" />
                      </label>
                      <input
                        v-model="formData.remote_id"
                        type="text"
                        class="inp mono"
                        :placeholder="(formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site') ? 'e.g., vpn.mullvad.net or partner-gateway.example.com (REQUIRED)' : 'e.g., vpn.provider.com (optional for Road Warrior)'"
                      />
                      <div v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="fhint warn-text">Required: Verifies the remote server identity and distinguishes this connection from others</div>
                      <div v-else class="fhint">Optional for Road Warrior: Leave empty or use %any to accept any client identity</div>
                    </div>

                    <!-- PSK -->
                    <div v-if="formData.auth_method === 'psk'" class="nf">
                      <label class="flabel">Pre-Shared Key <span class="req">*</span> <HelpTooltip :text="helpTexts.preSharedKey" /></label>
                      <div class="pwrap">
                        <input v-model="formData.psk" :type="showPsk ? 'text' : 'password'" class="inp mono" placeholder="Enter pre-shared key" />
                        <span class="eye" @click="showPsk = !showPsk">
                          <EyeIcon v-if="!showPsk" />
                          <EyeSlashIcon v-else />
                        </span>
                      </div>
                      <div class="fhint">Will be encrypted before storage</div>
                    </div>

                    <!-- EAP -->
                    <div v-if="formData.auth_method === 'eap-mschapv2'" class="nf2">
                      <div class="nf">
                        <label class="flabel">EAP Username <span class="req">*</span> <HelpTooltip :text="helpTexts.eapUsername" /></label>
                        <input v-model="formData.eap_identity" type="text" class="inp mono" placeholder="VPN username" />
                      </div>
                      <div class="nf">
                        <label class="flabel">EAP Password <span class="req">*</span> <HelpTooltip :text="helpTexts.eapPassword" /></label>
                        <div class="pwrap">
                          <input v-model="formData.eap_secret" :type="showEapSecret ? 'text' : 'password'" class="inp mono" placeholder="VPN password" />
                          <span class="eye" @click="showEapSecret = !showEapSecret">
                            <EyeIcon v-if="!showEapSecret" />
                            <EyeSlashIcon v-else />
                          </span>
                        </div>
                      </div>
                    </div>

                    <!-- Certificate -->
                    <div v-if="formData.auth_method === 'pubkey'">
                      <div v-if="cas.length === 0 || certificates.length === 0" class="secnote">
                        <span class="si"><ExclamationTriangleIcon /></span>
                        <div style="flex:1">
                          <b>{{ cas.length === 0 ? 'No Certificate Authority found' : 'No Certificates found' }}</b>
                          <p>{{ cas.length === 0 ? 'You need a CA to issue certificates. Create one now with a single click.' : 'No client certificates exist yet. Create one now to use certificate authentication.' }}</p>
                          <button type="button" class="btn btn-primary btn-sm" :disabled="creatingCertificate" style="margin-top:12px" @click="createQuickCertificate">
                            <template v-if="creatingCertificate">{{ certificateCreationStatus }}</template>
                            <template v-else><PlusIcon /> {{ cas.length === 0 ? 'Create CA + Certificate' : 'Create Client Certificate' }}</template>
                          </button>
                        </div>
                      </div>

                      <template v-if="cas.length > 0">
                        <div class="nf">
                          <label class="flabel">CA Certificate <span class="req">*</span> <HelpTooltip :text="helpTexts.caCertificate" /></label>
                          <ThemedSelect v-model="formData.ca_cert_id" :options="caOptions" placeholder="Select CA..." />
                        </div>
                        <div class="nf">
                          <label class="flabel">Local Certificate <HelpTooltip :text="helpTexts.localCertificate" /></label>
                          <ThemedSelect v-model="formData.local_cert_id" :options="certificateOptions" placeholder="Select certificate..." />
                          <div v-if="!formData.local_cert_id && formData.ca_cert_id" class="fhint teal">No certificate selected — one will be auto-created as "{{ formData.interface_name || 'interface' }}-cert" on submit</div>
                        </div>
                      </template>

                      <div v-if="certificateCreatedMessage" class="infobox" style="margin-top:14px">
                        <span class="ii"><CheckCircleIcon /></span>
                        <div><p style="color:var(--ok-fg);margin:0">{{ certificateCreatedMessage }}</p></div>
                      </div>
                    </div>
                  </div>

                  <!-- STEP 4: REVIEW -->
                  <div v-if="currentStep === 3" class="pane on">
                    <div class="step-h">
                      <h3>Review Configuration</h3>
                      <p>Verify your settings before creating the interface.</p>
                    </div>

                    <div class="rev">
                      <div class="r"><div class="k">Interface Type</div><div class="v">{{ getTypeName(formData.interface_type) }}</div></div>
                      <div class="r"><div class="k">Agent</div><div class="v">{{ agentLabel(selectedAgent) || '—' }}<span v-if="formData.pq_safe" class="badge" style="margin-left:8px">PQ-Safe</span></div></div>
                      <div class="r"><div class="k">Interface Name</div><div class="v">{{ formData.interface_name || '—' }}</div></div>
                      <div class="r"><div class="k">IKE Version</div><div class="v">IKEv{{ formData.ike_version }}</div></div>
                      <div class="r"><div class="k">Remote Address</div><div class="v">{{ formData.remote_addrs || '—' }}</div></div>
                      <div class="r"><div class="k">Authentication</div><div class="v">{{ getAuthName(formData.auth_method) }}</div></div>
                      <div class="r"><div class="k">Local Identity</div><div class="v">{{ formData.local_id || '—' }}</div></div>
                      <div v-if="formData.encap" class="r"><div class="k">NAT-T</div><div class="v"><span class="badge">Forced UDP encapsulation</span></div></div>
                    </div>

                    <div v-if="formData.auth_method === 'psk'" class="secnote">
                      <span class="si"><ExclamationTriangleIcon /></span>
                      <div>
                        <b>Security Note</b>
                        <p>Pre-shared keys are encrypted before storage. For production use, consider certificate-based authentication.</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Live preview pane -->
                <div class="prev-pane">
                  <div class="prev-inner">
                    <div class="prev-t">
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M8 9l-4 3 4 3M16 9l4 3-4 3M13 6l-2 12"/></svg>
                      swanctl.conf preview
                    </div>
                    <div class="prev-file">/etc/swanctl/conf.d/<b>{{ previewFileName }}</b></div>
                    <div class="code"><pre v-html="swanctlHtml"></pre></div>
                    <div class="prev-meta">
                      <span v-for="chip in previewMeta" :key="chip.k" class="prev-chip">{{ chip.k }} <b>{{ chip.v }}</b></span>
                    </div>
                    <div class="prev-stat"><span class="pdot"></span> Valid configuration</div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="foot">
                <span class="left">step <b>{{ currentStep + 1 }}</b> of {{ steps.length }} · {{ steps[currentStep]?.name }}</span>
                <div class="btns">
                  <button v-if="currentStep === 0" type="button" class="btn btn-ghost" @click="closeWizard">Cancel</button>
                  <button v-if="currentStep > 0" type="button" class="btn btn-ghost" @click="previousStep">Back</button>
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
                    :disabled="creating"
                    @click="createInterface"
                  >
                    <CheckIcon /> {{ creating ? 'Creating...' : 'Create Interface' }}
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
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { Dialog, DialogPanel, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  CheckIcon,
  ChevronDownIcon,
  UserGroupIcon,
  BuildingOfficeIcon,
  GlobeAltIcon,
  LockClosedIcon,
  ShieldCheckIcon,
  UserIcon,
  EyeIcon,
  EyeSlashIcon,
  ExclamationTriangleIcon,
  PlusIcon,
  CheckCircleIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { createIPSecInterface, getIPSecCAs, getIPSecCertificates, createIPSecCA, issueIPSecCertificate } from '@/services/ipsecApi'
import { apiRequest } from '@/config/api'
import { getProviderInterfaces } from '@/services/overlayApi'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import HelpTooltip from '@/components/ui/HelpTooltip.vue'
import { useToast } from '@/composables/useToast'

// Help text definitions for all form fields
const helpTexts = {
  // Step 1 - Basic Configuration
  interfaceType: 'The type of VPN connection determines how endpoints connect: Road Warrior for mobile users, Site-to-Site for fixed locations, Overlay Exit for routing traffic through VPN providers.',
  targetAgent: 'The Privycs agent that will manage this IPSec connection. Each agent runs on a server and handles VPN tunnel establishment and traffic routing.',
  interfaceName: 'A unique identifier for this connection used in strongSwan configuration. Use lowercase letters, numbers, and hyphens only (e.g., vpn-office, mobile-users).',
  ikeVersion: 'IKEv2 is recommended for better security, faster reconnection, and MOBIKE support. Use IKEv1 only for compatibility with legacy devices.',

  // Step 2 - Network Configuration
  serverAddress: 'The server\'s VPN address in CIDR notation (e.g., 10.100.125.254/24). This defines both the gateway IP (10.100.125.254) that clients route through, and the network range (10.100.125.0/24) for the virtual IP pool.',
  remoteAddress: 'The hostname or IP address of the remote VPN gateway. For Road Warrior servers, use %any to accept connections from any address.',
  localAddress: 'The local IP address to use for the VPN connection. Leave empty or use %any to automatically select the appropriate interface.',
  localTrafficSelector: 'CIDR notation defining which local networks should be routed through the tunnel (e.g., 10.0.0.0/24). Use 0.0.0.0/0 for all traffic.',
  remoteTrafficSelector: 'CIDR notation defining which remote networks are accessible through the tunnel. Use 0.0.0.0/0 to route all internet traffic through the VPN.',
  forceUdpEncap: 'Forces UDP encapsulation (NAT-T) on port 4500 even without NAT detection. Enable this if your ISP blocks ESP protocol or you are behind restrictive firewalls.',

  // Step 3 - Authentication
  authMethod: 'Choose how both endpoints authenticate: PSK uses a shared secret, Certificate uses X.509 certificates, EAP-MSCHAPv2 uses username/password.',
  localIdentity: 'CRITICAL FOR INTERFACE DIFFERENTIATION: This is the primary identifier strongSwan uses to distinguish between multiple IPSec connections. Each interface MUST have a unique Local Identity. Format: email (user@provider.com), FQDN, IP, or certificate DN.',
  remoteIdentity: 'CRITICAL FOR INTERFACE DIFFERENTIATION: The expected identity of the remote VPN server. For Overlay Providers and Site-to-Site connections, this MUST be set to verify the server and distinguish connections. strongSwan uses Local + Remote Identity to match incoming/outgoing connections.',
  remoteIdentityOptional: 'Expected identity of the remote endpoint. For Road Warrior servers accepting multiple clients, leave empty or use %any.',
  preSharedKey: 'A secret string known by both endpoints for symmetric authentication. Should be at least 32 random characters for security.',
  eapUsername: 'Username for EAP-MSCHAPv2 authentication. This is typically provided by your VPN provider or Active Directory.',
  eapPassword: 'Password for EAP-MSCHAPv2 authentication. Will be encrypted before storage in the database.',
  localCertificate: 'Your X.509 certificate used to authenticate this endpoint. Must include the private key for signing.',
  caCertificate: 'The Certificate Authority certificate used to verify the remote endpoint\'s certificate chain.',

  // Overlay-specific
  overlayParent: 'For overlay client interfaces, you must select an existing overlay provider as the parent. All traffic from clients connecting to this interface will be routed through the selected provider. This enables chained VPN routing across different protocols (e.g., IPSec clients routed through WireGuard provider).'
}

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    type: Array,
    default: () => []
  },
  existingInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'complete'])

const { showToast } = useToast()

// Steps
const steps = [
  { id: 'basic', name: 'Basic' },
  { id: 'network', name: 'Network' },
  { id: 'auth', name: 'Authentication' },
  { id: 'review', name: 'Review' }
]

const currentStep = ref(0)
const creating = ref(false)
const selectedAgent = ref(null)
const showPsk = ref(false)
const showEapSecret = ref(false)

// Data for certificate selection
const certificates = ref([])
const cas = ref([])

// Certificate creation state
const creatingCertificate = ref(false)
const certificateCreationStatus = ref('')
const certificateCreatedMessage = ref('')

// Overlay provider interfaces (for parent selection)
const overlayProviderInterfaces = ref([])
const loadingOverlayProviders = ref(false)

// Form Data
const formData = ref({
  agent_id: '',
  interface_name: '',
  interface_type: 'roadwarrior',
  ike_version: 2,
  address: '', // Server VPN address in CIDR (e.g., 10.100.125.254/24)
  virtual_ip_pool_ipv6: '', // optional; blank => backend auto-derives ULA /112
  push_dns: '', // optional comma-separated DNS servers pushed to clients
  local_addrs: '',
  remote_addrs: '',
  // For roadwarrior interfaces (the wizard's default), remote_ts='0.0.0.0/0'
  // combined with start_action='trap' installs a catch-all kernel xfrm policy
  // that drops all matching traffic until a client connects. Backend
  // validateIPSecSanity rejects this combination — defaulting to 'dynamic'
  // lets strongSwan pick the right value per-connection at IKE_AUTH time.
  local_ts: '0.0.0.0/0',
  remote_ts: 'dynamic',
  encap: false,
  auth_method: 'psk',
  local_id: '',
  remote_id: '',
  psk: '',
  eap_identity: '',
  eap_secret: '',
  local_cert_id: '',
  ca_cert_id: '',
  autostart: true,
  // Post-quantum safe (RFC 8784 PPK). Default OFF. When on, the interface
  // starts in "optional" mode: clients without PPK support still connect.
  pq_safe: false,
  // Overlay client specific
  overlay_provider_interface_id: null,
  overlay_provider_vpn_type: null
})

// Suggested IPv6 ULA pool derived from the IPv4 server address, mirroring the
// gateway's GenerateIPv6PoolFromIPv4 (hex octets):
//   10.100.126.0/24 -> fd0a:647e:0000::/112
// Shown as the placeholder so the operator sees what the backend will derive
// when the IPv6 pool field is left blank.
const suggestedV6Pool = computed(() => {
  const m = (formData.value.address || '').match(/^(\d+)\.(\d+)\.(\d+)\.\d+\/\d+$/)
  if (!m) return ''
  const hx = n => parseInt(n).toString(16).padStart(2, '0')
  return `fd${hx(m[1])}:${hx(m[2])}${hx(m[3])}:0000::/112`
})

// Interface types
const interfaceTypes = [
  {
    id: 'roadwarrior',
    name: 'Road Warrior',
    description: 'Remote access VPN for mobile users',
    icon: UserGroupIcon
  },
  {
    id: 'site_to_site',
    name: 'Site-to-Site',
    description: 'Connect two networks securely',
    icon: BuildingOfficeIcon
  },
  {
    id: 'overlay_providers',
    name: 'Overlay Provider',
    description: 'Connect to external VPN provider (Mullvad, NordVPN, etc.)',
    icon: GlobeAltIcon
  },
  {
    id: 'overlay_clients',
    name: 'Overlay Client',
    description: 'Accept clients and route through an overlay provider',
    icon: ShieldCheckIcon
  }
]

// Authentication methods
const authMethods = [
  {
    id: 'psk',
    name: 'Pre-Shared Key',
    description: 'Simple shared secret',
    icon: LockClosedIcon
  },
  {
    id: 'pubkey',
    name: 'Certificate',
    description: 'X.509 certificate authentication',
    icon: ShieldCheckIcon
  },
  {
    id: 'eap-mschapv2',
    name: 'EAP-MSCHAPv2',
    description: 'Username/password with EAP',
    icon: UserIcon
  }
]

// Agents shown in the Target Agent dropdown, sorted alphabetically by label.
const sortedAgents = computed(() =>
  [...(props.agents ?? [])].sort((a, b) =>
    String(agentLabel(a)).localeCompare(String(agentLabel(b)), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Computed options for selects
const certificateOptions = computed(() => {
  return certificates.value
    .map(cert => ({
      value: cert.id,
      label: `${cert.common_name} (${cert.ca_name || cert.issuer_cn || 'self-signed'})`
    }))
    .sort((a, b) => a.label.localeCompare(b.label, undefined, { sensitivity: 'base', numeric: true }))
})

const caOptions = computed(() => {
  return cas.value
    .map(ca => ({
      value: ca.id,
      label: `${ca.name} (${ca.common_name})`
    }))
    .sort((a, b) => a.label.localeCompare(b.label, undefined, { sensitivity: 'base', numeric: true }))
})

// Dynamic Remote Address UI based on interface type
const remoteAddressPlaceholder = computed(() => {
  switch (formData.value.interface_type) {
    case 'roadwarrior':
      return '%any (accepts all clients)'
    case 'site_to_site':
      return 'e.g., vpn.partner-office.com or 203.0.113.1'
    case 'overlay_providers':
      return 'e.g., vpn.mullvad.net or us-nyc-wg-001.relays.mullvad.net'
    default:
      return 'Remote VPN gateway address'
  }
})

const remoteAddressDescription = computed(() => {
  switch (formData.value.interface_type) {
    case 'roadwarrior':
      return 'Road Warrior servers accept connections from any client (%any is set automatically)'
    case 'site_to_site':
      return 'The IP address or hostname of the remote office VPN gateway'
    case 'overlay_providers':
      return 'The VPN provider server address (check your provider documentation)'
    default:
      return 'Remote VPN gateway hostname or IP'
  }
})

const remoteAddressHelpText = computed(() => {
  switch (formData.value.interface_type) {
    case 'roadwarrior':
      return 'For Road Warrior (server mode), the agent accepts incoming connections from mobile clients. The remote address is automatically set to %any. Clients will connect TO this agent using its public address.'
    case 'site_to_site':
      return 'Enter the public IP or hostname of the remote site VPN gateway. Both sites need each other\'s address configured.'
    case 'overlay_providers':
      return 'Enter the VPN provider\'s server address. Examples: vpn.mullvad.net, us-east.privateinternetaccess.com. Check your provider\'s IKEv2 documentation.'
    default:
      return helpTexts.remoteAddress
  }
})

// Validation
const canProceed = computed(() => {
  switch (currentStep.value) {
    case 0: // Basic
      // For overlay_clients, also require parent provider selection
      if (formData.value.interface_type === 'overlay_clients') {
        return formData.value.agent_id && formData.value.interface_name && formData.value.overlay_provider_interface_id && formData.value.overlay_provider_vpn_type
      }
      return formData.value.agent_id && formData.value.interface_name && formData.value.interface_type
    case 1: // Network
      return formData.value.remote_addrs
    case 2: // Auth
      if (!formData.value.auth_method || !formData.value.local_id) return false
      // Remote Identity is REQUIRED for overlay_providers and site_to_site (security + differentiation)
      if ((formData.value.interface_type === 'overlay_providers' || formData.value.interface_type === 'site_to_site') && !formData.value.remote_id) return false
      if (formData.value.auth_method === 'psk' && !formData.value.psk) return false
      if (formData.value.auth_method === 'pubkey' && !formData.value.local_cert_id && !formData.value.ca_cert_id) return false
      if (formData.value.auth_method === 'eap-mschapv2' && (!formData.value.eap_identity || !formData.value.eap_secret)) return false
      return true
    case 3: // Review
      return true
    default:
      return true
  }
})

// ---- Live swanctl.conf preview --------------------------------------------
const authMap = { 'psk': 'psk', 'pubkey': 'pubkey', 'eap-mschapv2': 'eap-mschapv2' }

const previewFileName = computed(() => `${(formData.value.interface_name || 'conn').trim() || 'conn'}.conf`)

const esc = (s) => String(s).replace(/[&<>]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c]))

const swanctlHtml = computed(() => {
  const name = (formData.value.interface_name || 'conn').trim() || 'conn'
  const net = (formData.value.address || '').trim()
  const lid = (formData.value.local_id || '').trim()
  const rid = (formData.value.remote_id || '').trim() || '%any'
  const remote = (formData.value.remote_addrs || '').trim() || '%any'
  const local = (formData.value.local_addrs || '').trim() || '%any'
  const lts = (formData.value.local_ts || '').trim() || '0.0.0.0/0'
  const rts = (formData.value.remote_ts || '').trim() || 'dynamic'
  const auth = authMap[formData.value.auth_method] || 'psk'
  const pq = formData.value.pq_safe
  const natt = formData.value.encap

  const cmt = (t) => `<span class="cmt">${esc(t)}</span>`
  const sect = (t) => `<span class="sect">${esc(t)}</span>`
  const kv = (pad, k, v, tail) => `${pad}<span class="key">${esc(k)}</span> = <span class="val">${esc(v)}</span>${tail ? '  ' + cmt(tail) : ''}`

  const L = []
  L.push(cmt(`# ${getTypeName(formData.value.interface_type)} · IKEv${formData.value.ike_version}${pq ? ' · PQ-safe' : ''}`))
  L.push(sect('connections {'))
  L.push('  ' + sect(`${name} {`))
  L.push(kv('    ', 'version', String(formData.value.ike_version === 1 ? 1 : 2)))
  L.push(kv('    ', 'local_addrs', local))
  L.push(kv('    ', 'remote_addrs', remote))
  if (net) L.push(kv('    ', 'pools', `${name}-pool`))
  if (pq) L.push(kv('    ', 'ppk_id', `${name}-ppk`, '# RFC 8784'))
  L.push('    ' + sect('local {'))
  L.push(kv('      ', 'auth', auth))
  L.push(kv('      ', 'id', lid || '<local-id>'))
  L.push('    ' + sect('}'))
  L.push('    ' + sect('remote {'))
  L.push(kv('      ', 'auth', auth))
  L.push(kv('      ', 'id', rid))
  L.push('    ' + sect('}'))
  L.push('    ' + sect('children {'))
  L.push('      ' + sect(`${name} {`))
  L.push(kv('        ', 'local_ts', lts))
  L.push(kv('        ', 'remote_ts', rts))
  if (natt) L.push(kv('        ', 'encap', 'yes', '# force NAT-T'))
  L.push('      ' + sect('}'))
  L.push('    ' + sect('}'))
  L.push('  ' + sect('}'))
  L.push(sect('}'))
  return L.join('\n')
})

const previewMeta = computed(() => [
  { k: 'ike', v: `ikev${formData.value.ike_version === 1 ? 1 : 2}` },
  { k: 'auth', v: authMap[formData.value.auth_method] || 'psk' },
  { k: 'type', v: (formData.value.interface_type || 'roadwarrior').split('_')[0] },
  { k: 'pq', v: formData.value.pq_safe ? 'on' : 'off' }
])

// Methods
const agentLabel = (agent) => {
  if (!agent) return ''
  // IPSec agents key on agent_id (with id/hostname fallbacks); no `name` field.
  return agent.agent_id || agent.id || agent.hostname || ''
}

const selectAgent = (agent) => {
  selectedAgent.value = agent
  formData.value.agent_id = agent.agent_id || agent.id
}

// Create CA and/or Certificate with sensible defaults
const createQuickCertificate = async () => {
  creatingCertificate.value = true
  certificateCreatedMessage.value = ''

  try {
    let caId = null

    // Step 1: Create CA if none exists
    if (cas.value.length === 0) {
      certificateCreationStatus.value = 'Creating CA...'

      const interfaceName = formData.value.interface_name || 'ipsec'
      const agentId = formData.value.agent_id

      if (!agentId) {
        showToast('Please select an agent first', 'error')
        creatingCertificate.value = false
        return
      }

      const caData = {
        agent_id: agentId,
        name: `${interfaceName}-ca`,
        common_name: `${interfaceName} IPSec CA`,
        organization: 'Privycs',
        country: 'DE',
        validity_days: 3650, // 10 years
        key_type: 'rsa',  // Backend default is RSA
        key_size: 4096
      }

      const caResponse = await createIPSecCA(caData)
      caId = caResponse.ca?.id || caResponse.id
      cas.value = [caResponse.ca || caResponse]

      // Small delay for UX feedback
      await new Promise(resolve => setTimeout(resolve, 500))
    } else {
      caId = cas.value[0].id
    }

    // Step 2: Create Client Certificate
    certificateCreationStatus.value = 'Issuing certificate...'

    const interfaceName = formData.value.interface_name || 'ipsec-client'
    const certData = {
      common_name: `${interfaceName}-cert`,
      cert_type: 'client',
      validity_days: 365
    }

    const certResponse = await issueIPSecCertificate(caId, certData)
    const newCert = certResponse.certificate || certResponse

    certificates.value = [...certificates.value, newCert]

    // Auto-select the newly created certificate and CA
    formData.value.local_cert_id = newCert.id
    formData.value.ca_cert_id = caId

    certificateCreatedMessage.value = `Certificate "${newCert.common_name}" created and selected successfully.`
    showToast('Certificate created successfully', 'success')

  } catch (error) {
    console.error('Failed to create certificate:', error)
    showToast(`Failed to create certificate: ${error.message}`, 'error')
  } finally {
    creatingCertificate.value = false
    certificateCreationStatus.value = ''
  }
}

const nextStep = () => {
  if (canProceed.value && currentStep.value < steps.length - 1) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const goToStep = (stepIdx) => {
  if (stepIdx <= currentStep.value) {
    currentStep.value = stepIdx
  }
}

const closeWizard = () => {
  currentStep.value = 0
  selectedAgent.value = null
  showPsk.value = false
  showEapSecret.value = false
  creatingCertificate.value = false
  certificateCreationStatus.value = ''
  certificateCreatedMessage.value = ''
  formData.value = {
    agent_id: '',
    interface_name: '',
    interface_type: 'roadwarrior',
    ike_version: 2,
    address: '',
    virtual_ip_pool_ipv6: '',
    push_dns: '',
    local_addrs: '',
    remote_addrs: '',
    local_ts: '0.0.0.0/0',
    remote_ts: '0.0.0.0/0',
    encap: false,
    auth_method: 'psk',
    local_id: '',
    remote_id: '',
    psk: '',
    eap_identity: '',
    eap_secret: '',
    local_cert_id: '',
    ca_cert_id: '',
    autostart: true,
    // Overlay client specific
    overlay_provider_interface_id: null,
    overlay_provider_vpn_type: null
  }
  overlayProviderInterfaces.value = []
  emit('close')
}

const createInterface = async () => {
  try {
    creating.value = true

    // Auto-create certificate if pubkey auth with CA but no cert selected
    if (formData.value.auth_method === 'pubkey' && formData.value.ca_cert_id && !formData.value.local_cert_id) {
      try {
        const certName = `${formData.value.interface_name}-cert`
        showToast(`Auto-creating certificate "${certName}"...`, 'info')
        const certResponse = await issueIPSecCertificate(formData.value.ca_cert_id, {
          common_name: certName,
          cert_type: 'client',
          validity_days: 365
        })
        const newCert = certResponse.certificate || certResponse
        formData.value.local_cert_id = newCert.id
        certificates.value = [...certificates.value, newCert]
      } catch (certError) {
        console.error('Failed to auto-create certificate:', certError)
        showToast('Failed to auto-create certificate: ' + (certError.message || 'Unknown error'), 'error')
        creating.value = false
        return
      }
    }

    // Build request payload
    const payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: formData.value.interface_type,
      ike_version: formData.value.ike_version,
      auth_method: formData.value.auth_method,
      local_id: formData.value.local_id,
      autostart: formData.value.autostart,
      pq_safe: formData.value.pq_safe
    }

    // Add optional fields
    if (formData.value.address) {
      payload.address = formData.value.address
    }
    // IPv6 virtual IP pool (optional). Blank => backend auto-derives a ULA /112
    // from the IPv4 pool, preserving the existing dual-stack behaviour.
    if (formData.value.virtual_ip_pool_ipv6 && formData.value.virtual_ip_pool_ipv6.trim()) {
      payload.virtual_ip_pool_ipv6 = formData.value.virtual_ip_pool_ipv6.trim()
    }
    // DNS servers pushed to connecting clients (interface-level push_dns []string).
    if (formData.value.push_dns && formData.value.push_dns.trim()) {
      payload.push_dns = formData.value.push_dns.split(/[\s,]+/).map(s => s.trim()).filter(Boolean)
    }
    if (formData.value.local_addrs) {
      payload.local_addrs = formData.value.local_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_addrs) {
      payload.remote_addrs = formData.value.remote_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_id) {
      payload.remote_id = formData.value.remote_id
    }
    if (formData.value.local_ts) {
      payload.local_ts = formData.value.local_ts.split(',').map(s => s.trim())
    }
    if (formData.value.remote_ts) {
      payload.remote_ts = formData.value.remote_ts.split(',').map(s => s.trim())
    }
    if (formData.value.encap) {
      payload.encap = true
    }

    // Auth-specific fields
    if (formData.value.auth_method === 'psk') {
      payload.psk = formData.value.psk
    } else if (formData.value.auth_method === 'pubkey') {
      // API expects local_certs as array
      if (formData.value.local_cert_id) {
        payload.local_certs = [formData.value.local_cert_id]
      }
      if (formData.value.ca_cert_id) {
        payload.ca_certs = [formData.value.ca_cert_id]
      }
    } else if (formData.value.auth_method === 'eap-mschapv2') {
      payload.eap_identity = formData.value.eap_identity
      payload.eap_secret = formData.value.eap_secret
    }

    // Overlay client specific - add parent provider reference
    if (formData.value.interface_type === 'overlay_clients' && formData.value.overlay_provider_interface_id) {
      payload.overlay_provider_interface_id = formData.value.overlay_provider_interface_id
      payload.overlay_provider_vpn_type = formData.value.overlay_provider_vpn_type
    }

    const response = await createIPSecInterface(payload)

    showToast(`IPSec interface "${formData.value.interface_name}" created successfully`, 'success')
    emit('complete', response)
    closeWizard()
  } catch (error) {
    console.error('Failed to create IPSec interface:', error)
    showToast('Failed to create interface: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creating.value = false
  }
}

// Helper functions
const getTypeName = (typeId) => {
  const type = interfaceTypes.find(t => t.id === typeId)
  return type?.name || typeId
}

const getAuthName = (methodId) => {
  const method = authMethods.find(m => m.id === methodId)
  return method?.name || methodId
}

// Overlay parent selection helpers
const selectOverlayParent = (provider) => {
  formData.value.overlay_provider_interface_id = provider.id
  formData.value.overlay_provider_vpn_type = provider.vpn_type
}

const isSelectedOverlayParent = (provider) => {
  return formData.value.overlay_provider_interface_id === provider.id &&
         formData.value.overlay_provider_vpn_type === provider.vpn_type
}

// Protocol badge tint for the overlay-parent picker rows.
const vpnTypeBadgeStyle = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return { background: 'rgba(136,23,26,.85)' }
    case 'openvpn':
      return { background: 'rgba(234,126,32,.9)' }
    case 'ipsec':
      return { background: 'rgba(37,99,235,.9)' }
    default:
      return { background: 'var(--fg-4)' }
  }
}

const getVpnTypeShort = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return 'WG'
    case 'openvpn':
      return 'OV'
    case 'ipsec':
      return 'IP'
    default:
      return '?'
  }
}

const getVpnTypeName = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return 'WireGuard Overlay Provider'
    case 'openvpn':
      return 'OpenVPN Overlay Provider'
    case 'ipsec':
      return 'IPSec Overlay Provider'
    default:
      return 'Unknown Type'
  }
}

// Load overlay provider interfaces from all protocols
const loadOverlayProviders = async () => {
  loadingOverlayProviders.value = true
  try {
    // Fetch overlay providers from the unified API
    const response = await getProviderInterfaces()
    // Response should contain interfaces from all protocols
    overlayProviderInterfaces.value = response.interfaces || response || []
  } catch (error) {
    console.warn('Failed to load overlay provider interfaces:', error)
    overlayProviderInterfaces.value = []
  } finally {
    loadingOverlayProviders.value = false
  }
}

// Fetch CAs and certificates
const fetchCAsAndCerts = async () => {
  try {
    const caResponse = await getIPSecCAs()
    cas.value = caResponse.cas || []

    if (cas.value.length > 0) {
      const allCerts = []
      for (const ca of cas.value) {
        try {
          const certResponse = await getIPSecCertificates(ca.id)
          allCerts.push(...(certResponse.certificates || []))
        } catch (err) {
          console.warn(`Failed to fetch certificates for CA ${ca.id}:`, err)
        }
      }
      certificates.value = allCerts
    }
  } catch (error) {
    console.warn('Failed to fetch CAs:', error)
  }
}

// ---- Rail progress line geometry --------------------------------------------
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

const railLineStyle = computed(() => ({
  left: `${RAIL_INSET}px`,
  right: `${RAIL_INSET}px`
}))

const railFillStyle = computed(() => {
  const lastIdx = steps.length - 1
  const usable = Math.max(railWidth.value - RAIL_INSET * 2, 0)
  const frac = lastIdx > 0 ? currentStep.value / lastIdx : 0
  return {
    left: `${RAIL_INSET}px`,
    width: `${usable * frac}px`
  }
})

// Auto-set remote_addrs based on interface type and load overlay providers
watch(() => formData.value.interface_type, (newType) => {
  if (newType === 'roadwarrior' || newType === 'overlay_clients') {
    // Both roadwarrior and overlay_clients act as servers accepting incoming connections
    formData.value.remote_addrs = '%any'
  } else if (formData.value.remote_addrs === '%any') {
    // Clear %any when switching to site_to_site or overlay_providers
    formData.value.remote_addrs = ''
  }

  // Load overlay provider interfaces when overlay_clients is selected
  if (newType === 'overlay_clients') {
    loadOverlayProviders()
  } else {
    // Reset overlay selection when switching away from overlay_clients
    formData.value.overlay_provider_interface_id = null
    formData.value.overlay_provider_vpn_type = null
  }
}, { immediate: true })

// Initialize on open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    fetchCAsAndCerts()
    nextTick(measureRail)
  }
}, { immediate: true })
</script>

<style scoped>
/* Console "wizard" reskin. Most design tokens come from the global admin-kit
   theme; these three are not globally defined, so declared locally per spec. */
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
  width: 1140px;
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
  padding: 24px 36px;
  border-bottom: 1px solid var(--line);
  position: relative;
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
  width: 48px;
  height: 48px;
  border-radius: 13px;
  background: var(--teal);
  color: #04231d;
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.wiz-head .gi :deep(svg) { width: 30px; height: 30px; }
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
  margin: 5px 0 0;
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
  padding: 24px 60px 20px;
  border-bottom: 1px solid var(--line);
}
.rstep {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 9px;
  z-index: 2;
  flex: 1;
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
.rstep .lab { font-size: 13px; color: var(--fg-4); font-weight: 500; transition: .3s; }
.rstep.active .dot { border-color: var(--teal); color: var(--teal); box-shadow: 0 0 0 4px rgba(0, 205, 171, .14); }
.rstep.active .lab { color: var(--fg); }
.rstep.done .dot { border-color: var(--teal); background: var(--teal); color: var(--ink-2); }
.rstep.done .lab { color: var(--fg-2); }
.rstep .dot :deep(svg) { width: 17px; height: 17px; }
.rline { position: absolute; top: 41px; height: 2px; background: var(--line-2); z-index: 1; transition: .4s; }
.rline.fill { background: var(--teal); }

/* ===== GRID ===== */
.dlg-grid { display: grid; grid-template-columns: 1fr 350px; }
.form-pane { padding: 26px 36px; min-width: 0; max-height: 66vh; overflow-y: auto; }
.prev-pane { border-left: 1px solid var(--line); background: var(--surface-2); }
.step-h h3 { font-size: 21px; font-weight: 700; letter-spacing: -.015em; margin: 0; color: var(--fg); }
.step-h p { font-size: 13.5px; color: var(--fg-2); margin: 7px 0 24px; }
.pane.on { animation: fade .35s ease; }
@keyframes fade { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: none; } }
.lab-s { font-size: 14px; font-weight: 700; margin: 0 0 13px; display: flex; align-items: center; gap: 8px; color: var(--fg); }

/* type cards */
.type-grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 14px; margin-bottom: 24px; }
.tc { position: relative; border: 1px solid var(--line-2); border-radius: 14px; background: var(--surface-2); padding: 18px; cursor: pointer; transition: .2s; }
.tc:hover { border-color: var(--line-teal); }
.tc.sel { border-color: var(--teal); background: rgba(0, 205, 171, .07); box-shadow: 0 0 0 1px var(--teal); }
.tc .ti { display: block; width: 30px; height: 30px; color: var(--fg-3); margin-bottom: 12px; }
.tc.sel .ti { color: var(--teal); }
.tc .ti :deep(svg) { width: 30px; height: 30px; }
.tc h4 { font-size: 15px; font-weight: 600; margin: 0 0 5px; color: var(--fg); }
.tc p { font-size: 12px; line-height: 1.4; color: var(--fg-3); margin: 0; }

/* form */
.nf { margin-bottom: 22px; }
.flabel { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; font-size: 13px; font-weight: 600; color: var(--fg); margin-bottom: 8px; }
.flabel .req { color: #f87171; }
.flabel .kd { font-family: var(--mono); font-size: 10px; font-weight: 600; color: #f5b942; background: rgba(245, 158, 11, .14); border: 1px solid rgba(245, 158, 11, .3); border-radius: 6px; padding: 2px 7px; text-transform: none; letter-spacing: 0; }
.fhint { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-top: 7px; }
.fhint.teal { color: var(--teal); }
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
.inp.disabled, .inp:disabled { opacity: .6; cursor: not-allowed; }
.nf2 { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }

/* password field */
.pwrap { position: relative; }
.pwrap .eye { position: absolute; right: 12px; top: 50%; transform: translateY(-50%); width: 20px; height: 20px; color: var(--fg-3); cursor: pointer; }
.pwrap .eye :deep(svg) { width: 20px; height: 20px; }

/* radios */
.rrow { display: flex; gap: 24px; align-items: center; }
.rr { display: inline-flex; align-items: center; gap: 9px; cursor: pointer; font-size: 14px; color: var(--fg); }
.rr .rd { width: 18px; height: 18px; border-radius: 50%; border: 2px solid var(--line-2); position: relative; transition: .2s; }
.rr.on .rd { border-color: var(--teal); }
.rr.on .rd::after { content: ""; position: absolute; inset: 3px; border-radius: 50%; background: var(--teal); }

/* feature toggle card */
.ftcard { display: flex; align-items: flex-start; gap: 14px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface-2); padding: 16px 18px; margin-top: 20px; }
.ftcard.on { border-color: var(--line-teal); background: rgba(0, 205, 171, .05); }
.tg { width: 44px; height: 25px; border-radius: 9999px; background: var(--surface-3); position: relative; cursor: pointer; transition: .2s; border: 1px solid var(--line); flex: none; }
.tg.on { background: var(--teal); border-color: var(--teal); }
.tg::after { content: ""; position: absolute; top: 2px; left: 2px; width: 19px; height: 19px; border-radius: 50%; background: #fff; transition: .2s; box-shadow: 0 1px 3px rgba(0, 0, 0, .4); }
.tg.on::after { left: 21px; }
.ftcard .ftb b { font-size: 14px; font-weight: 600; color: var(--fg); }
.ftcard .ftb p { font-size: 12px; color: var(--fg-3); margin: 5px 0 0; line-height: 1.5; }
.ftcard .ftb .ftwarn { color: var(--warn-fg); border: 1px solid rgba(245, 158, 11, .3); background: rgba(245, 158, 11, .08); border-radius: 8px; padding: 8px 10px; margin-top: 10px; }
.ftcard .ftb .ftwarn b { color: var(--warn-fg); }

/* auth method cards */
.auth-grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 14px; margin-bottom: 22px; }
.ac { position: relative; border: 1px solid var(--line-2); border-radius: 14px; background: var(--surface-2); padding: 18px; cursor: pointer; transition: .2s; }
.ac:hover { border-color: var(--line-teal); }
.ac.sel { border-color: var(--teal); background: rgba(0, 205, 171, .07); box-shadow: 0 0 0 1px var(--teal); }
.ac .ti { display: block; width: 24px; height: 24px; color: var(--fg-2); margin-bottom: 12px; }
.ac.sel .ti { color: var(--teal); }
.ac .ti :deep(svg) { width: 24px; height: 24px; }
.ac h4 { font-size: 15px; font-weight: 600; margin: 0 0 4px; color: var(--fg); }
.ac p { font-size: 12.5px; color: var(--fg-3); margin: 0; }

/* info box */
.infobox { border: 1px solid var(--line-teal); border-radius: 14px; background: rgba(0, 205, 171, .05); padding: 18px 20px; margin-bottom: 22px; display: flex; gap: 13px; }
.infobox .ii { width: 22px; height: 22px; color: var(--teal); flex: none; margin-top: 1px; }
.infobox .ii :deep(svg) { width: 22px; height: 22px; }
.infobox b { color: var(--fg); font-size: 14px; font-weight: 600; }
.infobox p { font-size: 13px; line-height: 1.55; color: var(--teal); margin: 7px 0 0; }
.infobox p.w-line { color: var(--fg-2); font-weight: 500; }
.infobox p .w { color: var(--fg); font-weight: 600; }

/* overlay parent box */
.overlay-box { border: 1px solid var(--line-teal); border-radius: 14px; background: rgba(0, 205, 171, .05); padding: 16px 18px; margin-bottom: 22px; }
.overlay-box .ob-h { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; font-size: 13px; font-weight: 600; color: var(--fg); margin-bottom: 6px; }
.overlay-box .ob-h :deep(svg) { width: 16px; height: 16px; color: var(--teal); }
.overlay-box .ob-h .req { color: #f87171; }
.overlay-box .ob-d { font-size: 12px; color: var(--fg-3); margin: 0 0 12px; line-height: 1.5; }
.ob-list { display: flex; flex-direction: column; gap: 8px; margin-top: 8px; }
.ob-item { display: flex; align-items: center; gap: 11px; border: 1px solid var(--line-2); border-radius: 11px; background: var(--surface-2); padding: 11px 13px; cursor: pointer; transition: .2s; }
.ob-item:hover { border-color: var(--line-teal); }
.ob-item.sel { border-color: var(--teal); background: rgba(0, 205, 171, .08); box-shadow: 0 0 0 1px var(--teal); }
.ob-badge { width: 30px; height: 30px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-family: var(--mono); font-size: 10px; font-weight: 700; color: #fff; flex: none; }
.ob-meta { min-width: 0; }
.ob-meta b { display: block; font-size: 13px; font-weight: 600; color: var(--fg); }
.ob-meta small { font-size: 11px; color: var(--fg-3); }
.ob-check { width: 18px; height: 18px; color: var(--teal); margin-left: auto; flex: none; }

/* review */
.rev { border: 1px solid var(--line); border-radius: 16px; overflow: hidden; background: var(--surface-2); }
.rev .r { display: grid; grid-template-columns: 220px 1fr; border-bottom: 1px solid var(--line); }
.rev .r:last-child { border-bottom: 0; }
.rev .k { padding: 14px 22px; font-size: 14px; font-weight: 600; color: var(--fg-2); }
.rev .v { padding: 14px 22px; font-family: var(--mono); font-size: 14px; color: var(--fg); }
.rev .v .badge { font-family: var(--mono); font-size: 11px; font-weight: 600; color: var(--teal); background: rgba(0, 205, 171, .12); border: 1px solid var(--line-teal); border-radius: 7px; padding: 4px 10px; }

/* security note */
.secnote { display: flex; gap: 13px; border: 1px solid rgba(245, 158, 11, .35); border-radius: 14px; background: rgba(245, 158, 11, .06); padding: 16px 18px; margin-top: 18px; }
.secnote .si { width: 20px; height: 20px; color: var(--warn-fg); flex: none; margin-top: 1px; }
.secnote .si :deep(svg) { width: 20px; height: 20px; }
.secnote b { font-size: 14px; font-weight: 600; color: var(--warn-fg); }
.secnote p { font-size: 13px; color: var(--fg-2); margin: 5px 0 0; line-height: 1.5; }

/* ===== PREVIEW PANE ===== */
.prev-inner { position: sticky; top: 0; padding: 24px; box-sizing: border-box; display: flex; flex-direction: column; max-height: 66vh; }
.prev-t { font-family: var(--mono); font-size: 11px; letter-spacing: .12em; text-transform: uppercase; color: var(--teal); display: flex; align-items: center; gap: 8px; margin-bottom: 6px; }
.prev-t svg { width: 14px; height: 14px; }
.prev-file { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-bottom: 12px; }
.prev-file b { color: var(--fg-2); font-weight: 500; }
/* Code block: theme-aware (the mock hardcoded a dark surface even in light
   mode). Light surface by default, flips to dark under .dark. */
.code { flex: 1; border: 1px solid var(--line); border-radius: 13px; background: #eef4f3; padding: 16px; overflow: auto; min-height: 320px; }
.dark .code { background: var(--ink-2); }
.code pre { margin: 0; font-family: var(--mono); font-size: 12px; line-height: 1.7; color: #2c3c44; white-space: pre-wrap; word-break: break-word; }
.dark .code pre { color: #c3d1d8; }
.code :deep(.sect) { color: var(--teal); font-weight: 600; }
.code :deep(.cmt) { color: var(--fg-4); }
.code :deep(.key) { color: var(--fg-3); }
.code :deep(.val) { color: var(--fg); }
.prev-meta { display: flex; gap: 8px; margin-top: 14px; flex-wrap: wrap; }
.prev-chip { font-family: var(--mono); font-size: 10.5px; color: var(--fg-2); background: var(--surface-3); border: 1px solid var(--line); border-radius: 7px; padding: 4px 9px; }
.prev-chip b { color: var(--teal); font-weight: 600; }
.prev-stat { display: flex; align-items: center; gap: 9px; margin-top: 14px; font-family: var(--mono); font-size: 11.5px; color: var(--ok-fg); }
.prev-stat .pdot { width: 7px; height: 7px; border-radius: 50%; background: var(--ok-fg); box-shadow: 0 0 8px var(--ok-fg); }

/* footer */
.foot { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 18px 36px; border-top: 1px solid var(--line); background: var(--surface-2); }
.foot .left { font-family: var(--mono); font-size: 11.5px; color: var(--fg-4); }
.foot .left b { color: var(--teal); }
.foot .btns { display: flex; gap: 12px; }
.btn { display: inline-flex; align-items: center; gap: 8px; font-family: var(--sans); font-weight: 600; font-size: 14px; border: 0; cursor: pointer; border-radius: 11px; padding: 11px 22px; transition: .2s; }
.btn-sm { padding: 8px 14px; font-size: 13px; }
.btn-ghost { background: transparent; color: var(--fg); border: 1px solid var(--line-2); }
.btn-ghost:hover { border-color: var(--line-teal); }
.btn-primary { background: var(--teal); color: var(--ink-2); box-shadow: 0 10px 24px -10px rgba(0, 205, 171, .6); }
.btn-primary:hover { background: var(--teal-2); transform: translateY(-1px); }
.btn-primary:disabled { opacity: .45; cursor: not-allowed; box-shadow: none; transform: none; }
.btn :deep(svg) { width: 16px; height: 16px; }

/* ===== HEADLESS DROPDOWN (.dd) ===== */
.dd { position: relative; }
.dd-btn { width: 100%; display: flex; align-items: center; justify-content: space-between; gap: 10px; font-family: var(--sans); font-size: 14.5px; color: var(--fg); background: var(--surface-2); border: 1px solid var(--line-2); border-radius: 11px; padding: 12px 14px; cursor: pointer; transition: .2s; text-align: left; }
.dd-btn:hover { border-color: var(--line-teal); }
.dd.open .dd-btn { border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.dd-val { color: var(--fg-4); font-family: var(--mono); font-size: 13.5px; }
.dd.chosen .dd-val { color: var(--fg); }
.dd-ar { width: 15px; height: 15px; color: var(--fg-3); flex: none; transition: transform .2s; }
.dd.open .dd-ar { transform: rotate(180deg); color: var(--teal); }
.dd-menu { position: absolute; top: calc(100% + 8px); left: 0; right: 0; z-index: 20; background: var(--card); border: 1px solid var(--line-2); border-radius: 13px; padding: 6px; box-shadow: 0 24px 50px -20px rgba(0, 0, 0, .85), 0 0 0 1px rgba(0, 205, 171, .04); max-height: 260px; overflow: auto; }
.dd-opt { display: flex; align-items: center; gap: 11px; padding: 11px 12px; border-radius: 9px; cursor: pointer; transition: .15s; }
.dd-opt:hover, .dd-opt.dd-active { background: rgba(0, 205, 171, .08); }
.dd-opt .dd-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--ok-fg); box-shadow: 0 0 6px var(--ok-fg); flex: none; }
.dd-opt .dd-dot.off { background: var(--fg-4); box-shadow: none; }
.dd-opt b { font-family: var(--mono); font-size: 13px; font-weight: 600; color: var(--fg); display: block; }
.dd-opt .dd-ck { width: 16px; height: 16px; color: var(--teal); margin-left: auto; flex: none; opacity: 0; transition: .15s; }
.dd-opt.sel { background: rgba(0, 205, 171, .1); }
.dd-opt.sel .dd-ck { opacity: 1; }

@media (max-width: 980px) {
  .dlg-grid { grid-template-columns: 1fr; }
  .prev-pane { border-left: 0; border-top: 1px solid var(--line); }
  .prev-inner { position: static; }
  .type-grid, .auth-grid, .nf2 { grid-template-columns: 1fr; }
}
</style>
