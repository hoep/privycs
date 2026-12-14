<template>
  <div class="min-h-screen">
    <!-- Page header (Console .phead) -->
    <div>
      <div class="phead">
        <div>
          <span class="k">[ SECURITY CENTER ]</span>
          <h1>Security Center</h1>
          <p class="sub">Monitor threats, alerts, and security events across all agents</p>
        </div>
        <div class="phact sec-head-r">
            <!-- Agent Filter (global, applies to all tabs) -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="allagents">
                <ServerIcon class="h-3.5 w-3.5" style="color:var(--fg-4)" />
                {{ selectedAgentId ? selectedAgentId : 'All Agents' }}
                <ChevronDownIcon class="h-3.5 w-3.5" style="color:var(--fg-4)" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-64 origin-top-right divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="selectedAgentId = ''; refreshAll()"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-text']">
                        <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 h-4 w-4']" />
                        All Agents
                      </button>
                    </MenuItem>
                    <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                      <button @click="selectedAgentId = agent.id; refreshAll()"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-text']">
                        <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 h-4 w-4']" />
                        {{ agent.id }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <button @click="refreshAll" :disabled="isRefreshing" class="btn btn-ghost btn-sm">
              <ArrowPathIcon :class="['h-3.5 w-3.5', isRefreshing && 'animate-spin']" />
              Refresh
            </button>
        </div>
      </div>

      <!-- Section tabs (mock .sectabs — icon chip + underline) -->
      <nav class="sectabs">
        <button
          v-for="tab in securityTabs"
          :key="tab.id"
          type="button"
          @click="activeTab = tab.id"
          class="sectab"
          :class="{ on: activeTab === tab.id }"
        >
          <span class="si"><component :is="tab.icon" /></span>
          <span class="sl">{{ tab.name }}</span>
        </button>
      </nav>
    </div>

    <div class="pb-8">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-error-600"></div>
      </div>

      <template v-else>
        <!-- Metrics Tab -->
        <div v-show="activeTab === 'metrics'">
          <!-- Security Metrics (Aggregated) -->
          <p class="sectionlabel">Security Metrics (All Agents)</p>
          <div class="dx-kpis">
            <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--danger-fg),transparent)">
              <div class="top">
                <span class="l">Active Bans</span>
                <span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)"><ExclamationTriangleIcon /></span>
              </div>
              <div class="v tabular-nums" style="color:var(--danger-fg)">{{ formatNumber(stats.totalBans || 0) }}</div>
              <div class="d">Across all agents</div>
            </div>
            <div class="dx-kpi">
              <div class="top">
                <span class="l">Protected Agents</span>
                <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><ServerIcon /></span>
              </div>
              <div class="v tabular-nums" style="color:var(--teal)">{{ stats.totalAgents }}</div>
              <div class="d">Active CrowdSec agents</div>
            </div>
            <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)">
              <div class="top">
                <span class="l">Total Alerts</span>
                <span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><BellIcon /></span>
              </div>
              <div class="v tabular-nums" style="color:var(--warn-fg)">{{ formatNumber(stats.recentAlerts || 0) }}</div>
              <div class="d">Security events, {{ metricsRangeLabel }}</div>
            </div>
            <div class="dx-kpi">
              <div class="top">
                <span class="l">Blocklist Coverage</span>
                <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><ShieldCheckIcon /></span>
              </div>
              <div class="v tabular-nums" style="color:var(--teal)">{{ formatNumber(stats.blockedIPs) }}</div>
              <div class="d">Known-bad IPs via community blocklist</div>
            </div>
          </div>

          <!-- Threat Activity: what is actually attacking us + how the pressure
               trends. The static community blocklist is intentionally absent here
               (it lives in the Coverage KPI above), so the small-but-real local
               signal is finally visible. -->
          <div class="mx-sechead">
            <p class="sectionlabel" style="margin:0">Threat Activity</p>
            <div class="timeseg">
              <button
                v-for="range in timeRanges"
                :key="range.value"
                :class="{ on: selectedTimeRangeMetrics === range.value }"
                @click="selectedTimeRangeMetrics = range.value"
              >{{ range.label }}</button>
            </div>
          </div>
          <div class="prot-grid">
            <!-- What's attacking us -->
            <div class="prot-card">
              <div class="pch"><h3>What's Attacking Us</h3><span class="tag">top categories</span></div>
              <div class="mx-wa-donut" v-if="attackComposition.length">
                <svg class="mx-wa-svg" viewBox="0 0 120 120" aria-hidden="true" focusable="false">
                  <circle v-if="attackCompoDonut.solid" :cx="attackCompoDonut.cx" :cy="attackCompoDonut.cy" :r="(attackCompoDonut.ro + attackCompoDonut.ri) / 2" fill="none" :stroke="attackCompoDonut.solid" :stroke-width="attackCompoDonut.ro - attackCompoDonut.ri" />
                  <path v-for="(a,i) in attackCompoDonut.arcs" :key="i" :d="a.d" :fill="a.color" class="mx-pop-arc" />
                  <text :x="attackCompoDonut.cx" :y="attackCompoDonut.cy - 1" text-anchor="middle" class="mx-pop-ct">{{ formatNumber(attackCompoDonut.total) }}</text>
                  <text :x="attackCompoDonut.cx" :y="attackCompoDonut.cy + 11" text-anchor="middle" class="mx-pop-cl">threats</text>
                </svg>
              </div>
              <div class="prot-rows">
                <div v-if="metricsExtrasLoading && !attackComposition.length" class="mx-empty">Loading…</div>
                <div v-else-if="!attackComposition.length" class="mx-empty">No categorised threat activity in range.</div>
                <div class="prow" v-for="row in attackComposition" :key="row.label" :title="`${row.label}${row.domain ? ' · ' + row.domain : ''} — ${formatNumber(row.count)}`">
                  <div class="prow-h">
                    <span class="pdot" :style="{ background: metricSeverityColor(row.severity) }"></span>
                    <b>{{ row.label }}</b>
                    <span class="mx-domain" v-if="row.domain">{{ row.domain }}</span>
                    <span class="pv" :style="{ color: metricSeverityColor(row.severity) }">{{ formatNumber(row.count) }}</span>
                  </div>
                  <div class="prow-bar"><i :style="{ width: (row.count / attackCompositionMax * 100) + '%', background: metricSeverityColor(row.severity), color: metricSeverityColor(row.severity) }"></i></div>
                </div>
              </div>
            </div>

            <!-- Attack pressure: trend bars, then threat severity & category as
                 pie-of-pie donuts (main ring + exploded "Other" ring) -- all in one
                 card, under the bars. Legend beside each chart, values in the holes. -->
            <div class="prot-card mx-ap-card">
              <div class="pch"><h3>Attack Pressure</h3><span class="tag">bans · {{ metricsRangeLabel }}</span></div>
              <div class="mx-trend">
                <div v-if="!attackTrend.length" class="mx-empty">No ban decisions in range.</div>
                <template v-else>
                  <div class="mx-bars">
                    <div class="mx-bar-col" v-for="d in attackTrend" :key="d.key" :title="`${d.label}: ${d.crowdsec + d.suricata} bans (CrowdSec ${d.crowdsec}, Suricata ${d.suricata})`">
                      <div class="mx-bar">
                        <i class="cs" :style="{ height: (d.crowdsec / attackTrendMax * 100) + '%' }"></i>
                        <i class="su" :style="{ height: (d.suricata / attackTrendMax * 100) + '%' }"></i>
                      </div>
                      <span class="mx-bar-lbl">{{ d.label }}</span>
                    </div>
                  </div>
                  <div class="mx-legend">
                    <span><i style="background:var(--teal)"></i>CrowdSec</span>
                    <span><i style="background:var(--warn-fg)"></i>Suricata</span>
                  </div>
                </template>
              </div>

              <!-- Threat Severity Mix (pie-of-pie) -->
              <div class="mx-popsec">
                <div class="mx-popsec-h"><h4>Threat Severity Mix</h4><span class="tag">{{ metricsRangeLabel }}</span></div>
                <div v-if="!attackSeverityMix.total" class="mx-empty">No categorised threats in range.</div>
                <div v-else class="mx-pop">
                  <svg class="mx-pop-svg" viewBox="0 0 300 150" aria-hidden="true" focusable="false">
                    <template v-if="severityPoP.mode === 'pop'">
                      <line v-for="(c,i) in severityPoP.connectors" :key="'c'+i" :x1="c.x1" :y1="c.y1" :x2="c.x2" :y2="c.y2" class="mx-pop-conn" />
                      <path v-for="(a,i) in severityPoP.mainArcs" :key="'m'+i" :d="a.d" :fill="a.color" class="mx-pop-arc" />
                      <path :d="severityPoP.otherArc.d" :fill="severityPoP.otherArc.color" class="mx-pop-arc" />
                      <path v-for="(a,i) in severityPoP.secArcs" :key="'s'+i" :d="a.d" :fill="a.color" class="mx-pop-arc" />
                      <text x="222" y="72" text-anchor="middle" class="mx-pop-ct2">{{ formatNumber(severityPoP.otherTotal) }}</text>
                      <text x="222" y="83" text-anchor="middle" class="mx-pop-cl">other</text>
                    </template>
                    <template v-else>
                      <path v-for="(a,i) in severityPoP.mainArcs" :key="'m'+i" :d="a.d" :fill="a.color" class="mx-pop-arc" />
                    </template>
                    <text x="76" y="71" text-anchor="middle" class="mx-pop-ct">{{ formatNumber(attackSeverityMix.total) }}</text>
                    <text x="76" y="83" text-anchor="middle" class="mx-pop-cl">threats</text>
                  </svg>
                  <div class="mx-sev-rows mx-pop-legend">
                    <div class="mx-sev-row" v-for="r in attackSeverityMix.rows" :key="r.severity">
                      <span class="mx-sev-dot" :style="{ background: r.color }"></span>
                      <b>{{ r.severity.charAt(0).toUpperCase() + r.severity.slice(1) }}</b>
                      <span class="mx-sev-v" :style="{ color: r.color }">{{ formatNumber(r.count) }}</span>
                      <span class="mx-sev-p">{{ r.pct.toFixed(0) }}%</span>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Threat Category Mix (pie-of-pie) -->
              <div class="mx-popsec">
                <div class="mx-popsec-h"><h4>Threat Category Mix</h4><span class="tag">{{ metricsRangeLabel }}</span></div>
                <div v-if="!attackCategoryMix.total" class="mx-empty">No categorised threats in range.</div>
                <div v-else class="mx-pop">
                  <svg class="mx-pop-svg" viewBox="0 0 300 150" aria-hidden="true" focusable="false">
                    <template v-if="categoryPoP.mode === 'pop'">
                      <line v-for="(c,i) in categoryPoP.connectors" :key="'c'+i" :x1="c.x1" :y1="c.y1" :x2="c.x2" :y2="c.y2" class="mx-pop-conn" />
                      <path v-for="(a,i) in categoryPoP.mainArcs" :key="'m'+i" :d="a.d" :fill="a.color" class="mx-pop-arc" />
                      <path :d="categoryPoP.otherArc.d" :fill="categoryPoP.otherArc.color" class="mx-pop-arc" />
                      <path v-for="(a,i) in categoryPoP.secArcs" :key="'s'+i" :d="a.d" :fill="a.color" class="mx-pop-arc" />
                      <text x="222" y="72" text-anchor="middle" class="mx-pop-ct2">{{ formatNumber(categoryPoP.otherTotal) }}</text>
                      <text x="222" y="83" text-anchor="middle" class="mx-pop-cl">other</text>
                    </template>
                    <template v-else>
                      <path v-for="(a,i) in categoryPoP.mainArcs" :key="'m'+i" :d="a.d" :fill="a.color" class="mx-pop-arc" />
                    </template>
                    <text x="76" y="71" text-anchor="middle" class="mx-pop-ct">{{ formatNumber(attackCategoryMix.total) }}</text>
                    <text x="76" y="83" text-anchor="middle" class="mx-pop-cl">threats</text>
                  </svg>
                  <div class="mx-sev-rows mx-pop-legend">
                    <div class="mx-sev-row" v-for="r in attackCategoryMix.rows" :key="r.label" :title="`${r.label} — ${formatNumber(r.count)} (${r.pct.toFixed(0)}%)`">
                      <span class="mx-sev-dot" :style="{ background: r.color }"></span>
                      <b class="mx-cat-lbl">{{ r.label }}</b>
                      <span class="mx-sev-v" :style="{ color: r.color }">{{ formatNumber(r.count) }}</span>
                      <span class="mx-sev-p">{{ r.pct.toFixed(0) }}%</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Detection health per agent: the operational signal the old tab never
               showed -- how much each engine sees, whether it drops events (blind
               spots), and what the stack costs. -->
          <p class="sectionlabel">Detection Health (per agent)</p>
          <div class="prot-card">
            <div class="mx-health">
              <div v-if="metricsExtrasLoading && !agentHealth.length" class="mx-empty">Loading…</div>
              <div v-else-if="!agentHealth.length" class="mx-empty">No agents in range.</div>
              <div class="mx-hrow" v-for="a in agentHealth" :key="a.agentId">
                <div class="mx-hname">
                  <b>{{ a.agentId }}</b>
                  <span class="mx-alerts">{{ formatNumber(a.alerts) }} alerts</span>
                </div>
                <div class="prow-bar mx-hbar"><i :style="{ width: (a.alerts / agentHealthMaxAlerts * 100) + '%', background: 'var(--teal)', color: 'var(--teal)' }"></i></div>
                <div class="mx-hstats">
                  <span :class="{ warn: a.okRate != null && a.okRate < 99.9 }" v-if="a.okRate != null">
                    {{ a.okRate.toFixed(2) }}% processed
                  </span>
                  <span class="warn" v-if="a.dropped > 0">{{ formatNumber(a.dropped) }} dropped</span>
                  <span v-if="a.csMem != null" class="mx-cost">CrowdSec {{ a.csMem }} MB · {{ (a.csCpu || 0).toFixed(1) }}%</span>
                </div>
              </div>
            </div>
          </div>

        </div>

        <!-- Bans Tab -->
        <div v-show="activeTab === 'bans'">
          <!-- Active Decisions (Manual Bans) -->
          <div class="panel" style="margin:0 0 22px">
            <div class="ph">
              <div>
                <h3>Active Decisions (Manual Bans)</h3>
                <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Manually blocked IPs across all agents</div>
              </div>
              <div class="flex items-center gap-3">
                <div v-if="manualBansTotalPages > 1" class="pager">
                  <button @click="manualBansPage = Math.max(1, manualBansPage - 1)" :disabled="manualBansPage === 1"><ChevronLeftIcon /></button>
                  <span class="pinfo">Page {{ manualBansPage }} of {{ manualBansTotalPages }}</span>
                  <button @click="manualBansPage = Math.min(manualBansTotalPages, manualBansPage + 1)" :disabled="manualBansPage === manualBansTotalPages"><ChevronRightIcon /></button>
                </div>
                <button @click="openAddBanModal" class="btn btn-sm" style="background:var(--danger-fg);color:#fff">
                  <PlusIcon class="h-4 w-4" /> Add Manual Ban
                </button>
              </div>
            </div>
            <div class="overflow-x-auto">
              <table class="tbl">
                <thead>
                  <tr>
                    <th><button class="th-sort" @click="sortManualBansBy('agent_id')">Agent<ChevronDownIcon v-if="manualBansSortColumn === 'agent_id' && manualBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="manualBansSortColumn === 'agent_id' && manualBansSortOrder === 'asc'" /></button></th>
                    <th><button class="th-sort" @click="sortManualBansBy('ip_address')">IP Address<ChevronDownIcon v-if="manualBansSortColumn === 'ip_address' && manualBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="manualBansSortColumn === 'ip_address' && manualBansSortOrder === 'asc'" /></button></th>
                    <th><button class="th-sort" @click="sortManualBansBy('scenario')">Scenario<ChevronDownIcon v-if="manualBansSortColumn === 'scenario' && manualBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="manualBansSortColumn === 'scenario' && manualBansSortOrder === 'asc'" /></button></th>
                    <th><button class="th-sort" @click="sortManualBansBy('origin')">Origin<ChevronDownIcon v-if="manualBansSortColumn === 'origin' && manualBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="manualBansSortColumn === 'origin' && manualBansSortOrder === 'asc'" /></button></th>
                    <th><button class="th-sort" @click="sortManualBansBy('expires_at')">Expires<ChevronDownIcon v-if="manualBansSortColumn === 'expires_at' && manualBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="manualBansSortColumn === 'expires_at' && manualBansSortOrder === 'asc'" /></button></th>
                    <th style="text-align:right">Actions</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="sortedManualBans.length === 0">
                    <td colspan="6" style="text-align:center;padding:48px 18px">
                      <ShieldCheckIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
                      <p class="mt-2 text-sm" style="color:var(--fg-3)">No manual bans</p>
                      <p class="text-xs" style="color:var(--fg-4)">All manual ban decisions will appear here</p>
                    </td>
                  </tr>
                  <tr v-for="decision in paginatedManualBans" :key="decision.id + '-' + decision.agent_id">
                    <td>
                      <span class="agentcell"><span class="ai"><ServerIcon /></span>{{ decision.agent_id }}</span>
                    </td>
                    <td>
                      <span class="flagip">
                        <span
                          v-if="geolocationAvailable && getGeoData(decision.ip_address)"
                          class="cursor-pointer"
                          @mouseenter="showTooltip($event, decision.ip_address)"
                          @mouseleave="hideTooltip()"
                        >
                          <FlagIcon :country-code="getGeoData(decision.ip_address)?.country_code" :show-tooltip="false" size="lg" />
                        </span>
                        <ThreatIntelPopover :ip="decision.ip_address" />
                      </span>
                    </td>
                    <td><div class="mono-cell scenario-cell" :title="manualBanLabel(decision)">{{ manualBanLabel(decision) }}</div></td>
                    <td><span class="origin" :class="decision.origin === 'manual' ? 'manual' : 'crowdsec'">{{ decision.origin }}</span></td>
                    <td class="exp-cell">{{ formatExpiry(decision.expires_at) }}</td>
                    <td style="text-align:right">
                      <AppTooltip text="Delete ban">
                        <button class="del-btn" @click="deleteManualBan(decision)"><TrashIcon /> Delete</button>
                      </AppTooltip>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-if="sortedManualBans.length > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
              <span class="mono" style="font-size:11px;color:var(--fg-4)">
                Showing {{ ((manualBansPage - 1) * manualBansPerPage) + 1 }} to {{ Math.min(manualBansPage * manualBansPerPage, sortedManualBans.length) }} of {{ sortedManualBans.length }} manual ban(s)
              </span>
            </div>
          </div>

          <!-- Active Decisions (CrowdSec Automatic Bans) -->
          <div class="panel" style="margin:0">
            <div class="ph">
              <div>
                <h3>Active Decisions (CrowdSec)</h3>
                <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Automatically blocked IPs by CrowdSec across all agents</div>
              </div>
              <div v-if="crowdsecBansTotalPages > 1" class="pager">
                <button @click="crowdsecBansPage = Math.max(1, crowdsecBansPage - 1)" :disabled="crowdsecBansPage === 1"><ChevronLeftIcon /></button>
                <span class="pinfo">Page {{ crowdsecBansPage }} of {{ crowdsecBansTotalPages }}</span>
                <button @click="crowdsecBansPage = Math.min(crowdsecBansTotalPages, crowdsecBansPage + 1)" :disabled="crowdsecBansPage === crowdsecBansTotalPages"><ChevronRightIcon /></button>
              </div>
            </div>
            <div class="overflow-x-auto">
              <table class="tbl">
                <thead>
                  <tr>
                    <th><button class="th-sort" @click="sortCrowdsecBansBy('agent_id')">Agent<ChevronDownIcon v-if="crowdsecBansSortColumn === 'agent_id' && crowdsecBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'agent_id' && crowdsecBansSortOrder === 'asc'" /></button></th>
                    <th><button class="th-sort" @click="sortCrowdsecBansBy('ip_address')">IP Address<ChevronDownIcon v-if="crowdsecBansSortColumn === 'ip_address' && crowdsecBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'ip_address' && crowdsecBansSortOrder === 'asc'" /></button></th>
                    <th><button class="th-sort" @click="sortCrowdsecBansBy('scenario')">Scenario<ChevronDownIcon v-if="crowdsecBansSortColumn === 'scenario' && crowdsecBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'scenario' && crowdsecBansSortOrder === 'asc'" /></button></th>
                    <th>Threat Category</th>
                    <th><button class="th-sort" @click="sortCrowdsecBansBy('origin')">Origin<ChevronDownIcon v-if="crowdsecBansSortColumn === 'origin' && crowdsecBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'origin' && crowdsecBansSortOrder === 'asc'" /></button></th>
                    <th><button class="th-sort" @click="sortCrowdsecBansBy('expires_at')">Expires<ChevronDownIcon v-if="crowdsecBansSortColumn === 'expires_at' && crowdsecBansSortOrder === 'desc'" /><ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'expires_at' && crowdsecBansSortOrder === 'asc'" /></button></th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="sortedCrowdsecBans.length === 0">
                    <td colspan="6" style="text-align:center;padding:48px 18px">
                      <ShieldCheckIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
                      <p class="mt-2 text-sm font-medium" style="color:var(--fg)">CrowdSec Automatic Bans</p>
                      <p class="text-xs mt-2" style="color:var(--fg-3)">
                        To view CrowdSec automatic bans, navigate to:<br/>
                        <strong>Sites &rarr; [Select Site] &rarr; Configuration &rarr; Security &rarr; CrowdSec</strong>
                      </p>
                      <p class="text-xs mt-2" style="color:var(--fg-4)">
                        Note: Database currently tracks only manual bans. View agent-specific page for CrowdSec decisions.
                      </p>
                    </td>
                  </tr>
                  <tr v-for="decision in paginatedCrowdsecBans" :key="decision.id + '-' + decision.agent_id">
                    <td>
                      <span class="agentcell"><span class="ai"><ServerIcon /></span>{{ decision.agent_id }}</span>
                    </td>
                    <td>
                      <span class="flagip">
                        <span
                          v-if="geolocationAvailable && getGeoData(decision.ip_address)"
                          class="cursor-pointer"
                          @mouseenter="showTooltip($event, decision.ip_address)"
                          @mouseleave="hideTooltip()"
                        >
                          <FlagIcon :country-code="getGeoData(decision.ip_address)?.country_code" :show-tooltip="false" size="lg" />
                        </span>
                        <ThreatIntelPopover :ip="decision.ip_address" />
                      </span>
                    </td>
                    <td><div class="mono-cell scenario-cell" :title="decision.scenario || 'N/A'">{{ decision.scenario || 'N/A' }}</div></td>
                    <td>
                      <ThreatCategoryBadge
                        v-if="decision.threat_category_name"
                        :domain="decision.threat_domain"
                        :category-id="decision.threat_category_id"
                        :category-name="decision.threat_category_name"
                        :subcategory-id="decision.threat_subcategory_id"
                        :subcategory-name="decision.threat_subcategory_name"
                        :severity="decision.threat_severity"
                      />
                      <span v-else class="text-xs" style="color:var(--fg-4)">Not classified</span>
                    </td>
                    <td><span class="origin" :class="decision.origin === 'manual' ? 'manual' : 'crowdsec'">{{ decision.origin }}</span></td>
                    <td class="exp-cell">{{ formatExpiry(decision.expires_at) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-if="sortedCrowdsecBans.length > 0" class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
              <span class="mono" style="font-size:11px;color:var(--fg-4)">
                Showing {{ ((crowdsecBansPage - 1) * crowdsecBansPerPage) + 1 }} to {{ Math.min(crowdsecBansPage * crowdsecBansPerPage, sortedCrowdsecBans.length) }} of {{ sortedCrowdsecBans.length }} automatic ban(s)
              </span>
            </div>
          </div>
        </div>

        <!-- Intrusion Tab -->
        <div v-show="activeTab === 'intrusion'">
          <!-- Header: severity legend (clickable filter) + time range -->
          <div style="display:flex;align-items:center;justify-content:space-between;gap:16px;margin-bottom:20px;flex-wrap:wrap">
            <p class="sectionlabel" style="margin:0">
              Alert Statistics ({{ selectedTimeRangeIntrusion === '1h' ? 'Last 1 Hour' : selectedTimeRangeIntrusion === '1d' ? 'Last 24 Hours' : selectedTimeRangeIntrusion === '1W' ? 'Last 7 Days' : selectedTimeRangeIntrusion === '1M' ? 'Last 30 Days' : 'Last Year' }})
            </p>
            <div style="display:flex;gap:12px;align-items:center;flex-wrap:wrap">
              <span class="sev-legend">
                <i
                  v-for="sev in ['critical', 'high', 'medium', 'low']"
                  :key="sev"
                  :class="[sev === 'critical' ? 'crit' : sev === 'medium' ? 'med' : sev, { off: !selectedSeverities.includes(sev) }]"
                  @click="toggleSeverity(sev)"
                >{{ sev.charAt(0).toUpperCase() + sev.slice(1) }}</i>
              </span>
              <div class="timeseg">
                <button
                  v-for="range in timeRanges"
                  :key="range.value"
                  :class="{ on: selectedTimeRangeIntrusion === range.value }"
                  @click="selectedTimeRangeIntrusion = range.value"
                >{{ range.label }}</button>
              </div>
            </div>
          </div>

          <!-- Severity KPIs. Each card owns one severity of selectedSeverities;
               clicking filters the alert feed below, clicking the active card
               clears back to all severities. -->
          <div class="dx-kpis">
            <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--danger-fg),transparent)" v-bind="statCard('critical')">
              <div class="top"><span class="l">Critical</span><span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)"><ExclamationTriangleIcon /></span></div>
              <div class="v tabular-nums" style="color:var(--danger-fg)">{{ computedSuricataStats.alerts_critical }}</div>
              <div class="d">Highest severity threats</div>
            </button>
            <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)" v-bind="statCard('high')">
              <div class="top"><span class="l">High</span><span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><ExclamationTriangleIcon /></span></div>
              <div class="v tabular-nums" style="color:var(--warn-fg)">{{ computedSuricataStats.alerts_high }}</div>
              <div class="d">High priority threats</div>
            </button>
            <button type="button" class="dx-kpi is-clickable" v-bind="statCard('medium')">
              <div class="top"><span class="l">Medium</span><span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><BellIcon /></span></div>
              <div class="v tabular-nums">{{ computedSuricataStats.alerts_medium }}</div>
              <div class="d">Moderate threats</div>
            </button>
            <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--fg-3),transparent)" v-bind="statCard('low')">
              <div class="top"><span class="l">Low</span><span class="mk" style="background:rgba(120,130,140,.14);color:var(--fg-3)"><BellIcon /></span></div>
              <div class="v tabular-nums">{{ computedSuricataStats.alerts_low }}</div>
              <div class="d">Low priority events</div>
            </button>
          </div>

          <!-- Recent Alerts -->
          <div v-if="filteredSuricataAlerts.length > 0" class="panel" style="margin:0">
            <div class="ph">
              <div>
                <h3>Recent Alerts</h3>
                <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Showing {{ displaySuricataAlerts.length }} of {{ filteredSuricataAlerts.length }} intrusion detection alerts</div>
              </div>
              <div v-if="totalPages > 1" class="pager">
                <button @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage === 1"><ChevronLeftIcon /></button>
                <span class="pinfo">Page {{ currentPage }} of {{ totalPages }}</span>
                <button @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage === totalPages"><ChevronRightIcon /></button>
              </div>
            </div>
            <div v-scroll-hint class="divide-y divide-border" style="max-height:600px;overflow-y:auto">
              <SuricataAlertCard
                v-for="alert in displaySuricataAlerts"
                :key="alert.alert_id || alert.timestamp"
                :alert="alert"
                :banned-ips="decisions"
                :get-geo-data="getGeoData"
                :on-tooltip-show="showTooltip"
                :on-tooltip-hide="hideTooltip"
                @click="selectedSuricataAlert = alert"
                @details="selectedSuricataAlert = alert"
                @ban="handleBanFromAlert"
              />
            </div>
            <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
              <span class="mono" style="font-size:11px;color:var(--fg-4)">
                Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, totalAlerts) }} of {{ totalAlerts }} alert(s)
              </span>
            </div>
          </div>

          <!-- Empty State -->
          <div v-else class="panel" style="margin:0">
            <div class="px-4 py-12 text-center">
              <ShieldExclamationIcon class="mx-auto h-16 w-16" style="color:var(--fg-4)" />
              <h3 class="mt-4 text-lg font-medium" style="color:var(--fg)">No Alerts Detected</h3>
              <p class="mt-2 text-sm" style="color:var(--fg-3)">Suricata is monitoring your network. Alerts will appear here when threats are detected.</p>
            </div>
          </div>
        </div>

        <!-- Analytics Tab -->
        <div v-show="activeTab === 'analytics'">
          <!-- Header: source toggle + time range -->
          <div style="display:flex;align-items:center;justify-content:space-between;gap:16px;margin-bottom:18px;flex-wrap:wrap">
            <div>
              <h2 style="font-size:24px;font-weight:700;margin:0;letter-spacing:-.01em;color:var(--fg)">Security Analytics</h2>
              <p style="font-size:14px;color:var(--fg-3);margin:6px 0 0">Historical security events and metrics across all agents</p>
            </div>
            <div style="display:flex;gap:12px;align-items:center;flex-wrap:wrap">
              <div class="seg3">
                <button :class="{ on: selectedDataSource === 'consolidated' }" @click="selectedDataSource = 'consolidated'">Consolidated</button>
                <button :class="{ on: selectedDataSource === 'crowdsec' }" @click="selectedDataSource = 'crowdsec'">CrowdSec</button>
                <button :class="{ on: selectedDataSource === 'suricata' }" @click="selectedDataSource = 'suricata'">Suricata</button>
              </div>
              <div class="timeseg red">
                <button v-for="range in timeRanges" :key="range.value" :class="{ on: selectedTimeRange === range.value }" @click="selectTimeRange(range.value)">{{ range.label }}</button>
              </div>
            </div>
          </div>

          <!-- Consolidated (CrowdSec + Suricata) -->
          <div v-if="selectedDataSource === 'consolidated' && consolidatedData.length > 0">
            <div class="an-banner"><b>Consolidated Security Metrics</b><p>Combined data from CrowdSec and Suricata across all agents</p></div>
            <div class="chart-card">
              <div class="ch"><h3>Total Bans Over Time (CrowdSec + Suricata)</h3></div>
              <div class="cap3">
                <div class="cap cur"><div class="cl">Current</div><div class="cv">{{ currentBans }}</div></div>
                <div class="cap avg"><div class="cl">Average</div><div class="cv">{{ averageBans }}</div></div>
                <div class="cap peak"><div class="cl">Peak</div><div class="cv">{{ peakBans }}</div></div>
              </div>
              <div style="padding:6px 18px 16px">
                <CrowdSecHistoryChart :historyData="consolidatedData" :timeRange="selectedTimeRange" metricField="active_bans" chartHeight="380px" :isDark="isDark" title="Total Bans" :color="chartColors.totalBans" />
              </div>
            </div>
            <div class="mini-grid">
              <div class="mini-card" v-for="cat in securityCategories" :key="cat.field">
                <h4>{{ cat.title }}</h4>
                <div style="padding:0 10px 10px">
                  <CrowdSecHistoryChart :historyData="consolidatedData" :timeRange="selectedTimeRange" :metricField="cat.field" chartHeight="200px" :isDark="isDark" :title="cat.title" :color="chartColors[cat.colorKey]" />
                </div>
              </div>
            </div>
          </div>

          <!-- CrowdSec -->
          <div v-if="selectedDataSource === 'crowdsec' && historyData.length > 0">
            <div class="an-banner"><b>CrowdSec Security Metrics</b><p>Ban decisions and attack patterns from CrowdSec across all agents</p></div>
            <div class="chart-card">
              <div class="ch"><h3>CrowdSec: Active Bans Over Time</h3></div>
              <div class="cap3">
                <div class="cap cur"><div class="cl">Current</div><div class="cv">{{ currentBans }}</div></div>
                <div class="cap avg"><div class="cl">Average</div><div class="cv">{{ averageBans }}</div></div>
                <div class="cap peak"><div class="cl">Peak</div><div class="cv">{{ peakBans }}</div></div>
              </div>
              <div style="padding:6px 18px 16px">
                <CrowdSecHistoryChart :historyData="historyData" :timeRange="selectedTimeRange" metricField="active_bans" chartHeight="380px" :isDark="isDark" title="Active Bans" :color="chartColors.activeBans" />
              </div>
            </div>
            <div class="mini-grid">
              <div class="mini-card" v-for="cat in securityCategories" :key="cat.field">
                <h4>{{ cat.title }}</h4>
                <div style="padding:0 10px 10px">
                  <CrowdSecHistoryChart :historyData="historyData" :timeRange="selectedTimeRange" :metricField="cat.field" chartHeight="200px" :isDark="isDark" :title="cat.title" :color="chartColors[cat.colorKey]" />
                </div>
              </div>
            </div>
          </div>

          <!-- Suricata -->
          <div v-if="selectedDataSource === 'suricata' && historyData.length > 0">
            <div class="an-banner"><b>Suricata Auto-Ban Metrics</b><p>Auto-ban decisions triggered by Suricata IDS/IPS alerts across all agents</p></div>
            <div class="chart-card">
              <div class="ch"><h3>Suricata: Active Auto-Bans Over Time</h3></div>
              <div class="cap3">
                <div class="cap cur"><div class="cl">Current</div><div class="cv">{{ currentBans }}</div></div>
                <div class="cap avg"><div class="cl">Average</div><div class="cv">{{ averageBans }}</div></div>
                <div class="cap peak"><div class="cl">Peak</div><div class="cv">{{ peakBans }}</div></div>
              </div>
              <div style="padding:6px 18px 16px">
                <CrowdSecHistoryChart :historyData="historyData" :timeRange="selectedTimeRange" metricField="active_bans" chartHeight="380px" :isDark="isDark" title="Active Bans" :color="chartColors.suricataBans" />
              </div>
            </div>
            <div class="mini-grid">
              <div class="mini-card" v-for="cat in securityCategories" :key="cat.field">
                <h4>{{ cat.title }}</h4>
                <div style="padding:0 10px 10px">
                  <CrowdSecHistoryChart :historyData="historyData" :timeRange="selectedTimeRange" :metricField="cat.field" chartHeight="200px" :isDark="isDark" :title="cat.title" :color="chartColors[cat.colorKey]" />
                </div>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-if="(selectedDataSource === 'crowdsec' && historyData.length === 0) || (selectedDataSource === 'suricata' && historyData.length === 0) || (selectedDataSource === 'consolidated' && consolidatedData.length === 0)" class="panel" style="margin:0">
            <div class="px-4 py-12 text-center">
              <ChartBarIcon class="mx-auto h-16 w-16" style="color:var(--fg-4)" />
              <p class="mt-4 text-sm" style="color:var(--fg-3)">No historical data available</p>
              <p class="text-xs mt-1" style="color:var(--fg-4)">Data will appear once {{ selectedDataSource === 'crowdsec' ? 'CrowdSec' : selectedDataSource === 'suricata' ? 'Suricata' : 'security systems' }} start collecting metrics</p>
            </div>
          </div>

          <!-- Ban Domain Distribution -->
          <div class="panel" style="margin:22px 0 0">
            <div class="ph">
              <div>
                <h3>Ban Domain Distribution</h3>
                <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Ban classification by domain across {{ selectedDataSource === 'consolidated' ? 'all sources' : selectedDataSource === 'crowdsec' ? 'CrowdSec' : 'Suricata' }} in selected time range ({{ selectedTimeRange }})</div>
              </div>
            </div>
            <div class="pb">
              <div v-if="topScenarios.length > 0" class="dombars">
                <div class="dombar" v-for="scenario in topScenarios" :key="scenario.name">
                  <div class="dt">
                    <span class="dn">{{ scenario.name }}</span>
                    <span class="dc">{{ scenario.count }} bans <b>{{ scenario.percentage }}%</b></span>
                  </div>
                  <div class="db"><i :style="{ width: scenario.percentage + '%', background: 'linear-gradient(90deg,#f5b942,#e0524d)' }"></i></div>
                </div>
              </div>
              <div v-else class="text-center py-12">
                <p style="color:var(--fg-3)">No bans detected in selected time range</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Audit Tab -->
        <div v-show="activeTab === 'audit'">
          <!-- Audit Header -->
          <div style="display:flex;align-items:center;justify-content:space-between;gap:16px;margin-bottom:22px;flex-wrap:wrap">
            <div>
              <h2 style="font-size:22px;font-weight:700;margin:0;letter-spacing:-.01em;color:var(--fg)">Security Audit</h2>
              <p style="font-size:13.5px;color:var(--fg-3);margin:6px 0 0">Comprehensive security posture assessment</p>
            </div>
            <div style="display:flex;gap:14px;align-items:center;flex-wrap:wrap">
              <span v-if="auditData.lastRun" style="font-family:var(--mono);font-size:12px;color:var(--fg-4)">Last audit: {{ formatAuditTime(auditData.lastRun) }}</span>
              <button @click="runSecurityAudit" :disabled="auditRunning" class="btn btn-sm" style="background:var(--danger-fg);color:#fff">
                <ArrowPathIcon :class="['h-4 w-4', auditRunning && 'animate-spin']" />
                {{ auditRunning ? 'Running...' : 'Run Audit' }}
              </button>
            </div>
          </div>

          <!-- Overall Score -->
          <div class="audit-hero">
            <div class="audit-ring">
              <svg viewBox="0 0 120 120">
                <circle class="rt" cx="60" cy="60" r="50" />
                <circle class="rp" cx="60" cy="60" r="50" stroke-dasharray="314" :stroke-dashoffset="314 - (314 * (auditData.overallScore || 0) / 100)" />
              </svg>
              <div class="rc"><b>{{ auditData.overallScore }}</b><span>/ 100</span></div>
            </div>
            <div class="audit-mid">
              <div class="at">{{ getScoreLabel(auditData.overallScore) }} <component :is="getScoreIcon(auditData.overallScore)" /></div>
              <div class="ad">Overall security posture based on {{ auditData.checksPerformed || 0 }} checks</div>
              <div class="audit-checks">
                <i class="p"><CheckCircleIcon /> {{ auditData.passed || 0 }} passed</i>
                <i class="w"><ExclamationCircleIcon /> {{ auditData.warnings || 0 }} warnings</i>
                <i class="f"><XMarkIcon /> {{ auditData.failed || 0 }} failed</i>
              </div>
            </div>
            <div class="audit-stats">
              <div class="as"><b>{{ stats.totalBans || 0 }}</b><span>Active Bans</span></div>
              <div class="as"><b>{{ stats.totalAgents || 0 }}</b><span>Protected Agents</span></div>
            </div>
          </div>

          <!-- Category Scores -->
          <p class="sectionlabel">Category Scores</p>
          <div class="cat4">
              <!-- Detection Score with Popover Details -->
              <Popover class="relative">
                <PopoverButton class="catcard" style="width:100%;text-align:left;cursor:pointer;display:block;focus:outline-none">
                  <div class="cth"><span class="cti"><ExclamationTriangleIcon /></span><span class="ctv">{{ auditData.categories?.detection || 0 }}</span></div>
                  <div class="ctn">Detection</div>
                  <div class="ctbar"><i :style="{ width: (auditData.categories?.detection || 0) + '%' }"></i></div>
                  <div class="ctd">Click for details &#8964;</div>
                </PopoverButton>

                <transition
                  enter-active-class="transition duration-200 ease-out"
                  enter-from-class="translate-y-1 opacity-0"
                  enter-to-class="translate-y-0 opacity-100"
                  leave-active-class="transition duration-150 ease-in"
                  leave-from-class="translate-y-0 opacity-100"
                  leave-to-class="translate-y-1 opacity-0"
                >
                  <PopoverPanel class="absolute left-0 z-20 mt-2 w-80 origin-top-left">
                    <div class="overflow-hidden rounded-xl bg-surface shadow-xl ring-1 ring-black/5 dark:ring-white/10">
                      <!-- Header -->
                      <div class="bg-primary-50 dark:bg-primary-900/30 px-4 py-3 border-b border-info-100 dark:border-info-800/30">
                        <h3 class="text-sm font-semibold text-text">Detection Score Breakdown</h3>
                        <p class="text-xs text-text-secondary mt-0.5">Suricata IDS + Response Rate</p>
                      </div>

                      <!-- Score Components -->
                      <div class="divide-y divide-border">
                        <!-- Service Health -->
                        <div class="px-4 py-3">
                          <div class="flex items-center justify-between">
                            <div class="flex items-center space-x-2">
                              <div :class="['w-2 h-2 rounded-full', auditData.detectionDetails?.serviceRunning ? 'bg-success-500' : 'bg-error-500']"></div>
                              <span class="text-sm text-text">Suricata Service</span>
                            </div>
                            <span :class="['text-sm font-medium', auditData.detectionDetails?.serviceRunning ? 'text-primary-600 dark:text-primary-400' : 'text-primary-600 dark:text-primary-400']">
                              {{ auditData.detectionDetails?.serviceRunning ? 'Running' : 'Stopped' }}
                            </span>
                          </div>
                          <p class="text-xs text-text-secondary mt-1 ml-4">
                            {{ auditData.detectionDetails?.serviceRunning ? '+30 points' : '0 points' }}
                          </p>
                        </div>

                        <!-- Alerts Detected -->
                        <div class="px-4 py-3">
                          <div class="flex items-center justify-between">
                            <div class="flex items-center space-x-2">
                              <div :class="['w-2 h-2 rounded-full', (auditData.detectionDetails?.alertsDetected || 0) > 0 ? 'bg-success-500' : 'bg-warning-500']"></div>
                              <span class="text-sm text-text">Alerts Detected (7d)</span>
                            </div>
                            <span class="text-sm font-medium text-text">
                              {{ (auditData.detectionDetails?.alertsDetected || 0).toLocaleString() }}
                            </span>
                          </div>
                          <p class="text-xs text-text-secondary mt-1 ml-4">
                            {{ (auditData.detectionDetails?.alertsDetected || 0) > 0 ? '+20 points (active monitoring)' : '0 points (no traffic?)' }}
                          </p>
                        </div>

                        <!-- Response Rate -->
                        <div class="px-4 py-3">
                          <div class="flex items-center justify-between">
                            <div class="flex items-center space-x-2">
                              <div :class="['w-2 h-2 rounded-full', getResponseRateColor(auditData.detectionDetails?.responseRate || 0)]"></div>
                              <span class="text-sm text-text">Response Rate</span>
                            </div>
                            <span class="text-sm font-medium text-text">
                              {{ auditData.detectionDetails?.responseRate || 0 }}%
                            </span>
                          </div>
                          <div class="mt-2 ml-4">
                            <div class="w-full bg-surface-tertiary rounded-full h-1.5">
                              <div
                                :class="['h-1.5 rounded-full transition-all duration-500', getResponseRateBarClass(auditData.detectionDetails?.responseRate || 0)]"
                                :style="{ width: Math.min(100, auditData.detectionDetails?.responseRate || 0) + '%' }"
                              ></div>
                            </div>
                            <p class="text-xs text-text-secondary mt-1">
                              {{ auditData.detectionDetails?.bannedAttackers || 0 }} of {{ auditData.detectionDetails?.uniqueAttackers || 0 }} attackers banned
                            </p>
                          </div>
                          <p class="text-xs text-text-secondary mt-1 ml-4">
                            +{{ Math.round((auditData.detectionDetails?.responseRate || 0) * 0.5) }} points (max 50)
                          </p>
                        </div>

                        <!-- Critical Alerts Warning -->
                        <div v-if="(auditData.detectionDetails?.criticalAlerts || 0) > 0" class="px-4 py-3 bg-primary-50 dark:bg-primary-900/20">
                          <div class="flex items-start space-x-2">
                            <ExclamationCircleIcon class="h-4 w-4 text-error-500 flex-shrink-0 mt-0.5" />
                            <div>
                              <p class="text-sm font-medium text-primary-800 dark:text-primary-300">
                                {{ auditData.detectionDetails?.criticalAlerts }} Critical Alerts
                              </p>
                              <p class="text-xs text-primary-600 dark:text-primary-400 mt-0.5">
                                Immediate attention required
                              </p>
                            </div>
                          </div>
                        </div>
                      </div>

                      <!-- Footer -->
                      <div class="bg-surface-tertiary px-6 py-4 border-t border-border">
                        <div class="flex items-center justify-between text-xs">
                          <span class="text-text-secondary">Total Score</span>
                          <span :class="['font-bold', getScoreTextClass(auditData.categories?.detection || 0)]">
                            {{ auditData.categories?.detection || 0 }}/100
                          </span>
                        </div>
                      </div>
                    </div>
                  </PopoverPanel>
                </transition>
              </Popover>

              <!-- Prevention Score -->
              <div class="catcard">
                <div class="cth"><span class="cti"><ShieldCheckIcon /></span><span class="ctv">{{ auditData.categories?.prevention || 0 }}</span></div>
                <div class="ctn">Prevention</div>
                <div class="ctbar"><i :style="{ width: (auditData.categories?.prevention || 0) + '%' }"></i></div>
                <div class="ctd">CrowdSec + Auto-Ban</div>
              </div>

              <!-- Correlation Score -->
              <div class="catcard">
                <div class="cth"><span class="cti"><ChartPieIcon /></span><span class="ctv">{{ auditData.categories?.correlation || 0 }}</span></div>
                <div class="ctn">Correlation</div>
                <div class="ctbar"><i :style="{ width: (auditData.categories?.correlation || 0) + '%' }"></i></div>
                <div class="ctd">Detection overlap</div>
              </div>

              <!-- System Health Score -->
              <div class="catcard">
                <div class="cth"><span class="cti"><ServerIcon /></span><span class="ctv">{{ auditData.categories?.systemHealth || 0 }}</span></div>
                <div class="ctn">System Health</div>
                <div class="ctbar"><i :style="{ width: (auditData.categories?.systemHealth || 0) + '%' }"></i></div>
                <div class="ctd">Services &amp; performance</div>
              </div>
          </div>

          <!-- Audit Findings -->
          <div class="audit2">
            <!-- Action Items -->
            <div class="aibox">
              <div class="aih">Action Items</div>
              <template v-if="auditData.findings?.length > 0">
                <div class="aitem" v-for="(finding, index) in auditData.findings.slice(0, 8)" :key="index">
                  <span class="aici"><component :is="getPriorityIcon(finding.priority)" /></span>
                  <div class="aib"><b>{{ finding.title }}</b><p>{{ finding.description }}</p></div>
                  <span class="sevtag" :class="finding.priority">{{ finding.priority }}</span>
                </div>
              </template>
              <div v-else class="px-4 py-12 text-center">
                <CheckBadgeIcon class="mx-auto h-12 w-12" style="color:var(--ok-fg)" />
                <p class="mt-2 text-sm font-medium" style="color:var(--fg)">No issues found</p>
                <p class="text-xs" style="color:var(--fg-3)">Your security posture looks good!</p>
              </div>
            </div>

            <!-- Audit Summary -->
            <div class="aibox">
              <div class="aih">Audit Summary</div>
              <router-link to="/alerts" class="sumrow">
                <span class="sri"><ExclamationTriangleIcon style="color:var(--warn-fg)" /></span>
                <div class="srb"><b>Suricata Alerts (7d)</b><span>Detection events</span></div>
                <div class="srv">
                  <b>{{ (auditData.summary?.suricataAlerts || 0).toLocaleString() }}</b>
                  <span class="warn"><template v-if="auditData.summary?.suricataCritical">{{ auditData.summary.suricataCritical }} critical</template><template v-if="auditData.summary?.suricataCritical && auditData.summary?.suricataHigh">, </template><template v-if="auditData.summary?.suricataHigh">{{ (auditData.summary.suricataHigh || 0).toLocaleString() }} high</template><template v-if="!auditData.summary?.suricataCritical && !auditData.summary?.suricataHigh">0 critical</template></span>
                </div>
              </router-link>
              <router-link to="/security/bans" class="sumrow">
                <span class="sri"><ShieldExclamationIcon /></span>
                <div class="srb"><b>Active Bans</b><span>CrowdSec + Auto-Ban</span></div>
                <div class="srv"><b>{{ auditData.summary?.activeBans || 0 }}</b><span>{{ auditData.summary?.autoBans || 0 }} from Suricata</span></div>
              </router-link>
              <div class="sumrow">
                <span class="sri"><ChartPieIcon /></span>
                <div class="srb"><b>Ban Coverage</b><span>Critical IPs banned</span></div>
                <div class="srv"><b>{{ auditData.summary?.banCoverage || 0 }}%</b><span>{{ auditData.summary?.unbannedAttackers || 0 }} not banned</span></div>
              </div>
              <router-link to="/sites" class="sumrow">
                <span class="sri"><ServerIcon /></span>
                <div class="srb"><b>Agent Status</b><span>Security services</span></div>
                <div class="srv"><b>{{ auditData.summary?.agentsProtected || 0 }}/{{ stats.totalAgents || 0 }}</b><span>fully protected</span></div>
              </router-link>
            </div>
          </div>

          <!-- External Threat Intelligence Status -->
          <div class="mt-8">
            <ThreatIntelSummary />
          </div>
        </div>

        <!-- Geo Tab -->
        <div v-show="activeTab === 'geo'">
          <GeoMap :selectedAgentId="selectedAgentId" />
        </div>
      </template>
    </div>

    <!-- Manual Ban Modal -->
    <TransitionRoot :show="showAddBanModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showAddBanModal = false" :initial-focus="cancelButtonRef">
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
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi"><ShieldCheckIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> MANUAL IP BAN <span class="br">]</span></span>
                    <DialogTitle as="h3">Manual IP Ban</DialogTitle>
                    <p class="sub">Block an IP address manually with custom duration and reason.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showAddBanModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="addManualBan">
                  <div class="dlg-body">
                    <div style="display:flex;flex-direction:column;gap:18px">
                      <!-- Agent Selector -->
                      <div>
                        <label class="flabel">Target Agent <span class="req">*</span></label>
                        <AppListbox
                          v-model="manualBan.agentId"
                          :options="agentListboxOptions"
                          placeholder="Select an agent"
                        />
                      </div>

                      <!-- IP Address or CIDR Input -->
                      <div>
                        <label class="flabel">IP Address or CIDR Subnet <span class="req">*</span></label>
                        <input
                          id="ip-address"
                          ref="ipAddressInput"
                          v-model="manualBan.ipAddress"
                          type="text"
                          required
                          @input="validateIPOrCIDR"
                          placeholder="e.g., 192.168.1.100 or 192.168.1.0/24"
                          :class="['inp', 'mono', ipValidationError ? 'inp-err' : '']"
                        />
                        <div v-if="ipValidationError" class="fhint fhint-err">{{ ipValidationError }}</div>
                        <div v-else-if="manualBan.ipAddress" class="fhint"><span class="teal">Valid {{ isCIDR ? 'CIDR subnet' : 'IP address' }}</span></div>
                        <div v-else class="fhint">Enter a single IP (e.g., 192.168.1.100) or CIDR subnet (e.g., 192.168.1.0/24)</div>
                      </div>

                      <!-- Duration Selector -->
                      <div>
                        <label class="flabel">Ban Duration</label>
                        <AppListbox
                          v-model="manualBan.duration"
                          :options="durationListboxOptions"
                          placeholder="Select duration"
                        />
                      </div>

                      <!-- Reason Textarea -->
                      <div>
                        <label class="flabel">Reason (Optional)</label>
                        <textarea
                          id="reason"
                          v-model="manualBan.reason"
                          rows="3"
                          placeholder="e.g., Malicious activity detected, policy violation..."
                          class="inp"
                          style="resize:vertical"
                        ></textarea>
                      </div>
                    </div>
                  </div>

                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button
                        type="button"
                        ref="cancelButtonRef"
                        @click="showAddBanModal = false"
                        class="btn btn-ghost"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        ref="submitButton"
                        :disabled="isSubmitting"
                        class="btn btn-danger"
                      >
                        <ShieldCheckIcon v-if="!isSubmitting" class="h-4 w-4" />
                        <svg v-else class="animate-spin h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        {{ isSubmitting ? 'Adding…' : 'Add Ban' }}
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

    <!-- Delete Confirmation Modal -->
    <TransitionRoot :show="showDeleteConfirmModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showDeleteConfirmModal = false">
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
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi"><ExclamationTriangleIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> CONFIRM DELETE <span class="br">]</span></span>
                    <DialogTitle as="h3">Delete Manual Ban</DialogTitle>
                    <p class="sub">
                      Are you sure you want to delete the ban for
                      <b>{{ formatIP(banToDelete?.cidr_range || banToDelete?.ip_address) }}</b>?
                      This action cannot be undone. The IP/subnet will be immediately unblocked on the agent.
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDeleteConfirmModal = false; banToDelete = null">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      type="button"
                      class="btn btn-ghost"
                      @click="showDeleteConfirmModal = false; banToDelete = null"
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      class="btn btn-danger"
                      @click="confirmDeleteBan"
                    >
                      Delete Ban
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />

    <!-- Suricata Alert Detail Modal -->
    <SuricataAlertDetailModal
      v-if="selectedSuricataAlert"
      :alert="selectedSuricataAlert"
      :banned-ips="decisions"
      @close="selectedSuricataAlert = null"
      @ban="handleBanFromAlert"
    />
  </div>

</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useWebSocket } from '@/composables/useWebSocket'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  BellIcon,
  ServerIcon,
  ArrowPathIcon,
  PlusIcon,
  XMarkIcon,
  ClockIcon,
  CheckIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  TrashIcon,
  ShieldExclamationIcon,
  ChartBarIcon,
  ChartPieIcon,
  CheckCircleIcon,
  GlobeAltIcon,
  ClipboardDocumentListIcon,
  CheckBadgeIcon,
  ExclamationCircleIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItem, MenuItems, Popover, PopoverButton, PopoverPanel } from '@headlessui/vue'
import { apiRequest } from '@/config/api'
import { formatIP } from '@/utils/ipFormat.js'
import CrowdSecHistoryChart from '@/components/charts/CrowdSecHistoryChart.vue'
import CategoryMiniChart from '@/components/charts/CategoryMiniChart.vue'
import GeoMap from '@/components/charts/GeoMap.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import SuricataAlertCard from '@/components/security/SuricataAlertCard.vue'
import SuricataAlertDetailModal from '@/components/security/SuricataAlertDetailModal.vue'
import ThreatCategoryBadge from '@/components/security/ThreatCategoryBadge.vue'
import ThreatIntelSummary from '@/components/security/ThreatIntelSummary.vue'
import ThreatIntelPopover from '@/components/security/ThreatIntelPopover.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import { useToast } from '@/composables/useToast'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import { useThreatIntel } from '@/composables/useThreatIntel'
import { useGeolocation } from '@/composables/useGeolocation'
import { useAlertLoader } from '@/composables/useAlertLoader'
import { useChartThemeStore } from '@/stores/chartTheme'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const router = useRouter()
const route = useRoute()
const { showToast } = useToast()

// Chart theme store for dynamic colors
const chartThemeStore = useChartThemeStore()

// Semantic colors for security charts (theme-aware)
const chartColors = computed(() => ({
  totalBans: chartThemeStore.getSemanticColor('secondary'),
  activeBans: chartThemeStore.getSemanticColor('secondary'),
  suricataBans: chartThemeStore.getSemanticColor('warning'),
  reconnaissance: chartThemeStore.getSemanticColor('info'),
  unauthorizedAccess: chartThemeStore.getSemanticColor('warning'),
  executionExploitation: chartThemeStore.getSemanticColor('error'),
  commandControl: chartThemeStore.getSemanticColor('error'),
  exfiltrationImpact: chartThemeStore.getSemanticColor('error'),
  policyReputation: chartThemeStore.getSemanticColor('primary')
}))

// Threat Intelligence integration for bulk preloading
const { preloadBanListIPs, threatIntelConfigured } = useThreatIntel()

// Geolocation integration
const {
  geolocationAvailable,
  checkGeolocationStatus,
  batchLookupIPs
} = useGeolocation()

const geoLookupResults = ref(new Map())

// Web Worker for background alert loading
const {
  isLoading: workerLoading,
  suricataAlerts: workerSuricataAlerts,
  loadSuricataAlertsForAgents
} = useAlertLoader()

// Tooltip state
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

const isLoading = ref(true)
const isRefreshing = ref(false)

// Global agent filter (agent_id based)
const selectedAgentId = ref('')
const filteredAgents = computed(() => {
  if (!selectedAgentId.value) return agents.value
  return agents.value.filter(a => a.id === selectedAgentId.value)
})
const isLoadingHistory = ref(false)
const isSubmitting = ref(false)
const showAddBanModal = ref(false)
const showDeleteConfirmModal = ref(false)
const banToDelete = ref(null)

const alerts = ref([])
const agents = ref([])
// Alphabetical (case-insensitive) agent list for the agent dropdowns.
const sortedAgents = computed(() =>
  [...(agents.value ?? [])].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true }))
)
const decisions = ref([])
const historyData = ref([])
const suricataHistoryData = ref([])
const selectedTimeRange = ref('1d')
const selectedDataSource = ref('consolidated')

// Active tab (URL-synced via child route path)
const validSecTabs = ['metrics', 'bans', 'intrusion', 'analytics', 'audit', 'geo']
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return validSecTabs.includes(segment) ? segment : 'metrics'
}
const activeTab = ref(getTabFromPath())

watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

watch(activeTab, (newTab) => {
  const targetPath = `/security/${newTab}`
  if (route.path !== targetPath) router.replace(targetPath)
  // Auto-run audit when switching to audit tab
  if (newTab === 'audit' && !auditRunning.value && auditData.value.lastRun === null) {
    runSecurityAudit()
  }
  // The periodic refresh skips the Metrics panels while the tab is hidden (they
  // cost one request per agent), so bring them current as it opens instead of
  // showing whatever was on screen when the user last left.
  if (newTab === 'metrics') loadMetricsExtras()
})

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1W' },
  { label: '1M', value: '1M' },
  { label: '1Y', value: '1Y' }
]

// Time filter state for Intrusion tab (Bans tab shows all active bans without time filter)
const selectedTimeRangeIntrusion = ref('1h')

// Time filter for the Metrics tab's reworked panels (same 1H..1Y control as the
// Intrusion tab). Default 24h; the choice persists across sessions in localStorage.
const METRICS_RANGE_KEY = 'privycs:security-metrics-range'
const metricsRangeValues = ['1h', '1d', '1W', '1M', '1Y']
const storedMetricsRange = (() => {
  try { return localStorage.getItem(METRICS_RANGE_KEY) } catch { return null }
})()
const selectedTimeRangeMetrics = ref(
  metricsRangeValues.includes(storedMetricsRange) ? storedMetricsRange : '1d'
)
const metricsWindowHours = computed(() => (
  { '1h': 1, '1d': 24, '1W': 168, '1M': 720, '1Y': 8760 }[selectedTimeRangeMetrics.value] || 24
))
const metricsRangeLabel = computed(() => (
  { '1h': 'last hour', '1d': 'last 24h', '1W': 'last 7d', '1M': 'last 30d', '1Y': 'last year' }[selectedTimeRangeMetrics.value] || 'last 24h'
))
// The Suricata statistics API takes its own token set, so the picker's value is
// translated rather than passed through. Without this the Total Alerts KPI asked
// for no window at all and reported the lifetime count -- millions next to a
// chart showing the selected day, on the same tab and under the same heading.
const suricataTimeRange = computed(() => (
  { '1h': '1h', '1d': '24h', '1W': '7d', '1M': '30d', '1Y': '1y' }[selectedTimeRangeMetrics.value] || '24h'
))

// Pagination state for Intrusion tab
const currentPage = ref(1)
const pageSize = ref(25) // Show 25 alerts per page
const totalAlerts = ref(0)

// Computed total pages
const totalPages = computed(() => {
  return Math.ceil(totalAlerts.value / pageSize.value)
})

// Pagination functions
const goToPage = (page) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

const nextPage = () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
  }
}

const previousPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
  }
}

const stats = ref({
  totalAgents: 0,
  totalBans: 0,
  recentAlerts: 0,
  blockedIPs: 0,
  ipv4Count: 0,
  ipv6Count: 0,
  ipv4BanCount: 0,
  ipv6BanCount: 0
})

const topScenarios = ref([])

// Suricata/Intrusion Detection System data
const suricataStats = ref({
  alerts_critical: 0,
  alerts_high: 0,
  alerts_medium: 0,
  alerts_low: 0,
  total_alerts: 0
})

const suricataAlerts = ref([])
const selectedSuricataAlert = ref(null)

// Severity filter for Intrusion tab - default: only critical and high
const DEFAULT_SEVERITIES = ['critical', 'high']
const selectedSeverities = ref([...DEFAULT_SEVERITIES])

// The severity KPIs drive the same selectedSeverities as the legend chips, but a
// card owns its severity exclusively while a chip toggles one in or out. The
// composable works on a single-valued ref, so this lens maps the array onto the
// one severity a card can be active for ('' = no single severity owns the
// selection). Toggling a card off restores DEFAULT_SEVERITIES rather than every
// severity: the feed must never end up showing MORE than the view loaded with,
// and the default is otherwise unreachable from the cards. The chips stay the way
// to widen the selection to medium/low.
const severityCardFilter = computed({
  get: () => (selectedSeverities.value.length === 1 ? selectedSeverities.value[0] : ''),
  set: (severity: string) => {
    selectedSeverities.value = severity ? [severity] : [...DEFAULT_SEVERITIES]
  }
})

const { statCard } = useStatCardFilter(severityCardFilter, { onChange: () => { currentPage.value = 1 } })

// Top Categories data
const selectedCategorySource = ref('consolidated')
const topCategories = ref([])
const isLoadingCategories = ref(false)

// ---- Metrics-tab rework (attack composition + pressure trend + engine health) ----
// All three read data the fleet already collects; none of it is the static
// community blocklist, which is why they surface the small-but-real local signal
// the old blocklist-dominated donut buried.
const attackComposition = ref([])   // [{ label, domain, count, severity }] top scenarios/categories
const attackTrend = ref([])         // [{ date, crowdsec, suricata }] local decisions per day
const agentHealth = ref([])         // [{ agentId, alerts, okRate, dropped, csMem, csCpu, running }]
const metricsExtrasLoading = ref(false)

// Filtered Suricata alerts based on selected severities (time range handled by backend API)
const filteredSuricataAlerts = computed(() => {
  return suricataAlerts.value.filter(alert => {
    // Agent filter
    if (selectedAgentId.value && alert.agent_id !== selectedAgentId.value) {
      return false
    }
    // Severity filter
    if (selectedSeverities.value.length > 0) {
      const severity = alert.severity?.toLowerCase() || 'unknown'
      if (!selectedSeverities.value.includes(severity)) {
        return false
      }
    }
    return true
  })
})

// Display alerts with pagination
const displaySuricataAlerts = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  const paginatedAlerts = filteredSuricataAlerts.value.slice(start, end)

  // Update total count for pagination
  totalAlerts.value = filteredSuricataAlerts.value.length

  return paginatedAlerts
})

// Calculate Statistics Cards from filtered alerts (client-side, respects time filter)
const computedSuricataStats = computed(() => {
  const stats = {
    alerts_critical: 0,
    alerts_high: 0,
    alerts_medium: 0,
    alerts_low: 0,
    total_alerts: 0
  }

  // Count alerts by severity from filtered alerts (respects agent filter)
  filteredSuricataAlerts.value.forEach(alert => {
    const severity = alert.severity?.toLowerCase() || 'unknown'
    if (severity === 'critical') stats.alerts_critical++
    else if (severity === 'high') stats.alerts_high++
    else if (severity === 'medium') stats.alerts_medium++
    else if (severity === 'low') stats.alerts_low++
  })

  stats.total_alerts = stats.alerts_critical + stats.alerts_high + stats.alerts_medium + stats.alerts_low

  return stats
})

// Sorting state for ban tables
const manualBansSortColumn = ref<string | null>(null)
const manualBansSortOrder = ref<'asc' | 'desc' | null>(null)
const crowdsecBansSortColumn = ref<string | null>(null)
const crowdsecBansSortOrder = ref<'asc' | 'desc' | null>(null)

// Pagination state for ban tables
const manualBansPage = ref(1)
const manualBansPerPage = ref(10)
const crowdsecBansPage = ref(1)
const crowdsecBansPerPage = ref(10)

const manualBan = ref({
  ipAddress: '',
  duration: '24h',
  reason: '',
  agentId: ''
})

// IP/CIDR validation state
const ipValidationError = ref('')
const isCIDR = ref(false)
const cancelButtonRef = ref(null)

// Validate IP or CIDR notation
const validateIPOrCIDR = () => {
  const input = manualBan.value.ipAddress.trim()

  if (!input) {
    ipValidationError.value = ''
    isCIDR.value = false
    return
  }

  // Check for CIDR notation
  if (input.includes('/')) {
    const parts = input.split('/')
    if (parts.length !== 2) {
      ipValidationError.value = 'Invalid CIDR format. Use IP/prefix (e.g., 192.168.1.0/24)'
      isCIDR.value = false
      return
    }

    const [ip, prefix] = parts

    // Validate IP part
    if (!isValidIP(ip)) {
      ipValidationError.value = 'Invalid IP address in CIDR notation'
      isCIDR.value = false
      return
    }

    // Validate prefix
    const prefixNum = parseInt(prefix, 10)
    const isIPv4 = ip.includes('.')
    const maxPrefix = isIPv4 ? 32 : 128

    if (isNaN(prefixNum) || prefixNum < 0 || prefixNum > maxPrefix) {
      ipValidationError.value = `Invalid CIDR prefix. Must be 0-${maxPrefix} for ${isIPv4 ? 'IPv4' : 'IPv6'}`
      isCIDR.value = false
      return
    }

    ipValidationError.value = ''
    isCIDR.value = true
  } else {
    // Validate as single IP
    if (!isValidIP(input)) {
      ipValidationError.value = 'Invalid IP address format'
      isCIDR.value = false
      return
    }

    ipValidationError.value = ''
    isCIDR.value = false
  }
}

// Helper function to validate IP address
const isValidIP = (ip) => {
  // IPv4 pattern
  const ipv4Pattern = /^(\d{1,3}\.){3}\d{1,3}$/
  // IPv6 pattern (simplified)
  const ipv6Pattern = /^([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$|^::$|^::1$/

  if (ipv4Pattern.test(ip)) {
    // Validate IPv4 octets
    const octets = ip.split('.')
    return octets.every(octet => {
      const num = parseInt(octet, 10)
      return num >= 0 && num <= 255
    })
  }

  return ipv6Pattern.test(ip)
}

// Duration options for ban selection
const durationOptions = [
  { value: '1h', label: '1 Hour', icon: ClockIcon },
  { value: '4h', label: '4 Hours', icon: ClockIcon },
  { value: '24h', label: '24 Hours', icon: ClockIcon },
  { value: '168h', label: '7 Days', icon: ClockIcon },
  { value: '720h', label: '30 Days', icon: ClockIcon },
  { value: '0', label: 'Permanent', icon: ShieldCheckIcon }
]

const selectedDurationOption = computed(() => {
  return durationOptions.find(opt => opt.value === manualBan.value.duration) || durationOptions[2]
})

// AppListbox option lists (settings-kit console design)
const agentListboxOptions = computed(() =>
  sortedAgents.value.map(agent => ({ value: agent.id, label: agent.id }))
)
const durationListboxOptions = computed(() =>
  durationOptions.map(opt => ({ value: opt.value, label: opt.label }))
)

// Security tabs with conditional Geo tab
const securityTabs = computed(() => {
  const tabs = [
    { id: 'metrics', name: 'Metrics', icon: ChartBarIcon },
    { id: 'bans', name: 'Bans', icon: ShieldExclamationIcon },
    { id: 'intrusion', name: 'Intrusion', icon: ExclamationTriangleIcon },
    { id: 'analytics', name: 'Analytics', icon: ChartPieIcon },
    { id: 'audit', name: 'Audit', icon: ClipboardDocumentListIcon }
  ]

  // Only show Geo tab if geolocation database is installed
  if (geolocationAvailable.value) {
    tabs.push({ id: 'geo', name: 'Geo', icon: GlobeAltIcon })
  }

  return tabs
})

// Protection Overview (Metrics tab) — donut + breakdown bars from live block/ban
// counts. Pure presentation of existing stats; no fabricated values.
// Analytics threat-category mini-charts (drives the 6 mini-cards per data source)
const securityCategories = [
  { field: 'reconnaissance', title: 'Reconnaissance', colorKey: 'reconnaissance' },
  { field: 'unauthorized_access', title: 'Unauthorized Access', colorKey: 'unauthorizedAccess' },
  { field: 'execution_exploitation', title: 'Execution & Exploitation', colorKey: 'executionExploitation' },
  { field: 'command_control', title: 'Command & Control', colorKey: 'commandControl' },
  { field: 'exfiltration_impact', title: 'Exfiltration & Impact', colorKey: 'exfiltrationImpact' },
  { field: 'policy_reputation', title: 'Policy & Reputation', colorKey: 'policyReputation' },
]

// (The old blocklist-vs-banlist donut `protectionOverview` was removed in the
// Metrics-tab rework: it normalised the static community blocklist against local
// bans in one chart, so the ~99% blocklist buried everything. Replaced by the
// Threat Activity + Detection Health panels above.)

// Filter decisions to show only manual bans (created via frontend)
// Helper: Calculate time range in milliseconds
const getTimeRangeMs = (range: string): number => {
  const ranges = {
    '1h': 60 * 60 * 1000,
    '1d': 24 * 60 * 60 * 1000,
    '1w': 7 * 24 * 60 * 60 * 1000,
    '1m': 30 * 24 * 60 * 60 * 1000,
    '1y': 365 * 24 * 60 * 60 * 1000
  }
  return ranges[range] || ranges['1d']
}

// Helper: Map frontend time range values to backend API values
// Backend API expects: 1h, 24h, 7d, 30d
// Frontend uses: 1h, 1d, 1W, 1M, 1Y
const mapTimeRangeToAPI = (range: string): string => {
  const mapping = {
    '1h': '1h',
    '1d': '24h',
    '1W': '7d',
    '1M': '30d',
    '1Y': '30d'  // Backend max is 30d for Suricata alerts
  }
  return mapping[range] || '24h'
}

const manualBans = computed(() => {
  // Manual bans are ALWAYS shown regardless of time filter
  // Only 'manual' origin represents bans created via frontend or CLI by admins
  // 'cscli' is used by automated systems (Suricata, CrowdSec) and should not appear here
  return decisions.value.filter(d => {
    // Only include 'manual' origin - truly manual bans created by administrators
    if (d.origin !== 'manual') {
      return false
    }

    // No time filter for manual bans - show all manual bans
    return true
  })
})

// Filter decisions to show only automatic bans (CrowdSec, Suricata, CAPI, etc.)
// NOTE: No time filter applied - we want to see ALL active bans regardless of when they were created
const crowdsecBans = computed(() => {
  const now = new Date()

  return decisions.value.filter(d => {
    // Filter out manual bans - only show automatic bans from security systems
    if (d.origin === 'manual') {
      return false
    }

    // Apply agent filter
    if (selectedAgentId.value && d.agent_id !== selectedAgentId.value) {
      return false
    }

    // Only show active bans (not expired)
    if (d.is_active === false) {
      return false
    }

    // If expires_at exists, check if it's in the future
    if (d.expires_at) {
      const expiresAt = new Date(d.expires_at)
      if (expiresAt <= now) {
        return false
      }
    }

    return true
  })
})

// Helper function to convert IP address to numeric value for proper sorting
const ipToNumber = (ip) => {
  if (!ip) return 0
  // Remove CIDR notation if present (e.g., "192.168.1.1/24" -> "192.168.1.1")
  const cleanIp = ip.split('/')[0]
  const parts = cleanIp.split('.')
  if (parts.length !== 4) return 0
  // Convert IPv4 to single number: a.b.c.d -> (a*256³ + b*256² + c*256 + d)
  return parts.reduce((acc, octet, index) => {
    return acc + (parseInt(octet) || 0) * Math.pow(256, 3 - index)
  }, 0)
}

// Sorted manual bans (3-state sorting: asc → desc → none)
const sortedManualBans = computed(() => {
  if (!manualBansSortColumn.value || !manualBansSortOrder.value) {
    return manualBans.value
  }

  const sorted = [...manualBans.value].sort((a, b) => {
    const column = manualBansSortColumn.value
    let aValue = a[column]
    let bValue = b[column]

    // Handle null/undefined values
    if (aValue === null || aValue === undefined) aValue = ''
    if (bValue === null || bValue === undefined) bValue = ''

    // Special handling for different column types
    if (column === 'ip_address') {
      // Numeric IP sorting
      aValue = ipToNumber(aValue)
      bValue = ipToNumber(bValue)
    } else if (column === 'expires_at') {
      // Sort by timestamp (null = Permanent = far future)
      if (!aValue) return manualBansSortOrder.value === 'asc' ? 1 : -1
      if (!bValue) return manualBansSortOrder.value === 'asc' ? -1 : 1
      aValue = new Date(aValue).getTime()
      bValue = new Date(bValue).getTime()
    } else {
      // String comparison for other columns
      aValue = String(aValue).toLowerCase()
      bValue = String(bValue).toLowerCase()
    }

    if (aValue < bValue) return manualBansSortOrder.value === 'asc' ? -1 : 1
    if (aValue > bValue) return manualBansSortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return sorted
})

// Paginated manual bans
const paginatedManualBans = computed(() => {
  const start = (manualBansPage.value - 1) * manualBansPerPage.value
  const end = start + manualBansPerPage.value
  return sortedManualBans.value.slice(start, end)
})

const manualBansTotalPages = computed(() => {
  return Math.ceil(sortedManualBans.value.length / manualBansPerPage.value)
})

// Sorted CrowdSec bans (3-state sorting: asc → desc → none)
const sortedCrowdsecBans = computed(() => {
  if (!crowdsecBansSortColumn.value || !crowdsecBansSortOrder.value) {
    return crowdsecBans.value
  }

  const sorted = [...crowdsecBans.value].sort((a, b) => {
    const column = crowdsecBansSortColumn.value
    let aValue = a[column]
    let bValue = b[column]

    // Handle null/undefined values
    if (aValue === null || aValue === undefined) aValue = ''
    if (bValue === null || bValue === undefined) bValue = ''

    // Special handling for different column types
    if (column === 'ip_address') {
      // Numeric IP sorting
      aValue = ipToNumber(aValue)
      bValue = ipToNumber(bValue)
    } else if (column === 'expires_at') {
      // Sort by timestamp (null = Permanent = far future)
      if (!aValue) return crowdsecBansSortOrder.value === 'asc' ? 1 : -1
      if (!bValue) return crowdsecBansSortOrder.value === 'asc' ? -1 : 1
      aValue = new Date(aValue).getTime()
      bValue = new Date(bValue).getTime()
    } else {
      // String comparison for other columns
      aValue = String(aValue).toLowerCase()
      bValue = String(bValue).toLowerCase()
    }

    if (aValue < bValue) return crowdsecBansSortOrder.value === 'asc' ? -1 : 1
    if (aValue > bValue) return crowdsecBansSortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return sorted
})

// Paginated CrowdSec bans
const paginatedCrowdsecBans = computed(() => {
  const start = (crowdsecBansPage.value - 1) * crowdsecBansPerPage.value
  const end = start + crowdsecBansPerPage.value
  return sortedCrowdsecBans.value.slice(start, end)
})

const crowdsecBansTotalPages = computed(() => {
  return Math.ceil(sortedCrowdsecBans.value.length / crowdsecBansPerPage.value)
})

// Geolocation helper functions
const getGeoData = (ip) => {
  if (!ip || !geolocationAvailable.value) return null
  return geoLookupResults.value.get(ip) || null
}

const performGeoLookups = async () => {
  if (!geolocationAvailable.value) return

  // Collect IPs from both decisions and Suricata alerts
  const decisionIps = decisions.value.map(d => d.ip_address).filter(Boolean)
  const suricataIps = suricataAlerts.value.map(a => a.src_ip).filter(Boolean)
  const ips = [...new Set([...decisionIps, ...suricataIps])]

  if (ips.length === 0) return

  try {
    const results = await batchLookupIPs(ips)
    geoLookupResults.value = results
  } catch (error) {
    console.error('[SecurityView] Failed to perform geolocation lookups:', error)
  }
}

// Tooltip handlers
const showTooltip = (event, ip) => {
  const geoData = getGeoData(ip)
  if (!geoData) return

  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

// Load all security data
// Load ONLY quick aggregated stats (fast DB queries) - no alerts/decisions
const loadQuickStats = async () => {
  try {
    // Load agents/servers (only reload if not already loaded -- filter change doesn't need to reload agents)
    if (agents.value.length === 0) {
      const serversData = await apiRequest('/api/servers')
      agents.value = serversData || []
    }
    stats.value.totalAgents = filteredAgents.value.length

    // Reset stats before re-aggregation
    stats.value.totalBans = 0
    stats.value.blockedIPs = 0
    stats.value.ipv4Count = 0
    stats.value.ipv6Count = 0
    stats.value.ipv4BanCount = 0
    stats.value.ipv6BanCount = 0
    stats.value.recentAlerts = 0

    // Use lightweight COUNT APIs for instant metrics display
    let totalBans = 0
    let totalBlockedIPs = 0
    let totalIPv4 = 0
    let totalIPv6 = 0
    let totalSuricataAlerts = 0

    const statsPromises = filteredAgents.value.map(async (agent) => {
      try {
        // Parallel COUNT-only queries (ultra-fast <50ms each)
        const [crowdsecStats, decisionsStats, suricataStats] = await Promise.all([
          apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/statistics`),
          apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/decision-statistics`),
          apiRequest(`/api/v1/admin/suricata/alert-statistics?agent_id=${agent.id}&time_range=${suricataTimeRange.value}`)
        ])
        return { agent, crowdsecStats, decisionsStats, suricataStats }
      } catch (error) {
        console.error(`Failed to load stats for agent ${agent.id}:`, error)
        return { agent, crowdsecStats: null, decisionsStats: null, suricataStats: null }
      }
    })

    const statsResults = await Promise.all(statsPromises)

    statsResults.forEach(({ agent, crowdsecStats, decisionsStats, suricataStats }) => {
      // CrowdSec statistics (legacy API for service status)
      if (crowdsecStats?.success && crowdsecStats.statistics) {
        totalIPv4 += crowdsecStats.statistics.ipset_size_v4 || 0
        totalIPv6 += crowdsecStats.statistics.ipset_size_v6 || 0
        totalBlockedIPs += (crowdsecStats.statistics.ipset_size_v4 || 0) + (crowdsecStats.statistics.ipset_size_v6 || 0)

        agent.blocked_ips = (crowdsecStats.statistics.ipset_size_v4 || 0) + (crowdsecStats.statistics.ipset_size_v6 || 0)
        agent.crowdsec_running = crowdsecStats.statistics.service_running || false
      }

      // Decision statistics (COUNT API - fast and accurate)
      if (decisionsStats?.success && decisionsStats.statistics) {
        totalBans += decisionsStats.statistics.active_count || 0
        agent.active_bans = decisionsStats.statistics.active_count || 0
      }

      // Suricata statistics (COUNT API - instant).
      // NOTE: this endpoint answers { statistics, status:"success" } -- it has NO
      // `success` boolean like the CrowdSec endpoints do. Gating on `?.success`
      // therefore skipped EVERY agent, so Total Alerts was always 0 (most glaring
      // on the busiest agent, where a huge count was expected). Gate on the
      // presence of `statistics` instead, which both response shapes satisfy.
      if (suricataStats?.statistics) {
        totalSuricataAlerts += suricataStats.statistics.total_count || 0

        // Store stats for later use
        suricataStats.value = {
          total_alerts: suricataStats.statistics.total_count || 0,
          alerts_critical: suricataStats.statistics.critical_count || 0,
          alerts_high: suricataStats.statistics.high_count || 0,
          alerts_medium: suricataStats.statistics.medium_count || 0,
          alerts_low: suricataStats.statistics.low_count || 0
        }
      }
    })

    stats.value.totalBans = totalBans
    stats.value.blockedIPs = totalBlockedIPs
    stats.value.ipv4Count = totalIPv4
    stats.value.ipv6Count = totalIPv6
    stats.value.recentAlerts = totalSuricataAlerts // Use accurate count from COUNT API
  } catch (error) {
    console.error('Failed to load quick stats:', error)
  }
}

// ---- Metrics-tab rework loaders --------------------------------------------

// severity ordering + colour for the attack-composition bars
const metricSeverityColor = (sev) => ({
  critical: 'var(--danger-fg)', high: 'rgb(var(--color-error-400))', medium: 'var(--warn-fg)', low: 'var(--teal)',
}[String(sev || '').toLowerCase()] || 'var(--teal)')

// Attack composition: what categories/scenarios are actually hitting us, merged
// across the filtered agents. Uses the taxonomy endpoint (already categorised,
// severity-tagged) and deliberately never includes the community blocklist.
const loadAttackComposition = async () => {
  const merged = new Map()
  await Promise.all(filteredAgents.value.map(async (agent) => {
    try {
      const r = await apiRequest(`/api/v1/admin/agent/${agent.id}/taxonomy/top-categories?source=consolidated&hours=${metricsWindowHours.value}`)
      for (const c of (r?.categories || [])) {
        const key = c.category_name || c.category_id || 'Unknown'
        const cur = merged.get(key) || { label: key, domain: c.domain || '', count: 0, severity: c.severity }
        cur.count += Number(c.count) || 0
        merged.set(key, cur)
      }
    } catch { /* per-agent best effort */ }
  }))
  attackComposition.value = [...merged.values()].sort((a, b) => b.count - a.count).slice(0, 8)
}

// Attack pressure: local ban DECISIONS over the selected window, split by engine
// (crowdsec vs suricata) across the filtered agents. Excludes the static blocklist
// by design. Bucket granularity follows the window -- hourly for <=48h, daily
// beyond -- so the bars stay legible whether the range is 1H or 1Y.
const loadAttackTrend = async () => {
  const hours = metricsWindowHours.value
  const hourly = hours <= 48
  const interval = hourly ? 'hour' : 'day'
  const to = new Date()
  const from = new Date(to.getTime() - hours * 3600 * 1000)
  const byBucket = new Map() // key -> { key, label, crowdsec, suricata }
  await Promise.all(filteredAgents.value.map(async (agent) => {
    try {
      const url = `/api/v1/security-metrics/ban-statistics/${agent.id}`
        + `?from=${from.toISOString()}&to=${to.toISOString()}&interval=${interval}`
      const r = await apiRequest(url)
      for (const p of (r?.statistics || [])) {
        const ts = String(p.timestamp || '')
        if (!ts) continue
        // hourly -> key by YYYY-MM-DDTHH (label HH:00); daily -> YYYY-MM-DD (label MM-DD)
        const key = hourly ? ts.slice(0, 13) : ts.slice(0, 10)
        const label = hourly ? ts.slice(11, 13) + 'h' : ts.slice(5, 10)
        const cur = byBucket.get(key) || { key, label, crowdsec: 0, suricata: 0 }
        if (p.source === 'suricata') cur.suricata += Number(p.ban_count) || 0
        else cur.crowdsec += Number(p.ban_count) || 0
        byBucket.set(key, cur)
      }
    } catch { /* per-agent best effort */ }
  }))
  attackTrend.value = [...byBucket.values()].sort((a, b) => a.key.localeCompare(b.key))
}

// Detection health: per agent, the signal the old tab never showed -- how much
// each engine is seeing, whether it is dropping events (= blind spots), and what
// the security stack costs in memory/CPU.
const loadAgentHealth = async () => {
  const rows = await Promise.all(filteredAgents.value.map(async (agent) => {
    const row = { agentId: agent.id, alerts: 0, okRate: null, dropped: 0, csMem: null, csCpu: null, running: agent.crowdsec_running }
    try {
      const [sur, cs] = await Promise.all([
        apiRequest(`/api/v1/security-metrics/latest/${agent.id}?source=suricata`).catch(() => null),
        apiRequest(`/api/v1/security-metrics/latest/${agent.id}?source=crowdsec`).catch(() => null),
      ])
      if (sur) {
        row.alerts = Number(sur.alerts_generated) || 0
        row.okRate = sur.processing_success_rate != null ? Number(sur.processing_success_rate) : null
        row.dropped = Number(sur.events_processed_failed) || 0
      }
      if (cs) {
        row.csMem = cs.memory_usage_mb != null ? Number(cs.memory_usage_mb) : null
        row.csCpu = cs.cpu_usage_percent != null ? Number(cs.cpu_usage_percent) : null
      }
    } catch { /* best effort */ }
    return row
  }))
  agentHealth.value = rows.sort((a, b) => b.alerts - a.alerts)
}

// Orchestrator for the Metrics tab's three reworked panels.
const loadMetricsExtras = async () => {
  if (!filteredAgents.value || filteredAgents.value.length === 0) {
    attackComposition.value = []; attackTrend.value = []; agentHealth.value = []
    return
  }
  metricsExtrasLoading.value = true
  try {
    await Promise.all([loadAttackComposition(), loadAttackTrend(), loadAgentHealth()])
  } finally {
    metricsExtrasLoading.value = false
  }
}

// Derived view helpers for the panels (kept out of the template for clarity).
const attackCompositionMax = computed(() =>
  Math.max(1, ...attackComposition.value.map(c => c.count)))
const attackTrendMax = computed(() =>
  Math.max(1, ...attackTrend.value.map(d => d.crowdsec + d.suricata)))
const agentHealthMaxAlerts = computed(() =>
  Math.max(1, ...agentHealth.value.map(a => a.alerts)))

// Severity mix of what's hitting us, over the selected window -- aggregated from
// attackComposition (each category carries a severity), so it stays consistent
// with the same data + time filter. This is the donut that finally makes sense:
// comparable severity segments instead of a static blocklist swamping everything.
const attackSeverityMix = computed(() => {
  const order = ['critical', 'high', 'medium', 'low']
  const colors = { critical: 'var(--danger-fg)', high: 'rgb(var(--color-error-400))', medium: 'var(--warn-fg)', low: 'var(--teal)' }
  const sums = {}
  for (const c of attackComposition.value) {
    const s = String(c.severity || '').toLowerCase()
    if (order.includes(s)) sums[s] = (sums[s] || 0) + (Number(c.count) || 0)
  }
  const total = order.reduce((a, s) => a + (sums[s] || 0), 0)
  let acc = 0
  const rows = order.filter(s => sums[s]).map(s => {
    const pct = total ? (sums[s] / total) * 100 : 0
    const seg = { severity: s, count: sums[s], pct, color: colors[s], from: acc, to: acc + pct }
    acc += pct
    return seg
  })
  const donut = rows.length
    ? `conic-gradient(${rows.map(r => `${r.color} ${r.from}% ${r.to}%`).join(', ')})`
    : 'var(--surface-2)'
  return { total, rows, donut }
})

// Category share of what's hitting us, over the selected window -- same
// attackComposition data as the "What's Attacking Us" bars, shown as a donut so
// the proportional split is readable at a glance. Distinct per-category colours.
// Ordered design palette: brand accents first (primary, secondary), then the
// other distinct families, and only shades as a last resort. info/proto-ipsec are
// near-duplicate blues of secondary, so they are skipped to keep slices distinct.
// All design tokens -- no ad-hoc hex.
const mxCategoryPalette = [
  'rgb(var(--color-primary-500))',        // primary accent (teal)
  'rgb(var(--color-secondary-500))',      // secondary accent (blue)
  'rgb(var(--color-success-500))',        // green
  'rgb(var(--color-warning-500))',        // amber
  'rgb(var(--color-error-500))',          // red
  'rgb(var(--color-proto-openvpn-500))',  // orange
  'rgb(var(--color-proto-generic-500))',  // slate
  // shades last
  'rgb(var(--color-primary-700))',        // deep teal
  'rgb(var(--color-secondary-700))',      // deep blue
  'rgb(var(--color-success-700))',        // deep green
]
const attackCategoryMix = computed(() => {
  const cats = attackComposition.value
  const total = cats.reduce((a, c) => a + (Number(c.count) || 0), 0)
  let acc = 0
  const rows = cats.map((c, i) => {
    const count = Number(c.count) || 0
    const pct = total ? (count / total) * 100 : 0
    const seg = { label: c.label, count, pct, color: mxCategoryPalette[i % mxCategoryPalette.length], from: acc, to: acc + pct }
    acc += pct
    return seg
  })
  const donut = rows.length
    ? `conic-gradient(${rows.map(r => `${r.color} ${r.from}% ${r.to}%`).join(', ')})`
    : 'var(--surface-2)'
  return { total, rows, donut }
})

// Pie-of-pie (donut-of-donut): both mixes are dominated by one slice, so the
// small-but-important shares (critical severity, data exfiltration) are invisible
// slivers. Excel's "pie of pie": the main donut keeps the big slices plus one
// aggregated "Other" wedge, and connector lines pull that wedge out into a second
// donut that explodes it into its components. Built in SVG so the wedge can be
// placed and connected precisely; colours are preserved across both rings.
const MX_POP = {
  main: { cx: 76, cy: 75, ro: 48, ri: 29 },
  sec: { cx: 222, cy: 75, ro: 36, ri: 21 },
  bigThresholdPct: 8, // slices at/above this stay individual in the main ring
}
const mxPolar = (cx, cy, r, deg) => {
  const a = (deg * Math.PI) / 180
  return [cx + r * Math.cos(a), cy + r * Math.sin(a)]
}
// Annular sector path (donut wedge) from a0 to a1 degrees (0deg = 3 o'clock, CW).
const mxSector = (cx, cy, ro, ri, a0, a1) => {
  const large = a1 - a0 > 180 ? 1 : 0
  const [xo0, yo0] = mxPolar(cx, cy, ro, a0)
  const [xo1, yo1] = mxPolar(cx, cy, ro, a1)
  const [xi1, yi1] = mxPolar(cx, cy, ri, a1)
  const [xi0, yi0] = mxPolar(cx, cy, ri, a0)
  return `M ${xo0} ${yo0} A ${ro} ${ro} 0 ${large} 1 ${xo1} ${yo1} L ${xi1} ${yi1} A ${ri} ${ri} 0 ${large} 0 ${xi0} ${yi0} Z`
}
const buildPieOfPie = (mix) => {
  const rows = mix.rows || []
  const total = mix.total || 0
  const M = MX_POP.main
  if (!total || !rows.length) return { mode: 'empty' }

  const big = rows.filter(r => r.pct >= MX_POP.bigThresholdPct)
  let tail = rows.filter(r => r.pct < MX_POP.bigThresholdPct)
  if (!big.length) { big.push(rows[0]); tail = rows.slice(1) }

  // Not enough tail to explode -> a single full donut ring.
  if (tail.length < 2) {
    let c = -90
    const mainArcs = rows.map(r => {
      const span = (r.count / total) * 360
      const seg = { d: mxSector(M.cx, M.cy, M.ro, M.ri, c, c + span), color: r.color }
      c += span
      return seg
    })
    return { mode: 'single', mainArcs }
  }

  const otherTotal = tail.reduce((a, r) => a + (Number(r.count) || 0), 0)
  const otherHalf = (otherTotal / total) * 180 // Other wedge is centred on 3 o'clock

  // Main ring: big slices fill clockwise from +otherHalf; the Other wedge sits on
  // the right, facing the secondary donut.
  const mainArcs = []
  let cursor = otherHalf
  for (const r of big) {
    const span = (r.count / total) * 360
    mainArcs.push({ d: mxSector(M.cx, M.cy, M.ro, M.ri, cursor, cursor + span), color: r.color })
    cursor += span
  }
  const otherArc = { d: mxSector(M.cx, M.cy, M.ro, M.ri, -otherHalf, otherHalf), color: 'var(--fg-3)' }

  // Secondary ring: the Other components, re-normalised, from the top clockwise.
  const S = MX_POP.sec
  const secArcs = []
  let sc = -90
  for (const r of tail) {
    const span = (r.count / otherTotal) * 360
    secArcs.push({ d: mxSector(S.cx, S.cy, S.ro, S.ri, sc, sc + span), color: r.color })
    sc += span
  }

  // Connector lines: the Other wedge's two edges -> secondary top & bottom.
  const [ex0, ey0] = mxPolar(M.cx, M.cy, M.ro, -otherHalf)
  const [ex1, ey1] = mxPolar(M.cx, M.cy, M.ro, otherHalf)
  const connectors = [
    { x1: ex0, y1: ey0, x2: S.cx, y2: S.cy - S.ro },
    { x1: ex1, y1: ey1, x2: S.cx, y2: S.cy + S.ro },
  ]
  return { mode: 'pop', mainArcs, otherArc, secArcs, connectors, otherTotal }
}
const severityPoP = computed(() => buildPieOfPie(attackSeverityMix.value))
const categoryPoP = computed(() => buildPieOfPie(attackCategoryMix.value))

// Compact overview donut above the "What's Attacking Us" bars. Coloured by
// severity to match the bars right below it (thin strokes between arcs keep
// same-severity slices distinguishable); centre shows the total.
const attackCompoDonut = computed(() => {
  const rows = attackComposition.value
  const total = rows.reduce((a, r) => a + (Number(r.count) || 0), 0)
  const geo = { cx: 60, cy: 60, ro: 54, ri: 34 }
  if (!total) return { ...geo, total: 0, arcs: [], solid: null }
  if (rows.length === 1) return { ...geo, total, arcs: [], solid: metricSeverityColor(rows[0].severity) }
  let c = -90
  const arcs = rows.map(r => {
    const span = ((Number(r.count) || 0) / total) * 360
    const seg = { d: mxSector(geo.cx, geo.cy, geo.ro, geo.ri, c, c + span), color: metricSeverityColor(r.severity) }
    c += span
    return seg
  })
  return { ...geo, total, arcs, solid: null }
})

// Load detailed data (alerts, decisions) - LAZY after quick stats
const loadDetailedSecurityData = async () => {
  try {
    // Reset before re-loading
    alerts.value = []
    decisions.value = []
    const allAlerts = []
    const allDecisions = []

    // Load decisions from ALL agents (manual bans must always be visible)
    // Load alerts only from filtered agents
    const detailDataPromises = agents.value.map(async (agent) => {
      try {
        const [alertsData, decisionsData] = await Promise.all([
          apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/alerts?limit=500`),
          apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/decisions?limit=500`)
        ])

        return { agent, alertsData, decisionsData }
      } catch (error) {
        console.error(`Failed to load detailed data for agent ${agent.id}:`, error)
        return { agent, alertsData: null, decisionsData: null }
      }
    })

    const detailResults = await Promise.all(detailDataPromises)

    const isFilteredAgent = (agentId) => {
      if (!selectedAgentId.value) return true
      return agentId === selectedAgentId.value
    }

    detailResults.forEach(({ agent, alertsData, decisionsData }) => {
      // Alerts only from filtered agent(s)
      if (isFilteredAgent(agent.id) && alertsData?.success && alertsData.alerts) {
        allAlerts.push(...alertsData.alerts)
      }

      if (decisionsData?.success && decisionsData.decisions) {
        agent.recent_alerts = decisionsData.decisions.length
        const agentDecisions = decisionsData.decisions.map(d => ({
          ...d,
          agent_id: agent.id
        }))
        allDecisions.push(...agentDecisions)
      }
    })

    // Sort and store
    allAlerts.sort((a, b) => new Date(b.created_at) - new Date(a.created_at))
    alerts.value = allAlerts

    allDecisions.sort((a, b) => {
      if (!a.expires_at) return 1
      if (!b.expires_at) return -1
      return new Date(a.expires_at) - new Date(b.expires_at)
    })
    decisions.value = allDecisions

    // Count active bans by IP version
    let ipv4Bans = 0
    let ipv6Bans = 0
    allDecisions.forEach(decision => {
      if (decision.is_active && decision.ip_address) {
        if (decision.ip_address.includes(':')) {
          ipv6Bans++
        } else if (decision.ip_address.includes('.')) {
          ipv4Bans++
        }
      }
    })

    stats.value.ipv4BanCount = ipv4Bans
    stats.value.ipv6BanCount = ipv6Bans

    // Calculate top scenarios
    calculateTopScenarios(allAlerts)

    // Perform geolocation lookups for all IPs
    await performGeoLookups()

    // Note: Threat intel data is loaded on-demand when clicking on an IP
    // Bulk preloading removed due to external API latency issues

    // Load top categories
    await loadTopCategories()
  } catch (error) {
    console.error('Failed to load detailed security data:', error)
  }
}

// Legacy function for compatibility - now calls quick + detailed
const loadSecurityData = async () => {
  await loadQuickStats()
  await loadDetailedSecurityData()
}

// Load Suricata/IDS data from all agents using Web Worker
const loadSuricataData = async () => {
  try {
    if (filteredAgents.value.length === 0) {
      console.error('[DEBUG] loadSuricataData: EXITING EARLY - No agents loaded!')
      return
    }

    // Reset stats
    suricataStats.value = {
      alerts_critical: 0,
      alerts_high: 0,
      alerts_medium: 0,
      alerts_low: 0,
      total_alerts: 0
    }

    // Auth rides the httpOnly auth-token cookie, sent automatically by the
    // worker's same-origin fetch via credentials:'include'; no bearer token needed.
    const apiUrl = import.meta.env.VITE_API_URL || window.location.origin

    // Use Web Worker for background loading (non-blocking)
    const apiTimeRange = mapTimeRangeToAPI(selectedTimeRangeIntrusion.value)
    await loadSuricataAlertsForAgents(filteredAgents.value, null, apiUrl, 0, apiTimeRange)

    // Web Worker populates workerSuricataAlerts - copy to local suricataAlerts
    // Add agent_name to each alert for display
    const enrichedAlerts = workerSuricataAlerts.value.map(alert => ({
      ...alert,
      agent_name: alert.agent_id
    }))

    // Sort alerts by timestamp (newest first)
    enrichedAlerts.sort((a, b) => {
      const aTime = new Date(a.timestamp || a.created_at || 0)
      const bTime = new Date(b.timestamp || b.created_at || 0)
      return bTime - aTime
    })

    // Store ALL alerts for client-side time filtering
    suricataAlerts.value = enrichedAlerts

    // NOTE: recentAlerts is deliberately NOT recomputed here. It is owned by
    // loadQuickStats' accurate COUNT API (stats.value.recentAlerts =
    // totalSuricataAlerts). Overwriting it with the LOADED array lengths here
    // clobbered that with a worker/limit/time-window-dependent number -- which
    // was 0 for the busiest agent (its full alert set is not loaded into the
    // table), making Total Alerts read 0 exactly where it should be highest.

    // Suricata alerts arrive asynchronously via the web worker -- after the
    // initial decision-only geolocation lookup. Re-run the lookup now that the
    // attacking IPs are known so that country flags show for ALL alert IPs, not
    // just those that also triggered a ban. batchLookupIPs caches, so this only
    // fetches the not-yet-resolved IPs.
    await performGeoLookups()

  } catch (error) {
    console.error('Failed to load Suricata data:', error)
  }
}

// Load Top Categories
const loadTopCategories = async () => {
  if (!filteredAgents.value || filteredAgents.value.length === 0) {
    return
  }

  isLoadingCategories.value = true
  try {
    // Use first filtered agent - API endpoint requires agent_id
    const agentId = filteredAgents.value[0].id
    const response = await apiRequest(
      `/api/v1/admin/agent/${agentId}/taxonomy/top-categories?source=${selectedCategorySource.value}`
    )

    if (response.success && response.categories) {
      topCategories.value = response.categories
    } else {
      topCategories.value = []
    }
  } catch (error) {
    console.error('Failed to load top categories:', error)
    topCategories.value = []
  } finally {
    isLoadingCategories.value = false
  }
}

// Calculate top attack scenarios
const calculateTopScenarios = (alertsList) => {
  // Calculate domain percentages based on current filter (consolidated, crowdsec, suricata) and time range
  const now = new Date()
  const timeRangeMs = getTimeRangeMs(selectedTimeRange.value)

  // Filter decisions based on agent, time range and data source
  const filteredDecisions = decisions.value.filter(d => {
    // Agent filter
    if (selectedAgentId.value && d.agent_id !== selectedAgentId.value) {
      return false
    }
    // Apply time filter
    if (d.created_at) {
      const createdAt = new Date(d.created_at)
      const timeDiff = now - createdAt
      if (timeDiff > timeRangeMs) {
        return false
      }
    }

    // Apply data source filter
    if (selectedDataSource.value === 'crowdsec') {
      return d.origin === 'crowdsec' || d.origin === 'capi' || d.origin === 'lists'
    } else if (selectedDataSource.value === 'suricata') {
      return d.origin === 'suricata'
    }
    // For consolidated, include all
    return true
  })

  // Count by domain (Backend uses UPPERCASE keys)
  const domainCounts = {
    'RECONNAISSANCE': 0,
    'UNAUTHORIZED ACCESS': 0,
    'EXECUTION & EXPLOITATION': 0,
    'COMMAND & CONTROL': 0,
    'EXFILTRATION & IMPACT': 0,
    'POLICY & REPUTATION': 0
  }

  filteredDecisions.forEach(decision => {
    const domain = decision.threat_domain || 'POLICY & REPUTATION'
    if (domainCounts[domain] !== undefined) {
      domainCounts[domain]++
    }
  })

  const total = filteredDecisions.length

  // Helper function to convert UPPERCASE domain names to normal case
  const formatDomainName = (name: string) => {
    const nameMap = {
      'RECONNAISSANCE': 'Reconnaissance',
      'UNAUTHORIZED ACCESS': 'Unauthorized Access',
      'EXECUTION & EXPLOITATION': 'Execution & Exploitation',
      'COMMAND & CONTROL': 'Command & Control',
      'EXFILTRATION & IMPACT': 'Exfiltration & Impact',
      'POLICY & REPUTATION': 'Policy & Reputation'
    }
    return nameMap[name] || name
  }

  const domains = Object.entries(domainCounts)
    .map(([name, count]) => ({
      name: formatDomainName(name),
      count,
      percentage: total > 0 ? ((count / total) * 100).toFixed(1) : 0
    }))
    .sort((a, b) => b.count - a.count) // Sort by count descending

  topScenarios.value = domains
}

// Load CrowdSec history data (aggregate from all agents)
const loadCrowdSecHistory = async () => {
  if (filteredAgents.value.length === 0) {
    historyData.value = []
    return
  }

  try {
    // Determine origin filter based on selected data source
    // consolidated = no filter (all bans), crowdsec = origin 'crowdsec', suricata = origin 'suricata'
    let originFilter = ''
    if (selectedDataSource.value === 'crowdsec') {
      originFilter = 'crowdsec'
    } else if (selectedDataSource.value === 'suricata') {
      originFilter = 'suricata'
    }

    // Use new endpoint that queries crowdsec_decisions table directly with origin filter
    // Aggregated decisions history with optional agent filter
    const agentParam = selectedAgentId.value ? `&agent_id=${selectedAgentId.value}` : ''
    const data = await apiRequest(
      `/api/v1/admin/crowdsec/decisions/history?range=${selectedTimeRange.value}&origin=${originFilter}${agentParam}`,
      { method: 'GET' }
    )

    const rawHistory = Array.isArray(data?.history) ? data.history : []

    // Backend already provides time-bucketed data, just convert timestamps for charts
    const result = rawHistory.map(dataPoint => {
      // Parse timestamp - Backend uses "time" field with ISO string
      let timestamp
      const rawTime = dataPoint.time || dataPoint.timestamp

      if (typeof rawTime === 'string') {
        // ISO string like "2025-10-17T21:40:00+02:00"
        timestamp = new Date(rawTime).getTime() / 1000
      } else {
        // Already a number
        timestamp = rawTime > 10000000000 ? rawTime / 1000 : rawTime
      }

      return {
        timestamp: timestamp,
        active_bans: dataPoint.active_bans || dataPoint.total_decisions || 0,
        new_bans: dataPoint.new_bans || 0,
        expired_bans: dataPoint.expired_bans || 0,
        total_decisions: dataPoint.total_decisions || 0,
        ssh_bruteforce: 0, // Not available from decisions table
        http_exploit: 0, // Not available from decisions table
        // Domain-specific counts for taxonomy charts
        reconnaissance: dataPoint.reconnaissance || 0,
        unauthorized_access: dataPoint.unauthorized_access || 0,
        execution_exploitation: dataPoint.execution_exploitation || 0,
        command_control: dataPoint.command_control || 0,
        exfiltration_impact: dataPoint.exfiltration_impact || 0,
        policy_reputation: dataPoint.policy_reputation || 0,
        // Domain-specific new bans for taxonomy chart bars
        new_reconnaissance: dataPoint.new_reconnaissance || 0,
        new_unauthorized_access: dataPoint.new_unauthorized_access || 0,
        new_execution_exploitation: dataPoint.new_execution_exploitation || 0,
        new_command_control: dataPoint.new_command_control || 0,
        new_exfiltration_impact: dataPoint.new_exfiltration_impact || 0,
        new_policy_reputation: dataPoint.new_policy_reputation || 0,
        // Domain-specific expired bans for taxonomy chart bars
        expired_reconnaissance: dataPoint.expired_reconnaissance || 0,
        expired_unauthorized_access: dataPoint.expired_unauthorized_access || 0,
        expired_execution_exploitation: dataPoint.expired_execution_exploitation || 0,
        expired_command_control: dataPoint.expired_command_control || 0,
        expired_exfiltration_impact: dataPoint.expired_exfiltration_impact || 0,
        expired_policy_reputation: dataPoint.expired_policy_reputation || 0
      }
    }).sort((a, b) => a.timestamp - b.timestamp)

    historyData.value = result
  } catch (error) {
    console.error('Failed to load CrowdSec history:', error)
    historyData.value = []
  }
}

// Load Suricata statistics/history data (aggregate from all agents)
const loadSuricataHistory = async () => {
  if (filteredAgents.value.length === 0) {
    suricataHistoryData.value = []
    return
  }

  try {
    // Use filtered agents - query and let API return empty if Suricata not available
    const agentsWithSuricata = filteredAgents.value

    if (agentsWithSuricata.length === 0) {
      suricataHistoryData.value = []
      return
    }

    // Backend supports: 1h, 24h, 7d, 30d
    // Map frontend time range format to backend format
    const timeRangeMap = {
      '1h': '1h',
      '1d': '24h',
      '1W': '7d',
      '1M': '30d',
      '1Y': '30d'  // Backend supports up to 30d for Suricata alerts, client-side filtering handles full year
    }
    const backendTimeRange = timeRangeMap[selectedTimeRange.value] || '24h'

    // Load ALL alerts from all agents to build comprehensive time series
    // No limit - get complete dataset for the selected time range
    const allAlertsData = await Promise.all(
      agentsWithSuricata.map(async (agent) => {
        try {
          const data = await apiRequest(
            `/api/v1/admin/suricata/alerts?agent_id=${agent.id}&time_range=${backendTimeRange}&limit=0`,
            { method: 'GET' }
          )
          // API returns {data: {alerts: [...]}} structure
          const alerts = data?.data?.alerts || data?.alerts || []
          return alerts
        } catch (error) {
          console.error(`Failed to load Suricata alerts for agent ${agent.id}:`, error)
          return []
        }
      })
    )

    // Flatten all alerts
    const allAlerts = allAlertsData.flat()

    // Build time series with same aggregation as CrowdSec
    const timeSeriesMap = new Map()
    const nowMs = Date.now()
    const nowSec = nowMs / 1000

    // Same aggregation config as CrowdSec
    const aggregationConfig = {
      '1h': { bucketSize: 30, rangeSeconds: 3600 },        // 30s buckets
      '1d': { bucketSize: 900, rangeSeconds: 86400 },      // 15min buckets
      '1W': { bucketSize: 7200, rangeSeconds: 604800 },    // 2h buckets
      '1M': { bucketSize: 43200, rangeSeconds: 2592000 },  // 12h buckets
      '1Y': { bucketSize: 315360, rangeSeconds: 31536000 } // ~3.65 days buckets
    }

    const config = aggregationConfig[selectedTimeRange.value] || aggregationConfig['1d']
    const startTimeSec = nowSec - config.rangeSeconds

    // Group alerts by time buckets
    let processedAlerts = 0
    allAlerts.forEach(alert => {
      // Parse timestamp - can be ISO string or Unix timestamp
      let timestampSec
      const rawTimestamp = alert.timestamp || alert.created_at

      if (typeof rawTimestamp === 'string') {
        // ISO string like "2025-10-18T19:45:35.958186+02:00"
        timestampSec = new Date(rawTimestamp).getTime() / 1000
      } else if (typeof rawTimestamp === 'number') {
        // Already Unix timestamp (could be seconds or milliseconds)
        timestampSec = rawTimestamp > 10000000000 ? rawTimestamp / 1000 : rawTimestamp
      } else {
        return // Skip invalid timestamps
      }

      if (!isNaN(timestampSec) && timestampSec >= startTimeSec) {
        processedAlerts++
        // Round to bucket boundary (in seconds)
        const bucketTimestamp = Math.floor(timestampSec / config.bucketSize) * config.bucketSize

        if (!timeSeriesMap.has(bucketTimestamp)) {
          timeSeriesMap.set(bucketTimestamp, {
            timestamp: bucketTimestamp,
            total_alerts: 0,
            alerts_critical: 0,
            alerts_high: 0,
            alerts_medium: 0,
            alerts_low: 0
          })
        }

        const bucket = timeSeriesMap.get(bucketTimestamp)
        bucket.total_alerts++

        const severity = (alert.severity || '').toLowerCase()
        if (severity.includes('critical') || severity === '1') bucket.alerts_critical++
        else if (severity.includes('high') || severity === '2') bucket.alerts_high++
        else if (severity.includes('medium') || severity === '3') bucket.alerts_medium++
        else bucket.alerts_low++
      }
    })

    // Convert to array and sort by timestamp
    const timeSeries = Array.from(timeSeriesMap.values()).sort((a, b) => a.timestamp - b.timestamp)

    // Also load current statistics for the stat cards
    const allStatsData = await Promise.all(
      agentsWithSuricata.map(async (agent) => {
        try {
          const data = await apiRequest(
            `/api/v1/admin/suricata/statistics?agent_id=${agent.id}&time_range=24h`,
            { method: 'GET' }
          )
          return data?.statistics || null
        } catch (error) {
          return null
        }
      })
    )

    // Aggregate stats for the cards
    const aggregatedStats = {
      total_alerts: 0,
      alerts_by_severity: { critical: 0, high: 0, medium: 0, low: 0 },
      auto_bans_triggered: 0,
      packets_analyzed: 0,
      average_drop_rate: 0,
      timeSeries: timeSeries
    }

    let validAgents = 0
    allStatsData.filter(s => s !== null).forEach(stats => {
      aggregatedStats.total_alerts += stats.total_alerts || 0
      aggregatedStats.alerts_by_severity.critical += stats.alerts_by_severity?.critical || 0
      aggregatedStats.alerts_by_severity.high += stats.alerts_by_severity?.high || 0
      aggregatedStats.alerts_by_severity.medium += stats.alerts_by_severity?.medium || 0
      aggregatedStats.alerts_by_severity.low += stats.alerts_by_severity?.low || 0
      aggregatedStats.auto_bans_triggered += stats.auto_bans_triggered || 0
      aggregatedStats.packets_analyzed += stats.packets_analyzed || 0
      aggregatedStats.average_drop_rate += stats.average_drop_rate || 0
      validAgents++
    })

    if (validAgents > 0) {
      aggregatedStats.average_drop_rate = aggregatedStats.average_drop_rate / validAgents
    }

    suricataHistoryData.value = [aggregatedStats]
  } catch (error) {
    console.error('Failed to load Suricata history:', error)
    suricataHistoryData.value = []
  }
}

// Load both CrowdSec and Suricata history
const loadHistory = async () => {
  isLoadingHistory.value = true
  try {
    await Promise.all([
      loadCrowdSecHistory(),
      loadSuricataHistory()
    ])
  } finally {
    isLoadingHistory.value = false
  }
}

const selectTimeRange = async (range: string) => {
  selectedTimeRange.value = range

  // Show warning for large time ranges
  if (range === '1W') {
    showToast('Large time range selected - Loading data for 1 week may take a moment...', 'warning', 7000)
  } else if (range === '1M') {
    showToast('Large time range selected - Loading data for 1 month may take longer...', 'warning', 7000)
  } else if (range === '1Y') {
    showToast('Very large time range selected - Loading data for 1 year may take significant time...', 'warning', 10000)
  }

  await loadHistory()
}

// Watch selectedDataSource and reload history when it changes
watch(selectedDataSource, async () => {
  await loadHistory()
  calculateTopScenarios([]) // Recalculate top scenarios when data source changes
})

// Watch selectedCategorySource and reload categories when it changes
watch(selectedCategorySource, async () => {
  await loadTopCategories()
})

// Watch selectedTimeRange and recalculate top scenarios
watch(selectedTimeRange, () => {
  calculateTopScenarios([]) // Recalculate top scenarios when time range changes
})

// Watch selectedTimeRangeIntrusion and reload Suricata alerts when it changes
watch(selectedTimeRangeIntrusion, async () => {
  await loadSuricataData()
})

// Metrics-tab time filter: persist the choice and reload the reworked panels.
watch(selectedTimeRangeMetrics, async (v) => {
  try { localStorage.setItem(METRICS_RANGE_KEY, v) } catch { /* private mode */ }
  // loadQuickStats has to run too: it is what sums Total Alerts across every
  // agent, and it now asks each of them for this window. Refreshing only the
  // panels below would leave the KPI row answering a different question than
  // the charts it sits above.
  await Promise.all([loadMetricsExtras(), loadQuickStats()])
})

// Computed properties for history stats
const isDark = computed(() => {
  return document.documentElement.classList.contains('dark')
})

const currentBans = computed(() => {
  if (historyData.value.length === 0) return 0
  const latest = historyData.value[historyData.value.length - 1]
  return latest?.active_bans || 0
})

const averageBans = computed(() => {
  if (historyData.value.length === 0) return 0
  const sum = historyData.value.reduce((acc: number, d: any) => acc + (d.active_bans || 0), 0)
  return Math.round(sum / historyData.value.length)
})

const peakBans = computed(() => {
  if (historyData.value.length === 0) return 0
  return Math.max(...historyData.value.map((d: any) => d.active_bans || 0))
})

// Consolidated data: Combine CrowdSec + Suricata bans
const consolidatedData = computed(() => {
  // Simply use the CrowdSec history data which already contains ALL bans from crowdsec_decisions table
  // The metrics include bans from all origins (crowdsec, suricata, manual, etc.)
  return historyData.value
})

// Granularity label for charts
const timeGranularityLabel = computed(() => {
  const labels = {
    '1h': '30-second intervals',
    '1d': '15-minute intervals',
    '1W': '2-hour intervals',
    '1M': '12-hour intervals',
    '1Y': '~3.65-day intervals'
  }
  return labels[selectedTimeRange.value] || 'time intervals'
})

// Refresh all data
const refreshAll = async () => {
  isRefreshing.value = true
  // Force spinner stop after 5s regardless of what happens
  const spinnerTimeout = setTimeout(() => { isRefreshing.value = false }, 5000)
  try {
    await Promise.allSettled([loadSecurityData(), loadSuricataData(), loadHistory(), loadMetricsExtras()])
  } catch (error) {
    console.error('Failed to refresh security data:', error)
  } finally {
    clearTimeout(spinnerTimeout)
    isRefreshing.value = false
  }
}

// Helper functions
const formatNumber = (num) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const formatDate = (dateString) => {
  if (!dateString) return 'N/A'

  const date = new Date(dateString)
  const now = new Date()
  const diff = now - date

  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}d ago`
  if (hours > 0) return `${hours}h ago`
  if (minutes > 0) return `${minutes}m ago`
  return 'Just now'
}

const getAgentName = (agentId) => {
  const agent = agents.value.find(a => a.id === agentId)
  return agent ? (agent.id || agentId) : agentId
}

// Decision helper functions
const getDecisionTypeClass = (type) => {
  const classes = {
    ban: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-300',
    captcha: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
    throttle: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300'
  }
  return classes[type] || 'bg-surface-tertiary text-text-secondary'
}

const getOriginClass = (origin) => {
  const classes = {
    crowdsec: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300',
    manual: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    capi: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300',
    cscli: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    list: 'bg-primary-100 text-primary-800 dark:bg-primary-900/30 dark:text-primary-300'
  }
  return classes[origin] || 'bg-surface-tertiary text-text-secondary'
}

const formatExpiry = (expiresAt) => {
  if (!expiresAt) return 'Permanent'

  const date = new Date(expiresAt)
  const now = new Date()
  const diff = date - now

  if (diff < 0) return 'Expired'

  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(hours / 24)
  const years = Math.floor(days / 365)

  // If expiry is more than 20 years in the future, consider it permanent
  if (years > 20) return 'Permanent'

  if (days > 0) return `${days}d ${hours % 24}h`
  if (hours > 0) return `${hours}h`
  return '<1h'
}

// Sort manual bans table (3-state: asc → desc → none)
const sortManualBansBy = (column: string) => {
  if (manualBansSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (manualBansSortOrder.value === 'asc') {
      manualBansSortOrder.value = 'desc'
    } else if (manualBansSortOrder.value === 'desc') {
      // Third click: clear sorting
      manualBansSortColumn.value = null
      manualBansSortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    manualBansSortColumn.value = column
    manualBansSortOrder.value = 'asc'
  }
}

// Sort CrowdSec bans table (3-state: asc → desc → none)
const sortCrowdsecBansBy = (column: string) => {
  if (crowdsecBansSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (crowdsecBansSortOrder.value === 'asc') {
      crowdsecBansSortOrder.value = 'desc'
    } else if (crowdsecBansSortOrder.value === 'desc') {
      // Third click: clear sorting
      crowdsecBansSortColumn.value = null
      crowdsecBansSortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    crowdsecBansSortColumn.value = column
    crowdsecBansSortOrder.value = 'asc'
  }
}

// Open add manual ban modal
const openAddBanModal = () => {
  // Pre-select first agent if available
  if (agents.value.length > 0) {
    manualBan.value.agentId = agents.value[0].id
  }
  showAddBanModal.value = true
}

// Severity filter functions
const toggleSeverity = (severity: string) => {
  const index = selectedSeverities.value.indexOf(severity)
  if (index > -1) {
    // Remove severity from filter
    selectedSeverities.value.splice(index, 1)
  } else {
    // Add severity to filter
    selectedSeverities.value.push(severity)
  }
}

const getSeverityButtonActiveClass = (severity: string) => {
  const classes = {
    critical: 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300 border-error-300 dark:border-error-700',
    high: 'bg-primary-100 dark:bg-primary-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    medium: 'bg-primary-100 dark:bg-primary-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    low: 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300 border-info-300 dark:border-info-700'
  }
  return classes[severity] || 'bg-surface-tertiary'
}

const getSeverityDotClass = (severity: string) => {
  const classes = {
    critical: 'bg-error-600 dark:bg-error-400',
    high: 'bg-warning-600 dark:bg-warning-400',
    medium: 'bg-warning-600 dark:bg-warning-400',
    low: 'bg-primary-600 dark:bg-info-400'
  }
  return classes[severity] || 'bg-text-tertiary'
}

// Handle ban from alert card - pre-fill IP and agent
const handleBanFromAlert = async (alert) => {
  // Check if IP is already banned by checking the decisions array (already loaded)
  // Check both 'value' and 'ip_address' fields since some decisions only have ip_address populated
  const existingBan = decisions.value.find(decision =>
    (decision.value === alert.src_ip || decision.ip_address === alert.src_ip) &&
    decision.is_active === true
  )

  if (existingBan) {
    // IP is already banned - show notification instead of opening dialog
    showToast(
      'IP Already Banned',
      `${alert.src_ip} is already banned${existingBan.origin ? ` (Origin: ${existingBan.origin})` : ''}`,
      'warning'
    )
    return
  }

  // Close the alert detail modal first
  selectedSuricataAlert.value = null

  // Wait a moment for the modal to close before opening the ban modal
  setTimeout(() => {
    // IP is not banned - proceed with ban dialog
    // Pre-fill IP address from alert source
    manualBan.value.ipAddress = alert.src_ip

    // Pre-fill agent ID from alert
    manualBan.value.agentId = alert.agent_id

    // Pre-fill reason with alert signature
    manualBan.value.reason = `Suricata Alert: ${alert.signature}`

    // Open the ban modal
    showAddBanModal.value = true
  }, 300)
}

// Add manual ban
const addManualBan = async () => {
  if (!manualBan.value.agentId) {
    showToast('No Agent Selected', 'Please select an agent to apply the ban', 'error')
    return
  }

  isSubmitting.value = true
  const targetIP = manualBan.value.ipAddress

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${manualBan.value.agentId}/crowdsec/block`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: targetIP,
        duration: manualBan.value.duration,
        reason: manualBan.value.reason,
        decision_type: 'ban'
      })
    })

    if (data.success) {
      // Close modal and reset form
      showAddBanModal.value = false
      manualBan.value = { ipAddress: '', duration: '24h', reason: '', agentId: '' }

      // Show info toast - request sent
      showToast('Ban Request Sent', `Applying ban for IP ${targetIP}...`, 'info')

      // Refresh security data
      await loadSecurityData()

      // Wait 2 seconds for agent to process, then verify
      setTimeout(async () => {
        await loadSecurityData()

        // Check if the ban appears in the decisions list (CIDR-aware)
        const banFound = decisions.value.some(d => {
          // Extract base IP from CIDR if present
          const baseIP = targetIP.includes('/') ? targetIP.split('/')[0] : targetIP
          const decisionIP = d.ip_address

          // Match: exact IP, IP with /32 (IPv4) or /128 (IPv6), or base IP from CIDR
          return decisionIP === targetIP ||
                 decisionIP === `${targetIP}/32` ||
                 decisionIP === baseIP ||
                 decisionIP === `${baseIP}/32`
        })

        if (banFound) {
          showToast('Ban Applied', `${targetIP} has been successfully banned`, 'success')
        } else {
          showToast('Ban Verification Failed', `Could not verify ban for ${targetIP}`, 'error')
        }
      }, 2000)
    } else if (data.already_banned) {
      // IP is already banned - show warning toast
      showToast('IP Already Banned', data.message || `${targetIP} is already banned`, 'warning')
      // Don't throw error, just close modal
      showAddBanModal.value = false
      manualBan.value = { ipAddress: '', duration: '24h', reason: '', agentId: '' }
    } else {
      throw new Error(data.message || 'Failed to add ban')
    }
  } catch (error) {
    console.error('Failed to add ban:', error)
    showToast('Ban Failed', error.message || 'Could not add ban', 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Delete manual ban - open confirmation modal
// A manual ban shows the reason the admin entered; without one, "Manual ban".
const manualBanLabel = (decision) => {
  if (decision.origin === 'manual') return decision.reason || 'Manual ban'
  return decision.scenario || 'Manual ban'
}

const deleteManualBan = (decision) => {
  banToDelete.value = decision
  showDeleteConfirmModal.value = true
}

// Confirm and execute ban deletion
const confirmDeleteBan = async () => {
  if (!banToDelete.value) return

  const decision = banToDelete.value
  showDeleteConfirmModal.value = false

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${decision.agent_id}/crowdsec/unblock`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: decision.ip_address
      })
    })

    if (data.success) {
      showToast('Ban Deleted', `Successfully removed ban for ${decision.cidr_range || decision.ip_address}`, 'success')
      await loadSecurityData()
    } else {
      throw new Error(data.message || 'Failed to delete ban')
    }
  } catch (error) {
    console.error('Failed to delete ban:', error)
    showToast('Delete Failed', error.message || 'Could not delete ban', 'error')
  } finally {
    banToDelete.value = null
  }
}

// ============================================
// Security Audit Functions
// ============================================

// Audit state
const auditData = ref({
  overallScore: 0,
  checksPerformed: 0,
  passed: 0,
  warnings: 0,
  failed: 0,
  lastRun: null,
  categories: {
    detection: 0,
    prevention: 0,
    correlation: 0,
    systemHealth: 0
  },
  detectionDetails: {
    serviceRunning: false,
    alertsDetected: 0,
    criticalAlerts: 0,
    uniqueAttackers: 0,
    bannedAttackers: 0,
    responseRate: 0
  },
  findings: [],
  summary: {
    suricataAlerts: 0,
    suricataCritical: 0,
    suricataHigh: 0,
    activeBans: 0,
    autoBans: 0,
    banCoverage: 0,
    unbannedAttackers: 0,
    agentsProtected: 0
  }
})

const auditRunning = ref(false)

// Run the security audit
const runSecurityAudit = async () => {
  auditRunning.value = true

  try {
    // Initialize audit results
    const findings = []
    let checksPerformed = 0
    let passed = 0
    let warnings = 0
    let failed = 0

    // Category scores (0-100)
    let detectionScore = 100
    let preventionScore = 100
    let correlationScore = 100
    let systemHealthScore = 100

    // ========================================
    // FETCH FRESH 7D DATA FOR AUDIT
    // ========================================
    let totalAlerts = 0
    let criticalAlerts = 0
    let highAlerts = 0

    // Fetch Suricata statistics for 7 days from filtered agents
    for (const agent of filteredAgents.value) {
      try {
        const statsResponse = await apiRequest(
          `/api/v1/admin/suricata/alert-statistics?agent_id=${agent.id}&time_range=7d`
        )
        if (statsResponse?.statistics) {
          totalAlerts += statsResponse.statistics.total_count || 0
          criticalAlerts += statsResponse.statistics.critical_count || 0
          highAlerts += statsResponse.statistics.high_count || 0
        }
      } catch (err) {
        console.warn(`Failed to fetch Suricata stats for agent ${agent.id}:`, err)
      }
    }

    // ========================================
    // 1. DETECTION CHECKS - HYBRID APPROACH
    // Score = Service Health + Active Monitoring + Response Rate
    // ========================================

    // Start detection score at 0 and build up (additive model)
    detectionScore = 0

    // Check Suricata service status (is it generating alerts?)
    const serviceRunning = totalAlerts > 0 || agents.value.length > 0
    checksPerformed++

    // 1a. Service Health Check (+30 points max)
    if (serviceRunning) {
      detectionScore += 30
      passed++
    } else {
      failed++
      findings.push({
        type: 'error',
        title: 'Suricata Not Detecting',
        description: 'No alerts detected in 7 days - verify Suricata is running and monitoring traffic',
        priority: 'critical'
      })
    }

    // 1b. Active Monitoring Check (+20 points)
    checksPerformed++
    if (totalAlerts > 0) {
      detectionScore += 20
      passed++
    } else {
      warnings++
      findings.push({
        type: 'info',
        title: 'No Alerts Detected',
        description: 'No alerts in 7 days - either no threats or Suricata needs attention',
        priority: 'low'
      })
    }

    // 1c. Response Rate - How many attackers got banned? (+50 points max)
    checksPerformed++
    const activeBans = stats.value.totalBans || 0
    const agentFilteredBans = selectedAgentId.value
      ? crowdsecBans.value.filter(b => b.origin === 'suricata' && b.agent_id === selectedAgentId.value)
      : crowdsecBans.value.filter(b => b.origin === 'suricata')
    const suricataBans = agentFilteredBans.length

    // Get unique attacker IPs from filtered alerts
    const agentFilteredAlerts = selectedAgentId.value
      ? suricataAlerts.value.filter(a => a.agent_id === selectedAgentId.value)
      : suricataAlerts.value
    const uniqueAttackerIPs = new Set(agentFilteredAlerts.map(a => a.src_ip)).size
    const responseRate = uniqueAttackerIPs > 0
      ? Math.min(100, Math.round((activeBans / uniqueAttackerIPs) * 100))
      : (activeBans > 0 ? 100 : 0)

    // Add up to 50 points based on response rate
    const responsePoints = Math.round(responseRate * 0.5)
    detectionScore += responsePoints

    if (responseRate >= 80) {
      passed++
    } else if (responseRate >= 50) {
      passed++
    } else if (uniqueAttackerIPs > 10) {
      warnings++
      findings.push({
        type: 'warning',
        title: 'Low Response Rate',
        description: `Only ${responseRate}% of detected attackers are banned - consider stricter auto-ban rules`,
        priority: 'medium'
      })
    } else {
      passed++
    }

    // Store detection details for the Popover breakdown
    const detectionDetails = {
      serviceRunning,
      alertsDetected: totalAlerts,
      criticalAlerts,
      uniqueAttackers: uniqueAttackerIPs,
      bannedAttackers: activeBans,
      responseRate
    }

    // Critical alerts finding (informational - doesn't reduce score since detection is WORKING)
    if (criticalAlerts > 0) {
      findings.push({
        type: 'error',
        title: 'Critical Alerts Require Attention',
        description: `${criticalAlerts} critical severity alerts detected - review and respond`,
        priority: 'critical'
      })
    }

    if (highAlerts > 100) {
      findings.push({
        type: 'warning',
        title: 'High Volume of Threats',
        description: `${highAlerts.toLocaleString()} high severity alerts - consider additional protection`,
        priority: 'high'
      })
    }

    // ========================================
    // 2. PREVENTION CHECKS (Ban effectiveness)
    // ========================================
    checksPerformed++

    // Check if auto-banning is working (Suricata -> CrowdSec integration)
    if (totalAlerts > 0 && suricataBans === 0) {
      preventionScore -= 25
      failed++
      findings.push({
        type: 'error',
        title: 'Suricata Auto-Ban Not Active',
        description: 'Alerts detected but no automatic bans from Suricata - check integration',
        priority: 'high'
      })
    } else if (suricataBans > 0) {
      passed++
    } else {
      passed++
    }

    checksPerformed++
    // Calculate ban coverage for display
    const bannedCount = activeBans
    const banCoverage = uniqueAttackerIPs > 0 ? Math.min(100, Math.round((bannedCount / uniqueAttackerIPs) * 100)) : 100

    if (banCoverage < 50 && uniqueAttackerIPs > 10) {
      preventionScore -= 20
      warnings++
      findings.push({
        type: 'warning',
        title: 'Low Ban Coverage',
        description: `Only ${banCoverage}% of attacking IPs are banned - consider stricter auto-ban rules`,
        priority: 'medium'
      })
    } else {
      passed++
    }

    // ========================================
    // 3. CORRELATION CHECKS (Cross-system analysis)
    // ========================================
    checksPerformed++

    // Check if both CrowdSec and Suricata are providing data
    const crowdsecDecisions = decisions.value.filter(d => d.origin === 'crowdsec' || d.origin === 'capi').length
    const suricataDecisions = decisions.value.filter(d => d.origin === 'suricata').length

    if (crowdsecDecisions === 0 && suricataDecisions === 0) {
      correlationScore -= 30
      failed++
      findings.push({
        type: 'error',
        title: 'No Security Decisions Active',
        description: 'Neither CrowdSec nor Suricata have active bans - check service status',
        priority: 'critical'
      })
    } else if (crowdsecDecisions === 0 || suricataDecisions === 0) {
      correlationScore -= 15
      warnings++
      const missing = crowdsecDecisions === 0 ? 'CrowdSec' : 'Suricata'
      findings.push({
        type: 'warning',
        title: `${missing} Not Contributing`,
        description: `No active bans from ${missing} - verify service is running`,
        priority: 'medium'
      })
    } else {
      passed++
    }

    // ========================================
    // 4. SYSTEM HEALTH CHECKS
    // ========================================
    checksPerformed++

    // Check agent count
    const protectedAgents = stats.value.totalAgents || 0
    if (protectedAgents === 0) {
      systemHealthScore -= 40
      failed++
      findings.push({
        type: 'error',
        title: 'No Protected Agents',
        description: 'No agents configured - security monitoring is not active',
        priority: 'critical'
      })
    } else {
      passed++
    }

    checksPerformed++
    // Check for stale data (no recent alerts might indicate monitoring issues)
    if (totalAlerts === 0 && protectedAgents > 0) {
      systemHealthScore -= 10
      warnings++
      findings.push({
        type: 'info',
        title: 'No Recent Alerts',
        description: 'No alerts in the selected time period - verify Suricata is monitoring traffic',
        priority: 'low'
      })
    } else {
      passed++
    }

    // ========================================
    // Calculate final scores
    // ========================================

    // Clamp scores to 0-100
    detectionScore = Math.max(0, Math.min(100, detectionScore))
    preventionScore = Math.max(0, Math.min(100, preventionScore))
    correlationScore = Math.max(0, Math.min(100, correlationScore))
    systemHealthScore = Math.max(0, Math.min(100, systemHealthScore))

    // Calculate overall score (weighted average)
    const overallScore = Math.round(
      (detectionScore * 0.30) +
      (preventionScore * 0.30) +
      (correlationScore * 0.20) +
      (systemHealthScore * 0.20)
    )

    // Sort findings by priority
    const priorityOrder = { critical: 0, high: 1, medium: 2, low: 3 }
    findings.sort((a, b) => priorityOrder[a.priority] - priorityOrder[b.priority])

    // Update audit data
    auditData.value = {
      overallScore,
      checksPerformed,
      passed,
      warnings,
      failed,
      lastRun: new Date().toISOString(),
      categories: {
        detection: detectionScore,
        prevention: preventionScore,
        correlation: correlationScore,
        systemHealth: systemHealthScore
      },
      detectionDetails,
      findings,
      summary: {
        suricataAlerts: totalAlerts,
        suricataCritical: criticalAlerts,
        suricataHigh: highAlerts,
        activeBans,
        autoBans: suricataBans,
        banCoverage,
        unbannedAttackers: Math.max(0, uniqueAttackerIPs - bannedCount),
        agentsProtected: protectedAgents
      }
    }

    showToast('Audit Complete', `Security score: ${overallScore}/100`, overallScore >= 70 ? 'success' : 'warning')

  } catch (error) {
    console.error('Security audit failed:', error)
    showToast('Audit Failed', 'Could not complete security audit', 'error')
  } finally {
    auditRunning.value = false
  }
}

// Format audit timestamp
const formatAuditTime = (isoString) => {
  if (!isoString) return 'Never'
  const date = new Date(isoString)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  return date.toLocaleDateString()
}

// Score helper functions
const getScoreColorClass = (score) => {
  if (score >= 80) return 'stroke-success-500'
  if (score >= 60) return 'stroke-warning-500'
  if (score >= 40) return 'stroke-warning-500'
  return 'stroke-error-500'
}

const getScoreTextClass = (score) => {
  if (score >= 80) return 'text-primary-600 dark:text-primary-400'
  if (score >= 60) return 'text-primary-600 dark:text-primary-400'
  if (score >= 40) return 'text-primary-600 dark:text-primary-400'
  return 'text-primary-600 dark:text-primary-400'
}

const getScoreLabel = (score) => {
  if (score >= 90) return 'Excellent'
  if (score >= 80) return 'Good'
  if (score >= 60) return 'Fair'
  if (score >= 40) return 'Poor'
  return 'Critical'
}

const getScoreIcon = (score) => {
  if (score >= 80) return CheckBadgeIcon
  if (score >= 60) return InformationCircleIcon
  return ExclamationCircleIcon
}

const getScoreGradientClass = (score) => {
  if (score >= 80) return 'from-success-500 to-success-600'
  if (score >= 60) return 'from-warning-500 to-warning-600'
  if (score >= 40) return 'from-warning-500 to-warning-600'
  return 'from-error-500 to-error-600'
}

const getScoreBarClass = (score) => {
  if (score >= 80) return 'bg-primary-500'
  if (score >= 60) return 'bg-primary-500'
  if (score >= 40) return 'bg-primary-500'
  return 'bg-primary-500'
}

// Response rate helper functions for Detection Popover
const getResponseRateColor = (rate) => {
  if (rate >= 80) return 'bg-primary-500'
  if (rate >= 50) return 'bg-primary-500'
  if (rate >= 25) return 'bg-primary-500'
  return 'bg-primary-500'
}

const getResponseRateBarClass = (rate) => {
  if (rate >= 80) return 'bg-primary-500'
  if (rate >= 50) return 'bg-primary-500'
  if (rate >= 25) return 'bg-primary-500'
  return 'bg-primary-500'
}

// Priority helper functions for findings
const getPriorityBgClass = (priority) => {
  const classes = {
    critical: 'bg-primary-100 dark:bg-primary-900/30',
    high: 'bg-primary-100 dark:bg-primary-900/30',
    medium: 'bg-primary-100 dark:bg-primary-900/30',
    low: 'bg-primary-100 dark:bg-primary-900/30'
  }
  return classes[priority] || classes.low
}

const getPriorityTextClass = (priority) => {
  const classes = {
    critical: 'text-error-800 dark:text-error-200',
    high: 'text-primary-800 dark:text-primary-200',
    medium: 'text-primary-800 dark:text-primary-200',
    low: 'text-info-800 dark:text-info-200'
  }
  return classes[priority] || classes.low
}

const getPriorityIcon = (priority) => {
  if (priority === 'critical' || priority === 'high') return ExclamationCircleIcon
  if (priority === 'medium') return ExclamationTriangleIcon
  return InformationCircleIcon
}

const getPriorityBadgeClass = (priority) => {
  const classes = {
    critical: 'bg-error-600 text-white',
    high: 'bg-warning-500 text-white',
    medium: 'bg-warning-500 text-black',
    low: 'bg-info-500 text-white'
  }
  return classes[priority] || classes.low
}

// WebSocket setup for real-time updates
const { on } = useWebSocket()

// Initialize - FAST initial load, then lazy load heavy data
onMounted(async () => {
  isLoading.value = true
  try {
    // PHASE 1: Load ONLY quick aggregated stats (metrics cards) - FAST!
    await Promise.all([
      checkGeolocationStatus(),
      loadQuickStats()
    ])

    // Page is now interactive with metrics visible!
    isLoading.value = false

    // PHASE 2: Lazy load heavy data in background (alerts, decisions, geo, history)
    // This runs AFTER page is interactive
    Promise.all([
      loadDetailedSecurityData(),  // Alerts, decisions, geo lookups
      loadSuricataData(),           // Suricata alerts
      loadHistory(),                // Historical charts
      loadMetricsExtras()           // Metrics tab: attack composition, trend, engine health
    ]).then(() => {
      // Auto-run audit if user navigated directly to audit tab via URL
      if (activeTab.value === 'audit' && !auditRunning.value && auditData.value.lastRun === null) {
        runSecurityAudit()
      }
    }).catch(error => {
      console.error('Failed to load detailed security data:', error)
    })
  } catch (error) {
    console.error('Failed to load security data:', error)
    isLoading.value = false
  }

  // Subscribe to real-time security updates
  const unsubscribeBanCount = on('security_ban_count_update', (data) => {
    if (data && typeof data.count === 'number') {
      stats.value.totalBans = data.count
    }
  })

  // Note: Disabled WebSocket alert count update because we use consolidated CrowdSec + Suricata counts
  // const unsubscribeAlertCount = on('security_alert_count_update', (data) => {
  //   if (data && typeof data.count === 'number') {
  //     stats.value.recentAlerts = data.count
  //   }
  // })

  // Auto-refresh alerts every 30 seconds
  // One cycle of the periodic refresh. The Metrics panels (What's Attacking Us,
  // Attack Pressure, engine health) used to be missing here entirely, so they
  // froze at whatever the initial load produced and only moved again on a range
  // change or a manual refresh. They fan out one request per agent, so they are
  // refreshed only while that tab is actually on screen -- the activeTab watcher
  // brings them current the moment it opens.
  const refreshCycle = async () => {
    await loadSuricataData()
    await loadHistory() // Also refresh history data for up-to-date charts
    if (activeTab.value === 'metrics') await loadMetricsExtras()
  }

  // Nothing polls while the browser tab is in the background: a hidden page has
  // nobody reading it, and one cycle costs several requests per agent.
  const alertsRefreshInterval = setInterval(() => {
    if (document.hidden) return
    refreshCycle()
  }, 30000)

  // Coming back to a backgrounded tab must not show whatever was on screen when
  // the user left, so catch up immediately instead of waiting out the interval.
  const onVisible = () => { if (!document.hidden) refreshCycle() }
  document.addEventListener('visibilitychange', onVisible)

  // Cleanup on unmount
  onUnmounted(() => {
    unsubscribeBanCount()
    // unsubscribeAlertCount() // Disabled - see above
    clearInterval(alertsRefreshInterval)
    document.removeEventListener('visibilitychange', onVisible)
  })
})
</script>

<style scoped>
/* ===== Security Center — console design system (mock: Security Center) ===== */

/* header right side */
.sec-head-r{display:flex;align-items:center;gap:12px}
.allagents{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:10px 15px;cursor:pointer;white-space:nowrap}
:global(body.light) .allagents{background:#fff}
.allagents:hover{border-color:var(--line-teal)}

/* section tabs (icon chip + teal underline) */
.sectabs{display:flex;gap:2px;border-bottom:1px solid var(--line);margin-bottom:28px;overflow-x:auto;scrollbar-width:none}
.sectabs::-webkit-scrollbar{display:none}
.sectab{position:relative;display:inline-flex;align-items:center;gap:8px;font-size:13.5px;font-weight:500;color:var(--fg-3);padding:12px 16px;cursor:pointer;white-space:nowrap;border:0;background:transparent;transition:color .2s}
.sectab .si{width:15px;height:15px;display:flex;color:currentColor}
.sectab .si :deep(svg){width:15px;height:15px}
.sectab .sl{color:currentColor}
.sectab:hover{color:var(--fg)}
.sectab.on{color:var(--teal)}
.sectab.on::after{content:"";position:absolute;left:10px;right:10px;bottom:-1px;height:2px;background:var(--teal);border-radius:2px;box-shadow:0 0 8px var(--teal)}

.sectionlabel{font-family:var(--mono);font-size:12px;letter-spacing:.1em;text-transform:uppercase;color:var(--fg-3);margin:0 0 16px}

/* Metrics — Protection Overview */
.prot-grid{display:grid;grid-template-columns:.85fr 1.15fr;gap:18px;margin-bottom:14px}
.prot-card{border:1px solid var(--line);border-radius:18px;background:radial-gradient(130% 130% at 50% 0%,rgba(0,205,171,.05),transparent 60%),var(--card);overflow:hidden}
:global(body.light) .prot-card{background:#fff}
.prot-card .pch{padding:18px 22px 0;display:flex;align-items:center;justify-content:space-between}
.prot-card .pch h3{font-size:16px;font-weight:700;margin:0}
.prot-card .pch .tag{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.prot-rows{padding:24px 22px;display:flex;flex-direction:column;gap:16px;justify-content:flex-start;box-sizing:border-box}
.prow-h{display:flex;align-items:center;gap:11px;margin-bottom:9px}
.prow-h .pdot{width:10px;height:10px;border-radius:3px;flex:none}
.prow-h b{font-size:14px;font-weight:600;color:var(--fg)}
.prow-h .pv{margin-left:auto;font-size:20px;font-weight:700;letter-spacing:-.02em}
.prow-h .pp{font-family:var(--mono);font-size:11.5px;color:var(--fg-4);margin-left:10px;min-width:48px;text-align:right}
.prow-bar{height:10px;border-radius:6px;background:var(--surface-2);overflow:hidden}
:global(body.light) .prow-bar{background:#eef4f3}
.prow-bar i{display:block;height:100%;border-radius:6px;transition:width .6s ease;box-shadow:0 0 12px -2px currentColor}

/* ---- Metrics-tab rework panels ---- */
.mx-sechead{display:flex;align-items:center;justify-content:space-between;gap:16px;margin:0 0 16px;flex-wrap:wrap}
.mx-empty{padding:24px 22px;color:var(--fg-3);font-size:13px;text-align:center}
.mx-domain{font-family:var(--mono);font-size:10px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-4);border:1px solid var(--line);border-radius:6px;padding:1px 6px}
/* attack-pressure mini bar chart */
.mx-trend{padding:16px 22px 20px}
.mx-bars{display:flex;align-items:flex-end;gap:8px;height:150px}
.mx-bar-col{flex:1;display:flex;flex-direction:column;align-items:center;gap:6px;min-width:0}
.mx-bar{width:100%;max-width:34px;height:130px;display:flex;flex-direction:column-reverse;border-radius:5px;overflow:hidden;background:var(--surface-2)}
.mx-bar i{display:block;width:100%}
.mx-bar i.cs{background:var(--teal)}
.mx-bar i.su{background:var(--warn-fg)}
.mx-bar-lbl{font-family:var(--mono);font-size:10px;color:var(--fg-4);white-space:nowrap}
.mx-legend{display:flex;gap:16px;margin-top:12px;font-size:12px;color:var(--fg-3)}
.mx-legend span{display:inline-flex;align-items:center;gap:7px}
.mx-legend i{width:11px;height:11px;border-radius:3px}
/* severity-mix donut under the trend */
/* pie-of-pie donut section: chart 2/3, legend 1/3 */
/* compact overview donut above the What's Attacking Us bars */
.mx-wa-donut{display:flex;justify-content:center;padding:14px 22px 0}
.mx-wa-donut + .prot-rows{padding-top:4px}
.mx-wa-svg{width:132px;height:132px;display:block}
/* pie-of-pie sub-sections inside the Attack Pressure card */
.mx-popsec{border-top:1px solid var(--line);margin-top:16px;padding:16px 22px 4px}
.mx-popsec-h{display:flex;align-items:center;justify-content:space-between;margin-bottom:4px}
.mx-popsec-h h4{font-size:14px;font-weight:700;margin:0;color:var(--fg)}
.mx-popsec-h .tag{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.mx-pop{display:grid;grid-template-columns:2fr 1fr;gap:20px;align-items:center;padding:6px 0 8px}
.mx-pop-svg{width:100%;height:auto;display:block}
.mx-pop-arc{stroke:var(--card);stroke-width:1.2}
.mx-pop-conn{stroke:var(--fg-3);stroke-width:1;opacity:.55;stroke-dasharray:3 3}
.mx-pop-ct{fill:var(--fg);font-size:16px;font-weight:700;font-family:var(--sans)}
.mx-pop-ct2{fill:var(--fg);font-size:12px;font-weight:700;font-family:var(--sans)}
.mx-pop-cl{fill:var(--fg-4);font-size:7px;font-family:var(--mono);letter-spacing:.1em;text-transform:uppercase}
@media(max-width:900px){.mx-pop{grid-template-columns:1fr}}
.mx-sev-rows{display:flex;flex-direction:column;gap:4px;min-width:0}
.mx-sev-row{display:flex;align-items:center;gap:9px;padding:3px 6px;margin:0 -6px;border-radius:8px;cursor:default;transition:background .15s}
.mx-sev-row:hover{background:var(--surface-2)}
.mx-sev-dot{width:10px;height:10px;border-radius:3px;flex:none}
.mx-sev-row b{font-size:12.5px;font-weight:600;color:var(--fg)}
.mx-cat-lbl{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.mx-sev-v{margin-left:auto;font-size:14px;font-weight:700;font-variant-numeric:tabular-nums;padding-left:8px}
.mx-sev-p{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);min-width:34px;text-align:right}
/* detection-health rows */
.mx-health{padding:8px 22px 18px}
.mx-hrow{padding:14px 0;border-bottom:1px solid var(--line)}
.mx-hrow:last-child{border-bottom:none}
.mx-hname{display:flex;align-items:baseline;gap:10px;margin-bottom:8px}
.mx-hname b{font-size:14px;font-weight:600;color:var(--fg)}
.mx-alerts{margin-left:auto;font-size:13px;font-weight:700;color:var(--teal);font-variant-numeric:tabular-nums}
.mx-hbar{height:8px}
.mx-hstats{display:flex;gap:16px;flex-wrap:wrap;margin-top:9px;font-family:var(--mono);font-size:11.5px;color:var(--fg-3)}
.mx-hstats .warn{color:var(--warn-fg)}
.mx-hstats .mx-cost{margin-left:auto;color:var(--fg-4)}

@media(max-width:1100px){.prot-grid{grid-template-columns:1fr}}
@media(max-width:1100px){.mx-hstats .mx-cost{margin-left:0}}

/* ===== Bans tab — table cells (mock) ===== */
.th-sort{display:inline-flex;align-items:center;gap:6px;background:transparent;border:0;cursor:pointer;font:inherit;color:inherit;letter-spacing:inherit;text-transform:inherit;padding:0}
.th-sort:hover{color:var(--fg-2)}
.th-sort svg{width:13px;height:13px;color:var(--fg-4)}
.agentcell{display:inline-flex;align-items:center;gap:10px;font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.agentcell .ai{width:26px;height:26px;border-radius:7px;background:var(--surface-2);border:1px solid var(--line);display:flex;align-items:center;justify-content:center;flex:none;color:var(--teal)}
:global(body.light) .agentcell .ai{background:#f4f8f7}
.agentcell .ai svg{width:14px;height:14px}
.flagip{display:inline-flex;align-items:center;gap:9px;font-family:var(--mono);font-size:13px;color:var(--fg)}
.origin{display:inline-block;font-family:var(--mono);font-size:11px;font-weight:600;padding:4px 9px;border-radius:7px;text-transform:capitalize}
.origin.manual{color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.3)}
.origin.crowdsec{color:#7fd0ff;background:rgba(59,130,246,.1);border:1px solid rgba(59,130,246,.28)}
.exp-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.scenario-cell{max-width:320px;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;overflow-wrap:anywhere;line-height:1.42}
.del-btn{font-family:var(--sans);font-size:13px;font-weight:600;color:var(--danger-fg);background:transparent;border:0;cursor:pointer;display:inline-flex;align-items:center;gap:6px}
.del-btn:hover{text-decoration:underline}
.del-btn svg{width:13px;height:13px}
.pager{display:inline-flex;align-items:center;gap:10px}
.pager button{width:30px;height:30px;border-radius:8px;border:1px solid var(--line-2);background:var(--surface-2);color:var(--fg-2);display:flex;align-items:center;justify-content:center;cursor:pointer;transition:.15s}
:global(body.light) .pager button{background:#fff}
.pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.pager button:disabled{opacity:.4;cursor:not-allowed}
.pager button svg{width:16px;height:16px}
.pager .pinfo{font-family:var(--mono);font-size:12px;color:var(--fg-3);white-space:nowrap}

/* ===== Intrusion tab — severity legend (clickable) + time segments ===== */
.sev-legend{display:flex;align-items:center;gap:16px;font-family:var(--mono);font-size:11.5px;color:var(--fg-3);background:var(--surface-2);border:1px solid var(--line);border-radius:11px;padding:9px 15px}
:global(body.light) .sev-legend{background:#fff}
.sev-legend i{display:inline-flex;align-items:center;gap:6px;font-style:normal;cursor:pointer;transition:opacity .15s}
.sev-legend i::before{content:"";width:8px;height:8px;border-radius:50%}
.sev-legend i.off{opacity:.35}
.sev-legend .crit::before{background:var(--danger-fg)}
.sev-legend .high::before{background:var(--warn-fg)}
.sev-legend .med::before{background:var(--teal)}
.sev-legend .low::before{background:var(--fg-3)}
.timeseg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.timeseg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:9px 15px;cursor:pointer;transition:.18s}
.timeseg button:hover{color:var(--fg)}
.timeseg button.on{background:var(--teal);color:#04231d}
.timeseg.red button.on{background:var(--danger-fg);color:#fff}

/* ===== Analytics tab (mock) ===== */
.seg3{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.seg3 button{font-size:13px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:9px 18px;cursor:pointer;transition:.18s}
.seg3 button:hover{color:var(--fg)}
.seg3 button.on{background:var(--teal);color:#04231d}
.an-banner{border:1px solid var(--line-teal);border-radius:14px;background:rgba(0,205,171,.05);padding:18px 22px;margin-bottom:18px}
.an-banner b{font-size:15px;font-weight:600;display:block;color:var(--fg)}
.an-banner p{font-size:13px;color:var(--fg-3);margin:4px 0 0}
.chart-card{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden;margin-bottom:18px}
:global(body.light) .chart-card{background:#fff}
.chart-card .ch{padding:18px 22px 0}
.chart-card .ch h3{font-size:17px;font-weight:700;margin:0;color:var(--fg)}
.cap3{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;padding:18px 22px 4px}
.cap{border:1px solid var(--line);border-radius:13px;background:var(--surface-2);padding:16px;text-align:center}
:global(body.light) .cap{background:#f6faf9}
.cap .cl{font-size:12px;color:var(--fg-3)}
.cap .cv{font-size:28px;font-weight:700;margin-top:6px;font-variant-numeric:tabular-nums;color:var(--fg)}
.cap.avg{border-color:rgba(238,66,61,.25);background:rgba(238,66,61,.05)}
.cap.avg .cv{color:var(--danger-fg)}
.cap.cur .cv,.cap.peak .cv{color:var(--teal)}
.mini-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:18px;margin-bottom:18px}
.mini-card{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
:global(body.light) .mini-card{background:#fff}
.mini-card h4{font-size:14px;font-weight:600;margin:0;padding:16px 18px 0;color:var(--fg)}
.dombars{display:flex;flex-direction:column;gap:0}
.dombar{padding:14px 0;border-bottom:1px solid var(--line)}
.dombar:last-child{border-bottom:0}
.dombar .dt{display:flex;align-items:center;justify-content:space-between;margin-bottom:8px}
.dombar .dn{font-size:13.5px;font-weight:500;color:var(--fg)}
.dombar .dc{font-family:var(--mono);font-size:12px;color:var(--fg-3)}
.dombar .dc b{color:var(--fg);font-weight:600;margin-left:10px}
.dombar .db{height:8px;border-radius:5px;background:var(--surface-2);overflow:hidden}
:global(body.light) .dombar .db{background:#eef4f3}
.dombar .db i{display:block;height:100%;border-radius:5px}
@media(max-width:1100px){.mini-grid,.cap3{grid-template-columns:1fr}}

/* ===== Audit tab (mock) ===== */
.audit-hero{border:1px solid var(--line-teal);border-radius:18px;background:var(--card);padding:30px;display:flex;align-items:center;gap:30px;margin-bottom:26px;position:relative;overflow:hidden}
:global(body.light) .audit-hero{background:#fff}
.audit-hero::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:linear-gradient(90deg,var(--teal),transparent)}
.audit-ring{width:120px;height:120px;flex:none;position:relative}
.audit-ring svg{width:120px;height:120px;transform:rotate(-90deg)}
.audit-ring .rt{fill:none;stroke:rgba(255,255,255,.07);stroke-width:8}
:global(body.light) .audit-ring .rt{stroke:rgba(12,44,42,.08)}
.audit-ring .rp{fill:none;stroke:var(--teal);stroke-width:8;stroke-linecap:round;filter:drop-shadow(0 0 6px rgba(0,205,171,.5));transition:stroke-dashoffset .6s ease}
.audit-ring .rc{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center}
.audit-ring .rc b{font-size:34px;font-weight:700;line-height:1;color:var(--fg)}
.audit-ring .rc span{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.audit-mid{flex:1;min-width:0}
.audit-mid .at{display:flex;align-items:center;gap:9px;font-size:26px;font-weight:700;color:var(--teal)}
.audit-mid .at svg{width:22px;height:22px}
.audit-mid .ad{font-size:14px;color:var(--fg-2);margin:8px 0 14px}
.audit-checks{display:flex;gap:18px;font-family:var(--mono);font-size:12.5px;flex-wrap:wrap}
.audit-checks i{display:inline-flex;align-items:center;gap:7px;font-style:normal}
.audit-checks i svg{width:14px;height:14px}
.audit-checks .p{color:var(--ok-fg)}
.audit-checks .w{color:var(--warn-fg)}
.audit-checks .f{color:var(--danger-fg)}
.audit-stats{display:flex;gap:36px;flex:none;text-align:center}
.audit-stats .as b{font-size:30px;font-weight:700;display:block;color:var(--fg)}
.audit-stats .as span{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.cat4{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:26px}
.catcard{border:1px solid var(--line);border-radius:16px;background:var(--card);padding:20px;position:relative;overflow:hidden}
:global(body.light) .catcard{background:#fff}
.catcard:focus{outline:none}
.catcard .cth{display:flex;align-items:center;justify-content:space-between}
.catcard .cti{width:30px;height:30px;color:var(--teal)}
.catcard .cti svg{width:24px;height:24px}
.catcard .ctv{font-size:30px;font-weight:700;color:var(--fg)}
.catcard .ctn{font-size:15px;font-weight:600;margin:10px 0 12px;color:var(--fg)}
.catcard .ctbar{height:5px;border-radius:4px;background:var(--surface-2);overflow:hidden;margin-bottom:12px}
:global(body.light) .catcard .ctbar{background:#eef4f3}
.catcard .ctbar i{display:block;height:100%;background:linear-gradient(90deg,var(--teal-deep),var(--teal));border-radius:4px}
.catcard .ctd{font-size:12px;color:var(--fg-4)}
.audit2{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-bottom:26px}
.aibox{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
:global(body.light) .aibox{background:#fff}
.aibox .aih{font-family:var(--mono);font-size:11px;letter-spacing:.1em;text-transform:uppercase;color:var(--fg-3);padding:18px 22px;border-bottom:1px solid var(--line)}
.aitem{display:flex;align-items:flex-start;gap:13px;padding:18px 22px;border-bottom:1px solid var(--line)}
.aitem:last-child{border-bottom:0}
.aitem .aici{width:24px;height:24px;color:var(--fg-3);flex:none}
.aitem .aici svg{width:20px;height:20px}
.aitem .aib{flex:1;min-width:0}
.aitem .aib b{font-size:14px;font-weight:600;display:block;color:var(--fg)}
.aitem .aib p{font-size:12.5px;color:var(--fg-3);margin:4px 0 0}
.aitem .sevtag{font-family:var(--mono);font-size:10px;font-weight:700;text-transform:uppercase;padding:3px 9px;border-radius:6px;flex:none;color:var(--fg-3);background:var(--surface-2)}
.aitem .sevtag.critical{color:#fff;background:var(--danger-fg)}
.aitem .sevtag.high{color:#04231d;background:var(--warn-fg)}
.aitem .sevtag.medium{color:var(--teal);background:rgba(0,205,171,.14)}
.aitem .sevtag.low{color:var(--fg-3);background:var(--surface-2)}
.sumrow{display:flex;align-items:center;gap:13px;padding:16px 22px;border-bottom:1px solid var(--line);text-decoration:none;transition:background .15s}
.sumrow:last-child{border-bottom:0}
a.sumrow:hover{background:rgba(0,205,171,.05)}
.sumrow .sri{width:24px;height:24px;color:var(--fg-3);flex:none}
.sumrow .sri svg{width:20px;height:20px}
.sumrow .srb{flex:1;min-width:0}
.sumrow .srb b{font-size:13.5px;font-weight:600;display:block;color:var(--fg)}
.sumrow .srb span{font-size:11.5px;color:var(--fg-4)}
.sumrow .srv{text-align:right;flex:none}
.sumrow .srv b{font-size:17px;font-weight:700;color:var(--fg)}
.sumrow .srv span{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);display:block}
.sumrow .srv .warn{color:var(--warn-fg)}
@media(max-width:1100px){.cat4,.audit2{grid-template-columns:1fr}.audit-hero{flex-direction:column;text-align:center}}
</style>
