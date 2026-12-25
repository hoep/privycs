<template>
  <TransitionRoot as="template" :show="open">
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
            <DialogPanel class="dlg">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <Cog6ToothIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> VPN · NEW INTERFACE <span class="br">]</span></span>
                  <DialogTitle as="h2">Advanced Interface Configuration</DialogTitle>
                  <p class="sub">
                    Configure Role and Mode for advanced WireGuard interface setup with automatic NAT configuration.
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeModal">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 6l12 12M18 6L6 18" /></svg>
                </button>
              </div>

              <form @submit.prevent="handleSubmit">
                <div class="dlg-grid">
                  <!-- ================= FORM PANE ================= -->
                  <div class="form-pane">
                    <!-- Page tabs -->
                    <div class="tabs2">
                      <button type="button" :class="{ active: page === 0 }" @click="page = 0">Behavior</button>
                      <button type="button" :class="{ active: page === 1 }" @click="page = 1">Identity &amp; Network</button>
                      <button type="button" :class="{ active: page === 2 }" @click="page = 2">Advanced</button>
                      <button type="button" :class="{ active: page === 3 }" @click="page = 3">DPI Bypass</button>
                    </div>

                    <!-- PAGE 1 (tab): Identity -->
                    <div v-show="page === 1" class="pg">
                    <!-- Identity -->
                    <div class="dlg-sec" style="margin:0;padding:0;border:0">
                      <div class="sec-t">Identity</div>
                      <div class="sec-d">Where the interface lives and how it's addressed.</div>
                      <div class="f2">
                        <!-- Target Agent (Headless-UI dropdown, restyled) -->
                        <div>
                          <label class="flabel">Target Agent</label>
                          <Menu as="div" class="relative">
                            <MenuButton class="sel selbtn">
                              <span class="truncate">{{ formData.agentId || 'Select an agent' }}</span>
                              <ChevronDownIcon class="selchev" aria-hidden="true" />
                            </MenuButton>
                            <transition
                              enter-active-class="transition ease-out duration-100"
                              enter-from-class="transform opacity-0 scale-95"
                              enter-to-class="transform opacity-100 scale-100"
                              leave-active-class="transition ease-in duration-75"
                              leave-from-class="transform opacity-100 scale-100"
                              leave-to-class="transform opacity-0 scale-95"
                            >
                              <MenuItems class="seldrop">
                                <MenuItem v-for="agent in sortedAgents" :key="agent" v-slot="{ active }">
                                  <button
                                    type="button"
                                    @click="formData.agentId = agent"
                                    :class="['selopt', active ? 'selopt-active' : '', formData.agentId === agent ? 'selopt-sel' : '']"
                                  >
                                    <span class="truncate">{{ agent }}</span>
                                    <CheckIcon v-if="formData.agentId === agent" class="selopt-check" aria-hidden="true" />
                                  </button>
                                </MenuItem>
                              </MenuItems>
                            </transition>
                          </Menu>
                          <div class="fhint">Agent where this interface will be created</div>
                        </div>

                        <!-- Interface Name -->
                        <div>
                          <label class="flabel">Interface Name</label>
                          <input
                            v-model="formData.interfaceName"
                            type="text"
                            required
                            :class="['inp', 'mono', errors.interfaceName ? 'inp-err' : '']"
                            placeholder="wg0"
                            @blur="errors.interfaceName = validateInterfaceName(formData.interfaceName)"
                          />
                          <div v-if="errors.interfaceName" class="fhint fhint-err">{{ errors.interfaceName }}</div>
                          <div v-else class="fhint"><span class="teal">Suggested: {{ suggestedName }}</span></div>
                        </div>

                        <!-- Listen Port -->
                        <div>
                          <label class="flabel">Listen Port</label>
                          <NumberInput
                            v-model="formData.listenPort"
                            :min="0"
                            :max="65535"
                            placeholder="51820"
                            @blur="errors.listenPort = validateListenPort(formData.listenPort, props.initialData.listenPort, props.initialData.interfaceName, formData.agentId)"
                          />
                          <div v-if="errors.listenPort" class="fhint fhint-err">{{ errors.listenPort }}</div>
                          <div v-else class="fhint"><span class="teal">Suggested: {{ suggestedPort }}</span></div>
                        </div>

                        <!-- MTU -->
                        <div>
                          <label class="flabel">MTU</label>
                          <NumberInput
                            v-model="formData.mtu"
                            :min="1280"
                            :max="9000"
                            :step="10"
                            placeholder="1420"
                            @blur="errors.mtu = validateMTU(formData.mtu)"
                          />
                          <div v-if="errors.mtu" class="fhint fhint-err">{{ errors.mtu }}</div>
                          <div v-else class="fhint">Default: 1420 (1280–9000)</div>
                        </div>
                      </div>
                    </div>

                    </div>

                    <!-- PAGE 0 (tab): Behavior -->
                    <div v-show="page === 0" class="pg">
                    <!-- Behavior: role + mode -->
                    <div class="dlg-sec" style="margin:0;padding:0;border:0">
                      <div class="sec-t">Behavior</div>
                      <div class="sec-d">What this interface does and how it connects.</div>
                      <div class="f2">
                        <!-- Interface Role -->
                        <div>
                          <div class="flabel" style="margin-bottom:12px">Interface Role</div>
                          <div class="opt-col">
                            <div
                              v-for="role in roles"
                              :key="role.id"
                              :class="['ocard', formData.role === role.id ? 'sel' : '']"
                              @click="formData.role = role.id"
                            >
                              <span class="radio"></span>
                              <h4>{{ role.name }}</h4>
                              <p>{{ role.description }}</p>
                              <span
                                v-if="role.natBehavior === 'always'"
                                class="natbadge on"
                              >
                                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M5 12l5 5L20 7" /></svg>
                                Always NAT
                              </span>
                              <span
                                v-else-if="role.natBehavior === 'selective'"
                                class="natbadge on"
                              >
                                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M4 8h16M8 12h8M11 16h2" /></svg>
                                Selective NAT
                              </span>
                              <span v-else class="natbadge off">
                                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><circle cx="12" cy="12" r="9" /><path d="M8 12h8" /></svg>
                                No NAT
                              </span>
                            </div>
                          </div>

                          <!-- Overlay Provider Configuration (overlay_clients role) -->
                          <div v-if="formData.role === 'overlay_clients'" class="overlay-cfg">
                            <h4 class="overlay-cfg-h">
                              <AdjustmentsHorizontalIcon class="h-4 w-4" />
                              Overlay Provider Configuration
                            </h4>

                            <div>
                              <label class="flabel">Provider Interface <span class="req">*</span></label>
                              <ThemedSelect
                                v-model="formData.overlayProviderInterfaceId"
                                :options="overlayProviderInterfaceOptions"
                              />
                              <div v-if="!overlayProviderError" class="fhint">
                                Link to any overlay_providers interface (WireGuard or OpenVPN)
                              </div>
                              <div v-else class="fhint fhint-err">{{ overlayProviderError }}</div>
                            </div>

                            <div>
                              <label class="flabel">Routing Policy</label>
                              <ThemedSelect
                                v-model="formData.overlayRoutingPolicy"
                                :options="overlayRoutingPolicyOptions"
                              />
                              <div class="fhint">
                                {{ overlayRoutingPolicies.find(p => p.id === formData.overlayRoutingPolicy)?.description }}
                              </div>
                            </div>

                            <div v-if="overlayProviderInterfaces.length === 0" class="overlay-empty">
                              <XCircleIcon class="h-4 w-4" />
                              No overlay provider interfaces found. Create a WireGuard or OpenVPN interface with overlay_providers role first.
                            </div>
                          </div>
                        </div>

                        <!-- Interface Mode + NAT -->
                        <div>
                          <div class="flabel" style="margin-bottom:12px">Interface Mode</div>
                          <div class="opt-col">
                            <div
                              v-for="mode in modes"
                              :key="mode.id"
                              :class="['ocard', formData.mode === mode.id ? 'sel' : '']"
                              @click="formData.mode = mode.id"
                            >
                              <span class="radio"></span>
                              <h4>{{ mode.name }}</h4>
                              <p>{{ mode.description }}</p>
                            </div>
                          </div>

                          <!-- NAT Configuration -->
                          <div class="natcard">
                            <div class="nh">
                              <div>
                                <b>NAT Configuration</b>
                                <p>{{ natConfigDescription }}</p>
                              </div>
                              <span class="en" :class="natEnabled ? '' : 'en-off'">
                                {{ natEnabled ? 'Enabled' : 'Disabled' }}
                              </span>
                            </div>
                            <template v-if="natEnabled">
                              <div class="natrow">
                                <span>IPv4 NAT</span>
                                <button
                                  type="button"
                                  role="switch"
                                  :aria-checked="formData.natConfig.enableIPv4NAT"
                                  :class="['tg', formData.natConfig.enableIPv4NAT ? 'on' : '']"
                                  @click="formData.natConfig.enableIPv4NAT = !formData.natConfig.enableIPv4NAT"
                                ></button>
                              </div>
                              <div class="natrow">
                                <span>IPv6 NAT</span>
                                <button
                                  type="button"
                                  role="switch"
                                  :aria-checked="formData.natConfig.enableIPv6NAT"
                                  :class="['tg', formData.natConfig.enableIPv6NAT ? 'on' : '']"
                                  @click="formData.natConfig.enableIPv6NAT = !formData.natConfig.enableIPv6NAT"
                                ></button>
                              </div>
                            </template>
                          </div>
                        </div>
                      </div>
                    </div>

                    </div>

                    <!-- PAGE 1 (tab): Network — stacked under Identity -->
                    <div v-show="page === 1" class="pg pg-stack">
                    <!-- Network Addresses -->
                    <div class="dlg-sec" style="margin:0;padding:0;border:0">
                      <div class="sec-t">Network Addresses</div>
                      <div class="f3" style="margin-top:14px">
                        <div>
                          <label class="flabel">IPv4 Address</label>
                          <input
                            v-model="formData.address"
                            type="text"
                            required
                            :class="['inp', 'mono', errors.address ? 'inp-err' : '']"
                            placeholder="10.8.0.1/24"
                            @blur="errors.address = validateIPv4Address(formData.address)"
                          />
                          <div v-if="errors.address" class="fhint fhint-err">{{ errors.address }}</div>
                          <div v-else class="fhint">IPv4 with CIDR notation</div>
                        </div>
                        <div>
                          <label class="flabel">IPv6 <span class="opt">(Optional)</span></label>
                          <input
                            v-model="formData.ipv6Address"
                            type="text"
                            :class="['inp', 'mono', errors.ipv6Address ? 'inp-err' : '']"
                            placeholder="fd00:cafe::/64"
                            @blur="errors.ipv6Address = formData.ipv6Address ? validateIPv6Address(formData.ipv6Address) : ''"
                          />
                          <div v-if="errors.ipv6Address" class="fhint fhint-err">{{ errors.ipv6Address }}</div>
                          <div v-else class="fhint">Dual-stack range</div>
                        </div>
                        <div>
                          <label class="flabel">DNS <span class="opt">(Optional)</span></label>
                          <input
                            v-model="formData.dns"
                            type="text"
                            :class="['inp', 'mono', errors.dns ? 'inp-err' : '']"
                            placeholder="1.1.1.1, 8.8.8.8"
                            @blur="errors.dns = validateDNS(formData.dns)"
                          />
                          <div v-if="errors.dns" class="fhint fhint-err">{{ errors.dns }}</div>
                          <div v-else class="fhint">Comma-separated</div>
                        </div>
                      </div>
                    </div>

                    </div>

                    <!-- PAGE 2 (tab): advanced options -->
                    <div v-show="page === 2" class="pg">
                    <!-- Advanced Options -->
                    <div class="dlg-sec" style="margin:0;padding:0;border:0">
                      <div class="sec-t">Advanced Options</div>
                      <div class="sec-d">Hooks, routing table and firewall mark.</div>
                      <div>
                        <div class="f3" style="margin-top:18px;align-items:start">
                          <div>
                            <label class="flabel">Description</label>
                            <input v-model="formData.description" type="text" class="inp" placeholder="Interface notes" />
                            <div class="fhint">Optional notes</div>
                          </div>
                          <div>
                            <label class="flabel">Auto-Start</label>
                            <div class="autostart">
                              <button
                                type="button"
                                role="switch"
                                :aria-checked="formData.autostart"
                                :class="['tg', formData.autostart ? 'on' : '']"
                                @click="formData.autostart = !formData.autostart"
                              ></button>
                              <span class="sbx">Start on boot</span>
                            </div>
                          </div>
                          <div>
                            <label class="flabel">Firewall Mark</label>
                            <NumberInput
                              v-model="formData.fwMark"
                              :min="0"
                              :max="4294967295"
                              placeholder="0"
                            />
                            <div class="fhint">0 = disabled</div>
                          </div>
                        </div>

                        <div style="margin-top:20px;max-width:300px">
                          <label class="flabel">Routing Table</label>
                          <ThemedSelect
                            v-model="formData.table"
                            :options="tableOptions"
                          />
                          <div class="fhint">Routing table selection</div>
                        </div>

                        <div style="margin-top:24px">
                          <div class="sec-t" style="font-size:14px;margin-bottom:14px">Hook Scripts</div>
                          <div class="hooks">
                            <div>
                              <label class="flabel">PreUp</label>
                              <textarea v-model="formData.preUp" class="inp" placeholder="iptables -A FORWARD ...&#10;(one command per line)"></textarea>
                              <div class="fhint">Commands before interface up (one per line)</div>
                            </div>
                            <div>
                              <label class="flabel">PostUp</label>
                              <textarea v-model="formData.postUp" class="inp" placeholder="iptables -A FORWARD ...&#10;(one command per line)"></textarea>
                              <div class="fhint">Your own commands after interface up, one per line. The role's NAT and forwarding rules are added automatically.</div>
                            </div>
                            <div>
                              <label class="flabel">PreDown</label>
                              <textarea v-model="formData.preDown" class="inp" placeholder="iptables -D FORWARD ...&#10;(one command per line)"></textarea>
                              <div class="fhint">Your own commands before interface down, one per line.</div>
                            </div>
                            <div>
                              <label class="flabel">PostDown</label>
                              <textarea v-model="formData.postDown" class="inp" placeholder="iptables -D FORWARD ...&#10;(one command per line)"></textarea>
                              <div class="fhint">Your own commands after interface down, one per line. Removal of the generated rules is added automatically.</div>
                            </div>
                          </div>
                        </div>
                      </div>
                    </div>
                    </div>

                    <!-- PAGE 3 (tab): DPI Bypass -->
                    <div v-show="page === 3" class="pg">
                    <!-- DPI Bypass Mode (AmneziaWG). Keeps the existing
                         ObfuscationSection component (manages the
                         obfuscation_config params + availability gating +
                         warning) which variantWillSwitch depends on. -->
                    <div class="dlg-sec" style="margin:0;padding:0;border:0">
                      <div class="sec-t">DPI Bypass Mode</div>
                      <div class="sec-d">AmneziaWG obfuscation — disguise the WireGuard handshake so deep-packet inspection can't fingerprint it.</div>
                      <div class="dpi-wrap" style="margin-top:0">
                        <ObfuscationSection
                          v-model="formData.obfuscation"
                          :awg-capable="selectedAgentAWGCapable"
                        />
                      </div>
                    </div>
                    </div>
                  </div>

                  <!-- ================= LIVE PREVIEW ================= -->
                  <div class="prev-pane">
                    <div class="prev-inner">
                      <div class="prev-h">
                        <span class="t">
                          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M8 9l-4 3 4 3M16 9l4 3-4 3M13 6l-2 12" /></svg>
                          Configuration Preview
                        </span>
                        <button type="button" class="cp" title="Copy config" @click="copyConfig">
                          <svg v-if="previewCopied" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M5 12l5 5L20 7" /></svg>
                          <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="9" y="9" width="12" height="12" rx="2" /><path d="M5 15V5a2 2 0 0 1 2-2h10" /></svg>
                        </button>
                      </div>
                      <div class="prev-file">/etc/{{ previewObfEnabled ? 'amneziawg' : 'wireguard' }}/<b>{{ previewFileName }}</b></div>
                      <div class="code"><pre>{{ configPreview }}</pre></div>
                      <div class="prev-meta">
                        <span class="prev-chip">proto <b>{{ previewObfEnabled ? 'amneziawg' : 'wireguard' }}</b></span>
                        <span class="prev-chip">role <b>{{ formData.role }}</b></span>
                        <span class="prev-chip">mode <b>{{ formData.mode }}</b></span>
                        <span class="prev-chip">nat <b>{{ natEnabled && (formData.natConfig.enableIPv4NAT || formData.natConfig.enableIPv6NAT) ? 'on' : 'off' }}</b></span>
                        <span class="prev-chip">autostart <b>{{ formData.autostart ? 'yes' : 'no' }}</b></span>
                      </div>
                      <div class="prev-stat"><span class="pdot"></span> Valid configuration · ready to apply</div>
                    </div>
                  </div>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot">
                  <span class="foot-hint"><span class="teal">●</span> changes apply live to <b>{{ (formData.interfaceName || 'wg0').trim() || 'wg0' }}</b></span>
                  <div class="foot-btns">
                    <button v-if="page === 0" type="button" class="btn btn-ghost" @click="closeModal">Cancel</button>
                    <button v-else type="button" class="btn btn-ghost" @click="page--">Back</button>
                    <button
                      v-if="page < 3"
                      type="button"
                      class="btn btn-primary"
                      @click="page++"
                    >
                      Continue
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M9 6l6 6-6 6" /></svg>
                    </button>
                    <button
                      v-else
                      type="submit"
                      class="btn btn-primary"
                      :disabled="!isFormValid"
                      :class="!isFormValid ? 'btn-disabled' : ''"
                    >
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M5 12l5 5L20 7" /></svg>
                      Apply
                    </button>
                  </div>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Variant-switch confirmation modal. Shown when the operator flips
       obfuscation_enabled on an existing interface — the agent has to swap
       systemd units (wg-quick@ <-> awg-quick@), which briefly disconnects
       all connected peers. -->
  <TransitionRoot appear :show="showVariantSwitchWarning" as="template">
    <Dialog as="div" class="relative z-50" @close="cancelVariantSwitch">
      <TransitionChild
        as="template"
        enter="ease-out duration-200"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-150"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/40 backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-200"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-150"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-lg rounded-xl bg-surface border-2 border-warning-400 dark:border-warning-500 p-6 shadow-2xl">
              <div class="flex items-start gap-3">
                <ExclamationTriangleIcon class="h-6 w-6 flex-shrink-0 text-warning-600 dark:text-warning-400" />
                <div class="flex-1 min-w-0">
                  <DialogTitle as="h3" class="text-lg font-semibold text-text">
                    All peers will disconnect — manual re-distribution needed
                  </DialogTitle>

                  <div class="mt-3 space-y-3 text-sm text-text-secondary">
                    <p>
                      You changed obfuscation settings on this interface. Per the
                      AmneziaWG specification, the tunnel-wide parameters
                      (<code class="font-mono text-xs">H1-H4, S1-S4, I1-I5, Jc/Jmin/Jmax</code>)
                      must match between server and every connected peer.
                    </p>
                    <p>
                      Once you save, the agent restarts the interface and starts
                      accepting handshakes with the
                      <span class="font-medium text-text">new</span>
                      values. <span class="font-semibold text-text">Every existing peer
                      configuration becomes stale</span> — the peer's AmneziaWG client
                      sends with the old H1/S1/I1 and the server drops it as
                      invalid.
                    </p>
                    <div class="rounded-md bg-warning-50 dark:bg-warning-900/30 border border-warning-300 dark:border-warning-700 p-3">
                      <p class="font-medium text-text">What you must do after saving:</p>
                      <ol class="mt-1.5 ml-4 list-decimal space-y-0.5 text-xs">
                        <li>Open Peers view for this interface.</li>
                        <li>For each peer: download the fresh <code class="font-mono">.conf</code> (or show QR).</li>
                        <li>Distribute the new config to the user.</li>
                        <li>User re-imports / re-scans in their AmneziaWG client.</li>
                      </ol>
                      <p class="mt-2 text-xs text-text-tertiary">
                        Peer identity (private key, allowed IPs, name) is preserved —
                        only the <code class="font-mono">[Interface]</code> section
                        of the .conf changes.
                      </p>
                    </div>
                  </div>

                  <div class="mt-5 flex justify-end gap-3">
                    <button
                      type="button"
                      class="rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary"
                      @click="cancelVariantSwitch"
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      class="rounded-md bg-warning-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-warning-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-warning-600"
                      @click="confirmVariantSwitch"
                    >
                      Apply and disconnect peers
                    </button>
                  </div>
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
import { ref, computed, watch, nextTick } from 'vue'
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  Cog6ToothIcon,
  XCircleIcon,
  AdjustmentsHorizontalIcon,
  ChevronDownIcon,
  CheckIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

// Routing table options for WireGuard
const tableOptions = [
  { value: 'auto', label: tr('Auto (Default)') },
  { value: 'off', label: tr('Off (No routing)') },
  { value: 'main', label: tr('Main (Table 254)') },
  { value: 'custom', label: tr('Custom (Enter Number)') }
]
import { useInterfaceValidation } from '@/composables/useInterfaceValidation.js'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import ObfuscationSection from '@/components/interfaces/ObfuscationSection.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    // String-array of agent IDs, used to render the picker list.
    type: Array,
    required: true
  },
  agentDetails: {
    // Array of full agent objects { id, name, awg_capable, ... }.
    // Used to look up the selected agent's AmneziaWG capability and disable
    // the obfuscation toggle when the kernel module is not loaded on that
    // host. Optional — falls back to optimistic-true behaviour when empty.
    type: Array,
    default: () => []
  },
  existingInterfaces: {
    type: Array,
    default: () => []
  },
  initialData: {
    type: Object,
    default: () => ({
      agentId: '',
      interfaceName: 'wg0',
      role: 'server',
      mode: 'server',
      listenPort: 51820,
      address: '10.8.0.1/24',
      ipv6Address: '',
      dns: '',
      mtu: 1420,
      natConfig: {
        enableIPv4NAT: true,
        enableIPv6NAT: true
      }
    })
  }
})

// Initialize validation composable. Pass a function accessor for the
// agent id so name/CIDR uniqueness is scoped to the selected agent
// TDZ guard: useInterfaceValidation's `usedNames` computed calls the
// 2nd-arg getter to scope name-uniqueness checks by agent. That getter
// MUST NOT read `formData` directly because formData is `const`-declared
// further below — `suggestAvailableInterfaceName()` is invoked during
// formData's initial value computation (line further below references
// `suggestedName.value`), which makes the closure fire BEFORE the
// `formData` binding is initialised → "Cannot access 'r' before
// initialization" / ReferenceError at runtime.
//
// Mutable wrapper sidesteps the TDZ: the closure returns null during the
// brief setup window before formData exists, then we re-point it after
// formData is declared. Subsequent reactive recomputations see the real
// getter and scope name suggestions per selected agent.
const agentIdGetterRef = { current: () => null }
const existingInterfacesRef = computed(() => props.existingInterfaces)
const {
  errors,
  suggestAvailablePort,
  suggestAvailableInterfaceName,
  validateInterfaceName,
  validateListenPort,
  validateIPv4Address,
  validateIPv6Address,
  validateDNS,
  validateMTU,
  validateAll,
  clearErrors
} = useInterfaceValidation(existingInterfacesRef, () => agentIdGetterRef.current())

const emit = defineEmits(['close', 'submit'])

// Alphabetically-sorted copy of the agent list for the picker (A->Z,
// case-insensitive). Copies first so the prop array is never mutated.
const sortedAgents = computed(() =>
  [...(props.agents ?? [])].sort((a, b) =>
    String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Suggest available values on mount
const suggestedPort = computed(() => suggestAvailablePort())
const suggestedName = computed(() => suggestAvailableInterfaceName())

// AmneziaWG capability for the currently-selected agent. Looks up the
// agentDetails prop for the selected agent ID and returns its awg_capable
// flag. If no agent details are passed, falls back to optimistic-true so
// the toggle stays operable (server-side adapter validates on apply).
const selectedAgentAWGCapable = computed(() => {
  const selected = formData.value?.agentId
  if (!selected) return false
  if (!Array.isArray(props.agentDetails) || props.agentDetails.length === 0) {
    return true
  }
  const match = props.agentDetails.find(a => (a?.id || a?.name) === selected)
  if (!match) return false
  return match.awg_capable === true
})

const formData = ref({
  agentId: props.initialData.agentId || '',
  interfaceName: props.initialData.interfaceName || suggestedName.value || 'wg0',
  role: props.initialData.role || 'server',
  mode: props.initialData.mode || 'server',
  listenPort: props.initialData.listenPort ?? suggestedPort.value ?? 51820,
  address: props.initialData.address || '10.8.0.1/24',
  ipv6Address: props.initialData.ipv6Address || '',
  dns: props.initialData.dns || '',
  mtu: props.initialData.mtu || 1420,
  natConfig: {
    enableIPv4NAT: props.initialData.natConfig?.enableIPv4NAT ?? true,
    enableIPv6NAT: props.initialData.natConfig?.enableIPv6NAT ?? true
  },
  overlayProviderInterfaceId: props.initialData.overlayProviderInterfaceId || null,
  overlayRoutingPolicy: props.initialData.overlayRoutingPolicy || 'lowest_latency',
  // Advanced options
  fwMark: props.initialData.fwMark || 0,
  table: props.initialData.table || 'auto',
  description: props.initialData.description || '',
  autostart: props.initialData.autostart ?? true,
  preUp: props.initialData.preUp || '',
  postUp: props.initialData.postUp || '',
  preDown: props.initialData.preDown || '',
  postDown: props.initialData.postDown || '',
  // AmneziaWG obfuscation. initialData carries the v-model shape
  // {obfuscation_enabled, obfuscation_config} when this modal is used
  // for editing an existing interface that already has AWG configured.
  obfuscation: props.initialData.obfuscation || {
    obfuscation_enabled: props.initialData.obfuscation_enabled || false,
    obfuscation_config: props.initialData.obfuscation_config || null,
  },
})

// Wire the agentId getter now that formData is initialised — see the TDZ
// guard comment above the useInterfaceValidation call.
agentIdGetterRef.current = () => formData.value?.agentId || null

// Two-page layout: 0 = Configuration (identity/behavior/network), 1 = Advanced.
const page = ref(0)

// Watch for modal opening to update formData with current initialData
// This ensures edit mode properly populates fields with existing interface values
// Also clears validation errors to prevent showing stale errors from previous edits
// Use nextTick to ensure props are fully updated before reading them
watch(
  () => props.open,
  async (isOpen) => {
    if (isOpen) {
      // Wait for next tick to ensure props.initialData is fully updated
      await nextTick()

      // Now read props.initialData directly - it should have the latest values
      const data = props.initialData || {}

      // Log for debugging

      // Always start on the first page when (re)opening
      page.value = 0

      // Clear all validation errors from previous edits
      clearErrors()

      // Fetch overlay provider interfaces for linking
      fetchOverlayProviderInterfaces()

      // Reset formData with current initialData values
      formData.value = {
        agentId: data.agentId || '',
        interfaceName: data.interfaceName || suggestedName.value || 'wg0',
        role: data.role || 'server',
        mode: data.mode || 'server',
        listenPort: data.listenPort ?? suggestedPort.value ?? 51820,
        address: data.address || '10.8.0.1/24',
        ipv6Address: data.ipv6Address || '',
        dns: data.dns || '',
        mtu: data.mtu || 1420,
        natConfig: {
          enableIPv4NAT: data.natConfig?.enableIPv4NAT ?? true,
          enableIPv6NAT: data.natConfig?.enableIPv6NAT ?? true
        },
        overlayProviderInterfaceId: data.overlayProviderInterfaceId || null,
        overlayRoutingPolicy: data.overlayRoutingPolicy || 'lowest_latency',
        // Advanced options
        fwMark: data.fwMark || 0,
        table: data.table || 'auto',
        description: data.description || '',
        autostart: data.autostart ?? true,
        preUp: data.preUp || '',
        postUp: data.postUp || '',
        preDown: data.preDown || '',
        postDown: data.postDown || '',
        // AmneziaWG obfuscation — the watch handler used to silently drop
        // this field because the initial ref() default included it but the
        // reset path did not, so opening the edit modal cleared the AWG
        // pre-fill on every interaction. UnifiedInterfacesView's handleEdit
        // passes the flag flat (obfuscation_enabled / obfuscation_config)
        // straight from the API; reshape into the {enabled, config} envelope
        // that ObfuscationSection's v-model expects.
        obfuscation: data.obfuscation || {
          obfuscation_enabled: data.obfuscation_enabled || false,
          obfuscation_config: data.obfuscation_config || null,
        },
      }

    }
  }
)

const roles = [
  {
    id: 'server',
    name: tr('Server Role'),
    description: tr('VPN server providing internet access to clients. Always enables NAT for client internet routing.'),
    natBehavior: 'always'
  },
  {
    id: 'routing',
    name: tr('Routing Role'),
    description: tr('Site-to-site VPN router. Preserves source IPs, never uses NAT for transparent routing.'),
    natBehavior: 'never'
  },
  {
    id: 'overlay_providers',
    name: tr('Overlay Providers'),
    description: tr('Interface for external VPN provider peers (Mullvad, NordVPN, etc.). Outgoing connections only.'),
    natBehavior: 'never'
  },
  {
    id: 'overlay_clients',
    name: tr('Overlay Clients'),
    description: tr('Server for clients that route through external VPN providers. Link to provider interface.'),
    natBehavior: 'always'
  }
]

// Overlay provider interfaces (fetched from API)
const overlayProviderInterfaces = ref([])
const overlayRoutingPolicies = [
  { id: 'lowest_latency', name: tr('Lowest Latency'), description: tr('Route through provider with lowest latency') },
  { id: 'round_robin', name: tr('Round Robin'), description: tr('Rotate between healthy providers') },
  { id: 'geo_nearest', name: tr('Geo Nearest'), description: tr('Route based on client country') },
  { id: 'manual', name: tr('Manual'), description: tr('Use specific provider peer') }
]

// ThemedSelect options computed from data
const overlayProviderInterfaceOptions = computed(() => {
  const options = [{ value: null, label: tr('Select provider interface...') }]
  overlayProviderInterfaces.value.forEach(iface => {
    options.push({ value: iface.id, label: iface.display_name })
  })
  return options
})

const overlayRoutingPolicyOptions = computed(() => {
  return overlayRoutingPolicies.map(policy => ({
    value: policy.id,
    label: policy.name
  }))
})

// Fetch ALL overlay provider interfaces (both WireGuard and OpenVPN)
const fetchOverlayProviderInterfaces = async () => {
  try {
    const allProviders = []

    // Fetch WireGuard overlay provider interfaces
    try {
      const { getProviderInterfaces } = await import('@/services/overlayApi.js')
      const wgData = await getProviderInterfaces()
      const wgInterfaces = (wgData.interfaces || []).map(iface => ({
        ...iface,
        vpn_type: 'wireguard',
        display_name: `${iface.interface_name} (${iface.agent_id}) [WireGuard]`
      }))
      allProviders.push(...wgInterfaces)
    } catch (err) {
      console.warn('Failed to fetch WireGuard overlay providers:', err)
    }

    // Fetch OpenVPN overlay provider interfaces
    try {
      const { apiRequest } = await import('@/config/api')
      const ovpnResponse = await apiRequest('/api/v1/openvpn/interfaces')
      if (ovpnResponse && Array.isArray(ovpnResponse)) {
        const ovpnInterfaces = ovpnResponse
          .filter(iface => iface.interface_role === 'overlay_providers')
          .map(iface => ({
            ...iface,
            vpn_type: 'openvpn',
            display_name: `${iface.interface_name} (${iface.agent_id}) [OpenVPN]`
          }))
        allProviders.push(...ovpnInterfaces)
      }
    } catch (err) {
      console.warn('Failed to fetch OpenVPN overlay providers:', err)
    }

    // Filter to only show provider interfaces on the selected agent
    if (formData.value.agentId) {
      overlayProviderInterfaces.value = allProviders.filter(p => p.agent_id === formData.value.agentId)
    } else {
      overlayProviderInterfaces.value = allProviders
    }
  } catch (err) {
    console.error('Failed to fetch overlay provider interfaces:', err)
  }
}

const modes = [
  {
    id: 'server',
    name: tr('Server Mode'),
    description: tr('Listen for incoming connections. Requires ListenPort configuration.')
  },
  {
    id: 'client',
    name: tr('Client Mode'),
    description: tr('Connect to remote peer. Requires endpoint configuration, no listen port.')
  },
  {
    id: 'hybrid',
    name: tr('Hybrid Mode'),
    description: tr('Both listen and connect. Requires both ListenPort and at least one peer endpoint.')
  }
]

const natEnabled = computed(() => {
  const role = formData.value.role
  const mode = formData.value.mode

  // Server role: Always NAT (all modes)
  if (role === 'server') return true

  // Overlay clients role: Always NAT (routing through provider)
  if (role === 'overlay_clients') return true

  // Routing role: Never NAT (all modes)
  if (role === 'routing') return false

  // Overlay role: Only client mode (exit node)
  if (role === 'overlay' && mode === 'client') return true

  return false
})

const natConfigDescription = computed(() => {
  const role = formData.value.role
  const mode = formData.value.mode

  if (role === 'server') {
    return tr('Server role uses NAT for internet access; switch a family off to route it without NAT')
  }

  if (role === 'overlay_clients') {
    return tr('Overlay clients use NAT towards the provider exit; switch a family off to route it without NAT')
  }

  if (role === 'routing') {
    return tr('Routing role never uses NAT to preserve source IPs')
  }

  if (role === 'overlay') {
    if (mode === 'client') {
      return tr('Overlay client mode enables NAT as exit node')
    }
    return tr('Overlay server/hybrid mode uses pure forwarding without NAT')
  }

  return tr('NAT configuration based on Role and Mode combination')
})

// Auto-adjust NAT config and listen port when role/mode changes
watch([() => formData.value.role, () => formData.value.mode], ([newRole, newMode], [oldRole, oldMode]) => {
  // Adjust NAT config
  if (natEnabled.value) {
    formData.value.natConfig.enableIPv4NAT = true
  } else {
    formData.value.natConfig.enableIPv4NAT = false
    formData.value.natConfig.enableIPv6NAT = false
  }

  // Adjust listen port for mode changes
  if (newMode !== oldMode) {
    if (newMode === 'client') {
      formData.value.listenPort = 0
    } else if (formData.value.listenPort === 0) {
      formData.value.listenPort = 51820
    }
  }
})

// Reactive validation watchers - validate fields as user types
// This ensures validation happens consistently regardless of blur events
watch(() => formData.value.interfaceName, (newValue) => {
  if (newValue !== '') {
    errors.value.interfaceName = validateInterfaceName(newValue, props.initialData.interfaceName)
  }
})

watch(() => formData.value.listenPort, (newValue) => {
  errors.value.listenPort = validateListenPort(newValue, props.initialData.listenPort, props.initialData.interfaceName, formData.value.agentId)
})

// Re-validate port when agent changes (ports are agent-specific)
watch(() => formData.value.agentId, () => {
  if (formData.value.listenPort) {
    errors.value.listenPort = validateListenPort(formData.value.listenPort, props.initialData.listenPort, props.initialData.interfaceName, formData.value.agentId)
  }
  // Re-filter provider interfaces for the selected agent
  fetchOverlayProviderInterfaces()
})

watch(() => formData.value.address, (newValue) => {
  if (newValue !== '') {
    errors.value.address = validateIPv4Address(newValue, props.initialData.address)
  }
})

watch(() => formData.value.ipv6Address, (newValue) => {
  if (newValue !== '') {
    errors.value.ipv6Address = validateIPv6Address(newValue)
  } else {
    errors.value.ipv6Address = ''
  }
})

watch(() => formData.value.dns, (newValue) => {
  errors.value.dns = validateDNS(newValue)
})

watch(() => formData.value.mtu, (newValue) => {
  errors.value.mtu = validateMTU(newValue)
})

const closeModal = () => {
  emit('close')
}

// ---------------------------------------------------------------------------
// Live config-preview sidebar. Mirrors the gateway-side WireGuard config the
// agent will render from this formData. Pure presentation — derived entirely
// from existing reactive formData, no new source of truth. The interface
// variant (awg vs wg) only changes the filename label when obfuscation is on.
// ---------------------------------------------------------------------------
const previewObfEnabled = computed(() => formData.value?.obfuscation?.obfuscation_enabled === true)

const previewFileName = computed(() => {
  const name = (formData.value.interfaceName || 'wg0').trim() || 'wg0'
  return `${name}.conf`
})

const configPreview = computed(() => {
  const name = (formData.value.interfaceName || 'wg0').trim() || 'wg0'
  const port = String(formData.value.listenPort ?? '').trim()
  const mtu = String(formData.value.mtu ?? '').trim()
  const ip4 = (formData.value.address || '').trim()
  const ip6 = (formData.value.ipv6Address || '').trim()
  const dns = (formData.value.dns || '').trim()
  const mark = String(formData.value.fwMark ?? '').trim()
  const desc = (formData.value.description || '').trim()
  const mode = formData.value.mode
  const nat4 = natEnabled.value && formData.value.natConfig.enableIPv4NAT
  const nat6 = natEnabled.value && formData.value.natConfig.enableIPv6NAT

  const lines = []
  lines.push(`# Role: ${formData.value.role} · Mode: ${mode}`)
  if (desc) lines.push(`# ${desc}`)
  lines.push('[Interface]')
  lines.push(`Address    = ${ip4 || '—'}${ip6 ? ` , ${ip6}` : ''}`)
  if (mode !== 'client') lines.push(`ListenPort = ${port || '—'}`)
  lines.push(`MTU        = ${mtu || '1420'}`)
  if (dns) lines.push(`DNS        = ${dns}`)
  if (mark && mark !== '0') lines.push(`FwMark     = ${mark}`)
  lines.push('')
  lines.push(`# NAT  IPv4 ${nat4 ? 'on' : 'off'} · IPv6 ${nat6 ? 'on' : 'off'}`)
  if (nat4) lines.push('PostUp   = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE')
  if (nat6) lines.push('PostUp   = ip6tables -t nat -A POSTROUTING -o eth0 -j MASQUERADE')
  if (nat4) lines.push('PostDown = iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE')
  if (nat6) lines.push('PostDown = ip6tables -t nat -D POSTROUTING -o eth0 -j MASQUERADE')
  lines.push('')
  lines.push('# peers configured separately')
  return lines.join('\n')
})

const previewCopied = ref(false)
const copyConfig = async () => {
  const text = configPreview.value
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const ta = document.createElement('textarea')
      ta.value = text
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.focus()
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    previewCopied.value = true
    setTimeout(() => { previewCopied.value = false }, 1200)
  } catch (err) {
    console.warn('Failed to copy config preview:', err)
  }
}

// Overlay-clients role MUST link to a provider interface. Surfaced both
// as an inline error and as a submit-disable predicate.
const overlayProviderError = computed(() => {
  if (formData.value.role !== 'overlay_clients') return ''
  if (!formData.value.overlayProviderInterfaceId) {
    return tr('Overlay clients must link to a provider interface.')
  }
  return ''
})

// Computed property for form validity (used to disable submit button)
const isFormValid = computed(() => {
  return formData.value.agentId &&
         formData.value.interfaceName &&
         formData.value.address &&
         !errors.value.interfaceName &&
         !errors.value.listenPort &&
         !errors.value.address &&
         !errors.value.mtu &&
         !overlayProviderError.value
})

// Variant-switch warning state. Shown when an operator toggles
// obfuscation_enabled on/off on an existing (edit) interface. The agent
// has to tear down the old systemd unit and start the other variant
// (wg-quick@ vs awg-quick@), which briefly disconnects all connected
// peers. Confirm before submitting.
const showVariantSwitchWarning = ref(false)
const pendingSubmitData = ref(null)

// True when this modal is being used to EDIT an existing interface (vs
// CREATE a new one). Best signal: initialData has interfaceName matching
// the prefilled formData AND initialData has obfuscation_enabled defined.
const isEditMode = computed(() => {
  const init = props.initialData || {}
  return Boolean(init.interfaceName && init.obfuscation_enabled !== undefined)
})

// Tracks any obfuscation change that breaks existing peer .confs:
//   - obfuscation_enabled flipped on→off or off→on (interface variant
//     swap between wg-quick@ and awg-quick@)
//   - obfuscation_config tunnel-wide fields changed (H1-H4, S1-S4, I1-I5,
//     Jc/Jmin/Jmax) — per AmneziaWG spec these MUST match server and
//     ALL peers. Once the operator saves new values here the existing
//     peer .conf files become stale and must be re-downloaded + re-
//     imported in every peer's AmneziaWG client.
const variantWillSwitch = computed(() => {
  if (!isEditMode.value) return false
  const initialObf = props.initialData?.obfuscation_enabled === true
  const currentObf = formData.value?.obfuscation?.obfuscation_enabled === true
  // On/off flip is the biggest break (peer client has to switch between
  // vanilla and AWG modes too).
  if (initialObf !== currentObf) return true
  // If obfuscation stays disabled, no AWG fields are in play either way.
  if (!currentObf) return false
  // Both sides enabled — compare the tunnel-wide config fields. Any
  // change breaks existing peer .confs.
  const a = props.initialData?.obfuscation_config || {}
  const b = formData.value?.obfuscation?.obfuscation_config || {}
  const fields = ['jc', 'jmin', 'jmax', 's1', 's2', 's3', 's4',
                  'h1', 'h2', 'h3', 'h4', 'i1', 'i2', 'i3', 'i4', 'i5']
  for (const f of fields) {
    if ((a[f] ?? null) !== (b[f] ?? null)) return true
  }
  return false
})

const handleSubmit = () => {

  // Check if agent is selected
  if (!formData.value.agentId) {
    return
  }

  // overlay_clients role requires a provider interface link — block
  // submit even if user bypasses the disabled-button (e.g., keyboard).
  if (overlayProviderError.value) {
    return
  }

  // Validate all fields before submission
  const isValid = validateAll({
    interfaceName: formData.value.interfaceName,
    listenPort: formData.value.listenPort,
    address: formData.value.address,
    dns: formData.value.dns,
    agentId: formData.value.agentId
  }, {
    interfaceName: props.initialData.interfaceName,
    listenPort: props.initialData.listenPort,
    address: props.initialData.address
  })


  if (!isValid) {
    return
  }

  // Validate IPv6 if provided
  if (formData.value.ipv6Address) {
    const ipv6Error = validateIPv6Address(formData.value.ipv6Address)
    if (ipv6Error) {
      errors.value.ipv6Address = ipv6Error
      return
    }
  }

  // Parse DNS servers from comma-separated string
  const dnsServers = formData.value.dns
    ? formData.value.dns.split(',').map(s => s.trim()).filter(s => s)
    : []

  // Build address array with IPv4 and optionally IPv6
  const addresses = [formData.value.address]
  if (formData.value.ipv6Address) {
    addresses.push(formData.value.ipv6Address)
  }

  // Build submission data
  const submitData = {
    agent_id: formData.value.agentId,
    interface_name: formData.value.interfaceName,
    interface_role: formData.value.role,
    interface_mode: formData.value.mode,
    listen_port: formData.value.listenPort,
    address: addresses,
    dns: dnsServers,
    mtu: formData.value.mtu,
    nat_config: natEnabled.value ? {
      enable_ipv4_nat: formData.value.natConfig.enableIPv4NAT,
      enable_ipv6_nat: formData.value.natConfig.enableIPv6NAT
    } : {
      enable_ipv4_nat: false,
      enable_ipv6_nat: false
    },
    // Advanced options
    fw_mark: formData.value.fwMark || 0,
    table: formData.value.table || 'auto',
    description: formData.value.description || '',
    autostart: formData.value.autostart,
    pre_up: formData.value.preUp || '',
    // Only the operator's own commands; the role's NAT/forwarding rules are
    // generated and added by the server (post_up etc. mirror the conf and
    // are not sent, so the stored mirror is kept).
    custom_post_up: formData.value.postUp || '',
    custom_pre_down: formData.value.preDown || '',
    custom_post_down: formData.value.postDown || '',
    // AmneziaWG (DPI bypass) — flat per gateway API contract. Defensive
    // optional-chaining: formData.value.obfuscation should always be an
    // object (initialised from props.initialData and managed by the
    // ObfuscationSection's v-model), but race conditions during modal
    // mount/unmount or watcher-driven resets have shown undefined here.
    // Treat undefined as "obfuscation off" (safe default).
    obfuscation_enabled: formData.value.obfuscation?.obfuscation_enabled || false,
    obfuscation_config: formData.value.obfuscation?.obfuscation_config || null,
  }

  // Add overlay provider configuration if overlay_clients role
  if (formData.value.role === 'overlay_clients') {
    const selectedProvider = overlayProviderInterfaces.value.find(
      i => i.id === formData.value.overlayProviderInterfaceId
    )
    submitData.overlay_provider_interface_id = formData.value.overlayProviderInterfaceId
    submitData.overlay_provider_vpn_type = selectedProvider?.vpn_type || null
    submitData.overlay_routing_policy = formData.value.overlayRoutingPolicy
  }

  // If this is an EDIT and the obfuscation variant has flipped, show the
  // confirmation dialog instead of submitting immediately. The agent will
  // tear down the active systemd unit and switch wg-quick@ <-> awg-quick@,
  // which briefly disconnects all connected peers.
  if (variantWillSwitch.value) {
    pendingSubmitData.value = submitData
    showVariantSwitchWarning.value = true
    return
  }

  emit('submit', submitData)
  closeModal()
}

// Called when the operator confirms the variant switch.
const confirmVariantSwitch = () => {
  if (pendingSubmitData.value) {
    emit('submit', pendingSubmitData.value)
    pendingSubmitData.value = null
  }
  showVariantSwitchWarning.value = false
  closeModal()
}

// Called when the operator cancels the variant switch. Modal stays open
// so the user can fix the toggle.
const cancelVariantSwitch = () => {
  pendingSubmitData.value = null
  showVariantSwitchWarning.value = false
}
</script>

<style scoped>
/* ===========================================================================
   Advanced Interface Configuration dialog — console design.
   Self-contained: the admin-kit design tokens are NOT loaded globally in the
   app, so they are declared locally on .dlg and inherited by children. Scoped
   so the generic class names (.dlg, .inp, .sel, .tg, .btn, .code, .ocard,
   .stepper, etc.) cannot leak/collide with global styles.
   =========================================================================== */
.dlg {
  /* Only the tokens the app does NOT define. Everything else (--card,
     --surface-2, --fg*, --line*, --teal, --ok-fg, --warn-fg, --mono, --sans)
     inherits the app theme so the dialog follows light/dark mode. */
  --surface-3: rgba(127, 127, 127, .10);
  --ink-2: #0c1418;
  --teal-2: #19e0bd;

  position: relative;
  z-index: 1;
  width: 1240px;
  max-width: 100%;
  border: 1px solid var(--line-2);
  border-radius: 22px;
  background: var(--card);
  color: var(--fg);
  font-family: var(--sans);
  box-shadow: 0 50px 120px -40px rgba(0, 0, 0, .9), 0 0 0 1px rgba(0, 205, 171, .05);
  overflow: hidden;
  text-align: left;
}
.dlg *, .dlg *::before, .dlg *::after { box-sizing: border-box; }

/* header */
.dlg-head { display: flex; align-items: flex-start; gap: 16px; padding: 24px 30px; border-bottom: 1px solid var(--line); position: relative; background: radial-gradient(120% 200% at 92% 0%, rgba(0, 205, 171, .06), transparent 55%); }
.dlg-head::before { content: ""; position: absolute; top: 0; left: 0; right: 0; height: 2px; background: linear-gradient(90deg, var(--teal), transparent 70%); opacity: .7; }
.dlg-head .gi { width: 46px; height: 46px; border-radius: 12px; background: rgba(0, 205, 171, .1); border: 1px solid var(--line-teal); color: var(--teal); display: flex; align-items: center; justify-content: center; flex: none; }
.dlg-head .gi :deep(svg) { width: 24px; height: 24px; }
.dlg-head .k { font-family: var(--mono); font-size: 11px; letter-spacing: .16em; text-transform: uppercase; color: var(--teal); display: block; margin-bottom: 7px; }
.dlg-head .k .br { color: var(--fg-4); }
.dlg-head h2 { font-size: 21px; font-weight: 700; letter-spacing: -.015em; margin: 0; line-height: 1.15; color: var(--fg); }
.dlg-head .sub { font-size: 13.5px; color: var(--fg-2); margin: 6px 0 0; max-width: 62ch; line-height: 1.5; }
.dlg-head .x { position: absolute; top: 22px; right: 24px; width: 36px; height: 36px; border-radius: 10px; border: 1px solid var(--line-2); background: transparent; color: var(--fg-3); cursor: pointer; display: flex; align-items: center; justify-content: center; }
.dlg-head .x:hover { border-color: var(--line-teal); color: var(--teal); }
.dlg-head .x svg { width: 17px; height: 17px; }

/* two-column shell: form + preview */
.dlg-grid { display: grid; grid-template-columns: 1fr 360px; }
.form-pane { padding: 22px 30px 26px; min-width: 0; max-height: 82vh; overflow-y: auto; }
.prev-pane { border-left: 1px solid var(--line); background: var(--surface-2); position: relative; }

/* page tabs */
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 22px; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: var(--ink-2); background: var(--teal); }
/* second stacked section on a page (Network under Identity) gets a divider */
.pg.pg-stack { margin-top: 26px; padding-top: 26px; border-top: 1px solid var(--line); }

.dlg-sec + .dlg-sec { margin-top: 26px; padding-top: 26px; border-top: 1px solid var(--line); }
.sec-t { font-size: 15px; font-weight: 700; letter-spacing: -.01em; margin: 0 0 4px; color: var(--fg); }
.sec-d { font-size: 12.5px; color: var(--fg-3); margin: 0 0 16px; }

/* form bits */
.f2 { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }
.f3 { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 18px; }
.flabel { display: block; font-size: 13px; font-weight: 600; color: var(--fg); margin-bottom: 8px; }
.flabel .opt { color: var(--fg-4); font-weight: 400; }
.flabel .req { color: var(--warn-fg); }
.fhint { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-top: 7px; }
.fhint .teal { color: var(--teal); }
.fhint-err { color: var(--warn-fg); }
.inp, textarea.inp { width: 100%; font-family: var(--sans); font-size: 14.5px; color: var(--fg); background: var(--surface-2); border: 1px solid var(--line-2); border-radius: 11px; padding: 11px 13px; outline: none; transition: .2s; }
.inp::placeholder, textarea.inp::placeholder { color: var(--fg-4); }
.inp:focus, textarea.inp:focus { border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.inp.mono { font-family: var(--mono); font-size: 13.5px; }
.inp-err { border-color: var(--warn-fg); }
.inp-err:focus { box-shadow: 0 0 0 3px rgba(245, 158, 11, .18); }
textarea.inp { resize: vertical; min-height: 92px; font-family: var(--mono); font-size: 12.5px; line-height: 1.6; }

/* restyled Headless-UI Target Agent dropdown (looks like .sel/.selwrap) */
.sel.selbtn { width: 100%; display: flex; align-items: center; justify-content: space-between; font-family: var(--sans); font-size: 14.5px; color: var(--fg); background: var(--surface-2); border: 1px solid var(--line-2); border-radius: 11px; padding: 11px 13px; outline: none; cursor: pointer; transition: .2s; }
.sel.selbtn:focus { border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.sel.selbtn .truncate { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.selchev { width: 16px; height: 16px; flex: none; margin-left: 8px; color: var(--fg-3); }
.seldrop { position: absolute; z-index: 30; margin-top: 6px; width: 100%; max-height: 240px; overflow: auto; border-radius: 11px; background: var(--card); border: 1px solid var(--line-2); box-shadow: 0 20px 50px -20px rgba(0, 0, 0, .7); padding: 5px; }
.selopt { display: flex; align-items: center; justify-content: space-between; width: 100%; text-align: left; font-size: 14px; color: var(--fg); background: transparent; border: 0; border-radius: 8px; padding: 9px 11px; cursor: pointer; }
.selopt:hover, .selopt-active { background: rgba(0, 205, 171, .12); color: var(--teal); }
.selopt-sel { font-weight: 600; }
.selopt .truncate { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.selopt-check { width: 16px; height: 16px; flex: none; color: var(--teal); }

/* role/mode cards */
.opt-col { display: flex; flex-direction: column; gap: 10px; }
.ocard { position: relative; border: 1px solid var(--line-2); border-radius: 13px; background: var(--surface-2); padding: 14px 16px 14px 44px; cursor: pointer; transition: .2s; }
.ocard:hover { border-color: var(--line-teal); }
.ocard.sel { border-color: var(--teal); background: rgba(0, 205, 171, .07); box-shadow: 0 0 0 1px var(--teal); }
.ocard .radio { position: absolute; left: 15px; top: 16px; width: 17px; height: 17px; border-radius: 50%; border: 2px solid var(--line-2); transition: .2s; }
.ocard.sel .radio { border-color: var(--teal); }
.ocard.sel .radio::after { content: ""; position: absolute; inset: 3px; border-radius: 50%; background: var(--teal); }
.ocard h4 { font-size: 14px; font-weight: 600; margin: 0 0 4px; color: var(--fg); }
.ocard p { font-size: 12px; line-height: 1.45; color: var(--fg-3); margin: 0; }
.natbadge { display: inline-flex; align-items: center; gap: 6px; margin-top: 10px; font-family: var(--mono); font-size: 10.5px; font-weight: 600; padding: 3px 9px; border-radius: 7px; }
.natbadge.on { color: var(--teal); background: rgba(0, 205, 171, .12); border: 1px solid var(--line-teal); }
.natbadge.off { color: var(--fg-3); background: rgba(255, 255, 255, .04); border: 1px solid var(--line); }
.natbadge svg { width: 12px; height: 12px; }

/* overlay-provider sub-section (overlay_clients role) */
.overlay-cfg { margin-top: 16px; display: flex; flex-direction: column; gap: 14px; padding: 16px; border-radius: 13px; border: 1px solid var(--line-teal); background: rgba(0, 205, 171, .06); }
.overlay-cfg-h { display: flex; align-items: center; gap: 8px; font-size: 13px; font-weight: 600; color: var(--fg); margin: 0; }
.overlay-cfg-h :deep(svg) { color: var(--teal); }
.overlay-empty { display: flex; align-items: center; gap: 8px; font-size: 12px; color: var(--warn-fg); }

/* NAT card */
.natcard { border: 1px solid var(--line); border-radius: 13px; background: var(--surface-2); padding: 16px; margin-top: 14px; }
.natcard .nh { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; margin-bottom: 12px; }
.natcard .nh b { font-size: 14px; font-weight: 600; color: var(--fg); }
.natcard .nh p { font-size: 11.5px; color: var(--fg-3); margin: 4px 0 0; line-height: 1.4; }
.natcard .en { font-family: var(--mono); font-size: 10.5px; font-weight: 600; color: var(--teal); background: rgba(0, 205, 171, .12); border: 1px solid var(--line-teal); border-radius: 7px; padding: 4px 9px; flex: none; }
.natcard .en.en-off { color: var(--fg-3); background: rgba(255, 255, 255, .04); border-color: var(--line); }
.natrow { display: flex; align-items: center; justify-content: space-between; padding: 8px 0; }
.natrow span { font-size: 13px; color: var(--fg-2); }

/* toggle switch */
.tg { width: 42px; height: 24px; border-radius: 9999px; background: var(--surface-3); position: relative; cursor: pointer; transition: .2s; border: 1px solid var(--line); flex: none; padding: 0; }
.tg.on { background: var(--teal); border-color: var(--teal); }
.tg::after { content: ""; position: absolute; top: 2px; left: 2px; width: 18px; height: 18px; border-radius: 50%; background: #fff; transition: .2s; box-shadow: 0 1px 3px rgba(0, 0, 0, .4); }
.tg.on::after { left: 20px; }

/* advanced */
.adv-h { display: flex; align-items: center; justify-content: space-between; cursor: pointer; }
.adv-h .chev { width: 20px; height: 20px; color: var(--fg-3); transition: transform .2s; }
.adv-h.open .chev { transform: rotate(180deg); }
.autostart { display: flex; align-items: center; gap: 10px; }
.autostart .sbx { font-family: var(--mono); font-size: 11px; color: var(--fg-4); }
.hooks { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }
.dpi-wrap { margin-top: 22px; }

/* ===== PREVIEW SIDEBAR ===== */
.prev-inner { position: sticky; top: 0; padding: 24px 24px 20px; display: flex; flex-direction: column; height: 100%; box-sizing: border-box; }
.prev-h { display: flex; align-items: center; justify-content: space-between; margin-bottom: 6px; }
.prev-h .t { font-family: var(--mono); font-size: 11px; letter-spacing: .12em; text-transform: uppercase; color: var(--teal); display: flex; align-items: center; gap: 8px; }
.prev-h .t svg { width: 14px; height: 14px; }
.prev-h .cp { width: 30px; height: 30px; border-radius: 8px; border: 1px solid var(--line-2); background: transparent; color: var(--fg-3); cursor: pointer; display: flex; align-items: center; justify-content: center; }
.prev-h .cp:hover { border-color: var(--line-teal); color: var(--teal); }
.prev-h .cp svg { width: 14px; height: 14px; }
.prev-file { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-bottom: 12px; }
.prev-file b { color: var(--fg-2); font-weight: 500; }
.code { flex: 1; border: 1px solid var(--line); border-radius: 13px; background: var(--card); padding: 16px; overflow: auto; min-height: 340px; }
.code pre { margin: 0; font-family: var(--mono); font-size: 12px; line-height: 1.75; color: var(--fg-2); white-space: pre-wrap; word-break: break-word; }
.code .sect { color: var(--teal); font-weight: 600; }
.code .cmt { color: var(--fg-4); }
.code .key { color: var(--fg-3); }
.code .val { color: var(--fg); }
.code .on { color: var(--ok-fg); }
.code .off { color: var(--fg-3); }
.prev-stat { display: flex; align-items: center; gap: 9px; margin-top: 14px; font-family: var(--mono); font-size: 11.5px; color: var(--ok-fg); }
.prev-stat .pdot { width: 7px; height: 7px; border-radius: 50%; background: var(--ok-fg); box-shadow: 0 0 8px var(--ok-fg); }
.prev-meta { display: flex; gap: 8px; margin-top: 14px; flex-wrap: wrap; }
.prev-chip { font-family: var(--mono); font-size: 10.5px; color: var(--fg-2); background: var(--surface-3); border: 1px solid var(--line); border-radius: 7px; padding: 4px 9px; }
.prev-chip b { color: var(--teal); font-weight: 600; }

/* footer */
.dlg-foot { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 18px 30px; border-top: 1px solid var(--line); background: var(--surface-2); }
.foot-hint { font-family: var(--mono); font-size: 11.5px; color: var(--fg-4); }
.foot-hint .teal { color: var(--teal); }
.foot-hint b { color: var(--fg-2); font-weight: 600; }
.foot-btns { display: flex; gap: 12px; }
.btn { display: inline-flex; align-items: center; gap: 8px; font-family: var(--sans); font-weight: 600; font-size: 14px; border: 0; cursor: pointer; border-radius: 11px; padding: 11px 22px; transition: .2s; }
.btn-ghost { background: transparent; color: var(--fg); border: 1px solid var(--line-2); }
.btn-ghost:hover { border-color: var(--line-teal); }
.btn-primary { background: var(--teal); color: #04231d; box-shadow: 0 10px 24px -10px rgba(0, 205, 171, .6); }
.btn-primary:hover { background: var(--teal-2); transform: translateY(-1px); }
.btn.btn-disabled { opacity: .5; cursor: not-allowed; box-shadow: none; transform: none; }
.btn svg { width: 16px; height: 16px; }

@media (max-width: 1080px) {
  .dlg-grid { grid-template-columns: 1fr; }
  .prev-pane { border-left: 0; border-top: 1px solid var(--line); }
  .prev-inner { position: static; }
}
@media (max-width: 680px) {
  .f2, .f3, .hooks { grid-template-columns: 1fr; }
}
</style>
