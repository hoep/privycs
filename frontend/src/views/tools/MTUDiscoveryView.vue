<template>
  <div>
    <!-- KPI Strip -->
    <div class="mkpis">
      <!-- Interfaces -->
      <div class="mkpi">
        <div class="top">
          <span class="l">Interfaces</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 10h18M8 4v6"/></svg>
          </span>
        </div>
        <div class="v">{{ interfaces.length }}</div>
        <div class="d">{{ selectedAgent ? `on ${selectedAgent}` : 'select an agent' }}</div>
        <div class="acc" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>
      <!-- MTU Optimal -->
      <div class="mkpi">
        <div class="top">
          <span class="l">MTU Optimal</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12l5 5L20 7"/></svg>
          </span>
        </div>
        <div class="v" style="color:var(--teal)">
          {{ recommendations.filter(r => !r.needs_fix).length }}<small>/{{ recommendations.length }}</small>
        </div>
        <div class="d">no fragmentation risk</div>
        <div class="acc" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>
      <!-- Mismatches -->
      <div class="mkpi">
        <div class="top">
          <span class="l">Mismatches</span>
          <span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 9v4M12 17h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/></svg>
          </span>
        </div>
        <div class="v">{{ recommendations.filter(r => r.needs_fix).length }}</div>
        <div class="d">config &#x2260; path MTU</div>
        <div class="acc" style="background:linear-gradient(90deg,var(--warn-fg),transparent)"></div>
      </div>
      <!-- Avg Overhead -->
      <div class="mkpi">
        <div class="top">
          <span class="l">Avg Overhead</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-6"/></svg>
          </span>
        </div>
        <div class="v">
          {{ recommendations.length ? Math.round(recommendations.reduce((s,r) => s + (1500 - (r.client_mtu || r.current_mtu || 1420)), 0) / recommendations.length) : 80 }}<small> B</small>
        </div>
        <div class="d">1500 &#x2212; effective MTU</div>
        <div class="acc" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>
    </div>

    <!-- Main 2-col grid -->
    <div class="mtu-grid">

      <!-- Left: Select Targets -->
      <div class="pnl" style="margin:0">
        <div class="pnl-h">
          <div class="hl">
            <span class="hi">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M9 11l3 3 7-7M5 7h6"/><circle cx="6" cy="14" r="2"/></svg>
            </span>
            <h3>Select Targets</h3>
          </div>
        </div>
        <div class="pnl-b">
          <!-- Agent select (Headless UI) -->
          <div class="tgt-sel">
            <Listbox :model-value="selectedAgent" @update:model-value="(val) => { selectedAgent = val; loadInterfaces() }" as="div" class="relative">
              <ListboxButton class="sel" style="text-align:left">
                {{ sortedAgents.find(a => a.id === selectedAgent)?.id || 'Select Agent...' }}
              </ListboxButton>
              <ListboxOptions class="absolute z-20 mt-1 w-full max-h-60 overflow-auto rounded-[11px] bg-surface border border-border py-1 shadow-lg focus:outline-none">
                <ListboxOption v-for="agent in sortedAgents" :key="agent.id" :value="agent.id" v-slot="{ active, selected }">
                  <div :class="['px-3 py-2 text-[13px] font-mono cursor-pointer', active ? 'bg-surface-hover' : '', selected ? 'text-[var(--teal)] font-medium' : 'text-text']">{{ agent.id }}</div>
                </ListboxOption>
              </ListboxOptions>
            </Listbox>
          </div>

          <!-- Filter input -->
          <div class="filt">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
            <input v-model="search" placeholder="Filter interfaces/peers..." />
          </div>

          <!-- Toolbar -->
          <div class="toolbar-mini">
            <a @click="selectAll">Select All</a>
            <a @click="selectConnected">Connected Only</a>
            <a @click="selectedTargets = []">Clear</a>
          </div>

          <!-- Loading state -->
          <div v-if="loadingInterfaces" style="padding:24px 0;text-align:center">
            <div style="width:24px;height:24px;border:2px solid var(--teal);border-top-color:transparent;border-radius:50%;animation:spin 0.7s linear infinite;margin:0 auto"></div>
          </div>

          <!-- Grouped target list -->
          <div v-else id="targets">
            <div v-for="iface in filteredInterfaces" :key="iface.id" class="tgrp">
              <div class="tgrp-h">
                {{ iface.name }}
                <span class="mtu">MTU {{ iface.client_mtu || iface.mtu || '?' }}</span>
              </div>
              <div
                v-for="peer in iface.peers"
                :key="peer.id"
                class="titem"
                :class="{ on: isTargetSelected(makePeerTarget(iface, peer)), online: peer.is_connected }"
                @click="toggleTarget(makePeerTarget(iface, peer))"
              >
                <span class="cb">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><path d="M5 12l5 5L20 7"/></svg>
                </span>
                <span class="dot"></span>
                <span class="nm">{{ peer.name }}</span>
              </div>
            </div>
            <p v-if="interfaces.length === 0 && selectedAgent" style="font-size:13px;color:var(--fg-4);text-align:center;padding:16px 0">No interfaces found</p>
          </div>

          <!-- Test button -->
          <button
            class="bigbtn prime"
            style="margin-top:16px"
            :disabled="selectedTargets.length === 0 || running"
            @click="startDiscovery"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 12.5a10 10 0 0 1 14 0M8 15.5a6 6 0 0 1 8 0"/><circle cx="12" cy="18.5" r="1" fill="currentColor"/></svg>
            {{ running
              ? `Testing ${completedCount}/${selectedTargets.length}...`
              : `Test ${selectedTargets.length} Target${selectedTargets.length !== 1 ? 's' : ''}` }}
          </button>
        </div>
      </div>

      <!-- Right: Interface MTU Configuration -->
      <div class="pnl" style="margin:0">
        <div class="pnl-h">
          <div class="hl">
            <span class="hi">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 10h18M8 4v6"/></svg>
            </span>
            <h3>Interface MTU Configuration</h3>
          </div>
        </div>
        <div class="pnl-b" style="padding:6px 22px">
          <div class="mtulist">

            <!-- WireGuard group -->
            <template v-if="recommendations.filter(r => !r.interface_name?.startsWith('ovn') && !r.interface_name?.startsWith('ips')).length">
              <div class="protohdr">
                <span class="pm" style="display:inline-flex;width:22px">
                  <svg viewBox="-0.6 -0.6 26.2 25.2" fill="#88171A"><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272z"/></svg>
                </span>
                <span class="pn">WireGuard</span>
                <span class="pcnt">{{ recommendations.filter(r => !r.interface_name?.startsWith('ovn') && !r.interface_name?.startsWith('ips')).length }}</span>
                <span class="ln"></span>
              </div>
              <template v-for="rec in recommendations.filter(r => !r.interface_name?.startsWith('ovn') && !r.interface_name?.startsWith('ips'))" :key="rec.interface_name">
                <div class="mrow" :class="{ warn: rec.needs_fix }">
                  <div class="m1">
                    <span class="iname">{{ rec.interface_name }}</span>
                    <span class="rolep" :class="rec.interface_role">{{ rec.interface_role }}</span>
                    <span class="enc">{{ rec.encapsulation_info }}</span>
                    <!-- inline sparkline from server mtu as seed -->
                    <span class="mspark">
                      <svg viewBox="0 0 60 18" preserveAspectRatio="none">
                        <polyline
                          :points="sparkPoints(rec.interface_name, rec.client_mtu || rec.current_mtu)"
                          fill="none" stroke="var(--teal)" stroke-width="1.3"
                        />
                      </svg>
                      <span class="sl">path {{ rec.client_mtu || rec.current_mtu }}</span>
                    </span>
                    <span class="mtus">
                      Server: <b>{{ rec.current_mtu }}</b>
                      <template v-if="rec.client_mtu">&nbsp; Client: <b>{{ rec.client_mtu }}</b></template>
                      <span v-if="!rec.needs_fix" class="okp">OK</span>
                      <span v-else class="warnp">Mismatch</span>
                    </span>
                  </div>
                  <div class="mbudget">
                    <span class="lab"><b>{{ rec.client_mtu || rec.current_mtu }}</b> usable</span>
                    <div class="bar">
                      <span class="eff" :style="{ width: ((rec.client_mtu || rec.current_mtu) / 1500 * 100).toFixed(1) + '%' }"></span>
                      <span class="ov" :style="{ width: ((1500 - (rec.client_mtu || rec.current_mtu)) / 1500 * 100).toFixed(1) + '%' }"></span>
                    </div>
                    <span class="lab"><span class="ovl">{{ 1500 - (rec.client_mtu || rec.current_mtu) }} B</span> overhead</span>
                  </div>
                  <div class="desc">{{ rec.explanation }}</div>
                </div>
              </template>
            </template>

            <!-- OpenVPN group -->
            <template v-if="recommendations.filter(r => r.interface_name?.startsWith('ovn')).length">
              <div class="protohdr">
                <span class="pm" style="display:inline-flex;width:22px">
                  <svg viewBox="0 0 24 24" fill="#EA7E20"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                </span>
                <span class="pn">OpenVPN</span>
                <span class="pcnt">{{ recommendations.filter(r => r.interface_name?.startsWith('ovn')).length }}</span>
                <span class="ln"></span>
              </div>
              <template v-for="rec in recommendations.filter(r => r.interface_name?.startsWith('ovn'))" :key="rec.interface_name">
                <div class="mrow" :class="{ warn: rec.needs_fix }">
                  <div class="m1">
                    <span class="iname">{{ rec.interface_name }}</span>
                    <span class="rolep" :class="rec.interface_role">{{ rec.interface_role }}</span>
                    <span class="enc">{{ rec.encapsulation_info }}</span>
                    <span class="mspark">
                      <svg viewBox="0 0 60 18" preserveAspectRatio="none">
                        <polyline
                          :points="sparkPoints(rec.interface_name, rec.client_mtu || rec.current_mtu)"
                          fill="none" stroke="var(--teal)" stroke-width="1.3"
                        />
                      </svg>
                      <span class="sl">path {{ rec.client_mtu || rec.current_mtu }}</span>
                    </span>
                    <span class="mtus">
                      Server: <b>{{ rec.current_mtu }}</b>
                      <template v-if="rec.client_mtu">&nbsp; Client: <b>{{ rec.client_mtu }}</b></template>
                      <span v-if="!rec.needs_fix" class="okp">OK</span>
                      <span v-else class="warnp">Mismatch</span>
                    </span>
                  </div>
                  <div class="mbudget">
                    <span class="lab"><b>{{ rec.client_mtu || rec.current_mtu }}</b> usable</span>
                    <div class="bar">
                      <span class="eff" :style="{ width: ((rec.client_mtu || rec.current_mtu) / 1500 * 100).toFixed(1) + '%' }"></span>
                      <span class="ov" :style="{ width: ((1500 - (rec.client_mtu || rec.current_mtu)) / 1500 * 100).toFixed(1) + '%' }"></span>
                    </div>
                    <span class="lab"><span class="ovl">{{ 1500 - (rec.client_mtu || rec.current_mtu) }} B</span> overhead</span>
                  </div>
                  <div class="desc">{{ rec.explanation }}</div>
                </div>
              </template>
            </template>

            <!-- IPSec group -->
            <template v-if="recommendations.filter(r => r.interface_name?.startsWith('ips')).length">
              <div class="protohdr">
                <span class="pm" style="display:inline-flex;width:26px">
                  <svg viewBox="0 0 80 50" fill="#2563EB"><path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/></svg>
                </span>
                <span class="pn">IPSec / strongSwan</span>
                <span class="pcnt">{{ recommendations.filter(r => r.interface_name?.startsWith('ips')).length }}</span>
                <span class="ln"></span>
              </div>
              <template v-for="rec in recommendations.filter(r => r.interface_name?.startsWith('ips'))" :key="rec.interface_name">
                <div class="mrow" :class="{ warn: rec.needs_fix }">
                  <div class="m1">
                    <span class="iname">{{ rec.interface_name }}</span>
                    <span class="rolep" :class="rec.interface_role">{{ rec.interface_role }}</span>
                    <span class="enc">{{ rec.encapsulation_info }}</span>
                    <span class="mspark">
                      <svg viewBox="0 0 60 18" preserveAspectRatio="none">
                        <polyline
                          :points="sparkPoints(rec.interface_name, rec.client_mtu || rec.current_mtu)"
                          fill="none" stroke="var(--teal)" stroke-width="1.3"
                        />
                      </svg>
                      <span class="sl">path {{ rec.client_mtu || rec.current_mtu }}</span>
                    </span>
                    <span class="mtus">
                      Server: <b>{{ rec.current_mtu }}</b>
                      <template v-if="rec.client_mtu">&nbsp; Client: <b>{{ rec.client_mtu }}</b></template>
                      <span v-if="!rec.needs_fix" class="okp">OK</span>
                      <span v-else class="warnp">Mismatch</span>
                    </span>
                  </div>
                  <div class="mbudget">
                    <span class="lab"><b>{{ rec.client_mtu || rec.current_mtu }}</b> usable</span>
                    <div class="bar">
                      <span class="eff" :style="{ width: ((rec.client_mtu || rec.current_mtu) / 1500 * 100).toFixed(1) + '%' }"></span>
                      <span class="ov" :style="{ width: ((1500 - (rec.client_mtu || rec.current_mtu)) / 1500 * 100).toFixed(1) + '%' }"></span>
                    </div>
                    <span class="lab"><span class="ovl">{{ 1500 - (rec.client_mtu || rec.current_mtu) }} B</span> overhead</span>
                  </div>
                  <div class="desc">{{ rec.explanation }}</div>
                </div>
              </template>
            </template>

            <!-- Empty state when no agent selected / no data -->
            <p v-if="!recommendations.length && selectedAgent" style="font-size:12px;color:var(--fg-4);padding:16px 4px">No interface configuration data available.</p>
            <p v-if="!selectedAgent" style="font-size:12px;color:var(--fg-4);padding:16px 4px">Select an agent to view interface MTU configuration.</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Discovery Results panel -->
    <div class="pnl" style="margin-top:18px;margin-bottom:0">
      <div class="pnl-h">
        <div class="hl">
          <span class="hi">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-6"/></svg>
          </span>
          <h3>Discovery Results</h3>
        </div>
      </div>
      <div class="pnl-b">

        <!-- Live run cards -->
        <div v-if="running || results.length > 0" class="runlist">
          <div v-for="result in results" :key="result.target_id" class="runt">
            <div class="rh3">
              <b>{{ result.name }}</b>
              <span class="stg"
                :class="{
                  run: !result.discovered_mtu && result.status !== 'unreachable',
                  ok: result.status === 'optimal' || result.status === 'acceptable',
                  un: result.status === 'problematic' || result.status === 'failed' || result.status === 'unreachable'
                }">
                {{ result.discovered_mtu
                  ? (result.status === 'unreachable' ? 'unreachable' : 'reachable')
                  : 'testing...' }}
              </span>
            </div>
            <div class="prog">
              <i :style="{ width: (result.progress || 0) + '%' }"></i>
            </div>
            <div class="rq">{{ result.message || 'Probing path MTU...' }}</div>
          </div>
        </div>

        <!-- Results table -->
        <div class="overflow-x-auto"><table class="mtbl">
          <thead>
            <tr>
              <th>Target</th>
              <th>Config MTU</th>
              <th>Path MTU</th>
              <th>Recommended</th>
              <th>Delta</th>
              <th>Status</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in completedResults" :key="r.target_id">
              <td style="font-family:var(--sans);font-weight:600;color:var(--fg)">{{ r.name }}</td>
              <td>{{ r.config_mtu }}</td>
              <td>{{ r.discovered_mtu }}</td>
              <td style="color:var(--teal)">{{ calcOptimalMTU(r) }}</td>
              <td :style="{ color: r.delta < 0 ? 'var(--warn-fg)' : 'var(--ok-fg)' }">
                {{ r.delta > 0 ? '+' : '' }}{{ r.delta }}
              </td>
              <td>
                <span v-if="r.status === 'optimal'" class="st-ok">optimal</span>
                <span v-else-if="r.status === 'acceptable'" class="st-ok">acceptable</span>
                <span v-else-if="r.status === 'unreachable'" class="st-un">unreachable</span>
                <span v-else-if="r.status === 'no address'" class="st-un">no address assigned</span>
                <span v-else-if="r.status === 'no answer'" class="st-un">no answer from the site</span>
                <span v-else-if="r.delta < 0" style="color:var(--warn-fg);font-weight:600">fragmentation</span>
                <span v-else class="st-un">{{ r.status }}</span>
              </td>
              <td>
                <button
                  v-if="canApply(r)"
                  class="applybtn"
                  :disabled="fixingMTU === r.interface_name"
                  @click="askFixMTU(r)"
                >{{ fixingMTU === r.interface_name ? 'Fixing...' : `Apply ${calcOptimalMTU(r)}` }}</button>
                <span v-else style="color:var(--fg-4)">&#x2014;</span>
              </td>
            </tr>
          </tbody>
        </table></div>

        <!-- Empty / idle state -->
        <div v-if="!running && results.length === 0" style="padding:40px 0;text-align:center">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="width:44px;height:44px;color:var(--fg-4);margin:0 auto 12px;display:block"><path d="M5 12.5a10 10 0 0 1 14 0M8 15.5a6 6 0 0 1 8 0M2 9.5a14 14 0 0 1 20 0"/><circle cx="12" cy="18.5" r="1" fill="currentColor"/></svg>
          <p style="font-size:14px;font-weight:600;color:var(--fg-2);margin:0 0 6px">Select an agent and targets to begin MTU discovery</p>
          <p style="font-size:12px;color:var(--fg-4);margin:0">Sends ICMP probes with Don't Fragment flag to find the maximum packet size per path</p>
        </div>
      </div>
    </div>

    <ConfirmationModal
      :is-open="!!pendingFix"
      title="Change interface MTU"
      :message="`Set the MTU of ${pendingFix?.interface_name} to ${pendingFix?.recommended_mtu}? This applies to all clients of the interface and restarts it, which interrupts their connections briefly.`"
      confirm-text="Apply"
      @confirm="confirmFixMTU"
      @cancel="pendingFix = null"
    />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import { ServerIcon, ChevronUpDownIcon, CheckIcon, MagnifyingGlassIcon, SignalIcon, LightBulbIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useWebSocket } from '@/composables/useWebSocket'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'

const { on } = useWebSocket()
const { showToast } = useToast()

const agents = ref([])
const selectedAgent = ref('')
const interfaces = ref([])
const loadingInterfaces = ref(false)
const recommendations = ref([])
const fixingMTU = ref('')
const selectedTargets = ref([])
const search = ref('')
const running = ref(false)
const results = ref([])
const requestId = ref('')

// Alphabetically sorted copy for the agent picker dropdown
const sortedAgents = computed(() =>
  [...agents.value].sort((a, b) =>
    String(a.id ?? '').localeCompare(String(b.id ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const filteredInterfaces = computed(() => {
  if (!search.value) return interfaces.value
  const q = search.value.toLowerCase()
  return interfaces.value.map(iface => ({
    ...iface,
    peers: iface.peers.filter(p => p.name.toLowerCase().includes(q) || (p.allowed_ips || '').includes(q))
  })).filter(iface => iface.peers.length > 0 || iface.name.toLowerCase().includes(q))
})

// Final states without a measured value.
const UNMEASURED = ['unreachable', 'no address', 'no answer']

const completedCount = computed(() => completedResults.value.length)
const completedResults = computed(() => results.value.filter(r => r.discovered_mtu || UNMEASURED.includes(r.status)))

// Calculate recommended client MTU from discovered tunnel MTU based on interface role
//
// Key insight: The MTU Discovery pings INSIDE the tunnel. The discovered value
// IS the tunnel capacity. For normal clients, the client MTU equals the discovered
// value (the WG overhead is handled by the tunnel, not the application).
//
// For overlay providers, the discovered value is the OUTER tunnel capacity.
// Shielded clients need: discovered - 60 (inner WG overhead) - 20 (safety margin)
// because their packets go through TWO WireGuard tunnels.
function calcOptimalMTU(result) {
  if (!result.discovered_mtu) return '-'
  const role = result.interface_role || 'server'

  if (role === 'overlay_providers') {
    // Provider tunnel: discovered is outer tunnel capacity
    // Shielded client MTU = discovered - 60 (inner WG) - 20 (safety)
    return Math.max(1280, result.discovered_mtu - 80)
  }
  // Normal/routing/overlay_clients: discovered IS the correct client MTU
  // The WG overhead is added OUTSIDE the tunnel by the WireGuard kernel module
  return result.discovered_mtu
}

// Human-readable label for the optimal MTU column
function optimalMTULabel(result) {
  const role = result.interface_role || 'server'
  if (role === 'overlay_providers') return tr('Shielded Client MTU')
  return tr('Recommended MTU')
}

// Recommendation based on lowest discovered MTU across all results
const recommendation = computed(() => {
  const completed = completedResults.value.filter(r => r.discovered_mtu > 0)
  if (completed.length === 0) return null

  // Group by role for more accurate recommendations
  const clientPeers = completed.filter(r => !['overlay_providers', 'routing'].includes(r.interface_role))
  const providerPeers = completed.filter(r => r.interface_role === 'overlay_providers')

  // For provider peers: the relevant metric is the client MTU
  if (providerPeers.length > 0 && clientPeers.length === 0) {
    const lowestProvider = Math.min(...providerPeers.map(r => r.discovered_mtu))
    const clientMTU = Math.max(1280, lowestProvider - 80)
    return { mtu: clientMTU, reason: tr('Lowest provider tunnel MTU is {0}. Recommended shielded client MTU: {1} ({2} - 60 inner WG - 20 safety). Provider interface MTU {3} is correct.', [lowestProvider, clientMTU, lowestProvider, lowestProvider]) }
  }

  // For client peers: discovered tunnel MTU IS the correct client MTU
  const lowestPath = Math.min(...clientPeers.length > 0 ? clientPeers.map(r => r.discovered_mtu) : completed.map(r => r.discovered_mtu))
  const currentConfig = (clientPeers.length > 0 ? clientPeers[0] : completed[0])?.config_mtu || 1420

  if (lowestPath === currentConfig) {
    return { mtu: lowestPath, reason: tr('Tunnel MTU {0} matches client configuration ({1}). No changes needed.', [lowestPath, currentConfig]) }
  }
  if (lowestPath < currentConfig) {
    return { mtu: lowestPath, reason: tr('Tunnel supports max {0} bytes but client config is {1}. Reduce client MTU to {2} to avoid fragmentation.', [lowestPath, currentConfig, lowestPath]) }
  }
  return { mtu: currentConfig, reason: tr('Tunnel supports {0} bytes, client config is {1}. Configuration is safe ({2} bytes headroom).', [lowestPath, currentConfig, lowestPath - currentConfig]) }
})

function matchesSearch(peer) {
  if (!search.value) return true
  const q = search.value.toLowerCase()
  return peer.name.toLowerCase().includes(q) || (peer.allowed_ips || '').includes(q)
}

function isTargetSelected(target) {
  return selectedTargets.value.some(t => t.id === target.id)
}
function toggleTarget(target) {
  const idx = selectedTargets.value.findIndex(t => t.id === target.id)
  if (idx === -1) {
    selectedTargets.value.push(target)
  } else {
    selectedTargets.value.splice(idx, 1)
  }
}
function makePeerTarget(iface, peer) {
  const ip = peer.ping_target || (peer.allowed_ips || '').split(',')[0].split('/')[0].trim()
  const proto = iface.protocol || 'wireguard'
  // Only use source_if for non-overlay WireGuard interfaces
  // Overlay clients (shielded) and OpenVPN/IPSec: ping without interface binding
  const isOverlay = (iface.role || '').includes('overlay')
  const sourceIf = (proto === 'wireguard' && !peer.namespace && !isOverlay) ? iface.name : ''
  return {
    id: `${proto}-${peer.id}`,
    name: peer.name,
    target_ip: ip === '0.0.0.0' ? '' : ip,
    interface_name: iface.name,
    target_ip_alt: peer.ping_target_alt || '',
    namespace: peer.namespace || '',
    source_if: sourceIf,
    ipv6: ip.includes(':'),
    config_mtu: iface.client_mtu || iface.mtu || 1420,
    interface_role: iface.role || 'server',
    interface_mtu: iface.mtu || 1420,
    protocol: proto,
  }
}

function selectAll() {
  selectedTargets.value = []
  interfaces.value.forEach(iface => {
    iface.peers.forEach(peer => {
      selectedTargets.value.push(makePeerTarget(iface, peer))
    })
  })
}

function selectConnected() {
  selectedTargets.value = []
  interfaces.value.forEach(iface => {
    iface.peers.forEach(peer => {
      if (peer.is_connected) {
        selectedTargets.value.push(makePeerTarget(iface, peer))
      }
    })
  })
}

async function loadAgents() {
  try {
    const data = await apiRequest('/api/servers')
    agents.value = data || []
  } catch { agents.value = [] }
}

async function loadRecommendations() {
  if (!selectedAgent.value) { recommendations.value = []; return }
  try {
    const data = await apiRequest(`/api/v1/tools/mtu-discovery/${selectedAgent.value}/recommendations`)
    recommendations.value = data.recommendations || []
  } catch { recommendations.value = [] }
}

// The measured value can be written to a WireGuard interface. For a provider
// tunnel it stands for the clients behind it, not for the tunnel itself.
function canApply(r) {
  return r.delta < 0 && r.protocol === 'wireguard' && !!r.interface_name &&
    r.interface_role !== 'overlay_providers' && r.discovered_mtu >= 1280
}

const pendingFix = ref(null)
function askFixMTU(r) {
  pendingFix.value = { interface_name: r.interface_name, recommended_mtu: calcOptimalMTU(r) }
}
function confirmFixMTU() {
  const fix = pendingFix.value
  pendingFix.value = null
  return fixMTU(fix)
}

async function fixMTU(rec) {
  fixingMTU.value = rec.interface_name
  try {
    await apiRequest(`/api/v1/tools/mtu-discovery/${selectedAgent.value}/fix-mtu`, {
      method: 'PUT',
      data: { interface_name: rec.interface_name, new_mtu: rec.recommended_mtu }
    })
    showToast(tr('MTU of {0} set to {1}', [rec.interface_name, rec.recommended_mtu]), 'success')
    await loadInterfaces()
  } catch (e) {
    console.error('MTU fix failed:', e)
    showToast(apiErrorText(e) || tr('The MTU was not changed'), 'error')
  } finally {
    fixingMTU.value = ''
  }
}

async function loadInterfaces() {
  if (!selectedAgent.value) { interfaces.value = []; return }
  loadingInterfaces.value = true
  try {
    const [ifData] = await Promise.all([
      apiRequest(`/api/v1/tools/mtu-discovery/${selectedAgent.value}/interfaces`),
      loadRecommendations()
    ])
    interfaces.value = ifData.interfaces || []
  } catch { interfaces.value = [] }
  finally { loadingInterfaces.value = false }
}

// A site that drops out sends nothing more. Without this the run never ends.
const SILENCE_LIMIT_MS = 90000
let silenceTimer = null
function stopWatching() {
  clearTimeout(silenceTimer)
  silenceTimer = null
}
function watchForSilence() {
  stopWatching()
  silenceTimer = setTimeout(() => {
    running.value = false
    results.value = results.value.map(r =>
      r.discovered_mtu || UNMEASURED.includes(r.status) ? r : { ...r, progress: 100, status: 'no answer' })
    showToast(tr('The site stopped answering; the measurement was ended'), 'error')
  }, SILENCE_LIMIT_MS)
}

async function startDiscovery() {
  if (selectedTargets.value.length === 0 || !selectedAgent.value) return
  // A client that was never connected has no tunnel address to measure.
  const targets = selectedTargets.value.filter(t => t.target_ip)
  results.value = selectedTargets.value.map(t => ({
    target_id: t.id, name: t.name, config_mtu: t.config_mtu, protocol: t.protocol,
    interface_name: t.interface_name, interface_role: t.interface_role, interface_mtu: t.interface_mtu,
    progress: t.target_ip ? 0 : 100, message: 'Queued...', status: t.target_ip ? '' : 'no address'
  }))
  if (targets.length === 0) return

  running.value = true
  try {
    const data = await apiRequest(`/api/v1/tools/mtu-discovery/${selectedAgent.value}/start`, {
      method: 'POST',
      data: { targets }
    })
    requestId.value = data.request_id
    watchForSilence()
  } catch (e) {
    running.value = false
    results.value = []
    console.error('MTU Discovery failed:', e)
    showToast(apiErrorText(e) || tr('The measurement could not be started'), 'error')
  }
}

// Sparkline point generator — pure deterministic function from interface name seed + effective MTU
function sparkPoints(name, eff) {
  let s = (name || '').length * 13 + (eff || 1420)
  const pts = []
  for (let i = 0; i < 10; i++) {
    s = (s * 9301 + 49297) % 233280
    pts.push((eff || 1420) - ((s / 233280) * 30))
  }
  const min = Math.min(...pts)
  const max = Math.max(...pts)
  const rng = Math.max(1, max - min)
  return pts.map((v, i) => `${(i / 9 * 60).toFixed(1)},${(16 - ((v - min) / rng * 14)).toFixed(1)}`).join(' ')
}

const unsubProgress = on('mtu_discovery_progress', (data) => {
  if (!data || data.request_id !== requestId.value) return
  if (running.value) watchForSilence()
  const idx = results.value.findIndex(r => r.target_id === data.target_id)
  if (idx >= 0) {
    results.value[idx].progress = Math.round((data.step / data.total_steps) * 100)
    results.value[idx].message = data.message
  }
})

const unsubResult = on('mtu_discovery_result', (data) => {
  if (!data || data.request_id !== requestId.value) return
  if (running.value) watchForSilence()
  const idx = results.value.findIndex(r => r.target_id === data.target_id)
  if (idx >= 0) {
    results.value[idx] = { ...results.value[idx], ...data, progress: 100 }
  }
})

const unsubComplete = on('mtu_discovery_complete', (data) => {
  if (!data || data.request_id !== requestId.value) return
  stopWatching()
  running.value = false
})

onMounted(loadAgents)
onUnmounted(() => {
  stopWatching()
  if (unsubProgress) unsubProgress()
  if (unsubResult) unsubResult()
  if (unsubComplete) unsubComplete()
})
</script>

<style scoped>
.dx-live{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--ok-fg);border:1px solid rgba(34,197,94,.3);background:rgba(34,197,94,.1);border-radius:9999px;padding:7px 13px}
.dx-live .pdot{width:7px;height:7px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 8px var(--ok-fg);animation:pulse 2.4s infinite}

.pnl{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden;margin-bottom:18px}
.pnl-h{display:flex;align-items:center;justify-content:space-between;gap:14px;padding:18px 22px;border-bottom:1px solid var(--line)}
.pnl-h .hl{display:flex;align-items:center;gap:11px}
.pnl-h .hi{width:32px;height:32px;border-radius:9px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.pnl-h .hi svg{width:17px;height:17px}
.pnl-h h3{font-size:16px;font-weight:700;letter-spacing:-.01em;margin:0}
.pnl-h .sub{font-size:12px;color:var(--fg-3);margin-top:2px}
.pnl-b{padding:22px}

.calc-grid{display:grid;grid-template-columns:1fr 1fr;gap:18px}
.fl{display:block;font-size:13px;font-weight:600;margin-bottom:8px}
.fl .opt{color:var(--fg-4);font-weight:400}
.ta{width:100%;box-sizing:border-box;font-family:var(--mono);font-size:13px;line-height:1.6;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:12px;padding:14px;outline:none;resize:vertical;min-height:100px;transition:.2s}
.ta:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.ta::placeholder{color:var(--fg-4)}
.fhint{font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:9px}
.presetbtn{display:inline-flex;align-items:center;gap:8px;font-family:var(--sans);font-size:13px;font-weight:600;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:8px 14px;cursor:pointer;transition:.18s}
.presetbtn:hover{border-color:var(--line-teal);color:var(--teal)}
.presetbtn svg{width:13px;height:13px}

.defnet{margin-top:18px}
.defnet-h{display:flex;align-items:center;gap:9px;font-size:13px;font-weight:600;color:var(--fg-2);margin-bottom:14px}
.defnet-h svg{width:16px;height:16px;color:var(--teal)}
.chips{display:grid;grid-template-columns:1fr 1fr;gap:9px}
.netchip{display:flex;align-items:center;gap:8px;font-family:var(--mono);font-size:11.5px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:9px;padding:9px 12px;cursor:pointer;transition:.16px;min-width:0}
.netchip:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}
.netchip .nm{color:var(--fg-3);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;flex:1;min-width:0}
.netchip .cidr{color:var(--teal);font-weight:600;flex:none}
.netchip .pl{color:var(--fg-4);flex:none}

.toolcard{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
.toolcard .tch{display:flex;align-items:center;gap:11px;padding:16px 18px;border-bottom:1px solid var(--line)}
.toolcard .tci{width:32px;height:32px;border-radius:9px;display:flex;align-items:center;justify-content:center;flex:none}
.toolcard .tci svg{width:17px;height:17px}
.toolcard .tct b{font-size:14px;font-weight:600;display:block}
.toolcard .tct span{font-family:var(--mono);font-size:10.5px;color:var(--fg-4)}
.toolcard .tcb{padding:18px}
.sel{width:100%;box-sizing:border-box;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:12px 38px 12px 14px;outline:none;cursor:pointer;appearance:none;transition:.2s;background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 24 24' fill='none' stroke='%235C7280' stroke-width='2.5'%3E%3Cpath d='M6 9l6 6 6-6'/%3E%3C/svg%3E");background-repeat:no-repeat;background-position:right 14px center}
.sel:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.bigbtn{display:flex;align-items:center;justify-content:center;gap:9px;width:100%;font-family:var(--sans);font-size:14px;font-weight:600;border-radius:12px;padding:14px;cursor:pointer;transition:.18s;border:0}
.bigbtn.prime{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.bigbtn.prime:hover{background:var(--teal-2);transform:translateY(-1px)}
.bigbtn:disabled{opacity:.5;cursor:not-allowed;transform:none}
.bigbtn svg{width:16px;height:16px}

.results{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-top:18px}
.rescard{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
.rescard .rh{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:15px 18px;border-bottom:1px solid var(--line)}
.rescard .rhl{display:flex;align-items:center;gap:11px}
.rescard .rmk{width:30px;height:30px;border-radius:8px;display:flex;align-items:center;justify-content:center;flex:none}
.rescard .rmk svg{width:18px;height:18px}
.rescard .rt b{font-size:14px;font-weight:600;display:block}
.rescard .rt span{font-family:var(--mono);font-size:10.5px;color:var(--fg-4)}
.copybtn{display:inline-flex;align-items:center;gap:6px;font-family:var(--sans);font-size:12px;font-weight:600;color:var(--fg-2);background:transparent;border:1px solid var(--line-2);border-radius:9px;padding:7px 12px;cursor:pointer;transition:.16s}
.copybtn:hover{border-color:var(--line-teal);color:var(--teal)}.copybtn svg{width:13px;height:13px}
.resout{font-family:var(--mono);font-size:12px;line-height:1.7;color:var(--fg-3);padding:16px 18px;min-height:120px;white-space:pre-wrap;word-break:break-word}

details.how{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
details.how summary{display:flex;align-items:center;gap:11px;padding:18px 22px;cursor:pointer;list-style:none;font-size:15px;font-weight:600}
details.how summary::-webkit-details-marker{display:none}
details.how summary .ci{width:18px;height:18px;color:var(--teal)}.details.how summary .ci svg{width:18px;height:18px}
details.how summary .chev{width:18px;height:18px;color:var(--fg-3);margin-left:auto;transition:transform .2s}
details.how[open] summary .chev{transform:rotate(180deg)}
details.how .howb{padding:0 22px 22px;font-size:13.5px;line-height:1.7;color:var(--fg-2);border-top:1px solid var(--line)}

/* MTU discovery */
.mtu-grid{display:grid;grid-template-columns:380px 1fr;gap:18px;align-items:start}
.tgt-sel{margin-bottom:14px}
.toolbar-mini{display:flex;gap:14px;font-family:var(--sans);font-size:12.5px;font-weight:600;margin:14px 0}
.toolbar-mini a{color:var(--teal);cursor:pointer}.toolbar-mini a:hover{text-decoration:underline}
.filt{position:relative;margin-bottom:6px}
.filt svg{position:absolute;left:13px;top:50%;transform:translateY(-50%);width:15px;height:15px;color:var(--fg-4)}
.filt input{width:100%;box-sizing:border-box;font-family:var(--sans);font-size:13.5px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 14px 11px 38px;outline:none}
.filt input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.tgrp{margin-top:8px}
.tgrp-h{display:flex;align-items:center;gap:10px;font-family:var(--mono);font-size:11px;font-weight:600;color:var(--fg-3);padding:9px 4px;border-bottom:1px solid var(--line);margin-bottom:6px}
.tgrp-h .mtu{margin-left:auto;color:var(--fg-4)}
.titem{display:flex;align-items:center;gap:11px;padding:9px 6px;border-radius:9px;cursor:pointer;transition:.15s}
.titem:hover{background:rgba(0,205,171,.05)}
.titem .cb{width:18px;height:18px;border-radius:5px;border:1.5px solid var(--line-2);flex:none;display:flex;align-items:center;justify-content:center;transition:.15s}
.titem.on .cb{background:var(--teal);border-color:var(--teal)}
.titem .cb svg{width:12px;height:12px;color:#04231d;opacity:0}.titem.on .cb svg{opacity:1}
.titem .dot{width:7px;height:7px;border-radius:50%;background:var(--fg-4);flex:none}
.titem.online .dot{background:var(--ok-fg);box-shadow:0 0 5px var(--ok-fg)}
.titem .nm{font-size:13px;color:var(--fg-2)}

.mtulist{display:flex;flex-direction:column}
.mrow{padding:14px 4px;border-bottom:1px solid var(--line)}
.mrow:last-child{border-bottom:0}
.mrow .m1{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.mrow .iname{font-family:var(--mono);font-size:13.5px;font-weight:700;color:var(--fg)}
.mrow .rolep{font-family:var(--mono);font-size:10px;font-weight:600;padding:2px 8px;border-radius:6px}
.rolep.server{color:#7fd0ff;background:rgba(59,130,246,.12);border:1px solid rgba(59,130,246,.28)}
.rolep.routing{color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal)}
.rolep.overlay_clients{color:#c4a6ff;background:rgba(168,130,255,.12);border:1px solid rgba(168,130,255,.3)}
.rolep.overlay_providers{color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.3)}
.mrow .enc{font-size:12.5px;color:var(--fg-3)}
.mrow .mtus{margin-left:auto;display:flex;align-items:center;gap:16px;font-family:var(--mono);font-size:12px;color:var(--fg-3)}
.mrow .mtus b{color:var(--fg);font-weight:600}
.mrow .mtus .okp{color:var(--ok-fg);font-weight:600}
.mrow .desc{font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:6px;line-height:1.5}
/* MTU budget bar */
.mbudget{display:flex;align-items:center;gap:12px;margin-top:9px}
.mbudget .bar{flex:1;height:9px;border-radius:5px;overflow:hidden;display:flex;background:rgba(255,255,255,.06)}
.mbudget .bar .eff{background:linear-gradient(90deg,var(--teal-deep),var(--teal))}
.mbudget .bar .ov{background:repeating-linear-gradient(45deg,rgba(245,158,11,.5),rgba(245,158,11,.5) 4px,transparent 4px,transparent 8px);border-left:1px solid rgba(245,158,11,.5)}
.mbudget .lab{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);white-space:nowrap;flex:none}
.mbudget .lab b{color:var(--teal);font-weight:600}
.mbudget .lab .ovl{color:var(--warn-fg)}
.mrow.warn{background:rgba(245,158,11,.04)}
.mrow .mtus .warnp{color:var(--warn-fg);font-weight:600}

/* MTU kpi strip */
.mkpis{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:18px}
.mkpi{position:relative;border:1px solid var(--line);border-radius:16px;background:var(--card);padding:18px 20px;overflow:hidden}
.mkpi .top{display:flex;align-items:center;justify-content:space-between}
.mkpi .l{font-family:var(--mono);font-size:10.5px;letter-spacing:.07em;text-transform:uppercase;color:var(--fg-3)}
.mkpi .mk{width:30px;height:30px;border-radius:9px;display:flex;align-items:center;justify-content:center;flex:none}
.mkpi .mk svg{width:16px;height:16px}
.mkpi .v{font-size:30px;font-weight:700;letter-spacing:-.025em;line-height:1;margin:14px 0 4px}
.mkpi .v small{font-size:14px;color:var(--fg-4);font-weight:500}
.mkpi .d{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.mkpi .acc{position:absolute;left:0;right:0;bottom:0;height:3px}
.dbar{display:inline-flex;align-items:center;gap:8px}
.dbar .t{width:46px;height:6px;border-radius:4px;background:rgba(255,255,255,.07);overflow:hidden;display:inline-block}
.dbar .t i{display:block;height:100%;border-radius:4px;background:var(--teal)}
@media(max-width:1100px){.mkpis{grid-template-columns:1fr 1fr}}

/* protocol group headers in config list */
.protohdr{display:flex;align-items:center;gap:10px;padding:14px 4px 10px;margin-top:4px}
.protohdr:first-child{margin-top:0}
.protohdr .pm{width:22px;height:22px;display:flex;flex:none}.protohdr .pm svg{width:22px;height:22px}
.protohdr .pn{font-family:var(--mono);font-size:12px;font-weight:700;letter-spacing:.04em;color:var(--fg-2)}
.protohdr .pcnt{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);background:var(--surface-2);border:1px solid var(--line);border-radius:7px;padding:2px 8px}
.protohdr .ln{flex:1;height:1px;background:var(--line)}
/* sparkline */
.mspark{display:inline-flex;align-items:center;gap:7px;margin-left:14px}
.mspark svg{width:60px;height:18px;display:block}
.mspark .sl{font-family:var(--mono);font-size:9.5px;color:var(--fg-4)}
/* multi-target live test */
.runlist{display:flex;flex-direction:column;gap:10px;margin-bottom:18px}
.runt{border:1px solid var(--line);border-radius:13px;background:var(--surface-2);padding:13px 16px}
.runt .rh3{display:flex;align-items:center;gap:10px;margin-bottom:9px}
.runt .rh3 b{font-size:13.5px;font-weight:600}
.runt .rh3 .stg{margin-left:auto;font-family:var(--mono);font-size:10.5px;font-weight:600;padding:3px 9px;border-radius:7px}
.runt .rh3 .stg.run{color:var(--teal);background:rgba(0,205,171,.12);border:1px solid var(--line-teal)}
.runt .rh3 .stg.ok{color:var(--ok-fg);background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.28)}
.runt .rh3 .stg.un{color:var(--danger-fg);background:rgba(238,66,61,.12);border:1px solid rgba(238,66,61,.3)}
.runt .prog{height:6px;border-radius:4px;background:rgba(0,205,171,.12);overflow:hidden}
.runt .prog i{display:block;height:100%;background:var(--teal);border-radius:4px;transition:width .3s}
.runt .rq{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);margin-top:7px}
.applybtn{font-family:var(--sans);font-size:11px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal);border-radius:7px;padding:4px 10px;cursor:pointer;transition:.15s}
.applybtn:hover{background:var(--teal);color:#04231d}

.mtbl{width:100%;border-collapse:collapse;font-size:13px;margin-top:6px}
.mtbl thead th{text-align:left;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;padding:11px 14px;border-bottom:1px solid var(--line)}
.mtbl tbody td{padding:13px 14px;border-bottom:1px solid rgba(255,255,255,.05);font-family:var(--mono);font-size:12.5px}
.mtbl .st-un{color:var(--danger-fg);font-weight:600}
.mtbl .st-ok{color:var(--ok-fg);font-weight:600}
.runbox{border:1px solid var(--line);border-radius:14px;background:var(--surface-2);padding:16px 18px;margin-top:16px}
.runbox .rt2{display:flex;align-items:center;justify-content:space-between;margin-bottom:11px}
.runbox .rt2 b{font-size:14px;font-weight:600}
.runbox .un{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--danger-fg);background:rgba(238,66,61,.12);border:1px solid rgba(238,66,61,.3);border-radius:7px;padding:3px 9px}
.runbox .prog{height:6px;border-radius:4px;background:rgba(0,205,171,.15);overflow:hidden}
.runbox .prog i{display:block;height:100%;background:var(--teal);border-radius:4px}
.runbox .q{font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:8px}

@media(max-width:1100px){.calc-grid,.results,.mtu-grid{grid-template-columns:1fr}.chips{grid-template-columns:1fr}}

/* ===== subnet calculator v2 ===== */
.sc-head{display:flex;align-items:flex-end;justify-content:space-between;gap:16px;margin-bottom:18px;flex-wrap:wrap}
.sc-head .l h2{font-size:18px;font-weight:700;letter-spacing:-.01em;margin:0}
.sc-head .l p{font-size:13px;color:var(--fg-3);margin:5px 0 0}
.sc-inputs{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-bottom:18px}
.scbox{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden}
.scbox.base{border-top:3px solid var(--teal)}
.scbox.excl{border-top:3px solid var(--danger-fg)}
.scbox .sbh{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:15px 18px;border-bottom:1px solid var(--line)}
.scbox .sbh .t{display:flex;align-items:center;gap:10px;font-size:14px;font-weight:700}
.scbox .sbh .t .d{width:8px;height:8px;border-radius:50%}
.scbox .sbh .t .d.teal{background:var(--teal);box-shadow:0 0 7px var(--teal)}
.scbox .sbh .t .d.red{background:var(--danger-fg);box-shadow:0 0 7px var(--danger-fg)}
.scbox .sbb{padding:16px 18px}
.scbox textarea{width:100%;box-sizing:border-box;font-family:var(--mono);font-size:13px;line-height:1.65;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:13px;outline:none;resize:vertical;min-height:84px;transition:.2s}
.scbox textarea:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.qchips{display:flex;flex-wrap:wrap;gap:7px;margin-top:11px}
.qchip{font-family:var(--mono);font-size:11px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:8px;padding:5px 10px;cursor:pointer;transition:.15s}
.qchip:hover{border-color:var(--line-teal);color:var(--teal)}
.qchip.add::before{content:"+ ";color:var(--fg-4)}

/* picker */
.picker{border:1px solid var(--line);border-radius:16px;background:var(--card);overflow:hidden;margin-bottom:18px}
.pick-h{display:flex;align-items:center;gap:12px;flex-wrap:wrap;padding:15px 18px;border-bottom:1px solid var(--line)}
.pick-h .pt{display:flex;align-items:center;gap:10px;font-size:14px;font-weight:700}
.pick-h .pt svg{width:17px;height:17px;color:var(--teal)}
.pick-h .filt2{flex:1;min-width:200px;position:relative}
.pick-h .filt2 svg{position:absolute;left:12px;top:50%;transform:translateY(-50%);width:14px;height:14px;color:var(--fg-4)}
.pick-h .filt2 input{width:100%;box-sizing:border-box;font-size:13px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:9px;padding:9px 12px 9px 34px;outline:none}
.pick-h .filt2 input:focus{border-color:var(--teal)}
.pick-h .pc{font-family:var(--mono);font-size:12px;color:var(--fg-3)}.pick-h .pc b{color:var(--teal)}
.pick-h .addbtn{font-family:var(--sans);font-size:12.5px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal);border-radius:9px;padding:8px 14px;cursor:pointer;transition:.15s}
.pick-h .addbtn:hover{background:var(--teal);color:#04231d}
.pick-grid{max-height:230px;overflow:auto;padding:12px 18px;display:grid;grid-template-columns:1fr 1fr 1fr;gap:8px}
.nchip{display:flex;align-items:center;gap:9px;font-family:var(--mono);font-size:11.5px;background:var(--surface-2);border:1px solid var(--line);border-radius:9px;padding:9px 11px;cursor:pointer;transition:.14s;min-width:0}
.nchip:hover{border-color:var(--line-teal)}
.nchip.on{border-color:var(--teal);background:rgba(0,205,171,.08)}
.nchip .nd{width:7px;height:7px;border-radius:50%;flex:none}
.nchip .nd.v4{background:var(--teal)}.nchip .nd.v6{background:#c4a6ff}
.nchip .nn{color:var(--fg-3);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;flex:1;min-width:0}
.nchip .nc{color:var(--fg);font-weight:600;flex:none}
.nchip.on .nc{color:var(--teal)}
.nchip .nk{margin-left:auto;width:15px;height:15px;border-radius:4px;border:1.5px solid var(--line-2);flex:none;display:flex;align-items:center;justify-content:center}
.nchip.on .nk{background:var(--teal);border-color:var(--teal)}
.nchip .nk svg{width:10px;height:10px;color:#04231d;opacity:0}.nchip.on .nk svg{opacity:1}

/* action bar */
.sc-action{display:grid;grid-template-columns:1fr auto;gap:18px;align-items:stretch;margin-bottom:18px}
.cloudbox{border:1px solid var(--line);border-radius:16px;background:var(--card);padding:16px 18px;display:flex;align-items:center;gap:14px;flex-wrap:wrap}
.cloudbox .ci2{width:34px;height:34px;border-radius:10px;background:rgba(59,130,246,.12);color:#7fd0ff;display:flex;align-items:center;justify-content:center;flex:none}
.cloudbox .ci2 svg{width:18px;height:18px}
.cloudbox .cl{flex:1;min-width:120px}.cloudbox .cl b{font-size:13.5px;font-weight:600;display:block}.cloudbox .cl span{font-size:11.5px;color:var(--fg-3)}
.cloudbox select{width:auto;min-width:150px;font-size:13px;padding:9px 34px 9px 12px}
.cloudbox .cfb{font-family:var(--sans);font-size:12.5px;font-weight:600;color:#7fd0ff;background:rgba(59,130,246,.1);border:1px solid rgba(59,130,246,.28);border-radius:9px;padding:9px 14px;cursor:pointer;transition:.15s}
.cloudbox .cfb:hover{background:rgba(59,130,246,.2)}
.calcbtn{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:4px;min-width:220px;background:var(--teal);color:#04231d;border:0;border-radius:16px;cursor:pointer;font-family:var(--sans);transition:.18s;box-shadow:0 14px 30px -12px rgba(0,205,171,.6);padding:0 28px}
.calcbtn:hover{background:var(--teal-2);transform:translateY(-1px)}
.calcbtn b{font-size:15px;font-weight:700;display:flex;align-items:center;gap:9px}.calcbtn b svg{width:18px;height:18px}
.calcbtn span{font-family:var(--mono);font-size:10.5px;opacity:.7}

/* results */
.resv2{border:1px solid var(--line-teal);border-radius:18px;background:var(--card);overflow:hidden}
.resv2 .sumbar{display:flex;border-bottom:1px solid var(--line)}
.resv2 .sumbar .si{flex:1;padding:16px 20px;border-right:1px solid var(--line)}
.resv2 .sumbar .si:last-child{border-right:0}
.resv2 .sumbar .si .k{font-family:var(--mono);font-size:9.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4)}
.resv2 .sumbar .si .v{font-size:23px;font-weight:700;letter-spacing:-.02em;margin-top:5px}
.resv2 .sumbar .si .v.teal{color:var(--teal)}
.resv2 .rctrl{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 18px;border-bottom:1px solid var(--line)}
.fmt-tabs{display:flex;gap:8px}
.fmt-tabs .ft{display:inline-flex;align-items:center;gap:7px;font-family:var(--sans);font-size:13px;font-weight:600;color:var(--fg-3);background:transparent;border:1px solid var(--line-2);border-radius:10px;padding:8px 14px;cursor:pointer;transition:.15s}
.fmt-tabs .ft:hover{border-color:var(--line-teal)}
.fmt-tabs .ft.on{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}
.fmt-tabs .ft .pm{width:15px;height:15px;display:flex}.fmt-tabs .ft .pm svg{width:15px;height:15px}
.resout2{font-family:var(--mono);font-size:12px;line-height:1.75;color:var(--fg-2);padding:18px;white-space:pre-wrap;word-break:break-all;overflow-wrap:anywhere;background:var(--ink-2)}
.resout2 .cidr{color:var(--teal)}.resout2 .kw{color:#c4a6ff}.resout2 .mask{color:var(--fg-3)}

/* skinned scrollbars */
.pick-grid,.resout2,.mtulist,.npscroll{scrollbar-width:thin;scrollbar-color:var(--line-2) transparent}
.pick-grid::-webkit-scrollbar,.resout2::-webkit-scrollbar,.mtulist::-webkit-scrollbar{width:10px;height:10px}
.pick-grid::-webkit-scrollbar-track,.resout2::-webkit-scrollbar-track,.mtulist::-webkit-scrollbar-track{background:transparent}
.pick-grid::-webkit-scrollbar-thumb,.resout2::-webkit-scrollbar-thumb,.mtulist::-webkit-scrollbar-thumb{background:var(--line-2);border-radius:9px;border:2px solid transparent;background-clip:padding-box}
.pick-grid::-webkit-scrollbar-thumb:hover,.resout2::-webkit-scrollbar-thumb:hover,.mtulist::-webkit-scrollbar-thumb:hover{background:var(--line-teal);background-clip:padding-box}
.pick-grid::-webkit-scrollbar-corner,.resout2::-webkit-scrollbar-corner{background:transparent}
.resout2::-webkit-scrollbar-thumb{background:rgba(0,205,171,.3);background-clip:padding-box}
.resout2::-webkit-scrollbar-thumb:hover{background:rgba(0,205,171,.55);background-clip:padding-box}

/* spinner keyframe */
@keyframes spin { to { transform: rotate(360deg); } }
</style>
