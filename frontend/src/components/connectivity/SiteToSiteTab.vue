<template>
  <div class="s2s-wrap">

    <!-- Header -->
    <div class="phead" style="margin-bottom:20px">
      <div>
        <span class="k">[ VPN · SITE-TO-SITE ]</span>
        <h1>Site-to-Site Mesh</h1>
        <p class="sub">Inter-site WireGuard topology and routing overview.</p>
      </div>
      <div class="phact">
        <span class="dx-live"><span class="pdot"></span> Live</span>
        <Menu as="div" class="relative" style="display:inline-block">
          <MenuButton class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" style="display:inline;vertical-align:middle;margin-right:4px" />
            New Link
            <ChevronDownIcon class="h-3.5 w-3.5" style="display:inline;vertical-align:middle;margin-left:4px" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-20 mt-2 w-72 origin-top-right rounded-lg bg-surface border border-border shadow-lg focus:outline-none">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="showWizard = true" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-start gap-3 px-4 py-2.5 w-full text-left']">
                    <ServerIcon class="h-5 w-5 text-primary-600 dark:text-primary-400 flex-shrink-0 mt-0.5" />
                    <span>
                      <span class="block text-sm font-medium text-text">New Link</span>
                      <span class="block text-xs text-text-secondary">Agent ↔ Agent (two Privycs sites)</span>
                    </span>
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="showExternalWizard = true" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-start gap-3 px-4 py-2.5 w-full text-left']">
                    <ServerStackIcon class="h-5 w-5 text-primary-600 dark:text-primary-400 flex-shrink-0 mt-0.5" />
                    <span>
                      <span class="block text-sm font-medium text-text">Add External Link</span>
                      <span class="block text-xs text-text-secondary">Agent ↔ Router / FRITZ!Box</span>
                    </span>
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>
      </div>
    </div>

    <!-- KPIs -->
    <div class="s2s-kpis">
      <!-- Active Links -->
      <div class="s2s-kpi">
        <div class="top">
          <span class="l">Active Links</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M9 7H6a3 3 0 0 0 0 6h3M15 7h3a3 3 0 0 1 0 6h-3M8 10h8"/>
            </svg>
          </span>
        </div>
        <div class="v teal">
          {{ kpis.activeLinks }}<small style="font-size:15px;color:var(--fg-4);font-weight:500">/{{ kpis.totalLinks }}</small>
        </div>
        <div class="acc"></div>
      </div>

      <!-- Connected Sites -->
      <div class="s2s-kpi">
        <div class="top">
          <span class="l">Connected Sites</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="3"/><circle cx="5" cy="6" r="2"/><circle cx="19" cy="6" r="2"/>
              <circle cx="5" cy="18" r="2"/><circle cx="19" cy="18" r="2"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ kpis.connectedSites }}</div>
        <div class="acc"></div>
      </div>

      <!-- Avg Latency (WireGuard peer RTT) -->
      <div class="s2s-kpi">
        <div class="top">
          <span class="l">Avg Latency</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M3 12a9 9 0 0 1 15-6.7L21 8"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ kpis.avgLatency != null ? kpis.avgLatency : '—' }}<small v-if="kpis.avgLatency != null" style="font-size:14px;color:var(--fg-4);font-weight:500"> ms</small></div>
        <div class="acc"></div>
      </div>

      <!-- Transferred (WireGuard interface stats) -->
      <div class="s2s-kpi">
        <div class="top">
          <span class="l">Transferred</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M7 7h11l-3-3M17 17H6l3 3"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ fmtBytes(kpis.rxTotal + kpis.txTotal) }}</div>
        <div class="acc"></div>
      </div>
    </div>

    <!-- Topology + Health grid -->
    <div class="t2">
      <!-- LEFT: Network Topology -->
      <div class="pnl">
        <div class="pnl-h">
          <div class="hl">
            <span class="hi">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
                <circle cx="12" cy="12" r="3"/><circle cx="5" cy="6" r="2"/><circle cx="19" cy="6" r="2"/>
                <circle cx="5" cy="18" r="2"/><circle cx="19" cy="18" r="2"/>
              </svg>
            </span>
            <h3>Network Topology</h3>
          </div>
          <span class="sub">{{ kpis.totalLinks }} tunnel{{ kpis.totalLinks !== 1 ? 's' : '' }} · {{ kpis.connectedSites }} site{{ kpis.connectedSites !== 1 ? 's' : '' }}</span>
        </div>

        <!-- Empty topology hint -->
        <div v-if="links.length === 0" class="topo" style="display:flex;align-items:center;justify-content:center">
          <div style="text-align:center;color:var(--fg-4);font-family:var(--mono);font-size:12px">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" style="width:36px;height:36px;margin:0 auto 10px;display:block;opacity:.4">
              <circle cx="12" cy="12" r="3"/><circle cx="5" cy="6" r="2"/><circle cx="19" cy="6" r="2"/>
              <circle cx="5" cy="18" r="2"/><circle cx="19" cy="18" r="2"/>
            </svg>
            No links configured
          </div>
        </div>

        <!-- Topology canvas -->
        <div v-else class="topo" ref="topoEl">
          <div class="grid"></div>
          <!-- SVG lines + animated dots -->
          <svg viewBox="0 0 600 420" preserveAspectRatio="none" style="position:absolute;inset:0;width:100%;height:100%">
            <!-- pulsing hub ring -->
            <circle :cx="topology.hub.svgX" :cy="topology.hub.svgY" r="70" fill="none" stroke="rgba(0,205,171,.2)" stroke-width="1">
              <animate attributeName="r" values="55;82;55" dur="4s" repeatCount="indefinite"/>
              <animate attributeName="opacity" values=".5;0;.5" dur="4s" repeatCount="indefinite"/>
            </circle>
            <!-- lines + animated dots per LINK, drawn between its actual endpoints -->
            <template v-for="(edge, i) in topology.edges" :key="'line-' + edge.linkId">
              <line
                :x1="edge.x1" :y1="edge.y1"
                :x2="edge.x2" :y2="edge.y2"
                stroke="rgba(0,205,171,.35)" stroke-width="1.6" stroke-dasharray="3 5"
              />
              <!-- a→b dot -->
              <circle r="3.5" fill="#16E0BE">
                <animateMotion
                  :dur="(2.2 + i * 0.5) + 's'"
                  repeatCount="indefinite"
                  :path="`M${edge.x1},${edge.y1} L${edge.x2},${edge.y2}`"
                />
              </circle>
              <!-- b→a dot -->
              <circle r="3" fill="#00CDAB">
                <animateMotion
                  :dur="(2.6 + i * 0.4) + 's'"
                  :begin="(0.5 + i * 0.3) + 's'"
                  repeatCount="indefinite"
                  :path="`M${edge.x2},${edge.y2} L${edge.x1},${edge.y1}`"
                />
              </circle>
            </template>
          </svg>

          <!-- Hub node (click → edit; if it has multiple links, a selector opens) -->
          <div
            class="tnode hub"
            :class="{ 'tnode-click': linksForNode(topology.hub).length > 0 }"
            :style="`left:${topology.hub.pctX}%;top:${topology.hub.pctY}%`"
            :title="nodeTitle(topology.hub)"
            @click="onNodeClick(topology.hub)"
          >
            <div class="nb">
              <!-- server-rack SVG (mock line 164) -->
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6">
                <rect x="3" y="4" width="18" height="7" rx="1.6"/>
                <rect x="3" y="14" width="18" height="6" rx="1.6"/>
                <path d="M7 7.5h.01M7 17h.01"/>
              </svg>
              <span class="ol"></span>
            </div>
            <div class="nn">{{ topology.hub.name }}</div>
            <div class="nl">{{ topology.hub.loc }}</div>
            <span class="hubtag">GATEWAY HUB</span>
          </div>

          <!-- Spoke nodes (click opens the link edit dialog; multi-link nodes open a selector) -->
          <div
            v-for="spoke in topology.spokes"
            :key="'node-' + spoke.agentId"
            class="tnode"
            :class="{ 'tnode-click': linksForNode(spoke).length > 0 }"
            :style="`left:${spoke.pctX}%;top:${spoke.pctY}%`"
            :title="nodeTitle(spoke)"
            @click="onNodeClick(spoke)"
          >
            <div class="nb">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6">
                <rect x="3" y="4" width="18" height="7" rx="1.6"/>
                <rect x="3" y="14" width="18" height="6" rx="1.6"/>
                <path d="M7 7.5h.01M7 17h.01"/>
              </svg>
              <span class="ol"></span>
            </div>
            <div class="nn">{{ spoke.name }}</div>
            <div class="nl">{{ spoke.loc }}</div>
          </div>

          <!-- Link selector: shown when a node belongs to multiple links -->
          <div v-if="nodeMenu.open" class="topo-menu-bg" @click="nodeMenu.open = false"></div>
          <div
            v-if="nodeMenu.open"
            class="topo-menu"
            :style="`left:${nodeMenu.pctX}%;top:${nodeMenu.pctY}%`"
          >
            <div class="tm-h">Select connection</div>
            <button
              v-for="l in nodeMenu.links"
              :key="l.id"
              type="button"
              class="tm-i"
              @click.stop="chooseLink(l)"
            >
              <span class="tm-name">{{ l.link_name }}</span>
              <span class="tm-st" :class="l.status === 'connected' ? 'on' : ''">{{ l.status }}</span>
            </button>
          </div>

          <!-- Legend -->
          <div class="topo-legend">
            <span class="li"><span class="sw" style="background:var(--teal)"></span> active tunnel</span>
            <span class="li"><span class="sw" style="background:var(--fg-4)"></span> idle</span>
          </div>
        </div>
      </div>

      <!-- RIGHT: Link Health -->
      <div class="pnl">
        <div class="pnl-h">
          <div class="hl">
            <span class="hi">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
                <path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-6"/>
              </svg>
            </span>
            <h3>Link Health</h3>
          </div>
        </div>
        <div class="sum-list">
          <!-- Tunnels up -->
          <div class="sum-row">
            <span class="si">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M5 12l5 5L20 7"/>
              </svg>
            </span>
            <div class="sm">
              <b>Tunnels up</b>
              <span>handshake &lt; 2 min</span>
            </div>
            <div class="sv">
              <b class="teal">{{ kpis.activeLinks }} / {{ kpis.totalLinks }}</b>
              <span>{{ kpis.totalLinks > 0 ? Math.round((kpis.activeLinks / kpis.totalLinks) * 100) : 0 }}%</span>
            </div>
          </div>
          <!-- Avg latency (WireGuard peer RTT) -->
          <div class="sum-row">
            <span class="si">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M3 12a9 9 0 0 1 15-6.7L21 8"/>
              </svg>
            </span>
            <div class="sm">
              <b>Avg latency</b>
              <span>round-trip</span>
            </div>
            <div class="sv">
              <b>{{ fmtMs(kpis.avgLatency) }}</b>
              <span>WG handshake</span>
            </div>
          </div>
          <!-- Total transferred (WireGuard interface stats) -->
          <div class="sum-row">
            <span class="si">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M7 7h11l-3-3M17 17H6l3 3"/>
              </svg>
            </span>
            <div class="sm">
              <b>Total transferred</b>
              <span>since last restart</span>
            </div>
            <div class="sv">
              <b>{{ fmtBytes(kpis.rxTotal + kpis.txTotal) }}</b>
              <span>↓{{ fmtBytes(kpis.rxTotal) }} ↑{{ fmtBytes(kpis.txTotal) }}</span>
            </div>
          </div>
          <!-- Routed subnets -->
          <div class="sum-row">
            <span class="si">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M9 7H6a3 3 0 0 0 0 6h3M15 7h3a3 3 0 0 1 0 6h-3M8 10h8"/>
              </svg>
            </span>
            <div class="sm">
              <b>Routed subnets</b>
              <span>across all links</span>
            </div>
            <div class="sv">
              <b>{{ kpis.routedSubnets }}</b>
              <span>{{ kpis.connectedSites }} site{{ kpis.connectedSites !== 1 ? 's' : '' }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Site-to-Site Links table -->
    <div class="pnl" style="margin-bottom:0">
      <div class="pnl-h">
        <div class="hl">
          <span class="hi">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
              <path d="M9 7H6a3 3 0 0 0 0 6h3M15 7h3a3 3 0 0 1 0 6h-3M8 10h8"/>
            </svg>
          </span>
          <h3>Site-to-Site Links</h3>
        </div>
      </div>

      <!-- Empty state inside table panel -->
      <div v-if="!loading && links.length === 0" style="padding:48px 20px;text-align:center">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4"
          style="width:40px;height:40px;margin:0 auto 14px;display:block;color:var(--fg-4)">
          <path d="M9 7H6a3 3 0 0 0 0 6h3M15 7h3a3 3 0 0 1 0 6h-3M8 10h8"/>
        </svg>
        <p style="font-family:var(--mono);font-size:13px;color:var(--fg-3);margin:0 0 16px">No site-to-site links yet</p>
        <div style="display:flex;gap:8px;justify-content:center">
          <button @click="showWizard = true" class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" style="display:inline;vertical-align:middle;margin-right:4px" />
            New Link
          </button>
          <button @click="showExternalWizard = true" class="btn btn-sm">
            <ServerStackIcon class="h-4 w-4" style="display:inline;vertical-align:middle;margin-right:4px" />
            Add External Link
          </button>
        </div>
      </div>

      <!-- Loading skeleton -->
      <div v-else-if="loading" style="padding:32px 20px;text-align:center;font-family:var(--mono);font-size:12px;color:var(--fg-4)">
        Loading links…
      </div>

      <!-- Table -->
      <div v-else class="overflow-x-auto"><table class="ltbl">
        <thead>
          <tr>
            <th>Link</th>
            <th>Endpoints</th>
            <th>Routed Subnets</th>
            <th>Latency</th>
            <th>Transfer</th>
            <th>Status</th>
            <th style="text-align:right">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="link in links" :key="link.id">
            <!-- Link name -->
            <td>
              <div class="lpair">
                <span class="lp-i">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
                    <path d="M9 7H6a3 3 0 0 0 0 6h3M15 7h3a3 3 0 0 1 0 6h-3M8 10h8"/>
                  </svg>
                </span>
                <b>{{ link.link_name }}</b>
              </div>
            </td>

            <!-- Endpoints -->
            <td>
              <div class="lroute">
                <span class="ep">
                  {{ link.site_a_hostname }}
                  <span :class="['lrolep', link.server_side === 'a' ? 'server' : 'client']">
                    {{ link.server_side === 'a' ? 'srv' : 'cli' }}
                  </span>
                </span>
                <span class="ar">⇄</span>
                <span class="ep">
                  {{ link.site_b_hostname }}
                  <span :class="['lrolep', link.server_side === 'b' ? 'server' : 'client']">
                    {{ link.server_side === 'b' ? 'srv' : 'cli' }}
                  </span>
                </span>
              </div>
              <div class="lcidr" style="margin-top:5px">{{ link.site_a_subnet }} · {{ link.site_b_subnet }}</div>
            </td>

            <!-- Routed Subnets (compact: count + first, full list on hover) -->
            <td>
              <span v-if="allSubnets(link).length" class="subnet-pill" :title="allSubnets(link).join('\n')">
                <b>{{ allSubnets(link).length }}</b> subnet{{ allSubnets(link).length !== 1 ? 's' : '' }}
                <span class="sn-first">{{ allSubnets(link)[0] }}{{ allSubnets(link).length > 1 ? ' +' + (allSubnets(link).length - 1) : '' }}</span>
              </span>
              <span v-else class="lcidr">—</span>
            </td>

            <!-- Latency (WireGuard peer RTT) -->
            <td class="lcidr" style="color:var(--fg)">{{ fmtMs(link.latency_ms) }}</td>

            <!-- Transfer (WireGuard interface stats) -->
            <td class="lxfer">
              <template v-if="link.rx_bytes || link.tx_bytes">
                <span class="dn">↓{{ fmtBytes(link.rx_bytes) }}</span> <span class="up">↑{{ fmtBytes(link.tx_bytes) }}</span>
              </template>
              <span v-else style="color:var(--fg-4)">—</span>
            </td>

            <!-- Status -->
            <td>
              <span v-if="link.status === 'connected'" class="statp">
                <span class="pdot"></span>
                connected
              </span>
              <span
                v-else
                :style="link.status === 'error'
                  ? 'display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:11px;font-weight:600;color:var(--danger-fg);background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.28);border-radius:9999px;padding:5px 11px'
                  : 'display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:11px;font-weight:600;color:var(--fg-3);background:rgba(255,255,255,.06);border:1px solid var(--line);border-radius:9999px;padding:5px 11px'"
              >
                {{ link.status }}
              </span>
            </td>

            <!-- Actions -->
            <td>
              <div class="lact">
                <button v-if="externalSide(link)" @click="downloadLinkConfig(link)" title="Download device config">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <path d="M12 4v12M7 11l5 5 5-5M5 20h14"/>
                  </svg>
                </button>
                <button @click="openEdit(link)" title="Edit">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <path d="M4 20h4L18 10l-4-4L4 16z"/>
                  </svg>
                </button>
                <button class="del" @click="confirmDelete(link)" title="Delete">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <path d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13"/>
                  </svg>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table></div>
    </div>

    <!-- ── Modals ─────────────────────────────────────────────────────────────── -->

    <!-- Create Wizard Modal (agent <-> agent) -->
    <SiteToSiteLinkWizard
      :is-open="showWizard"
      @close="showWizard = false"
      @created="onCreated"
    />

    <!-- External Link Wizard Modal (agent <-> router / FRITZ!Box) -->
    <SiteToSiteExternalLinkWizard
      :is-open="showExternalWizard"
      @close="showExternalWizard = false"
      @created="onCreated"
    />

    <!-- Edit Modal -->
    <TransitionRoot as="template" :show="showEditModal">
      <Dialog as="div" class="relative z-50" @close="closeEdit">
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
              <DialogPanel class="dlg dlg--lg">
                <!-- Modal Header -->
                <div class="dlg-head">
                  <span class="gi">
                    <PencilIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> EDIT LINK <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ editTarget?.link_name }}</DialogTitle>
                    <p class="sub">Update tunnel addresses, LAN routes and tunnel role</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeEdit">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <!-- Modal Body -->
                <div class="dlg-body space-y-5">
                  <!-- Link Name -->
                  <div>
                    <label class="flabel">Link Name</label>
                    <input v-model="editForm.link_name" type="text" class="inp" placeholder="e.g. HQ-to-Branch" />
                  </div>

                  <!-- Read-only Agent IDs -->
                  <div class="f2">
                    <div>
                      <label class="flabel">Site A Agent (read-only)</label>
                      <div class="inp mono select-all" style="cursor:default">
                        {{ editTarget?.site_a_agent_id }}
                      </div>
                    </div>
                    <div>
                      <label class="flabel">Site B Agent (read-only)</label>
                      <div class="inp mono select-all" style="cursor:default">
                        {{ editTarget?.site_b_agent_id }}
                      </div>
                    </div>
                  </div>

                  <!-- Server/Client Selector -->
                  <div>
                    <label class="flabel">Tunnel Role</label>
                    <p class="fhint" style="margin-top:0;margin-bottom:10px">
                      The server side listens; the client side dials out.
                    </p>
                    <div class="grid grid-cols-2 gap-3">
                      <button
                        type="button"
                        @click="editForm.server_side = 'a'"
                        class="flex flex-col items-start p-3 text-left"
                        :style="editForm.server_side === 'a'
                          ? 'border:2px solid var(--teal);background:rgba(0,205,171,.08);border-radius:12px;cursor:pointer'
                          : 'border:2px solid var(--line-2);background:var(--surface-2);border-radius:12px;cursor:pointer'"
                      >
                        <div class="flex items-center space-x-2 mb-1">
                          <ArrowDownTrayIcon class="h-4 w-4" :style="{ color: editForm.server_side === 'a' ? 'var(--teal)' : 'var(--fg-3)' }" />
                          <span class="text-sm font-semibold" :style="{ color: editForm.server_side === 'a' ? 'var(--teal)' : 'var(--fg)' }">
                            Site A — Server
                          </span>
                        </div>
                        <p class="text-xs" style="color:var(--fg-3)">{{ editTarget?.site_a_hostname || 'Site A' }} listens</p>
                      </button>

                      <button
                        type="button"
                        @click="editForm.server_side = 'b'"
                        class="flex flex-col items-start p-3 text-left"
                        :style="editForm.server_side === 'b'
                          ? 'border:2px solid var(--teal);background:rgba(0,205,171,.08);border-radius:12px;cursor:pointer'
                          : 'border:2px solid var(--line-2);background:var(--surface-2);border-radius:12px;cursor:pointer'"
                      >
                        <div class="flex items-center space-x-2 mb-1">
                          <ArrowDownTrayIcon class="h-4 w-4" :style="{ color: editForm.server_side === 'b' ? 'var(--teal)' : 'var(--fg-3)' }" />
                          <span class="text-sm font-semibold" :style="{ color: editForm.server_side === 'b' ? 'var(--teal)' : 'var(--fg)' }">
                            Site B — Server
                          </span>
                        </div>
                        <p class="text-xs" style="color:var(--fg-3)">{{ editTarget?.site_b_hostname || 'Site B' }} listens</p>
                      </button>
                    </div>
                  </div>

                  <!-- Network Config per Site -->
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Site A -->
                    <div class="space-y-3" style="background:var(--surface-2);border:1px solid var(--line-2);border-radius:12px;padding:16px">
                      <div class="flex items-center space-x-2">
                        <h4 class="text-sm font-semibold" style="color:var(--fg)">
                          {{ editTarget?.site_a_hostname || 'Site A' }}
                        </h4>
                        <span v-if="editForm.server_side === 'a'" class="rb server">Server</span>
                        <span v-else class="rb clients">Client</span>
                      </div>
                      <div>
                        <label class="flabel">Tunnel Address (CIDR)</label>
                        <input v-model="editForm.site_a.tunnel_address" type="text" class="inp mono" placeholder="10.100.50.254/24" />
                        <p class="fhint">
                          This gateway's IP within the shared tunnel network. Both sides must share the same prefix.
                        </p>
                      </div>
                      <NetworkSelector
                        v-model:serverNetworks="editForm.site_a.lan_networks_str"
                        v-model:peerNetworks="editSiteADummy"
                        :hidePeerSection="true"
                        serverLabel="Networks behind this site"
                        serverHelpText="LAN networks reachable through this site that remote agents should route here."
                      />
                    </div>

                    <!-- Site B -->
                    <div class="space-y-3" style="background:var(--surface-2);border:1px solid var(--line-2);border-radius:12px;padding:16px">
                      <div class="flex items-center space-x-2">
                        <h4 class="text-sm font-semibold" style="color:var(--fg)">
                          {{ editTarget?.site_b_hostname || 'Site B' }}
                        </h4>
                        <span v-if="editForm.server_side === 'b'" class="rb server">Server</span>
                        <span v-else class="rb clients">Client</span>
                      </div>
                      <div>
                        <label class="flabel">Tunnel Address (CIDR)</label>
                        <input v-model="editForm.site_b.tunnel_address" type="text" class="inp mono" placeholder="10.100.50.253/24" />
                        <p class="fhint">
                          Must be in the same network as Site A's tunnel address.
                        </p>
                      </div>
                      <NetworkSelector
                        v-model:serverNetworks="editForm.site_b.lan_networks_str"
                        v-model:peerNetworks="editSiteBDummy"
                        :hidePeerSection="true"
                        serverLabel="Networks behind this site"
                        serverHelpText="LAN networks reachable through this site that remote agents should route here."
                      />
                    </div>
                  </div>

                  <!-- Tunnel address validation error -->
                  <div v-if="editTunnelAddressError" class="p-3 rounded-lg"
                    style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3)">
                    <p class="text-sm" style="color:var(--danger-fg)">{{ editTunnelAddressError }}</p>
                  </div>

                  <!-- Advanced Options -->
                  <div class="f2">
                    <div>
                      <label class="flabel">Persistent Keepalive (seconds)</label>
                      <NumberInput v-model="editForm.persistent_keepalive" :min="0" :max="65535" input-class="w-full" />
                    </div>
                    <div>
                      <label class="flabel">MTU</label>
                      <NumberInput v-model="editForm.mtu" :min="576" :max="9000" input-class="w-full" />
                    </div>
                  </div>

                  <!-- Save Error -->
                  <div v-if="editError" class="p-3 rounded-lg"
                    style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3)">
                    <p class="text-sm" style="color:var(--danger-fg)">{{ editError }}</p>
                  </div>
                </div>

                <!-- Modal Footer -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="closeEdit" class="btn btn-ghost">
                      Cancel
                    </button>
                    <button
                      type="button"
                      @click="saveEdit"
                      :disabled="editSaving || !editFormValid"
                      class="btn btn-primary"
                      :class="(editSaving || !editFormValid) ? 'btn-disabled' : ''"
                    >
                      <ArrowPathIcon v-if="editSaving" class="h-4 w-4 animate-spin" />
                      {{ editSaving ? 'Saving...' : 'Save Changes' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <ConfirmationModal
      :is-open="deleteConfirmOpen"
      title="Delete site-to-site link"
      :message="`Delete link &quot;${deleteTarget?.link_name || ''}&quot;? This removes interfaces on both agents.`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDelete"
      @cancel="deleteConfirmOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, onMounted, watch } from 'vue'
import {
  Menu, MenuButton, MenuItem, MenuItems,
  Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot
} from '@headlessui/vue'
import {
  PlusIcon,
  LinkIcon,
  ServerIcon,
  ServerStackIcon,
  ChevronDownIcon,
  ArrowsRightLeftIcon,
  TrashIcon,
  PencilIcon,
  XMarkIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import SiteToSiteLinkWizard from '@/components/connectivity/SiteToSiteLinkWizard.vue'
import SiteToSiteExternalLinkWizard from '@/components/connectivity/SiteToSiteExternalLinkWizard.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import { listLinksMeta, deleteLink, updateLink, type SiteToSiteLink } from '@/services/siteToSiteApi'
import { apiRequest } from '@/config/api'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { useToast } from '@/composables/useToast'

const emit = defineEmits(['count-updated'])

const { success: toastSuccess, error: toastError } = useToast()

const links = ref<SiteToSiteLink[]>([])
const gatewayHostname = ref('') // the Privycs server's own hostname; anchors the topology hub
const loading = ref(true)
const showWizard = ref(false)
const showExternalWizard = ref(false)

const fetchLinks = async () => {
  loading.value = true
  try {
    const meta = await listLinksMeta()
    links.value = meta.links
    gatewayHostname.value = meta.gatewayHostname
    emit('count-updated', links.value.length)
  } catch (err) {
    console.error('Failed to load S2S links:', err)
  } finally {
    loading.value = false
  }
}

const onCreated = () => {
  setTimeout(fetchLinks, 1000)
}

// ── KPI computeds ─────────────────────────────────────────────────────────────

const kpis = computed(() => {
  const ls = links.value
  const activeLinks = ls.filter(l => l.status === 'connected').length
  const totalLinks = ls.length

  // Distinct agent IDs across both sides
  const agentIds = new Set<string>()
  ls.forEach(l => {
    if (l.site_a_agent_id) agentIds.add(l.site_a_agent_id)
    if (l.site_b_agent_id) agentIds.add(l.site_b_agent_id)
  })
  const connectedSites = agentIds.size

  // Total routed subnets
  let routedSubnets = 0
  ls.forEach(l => {
    routedSubnets += (l.site_a_lan_networks || []).length
    routedSubnets += (l.site_b_lan_networks || []).length
  })

  // Live latency + transfer (from the WireGuard peer stats joined by the API)
  const lats = ls.map(l => l.latency_ms).filter((v): v is number => typeof v === 'number' && v > 0)
  const avgLatency = lats.length ? Math.round(lats.reduce((a, b) => a + b, 0) / lats.length) : null
  let rxTotal = 0, txTotal = 0
  ls.forEach(l => { rxTotal += l.rx_bytes || 0; txTotal += l.tx_bytes || 0 })

  return { activeLinks, totalLinks, connectedSites, routedSubnets, avgLatency, rxTotal, txTotal }
})

// Format helpers for the latency / transfer cells.
const fmtMs = (ms?: number | null): string => (typeof ms === 'number' && ms > 0 ? `${Math.round(ms)} ms` : '—')
const allSubnets = (l: SiteToSiteLink): string[] => [...(l.site_a_lan_networks || []), ...(l.site_b_lan_networks || [])]
const fmtBytes = (b?: number): string => {
  if (!b || b <= 0) return '0 B'
  const u = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0, n = b
  while (n >= 1024 && i < u.length - 1) { n /= 1024; i++ }
  return `${n.toFixed(n >= 10 || i === 0 ? 0 : 1)} ${u[i]}`
}

// ── Topology computed ─────────────────────────────────────────────────────────

// SVG viewBox dimensions
const SVG_W = 600
const SVG_H = 420

interface TopoNode {
  agentId: string
  name: string
  loc: string
  svgX: number
  svgY: number
  pctX: number
  pctY: number
  linkId?: string // set for external (non-agent) sides so the node resolves to its link
}

interface TopoEdge {
  linkId: string
  status: string
  x1: number
  y1: number
  x2: number
  y2: number
}

interface Topology {
  hub: TopoNode
  spokes: TopoNode[]
  edges: TopoEdge[] // one per link, between its ACTUAL two endpoints (not hub→spoke)
}

const topology = computed((): Topology => {
  const ls = links.value

  // Derive a friendly node name for an external side from the link name by dropping
  // the OTHER (agent) side's hostname tokens — e.g. "dc3-b" with agent
  // "privycs-hel" yields "VISTA".
  const externalName = (link: SiteToSiteLink, agentHost: string): string => {
    const parts = (link.link_name || '').split(/[-_ /→]+/).filter(Boolean)
    const drop = new Set((agentHost || '').toLowerCase().split(/[-_ ]+/).filter(Boolean))
    const kept = parts.filter(p => !drop.has(p.toLowerCase()))
    return kept.join('-') || link.link_name || tr('Router')
  }

  // ── 1. Distinct nodes + per-link endpoint pairs ──────────────────────────────
  const hostnames = new Map<string, string>() // node id -> display name
  const counts = new Map<string, number>()     // agent id -> link count (hub fallback)
  const linkIdOf = new Map<string, string>()   // external node id -> its link id
  const edgesRaw: Array<{ linkId: string; status: string; aId: string; bId: string }> = []

  const sideNode = (link: SiteToSiteLink, agentId: string, hostname: string, otherHost: string, suffix: string): string => {
    if (agentId) {
      hostnames.set(agentId, hostname || agentId)
      counts.set(agentId, (counts.get(agentId) || 0) + 1)
      return agentId
    }
    const id = `ext:${link.id}:${suffix}`
    hostnames.set(id, externalName(link, otherHost))
    linkIdOf.set(id, link.id)
    return id
  }

  ls.forEach(l => {
    const aHost = l.site_a_hostname || l.site_a_agent_id || ''
    const bHost = l.site_b_hostname || l.site_b_agent_id || ''
    const aId = sideNode(l, l.site_a_agent_id, l.site_a_hostname, bHost, 'a')
    const bId = sideNode(l, l.site_b_agent_id, l.site_b_hostname, aHost, 'b')
    edgesRaw.push({ linkId: l.id, status: l.status, aId, bId })
  })

  // ── 2. Hub = the Privycs server's own agent (by hostname), else busiest agent ─
  let hubId = ''
  if (gatewayHostname.value) {
    for (const [id, hn] of hostnames) {
      if (hn === gatewayHostname.value) { hubId = id; break }
    }
  }
  if (!hubId) {
    let hubCount = 0
    counts.forEach((cnt, id) => { if (cnt > hubCount) { hubCount = cnt; hubId = id } })
  }
  if (!hubId) {
    const first = hostnames.keys().next()
    if (!first.done) hubId = first.value
  }

  // ── 3. Positions: hub at centre, every other node evenly on a circle ─────────
  const hubSvgX = SVG_W / 2
  const hubSvgY = SVG_H / 2
  const pos = new Map<string, { svgX: number; svgY: number }>()
  pos.set(hubId, { svgX: hubSvgX, svgY: hubSvgY })

  const makeNode = (id: string, svgX: number, svgY: number): TopoNode => ({
    agentId: id,
    name: hostnames.get(id) || id,
    loc: id,
    svgX,
    svgY,
    pctX: (svgX / SVG_W) * 100,
    pctY: (svgY / SVG_H) * 100,
    linkId: linkIdOf.get(id)
  })

  const spokeIds = [...hostnames.keys()].filter(id => id !== hubId)
  // Wider than high: names stand below the nodes and would cover the hub.
  const radiusX = SVG_W * 0.42
  const radiusY = SVG_H * 0.4
  const spokes: TopoNode[] = spokeIds.map((id, i) => {
    // Start at the upper-left diagonal (-135°) so spokes sit on 45° axes like the mock
    const angle = (i / Math.max(1, spokeIds.length)) * 2 * Math.PI - Math.PI * 0.75
    const svgX = hubSvgX + radiusX * Math.cos(angle)
    const svgY = hubSvgY + radiusY * Math.sin(angle)
    pos.set(id, { svgX, svgY })
    return makeNode(id, svgX, svgY)
  })

  const hub: TopoNode = makeNode(hubId, hubSvgX, hubSvgY)

  // ── 4. One edge per link, between its ACTUAL endpoints ───────────────────────
  const edges: TopoEdge[] = edgesRaw.map(e => {
    const a = pos.get(e.aId) || { svgX: hubSvgX, svgY: hubSvgY }
    const b = pos.get(e.bId) || { svgX: hubSvgX, svgY: hubSvgY }
    return { linkId: e.linkId, status: e.status, x1: a.svgX, y1: a.svgY, x2: b.svgX, y2: b.svgY }
  })

  return { hub, spokes, edges }
})

// ── Delete ────────────────────────────────────────────────────────────────────

const deleteConfirmOpen = ref(false)
const deleteTarget = ref<SiteToSiteLink | null>(null)

const confirmDelete = (link: SiteToSiteLink) => {
  deleteTarget.value = link
  deleteConfirmOpen.value = true
}

// The external device side is the one without a Privycs agent id. Its generated
// .conf (generate-mode links) can be re-downloaded any time from here.
const externalSide = (link: SiteToSiteLink): '' | 'a' | 'b' =>
  !link.site_a_agent_id ? 'a' : (!link.site_b_agent_id ? 'b' : '')

const downloadLinkConfig = async (link: SiteToSiteLink) => {
  const side = externalSide(link)
  if (!side) return
  try {
    const blob = await apiRequest(`/api/v1/site-to-site/links/${link.id}/config/${side}`, {
      responseType: 'blob',
    })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${(link.link_name || 'site-to-site').replace(/[^a-zA-Z0-9_-]/g, '_')}.conf`
    a.click()
    URL.revokeObjectURL(url)
  } catch (e: any) {
    toastError(e?.message || tr('Download failed'))
  }
}

const executeDelete = async () => {
  deleteConfirmOpen.value = false
  const t = deleteTarget.value
  if (!t) return
  try {
    await deleteLink(t.id)
    await fetchLinks()
  } catch (err: any) {
    console.error('Failed to delete link:', err)
  } finally {
    deleteTarget.value = null
  }
}

// ── Edit ──────────────────────────────────────────────────────────────────────

const showEditModal = ref(false)
const editTarget = ref<SiteToSiteLink | null>(null)
const editSaving = ref(false)
const editError = ref('')

// Throwaway dummy refs — NetworkSelector requires a peerNetworks binding but
// the peer-half is unused in the S2S edit context.
const editSiteADummy = ref('')
const editSiteBDummy = ref('')

// Parse a comma-separated CIDR string into a clean string array.
const parseCIDRList = (raw: string): string[] =>
  (raw || '').split(',').map(s => s.trim()).filter(s => s.length > 0)

// Lightweight CIDR parser shared by validation.
interface ParsedCIDR {
  networkAddr: string
  prefix: number
  hostIp: string
}

const parseCIDR = (cidr: string): ParsedCIDR | null => {
  const match = cidr.trim().match(/^(\d{1,3}(?:\.\d{1,3}){3})\/(\d{1,2})$/)
  if (!match) return null
  const parts = match[1].split('.').map(Number)
  const prefix = parseInt(match[2], 10)
  if (parts.some(p => p > 255) || prefix > 32) return null

  const ipInt = (parts[0] << 24) | (parts[1] << 16) | (parts[2] << 8) | parts[3]
  const mask = prefix === 0 ? 0 : (~0 << (32 - prefix)) >>> 0
  const networkInt = (ipInt & mask) >>> 0
  const networkAddr = [
    (networkInt >>> 24) & 0xff,
    (networkInt >>> 16) & 0xff,
    (networkInt >>> 8) & 0xff,
    networkInt & 0xff
  ].join('.')
  return { networkAddr, prefix, hostIp: match[1] }
}

interface EditForm {
  link_name: string
  server_side: 'a' | 'b'
  site_a: { tunnel_address: string; lan_networks_str: string }
  site_b: { tunnel_address: string; lan_networks_str: string }
  persistent_keepalive: number | null
  mtu: number | null
}

const editForm = ref<EditForm>({
  link_name: '',
  server_side: 'a',
  site_a: { tunnel_address: '', lan_networks_str: '' },
  site_b: { tunnel_address: '', lan_networks_str: '' },
  persistent_keepalive: null,
  mtu: null
})

// Same CIDR cross-check as in the wizard.
const editTunnelAddressError = computed((): string => {
  const a = editForm.value.site_a.tunnel_address.trim()
  const b = editForm.value.site_b.tunnel_address.trim()
  if (!a || !b) return ''
  const pa = parseCIDR(a)
  const pb = parseCIDR(b)
  if (!pa) return tr('Site A tunnel address is not a valid CIDR (e.g. 10.100.50.254/24).')
  if (!pb) return tr('Site B tunnel address is not a valid CIDR (e.g. 10.100.50.253/24).')
  if (pa.prefix !== pb.prefix) return tr('Prefix lengths differ (/{0} vs /{1}). Both sides must use the same tunnel network.', [pa.prefix, pb.prefix])
  if (pa.networkAddr !== pb.networkAddr) return tr('Network addresses differ ({0}/{1} vs {2}/{3}). Both tunnel addresses must be in the same network.', [pa.networkAddr, pa.prefix, pb.networkAddr, pb.prefix])
  if (pa.hostIp === pb.hostIp) return tr('Both sites have the same host IP. Each gateway needs a distinct IP within the tunnel network.')
  return ''
})

const editFormValid = computed(() =>
  editForm.value.link_name.trim() !== '' &&
  editForm.value.site_a.tunnel_address.trim() !== '' &&
  editForm.value.site_b.tunnel_address.trim() !== '' &&
  editTunnelAddressError.value === ''
)

// Resolve the (non-deleted) link a topology spoke node represents, so clicking
// the node opens that link's edit dialog.
// All non-deleted links a topology node belongs to. An agent node can be part of
// several links (e.g. a hub agent, or HEL in both DC1-DC3 and dc3-b); an
// external node maps to exactly its one link.
const linksForNode = (node: TopoNode): SiteToSiteLink[] =>
  links.value.filter(l =>
    l.status !== 'deleted' &&
    (node.linkId
      ? l.id === node.linkId
      : (l.site_a_agent_id === node.agentId || l.site_b_agent_id === node.agentId)))

const linkForNode = (node: TopoNode): SiteToSiteLink | undefined => linksForNode(node)[0]

// Selector popover for nodes that belong to more than one link.
const nodeMenu = ref<{ open: boolean; links: SiteToSiteLink[]; pctX: number; pctY: number }>({
  open: false, links: [], pctX: 0, pctY: 0
})

const onNodeClick = (node: TopoNode) => {
  const ls = linksForNode(node)
  if (ls.length === 0) return
  if (ls.length === 1) {
    nodeMenu.value.open = false
    openEdit(ls[0])
    return
  }
  nodeMenu.value = { open: true, links: ls, pctX: node.pctX, pctY: node.pctY }
}

const chooseLink = (l: SiteToSiteLink) => {
  nodeMenu.value.open = false
  openEdit(l)
}

const nodeTitle = (node: TopoNode): string => {
  const ls = linksForNode(node)
  if (ls.length === 0) return ''
  if (ls.length === 1) return tr('Edit {0}', [ls[0].link_name])
  return tr('{0} connections — click to choose', [ls.length])
}

const openEdit = (link: SiteToSiteLink) => {
  editTarget.value = link
  editError.value = ''
  editSiteADummy.value = ''
  editSiteBDummy.value = ''
  const lanA = Array.isArray(link.site_a_lan_networks) ? link.site_a_lan_networks.join(', ') : ''
  const lanB = Array.isArray(link.site_b_lan_networks) ? link.site_b_lan_networks.join(', ') : ''
  editForm.value = {
    link_name: link.link_name,
    // backend stores the tunnel address in site_a_subnet / site_b_subnet
    server_side: link.server_side ?? 'a',
    site_a: {
      tunnel_address: link.site_a_subnet,
      lan_networks_str: lanA
    },
    site_b: {
      tunnel_address: link.site_b_subnet,
      lan_networks_str: lanB
    },
    persistent_keepalive: link.persistent_keepalive ?? 25,
    mtu: link.mtu ?? 1420
  }
  showEditModal.value = true
}

const closeEdit = () => {
  if (editSaving.value) return
  showEditModal.value = false
  editTarget.value = null
  editError.value = ''
}

const saveEdit = async () => {
  if (!editTarget.value || !editFormValid.value) return
  editSaving.value = true
  editError.value = ''
  try {
    await updateLink(editTarget.value.id, {
      link_name: editForm.value.link_name.trim(),
      server_side: editForm.value.server_side,
      site_a: {
        tunnel_address: editForm.value.site_a.tunnel_address.trim(),
        lan_networks: parseCIDRList(editForm.value.site_a.lan_networks_str)
      },
      site_b: {
        tunnel_address: editForm.value.site_b.tunnel_address.trim(),
        lan_networks: parseCIDRList(editForm.value.site_b.lan_networks_str)
      },
      ...(editForm.value.persistent_keepalive !== null && { persistent_keepalive: editForm.value.persistent_keepalive }),
      ...(editForm.value.mtu !== null && { mtu: editForm.value.mtu })
    })
    toastSuccess(tr('Link updated successfully'))
    showEditModal.value = false
    editTarget.value = null
    await fetchLinks()
  } catch (err: any) {
    const msg = err?.message || tr('Failed to save changes')
    editError.value = msg
    toastError(msg)
  } finally {
    editSaving.value = false
  }
}

// ── Lifecycle ─────────────────────────────────────────────────────────────────

watch(() => links.value.length, (count) => {
  emit('count-updated', count)
})

onMounted(fetchLinks)

defineExpose({ refresh: fetchLinks })
</script>

<style scoped>
.s2s-wrap {
  padding-bottom: 8px;
}

/* ── verbatim from /tmp/s2s.css ─────────────────────────────────────────── */
.dx-live{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--ok-fg);border:1px solid rgba(34,197,94,.3);background:rgba(34,197,94,.1);border-radius:9999px;padding:7px 13px}
.dx-live .pdot{width:7px;height:7px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 8px var(--ok-fg);animation:pulse 2.4s infinite}

.s2s-kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:18px}
.s2s-kpi{position:relative;border:1px solid var(--line);border-radius:16px;background:var(--card);padding:16px 18px;overflow:hidden;transition:border-color .3s,box-shadow .3s,transform .3s}
.s2s-kpi::before{content:"";position:absolute;top:-40%;right:-20%;width:160px;height:160px;border-radius:50%;background:radial-gradient(circle,rgba(0,205,171,.18),transparent 65%);opacity:0;transition:opacity .35s;pointer-events:none}
.s2s-kpi:hover{border-color:var(--line-teal);transform:translateY(-3px);box-shadow:0 18px 40px -22px rgba(0,205,171,.45)}
.s2s-kpi:hover::before{opacity:1}
.s2s-kpi .top{display:flex;align-items:center;justify-content:space-between;position:relative}
.s2s-kpi .l{font-family:var(--mono);font-size:10.5px;letter-spacing:.07em;text-transform:uppercase;color:var(--fg-3)}
.s2s-kpi .mk{width:30px;height:30px;border-radius:9px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.s2s-kpi .mk svg{width:16px;height:16px}
.s2s-kpi .v{font-size:28px;font-weight:700;letter-spacing:-.025em;margin-top:12px;line-height:1;position:relative}
.s2s-kpi .v.teal{color:var(--teal)}
.s2s-kpi .acc{position:absolute;left:0;right:0;bottom:0;height:3px;background:linear-gradient(90deg,var(--teal),transparent)}

.t2{display:grid;grid-template-columns:1.35fr 1fr;gap:18px;margin-bottom:18px}
.pnl{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden}
.pnl-h{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:16px 20px;border-bottom:1px solid var(--line)}
.pnl-h .hl{display:flex;align-items:center;gap:10px}
.pnl-h .hi{width:30px;height:30px;border-radius:9px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.pnl-h .hi svg{width:16px;height:16px}
.pnl-h h3{font-size:15px;font-weight:700;margin:0}
.pnl-h .sub{font-family:var(--mono);font-size:11px;color:var(--fg-3)}

.topo{position:relative;height:420px;overflow:hidden;background:radial-gradient(120% 130% at 50% 30%,rgba(0,205,171,.05),transparent 60%)}
.topo .grid{position:absolute;inset:0;background-image:radial-gradient(rgba(255,255,255,.045) 1px,transparent 1px);background-size:28px 28px;-webkit-mask:radial-gradient(ellipse 80% 70% at 50% 45%,#000 30%,transparent 80%);mask:radial-gradient(ellipse 80% 70% at 50% 45%,#000 30%,transparent 80%)}
.topo svg{position:absolute;inset:0;width:100%;height:100%}
.tnode{position:absolute;transform:translate(-50%,-50%);text-align:center;cursor:pointer;z-index:3;transition:.2s}
.tnode:hover{transform:translate(-50%,-50%) scale(1.05)}
.tnode-click:hover .nb{border-color:var(--line-teal);box-shadow:0 0 0 4px rgba(0,205,171,.12)}
.tnode .nb{width:64px;height:64px;border-radius:18px;margin:0 auto 9px;display:flex;align-items:center;justify-content:center;border:1px solid var(--line-2);background:var(--surface-3);position:relative}
.tnode.hub .nb{width:78px;height:78px;border-radius:22px;border-color:var(--line-teal);background:radial-gradient(circle at 50% 35%,rgba(0,205,171,.18),rgba(0,205,171,.04));box-shadow:0 0 0 6px rgba(0,205,171,.07),0 14px 40px -16px rgba(0,205,171,.6)}
.tnode .nb svg{position:static;width:30px;height:30px;color:var(--fg-2)}
.tnode.hub .nb svg{width:36px;height:36px;color:var(--teal)}
.tnode .nb .ol{position:absolute;right:-2px;bottom:-2px;width:15px;height:15px;border-radius:50%;background:var(--ok-fg);border:3px solid var(--card);box-shadow:0 0 7px var(--ok-fg)}
.tnode .nn{font-family:var(--mono);font-size:13px;font-weight:700;color:var(--fg)}
.tnode.hub .nn{font-size:14px}
.tnode .nl{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);margin-top:3px}
.tnode .hubtag{display:inline-block;font-family:var(--mono);font-size:9px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.12);border:1px solid var(--line-teal);border-radius:6px;padding:2px 8px;margin-top:7px}
.tlat{position:absolute;transform:translate(-50%,-50%);z-index:2;font-family:var(--mono);font-size:10px;color:var(--teal);background:var(--card);border:1px solid var(--line-teal);border-radius:7px;padding:2px 8px;white-space:nowrap}
.topo-legend{position:absolute;left:16px;bottom:14px;z-index:4;display:flex;gap:16px;font-family:var(--mono);font-size:10.5px;color:var(--fg-3)}
.topo-legend .li{display:inline-flex;align-items:center;gap:6px}
.topo-legend .li .sw{width:14px;height:3px;border-radius:2px}

/* Link selector popover for multi-link nodes */
.topo-menu-bg{position:absolute;inset:0;z-index:9}
.topo-menu{position:absolute;transform:translate(-50%,10px);z-index:10;min-width:190px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 18px 50px -12px rgba(0,0,0,.45);padding:6px;text-align:left}
.topo-menu .tm-h{font-family:var(--mono);font-size:9.5px;font-weight:600;letter-spacing:.14em;text-transform:uppercase;color:var(--fg-4);padding:6px 8px 5px}
.topo-menu .tm-i{display:flex;align-items:center;justify-content:space-between;gap:10px;width:100%;background:transparent;border:0;border-radius:8px;padding:7px 8px;cursor:pointer;color:var(--fg);font-size:12.5px}
.topo-menu .tm-i:hover{background:var(--surface-3)}
.topo-menu .tm-name{font-family:var(--mono);font-weight:600}
.topo-menu .tm-st{font-family:var(--mono);font-size:9.5px;color:var(--fg-4);text-transform:uppercase;letter-spacing:.1em}
.topo-menu .tm-st.on{color:var(--ok-fg)}

.sum-list{display:flex;flex-direction:column}
.sum-row{display:flex;align-items:center;gap:12px;padding:15px 20px;border-bottom:1px solid var(--line)}
.sum-row:last-child{border-bottom:0}
.sum-row .si{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.sum-row .si svg{width:17px;height:17px}
.sum-row .sm{flex:1;min-width:0}
.sum-row .sm b{font-size:14px;font-weight:600;display:block}
.sum-row .sm span{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.sum-row .sv{text-align:right;flex:none}
.sum-row .sv b{font-family:var(--mono);font-size:15px;font-weight:700;color:var(--fg)}
.sum-row .sv b.teal{color:var(--teal)}
.sum-row .sv span{font-family:var(--mono);font-size:10px;color:var(--fg-4);display:block;margin-top:2px}

.ltbl{width:100%;border-collapse:collapse;font-size:13px}
.ltbl thead th{text-align:left;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;padding:12px 20px;border-bottom:1px solid var(--line)}
.ltbl tbody td{padding:15px 20px;border-bottom:1px solid rgba(255,255,255,.05);vertical-align:middle}
.ltbl tbody tr:last-child td{border-bottom:0}
.ltbl tbody tr:hover td{background:rgba(255,255,255,.02)}
.lpair{display:flex;align-items:center;gap:10px}
.lpair .lp-i{width:30px;height:30px;border-radius:9px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.lpair .lp-i svg{width:16px;height:16px}
.lpair b{font-family:var(--mono);font-size:13.5px;font-weight:700}
.lroute{display:flex;align-items:center;gap:11px;font-family:var(--mono);font-size:12px;color:var(--fg-2)}
.lroute .ep{color:var(--fg)}.lroute .ar{color:var(--teal)}
.lrolep{font-family:var(--mono);font-size:9.5px;font-weight:600;padding:2px 7px;border-radius:6px;margin-left:6px}
.lrolep.server{color:#9b9df5;background:rgba(99,102,241,.14)}
.lrolep.client{color:var(--teal);background:rgba(0,205,171,.1)}
.lcidr{font-family:var(--mono);font-size:11px;color:var(--fg-3)}
.subnet-pill{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:11px;color:var(--fg-3);cursor:default;white-space:nowrap}
.subnet-pill b{color:var(--teal);font-weight:700}
.subnet-pill .sn-first{color:var(--fg-4);overflow:hidden;text-overflow:ellipsis;max-width:150px}
.statp{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:11px;font-weight:600;color:var(--ok-fg);background:rgba(34,197,94,.1);border:1px solid rgba(34,197,94,.28);border-radius:9999px;padding:5px 11px}
.statp .pdot{width:6px;height:6px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 6px var(--ok-fg)}
.lxfer{font-family:var(--mono);font-size:12px}.lxfer .dn{color:var(--teal)}.lxfer .up{color:#f5b942}
.lact{display:flex;gap:4px;justify-content:flex-end}
.lact button{width:30px;height:30px;border-radius:8px;border:1px solid var(--line);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.lact button:hover{border-color:var(--line-teal);color:var(--teal)}
.lact button.del:hover{border-color:rgba(238,66,61,.4);color:var(--danger-fg)}
.lact button svg{width:14px;height:14px}

@media(max-width:1100px){.t2{grid-template-columns:1fr}.topo{height:360px}}
</style>
