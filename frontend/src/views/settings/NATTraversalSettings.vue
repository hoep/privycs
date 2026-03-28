<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="card p-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-text">NAT Traversal</h2>
          <p class="mt-1 text-sm text-text-secondary">
            STUN/TURN relay server for clients behind restrictive NATs, firewalls, and CGNAT
          </p>
        </div>
        <div class="flex items-center gap-3">
          <span
            :class="[
              'inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-medium',
              status.server_running
                ? 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400'
                : 'bg-surface-secondary text-text-tertiary'
            ]"
          >
            <span :class="['h-2 w-2 rounded-full', status.server_running ? 'bg-success-500 animate-pulse' : 'bg-text-tertiary']"></span>
            {{ status.server_running ? 'Running' : 'Stopped' }}
          </span>
          <button
            @click="loadData"
            :disabled="loading"
            class="inline-flex items-center p-2 bg-surface-tertiary hover:bg-surface-secondary text-text rounded-lg focus:outline-none focus:ring-2 focus:ring-border focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ArrowPathIcon :class="['h-4 w-4', loading && 'animate-spin']" />
            <span class="sr-only">Refresh</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="card p-12 text-center">
      <div class="inline-flex items-center gap-2 text-text-secondary">
        <svg class="animate-spin h-5 w-5" viewBox="0 0 24 24" fill="none">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
        </svg>
        Loading configuration...
      </div>
    </div>

    <template v-else>
      <!-- ================================================================ -->
      <!-- STUN Server Card                                                 -->
      <!-- ================================================================ -->
      <div class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-3">
              <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-info-100 dark:bg-info-900/30">
                <SignalIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-text">STUN Server</h3>
                <p class="text-sm text-text-secondary">Endpoint discovery for NAT type detection (RFC 5389)</p>
              </div>
            </div>
            <SwitchGroup>
              <div class="flex items-center gap-3">
                <SwitchLabel class="text-sm font-medium text-text-secondary">
                  {{ config.stun_enabled ? 'Enabled' : 'Disabled' }}
                </SwitchLabel>
                <Switch
                  v-model="config.stun_enabled"
                  :class="[
                    config.stun_enabled ? 'bg-primary-600' : 'bg-surface-tertiary',
                    'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface'
                  ]"
                >
                  <span class="sr-only">Enable STUN</span>
                  <span
                    :class="[
                      config.stun_enabled ? 'translate-x-5' : 'translate-x-0',
                      'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                    ]"
                  >
                    <span
                      :class="[
                        config.stun_enabled ? 'opacity-0 duration-100 ease-out' : 'opacity-100 duration-200 ease-in',
                        'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                      ]"
                      aria-hidden="true"
                    >
                      <svg class="h-3 w-3 text-text-secondary" fill="none" viewBox="0 0 12 12">
                        <path d="M4 8l2-2m0 0l2-2M6 6L4 4m2 2l2 2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                    </span>
                    <span
                      :class="[
                        config.stun_enabled ? 'opacity-100 duration-200 ease-in' : 'opacity-0 duration-100 ease-out',
                        'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                      ]"
                      aria-hidden="true"
                    >
                      <svg class="h-3 w-3 text-primary-600" fill="currentColor" viewBox="0 0 12 12">
                        <path d="M3.707 5.293a1 1 0 00-1.414 1.414l1.414-1.414zM5 8l-.707.707a1 1 0 001.414 0L5 8zm4.707-3.293a1 1 0 00-1.414-1.414l1.414 1.414zm-7.414 2l2 2 1.414-1.414-2-2-1.414 1.414zm3.414 2l4-4-1.414-1.414-4 4 1.414 1.414z" />
                      </svg>
                    </span>
                  </span>
                </Switch>
              </div>
            </SwitchGroup>
          </div>
        </div>

        <transition
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="opacity-0 -translate-y-1"
          enter-to-class="opacity-100 translate-y-0"
          leave-active-class="transition duration-150 ease-in"
          leave-from-class="opacity-100 translate-y-0"
          leave-to-class="opacity-0 -translate-y-1"
        >
          <div v-if="config.stun_enabled" class="p-6">
            <div class="max-w-xs">
              <label class="block text-sm font-medium text-text mb-1.5">STUN Port</label>
              <NumberInput
                v-model="config.stun_port"
                :min="1"
                :max="65535"
                :step="1"
                placeholder="3478"
              />
              <p class="mt-1.5 text-xs text-text-tertiary">Standard STUN/TURN shared port (RFC default: 3478)</p>
            </div>
          </div>
        </transition>
      </div>

      <!-- ================================================================ -->
      <!-- TURN Relay Server Card                                           -->
      <!-- ================================================================ -->
      <div class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-3">
              <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-warning-100 dark:bg-warning-900/30">
                <ArrowsRightLeftIcon class="h-5 w-5 text-warning-600 dark:text-warning-400" />
              </div>
              <div>
                <h3 class="text-base font-semibold text-text">TURN Relay Server</h3>
                <p class="text-sm text-text-secondary">UDP/TCP relay for clients that cannot connect directly (symmetric NAT, firewalls)</p>
              </div>
            </div>
            <SwitchGroup>
              <div class="flex items-center gap-3">
                <SwitchLabel class="text-sm font-medium text-text-secondary">
                  {{ config.turn_enabled ? 'Enabled' : 'Disabled' }}
                </SwitchLabel>
                <Switch
                  v-model="config.turn_enabled"
                  :class="[
                    config.turn_enabled ? 'bg-primary-600' : 'bg-surface-tertiary',
                    'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface'
                  ]"
                >
                  <span class="sr-only">Enable TURN</span>
                  <span
                    :class="[
                      config.turn_enabled ? 'translate-x-5' : 'translate-x-0',
                      'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                    ]"
                  >
                    <span
                      :class="[
                        config.turn_enabled ? 'opacity-0 duration-100 ease-out' : 'opacity-100 duration-200 ease-in',
                        'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                      ]"
                      aria-hidden="true"
                    >
                      <svg class="h-3 w-3 text-text-secondary" fill="none" viewBox="0 0 12 12">
                        <path d="M4 8l2-2m0 0l2-2M6 6L4 4m2 2l2 2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                    </span>
                    <span
                      :class="[
                        config.turn_enabled ? 'opacity-100 duration-200 ease-in' : 'opacity-0 duration-100 ease-out',
                        'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                      ]"
                      aria-hidden="true"
                    >
                      <svg class="h-3 w-3 text-primary-600" fill="currentColor" viewBox="0 0 12 12">
                        <path d="M3.707 5.293a1 1 0 00-1.414 1.414l1.414-1.414zM5 8l-.707.707a1 1 0 001.414 0L5 8zm4.707-3.293a1 1 0 00-1.414-1.414l1.414 1.414zm-7.414 2l2 2 1.414-1.414-2-2-1.414 1.414zm3.414 2l4-4-1.414-1.414-4 4 1.414 1.414z" />
                      </svg>
                    </span>
                  </span>
                </Switch>
              </div>
            </SwitchGroup>
          </div>
        </div>

        <transition
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="opacity-0 -translate-y-1"
          enter-to-class="opacity-100 translate-y-0"
          leave-active-class="transition duration-150 ease-in"
          leave-from-class="opacity-100 translate-y-0"
          leave-to-class="opacity-0 -translate-y-1"
        >
          <div v-if="config.turn_enabled" class="divide-y divide-border">
            <!-- Relay Port Range & External IP -->
            <div class="p-6">
              <h4 class="text-sm font-semibold text-text mb-4">Network Configuration</h4>
              <div class="grid grid-cols-1 md:grid-cols-3 gap-x-6 gap-y-5">
                <div>
                  <label class="block text-sm font-medium text-text mb-1.5">Relay Port Min</label>
                  <NumberInput
                    v-model="config.turn_relay_port_min"
                    :min="1024"
                    :max="65535"
                    :step="1"
                    placeholder="49152"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-text mb-1.5">Relay Port Max</label>
                  <NumberInput
                    v-model="config.turn_relay_port_max"
                    :min="1024"
                    :max="65535"
                    :step="1"
                    placeholder="65535"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-text mb-1.5">External IP</label>
                  <input
                    type="text"
                    v-model="config.turn_external_ip"
                    class="block w-full rounded-md border border-border bg-surface py-1.5 px-3 text-sm text-text shadow-sm transition-colors focus:border-primary-500 focus:ring-2 focus:ring-inset focus:ring-primary-500/20 placeholder:text-text-tertiary"
                    placeholder="Auto-detect"
                  />
                  <p class="mt-1.5 text-xs text-text-tertiary">Public IP for relay addresses (auto-detected if empty)</p>
                </div>
              </div>
            </div>

            <!-- TURNS (TLS) Sub-Section -->
            <div class="p-6">
              <div class="rounded-lg border border-border bg-surface-secondary/50 p-4">
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-3">
                    <LockClosedIcon class="h-5 w-5 text-text-secondary" />
                    <div>
                      <h4 class="text-sm font-semibold text-text">TURNS (TLS Encryption)</h4>
                      <p class="text-xs text-text-tertiary">Encrypt TURN traffic to bypass deep packet inspection</p>
                    </div>
                  </div>
                  <SwitchGroup>
                    <Switch
                      v-model="config.turn_tls_enabled"
                      :class="[
                        config.turn_tls_enabled ? 'bg-primary-600' : 'bg-surface-tertiary',
                        'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface'
                      ]"
                    >
                      <span class="sr-only">Enable TURNS</span>
                      <span
                        :class="[
                          config.turn_tls_enabled ? 'translate-x-5' : 'translate-x-0',
                          'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                        ]"
                      >
                        <span
                          :class="[
                            config.turn_tls_enabled ? 'opacity-0 duration-100 ease-out' : 'opacity-100 duration-200 ease-in',
                            'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                          ]"
                          aria-hidden="true"
                        >
                          <svg class="h-3 w-3 text-text-secondary" fill="none" viewBox="0 0 12 12">
                            <path d="M4 8l2-2m0 0l2-2M6 6L4 4m2 2l2 2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                          </svg>
                        </span>
                        <span
                          :class="[
                            config.turn_tls_enabled ? 'opacity-100 duration-200 ease-in' : 'opacity-0 duration-100 ease-out',
                            'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                          ]"
                          aria-hidden="true"
                        >
                          <svg class="h-3 w-3 text-primary-600" fill="currentColor" viewBox="0 0 12 12">
                            <path d="M3.707 5.293a1 1 0 00-1.414 1.414l1.414-1.414zM5 8l-.707.707a1 1 0 001.414 0L5 8zm4.707-3.293a1 1 0 00-1.414-1.414l1.414 1.414zm-7.414 2l2 2 1.414-1.414-2-2-1.414 1.414zm3.414 2l4-4-1.414-1.414-4 4 1.414 1.414z" />
                          </svg>
                        </span>
                      </span>
                    </Switch>
                  </SwitchGroup>
                </div>
                <transition
                  enter-active-class="transition duration-150 ease-out"
                  enter-from-class="opacity-0"
                  enter-to-class="opacity-100"
                  leave-active-class="transition duration-100 ease-in"
                  leave-from-class="opacity-100"
                  leave-to-class="opacity-0"
                >
                  <div v-if="config.turn_tls_enabled" class="mt-4 max-w-xs">
                    <label class="block text-sm font-medium text-text mb-1.5">TURNS Port</label>
                    <NumberInput
                      v-model="config.turn_tls_port"
                      :min="1"
                      :max="65535"
                      :step="1"
                      placeholder="5349"
                    />
                  </div>
                </transition>
              </div>
            </div>

            <!-- Limits & Credentials -->
            <div class="p-6">
              <h4 class="text-sm font-semibold text-text mb-4">Limits &amp; Credentials</h4>
              <div class="grid grid-cols-1 md:grid-cols-3 gap-x-6 gap-y-5">
                <div>
                  <label class="block text-sm font-medium text-text mb-1.5">Max Bandwidth</label>
                  <NumberInput
                    v-model="config.turn_max_relay_bandwidth_mbps"
                    :min="1"
                    :max="10000"
                    :step="10"
                    suffix="Mbps"
                  />
                </div>
                <div>
                  <label class="block text-sm font-medium text-text mb-1.5">Max Allocations</label>
                  <NumberInput
                    v-model="config.turn_max_allocations"
                    :min="1"
                    :max="10000"
                    :step="10"
                  />
                  <p class="mt-1.5 text-xs text-text-tertiary">Maximum concurrent relay sessions</p>
                </div>
                <div>
                  <label class="block text-sm font-medium text-text mb-1.5">Credential TTL</label>
                  <NumberInput
                    v-model="config.turn_credential_ttl_seconds"
                    :min="300"
                    :max="604800"
                    :step="3600"
                    suffix="sec"
                  />
                  <p class="mt-1.5 text-xs text-text-tertiary">How long TURN credentials remain valid</p>
                </div>
              </div>
            </div>

            <!-- Realm -->
            <div class="p-6">
              <div class="max-w-md">
                <label class="block text-sm font-medium text-text mb-1.5">Realm</label>
                <input
                  type="text"
                  v-model="config.turn_realm"
                  class="block w-full rounded-md border border-border bg-surface py-1.5 px-3 text-sm text-text shadow-sm transition-colors focus:border-primary-500 focus:ring-2 focus:ring-inset focus:ring-primary-500/20 placeholder:text-text-tertiary"
                  placeholder="Auto (gateway hostname)"
                />
                <p class="mt-1.5 text-xs text-text-tertiary">TURN realm identifier (auto-set to gateway hostname if empty)</p>
              </div>
            </div>
          </div>
        </transition>
      </div>

      <!-- ================================================================ -->
      <!-- Save Button                                                      -->
      <!-- ================================================================ -->
      <div class="flex justify-end">
        <button
          @click="saveConfig"
          :disabled="saving"
          class="inline-flex items-center px-4 py-2.5 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowPathIcon v-if="saving" class="animate-spin -ml-1 mr-2 h-4 w-4" />
          <CheckIcon v-else class="-ml-1 mr-2 h-4 w-4" />
          {{ saving ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>

      <!-- ================================================================ -->
      <!-- Server Status & Sessions Card                                    -->
      <!-- ================================================================ -->
      <div class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary-100 dark:bg-primary-900/30">
              <ChartBarIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <h3 class="text-base font-semibold text-text">Server Status</h3>
              <p class="text-sm text-text-secondary">Real-time STUN/TURN server metrics and active relay sessions</p>
            </div>
          </div>
        </div>

        <div class="p-6">
          <!-- Stat Cards -->
          <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
            <div class="rounded-lg border border-border bg-surface-secondary/50 p-4 text-center">
              <div class="text-2xl font-bold tabular-nums text-text">{{ status.active_allocations || 0 }}</div>
              <div class="mt-1 text-xs font-medium text-text-tertiary uppercase tracking-wider">Active Sessions</div>
            </div>
            <div class="rounded-lg border border-border bg-surface-secondary/50 p-4 text-center">
              <div class="text-2xl font-bold tabular-nums text-text">{{ formatBytes(status.total_bytes_relayed || 0) }}</div>
              <div class="mt-1 text-xs font-medium text-text-tertiary uppercase tracking-wider">Total Relayed</div>
            </div>
            <div class="rounded-lg border border-border bg-surface-secondary/50 p-4 text-center">
              <div class="text-2xl font-bold tabular-nums text-text font-mono">{{ status.listen_address || '-' }}</div>
              <div class="mt-1 text-xs font-medium text-text-tertiary uppercase tracking-wider">Listen Address</div>
            </div>
            <div class="rounded-lg border border-border bg-surface-secondary/50 p-4 text-center">
              <div class="text-2xl font-bold tabular-nums text-text">{{ formatUptime(status.uptime_seconds || 0) }}</div>
              <div class="mt-1 text-xs font-medium text-text-tertiary uppercase tracking-wider">Uptime</div>
            </div>
          </div>

          <!-- Active Sessions Table -->
          <div v-if="sessions.length > 0">
            <h4 class="text-sm font-semibold text-text mb-3">Active Relay Sessions</h4>
            <div class="overflow-x-auto rounded-lg border border-border">
              <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                  <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-text-tertiary uppercase tracking-wider">Client</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-text-tertiary uppercase tracking-wider">Agent</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-text-tertiary uppercase tracking-wider">Protocol</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-text-tertiary uppercase tracking-wider">NAT Type</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-text-tertiary uppercase tracking-wider">Method</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-text-tertiary uppercase tracking-wider">Traffic</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-text-tertiary uppercase tracking-wider">Duration</th>
                    <th class="px-4 py-3 text-right text-xs font-medium text-text-tertiary uppercase tracking-wider">Action</th>
                  </tr>
                </thead>
                <tbody class="bg-surface divide-y divide-border">
                  <tr v-for="s in sessions" :key="s.id" class="hover:bg-surface-secondary/50 transition-colors">
                    <td class="px-4 py-3 text-sm text-text font-mono whitespace-nowrap">{{ s.client_ip }}:{{ s.client_port }}</td>
                    <td class="px-4 py-3 text-sm text-text whitespace-nowrap">{{ s.agent_id }}</td>
                    <td class="px-4 py-3 text-sm text-text whitespace-nowrap">{{ s.protocol || '-' }}</td>
                    <td class="px-4 py-3 whitespace-nowrap">
                      <span :class="natTypeBadgeClass(s.nat_type)">{{ formatNATType(s.nat_type) }}</span>
                    </td>
                    <td class="px-4 py-3 whitespace-nowrap">
                      <span :class="methodBadgeClass(s.connection_method)">{{ formatMethod(s.connection_method) }}</span>
                    </td>
                    <td class="px-4 py-3 text-sm text-text font-mono whitespace-nowrap">{{ formatBytes(s.bytes_relayed_rx + s.bytes_relayed_tx) }}</td>
                    <td class="px-4 py-3 text-sm text-text-secondary whitespace-nowrap">{{ formatDuration(s.started_at) }}</td>
                    <td class="px-4 py-3 text-right whitespace-nowrap">
                      <button
                        @click="closeSession(s.id)"
                        class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors"
                      >
                        <XMarkIcon class="h-3.5 w-3.5" />
                        Close
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
              <div class="px-6 py-4 bg-surface-secondary border-t border-border">
                <div class="flex items-center justify-between">
                  <span class="text-sm text-text-secondary">
                    {{ sessions.length }} item(s)
                  </span>
                </div>
              </div>
            </div>
          </div>
          <div v-else class="text-center py-8">
            <SignalSlashIcon class="mx-auto h-8 w-8 text-text-tertiary" />
            <p class="mt-2 text-sm text-text-tertiary">No active relay sessions</p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Switch, SwitchGroup, SwitchLabel } from '@headlessui/vue'
import {
  ArrowPathIcon,
  ArrowsRightLeftIcon,
  ChartBarIcon,
  CheckIcon,
  LockClosedIcon,
  SignalIcon,
  SignalSlashIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import * as natTraversalApi from '@/services/natTraversalApi'
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()

const loading = ref(true)
const saving = ref(false)
const config = ref({
  stun_enabled: true,
  stun_port: 3478,
  turn_enabled: false,
  turn_relay_port_min: 49152,
  turn_relay_port_max: 65535,
  turn_tls_enabled: false,
  turn_tls_port: 5349,
  turn_external_ip: '',
  turn_realm: '',
  turn_max_relay_bandwidth_mbps: 100,
  turn_max_allocations: 500,
  turn_credential_ttl_seconds: 86400
})
const status = ref({})
const sessions = ref([])

async function loadData() {
  loading.value = true
  try {
    const [cfgData, statusData, sessionsData] = await Promise.all([
      natTraversalApi.getConfig(),
      natTraversalApi.getStatus(),
      natTraversalApi.getSessions()
    ])
    config.value = cfgData
    status.value = statusData
    sessions.value = sessionsData.sessions || []
  } catch (err) {
    console.error('Failed to load NAT traversal data:', err)
    showToast('Failed to load NAT traversal configuration', 'error')
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const result = await natTraversalApi.updateConfig({
      stun_enabled: config.value.stun_enabled,
      stun_port: config.value.stun_port,
      turn_enabled: config.value.turn_enabled,
      turn_relay_port_min: config.value.turn_relay_port_min,
      turn_relay_port_max: config.value.turn_relay_port_max,
      turn_tls_enabled: config.value.turn_tls_enabled,
      turn_tls_port: config.value.turn_tls_port,
      turn_external_ip: config.value.turn_external_ip || null,
      turn_realm: config.value.turn_realm || null,
      turn_max_relay_bandwidth_mbps: config.value.turn_max_relay_bandwidth_mbps,
      turn_max_allocations: config.value.turn_max_allocations,
      turn_credential_ttl_seconds: config.value.turn_credential_ttl_seconds
    })
    config.value = result
    showToast('NAT traversal configuration saved', 'success')

    // Refresh status after config change
    const statusData = await natTraversalApi.getStatus()
    status.value = statusData
  } catch (err) {
    console.error('Failed to save config:', err)
    showToast('Failed to save configuration', 'error')
  } finally {
    saving.value = false
  }
}

async function closeSession(sessionId) {
  try {
    await natTraversalApi.closeSession(sessionId)
    sessions.value = sessions.value.filter(s => s.id !== sessionId)
    showToast('Session closed', 'success')
  } catch (err) {
    showToast('Failed to close session', 'error')
  }
}

function formatBytes(bytes) {
  if (!bytes || bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return (bytes / Math.pow(1024, i)).toFixed(1) + ' ' + units[i]
}

function formatUptime(seconds) {
  if (!seconds) return '-'
  const d = Math.floor(seconds / 86400)
  const h = Math.floor((seconds % 86400) / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (d > 0) return `${d}d ${h}h`
  if (h > 0) return `${h}h ${m}m`
  return `${m}m`
}

function formatDuration(startedAt) {
  if (!startedAt) return '-'
  const ms = Date.now() - new Date(startedAt).getTime()
  const minutes = Math.floor(ms / 60000)
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.floor(minutes / 60)
  return `${hours}h ${minutes % 60}m ago`
}

function formatNATType(type) {
  const labels = {
    full_cone: 'Full Cone',
    restricted_cone: 'Restricted',
    port_restricted: 'Port Restricted',
    symmetric: 'Symmetric'
  }
  return labels[type] || 'Unknown'
}

function formatMethod(method) {
  const labels = {
    direct: 'Direct',
    stun_assisted: 'STUN',
    turn_relay: 'TURN Relay',
    tcp_tunnel: 'TCP Tunnel'
  }
  return labels[method] || method || '-'
}

function natTypeBadgeClass(type) {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset'
  switch (type) {
    case 'full_cone': return `${base} bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30`
    case 'restricted_cone': return `${base} bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-400/10 dark:text-info-400 dark:ring-info-400/30`
    case 'port_restricted': return `${base} bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30`
    case 'symmetric': return `${base} bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30`
    default: return `${base} bg-surface-secondary text-text-tertiary ring-border`
  }
}

function methodBadgeClass(method) {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset'
  switch (method) {
    case 'direct': return `${base} bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30`
    case 'stun_assisted': return `${base} bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-400/10 dark:text-info-400 dark:ring-info-400/30`
    case 'turn_relay': return `${base} bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30`
    case 'tcp_tunnel': return `${base} bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30`
    default: return `${base} bg-surface-secondary text-text-tertiary ring-border`
  }
}

onMounted(() => {
  loadData()
})
</script>
