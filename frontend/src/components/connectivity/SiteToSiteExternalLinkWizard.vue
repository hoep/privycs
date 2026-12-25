<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-screen items-center justify-center p-4">
      <div class="fixed inset-0 bg-black/60" @click="closeIfIdle"></div>
      <div class="relative rounded-2xl bg-surface border border-border shadow-2xl w-full max-w-4xl">
        <!-- Header -->
        <div class="px-6 pt-5 pb-4 border-b border-border flex items-start justify-between">
          <div>
            <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ ADD EXTERNAL LINK ]</div>
            <h3 class="text-[17px] font-semibold text-text">External Site-to-Site Link</h3>
            <p class="text-[13px] text-text-secondary mt-1">Connect a Privycs agent to a standard router or a FRITZ!Box</p>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-1">
              <span v-for="s in 3" :key="s" :class="['w-2 h-2 rounded-full transition-colors', step >= s ? 'bg-primary-600' : 'bg-surface-tertiary']"></span>
            </div>
            <button v-if="step < 4" @click="close" class="text-text-secondary hover:text-text transition-colors">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </div>

        <!-- Step 1: Agent + device type -->
        <div v-if="step === 1" class="p-6 space-y-5">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Local: Privycs agent -->
            <div class="space-y-2">
              <label class="block text-sm font-medium text-text">Privycs Agent (local side)</label>
              <Menu as="div" class="relative">
                <MenuButton class="inline-flex w-full justify-between rounded-lg bg-surface px-4 py-2.5 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary transition-colors">
                  <div class="flex items-center space-x-2">
                    <span class="w-2 h-2 rounded-full bg-success-500"></span>
                    <span>{{ selectedAgent?.agent_id || 'Select agent...' }}</span>
                  </div>
                  <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                </MenuButton>
                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-lg bg-surface border border-border shadow-lg max-h-60 overflow-y-auto">
                    <div class="py-1">
                      <MenuItem v-for="agent in sortedAgents" :key="agent.agent_id" v-slot="{ active }">
                        <button @click="form.agent_id = agent.agent_id"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center justify-between px-4 py-2 text-sm w-full text-left']">
                          <div class="flex items-center space-x-2">
                            <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'h-4 w-4']" />
                            <span class="font-medium">{{ agent.agent_id }}</span>
                          </div>
                          <span class="text-xs text-text-tertiary font-mono">{{ agent.public_ip }}</span>
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
              <p v-if="selectedAgent?.public_ip" class="text-xs text-text-tertiary font-mono">{{ selectedAgent.public_ip }}</p>
            </div>

            <!-- Remote: external device type -->
            <div class="space-y-2">
              <label class="block text-sm font-medium text-text">Remote device (external side)</label>
              <div class="grid grid-cols-2 gap-1.5">
                <button v-for="t in deviceTypes" :key="t.value" type="button" @click="form.device_type = t.value"
                  :class="['flex flex-col items-center gap-1 py-3 rounded-lg border text-xs font-medium transition-colors',
                    form.device_type === t.value ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300' : 'border-border bg-surface text-text-secondary hover:bg-surface-tertiary']">
                  <component :is="t.icon" class="h-5 w-5" />
                  {{ t.label }}
                </button>
              </div>
              <p class="text-xs text-text-tertiary">{{ deviceHint(form.device_type) }}</p>
            </div>
          </div>

          <div class="flex justify-end">
            <button @click="step = 2" :disabled="!form.agent_id"
              :class="[form.agent_id ? 'bg-primary-600 text-white hover:bg-primary-700' : 'bg-surface-tertiary text-text-tertiary cursor-not-allowed', 'px-4 py-2 rounded-lg text-sm font-medium transition-colors']">
              Next
            </button>
          </div>
        </div>

        <!-- Step 2: Configure -->
        <div v-if="step === 2" class="p-6 space-y-5">
          <div>
            <label class="block text-sm font-medium text-text mb-1">Link Name</label>
            <input v-model="form.link_name" type="text" placeholder="e.g. HQ-to-FRITZBox"
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Persistent Keepalive (seconds)</label>
              <NumberInput v-model="form.persistent_keepalive" :min="0" :max="65535" input-class="w-full" />
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1">MTU</label>
              <NumberInput v-model="form.mtu" :min="576" :max="9000" input-class="w-full" />
            </div>
          </div>

          <!-- Role: who listens -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Tunnel Role — who listens?</label>
            <p class="text-xs text-text-secondary mb-3">
              The server side listens; the client dials out and sends keepalives. A device behind CGNAT (typical FRITZ!Box) should be the CLIENT.
            </p>
            <div class="grid grid-cols-2 gap-3">
              <button type="button" @click="form.server = 'agent'"
                :class="['flex flex-col items-start p-4 rounded-lg border-2 transition-colors text-left',
                  form.server === 'agent' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border bg-surface hover:bg-surface-tertiary']">
                <div class="flex items-center space-x-2 mb-1">
                  <ServerIcon :class="['h-5 w-5', form.server === 'agent' ? 'text-primary-600 dark:text-primary-400' : 'text-text-secondary']" />
                  <span :class="['text-sm font-semibold', form.server === 'agent' ? 'text-primary-700 dark:text-primary-300' : 'text-text']">Agent listens</span>
                </div>
                <p class="text-xs text-text-secondary">{{ selectedAgent?.hostname || 'The agent' }} is the server; the device dials in.</p>
              </button>
              <button type="button" @click="form.server = 'device'"
                :class="['flex flex-col items-start p-4 rounded-lg border-2 transition-colors text-left',
                  form.server === 'device' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border bg-surface hover:bg-surface-tertiary']">
                <div class="flex items-center space-x-2 mb-1">
                  <component :is="deviceIcon(form.device_type)" :class="['h-5 w-5', form.server === 'device' ? 'text-primary-600 dark:text-primary-400' : 'text-text-secondary']" />
                  <span :class="['text-sm font-semibold', form.server === 'device' ? 'text-primary-700 dark:text-primary-300' : 'text-text']">Device listens</span>
                </div>
                <p class="text-xs text-text-secondary">The device is the server; Privycs dials it (needs a reachable endpoint).</p>
              </button>
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Agent card -->
            <div class="p-4 bg-surface-secondary rounded-lg space-y-3">
              <div class="flex items-center space-x-2">
                <h4 class="text-sm font-semibold text-text">{{ selectedAgent?.hostname || 'Agent' }}</h4>
                <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="form.server === 'agent' ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300' : 'bg-surface-tertiary text-text-secondary'">{{ form.server === 'agent' ? 'Server' : 'Client' }}</span>
              </div>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Agent tunnel address (CIDR)</label>
                <input v-model="form.agent_tunnel_address" type="text" placeholder="10.100.51.1/24"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
                <p class="mt-1 text-xs text-text-tertiary">The agent's WireGuard interface IP. The device routes this /32 through the tunnel.</p>
              </div>
              <NetworkSelector
                v-model:serverNetworks="form.agent_lan_str"
                v-model:peerNetworks="agentDummy"
                :hidePeerSection="true"
                serverLabel="Networks behind the agent"
                serverHelpText="LAN networks reachable through the agent that the device should route here."
              />
            </div>

            <!-- Device card -->
            <div class="p-4 bg-surface-secondary rounded-lg space-y-3">
              <div class="flex items-center space-x-2">
                <h4 class="text-sm font-semibold text-text">{{ form.device_type === 'fritzbox' ? 'FRITZ!Box' : 'Router' }}</h4>
                <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="form.server === 'device' ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300' : 'bg-surface-tertiary text-text-secondary'">{{ form.server === 'device' ? 'Server' : 'Client' }}</span>
              </div>
              <!-- Device interface address: only the generate flow renders the device's [Interface]. -->
              <div v-if="form.direction === 'generate'">
                <label class="block text-xs font-medium text-text-secondary mb-1">{{ form.device_type === 'fritzbox' ? 'FRITZ!Box LAN address (CIDR)' : 'Device tunnel address (CIDR)' }}</label>
                <input v-model="form.device_address" type="text" :placeholder="form.device_type === 'fritzbox' ? '192.168.178.1/24' : '10.100.51.2/24'"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
                <p class="mt-1 text-xs text-text-tertiary">{{ form.device_type === 'fritzbox' ? "The box's OWN LAN IP — suppresses its internal NAT. NOT a tunnel /32." : "The device's WireGuard interface address." }}</p>
              </div>

              <!-- Direction toggle (role-aware): agent-listens => generate; device-listens => upload -->
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Configuration</label>
                <div class="grid grid-cols-2 gap-1.5">
                  <template v-if="form.server === 'agent'">
                    <!-- 'generate' mints a fresh device keypair + downloadable full .conf
                         (fresh FRITZ!Box on an empty slot). 'manual' uses the device's OWN
                         public key and yields a single downloadable [Peer] block to add to an
                         existing FRITZ!Box (or other router) without a key conflict. -->
                    <button type="button" @click="form.direction = 'generate'"
                      :class="['py-1.5 rounded text-xs font-medium border transition-colors', form.direction === 'generate' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300' : 'border-border text-text-secondary hover:bg-surface-tertiary']">Generate config</button>
                    <button type="button" @click="form.direction = 'manual'"
                      :class="['py-1.5 rounded text-xs font-medium border transition-colors', form.direction === 'manual' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300' : 'border-border text-text-secondary hover:bg-surface-tertiary']">{{ form.device_type === 'fritzbox' ? 'Add peer (box keeps key)' : 'I have a public key' }}</button>
                  </template>
                  <template v-else>
                    <button type="button" @click="form.direction = 'upload'"
                      :class="['py-1.5 rounded text-xs font-medium border transition-colors', form.direction === 'upload' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300' : 'border-border text-text-secondary hover:bg-surface-tertiary']">Upload router config</button>
                    <button type="button" @click="form.direction = 'manual'"
                      :class="['py-1.5 rounded text-xs font-medium border transition-colors', form.direction === 'manual' ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300' : 'border-border text-text-secondary hover:bg-surface-tertiary']">Enter manually</button>
                  </template>
                </div>
                <p class="mt-1 text-xs text-text-tertiary">{{ directionHint }}</p>
              </div>

              <!-- Upload: parse the router's exported .conf and adopt it onto the agent. -->
              <div v-if="form.direction === 'upload'">
                <label class="block text-xs font-medium text-text-secondary mb-1">Router WireGuard config (.conf)</label>
                <input type="file" accept=".conf,text/plain" @change="onConfUpload"
                  class="w-full text-xs text-text-secondary file:mr-3 file:py-1.5 file:px-3 file:rounded file:border-0 file:text-xs file:font-medium file:bg-primary-600 file:text-white hover:file:bg-primary-700" />
                <p v-if="form.uploaded_name && !uploadError" class="mt-1 text-xs text-success-600 dark:text-success-400">Loaded {{ form.uploaded_name }} — peer key, endpoint and the agent's adopted key were extracted.</p>
                <p v-if="uploadError" class="mt-1 text-xs text-error-600 dark:text-error-400">{{ uploadError }}</p>
              </div>

              <!-- Manual: enter the device public key. -->
              <div v-if="form.direction === 'manual'">
                <label class="block text-xs font-medium text-text-secondary mb-1">Device public key</label>
                <input v-model="form.device_public_key" type="text" placeholder="base64 WireGuard public key"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm font-mono ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
              </div>

              <!-- Device endpoint. Required when the device is the server (the agent
                   dials it). When the AGENT is the server it is OPTIONAL and enables
                   HYBRID mode: if the device is also reachable, the agent ALSO dials
                   it, so the tunnel comes up from either side. -->
              <div v-if="form.server === 'device' || form.device_type === 'fritzbox'">
                <label class="block text-xs font-medium text-text-secondary mb-1">
                  {{ form.device_type === 'fritzbox' ? 'MyFRITZ! endpoint (host:port)' : 'Device endpoint (host:port)' }}
                  <span v-if="form.server !== 'device'" class="text-text-tertiary font-normal">— optional, enables hybrid</span>
                </label>
                <input v-model="form.device_endpoint" type="text" :placeholder="form.device_type === 'fritzbox' ? 'xxxx.myfritz.net:51820' : 'router.example.com:51820'"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm font-mono ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
                <p class="mt-1 text-xs text-text-tertiary">
                  {{ form.server === 'device'
                    ? (form.direction === 'upload' ? 'Taken from the uploaded config; edit if needed.' : 'The device listens; Privycs dials this endpoint.')
                    : 'Hybrid: if the device is reachable (MyFRITZ!/DynDNS + open WireGuard port), the agent also dials it — bidirectional, more reliable handshake. Leave blank if the device only dials out.' }}
                </p>
              </div>

              <!-- Networks behind the device (pre-filled from an uploaded config's AllowedIPs). -->
              <NetworkSelector
                v-model:serverNetworks="form.device_lan_str"
                v-model:peerNetworks="deviceDummy"
                :hidePeerSection="true"
                serverLabel="Networks behind the device"
                serverHelpText="LAN networks reachable through the device that the agent should route there."
              />

              <div v-if="form.device_type === 'fritzbox'" class="rounded border border-border bg-surface p-2.5 text-[11px] text-text-secondary leading-relaxed">
                <p class="font-medium text-text mb-0.5">FRITZ!Box notes</p>
                <p v-if="form.direction === 'generate'"><b>Recommended for FRITZ!Box.</b> FRITZ!OS sets up site-to-site only by <b>importing a .conf</b> (Benutzerdefinierte Einrichtung) — it does NOT generate its own keys, it adopts the PrivateKey from the file. So: download this .conf, and on the box first <b>delete any existing WireGuard connection</b> (empty slot), then import — otherwise FRITZ!OS rejects it with "a key pair already exists". The .conf stays re-downloadable from the links list. Behind CGNAT keep the box as CLIENT.</p>
                <p v-else>Note: the FRITZ!Box has <b>no manual peer entry</b> — it only imports a .conf and takes the keypair from that file. The public-key flow fits routers like pfSense/OpenWrt, not FRITZ!OS. For a FRITZ!Box use <b>Generate config</b> above.</p>
              </div>
            </div>
          </div>

          <div v-if="step2Error" class="p-3 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg text-sm text-error-700 dark:text-error-300">
            {{ step2Error }}
          </div>

          <div class="flex justify-between">
            <button @click="step = 1" class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">Back</button>
            <button @click="step = 3" :disabled="!canProceedStep2"
              :class="[canProceedStep2 ? 'bg-primary-600 text-white hover:bg-primary-700' : 'bg-surface-tertiary text-text-tertiary cursor-not-allowed', 'px-4 py-2 rounded-lg text-sm font-medium transition-colors']">Next</button>
          </div>
        </div>

        <!-- Step 3: Review -->
        <div v-if="step === 3" class="p-6 space-y-5">
          <div class="text-center mb-4">
            <h4 class="text-base font-semibold text-text">{{ form.link_name || 'External Link' }}</h4>
          </div>
          <div class="flex items-center justify-center space-x-4 py-4">
            <div class="text-center p-4 bg-surface-secondary rounded-lg min-w-[150px]">
              <ServerIcon class="h-8 w-8 text-primary-600 dark:text-primary-400 mx-auto mb-2" />
              <p class="text-sm font-semibold text-text">{{ selectedAgent?.hostname }}</p>
              <p class="text-xs text-text-secondary font-mono">{{ form.agent_tunnel_address }}</p>
              <span class="mt-1 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="form.server === 'agent' ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300' : 'bg-surface-tertiary text-text-secondary'">{{ form.server === 'agent' ? 'Server' : 'Client' }}</span>
            </div>
            <div class="flex flex-col items-center">
              <ArrowsRightLeftIcon class="h-8 w-8 text-success-500" />
              <span class="text-xs text-text-tertiary mt-1">WireGuard</span>
            </div>
            <div class="text-center p-4 bg-surface-secondary rounded-lg min-w-[150px]">
              <component :is="deviceIcon(form.device_type)" class="h-8 w-8 text-primary-600 dark:text-primary-400 mx-auto mb-2" />
              <p class="text-sm font-semibold text-text">{{ form.device_type === 'fritzbox' ? 'FRITZ!Box' : 'Router' }}</p>
              <p class="text-xs text-text-secondary font-mono">{{ form.device_address }}</p>
              <span class="mt-1 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium" :class="form.server === 'device' ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300' : 'bg-surface-tertiary text-text-secondary'">{{ form.server === 'device' ? 'Server' : 'Client' }}</span>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-4 text-xs">
            <div class="p-3 bg-surface-secondary rounded-lg">
              <p class="font-medium text-text-secondary mb-1">{{ selectedAgent?.hostname }} routes to:</p>
              <p v-for="n in parseCIDRList(form.device_lan_str)" :key="n" class="font-mono text-text">{{ n }}</p>
              <p v-if="!parseCIDRList(form.device_lan_str).length" class="text-text-tertiary italic">No device LAN networks specified</p>
            </div>
            <div class="p-3 bg-surface-secondary rounded-lg">
              <p class="font-medium text-text-secondary mb-1">Device routes to:</p>
              <p v-for="n in parseCIDRList(form.agent_lan_str)" :key="n" class="font-mono text-text">{{ n }}</p>
              <p v-if="!parseCIDRList(form.agent_lan_str).length" class="text-text-tertiary italic">No agent LAN networks specified</p>
            </div>
          </div>
          <div class="flex justify-between">
            <button @click="step = 2" class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">Back</button>
            <button @click="deploy" class="px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">Deploy Link</button>
          </div>
        </div>

        <!-- Step 4: Deploy / Result -->
        <div v-if="step === 4" class="p-6 space-y-5">
          <div>
            <div class="flex items-center justify-between mb-1">
              <span class="text-sm font-medium text-text">{{ deployLabel }}</span>
            </div>
            <div class="h-2.5 bg-surface-tertiary rounded-full overflow-hidden">
              <div class="h-full rounded-full transition-all duration-500"
                :class="deployStatus === 'error' ? 'bg-error-500' : deployStatus === 'connected' ? 'bg-success-500' : 'bg-primary-600'"
                :style="{ width: deployProgress + '%' }"></div>
            </div>
          </div>

          <div class="space-y-2">
            <div v-for="ds in deploySteps" :key="ds.id" class="flex items-center space-x-3 py-1.5">
              <CheckCircleIcon v-if="ds.done" class="h-5 w-5 text-success-500 flex-shrink-0" />
              <ArrowPathIcon v-else-if="ds.active" class="h-5 w-5 text-primary-500 animate-spin flex-shrink-0" />
              <XCircleIcon v-else-if="ds.error" class="h-5 w-5 text-error-500 flex-shrink-0" />
              <div v-else class="h-5 w-5 rounded-full border-2 border-border flex-shrink-0"></div>
              <span :class="[ds.active ? 'text-text font-medium' : ds.done ? 'text-success-600 dark:text-success-400' : ds.error ? 'text-error-600' : 'text-text-tertiary', 'text-sm']">{{ ds.label }}</span>
            </div>
          </div>

          <!-- Generated config to import -->
          <div v-if="deployStatus !== 'error' && form.direction === 'generate'" class="rounded-lg border border-border bg-surface-secondary p-4">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-2">
                <component :is="deviceIcon(form.device_type)" class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                <span class="text-sm font-semibold text-text">{{ form.device_type === 'fritzbox' ? 'FRITZ!Box' : 'Router' }} config ready</span>
              </div>
              <button @click="downloadConfig" class="inline-flex items-center gap-1.5 px-3 py-1.5 bg-primary-600 text-white rounded-lg text-xs font-medium hover:bg-primary-700 transition-colors">
                <ArrowDownTrayIcon class="h-4 w-4" /> Download .conf
              </button>
            </div>
            <!-- The router dials this endpoint; an internal address only works
                 from inside the same network. -->
            <div v-if="endpointWarning" class="mt-3 rounded-lg border border-warning-300 bg-warning-50 dark:bg-warning-900/20 dark:border-warning-700 p-3 text-xs text-warning-800 dark:text-warning-200" role="alert">
              {{ endpointWarning }}
            </div>
            <div v-if="form.device_type === 'fritzbox'" class="mt-3 text-xs text-text-secondary space-y-1">
              <p class="font-medium text-text">FRITZ!Box import (FRITZ!OS 7.50+):</p>
              <p>1. Internet → Freigaben → VPN (WireGuard) → <em>Verbindung hinzufügen</em> → <em>Datei importieren</em>.</p>
              <p>2. Import the downloaded <span class="font-mono">.conf</span> as-is — do not edit it. FRITZ!OS is strict about the file format.</p>
              <p>3. Leave the box's own DNS/Address untouched; the file already uses the box LAN IP in <span class="font-mono">Address</span>.</p>
            </div>
            <div v-else class="mt-3 text-xs text-text-secondary">Import the downloaded <span class="font-mono">.conf</span> into your router's WireGuard configuration.</div>
          </div>

          <!-- Upload: router config applied to the agent -->
          <div v-if="deployStatus !== 'error' && form.direction === 'upload'" class="rounded-lg border border-border bg-surface-secondary p-4 text-xs text-text-secondary">
            <p class="font-medium text-text mb-1">Router config applied to the agent</p>
            <p>The agent adopted the identity from the uploaded config and added the router as its peer. The router already trusts this key, so the tunnel comes up once the agent dials {{ form.device_endpoint || 'the router' }} — no changes needed on the router.</p>
          </div>

          <!-- Manual: finish device side -->
          <div v-if="deployStatus !== 'error' && form.direction === 'manual'" class="rounded-lg border border-border bg-surface-secondary p-4 text-xs text-text-secondary">
            <p class="font-medium text-text mb-1">Finish the device side manually</p>
            <p>Open the link's detail view to copy the Privycs interface public key and add it as a peer on your device, with AllowedIPs covering the agent tunnel IP and its LAN networks.</p>
          </div>

          <div v-if="deployError" class="p-3 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg">
            <p class="text-sm text-error-700 dark:text-error-300">{{ deployError }}</p>
          </div>

          <div v-if="['connected', 'ready', 'error'].includes(deployStatus)" class="flex justify-end">
            <button @click="close" :class="[deployStatus === 'error' ? 'bg-error-600 hover:bg-error-700' : 'bg-success-600 hover:bg-success-700', 'px-4 py-2 text-white rounded-lg text-sm font-medium transition-colors']">
              {{ deployStatus === 'error' ? 'Close' : 'Done' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, onMounted, watch, h, type Component } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  XMarkIcon, ChevronUpDownIcon, ServerIcon, ServerStackIcon,
  ArrowsRightLeftIcon, CheckCircleIcon, ArrowPathIcon, XCircleIcon, ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import {
  createQuickLink, getAvailableAgents, suggestSubnet, getLink, downloadExternalConfig, fetchExternalConfig,
  type AvailableAgent, type SiteConfig
} from '@/services/siteToSiteApi'
import { isInternalAddress, endpointHost } from '@/utils/ipValidation'
import { useToast } from '@/composables/useToast'

type DeviceType = 'standard' | 'fritzbox'

const props = defineProps<{ isOpen: boolean }>()
const emit = defineEmits(['close', 'created'])

const step = ref(1)
const agents = ref<AvailableAgent[]>([])
const agentDummy = ref('')
const deviceDummy = ref('')

// Inline FRITZ!Box glyph (no Heroicon brand mark); class/size arrive via attrs.
const FritzIcon: Component = (_props: any, { attrs }: any) => h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': '1.6', ...attrs }, [
  h('rect', { x: 3, y: 13, width: 18, height: 7, rx: 1.5 }),
  h('path', { d: 'M7 13V9a5 5 0 0 1 10 0v4' }),
  h('circle', { cx: 7.5, cy: 16.5, r: 0.9, fill: 'currentColor', stroke: 'none' }),
  h('path', { d: 'M11 16.5h6' })
])

const deviceTypes: { value: DeviceType; label: string; icon: Component }[] = [
  { value: 'standard', label: tr('Standard Router'), icon: ServerStackIcon },
  { value: 'fritzbox', label: tr('FRITZ!Box'), icon: FritzIcon }
]
const deviceIcon = (t: DeviceType): Component => t === 'fritzbox' ? FritzIcon : ServerStackIcon
const deviceHint = (t: DeviceType): string => t === 'fritzbox'
  ? tr('FRITZ!Box — special, picky .conf handling (FRITZ!OS 7.50+).')
  : tr('Generic WireGuard router (UniFi, OPNsense, pfSense, …).')

const parseCIDRList = (raw: string): string[] => (raw || '').split(',').map(s => s.trim()).filter(s => s.length > 0)
const isCIDR = (s: string): boolean => /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/.test(s.trim())

const form = ref({
  agent_id: '',
  device_type: 'fritzbox' as DeviceType,
  link_name: '',
  server: 'agent' as 'agent' | 'device',
  persistent_keepalive: 25,
  mtu: 1420,
  agent_tunnel_address: '',
  agent_lan_str: '',
  device_address: '',
  device_lan_str: '',
  direction: 'generate' as 'generate' | 'manual' | 'upload',
  device_public_key: '',
  device_endpoint: '',
  // Agent-as-client upload: the key the agent adopts from the router's .conf.
  agent_private_key: '',
  // The PresharedKey of the uploaded .conf: the router already uses it.
  agent_preshared_key: '',
  uploaded_name: ''
})
const uploadError = ref('')

// Parse a WireGuard .conf exported by a router: we need the router ([Peer]) public
// key + endpoint + AllowedIPs, and the identity ([Interface]) the router minted for
// us (private key + address) so the agent can adopt it.
const parseWgConf = (text: string) => {
  const out = { ifacePrivate: '', ifaceAddress: '', peerPublic: '', peerPreshared: '', peerEndpoint: '', peerAllowed: [] as string[] }
  let section = ''
  for (let raw of text.split(/\r?\n/)) {
    let line = raw.trim()
    if (!line || line.startsWith('#') || line.startsWith(';')) continue
    if (line.startsWith('[')) {
      const end = line.indexOf(']')
      if (end > 1) { section = line.slice(1, end).trim().toLowerCase(); continue }
    }
    const eq = line.indexOf('=')
    if (eq < 0) continue
    const key = line.slice(0, eq).trim().toLowerCase()
    let val = line.slice(eq + 1).trim()
    const ci = val.search(/[#;]/); if (ci >= 0) val = val.slice(0, ci).trim()
    if (section === 'interface') {
      if (key === 'privatekey') out.ifacePrivate = val
      else if (key === 'address') out.ifaceAddress = val.split(',')[0].trim()
    } else if (section === 'peer') {
      if (key === 'publickey') out.peerPublic = val
      else if (key === 'presharedkey') out.peerPreshared = val
      else if (key === 'endpoint') out.peerEndpoint = val
      else if (key === 'allowedips') out.peerAllowed = val.split(',').map(s => s.trim()).filter(Boolean)
    }
  }
  return out
}

const onConfUpload = async (e: Event) => {
  uploadError.value = ''
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  try {
    const text = await file.text()
    const p = parseWgConf(text)
    if (!p.peerPublic) { uploadError.value = tr('No [Peer] PublicKey found — is this a WireGuard config exported by the router?'); return }
    form.value.uploaded_name = file.name
    form.value.agent_private_key = p.ifacePrivate
    form.value.agent_preshared_key = p.peerPreshared
    if (p.ifaceAddress) form.value.agent_tunnel_address = p.ifaceAddress
    form.value.device_public_key = p.peerPublic
    form.value.device_endpoint = p.peerEndpoint
    // The router's AllowedIPs are the networks reachable behind it; drop a default
    // route if present so site-to-site stays scoped (user can re-add).
    form.value.device_lan_str = p.peerAllowed.filter(n => n !== '0.0.0.0/0' && n !== '::/0').join(', ')
  } catch (err) {
    uploadError.value = tr('Could not read the file.')
  }
}

const selectedAgent = computed(() => agents.value.find(a => a.agent_id === form.value.agent_id))
const sortedAgents = computed(() => [...agents.value].sort((a, b) =>
  String(a.agent_id).localeCompare(String(b.agent_id), undefined, { sensitivity: 'base', numeric: true })))

const directionHint = computed((): string => {
  if (form.value.direction === 'generate') return tr('We generate a ready-to-import .conf for the device to download.')
  if (form.value.direction === 'upload') return tr("Upload the config the router exported for this peer; we apply it to the agent (no key exchange needed).")
  return tr('Provide the device public key; add the Privycs key on the device yourself.')
})

const step2Error = computed((): string => {
  if (form.value.agent_tunnel_address.trim() && !isCIDR(form.value.agent_tunnel_address)) {
    return tr('Agent tunnel address must be a CIDR (e.g. 10.100.51.1/24).')
  }
  // The device interface address is only rendered (and thus required as a CIDR) in
  // the generate flow; manual/upload describe the device by its public key instead.
  if (form.value.direction === 'generate' && form.value.device_address.trim() && !isCIDR(form.value.device_address)) {
    return form.value.device_type === 'fritzbox'
      ? tr('FRITZ!Box LAN address must be a CIDR (e.g. 192.168.178.1/24).')
      : tr('Device tunnel address must be a CIDR (e.g. 10.100.51.2/24).')
  }
  return ''
})

const canProceedStep2 = computed(() => {
  if (form.value.link_name.trim() === '') return false
  if (!isCIDR(form.value.agent_tunnel_address)) return false
  if (step2Error.value) return false
  if (form.value.direction === 'generate' && !isCIDR(form.value.device_address)) return false
  if (form.value.direction === 'manual' && !form.value.device_public_key.trim()) return false
  if (form.value.direction === 'upload' && (!form.value.device_public_key.trim() || !form.value.agent_private_key.trim())) return false
  // When the device is the server (agent dials it) we need its reachable endpoint.
  if (form.value.server === 'device' && !form.value.device_endpoint.trim()) return false
  return true
})

// deploy state
const deployStatus = ref('')
const deployProgress = ref(0)
const deployLabel = ref('Preparing...')
const deployError = ref('')
const createdLinkId = ref('')
const deploySteps = ref<{ id: string; label: string; done: boolean; active: boolean; error: boolean }[]>([])

const setSteps = () => {
  deploySteps.value = [
    { id: 'submit', label: tr('Submitting link'), done: false, active: false, error: false },
    { id: 'agent', label: tr('Configuring {0}', [selectedAgent.value?.hostname || tr('agent')]), done: false, active: false, error: false },
    { id: 'device', label: form.value.direction === 'generate' ? tr('Generating device config') : form.value.direction === 'upload' ? tr('Applying router config to agent') : tr('Registering device peer'), done: false, active: false, error: false },
    { id: 'finalize', label: tr('Finalizing'), done: false, active: false, error: false }
  ]
}
const advance = (idx: number, pct: number, label: string) => {
  deploySteps.value.forEach((s, i) => {
    if (i < idx) { s.done = true; s.active = false } else if (i === idx) { s.active = true; s.done = false } else { s.active = false; s.done = false }
  })
  deployProgress.value = pct
  deployLabel.value = label
}

// The agent maps to site_a; the external device maps to site_b. server_side 'a'
// = agent listens, 'b' = device listens.
const buildPayload = () => {
  const agentSide: SiteConfig = {
    agent_id: form.value.agent_id,
    tunnel_address: form.value.agent_tunnel_address.trim(),
    lan_networks: parseCIDRList(form.value.agent_lan_str)
  }
  // Generate => empty public_key (backend mints a device keypair + downloadable
  // .conf). Manual/upload => supply the device public key (no config generated).
  const usesDeviceKey = form.value.direction !== 'generate'
  const deviceSide: SiteConfig = {
    agent_id: '', tunnel_address: '', lan_networks: parseCIDRList(form.value.device_lan_str),
    endpoint_type: form.value.device_type,
    public_key: usesDeviceKey ? form.value.device_public_key.trim() : '',
    endpoint: form.value.device_endpoint.trim(),
    device_address: form.value.direction === 'generate' ? form.value.device_address.trim() : ''
  }
  // Upload => the agent adopts the private key the router minted for it.
  if (form.value.direction === 'upload' && form.value.agent_private_key.trim()) {
    agentSide.private_key = form.value.agent_private_key.trim()
    if (form.value.agent_preshared_key.trim()) agentSide.preshared_key = form.value.agent_preshared_key.trim()
  }
  return {
    site_a: agentSide,
    site_b: deviceSide,
    server_side: (form.value.server === 'agent' ? 'a' : 'b') as 'a' | 'b',
    link_name: form.value.link_name.trim(),
    persistent_keepalive: form.value.persistent_keepalive,
    mtu: form.value.mtu
  }
}

const deploy = async () => {
  step.value = 4
  setSteps()
  deployStatus.value = 'deploying'
  advance(0, 8, tr('Submitting link...'))
  try {
    const response = await createQuickLink(buildPayload())
    createdLinkId.value = response.link_id
    advance(1, 30, tr('Configuring {0}...', [selectedAgent.value?.hostname || tr('agent')]))

    let attempts = 0
    const maxAttempts = 20
    const poll = setInterval(async () => {
      attempts++
      try {
        const link = await getLink(createdLinkId.value)
        if (link.status === 'error') {
          clearInterval(poll)
          deployError.value = link.error_message || tr('Deployment failed')
          deployStatus.value = 'error'
          const a = deploySteps.value.find(s => s.active)
          if (a) { a.error = true; a.active = false }
          return
        }
        if (link.status === 'connected') {
          clearInterval(poll)
          deploySteps.value.forEach(s => { s.done = true; s.active = false })
          deployProgress.value = 100
          deployLabel.value = tr('Tunnel established')
          deployStatus.value = 'connected'
          emit('created')
          return
        }
        // 'deploying' — the agent side is up; present the result so the user can
        // import the device config (no handshake before that).
        if (attempts >= 2) {
          clearInterval(poll)
          deploySteps.value.forEach(s => { s.done = true; s.active = false })
          deployProgress.value = 100
          deployLabel.value = tr('Agent side ready — configure the device below')
          deployStatus.value = 'ready'
          emit('created')
          return
        }
        advance(2, 60, tr('Configuring device...'))
        if (attempts >= maxAttempts) {
          clearInterval(poll)
          deploySteps.value.forEach(s => { s.done = true; s.active = false })
          deployProgress.value = 100
          deployLabel.value = tr('Link created')
          deployStatus.value = 'ready'
          emit('created')
        }
      } catch { /* keep polling */ }
    }, 2000)
  } catch (err: any) {
    deployError.value = err.message || tr('Failed to start deployment')
    deployStatus.value = 'error'
    const a = deploySteps.value.find(s => s.active)
    if (a) { a.error = true; a.active = false }
  }
}

const { showToast } = useToast()

const downloadConfig = async () => {
  try {
    const base = (form.value.link_name.trim() || 'external-link').replace(/[^a-zA-Z0-9._-]/g, '-')
    await downloadExternalConfig(createdLinkId.value, 'b', `${base}-${form.value.device_type}.conf`)
  } catch (err: any) {
    console.error('Failed to download config:', err)
    showToast(tr('Failed to download the configuration: {0}', [(err?.message || tr('Unknown error'))]), 'error')
  }
}

// The generated .conf tells the router where to reach the agent. When the site
// has no public address, that is the address the gateway sees the agent at,
// often an internal one a router elsewhere cannot reach: say so before the
// download instead of leaving the operator with a tunnel that never connects.
const endpointWarning = ref('')
const checkConfigEndpoint = async () => {
  endpointWarning.value = ''
  if (form.value.direction !== 'generate' || !createdLinkId.value) return
  try {
    const text = await fetchExternalConfig(createdLinkId.value, 'b')
    const endpoint = ((text.match(/^Endpoint\s*=\s*(.+)$/m) || [])[1] || '').trim()
    const host = endpointHost(endpoint)
    if (host && isInternalAddress(host)) {
      endpointWarning.value = tr('The router will connect to {0}, an internal address. A router outside that network cannot reach it. Set the site\'s public IPv4, IPv6 or FQDN under Sites > the site > Configuration > Endpoints, then create the link again.', [endpoint])
    }
  } catch { /* the download button reports errors itself */ }
}
watch(deployStatus, (status) => {
  if (status === 'ready' || status === 'connected') checkConfigEndpoint()
})

const resetState = () => {
  step.value = 1
  endpointWarning.value = ''
  form.value = {
    agent_id: '', device_type: 'fritzbox', link_name: '', server: 'agent',
    persistent_keepalive: 25, mtu: 1420,
    agent_tunnel_address: '', agent_lan_str: '', device_address: '', device_lan_str: '',
    direction: 'generate', device_public_key: '', device_endpoint: '',
    agent_private_key: '', agent_preshared_key: '', uploaded_name: ''
  }
  uploadError.value = ''
  agentDummy.value = ''
  deployStatus.value = ''
  deployProgress.value = 0
  deployLabel.value = 'Preparing...'
  deployError.value = ''
  createdLinkId.value = ''
  deploySteps.value = []
}

const close = () => { resetState(); emit('close') }
const closeIfIdle = () => { if (step.value < 4 || ['connected', 'ready', 'error'].includes(deployStatus.value)) close() }

const loadData = async () => {
  // Fetch agents independently: a failing suggest-subnet must never leave the agent
  // dropdown empty (the two were coupled, which could blank the list on any hiccup).
  try {
    agents.value = await getAvailableAgents()
  } catch (err) {
    console.error('Failed to load agents:', err)
  }
  try {
    const suggested = await suggestSubnet()
    const slashIdx = suggested.indexOf('/')
    const ipPart = slashIdx >= 0 ? suggested.slice(0, slashIdx) : suggested
    const prefix = slashIdx >= 0 ? suggested.slice(slashIdx + 1) : '24'
    const octets = ipPart.split('.')
    if (octets.length === 4) {
      form.value.agent_tunnel_address = `${octets.slice(0, 3).join('.')}.1/${prefix}`
    }
  } catch (err) {
    console.error('Failed to load suggested subnet:', err)
  }
}

// Role drives the default direction: agent listens -> generate a device config;
// device listens (agent dials it) -> upload the router's exported config.
watch(() => form.value.server, (role) => {
  form.value.direction = role === 'device' ? 'upload' : 'generate'
})

watch(() => props.isOpen, (open) => { if (open) { resetState(); loadData() } })
onMounted(() => { if (props.isOpen) loadData() })
</script>
