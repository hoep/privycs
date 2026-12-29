<template>
  <div>
    <!-- Header -->
    <div class="sec-head" style="display:flex;align-items:flex-start;justify-content:space-between;gap:16px;flex-wrap:wrap">
      <div style="flex:1 1 260px;min-width:0">
        <h2>DNS Configuration</h2>
        <p>Configure CoreDNS resolver settings for this site. Changes are automatically synced to the agent.</p>
      </div>
      <div style="display:flex;align-items:center;gap:12px;flex-wrap:wrap">
        <!-- Sync Status Badge -->
        <span class="dx-live" :class="'cfg-sync-' + config.sync_status">
          <span class="pdot"></span>
          {{ getSyncStatusLabel(config.sync_status) }} · v{{ config.config_version }}
        </span>
        <span v-if="config.last_sync_error" class="fhint fhint-err" style="margin:0;font-size:12px">
          {{ config.last_sync_error }}
        </span>
        <!-- Sync Button -->
        <button
          @click="forceSync"
          :disabled="isSyncing"
          class="btn btn-primary btn-sm"
        >
          <ArrowPathIcon :class="['h-4 w-4', isSyncing ? 'animate-spin' : '']" />
          {{ isSyncing ? 'Syncing...' : 'Force Sync' }}
        </button>
      </div>
    </div>

    <!-- In-page tab bar — mirrors SecurityConfig.vue pattern exactly -->
    <div class="subtabs" aria-label="DNS configuration sections">
      <button
        v-for="tab in dnsTabs"
        :key="tab.id"
        type="button"
        @click="activeTab = tab.id"
        :class="['subtab', { on: activeTab === tab.id }]"
      >
        <component :is="tab.icon" style="width:15px;height:15px" />
        <span>{{ tab.name }}</span>
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-2 border-[color:var(--teal)] border-t-transparent"></div>
    </div>

    <!-- ================================================================
         TAB: Forwarding
         Upstream resolvers, VPN client DNS server mode, cache, security,
         advanced port settings, and DNS bypass enforcement.
         ================================================================ -->
    <div v-else-if="activeTab === 'forwarding'" class="subpane on">

      <!-- VPN Client DNS Server Mode -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><GlobeAltIcon /></span>
          <div class="pt">
            <b>VPN Client DNS Server</b>
            <span>Choose which DNS server VPN clients (WireGuard, OpenVPN, IPSec) will use</span>
          </div>
          <div class="ph-act">
            <span class="dx-live"><span class="pdot"></span> {{ getSyncStatusLabel(config.sync_status) }} v{{ config.config_version }}</span>
          </div>
        </div>
        <div class="pnl-b">
          <!-- Mode Selection -->
          <div class="row2">
            <div
              class="rcard"
              :class="{ on: dnsServerMode === 'privycs' }"
              @click="dnsServerMode = 'privycs'"
            >
              <span class="rd"></span>
              <div class="rt">
                <b>Privycs DNS (CoreDNS)</b>
                <span>CoreDNS on this agent handles all VPN client DNS queries. Enables internal domain resolution.</span>
              </div>
            </div>
            <div
              class="rcard"
              :class="{ on: dnsServerMode === 'custom' }"
              @click="dnsServerMode = 'custom'"
            >
              <span class="rd"></span>
              <div class="rt">
                <b>Custom DNS Servers</b>
                <span>Specify custom DNS servers for VPN clients. Internal domain resolution may not work.</span>
              </div>
            </div>
          </div>

          <!-- Privycs mode: resolved DNS server -->
          <div v-if="dnsServerMode === 'privycs'" class="calc" style="margin-top:6px">
            <div class="crow"><span>DNS Server</span><b>{{ dnsIPv4Primary || 'auto-detected' }}</b></div>
          </div>

          <!-- Custom DNS Inputs (only when custom mode) -->
          <div v-if="dnsServerMode === 'custom'" class="row2" style="margin-top:14px">
            <div class="fld">
              <label class="fl">Primary DNS</label>
              <input
                v-model="dnsIPv4Primary"
                type="text"
                placeholder="e.g., 8.8.8.8"
                class="inp mono"
              />
            </div>
            <div class="fld">
              <label class="fl">Secondary DNS</label>
              <input
                v-model="dnsIPv4Secondary"
                type="text"
                placeholder="e.g., 8.8.4.4"
                class="inp mono"
              />
            </div>
          </div>

          <!-- DNS Test Button + Result -->
          <div class="btnrow" style="justify-content:flex-start;align-items:center">
            <button
              @click="runDNSTest"
              :disabled="isTesting || !currentDNSServer"
              class="btn btn-ghost btn-sm"
            >
              <div v-if="isTesting" class="animate-spin rounded-full h-4 w-4 border-2 border-[color:var(--teal)] border-t-transparent"></div>
              <SignalIcon v-else class="h-4 w-4" />
              Test DNS
            </button>
            <!-- Test Result -->
            <div v-if="dnsTestResult" class="flex items-center gap-2" style="font-size:13px">
              <CheckCircleIcon v-if="dnsTestResult.success" class="h-5 w-5" style="color:var(--ok-fg)" />
              <XCircleIcon v-else class="h-5 w-5" style="color:var(--danger-fg)" />
              <span :style="{ color: dnsTestResult.success ? 'var(--ok-fg)' : 'var(--danger-fg)' }">
                <template v-if="dnsTestResult.success">
                  {{ dnsTestResult.result }} ({{ dnsTestResult.latency_ms.toFixed(1) }}ms)
                </template>
                <template v-else>
                  {{ dnsTestResult.error || 'DNS test failed' }}
                </template>
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- IPv4 Upstream DNS Servers -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ServerStackIcon /></span>
          <div class="pt">
            <b>IPv4 Upstream DNS Servers</b>
            <span>IPv4 DNS servers the site forwards queries to. Leave both lists empty to use the servers the site detects automatically.</span>
          </div>
        </div>
        <div class="pnl-b">
          <div v-for="(server, index) in config.upstream_servers" :key="index" class="lpath">
            <input
              v-model="config.upstream_servers[index]"
              type="text"
              placeholder="10.0.0.53"
              class="inp mono"
            />
            <button @click="removeUpstreamServer(index)" class="del" aria-label="Remove server">
              <TrashIcon />
            </button>
          </div>
          <button @click="addUpstreamServer" class="addbtn">
            <PlusIcon />
            Add IPv4 Server
          </button>
        </div>
      </div>

      <!-- IPv6 Upstream DNS Servers -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ServerStackIcon /></span>
          <div class="pt">
            <b>IPv6 Upstream DNS Servers</b>
            <span>IPv6 DNS servers for dual-stack DNS resolution</span>
          </div>
        </div>
        <div class="pnl-b">
          <p v-if="config.upstream_servers_ipv6.length === 0" class="note" style="margin-bottom:10px">
            <span class="nb">No IPv6 upstream servers configured. Add servers for dual-stack DNS support.</span>
          </p>
          <div v-for="(server, index) in config.upstream_servers_ipv6" :key="'ipv6-' + index" class="lpath">
            <input
              v-model="config.upstream_servers_ipv6[index]"
              type="text"
              placeholder="2001:4860:4860::8888"
              class="inp mono"
            />
            <button @click="removeUpstreamServerIPv6(index)" class="del" aria-label="Remove IPv6 server">
              <TrashIcon />
            </button>
          </div>
          <button @click="addUpstreamServerIPv6" class="addbtn">
            <PlusIcon />
            Add IPv6 Server
          </button>
        </div>
      </div>

      <!-- Cache Settings -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><CircleStackIcon /></span>
          <div class="pt">
            <b>DNS Cache</b>
            <span>Cache DNS responses for faster lookups</span>
          </div>
          <div class="ph-act">
            <AppSwitch v-model="config.cache_enabled" size="md" />
          </div>
        </div>
        <div v-if="config.cache_enabled" class="pnl-b">
          <div class="row2">
            <!-- Cache TTL -->
            <div class="fld">
              <label class="fl">Cache TTL (seconds)</label>
              <NumberInput
                v-model="config.cache_ttl_seconds"
                :min="60"
                :max="86400"
                :step="60"
                input-class="inp mono"
              />
            </div>
            <!-- Max Cache Size -->
            <div class="fld">
              <label class="fl">Max Cache Size</label>
              <NumberInput
                v-model="config.cache_max_size"
                :min="1000"
                :max="100000"
                :step="1000"
                input-class="inp mono"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Security Settings -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ShieldCheckIcon /></span>
          <div class="pt">
            <b>Security &amp; Validation</b>
            <span>DNSSEC validation and query logging</span>
          </div>
        </div>
        <div class="pnl-b">
          <div class="setrow" style="padding-top:0">
            <div class="si">
              <b>DNSSEC Validation</b>
              <span>Validate DNS responses using DNSSEC</span>
            </div>
            <AppSwitch v-model="config.dnssec_enabled" size="md" />
          </div>
          <div class="setrow">
            <div class="si">
              <b>Query Logging</b>
              <span>Log failed and denied DNS queries, and CoreDNS errors</span>
            </div>
            <AppSwitch :model-value="config.logging_enabled" size="md"
              @update:model-value="v => { config.logging_enabled = v; config.log_queries = v }" />
          </div>
        </div>
      </div>

      <!-- Advanced Settings -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><CogIcon /></span>
          <div class="pt">
            <b>Advanced Settings</b>
            <span>Port configuration and bind mode</span>
          </div>
        </div>
        <div class="pnl-b">
          <div class="row3">
            <!-- CoreDNS Port -->
            <div class="fld">
              <label class="fl">CoreDNS Port</label>
              <NumberInput
                v-model="config.coredns_port"
                :min="1"
                :max="65535"
                input-class="inp mono"
              />
            </div>
            <!-- Prometheus Port -->
            <div class="fld">
              <label class="fl">Prometheus Port</label>
              <NumberInput
                v-model="config.coredns_prometheus_port"
                :min="1"
                :max="65535"
                input-class="inp mono"
              />
            </div>
            <!-- Health Port -->
            <div class="fld">
              <label class="fl">Health Port</label>
              <NumberInput
                v-model="config.coredns_health_port"
                :min="1"
                :max="65535"
                input-class="inp mono"
              />
            </div>
          </div>
          <!-- Bind Mode Dropdown -->
          <div class="fld" style="max-width:400px;margin-bottom:0">
            <label class="fl">Bind Mode</label>
            <AppListbox
              v-model="config.bind_mode"
              :options="bindModeListboxOptions"
              placeholder="Select bind mode"
            />
            <div v-if="selectedBindModeDescription" class="fh">
              <span class="teal">{{ selectedBindModeDescription }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Save Button -->
      <div class="btnrow" style="margin-bottom: 16px">
        <button
          @click="saveConfig"
          :disabled="isSaving"
          class="btn btn-primary btn-sm"
        >
          <CheckIcon v-if="!isSaving" class="h-4 w-4" />
          <div v-else class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent"></div>
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>

      <!-- ===========================================================
           DNS Bypass Enforcement (v0.8.3.0)
           =========================================================== -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ShieldCheckIcon /></span>
          <div class="pt">
            <b>DNS Bypass Enforcement</b>
            <span>Block client-side DoT/DoH attempts so all DNS goes through this resolver</span>
          </div>
        </div>
        <div class="pnl-b">
          <div
            v-for="option in enforcementModeOptions"
            :key="option.value"
            class="rcard"
            :class="{ on: enforcement.dns_enforcement_mode === option.value }"
            @click="enforcement.dns_enforcement_mode = option.value"
          >
            <span class="rd"></span>
            <div class="rt">
              <b>{{ option.label }}</b>
              <span>{{ option.description }}</span>
            </div>
          </div>

          <div class="note">
            <span class="ni">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
            </span>
            <div class="nb">
              <b>How this works:</b> the agent maintains an iptables chain
              <code>PRIVYCS_DNS_ENFORCE</code> in <code>FORWARD</code>
              plus an ipset of well-known public DoH resolver IPs (Cloudflare, Google, Quad9, AdGuard public, AliDNS, NextDNS, OpenDNS).
              Only forwarded VPN-client traffic is filtered; the gateway's own outbound is unaffected.
              Hardcoded-DoH apps that use IPs not in the curated set may still bypass — check the changelog for the current list and propose additions.
            </div>
          </div>

          <div class="btnrow">
            <button
              @click="saveDnsEnforcement"
              :disabled="isSavingEnforcement || !agentId"
              class="btn btn-primary btn-sm"
            >
              <CheckIcon v-if="!isSavingEnforcement" class="h-4 w-4" />
              <div v-else class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent"></div>
              {{ isSavingEnforcement ? 'Applying...' : 'Apply Enforcement' }}
            </button>
          </div>

          <p v-if="enforcementSavedAt" class="fh" style="text-align:right">
            <span class="teal">{{ enforcementAgentConnected ? 'Saved and sent to the agent' : 'Saved; the agent applies it when it reconnects' }} at {{ enforcementSavedAt }}</span>
          </p>
          <p v-if="enforcementError" class="fh" style="text-align:right;color:var(--danger-fg)">
            {{ enforcementError }}
          </p>
        </div>
      </div>

    </div><!-- /forwarding tab -->

    <!-- ================================================================
         TAB: DNS Stack
         DNS stack deployment (dnsmasq + CoreDNS) with live capability
         status pills.
         ================================================================ -->
    <div v-else-if="activeTab === 'stack'" class="subpane on">

      <!-- DNS Stack Deployment -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ServerStackIcon /></span>
          <div class="pt">
            <b>DNS Stack Deployment</b>
            <span>Install the resolver stack this site needs for VPN-client DNS and domain routing</span>
          </div>
          <div class="ph-act" style="display:flex;align-items:center;gap:8px;flex-wrap:wrap">
            <span class="pill" :class="dnsRoutingCapable ? 'on' : 'warn'">
              <span class="pdot"></span>
              {{ dnsRoutingCapable ? 'DNS routing ready' : 'DNS stack not deployed' }}
            </span>
            <span class="pill" :class="corednsInstalled ? 'on' : 'off'">
              <span class="pdot"></span>
              {{ corednsInstalled ? (corednsVersion ? `CoreDNS ${corednsVersion} installed` : 'CoreDNS installed') : 'CoreDNS not installed' }}
            </span>
          </div>
        </div>
        <div class="pnl-b">
          <div class="note" style="margin-bottom:12px">
            <span class="ni">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
            </span>
            <div class="nb">
              <b>How this works:</b> deploying the DNS stack installs <code>dnsmasq</code> (and <code>ipset</code>) on this agent,
              which is required before this site can serve VPN-client DNS or run domain-routing rules.
              CoreDNS is optional and adds internal-domain resolution, DoT and split DNS.
            </div>
          </div>

          <div class="btnrow" style="justify-content:flex-start;gap:10px;flex-wrap:wrap">
            <button
              @click="confirmDeployStack(false)"
              :disabled="isDeployingStack"
              class="btn btn-primary btn-sm"
            >
              <div v-if="isDeployingStack && deployIncludesCoredns === false" class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent"></div>
              <ArrowDownTrayIcon v-else class="h-4 w-4" />
              {{ dnsRoutingCapable ? 'Re-deploy DNS stack' : 'Deploy DNS stack' }}
            </button>
            <button
              @click="confirmDeployStack(true)"
              :disabled="isDeployingStack"
              class="btn btn-ghost btn-sm"
            >
              <div v-if="isDeployingStack && deployIncludesCoredns === true" class="animate-spin rounded-full h-4 w-4 border-2 border-[color:var(--teal)] border-t-transparent"></div>
              <ArrowDownTrayIcon v-else class="h-4 w-4" />
              {{ corednsInstalled ? 'Re-install CoreDNS' : 'Install CoreDNS (optional)' }}
            </button>
          </div>
        </div>
      </div>

    </div><!-- /stack tab -->

    <!-- ================================================================
         TAB: Custom DNS Sync
         Per-agent external DNS sync sources (AdGuard Home / Pi-hole).
         Records pulled on the configured interval are merged into the
         agent's local resolver; the highest-priority source wins on
         domain conflicts. Domain-routing rules take precedence.
         ================================================================ -->
    <div v-else-if="activeTab === 'sync'" class="subpane on">

      <!-- Sources panel -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ArrowPathIcon /></span>
          <div class="pt">
            <b>Sync Sources</b>
            <span>Pull DNS records from AdGuard Home or Pi-hole instances on a schedule</span>
          </div>
          <div class="ph-act">
            <button @click="openAddSourceModal" class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4" />
              Add source
            </button>
          </div>
        </div>

        <div class="pnl-b" style="padding-top:0">

          <!-- Loading sources -->
          <div v-if="isSyncLoading" class="flex items-center justify-center py-8">
            <div class="animate-spin rounded-full h-6 w-6 border-2 border-[color:var(--teal)] border-t-transparent"></div>
          </div>

          <!-- Empty state -->
          <div v-else-if="syncSources.length === 0" class="note" style="margin-top:12px">
            <span class="ni">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
            </span>
            <div class="nb">
              No sync sources configured yet. Add an AdGuard Home or Pi-hole instance to start pulling DNS records.
            </div>
          </div>

          <!-- Sources list -->
          <div v-else>
            <div
              v-for="src in syncSources"
              :key="src.id"
              class="lpath"
              style="align-items:flex-start;gap:12px;padding:12px 0;flex-wrap:wrap"
            >
              <!-- Type badge + URL -->
              <div style="flex:1;min-width:0">
                <div style="display:flex;align-items:center;gap:8px;margin-bottom:4px">
                  <span class="pill" :class="src.type === 'adguard' ? 'on' : 'off'" style="font-size:11px;text-transform:uppercase;letter-spacing:.04em">
                    {{ src.type === 'adguard' ? 'AdGuard' : 'Pi-hole' }}
                  </span>
                  <span class="pill" :class="src.enabled ? 'on' : 'off'" style="font-size:11px">
                    {{ src.enabled ? 'Enabled' : 'Disabled' }}
                  </span>
                  <span style="font-size:11px;color:var(--fg3)">Priority {{ src.priority }}</span>
                  <span style="font-size:11px;color:var(--fg3)">every {{ formatInterval(src.sync_interval_seconds) }}</span>
                </div>
                <div class="mono" style="font-size:13px;color:var(--fg1);word-break:break-all">{{ src.url }}</div>
                <div v-if="src.username" style="font-size:12px;color:var(--fg3);margin-top:2px">user: {{ src.username }}</div>
                <!-- Last sync status -->
                <div style="margin-top:6px;font-size:12px">
                  <template v-if="src.last_sync_at">
                    <span v-if="src.last_sync_status === 'ok'" style="color:var(--ok-fg)">
                      <CheckCircleIcon class="h-3.5 w-3.5" style="display:inline;vertical-align:-.15em;margin-right:3px" />
                      Synced {{ formatRelativeTime(src.last_sync_at) }}
                    </span>
                    <span v-else style="color:var(--danger-fg)">
                      <XCircleIcon class="h-3.5 w-3.5" style="display:inline;vertical-align:-.15em;margin-right:3px" />
                      Failed {{ formatRelativeTime(src.last_sync_at) }}
                      <span v-if="src.last_error" style="color:var(--fg3)"> — {{ src.last_error }}</span>
                    </span>
                  </template>
                  <span v-else style="color:var(--fg3)">Never synced</span>
                </div>
              </div>

              <!-- Actions -->
              <div style="display:flex;align-items:center;gap:6px;flex:none;padding-top:2px">
                <button
                  @click="triggerSyncNow(src)"
                  :disabled="syncingSourceId === src.id"
                  class="btn btn-ghost btn-sm"
                  :aria-label="'Sync ' + src.url + ' now'"
                >
                  <ArrowPathIcon :class="['h-4 w-4', syncingSourceId === src.id ? 'animate-spin' : '']" />
                  Sync now
                </button>
                <button
                  @click="openEditSourceModal(src)"
                  class="btn btn-ghost btn-sm"
                  :aria-label="'Edit ' + src.url"
                >
                  <PencilIcon class="h-4 w-4" />
                  Edit
                </button>
                <button
                  @click="confirmDeleteSource(src)"
                  class="del"
                  :aria-label="'Delete ' + src.url"
                >
                  <TrashIcon />
                </button>
              </div>
            </div>
          </div>

        </div>
      </div>

      <!-- Synced Records panel -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ListBulletIcon /></span>
          <div class="pt">
            <b>Synced Records</b>
            <span>Merged DNS record view from all enabled sources — read-only</span>
          </div>
          <div class="ph-act">
            <template v-if="sortedSyncedRecords.length > recPageSize">
              <button
                @click="recPage = Math.max(1, recPage - 1)"
                :disabled="recPage === 1"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': recPage === 1 }"
              >
                <ChevronLeftIcon class="h-4 w-4" />
              </button>
              <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
                {{ ((recPage - 1) * recPageSize) + 1 }}-{{ Math.min(recPage * recPageSize, sortedSyncedRecords.length) }} of {{ sortedSyncedRecords.length }}
              </span>
              <button
                @click="recPage = Math.min(recTotalPages, recPage + 1)"
                :disabled="recPage === recTotalPages"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': recPage === recTotalPages }"
              >
                <ChevronRightIcon class="h-4 w-4" />
              </button>
            </template>
            <button
              @click="loadSyncedRecords"
              :disabled="isRecordsLoading"
              class="btn btn-ghost btn-sm"
              aria-label="Refresh synced records"
            >
              <ArrowPathIcon :class="['h-4 w-4', isRecordsLoading ? 'animate-spin' : '']" />
              Refresh
            </button>
          </div>
        </div>

        <div class="pnl-b" style="padding-top:0">

          <div class="note" style="margin-bottom:12px;margin-top:12px">
            <span class="ni">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
            </span>
            <div class="nb">
              Domain-routing rules take precedence over synced records. When two sources define the same domain, the source with the <b>lower priority number</b> wins.
            </div>
          </div>

          <!-- Loading records -->
          <div v-if="isRecordsLoading" class="flex items-center justify-center py-8">
            <div class="animate-spin rounded-full h-6 w-6 border-2 border-[color:var(--teal)] border-t-transparent"></div>
          </div>

          <!-- Empty state -->
          <div v-else-if="syncedRecords.length === 0" style="padding:8px 0;font-size:13px;color:var(--fg3)">
            No synced records yet. Run a sync or wait for the next scheduled interval.
          </div>

          <!-- Records table -->
          <div v-else style="overflow-x:auto;margin:0 -4px">
            <table class="tbl">
              <thead>
                <tr>
                  <th>
                    <button @click="sortRecords('domain')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Domain
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="recSortColumn === 'domain' && recSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="recSortColumn === 'domain' && recSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortRecords('type')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Type
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="recSortColumn === 'type' && recSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="recSortColumn === 'type' && recSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortRecords('value')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Value
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="recSortColumn === 'value' && recSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="recSortColumn === 'value' && recSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th style="text-align:center">
                    <button @click="sortRecords('is_wildcard')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Wildcard
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="recSortColumn === 'is_wildcard' && recSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="recSortColumn === 'is_wildcard' && recSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortRecords('source')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Source
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="recSortColumn === 'source' && recSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="recSortColumn === 'source' && recSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="rec in paginatedSyncedRecords"
                  :key="`${rec.source_id}-${rec.domain}-${rec.type}-${rec.value}`"
                >
                  <td class="mono" style="word-break:break-all">{{ rec.domain }}</td>
                  <td>
                    <span class="pill off" style="font-size:11px;text-transform:uppercase">{{ rec.type }}</span>
                  </td>
                  <td class="mono" style="word-break:break-all">{{ rec.value }}</td>
                  <td style="text-align:center">
                    <CheckIcon v-if="rec.is_wildcard" class="h-4 w-4" style="color:var(--teal);display:inline-block" />
                    <span v-else style="color:var(--fg4)">—</span>
                  </td>
                  <td style="color:var(--fg3);font-size:12px">
                    {{ sourceLabel(rec.source_id) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

        </div>
      </div>

    </div><!-- /sync tab -->

    <!-- ================================================================
         TAB: Content Filter (DNS blocklist)
         Per-agent ad / tracker / malware blocking via dnsmasq NXDOMAIN lists.
         ================================================================ -->
    <div v-else-if="activeTab === 'blocklist'" class="subpane on">

      <div class="pnl">
        <div class="pnl-h">
          <span class="pi"><ShieldCheckIcon /></span>
          <div class="pt">
            <b>Content Filter</b>
            <span>Block ads, trackers and malware domains for VPN clients on this agent</span>
          </div>
        </div>
        <div class="pnl-b">

          <!-- Loading -->
          <div v-if="isBlocklistLoading" class="flex items-center justify-center py-8">
            <div class="animate-spin rounded-full h-6 w-6 border-2 border-[color:var(--teal)] border-t-transparent"></div>
          </div>

          <template v-else>
            <!-- Enable toggle -->
            <div class="setrow" style="padding-top:0">
              <div class="si">
                <b>Enable Content Filter</b>
                <span>Agent downloads the selected blocklists and returns NXDOMAIN for blocked domains</span>
              </div>
              <AppSwitch v-model="blocklist.enabled" size="md" />
            </div>

            <!-- Source selection -->
            <div v-if="blocklist.enabled" style="margin-top:6px">
              <label class="fl">Blocklist sources</label>
              <div class="setrow" v-for="src in blocklistSources" :key="src.key" style="border-top:1px solid var(--line)">
                <div class="si">
                  <b>{{ src.name }}</b>
                  <span>{{ src.desc }}</span>
                </div>
                <AppSwitch
                  :model-value="selectedBlocklistSources.includes(src.key)"
                  size="md"
                  @update:model-value="toggleBlocklistSource(src.key)"
                />
              </div>
            </div>

            <!-- Update frequency -->
            <div v-if="blocklist.enabled" class="fld" style="margin-top:14px">
              <label class="fl">Update frequency</label>
              <input
                v-model="blocklist.update_frequency"
                type="text"
                placeholder="1d"
                class="inp mono"
                style="max-width:160px"
              />
              <div class="fh">Units: m=minutes, h=hours, d=days, w=weeks, M=months, Y=years (e.g. 1d, 12h, 1w). Minimum 1m.</div>
            </div>

            <!-- Custom filter list URLs -->
            <div v-if="blocklist.enabled" class="fld" style="margin-top:14px">
              <label class="fl">Custom filter list URLs</label>
              <textarea
                v-model="blocklist.custom_sources"
                rows="3"
                placeholder="https://example.com/blocklist.txt
https://another.com/hosts.txt"
                class="inp mono"
              ></textarea>
              <div class="fh">One URL per line. hosts-format (0.0.0.0 domain), dnsmasq-format (address=/domain/) and plain-domain lists are all accepted and merged with the curated sources above.</div>
            </div>

            <!-- Allowlist (never block) -->
            <div v-if="blocklist.enabled" class="fld" style="margin-top:14px">
              <label class="fl">Allowlist (never block)</label>
              <textarea
                v-model="blocklist.allowlist_domains"
                rows="3"
                placeholder="example.com
cdn.trusted.net"
                class="inp mono"
              ></textarea>
              <div class="fh">One domain per line. These are always resolved normally, overriding any blocklist match (covers subdomains). Use to clear false-positives without disabling a whole list.</div>
            </div>

            <!-- Memory note -->
            <div v-if="blocklist.enabled" class="note" style="margin-top:14px">
              <span class="ni">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
              </span>
              <div class="nb">
                Larger lists (e.g. Hagezi Pro, ~236k entries) use more dnsmasq memory. Selecting multiple sources concatenates them — start with one light list if RAM is constrained.
              </div>
            </div>

            <div class="btnrow">
              <button
                @click="saveBlocklist"
                :disabled="isSavingBlocklist"
                class="btn btn-primary btn-sm"
              >
                <CheckIcon class="h-4 w-4" />
                {{ isSavingBlocklist ? 'Saving...' : 'Save Content Filter' }}
              </button>
            </div>
          </template>

        </div>
      </div>

    </div><!-- /blocklist tab -->

    <!-- ================================================================
         DNS stack deploy confirmation modal
         ================================================================ -->
    <ConfirmationModal
      :isOpen="showDeployModal"
      :title="deployIncludesCoredns ? 'Install CoreDNS' : 'Deploy DNS stack'"
      :message="deployIncludesCoredns
        ? 'Install dnsmasq plus the optional CoreDNS resolver on this agent? This installs packages and starts the DNS services.'
        : 'Install the DNS stack (dnsmasq + ipset) on this agent? This is required for VPN-client DNS and domain routing.'"
      confirmText="Deploy"
      cancelText="Cancel"
      variant="info"
      @confirm="runDeployStack"
      @cancel="showDeployModal = false"
    />

    <!-- ================================================================
         Delete source confirmation modal
         ================================================================ -->
    <ConfirmationModal
      :isOpen="showDeleteSourceModal"
      title="Remove sync source"
      :message="pendingDeleteSource
        ? `Remove the sync source at ${pendingDeleteSource.url}? Synced records from this source will be removed from the merged record set.`
        : ''"
      confirmText="Remove"
      cancelText="Cancel"
      variant="danger"
      @confirm="runDeleteSource"
      @cancel="showDeleteSourceModal = false"
    />

    <!-- ================================================================
         Add / Edit sync source modal
         ================================================================ -->
    <TransitionRoot as="template" :show="showSourceModal">
      <Dialog as="div" class="relative z-50" @close="closeSourceModal">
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
                    <ArrowPathIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> DNS SYNC <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ isEditingSource ? 'Edit sync source' : 'Add sync source' }}</DialogTitle>
                    <p class="sub">AdGuard Home or Pi-hole instance details and sync schedule</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeSourceModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <!-- ================= BODY ================= -->
                <div class="dlg-body" style="display:flex;flex-direction:column;gap:16px">

                  <!-- Type -->
                  <div>
                    <label class="flabel">Source type</label>
                    <AppListbox
                      v-model="sourceForm.type"
                      :options="sourceTypeOptions"
                      placeholder="Select type"
                    />
                  </div>

                  <!-- URL -->
                  <div>
                    <label class="flabel">Instance URL</label>
                    <input
                      v-model="sourceForm.url"
                      type="url"
                      placeholder="http://192.168.1.1 or https://adguard.example.com"
                      :class="['inp', 'mono', sourceFormErrors.url ? 'inp-err' : '']"
                    />
                    <div v-if="sourceFormErrors.url" class="fhint fhint-err">{{ sourceFormErrors.url }}</div>
                  </div>

                  <!-- Username -->
                  <div>
                    <label class="flabel">Username <span class="opt">(optional)</span></label>
                    <input
                      v-model="sourceForm.username"
                      type="text"
                      placeholder="admin"
                      class="inp"
                      autocomplete="username"
                    />
                  </div>

                  <!-- Password -->
                  <div>
                    <label class="flabel">
                      Password
                      <span class="opt">({{ isEditingSource ? 'leave blank to keep current' : 'optional' }})</span>
                    </label>
                    <input
                      v-model="sourceForm.password"
                      type="password"
                      :placeholder="isEditingSource ? 'Leave blank to keep current password' : 'Enter password'"
                      class="inp"
                      autocomplete="new-password"
                    />
                  </div>

                  <div class="f2">
                    <!-- Priority -->
                    <div>
                      <label class="flabel">Priority</label>
                      <NumberInput
                        v-model="sourceForm.priority"
                        :min="1"
                        :max="999"
                        input-class="inp mono"
                      />
                      <div class="fhint"><span class="teal">Lower number = higher priority. Wins on domain conflicts.</span></div>
                    </div>

                    <!-- Interval -->
                    <div>
                      <label class="flabel">Sync interval (minutes)</label>
                      <NumberInput
                        v-model="sourceFormIntervalMinutes"
                        :min="1"
                        :max="1440"
                        input-class="inp mono"
                      />
                      <div class="fhint"><span class="teal">{{ formatInterval(sourceForm.sync_interval_seconds) }}</span></div>
                    </div>
                  </div>

                  <!-- Enabled toggle -->
                  <div style="display:flex;align-items:center;justify-content:space-between;gap:12px">
                    <div>
                      <label class="flabel" style="margin-bottom:2px">Enabled</label>
                      <div class="fhint" style="margin-top:0">Pull records from this source on the configured schedule</div>
                    </div>
                    <AppSwitch v-model="sourceForm.enabled" size="md" />
                  </div>

                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" class="btn btn-ghost" @click="closeSourceModal">Cancel</button>
                    <button
                      type="button"
                      class="btn btn-primary"
                      :disabled="isSavingSource"
                      :class="isSavingSource ? 'btn-disabled' : ''"
                      @click="saveSource"
                    >
                      <div v-if="isSavingSource" class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent"></div>
                      <CheckIcon v-else class="h-4 w-4" />
                      {{ isSavingSource ? 'Saving...' : (isEditingSource ? 'Save changes' : 'Add source') }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showTime } from '@/utils/dateTime'
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import { deployDnsStack } from '@/services/agentDnsApi'
import {
  listSyncSources,
  createSyncSource,
  updateSyncSource,
  deleteSyncSource,
  syncSourceNow,
  getSyncedRecords
} from '@/services/dnsSyncApi'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  ServerStackIcon,
  CircleStackIcon,
  ShieldCheckIcon,
  CogIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon,
  PlusIcon,
  TrashIcon,
  CheckIcon,
  GlobeAltIcon,
  SignalIcon,
  CheckCircleIcon,
  XCircleIcon,
  PencilIcon,
  ListBulletIcon,
  XMarkIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronUpDownIcon,
  ChevronDownIcon,
  ChevronUpIcon
} from '@heroicons/vue/24/outline'

const { showToast } = useToast()
const route = useRoute()

// ============================================================================
// Tab definition — mirroring the SecurityConfig.vue subtabs pattern exactly:
//   div.subtabs > button.subtab[.on] with icon + label
// ============================================================================
const activeTab = ref('forwarding')

const dnsTabs = [
  { id: 'forwarding', name: tr('Forwarding'),      icon: GlobeAltIcon    },
  { id: 'stack',      name: tr('DNS Stack'),        icon: ServerStackIcon },
  { id: 'sync',       name: tr('Custom DNS Sync'),  icon: ArrowPathIcon   },
  { id: 'blocklist',  name: tr('Content Filter'),   icon: ShieldCheckIcon }
]

// ============================================================================
// Content Filter / DNS blocklist (tab: blocklist)
// Per-agent ad/tracker/malware blocking via dnsmasq NXDOMAIN lists.
// ============================================================================
const blocklist = ref({
  enabled: false,
  sources: '',
  update_frequency: '1d',
  custom_sources: '',
  allowlist_domains: ''
})
const isBlocklistLoading = ref(true)
const isSavingBlocklist  = ref(false)

// Curated sources offered in the UI (keys must match the agent/gateway maps).
const blocklistSources = [
  { key: 'hagezi-light',  name: tr('Hagezi Light'),  desc: tr('Ads, trackers & telemetry only (~44k). Lowest false-positives and RAM — the safe starting point, breaks almost nothing.') },
  { key: 'hagezi-normal', name: tr('Hagezi Normal'), desc: tr('Balanced (~150k): ads, trackers, telemetry plus broader badware. Recommended daily driver — more coverage than Light, still low false-positives.') },
  { key: 'oisd-small',    name: tr('OISD Small'),    desc: tr('Curated & conservative (~60k): ads + trackers, very low false-positives. A leaner alternative to Hagezi Normal.') },
  { key: 'oisd-big',      name: tr('OISD Big'),      desc: tr('Comprehensive: ads + trackers + malware + phishing. Broad protection at higher RAM.') },
  { key: 'hagezi-pro',    name: tr('Hagezi Pro'),    desc: tr('Aggressive (~236k): everything in Normal plus aggressive ad/tracking/telemetry domains. Maximum coverage, highest RAM, slightly higher chance of breaking a site.') }
]

// Selected source keys as an array, backed by the comma-separated string.
const selectedBlocklistSources = computed<string[]>({
  get: () => blocklist.value.sources.split(',').map(s => s.trim()).filter(Boolean),
  set: (arr: string[]) => { blocklist.value.sources = arr.join(',') }
})

function toggleBlocklistSource(key: string) {
  const cur = selectedBlocklistSources.value
  if (cur.includes(key)) {
    selectedBlocklistSources.value = cur.filter(k => k !== key)
  } else {
    selectedBlocklistSources.value = [...cur, key]
  }
}

async function loadBlocklist() {
  isBlocklistLoading.value = true
  try {
    const serverId = route.params.serverId
    const response = await apiRequest(`/api/v1/sites/${serverId}/dns/blocklist`)
    if (response?.config) {
      blocklist.value = {
        enabled: !!response.config.enabled,
        sources: response.config.sources || 'hagezi-light',
        update_frequency: response.config.update_frequency || '1d',
        custom_sources: response.config.custom_sources || '',
        allowlist_domains: response.config.allowlist_domains || ''
      }
    }
  } catch (error: any) {
    console.error('Failed to load DNS blocklist config:', error)
  } finally {
    isBlocklistLoading.value = false
  }
}

async function saveBlocklist() {
  if (blocklist.value.enabled && selectedBlocklistSources.value.length === 0) {
    showToast(tr('Select at least one blocklist source'), 'warning')
    return
  }
  isSavingBlocklist.value = true
  try {
    const serverId = route.params.serverId
    await apiRequest(`/api/v1/sites/${serverId}/dns/blocklist`, {
      method: 'PUT',
      body: JSON.stringify({
        enabled: blocklist.value.enabled,
        sources: blocklist.value.sources,
        update_frequency: blocklist.value.update_frequency,
        custom_sources: blocklist.value.custom_sources,
        allowlist_domains: blocklist.value.allowlist_domains
      })
    })
    showToast(tr('Content filter saved'), 'success')
    await loadBlocklist()
  } catch (error: any) {
    showToast(error?.message || tr('Failed to save content filter'), 'error')
  } finally {
    isSavingBlocklist.value = false
  }
}

// ============================================================================
// Shared loading state
// ============================================================================
const isLoading  = ref(true)
const isSaving   = ref(false)
const isSyncing  = ref(false)
const isTesting  = ref(false)

// ============================================================================
// DNS Stack Deployment (tab: DNS Stack)
// serverId in the route IS the agent ID for self-hosted gateway sites.
// ============================================================================
const dnsRoutingCapable   = ref(false)
const corednsInstalled    = ref(false)
const corednsVersion      = ref('')
const isDeployingStack    = ref(false)
const showDeployModal     = ref(false)
const deployIncludesCoredns = ref<boolean | null>(null)

// ============================================================================
// DNS Server Mode + upstream config (tab: Forwarding)
// ============================================================================
const dnsServerMode   = ref('custom')
const dnsIPv4Primary  = ref('')
const dnsIPv4Secondary = ref('')
// The DNS server as last loaded (saved). DNS enforcement falls back to it;
// it used the input fields, so unsaved edits ended up in the enforcement.
const savedDNSIPv4Primary   = ref('')
const savedDNSIPv4Secondary = ref('')
const dnsTestResult   = ref<{ success: boolean; latency_ms: number; result: string; error?: string } | null>(null)

interface DnsConfig {
  upstream_servers: string[]
  upstream_servers_ipv6: string[]
  bind_mode: string
  coredns_port: number
  coredns_prometheus_port: number
  coredns_health_port: number
  cache_enabled: boolean
  cache_ttl_seconds: number
  cache_max_size: number
  dnssec_enabled: boolean
  logging_enabled: boolean
  log_queries: boolean
  config_version: number
  sync_status: string
  last_sync_error?: string | null
}

const config = ref<DnsConfig>({
  upstream_servers: [],
  upstream_servers_ipv6: [],
  bind_mode: 'all',
  coredns_port: 5353,
  coredns_prometheus_port: 9153,
  coredns_health_port: 8180,
  cache_enabled: true,
  cache_ttl_seconds: 600,
  cache_max_size: 10000,
  dnssec_enabled: false,
  logging_enabled: true,
  log_queries: false,
  config_version: 0,
  sync_status: 'pending'
})

const currentDNSServer = computed(() => dnsIPv4Primary.value || '')

// ============================================================================
// DNS Bypass Enforcement (tab: Forwarding)
// ============================================================================
interface DNSEnforcementConfig {
  dns_enforcement_mode: 'off' | 'block_bypass' | 'force_via_redirect'
  dns_ipv4_primary?: string
  dns_ipv6_primary?: string
  dns_ipv4_secondary?: string
  dns_ipv6_secondary?: string
}

interface ModeOption {
  value: 'off' | 'block_bypass' | 'force_via_redirect'
  label: string
  description: string
}

const enforcementModeOptions: ModeOption[] = [
  {
    value: 'off',
    label: tr('Off'),
    description: tr('No enforcement — clients are free to use any DNS server, including public DoH/DoT resolvers.')
  },
  {
    value: 'block_bypass',
    label: tr('Block bypass'),
    description: tr('Drop DoT (TCP/UDP 853) and DoH (TCP/UDP 443 to known public-DNS resolver IPs) from forwarded VPN-client traffic. Clients can still use any plain-DNS server they configure; only the encrypted-DNS escape paths are closed.')
  },
  {
    value: 'force_via_redirect',
    label: tr('Force via redirect'),
    description: tr('Same as Block bypass plus DNAT — every UDP/TCP 53 from VPN-client subnets is redirected to the agent\'s pushed DNS server, regardless of what the client thinks it\'s talking to. (Currently behaves identically to Block bypass; broad DNAT path is shipped piecewise — see changelog.)')
  }
]

const enforcement           = ref<DNSEnforcementConfig>({ dns_enforcement_mode: 'off' })
const agentId               = ref('')
const isSavingEnforcement   = ref(false)
const enforcementSavedAt    = ref('')
const enforcementAgentConnected = ref(false)
const enforcementError      = ref('')

// ============================================================================
// Custom DNS Sync (tab: Custom DNS Sync)
// ============================================================================

interface SyncSource {
  id: number
  type: 'adguard' | 'pihole'
  url: string
  username: string
  has_credentials: boolean
  priority: number
  enabled: boolean
  sync_interval_seconds: number
  last_sync_at: string | null
  last_sync_status: string | null
  last_error: string | null
}

interface SyncedRecord {
  domain: string
  type: string
  value: string
  is_wildcard: boolean
  source_id: number
}

const syncSources       = ref<SyncSource[]>([])
const syncedRecords     = ref<SyncedRecord[]>([])
const isSyncLoading     = ref(false)
const isRecordsLoading  = ref(false)
const syncingSourceId   = ref<number | null>(null)

// Synced Records table — pagination + sorting
const recPage = ref(1)
const recPageSize = ref(20)
const recSortColumn = ref<string | null>('domain')
const recSortOrder = ref<'asc' | 'desc' | null>('asc')

const sortedSyncedRecords = computed(() => {
  const list = syncedRecords.value
  if (!recSortColumn.value || !recSortOrder.value) return list
  return [...list].sort((a, b) => {
    let aVal: any, bVal: any
    if (recSortColumn.value === 'source') { aVal = sourceLabel(a.source_id); bVal = sourceLabel(b.source_id) }
    else { aVal = (a as any)[recSortColumn.value!]; bVal = (b as any)[recSortColumn.value!] }
    if (aVal == null) aVal = ''
    if (bVal == null) bVal = ''
    if (typeof aVal === 'boolean') aVal = aVal ? 1 : 0
    if (typeof bVal === 'boolean') bVal = bVal ? 1 : 0
    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()
    if (aVal < bVal) return recSortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return recSortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})
const recTotalPages = computed(() => Math.max(1, Math.ceil(sortedSyncedRecords.value.length / recPageSize.value)))
const paginatedSyncedRecords = computed(() => {
  const start = (recPage.value - 1) * recPageSize.value
  return sortedSyncedRecords.value.slice(start, start + recPageSize.value)
})
function sortRecords(column: string) {
  if (recSortColumn.value === column) {
    if (recSortOrder.value === 'asc') recSortOrder.value = 'desc'
    else if (recSortOrder.value === 'desc') { recSortColumn.value = null; recSortOrder.value = null }
    else recSortOrder.value = 'asc'
  } else { recSortColumn.value = column; recSortOrder.value = 'asc' }
  recPage.value = 1
}
watch(() => sortedSyncedRecords.value.length, () => {
  if ((recPage.value - 1) * recPageSize.value >= sortedSyncedRecords.value.length) recPage.value = 1
})

// Source modal state
const showSourceModal   = ref(false)
const isEditingSource   = ref(false)
const isSavingSource    = ref(false)
const editingSourceId   = ref<number | null>(null)

interface SourceForm {
  type: 'adguard' | 'pihole'
  url: string
  username: string
  password: string
  priority: number
  enabled: boolean
  sync_interval_seconds: number
}

const defaultSourceForm = (): SourceForm => ({
  type: 'adguard',
  url: '',
  username: '',
  password: '',
  priority: 10,
  enabled: true,
  sync_interval_seconds: 3600
})

const sourceForm        = ref<SourceForm>(defaultSourceForm())
const sourceFormErrors  = ref<{ url?: string }>({})

// Two-way minutes <-> seconds for the interval field so users see a friendlier value
const sourceFormIntervalMinutes = computed({
  get: () => Math.round(sourceForm.value.sync_interval_seconds / 60),
  set: (mins: number) => { sourceForm.value.sync_interval_seconds = Math.max(60, mins * 60) }
})

// Delete confirmation state
const showDeleteSourceModal = ref(false)
const pendingDeleteSource   = ref<SyncSource | null>(null)

const sourceTypeOptions = [
  { value: 'adguard', label: tr('AdGuard Home') },
  { value: 'pihole',  label: tr('Pi-hole')       }
]

// ============================================================================
// Bind mode helpers
// ============================================================================
// "internal" is the default every agent gets (global_dns_settings) and what
// sites run; it was missing here, so the page showed no bind mode for them
// and could not switch back to it.
const bindModeOptions = [
  { value: 'internal',  label: tr('Internal Addresses'), description: tr('Loopback and private (RFC 1918) addresses only, not public interfaces') },
  { value: 'all',       label: tr('All Interfaces'),   description: tr('Required for namespace DNS') },
  { value: 'localhost', label: tr('Localhost Only'),    description: '127.0.0.1' },
]

const bindModeListboxOptions = computed(() =>
  bindModeOptions.map(o => ({ value: o.value, label: o.label }))
)

const selectedBindModeDescription = computed(() => {
  const option = bindModeOptions.find(o => o.value === config.value.bind_mode)
  return option ? option.description : ''
})

// ============================================================================
// DNS Stack helpers
// ============================================================================
async function loadAgentStatus() {
  try {
    const serverId = route.params.serverId as string
    const response = await apiRequest('/api/v1/agents')
    const list = response?.agents || response || []
    const agent = (Array.isArray(list) ? list : []).find((a: any) => a.id === serverId)
    if (agent) {
      dnsRoutingCapable.value  = agent.dns_routing_capable  === true
      corednsInstalled.value   = agent.coredns_installed     === true
      corednsVersion.value     = typeof agent.coredns_version === 'string' ? agent.coredns_version : ''
    }
  } catch (e) {
    console.warn('Failed to load agent DNS capability status (non-fatal):', e)
  }
}

function applyStackStatus(status: any) {
  if (!status) return
  if (typeof status.dns_routing_capable === 'boolean') dnsRoutingCapable.value  = status.dns_routing_capable
  if (typeof status.coredns_installed   === 'boolean') corednsInstalled.value   = status.coredns_installed
  if (typeof status.coredns_version     === 'string')  corednsVersion.value     = status.coredns_version
}

function confirmDeployStack(includeCoredns: boolean) {
  deployIncludesCoredns.value = includeCoredns
  showDeployModal.value = true
}

async function runDeployStack() {
  showDeployModal.value = false
  const includeCoredns = deployIncludesCoredns.value === true
  const serverId = route.params.serverId as string
  if (!serverId) return
  isDeployingStack.value = true
  try {
    const status = await deployDnsStack(serverId, { installCoredns: includeCoredns })
    applyStackStatus(status)
    showToast(
      includeCoredns ? tr('CoreDNS installed and DNS stack deployed') : tr('DNS stack deployed'),
      'success'
    )
    await Promise.all([loadAgentStatus(), loadConfig()])
  } catch (e: any) {
    showToast(e?.message || tr('Failed to deploy DNS stack'), 'error')
    console.error('runDeployStack:', e)
  } finally {
    isDeployingStack.value = false
    deployIncludesCoredns.value = null
  }
}

// ============================================================================
// Forwarding tab data loaders
// ============================================================================
async function loadConfig() {
  isLoading.value = true
  try {
    const serverId = route.params.serverId
    const response = await apiRequest(`/api/v1/sites/${serverId}/dns`)
    if (response?.config) {
      // The backend keeps IPv4 and IPv6 upstreams in one list; the form shows
      // them in two.
      const all: string[] = response.config.upstream_servers || []
      config.value = {
        ...config.value,
        ...response.config,
        upstream_servers: all.filter(s => !s.includes(':')),
        upstream_servers_ipv6: all.filter(s => s.includes(':'))
      }
    }
    if (response) {
      dnsServerMode.value    = response.dns_server_mode  || 'custom'
      dnsIPv4Primary.value   = response.dns_ipv4_primary  || ''
      dnsIPv4Secondary.value = response.dns_ipv4_secondary || ''
      savedDNSIPv4Primary.value   = dnsIPv4Primary.value
      savedDNSIPv4Secondary.value = dnsIPv4Secondary.value
    }
  } catch (error) {
    console.error('Failed to load DNS config:', error)
  } finally {
    isLoading.value = false
  }
}

// The IPv6 list is a form-only split of upstream_servers.
function withoutIPv6List(c: DnsConfig): Partial<DnsConfig> {
  const rest: Partial<DnsConfig> = { ...c }
  delete rest.upstream_servers_ipv6
  return rest
}

async function saveConfig() {
  isSaving.value = true
  try {
    const serverId = route.params.serverId
    await apiRequest(`/api/v1/sites/${serverId}/dns`, {
      method: 'PUT',
      body: JSON.stringify({
        ...withoutIPv6List(config.value),
        upstream_servers: [...config.value.upstream_servers, ...config.value.upstream_servers_ipv6]
          .map(s => s.trim())
          .filter(Boolean),
        dns_server_mode:    dnsServerMode.value,
        custom_dns_primary:   dnsIPv4Primary.value,
        custom_dns_secondary: dnsIPv4Secondary.value
      })
    })
    await loadConfig()
    // The DNS server just saved is also the enforcement target; reload it so
    // a later enforcement save does not write the old address back.
    await loadDnsEnforcement()
    showToast(tr('DNS configuration saved'), 'success')
  } catch (error) {
    console.error('Failed to save DNS config:', error)
    showToast(error?.message || tr('Failed to save DNS configuration'), 'error')
  } finally {
    isSaving.value = false
  }
}

async function runDNSTest() {
  isTesting.value = true
  dnsTestResult.value = null
  try {
    const serverId = route.params.serverId
    const result = await apiRequest(`/api/v1/sites/${serverId}/dns/test`, {
      method: 'POST',
      body: JSON.stringify({ dns_server: currentDNSServer.value, test_domain: 'google.com' })
    })
    dnsTestResult.value = result
  } catch (error) {
    console.error('DNS test failed:', error)
    dnsTestResult.value = { success: false, latency_ms: 0, result: '', error: tr('Request failed') }
  } finally {
    isTesting.value = false
  }
}

function getSyncStatusLabel(status: string): string {
  switch (status) {
    case 'synced':  return tr('Synced')
    case 'syncing': return 'Syncing...'
    case 'pending': return tr('Pending Sync')
    case 'failed':  return tr('Sync Failed')
    default:        return tr('Unknown')
  }
}

async function forceSync() {
  isSyncing.value = true
  try {
    const serverId = route.params.serverId
    await apiRequest(`/api/v1/sites/${serverId}/dns/sync`, { method: 'POST' })
    let attempts = 0
    while (attempts < 10) {
      await new Promise(resolve => setTimeout(resolve, 500))
      await loadConfig()
      if (config.value.sync_status === 'synced' || config.value.sync_status === 'failed') break
      attempts++
    }
  } catch (error) {
    console.error('Failed to sync DNS config:', error)
  } finally {
    isSyncing.value = false
  }
}

function addUpstreamServer()            { config.value.upstream_servers.push('') }
function removeUpstreamServer(i: number) { config.value.upstream_servers.splice(i, 1) }
function addUpstreamServerIPv6()         { config.value.upstream_servers_ipv6.push('') }
function removeUpstreamServerIPv6(i: number) { config.value.upstream_servers_ipv6.splice(i, 1) }

// ============================================================================
// DNS Bypass Enforcement loaders
// ============================================================================
async function loadDnsEnforcement() {
  try {
    const serverId = route.params.serverId as string
    agentId.value = serverId
    const r = await apiRequest(`/api/v1/agent/${agentId.value}/dns-enforcement`)
    if (r?.config) {
      enforcement.value = {
        dns_enforcement_mode: r.config.dns_enforcement_mode || 'off',
        dns_ipv4_primary:     r.config.dns_ipv4_primary     || '',
        dns_ipv6_primary:     r.config.dns_ipv6_primary     || '',
        dns_ipv4_secondary:   r.config.dns_ipv4_secondary   || '',
        dns_ipv6_secondary:   r.config.dns_ipv6_secondary   || ''
      }
    }
  } catch (e) {
    console.warn('Failed to load DNS enforcement config (non-fatal):', e)
  }
}

async function saveDnsEnforcement() {
  if (!agentId.value) return
  isSavingEnforcement.value = true
  enforcementError.value    = ''
  enforcementSavedAt.value  = ''
  try {
    const body = {
      dns_enforcement_mode: enforcement.value.dns_enforcement_mode,
      dns_ipv4_primary:     enforcement.value.dns_ipv4_primary  || savedDNSIPv4Primary.value   || '',
      dns_ipv6_primary:     enforcement.value.dns_ipv6_primary  || '',
      dns_ipv4_secondary:   enforcement.value.dns_ipv4_secondary || savedDNSIPv4Secondary.value || '',
      dns_ipv6_secondary:   enforcement.value.dns_ipv6_secondary || ''
    }
    const res = await apiRequest(`/api/v1/agent/${agentId.value}/dns-enforcement`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    enforcementAgentConnected.value = !!res?.agent_connected
    enforcementSavedAt.value = showTime(new Date())
  } catch (e: any) {
    enforcementError.value = e?.message || tr('Failed to apply enforcement')
    console.error('saveDnsEnforcement:', e)
  } finally {
    isSavingEnforcement.value = false
  }
}

// ============================================================================
// Custom DNS Sync helpers
// ============================================================================
async function loadSyncSources() {
  const id = route.params.serverId as string
  if (!id) return
  isSyncLoading.value = true
  try {
    const res = await listSyncSources(id)
    syncSources.value = Array.isArray(res) ? res : (res?.sources ?? [])
  } catch (e: any) {
    console.warn('Failed to load sync sources:', e)
  } finally {
    isSyncLoading.value = false
  }
}

async function loadSyncedRecords() {
  const id = route.params.serverId as string
  if (!id) return
  isRecordsLoading.value = true
  try {
    const res = await getSyncedRecords(id)
    syncedRecords.value = Array.isArray(res) ? res : (res?.records ?? [])
  } catch (e: any) {
    console.warn('Failed to load synced records:', e)
  } finally {
    isRecordsLoading.value = false
  }
}

function openAddSourceModal() {
  isEditingSource.value  = false
  editingSourceId.value  = null
  sourceForm.value       = defaultSourceForm()
  sourceFormErrors.value = {}
  showSourceModal.value  = true
}

function openEditSourceModal(src: SyncSource) {
  isEditingSource.value  = true
  editingSourceId.value  = src.id
  sourceForm.value = {
    type:                  src.type,
    url:                   src.url,
    username:              src.username || '',
    password:              '',
    priority:              src.priority,
    enabled:               src.enabled,
    sync_interval_seconds: src.sync_interval_seconds
  }
  sourceFormErrors.value = {}
  showSourceModal.value  = true
}

function closeSourceModal() {
  showSourceModal.value = false
}

function validateSourceForm(): boolean {
  sourceFormErrors.value = {}
  if (!sourceForm.value.url) {
    sourceFormErrors.value.url = tr('URL is required')
    return false
  }
  try {
    new URL(sourceForm.value.url)
  } catch {
    sourceFormErrors.value.url = tr('Must be a valid URL (e.g. http://192.168.1.1)')
    return false
  }
  return true
}

async function saveSource() {
  if (!validateSourceForm()) return
  const id = route.params.serverId as string
  isSavingSource.value = true
  try {
    const payload: Record<string, any> = {
      type:                  sourceForm.value.type,
      url:                   sourceForm.value.url,
      username:              sourceForm.value.username,
      priority:              sourceForm.value.priority,
      enabled:               sourceForm.value.enabled,
      sync_interval_seconds: sourceForm.value.sync_interval_seconds
    }
    // Only include password when it has a value (keep existing if blank in edit mode)
    if (sourceForm.value.password) {
      payload.password = sourceForm.value.password
    }

    if (isEditingSource.value && editingSourceId.value != null) {
      await updateSyncSource(id, editingSourceId.value, payload)
      showToast(tr('Sync source updated'), 'success')
    } else {
      await createSyncSource(id, payload)
      showToast(tr('Sync source added'), 'success')
    }
    closeSourceModal()
    await loadSyncSources()
  } catch (e: any) {
    showToast(e?.message || tr('Failed to save sync source'), 'error')
    console.error('saveSource:', e)
  } finally {
    isSavingSource.value = false
  }
}

async function triggerSyncNow(src: SyncSource) {
  const id = route.params.serverId as string
  syncingSourceId.value = src.id
  try {
    const res = await syncSourceNow(id, src.id)
    if (res?.error) {
      showToast(tr('Sync failed: {0}', [res.error]), 'error')
    } else {
      showToast(tr('Sync complete — {0} records fetched', [res?.fetched ?? 0]), 'success')
    }
    await Promise.all([loadSyncSources(), loadSyncedRecords()])
  } catch (e: any) {
    showToast(e?.message || tr('Sync failed'), 'error')
    console.error('triggerSyncNow:', e)
  } finally {
    syncingSourceId.value = null
  }
}

function confirmDeleteSource(src: SyncSource) {
  pendingDeleteSource.value   = src
  showDeleteSourceModal.value = true
}

async function runDeleteSource() {
  showDeleteSourceModal.value = false
  if (!pendingDeleteSource.value) return
  const id  = route.params.serverId as string
  const src = pendingDeleteSource.value
  pendingDeleteSource.value = null
  try {
    await deleteSyncSource(id, src.id)
    showToast(tr('Sync source removed'), 'success')
    await Promise.all([loadSyncSources(), loadSyncedRecords()])
  } catch (e: any) {
    showToast(e?.message || tr('Failed to remove sync source'), 'error')
    console.error('runDeleteSource:', e)
  }
}

// Map source_id back to a human-readable URL for the records table
function sourceLabel(sourceId: number): string {
  const src = syncSources.value.find(s => s.id === sourceId)
  if (!src) return tr('source #{0}', [sourceId])
  try {
    const u = new URL(src.url)
    return u.hostname
  } catch {
    return src.url
  }
}

// ============================================================================
// Formatting helpers
// ============================================================================
function formatInterval(seconds: number): string {
  if (!seconds) return '—'
  if (seconds < 60)   return `${seconds}s`
  if (seconds < 3600) return `${Math.round(seconds / 60)}m`
  const h = Math.floor(seconds / 3600)
  const m = Math.round((seconds % 3600) / 60)
  return m > 0 ? `${h}h ${m}m` : `${h}h`
}

function formatRelativeTime(iso: string): string {
  if (!iso) return ''
  const diff = Date.now() - new Date(iso).getTime()
  const s = Math.floor(diff / 1000)
  if (s < 60)   return tr('just now')
  if (s < 3600) return tr('{0}m ago', [Math.floor(s / 60)])
  if (s < 86400) return tr('{0}h ago', [Math.floor(s / 3600)])
  return tr('{0}d ago', [Math.floor(s / 86400)])
}

// ============================================================================
// Lifecycle
// ============================================================================
onMounted(() => {
  loadConfig()
  loadDnsEnforcement()
  loadAgentStatus()
  loadSyncSources()
  loadSyncedRecords()
  loadBlocklist()
})
</script>
