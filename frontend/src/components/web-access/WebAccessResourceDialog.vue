<template>
  <!--
    WebAccessResourceDialog — NPM-style tabbed editor for a Web Access resource.

    Tabs (9):
      0  Details           — identity, target, path mode, active, description
      1  Custom Locations  — per-path overrides (repeatable rows)
      2  Host & Headers    — Host header mode, X-Forwarded-Proto, custom/response headers
      3  Response          — rewrite_redirects, rewrite_cookies, rewrite_body
      4  TLS               — insecure_skip_verify, CA cert PEM, tls_servername
      5  WebSocket         — websocket_enabled, stream_responses
      6  Timeouts          — connect / read / idle timeouts
      7  Security & Access — MFA, users/groups, block exploits, rate limit, basic auth, HSTS
      8  Caching           — cache_assets

    Design decisions:
    - Tab bar scrolls horizontally on mobile (overflow-x-auto, no wrap).
    - All inputs use semantic tokens only (no raw color classes).
    - AppSwitch for all boolean toggles (description prop carries helper text).
    - AppListbox for all selects.
    - basic_auth_password is write-only — never pre-filled, placeholder explains.
    - Header/response-header tables use repeated {key, value} rows with add/remove.
    - custom_locations rows each get Protocol / Host / Port / Path.
  -->
  <TransitionRoot :show="show" as="template">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
        leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-3 sm:p-4">
          <TransitionChild
            enter="ease-out duration-300" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
            leave="ease-in duration-200" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-5xl transform rounded-2xl bg-surface shadow-2xl transition-all border border-border flex flex-col max-h-[90vh]">

              <!-- ── Dialog Header ─────────────────────────────────────── -->
              <div class="px-6 py-4 border-b border-border flex-shrink-0">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ WEB ACCESS ]</div>
                    <DialogTitle class="text-lg font-semibold text-text">
                      {{ resource ? 'Edit Resource' : 'Add Resource' }}
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      <template v-if="resource && selectedDomain">
                        <span style="font-family:var(--mono)">{{ form.subdomain }}.{{ selectedDomain.base_domain }}</span>
                      </template>
                      <template v-else>Clientless reverse-proxy access to an internal resource.</template>
                    </p>
                  </div>
                  <div class="flex items-center gap-3">
                    <!-- Health indicator when editing -->
                    <template v-if="resource">
                      <span class="relative flex-shrink-0 w-2 h-2">
                        <span v-if="resource.health_status === 'healthy'"
                          class="animate-ping absolute inline-flex h-full w-full rounded-full bg-success-400 opacity-75"
                          style="animation-duration:3s" />
                        <span :class="healthDotClass(resource.health_status)"
                          class="relative inline-flex w-2 h-2 rounded-full" />
                      </span>
                      <span class="text-xs capitalize" style="color:var(--fg-3)">{{ resource.health_status || 'unknown' }}</span>
                    </template>
                    <button
                      type="button"
                      class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                      style="color:var(--fg-3)"
                      @mouseover="$event.currentTarget.style.color='var(--fg)'"
                      @mouseout="$event.currentTarget.style.color='var(--fg-3)'"
                      @click="$emit('close')"
                      aria-label="Close dialog"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>
              </div>

              <!-- ── Tab Bar (pill segmented control — matches the expert dialogs) ── -->
              <div class="flex-shrink-0 px-6 pt-5">
                <div class="tabs2" role="tablist" aria-label="Resource settings tabs">
                  <button
                    v-for="(tab, i) in TABS"
                    :key="tab.id"
                    type="button"
                    role="tab"
                    @click="activeTab = i"
                    :aria-selected="activeTab === i"
                    :class="{ active: activeTab === i }"
                  >
                    {{ tab.label }}
                  </button>
                </div>
              </div>

              <!-- ── Tab Panels ──────────────────────────────────────── -->
              <div class="flex-1 overflow-y-auto px-6 py-6">

                <!-- TAB 0: Details -->
                <div v-show="activeTab === 0" class="space-y-4">
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div>
                      <label class="field-label">Name *</label>
                      <input v-model="form.name" type="text" placeholder="Grafana Dashboard"
                        class="field-input" />
                    </div>
                    <div>
                      <label class="field-label">Subdomain *</label>
                      <input v-model="form.subdomain" type="text" placeholder="grafana"
                        class="field-input" />
                    </div>
                  </div>

                  <!-- Domain picker -->
                  <div>
                    <label class="field-label">Domain *</label>
                    <AppListbox
                      v-model="form.domain_id"
                      :options="domainOptions"
                      placeholder="Select domain"
                    />
                    <p v-if="form.subdomain && selectedDomain" class="mt-1 text-xs text-primary-600 font-mono">
                      https://{{ form.subdomain }}.{{ selectedDomain.base_domain }}
                    </p>
                  </div>

                  <!-- Protocol / Host / Port -->
                  <div class="grid grid-cols-4 gap-3">
                    <div>
                      <label class="field-label">Protocol</label>
                      <AppListbox
                        v-model="form.target_protocol"
                        :options="protocolOptions"
                      />
                    </div>
                    <div class="col-span-2">
                      <label class="field-label">Target Host *</label>
                      <input v-model="form.target_host" type="text" placeholder="10.0.0.10"
                        class="field-input font-mono" />
                    </div>
                    <div>
                      <label class="field-label">Port *</label>
                      <input v-model.number="form.target_port" type="text" inputmode="numeric"
                        placeholder="3000" class="field-input font-mono" />
                    </div>
                  </div>

                  <!-- Target Path -->
                  <div>
                    <label class="field-label">Target Path <span class="text-text-tertiary font-normal">(optional)</span></label>
                    <input v-model="form.target_path" type="text" placeholder="/api/v1"
                      class="field-input font-mono text-xs" />
                  </div>

                  <!-- Path Mode -->
                  <div>
                    <label class="field-label">Path Mode</label>
                    <AppListbox v-model="form.path_mode" :options="pathModeOptions" />
                    <p class="mt-1 text-xs text-text-tertiary">
                      <template v-if="form.path_mode === 'rewrite'">Mounts the target path at the subdomain root (prefix prepended to every request). Use only when the whole app — UI, API and assets — lives under that path.</template>
                      <template v-else-if="form.path_mode === 'redirect'">Redirects once to the target path, then proxies transparently with real paths preserved. Recommended default — handles apps that mix a sub-path UI with root-level API/assets.</template>
                      <template v-else>Passes the request path unchanged to the target (transparent proxy).</template>
                    </p>
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="field-label">Description</label>
                    <input v-model="form.description" type="text" placeholder="Internal monitoring dashboard"
                      class="field-input" />
                  </div>

                  <!-- Health check -->
                  <div class="pt-2 border-t border-border">
                    <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider mb-3">Health Check</p>
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="field-label">Path</label>
                        <input v-model="form.health_check_path" type="text" placeholder="/healthz"
                          class="field-input font-mono" />
                      </div>
                      <div>
                        <label class="field-label">Interval</label>
                        <AppListbox v-model="form.health_check_interval_seconds" :options="intervalOptions" />
                      </div>
                    </div>
                  </div>

                  <!-- Active toggle -->
                  <div class="pt-2 border-t border-border">
                    <AppSwitch v-model="form.is_active" label="Active"
                      description="Enables reverse proxy routing for this resource." />
                  </div>
                </div>

                <!-- TAB 1: Custom Locations -->
                <div v-show="activeTab === 1" class="space-y-3">
                  <p class="text-xs text-text-secondary">
                    Override the upstream target for specific path prefixes. Rules are matched top-down; the first match wins.
                  </p>

                  <div v-for="(loc, idx) in form.custom_locations" :key="idx"
                    class="rounded-lg border border-border bg-surface-secondary p-3 space-y-2">
                    <div class="flex items-center justify-between mb-1">
                      <span class="text-xs font-semibold text-text">Location #{{ idx + 1 }}</span>
                      <button @click="removeLocation(idx)" class="p-1 rounded text-error-600 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors" aria-label="Remove location">
                        <MinusCircleIcon class="h-4 w-4" />
                      </button>
                    </div>
                    <div>
                      <label class="field-label">Path Prefix *</label>
                      <input v-model="loc.path_prefix" type="text" placeholder="/api"
                        class="field-input font-mono text-xs" />
                    </div>
                    <div class="grid grid-cols-4 gap-2">
                      <div>
                        <label class="field-label">Protocol</label>
                        <AppListbox v-model="loc.target_protocol" :options="protocolOptions" />
                      </div>
                      <div class="col-span-2">
                        <label class="field-label">Host</label>
                        <input v-model="loc.target_host" type="text" placeholder="10.0.0.11"
                          class="field-input font-mono text-xs" />
                      </div>
                      <div>
                        <label class="field-label">Port</label>
                        <input v-model.number="loc.target_port" type="text" inputmode="numeric"
                          placeholder="8080" class="field-input font-mono text-xs" />
                      </div>
                    </div>
                    <div>
                      <label class="field-label">Path <span class="text-text-tertiary font-normal">(optional)</span></label>
                      <input v-model="loc.target_path" type="text" placeholder="/v2"
                        class="field-input font-mono text-xs" />
                    </div>
                  </div>

                  <button @click="addLocation"
                    class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-medium text-primary-600 bg-primary-50 dark:bg-primary-900/20 hover:bg-[rgba(0,205,171,0.12)] hover:bg-[rgba(0,205,171,0.12)] transition-colors">
                    <PlusIcon class="h-4 w-4" />
                    Add Location
                  </button>
                </div>

                <!-- TAB 2: Host & Headers -->
                <div v-show="activeTab === 2" class="space-y-5">
                  <!-- Host mode -->
                  <div class="space-y-2">
                    <label class="field-label">Host Header Mode</label>
                    <AppListbox v-model="form.host_mode" :options="hostModeOptions" />
                    <p class="text-xs text-text-tertiary">
                      <template v-if="form.host_mode === 'incoming'">Forwards the original Host header from the browser (most apps expect this).</template>
                      <template v-else-if="form.host_mode === 'target'">Sets Host to the target host:port (useful when the upstream uses virtual hosting).</template>
                      <template v-else>Sends a custom Host header you specify below.</template>
                    </p>
                    <div v-if="form.host_mode === 'custom'" class="mt-2">
                      <label class="field-label">Custom Host</label>
                      <input v-model="form.custom_host" type="text" placeholder="internal.example.com"
                        class="field-input font-mono" />
                    </div>
                  </div>

                  <!-- Forwarded-Proto -->
                  <div class="space-y-2">
                    <label class="field-label">X-Forwarded-Proto</label>
                    <AppListbox v-model="form.forwarded_proto" :options="forwardedProtoOptions" />
                    <p class="text-xs text-text-tertiary">Value sent in the X-Forwarded-Proto header. "auto" mirrors the incoming scheme.</p>
                  </div>

                  <!-- Custom request headers -->
                  <div class="space-y-2">
                    <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Custom Request Headers</p>
                    <p class="text-xs text-text-tertiary">Added to every proxied request before it reaches the upstream.</p>
                    <div v-for="(row, idx) in customHeaderRows" :key="'ch'+idx" class="flex gap-2 items-start">
                      <input v-model="row.key" type="text" placeholder="Header-Name"
                        class="field-input flex-1 font-mono text-xs" />
                      <input v-model="row.value" type="text" placeholder="value"
                        class="field-input flex-1 font-mono text-xs" />
                      <button @click="removeCustomHeader(idx)" class="p-1.5 mt-0.5 rounded text-error-600 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors" aria-label="Remove header">
                        <MinusCircleIcon class="h-4 w-4" />
                      </button>
                    </div>
                    <button @click="addCustomHeader"
                      class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-medium text-primary-600 bg-primary-50 dark:bg-primary-900/20 hover:bg-[rgba(0,205,171,0.12)] hover:bg-[rgba(0,205,171,0.12)] transition-colors">
                      <PlusIcon class="h-4 w-4" />
                      Add Header
                    </button>
                  </div>

                  <!-- Response headers -->
                  <div class="space-y-2 pt-3 border-t border-border">
                    <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Response Headers</p>
                    <p class="text-xs text-text-tertiary">Injected into every response sent back to the browser.</p>
                    <div v-for="(row, idx) in responseHeaderRows" :key="'rh'+idx" class="flex gap-2 items-start">
                      <input v-model="row.key" type="text" placeholder="Header-Name"
                        class="field-input flex-1 font-mono text-xs" />
                      <input v-model="row.value" type="text" placeholder="value"
                        class="field-input flex-1 font-mono text-xs" />
                      <button @click="removeResponseHeader(idx)" class="p-1.5 mt-0.5 rounded text-error-600 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors" aria-label="Remove response header">
                        <MinusCircleIcon class="h-4 w-4" />
                      </button>
                    </div>
                    <button @click="addResponseHeader"
                      class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-medium text-primary-600 bg-primary-50 dark:bg-primary-900/20 hover:bg-[rgba(0,205,171,0.12)] hover:bg-[rgba(0,205,171,0.12)] transition-colors">
                      <PlusIcon class="h-4 w-4" />
                      Add Response Header
                    </button>
                  </div>
                </div>

                <!-- TAB 3: Response -->
                <div v-show="activeTab === 3" class="space-y-5">
                  <AppSwitch v-model="form.rewrite_redirects"
                    label="Rewrite Redirects"
                    description="Rewrites Location headers in upstream 3xx redirects so the browser follows them through the proxy, not directly to the upstream URL." />
                  <AppSwitch v-model="form.rewrite_cookies"
                    label="Rewrite Cookies"
                    description="Rewrites Set-Cookie Domain attributes so the session sticks on this subdomain rather than the upstream host." />
                  <AppSwitch v-model="form.rewrite_body"
                    label="Rewrite Body"
                    description="Rewrites absolute upstream URLs found in the HTML/CSS/JS response body. Useful for SPAs that hard-code their own base URL. Can impact performance on large responses." />
                </div>

                <!-- TAB 4: TLS -->
                <div v-show="activeTab === 4" class="space-y-5">
                  <div class="rounded-lg bg-info-50 dark:bg-info-900/20 border border-info-200 dark:border-info-700 p-3 text-xs text-info-700 dark:text-info-300">
                    These settings apply when <span class="font-mono font-semibold">target_protocol = https</span>.
                    The proxy initiates TLS to the upstream server.
                  </div>
                  <AppSwitch v-model="form.insecure_skip_verify"
                    label="Skip TLS Verification"
                    description="Disables upstream certificate verification. Use only for internal services with self-signed certificates; never in production facing public traffic." />
                  <div>
                    <label class="field-label">TLS Server Name (SNI Override)</label>
                    <input v-model="form.tls_servername" type="text" placeholder="internal.example.com"
                      class="field-input font-mono" />
                    <p class="mt-1 text-xs text-text-tertiary">Overrides the TLS SNI sent to the upstream (useful when connecting by IP but the cert has a hostname).</p>
                  </div>
                  <div>
                    <label class="field-label">Custom CA Certificate (PEM)</label>
                    <textarea v-model="form.target_ca_cert" rows="6"
                      placeholder="-----BEGIN CERTIFICATE-----&#10;...&#10;-----END CERTIFICATE-----"
                      class="field-input font-mono text-xs resize-none" />
                    <p class="mt-1 text-xs text-text-tertiary">PEM-encoded CA certificate used to verify the upstream TLS certificate. Leave blank to use the system trust store.</p>
                  </div>
                </div>

                <!-- TAB 5: WebSocket & Streaming -->
                <div v-show="activeTab === 5" class="space-y-5">
                  <AppSwitch v-model="form.websocket_enabled"
                    label="WebSocket Support"
                    description="Upgrades HTTP connections to WebSocket when the browser requests it (passes Upgrade/Connection headers to the upstream). Required for live dashboards, terminals, and chat apps." />
                  <AppSwitch v-model="form.stream_responses"
                    label="Stream Responses"
                    description="Disables response buffering so Server-Sent Events (SSE) and chunked-transfer streams reach the browser in real time. Enable for log-streaming or real-time data feeds." />
                </div>

                <!-- TAB 6: Timeouts -->
                <div v-show="activeTab === 6" class="space-y-4">
                  <p class="text-xs text-text-secondary">All values in seconds. Leave at defaults unless you have slow upstream services.</p>
                  <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                    <div>
                      <label class="field-label">Connect Timeout (s)</label>
                      <input v-model.number="form.connect_timeout_seconds" type="text" inputmode="numeric"
                        placeholder="10" class="field-input font-mono" />
                      <p class="mt-1 text-xs text-text-tertiary">Time to establish TCP connection to upstream.</p>
                    </div>
                    <div>
                      <label class="field-label">Read Timeout (s)</label>
                      <input v-model.number="form.read_timeout_seconds" type="text" inputmode="numeric"
                        placeholder="60" class="field-input font-mono" />
                      <p class="mt-1 text-xs text-text-tertiary">Time to wait for the upstream to send a response header.</p>
                    </div>
                    <div>
                      <label class="field-label">Idle Timeout (s)</label>
                      <input v-model.number="form.idle_timeout_seconds" type="text" inputmode="numeric"
                        placeholder="90" class="field-input font-mono" />
                      <p class="mt-1 text-xs text-text-tertiary">Maximum idle time between request/response bytes.</p>
                    </div>
                  </div>
                </div>

                <!-- TAB 7: Security & Access -->
                <div v-show="activeTab === 7" class="space-y-5">
                  <!-- MFA -->
                  <div class="space-y-3">
                    <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Authentication</p>
                    <AppSwitch v-model="form.require_mfa"
                      label="Require MFA"
                      description="Forces multi-factor authentication before granting access to this resource." />

                    <!-- Allowed Users -->
                    <div v-if="userOptions.length > 0">
                      <label class="field-label">Allowed Users</label>
                      <p class="mb-1 text-xs text-text-tertiary">Restrict access to specific users (leave empty to allow all authenticated users).</p>
                      <AppListbox
                        v-model="form.allowed_user_ids"
                        :options="userOptions"
                        placeholder="All users"
                        :multiple="true"
                      />
                    </div>

                    <!-- Allowed Groups -->
                    <div v-if="groupOptions.length > 0">
                      <label class="field-label">Allowed Groups</label>
                      <AppListbox
                        v-model="form.allowed_group_ids"
                        :options="groupOptions"
                        placeholder="All groups"
                        :multiple="true"
                      />
                    </div>
                  </div>

                  <!-- Basic Auth -->
                  <div class="space-y-3 pt-3 border-t border-border">
                    <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">HTTP Basic Authentication</p>
                    <p class="text-xs text-text-tertiary">Enables HTTP Basic Auth in addition to (not instead of) the Privycs session. Both credentials must be valid.</p>
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                      <div>
                        <label class="field-label">Username</label>
                        <input v-model="form.basic_auth_user" type="text" placeholder="admin"
                          class="field-input" autocomplete="off" />
                      </div>
                      <div>
                        <label class="field-label">Password</label>
                        <input v-model="form.basic_auth_password" type="password"
                          placeholder="Leave blank to keep existing"
                          class="field-input"
                          autocomplete="new-password" />
                        <p class="mt-1 text-xs text-text-tertiary">Write-only. Stored value is never shown.</p>
                      </div>
                    </div>
                  </div>

                  <!-- Firewall -->
                  <div class="space-y-3 pt-3 border-t border-border">
                    <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Firewall</p>
                    <AppSwitch v-model="form.block_common_exploits"
                      label="Block Common Exploits"
                      description="Applies a built-in set of WAF-style rules to drop requests matching common web exploit patterns (SQL injection, path traversal, etc.)." />
                    <div>
                      <label class="field-label">Rate Limit (requests / minute)</label>
                      <input v-model.number="form.rate_limit_rpm" type="text" inputmode="numeric"
                        placeholder="0" class="field-input w-32 font-mono" />
                      <p class="mt-1 text-xs text-text-tertiary">0 = unlimited. Applied per source IP across all paths.</p>
                    </div>
                  </div>

                  <!-- HSTS -->
                  <div class="space-y-3 pt-3 border-t border-border">
                    <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">HTTP Strict Transport Security</p>
                    <AppSwitch v-model="form.hsts_enabled"
                      label="Enable HSTS"
                      description="Adds Strict-Transport-Security response header, instructing browsers to always use HTTPS for this domain." />
                    <template v-if="form.hsts_enabled">
                      <div>
                        <label class="field-label">Max Age (seconds)</label>
                        <input v-model.number="form.hsts_max_age" type="text" inputmode="numeric"
                          placeholder="31536000" class="field-input w-40 font-mono" />
                        <p class="mt-1 text-xs text-text-tertiary">Default 31536000 = 1 year. Browsers cache this for this duration.</p>
                      </div>
                      <AppSwitch v-model="form.hsts_subdomains"
                        label="Include Subdomains"
                        description="Extends HSTS to all subdomains of this domain (includeSubDomains directive)." />
                    </template>
                  </div>
                </div>

                <!-- TAB 8: Caching -->
                <div v-show="activeTab === 8" class="space-y-5">
                  <AppSwitch v-model="form.cache_assets"
                    label="Cache Static Assets"
                    description="Enables in-proxy caching for static assets (images, CSS, JS) matching common content types. Reduces upstream load and improves response times for repeated page loads." />
                </div>

              </div>
              <!-- ── end tab panels ────────────────────────────────── -->

              <!-- ── Footer ──────────────────────────────────────────── -->
              <div class="px-6 py-4 border-t border-border flex-shrink-0 flex items-center justify-between">
                <div class="flex items-center gap-3">
                  <button v-if="resource" type="button" @click="$emit('health-check')" :disabled="healthChecking" class="btn btn-sm btn-ghost">
                    {{ healthChecking ? 'Checking...' : 'Check Now' }}
                  </button>
                  <button v-if="resource" type="button" @click="$emit('delete')" class="btn btn-sm btn-danger">
                    Delete
                  </button>
                </div>
                <div class="flex items-center gap-3">
                  <button type="button" @click="$emit('close')" class="btn btn-sm btn-ghost">Cancel</button>
                  <button type="button" @click="handleSave" :disabled="!isValid || saving" class="btn btn-sm btn-primary">
                    {{ saving ? 'Saving...' : (resource ? 'Save Changes' : 'Create') }}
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

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import {
  Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild,
} from '@headlessui/vue'
import {
  XMarkIcon, PlusIcon, MinusCircleIcon,
} from '@heroicons/vue/24/outline'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import type { WebAccessResource, WebAccessDomain } from '@/services/webAccessApi'

// ─── Props & Emits ──────────────────────────────────────────────────────────

interface LocationRow {
  path_prefix: string
  target_protocol: string
  target_host: string
  target_port: number
  target_path: string
}

interface HeaderRow {
  key: string
  value: string
}

interface User {
  id: string
  name: string
}

interface Group {
  id: number
  name: string
}

const props = defineProps<{
  show: boolean
  resource: WebAccessResource | null
  domains: WebAccessDomain[]
  users?: User[]
  groups?: Group[]
  saving?: boolean
  healthChecking?: boolean
}>()

const emit = defineEmits<{
  close: []
  save: [payload: Record<string, unknown>]
  delete: []
  'health-check': []
}>()

// ─── Tabs definition ────────────────────────────────────────────────────────

const TABS = [
  { id: 'details',    label: 'Details'          },
  { id: 'locations',  label: 'Custom Locations'  },
  { id: 'headers',    label: 'Host & Headers'    },
  { id: 'response',   label: 'Response'          },
  { id: 'tls',        label: 'TLS'              },
  { id: 'ws',         label: 'WebSocket'         },
  { id: 'timeouts',   label: 'Timeouts'          },
  { id: 'security',   label: 'Security & Access' },
  { id: 'caching',    label: 'Caching'           },
]

const activeTab = ref(0)

// ─── Default form values (backend defaults) ──────────────────────────────────

function freshForm() {
  return {
    // Details
    name: '',
    subdomain: '',
    domain_id: 0,
    target_host: '',
    target_port: 80,
    target_protocol: 'http',
    target_path: '',
    path_mode: 'redirect',
    is_active: true,
    description: '',
    health_check_path: '/',
    health_check_interval_seconds: 30,

    // Custom locations
    custom_locations: [] as LocationRow[],

    // Host & Headers
    host_mode: 'incoming',
    custom_host: '',
    forwarded_proto: 'auto',
    // custom_headers and response_headers are managed via separate row arrays
    // and serialised back to objects in buildPayload()

    // Response
    rewrite_redirects: true,
    rewrite_cookies: true,
    rewrite_body: false,

    // TLS
    insecure_skip_verify: false,
    target_ca_cert: '',
    tls_servername: '',

    // WebSocket
    websocket_enabled: true,
    stream_responses: false,

    // Timeouts
    connect_timeout_seconds: 10,
    read_timeout_seconds: 60,
    idle_timeout_seconds: 90,

    // Security
    require_mfa: false,
    allowed_user_ids: [] as string[],
    allowed_group_ids: [] as number[],
    block_common_exploits: false,
    rate_limit_rpm: 0,
    basic_auth_user: '',
    basic_auth_password: '',
    hsts_enabled: false,
    hsts_max_age: 31536000,
    hsts_subdomains: false,

    // Caching
    cache_assets: false,
  }
}

const form = ref(freshForm())

// Separate reactive arrays for the key/value pair tables
const customHeaderRows = ref<HeaderRow[]>([])
const responseHeaderRows = ref<HeaderRow[]>([])

// ─── Sync props.resource → form when dialog opens ───────────────────────────

watch(
  () => props.show,
  (open) => {
    if (!open) return
    activeTab.value = 0

    if (props.resource) {
      const r = props.resource
      const cl: any[] = (r as any).custom_locations ?? []
      form.value = {
        name: r.name ?? '',
        subdomain: r.subdomain ?? '',
        domain_id: r.domain_id ?? 0,
        target_host: r.target_host ?? '',
        target_port: r.target_port ?? 80,
        target_protocol: r.target_protocol ?? 'http',
        target_path: r.target_path ?? '',
        path_mode: (r as any).path_mode ?? 'redirect',
        is_active: r.is_active ?? true,
        description: r.description ?? '',
        health_check_path: r.health_check_path ?? '/',
        health_check_interval_seconds: (r as any).health_check_interval_seconds ?? 30,

        // Custom locations — pre-hydrated here so the form object is complete
        custom_locations: cl.map((l: any) => ({
          path_prefix: l.path_prefix ?? '',
          target_protocol: l.target_protocol ?? 'http',
          target_host: l.target_host ?? '',
          target_port: Number(l.target_port ?? 80),
          target_path: l.target_path ?? '',
        })),

        host_mode: (r as any).host_mode ?? 'incoming',
        custom_host: (r as any).custom_host ?? '',
        forwarded_proto: (r as any).forwarded_proto ?? 'auto',

        rewrite_redirects: (r as any).rewrite_redirects ?? true,
        rewrite_cookies: (r as any).rewrite_cookies ?? true,
        rewrite_body: (r as any).rewrite_body ?? false,

        insecure_skip_verify: (r as any).insecure_skip_verify ?? false,
        target_ca_cert: (r as any).target_ca_cert ?? '',
        tls_servername: (r as any).tls_servername ?? '',

        websocket_enabled: (r as any).websocket_enabled ?? true,
        stream_responses: (r as any).stream_responses ?? false,

        connect_timeout_seconds: (r as any).connect_timeout_seconds ?? 10,
        read_timeout_seconds: (r as any).read_timeout_seconds ?? 60,
        idle_timeout_seconds: (r as any).idle_timeout_seconds ?? 90,

        require_mfa: r.require_mfa ?? false,
        allowed_user_ids: r.allowed_user_ids ?? [],
        allowed_group_ids: r.allowed_group_ids ?? [],
        block_common_exploits: (r as any).block_common_exploits ?? false,
        rate_limit_rpm: (r as any).rate_limit_rpm ?? 0,
        basic_auth_user: (r as any).basic_auth_user ?? '',
        basic_auth_password: '',  // write-only: never pre-fill
        hsts_enabled: (r as any).hsts_enabled ?? false,
        hsts_max_age: (r as any).hsts_max_age ?? 31536000,
        hsts_subdomains: (r as any).hsts_subdomains ?? false,

        cache_assets: (r as any).cache_assets ?? false,
      }

      // Hydrate header rows from the object maps
      const ch = r.custom_headers ?? {}
      customHeaderRows.value = Object.entries(ch).map(([key, value]) => ({ key, value }))
      const rh = (r as any).response_headers ?? {}
      responseHeaderRows.value = Object.entries(rh).map(([key, value]) => ({ key, value: String(value) }))
    } else {
      form.value = freshForm()
      customHeaderRows.value = []
      responseHeaderRows.value = []
    }
  },
  { immediate: true }
)

// ─── Option lists ────────────────────────────────────────────────────────────

const domainOptions = computed(() =>
  props.domains.map(d => ({ value: d.id, label: d.base_domain }))
)

const protocolOptions = [
  { value: 'http',  label: 'HTTP'  },
  { value: 'https', label: 'HTTPS' },
]

const pathModeOptions = [
  { value: 'rewrite',  label: 'Rewrite (default)' },
  { value: 'redirect', label: 'Redirect'           },
  { value: 'none',     label: 'None (pass-through)' },
]

const hostModeOptions = [
  { value: 'incoming', label: 'Incoming (forward browser host)' },
  { value: 'target',   label: 'Target (use upstream host:port)' },
  { value: 'custom',   label: 'Custom'                          },
]

const forwardedProtoOptions = [
  { value: 'auto',  label: 'Auto (mirror incoming)' },
  { value: 'http',  label: 'HTTP'                   },
  { value: 'https', label: 'HTTPS'                  },
]

const intervalOptions = [
  { value: 15,  label: 'Every 15 s' },
  { value: 30,  label: 'Every 30 s' },
  { value: 60,  label: 'Every 1 min' },
  { value: 300, label: 'Every 5 min' },
]

const userOptions = computed(() =>
  (props.users ?? []).map(u => ({ value: u.id, label: u.name }))
)

const groupOptions = computed(() =>
  (props.groups ?? []).map(g => ({ value: g.id, label: g.name }))
)

// ─── Derived ─────────────────────────────────────────────────────────────────

const selectedDomain = computed(() =>
  props.domains.find(d => d.id === form.value.domain_id)
)

const isValid = computed(() =>
  !!form.value.name &&
  !!form.value.subdomain &&
  form.value.domain_id > 0 &&
  !!form.value.target_host
)

// ─── Custom locations helpers ────────────────────────────────────────────────

function addLocation() {
  form.value.custom_locations.push({
    path_prefix: '',
    target_protocol: 'http',
    target_host: '',
    target_port: 80,
    target_path: '',
  })
}

function removeLocation(idx: number) {
  form.value.custom_locations = form.value.custom_locations.filter((_, i) => i !== idx)
}

// ─── Header row helpers ──────────────────────────────────────────────────────

function addCustomHeader() {
  customHeaderRows.value.push({ key: '', value: '' })
}
function removeCustomHeader(idx: number) {
  customHeaderRows.value.splice(idx, 1)
}
function addResponseHeader() {
  responseHeaderRows.value.push({ key: '', value: '' })
}
function removeResponseHeader(idx: number) {
  responseHeaderRows.value.splice(idx, 1)
}

// ─── Build save payload ──────────────────────────────────────────────────────

function buildPayload(): Record<string, unknown> {
  const fv = form.value

  // Convert header rows back to object maps (skip blank keys)
  const customHeaders: Record<string, string> = {}
  customHeaderRows.value.forEach(r => { if (r.key.trim()) customHeaders[r.key.trim()] = r.value })

  const responseHeaders: Record<string, string> = {}
  responseHeaderRows.value.forEach(r => { if (r.key.trim()) responseHeaders[r.key.trim()] = r.value })

  const payload: Record<string, unknown> = {
    // Details
    name:                          fv.name,
    subdomain:                     fv.subdomain,
    domain_id:                     fv.domain_id,
    target_host:                   fv.target_host,
    target_port:                   Number(fv.target_port),
    target_protocol:               fv.target_protocol,
    target_path:                   fv.target_path,
    path_mode:                     fv.path_mode,
    is_active:                     fv.is_active,
    description:                   fv.description,
    health_check_path:             fv.health_check_path,
    health_check_interval_seconds: Number(fv.health_check_interval_seconds),

    // Custom locations
    custom_locations:              fv.custom_locations,

    // Host & Headers
    host_mode:                     fv.host_mode,
    custom_host:                   fv.custom_host,
    forwarded_proto:               fv.forwarded_proto,
    custom_headers:                customHeaders,
    response_headers:              responseHeaders,

    // Response
    rewrite_redirects:             fv.rewrite_redirects,
    rewrite_cookies:               fv.rewrite_cookies,
    rewrite_body:                  fv.rewrite_body,

    // TLS
    insecure_skip_verify:          fv.insecure_skip_verify,
    target_ca_cert:                fv.target_ca_cert,
    tls_servername:                fv.tls_servername,

    // WebSocket
    websocket_enabled:             fv.websocket_enabled,
    stream_responses:              fv.stream_responses,

    // Timeouts
    connect_timeout_seconds:       Number(fv.connect_timeout_seconds),
    read_timeout_seconds:          Number(fv.read_timeout_seconds),
    idle_timeout_seconds:          Number(fv.idle_timeout_seconds),

    // Security
    require_mfa:                   fv.require_mfa,
    allowed_user_ids:              fv.allowed_user_ids,
    allowed_group_ids:             fv.allowed_group_ids,
    block_common_exploits:         fv.block_common_exploits,
    rate_limit_rpm:                Number(fv.rate_limit_rpm),
    basic_auth_user:               fv.basic_auth_user,
    hsts_enabled:                  fv.hsts_enabled,
    hsts_max_age:                  Number(fv.hsts_max_age),
    hsts_subdomains:               fv.hsts_subdomains,

    // Caching
    cache_assets:                  fv.cache_assets,
  }

  // basic_auth_password is write-only: only include it when the operator typed a value
  if (fv.basic_auth_password) {
    payload.basic_auth_password = fv.basic_auth_password
  }

  return payload
}

function handleSave() {
  emit('save', buildPayload())
}

// ─── Health dot helper ───────────────────────────────────────────────────────

function healthDotClass(status: string): string {
  switch (status) {
    case 'healthy':   return 'bg-success-500'
    case 'unhealthy': return 'bg-error-500'
    default:          return 'bg-text-tertiary'
  }
}

// ─── Expose buildPayload for tests ───────────────────────────────────────────

defineExpose({
  buildPayload,
  handleSave,
  form,
  customHeaderRows,
  responseHeaderRows,
  activeTab,
  addLocation,
  removeLocation,
  addCustomHeader,
  removeCustomHeader,
  addResponseHeader,
  removeResponseHeader,
})
</script>

<style scoped>
/* Console design-system field helpers — one definition restyles every input
   across all 9 tabs (mirrors the global .lf>label / .linp tokens). */
.field-label{display:block;font-size:12.5px;font-weight:500;color:var(--fg-2);margin-bottom:7px}
.field-input{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px;outline:none;transition:border-color .15s,box-shadow .15s}
:global(body.light) .field-input{background:#fff}
.field-input::placeholder{color:var(--fg-4)}
.field-input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.field-input:disabled{opacity:.55;cursor:not-allowed}

/* Tabbed editor — pill segmented control, matches the interface expert dialogs (.tabs2) */
.tabs2{display:inline-flex;gap:4px;padding:4px;border:1px solid var(--line-2);border-radius:12px;background:var(--surface-2);margin-bottom:0;flex-wrap:wrap}
.tabs2 button{font-family:var(--sans);font-size:13px;font-weight:600;color:var(--fg-3);background:transparent;border:0;border-radius:9px;padding:8px 16px;cursor:pointer;transition:.2s}
.tabs2 button:hover{color:var(--fg)}
.tabs2 button.active{color:#04231d;background:var(--teal)}
</style>
