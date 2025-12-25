<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white mb-2">Firewall Configuration</h2>
      <p class="text-gray-600 dark:text-gray-400">
        Configure firewall security rules for this server
      </p>
    </div>

    <!-- Confirmation Modal for Rule Removal -->
    <ConfirmationModal
      :isOpen="showRemoveModal"
      title="Remove Firewall Rule"
      message="Remove this rule from the system? This will take effect immediately."
      confirmText="Remove"
      cancelText="Cancel"
      variant="danger"
      @confirm="confirmRemoveRule"
      @cancel="cancelRemoveRule"
    />

    <div class="space-y-6">

      <!-- NAT Info Box -->
      <div class="bg-secondary-50 dark:bg-secondary-900/20 border border-secondary-200 dark:border-secondary-800 rounded-lg p-4">
        <div class="flex items-start space-x-3">
          <svg class="w-5 h-5 text-secondary-600 dark:text-secondary-400 mt-0.5 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z"/>
          </svg>
          <div class="flex-1">
            <h3 class="text-sm font-semibold text-secondary-900 dark:text-secondary-200 mb-1">
              NAT Rules for VPN Servers
            </h3>
            <p class="text-xs text-secondary-800 dark:text-secondary-300">
              NAT rules (MASQUERADE, FORWARD) should be configured in the <strong>VPN Interface</strong> using
              <code class="bg-secondary-100 dark:bg-secondary-900/40 px-1 rounded">PostUp</code> and
              <code class="bg-secondary-100 dark:bg-secondary-900/40 px-1 rounded">PreDown</code> scripts.
            </p>
            <p class="text-xs text-secondary-700 dark:text-secondary-400 mt-2">
              Navigate to: <strong>Interfaces → [Interface Name] → Edit → Advanced Settings</strong>
            </p>
          </div>
        </div>
      </div>

      <!-- Active Rules Display (Read-Only System State) -->
      <div class="bg-success-50 dark:bg-success-900/20 border border-success-200 dark:border-success-800 rounded-lg overflow-hidden">
        <button
          @click="showActiveRules = !showActiveRules"
          class="w-full px-4 py-3 flex items-center justify-between hover:bg-success-100 dark:hover:bg-success-900/30 transition-colors"
        >
          <div class="flex items-start space-x-3">
            <ShieldCheckIcon class="w-5 h-5 text-success-600 dark:text-success-400 mt-0.5 flex-shrink-0" />
            <div class="text-left">
              <h3 class="text-sm font-semibold text-success-900 dark:text-success-200">
                Active iptables Rules (System State)
              </h3>
              <p class="text-xs text-success-800 dark:text-success-300 mt-0.5">
                Currently running firewall rules - {{ activeRulesData.ipv4_rules.length }} IPv4, {{ activeRulesData.ipv6_rules.length }} IPv6 rules
                <span v-if="activeRulesData.last_updated" class="text-success-700 dark:text-success-400">
                  • Last updated: {{ new Date(activeRulesData.last_updated).toLocaleString() }}
                </span>
              </p>
            </div>
          </div>
          <svg
            :class="['w-5 h-5 text-success-600 dark:text-success-400 transition-transform', showActiveRules ? 'rotate-180' : '']"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
        </button>

        <div v-if="showActiveRules" class="p-4 border-t border-success-200 dark:border-success-800 bg-white dark:bg-gray-900">
          <!-- Active IPv4 Rules -->
          <div v-if="activeRulesData.ipv4_rules.length > 0" class="mb-6">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Active IPv4 Rules</h4>
            <div class="space-y-2">
              <div
                v-for="(rule, index) in activeRulesData.ipv4_rules"
                :key="index"
                class="p-3 bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded"
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="flex-1">
                    <div class="flex items-center space-x-2 mb-1">
                      <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200">
                        {{ rule.chain }}
                      </span>
                      <span :class="[
                        'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
                        rule.action === 'ACCEPT' ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200' :
                        rule.action === 'DROP' ? 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200' :
                        'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
                      ]">
                        {{ rule.action }}
                      </span>
                      <span v-if="rule.protocol" class="text-xs text-gray-600 dark:text-gray-400">
                        {{ rule.protocol }}
                      </span>
                      <span v-if="rule.destination_port" class="text-xs text-gray-600 dark:text-gray-400">
                        port {{ rule.destination_port }}
                      </span>
                    </div>
                    <code class="text-xs text-gray-900 dark:text-gray-100 font-mono block mt-1">
                      {{ rule.rule || generateRulePreview(rule, 'iptables') }}
                    </code>
                    <p v-if="rule.comment" class="text-xs text-gray-500 dark:text-gray-400 mt-1 italic">
                      {{ rule.comment }}
                    </p>
                  </div>
                  <div class="flex flex-col gap-1.5">
                    <button
                      @click="adoptActiveRule(rule, 'ipv4')"
                      class="px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300 bg-success-50 dark:bg-success-900/30 hover:bg-success-100 dark:hover:bg-success-900/50 border border-success-300 dark:border-success-700 rounded transition-colors whitespace-nowrap"
                      title="Add this rule to desired configuration"
                    >
                      Adopt to Config
                    </button>
                    <button
                      @click="removeActiveRule(rule, 'ipv4', index)"
                      class="px-2 py-1 text-xs font-medium text-error-700 dark:text-error-300 bg-error-50 dark:bg-error-900/30 hover:bg-error-100 dark:hover:bg-error-900/50 border border-error-300 dark:border-error-700 rounded transition-colors whitespace-nowrap"
                      title="Remove this rule from system"
                    >
                      Remove
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Active IPv6 Rules -->
          <div v-if="activeRulesData.ipv6_rules.length > 0">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Active IPv6 Rules</h4>
            <div class="space-y-2">
              <div
                v-for="(rule, index) in activeRulesData.ipv6_rules"
                :key="index"
                class="p-3 bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded"
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="flex-1">
                    <div class="flex items-center space-x-2 mb-1">
                      <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200">
                        {{ rule.chain }}
                      </span>
                      <span :class="[
                        'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
                        rule.action === 'ACCEPT' ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200' :
                        rule.action === 'DROP' ? 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200' :
                        'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
                      ]">
                        {{ rule.action }}
                      </span>
                      <span v-if="rule.protocol" class="text-xs text-gray-600 dark:text-gray-400">
                        {{ rule.protocol }}
                      </span>
                      <span v-if="rule.destination_port" class="text-xs text-gray-600 dark:text-gray-400">
                        port {{ rule.destination_port }}
                      </span>
                    </div>
                    <code class="text-xs text-gray-900 dark:text-gray-100 font-mono block mt-1">
                      {{ rule.rule || generateRulePreview(rule, 'ip6tables') }}
                    </code>
                    <p v-if="rule.comment" class="text-xs text-gray-500 dark:text-gray-400 mt-1 italic">
                      {{ rule.comment }}
                    </p>
                  </div>
                  <div class="flex flex-col gap-1.5">
                    <button
                      @click="adoptActiveRule(rule, 'ipv6')"
                      class="px-2 py-1 text-xs font-medium text-success-700 dark:text-success-300 bg-success-50 dark:bg-success-900/30 hover:bg-success-100 dark:hover:bg-success-900/50 border border-success-300 dark:border-success-700 rounded transition-colors whitespace-nowrap"
                      title="Add this rule to desired configuration"
                    >
                      Adopt to Config
                    </button>
                    <button
                      @click="removeActiveRule(rule, 'ipv6', index)"
                      class="px-2 py-1 text-xs font-medium text-error-700 dark:text-error-300 bg-error-50 dark:bg-error-900/30 hover:bg-error-100 dark:hover:bg-error-900/50 border border-error-300 dark:border-error-700 rounded transition-colors whitespace-nowrap"
                      title="Remove this rule from system"
                    >
                      Remove
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- No Active Rules -->
          <div v-if="activeRulesData.ipv4_rules.length === 0 && activeRulesData.ipv6_rules.length === 0" class="text-center py-8">
            <p class="text-sm text-gray-500 dark:text-gray-400">
              No active firewall rules detected. Configure and save rules below to apply them.
            </p>
          </div>
        </div>
      </div>

      <!-- Firewall Rules -->
      <div>
        <div class="bg-info-50 dark:bg-info-900/20 border border-info-200 dark:border-info-800 rounded-lg p-4 mb-4">
          <div class="flex items-start space-x-3">
            <svg class="w-5 h-5 text-info-600 dark:text-info-400 mt-0.5 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z"/>
            </svg>
            <div>
              <h4 class="text-sm font-semibold text-info-900 dark:text-info-200 mb-1">Firewall Configuration</h4>
              <p class="text-xs text-info-800 dark:text-info-300">
                Configure iptables firewall rules for IPv4 and IPv6. <strong>Make sure to configure SSH access rules to prevent lockout!</strong>
              </p>
            </div>
          </div>
        </div>

        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Firewall Rules</h3>

        <!-- iptables IPv4 Rules -->
        <div class="mb-6">
          <div class="flex items-center justify-between mb-3">
            <label class="block text-sm font-medium text-gray-900 dark:text-white">
              IPv4 Rules
            </label>
            <button
              @click="addIPv4Rule"
              type="button"
              class="inline-flex items-center px-3 py-1 text-xs font-medium text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20 rounded-md transition-colors"
            >
              <span class="mr-1">+</span> Add Rule
            </button>
          </div>
          <div class="space-y-3">
            <div
              v-for="(rule, index) in firewallConfigData.iptables.ipv4_rules"
              :key="index"
              class="p-4 bg-gray-50 dark:bg-gray-900 border border-gray-200 dark:border-gray-700 rounded-lg"
            >
              <div class="space-y-3">
                <!-- Row 1: Chain, Action, Protocol -->
                <div class="grid grid-cols-3 gap-2">
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Chain</label>
                    <select
                      v-model="rule.chain"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    >
                      <option value="INPUT">INPUT</option>
                      <option value="FORWARD">FORWARD</option>
                      <option value="OUTPUT">OUTPUT</option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Action</label>
                    <select
                      v-model="rule.action"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    >
                      <option value="ACCEPT">ACCEPT</option>
                      <option value="DROP">DROP</option>
                      <option value="REJECT">REJECT</option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Protocol</label>
                    <select
                      v-model="rule.protocol"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    >
                      <option value="">All</option>
                      <option value="tcp">TCP</option>
                      <option value="udp">UDP</option>
                      <option value="icmp">ICMP</option>
                    </select>
                  </div>
                </div>

                <!-- Row 2: Source, Destination -->
                <div class="grid grid-cols-2 gap-2">
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Source IP/Subnet</label>
                    <input
                      v-model="rule.source"
                      type="text"
                      placeholder="0.0.0.0/0 (any)"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Destination IP/Subnet</label>
                    <input
                      v-model="rule.destination"
                      type="text"
                      placeholder="0.0.0.0/0 (any)"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                </div>

                <!-- Row 3: Ports -->
                <div class="grid grid-cols-2 gap-2">
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Source Port</label>
                    <input
                      v-model="rule.source_port"
                      type="text"
                      placeholder="e.g. 1024:65535"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Destination Port</label>
                    <input
                      v-model="rule.destination_port"
                      type="text"
                      placeholder="e.g. 22 or 8000:9000"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                </div>

                <!-- Row 4: Interfaces (optional) -->
                <div class="grid grid-cols-2 gap-2">
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">In-Interface (optional)</label>
                    <input
                      v-model="rule.in_interface"
                      type="text"
                      placeholder="e.g. eth0, wg0"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Out-Interface (optional)</label>
                    <input
                      v-model="rule.out_interface"
                      type="text"
                      placeholder="e.g. eth0, wg0"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                </div>

                <!-- Row 5: Comment and Delete Button -->
                <div class="flex items-end space-x-2">
                  <div class="flex-1">
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Comment (optional)</label>
                    <input
                      v-model="rule.comment"
                      type="text"
                      placeholder="Rule description"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                  <button
                    @click="removeIPv4Rule(index)"
                    type="button"
                    class="px-3 py-1.5 text-xs font-medium text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-md transition-colors border border-error-300 dark:border-error-600"
                  >
                    Delete
                  </button>
                </div>

                <!-- Generated Rule Preview -->
                <div class="mt-2 p-2 bg-gray-100 dark:bg-gray-800 rounded border border-gray-300 dark:border-gray-600">
                  <p class="text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Generated Rule:</p>
                  <code class="text-xs text-gray-900 dark:text-white font-mono">{{ generateRulePreview(rule, 'iptables') }}</code>
                </div>
              </div>
            </div>
            <p v-if="firewallConfigData.iptables.ipv4_rules.length === 0" class="text-sm text-gray-500 dark:text-gray-400 italic">
              No IPv4 firewall rules configured
            </p>
          </div>
        </div>

        <!-- iptables IPv6 Rules -->
        <div>
          <div class="flex items-center justify-between mb-3">
            <label class="block text-sm font-medium text-gray-900 dark:text-white">
              IPv6 Rules
            </label>
            <button
              @click="addIPv6Rule"
              type="button"
              class="inline-flex items-center px-3 py-1 text-xs font-medium text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20 rounded-md transition-colors"
            >
              <span class="mr-1">+</span> Add Rule
            </button>
          </div>
          <div class="space-y-3">
            <div
              v-for="(rule, index) in firewallConfigData.iptables.ipv6_rules"
              :key="index"
              class="p-4 bg-gray-50 dark:bg-gray-900 border border-gray-200 dark:border-gray-700 rounded-lg"
            >
              <div class="space-y-3">
                <!-- Row 1: Chain, Action, Protocol -->
                <div class="grid grid-cols-3 gap-2">
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Chain</label>
                    <select
                      v-model="rule.chain"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    >
                      <option value="INPUT">INPUT</option>
                      <option value="FORWARD">FORWARD</option>
                      <option value="OUTPUT">OUTPUT</option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Action</label>
                    <select
                      v-model="rule.action"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    >
                      <option value="ACCEPT">ACCEPT</option>
                      <option value="DROP">DROP</option>
                      <option value="REJECT">REJECT</option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Protocol</label>
                    <select
                      v-model="rule.protocol"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    >
                      <option value="">All</option>
                      <option value="tcp">TCP</option>
                      <option value="udp">UDP</option>
                      <option value="icmpv6">ICMPv6</option>
                    </select>
                  </div>
                </div>

                <!-- Row 2: Source, Destination -->
                <div class="grid grid-cols-2 gap-2">
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Source IP/Subnet</label>
                    <input
                      v-model="rule.source"
                      type="text"
                      placeholder="::/0 (any)"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Destination IP/Subnet</label>
                    <input
                      v-model="rule.destination"
                      type="text"
                      placeholder="::/0 (any)"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                </div>

                <!-- Row 3: Ports -->
                <div class="grid grid-cols-2 gap-2">
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Source Port</label>
                    <input
                      v-model="rule.source_port"
                      type="text"
                      placeholder="e.g. 1024:65535"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Destination Port</label>
                    <input
                      v-model="rule.destination_port"
                      type="text"
                      placeholder="e.g. 22 or 8000:9000"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                </div>

                <!-- Row 4: Interfaces (optional) -->
                <div class="grid grid-cols-2 gap-2">
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">In-Interface (optional)</label>
                    <input
                      v-model="rule.in_interface"
                      type="text"
                      placeholder="e.g. eth0, wg0"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Out-Interface (optional)</label>
                    <input
                      v-model="rule.out_interface"
                      type="text"
                      placeholder="e.g. eth0, wg0"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                </div>

                <!-- Row 5: Comment and Delete Button -->
                <div class="flex items-end space-x-2">
                  <div class="flex-1">
                    <label class="block text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Comment (optional)</label>
                    <input
                      v-model="rule.comment"
                      type="text"
                      placeholder="Rule description"
                      class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-2 py-1.5 text-xs text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-1 focus:ring-info-500"
                    />
                  </div>
                  <button
                    @click="removeIPv6Rule(index)"
                    type="button"
                    class="px-3 py-1.5 text-xs font-medium text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-md transition-colors border border-error-300 dark:border-error-600"
                  >
                    Delete
                  </button>
                </div>

                <!-- Generated Rule Preview -->
                <div class="mt-2 p-2 bg-gray-100 dark:bg-gray-800 rounded border border-gray-300 dark:border-gray-600">
                  <p class="text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Generated Rule:</p>
                  <code class="text-xs text-gray-900 dark:text-white font-mono">{{ generateRulePreview(rule, 'ip6tables') }}</code>
                </div>
              </div>
            </div>
            <p v-if="firewallConfigData.iptables.ipv6_rules.length === 0" class="text-sm text-gray-500 dark:text-gray-400 italic">
              No IPv6 firewall rules configured
            </p>
          </div>
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
        <button
          @click="validateConfiguration"
          type="button"
          class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 transition-colors"
        >
          <CheckCircleIcon class="h-5 w-5 mr-2" />
          Validate
        </button>
        <button
          @click="saveConfiguration"
          type="button"
          :disabled="isSaving"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-info-600 hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowUpTrayIcon class="h-5 w-5 mr-2" />
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { XMarkIcon, CheckCircleIcon, ArrowUpTrayIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()
const isSaving = ref(false)
const showActiveRules = ref(false)

// Modal state for rule removal confirmation
const showRemoveModal = ref(false)
const ruleToRemove = ref<{ rule: any, ipVersion: 'ipv4' | 'ipv6', index: number } | null>(null)

// Firewall configuration data structure
const firewallConfigData = ref({
  mode: 'iptables',
  iptables: {
    ipv4_rules: [] as Array<{
      chain: string
      action: string
      protocol?: string
      source?: string
      destination?: string
      source_port?: string
      destination_port?: string
      in_interface?: string
      out_interface?: string
      comment?: string
    }>,
    ipv6_rules: [] as Array<{
      chain: string
      action: string
      protocol?: string
      source?: string
      destination?: string
      source_port?: string
      destination_port?: string
      in_interface?: string
      out_interface?: string
      comment?: string
    }>
  }
})

// Active rules from system (read-only)
const activeRulesData = ref({
  ipv4_rules: [] as Array<any>,
  ipv6_rules: [] as Array<any>,
  last_updated: ''
})

// Load firewall configuration from API
const loadConfiguration = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/config`)
    const modules = response.modules || []

    const firewallModule = modules.find((m: any) => m.module_name === 'firewall_config')
    if (firewallModule?.desired_state) {
      const desiredState = firewallModule.desired_state

      // Always use iptables mode
      firewallConfigData.value.mode = 'iptables'

      // Load iptables config
      if (desiredState.iptables) {
        // Normalize rules to ensure all fields exist (handle old format)
        const normalizeRule = (rule: any) => ({
          chain: rule.chain || 'INPUT',
          action: rule.action || 'ACCEPT',
          protocol: rule.protocol || '',
          source: rule.source || '',
          destination: rule.destination || '',
          source_port: rule.source_port || '',
          destination_port: rule.destination_port || '',
          in_interface: rule.in_interface || '',
          out_interface: rule.out_interface || '',
          comment: rule.comment || '',
          // Keep raw rule for backward compatibility
          rule: rule.rule || ''
        })

        firewallConfigData.value.iptables = {
          ipv4_rules: (desiredState.iptables.ipv4_rules || []).map(normalizeRule),
          ipv6_rules: (desiredState.iptables.ipv6_rules || []).map(normalizeRule)
        }
      }
    }

  } catch (error) {
    console.error('Failed to load firewall configuration:', error)
    showToast('Failed to load firewall configuration', 'error')
  }

  // Load active rules from system (real-time)
  await loadActiveRules()
}

// Load active rules directly from system via agent
const loadActiveRules = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/config/firewall_config/active`)
    if (response.ipv4_rules || response.ipv6_rules) {
      activeRulesData.value = {
        ipv4_rules: response.ipv4_rules || [],
        ipv6_rules: response.ipv6_rules || [],
        last_updated: response.read_at || new Date().toISOString()
      }
    }
  } catch (error: any) {
    console.error('Failed to load active firewall rules:', error)
    // Don't show error toast - agent might not be connected
  }
}

// Add new IPv4 rule
const addIPv4Rule = () => {
  firewallConfigData.value.iptables.ipv4_rules.push({
    chain: 'INPUT',
    action: 'ACCEPT',
    protocol: 'tcp',
    source: '',
    destination: '',
    source_port: '',
    destination_port: '',
    in_interface: '',
    out_interface: '',
    comment: ''
  })
}

// Remove IPv4 rule
const removeIPv4Rule = (index: number) => {
  firewallConfigData.value.iptables.ipv4_rules.splice(index, 1)
}

// Add new IPv6 rule
const addIPv6Rule = () => {
  firewallConfigData.value.iptables.ipv6_rules.push({
    chain: 'INPUT',
    action: 'ACCEPT',
    protocol: 'tcp',
    source: '',
    destination: '',
    source_port: '',
    destination_port: '',
    in_interface: '',
    out_interface: '',
    comment: ''
  })
}

// Remove IPv6 rule
const removeIPv6Rule = (index: number) => {
  firewallConfigData.value.iptables.ipv6_rules.splice(index, 1)
}

// Generate rule preview for iptables
const generateRulePreview = (rule: any, command: string) => {
  const parts = [command, '-A', rule.chain]

  if (rule.in_interface) {
    parts.push('-i', rule.in_interface)
  }
  if (rule.out_interface) {
    parts.push('-o', rule.out_interface)
  }
  if (rule.protocol) {
    parts.push('-p', rule.protocol)
  }
  if (rule.source) {
    parts.push('-s', rule.source)
  }
  if (rule.destination) {
    parts.push('-d', rule.destination)
  }
  if (rule.source_port) {
    parts.push('--sport', rule.source_port)
  }
  if (rule.destination_port) {
    parts.push('--dport', rule.destination_port)
  }
  if (rule.action) {
    parts.push('-j', rule.action)
  }
  if (rule.comment) {
    parts.push('-m', 'comment', '--comment', `"${rule.comment}"`)
  }

  return parts.join(' ')
}

// Validate configuration
const validateConfiguration = () => {
  try {
    // iptables validation
    const hasSSHRule = firewallConfigData.value.iptables.ipv4_rules.some(
      r => r.rule?.includes('22') || r.rule?.toLowerCase().includes('ssh') ||
          r.destination_port?.includes('22') || r.comment?.toLowerCase().includes('ssh')
    )

    if (!hasSSHRule) {
      showToast('WARNING: No SSH rule found - you may get locked out!', 'warning')
    }

    showToast('Firewall configuration is valid', 'success')
  } catch (error: any) {
    showToast('Invalid configuration: ' + error.message, 'error')
  }
}

// Save configuration to API
const saveConfiguration = async () => {
  isSaving.value = true
  try {
    await apiRequest(`/api/v1/admin/agent/${props.serverId}/config/firewall_config`, {
      method: 'POST',
      data: {
        desired_state: firewallConfigData.value,
        change_reason: 'Firewall configuration update (iptables)',
        notify_agent: true
      }
    })

    showToast('Firewall configuration saved successfully', 'success')

    // Reload to show applied state
    setTimeout(() => loadConfiguration(), 2000)
  } catch (error: any) {
    console.error('Failed to save firewall configuration:', error)
    showToast('Failed to save configuration: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    isSaving.value = false
  }
}

// Adopt active rule into desired configuration
const adoptActiveRule = (rule: any, ipVersion: 'ipv4' | 'ipv6') => {
  // Normalize rule data
  const normalizedRule = {
    chain: rule.chain || 'INPUT',
    action: rule.action || 'ACCEPT',
    protocol: rule.protocol || '',
    source: rule.source || '',
    destination: rule.destination || '',
    source_port: rule.source_port || '',
    destination_port: rule.destination_port || '',
    in_interface: rule.in_interface || '',
    out_interface: rule.out_interface || '',
    comment: rule.comment || ''
  }

  // Add to appropriate rules array
  if (ipVersion === 'ipv4') {
    firewallConfigData.value.iptables.ipv4_rules.push(normalizedRule)
    showToast('Rule adopted to IPv4 configuration. Save to apply.', 'success')
  } else {
    firewallConfigData.value.iptables.ipv6_rules.push(normalizedRule)
    showToast('Rule adopted to IPv6 configuration. Save to apply.', 'success')
  }
}

// Remove active rule from system - show modal
const removeActiveRule = (rule: any, ipVersion: 'ipv4' | 'ipv6', index: number) => {
  ruleToRemove.value = { rule, ipVersion, index }
  showRemoveModal.value = true
}

// Confirm rule removal
const confirmRemoveRule = async () => {
  if (!ruleToRemove.value) return

  const { rule, ipVersion, index } = ruleToRemove.value
  showRemoveModal.value = false

  try {
    const command = ipVersion === 'ipv4' ? 'iptables' : 'ip6tables'

    await apiRequest(`/api/v1/admin/agent/${props.serverId}/config/firewall_config/remove_rule`, {
      method: 'POST',
      data: {
        command: command,
        rule: rule
      }
    })

    // Remove the rule from local state immediately for instant UI update
    if (ipVersion === 'ipv4') {
      activeRulesData.value.ipv4_rules.splice(index, 1)
    } else {
      activeRulesData.value.ipv6_rules.splice(index, 1)
    }

    showToast(`Rule removed from ${ipVersion.toUpperCase()} firewall`, 'success')

    // Reload active rules after a short delay to get fresh data from system
    setTimeout(async () => {
      await loadActiveRules()
    }, 1000)
  } catch (error: any) {
    console.error('Failed to remove active rule:', error)
    showToast('Failed to remove rule: ' + (error.message || 'Unknown error'), 'error')
    // Reload on error to ensure UI is in sync
    await loadActiveRules()
  } finally {
    ruleToRemove.value = null
  }
}

// Cancel rule removal
const cancelRemoveRule = () => {
  showRemoveModal.value = false
  ruleToRemove.value = null
}

// Load configuration on component mount
onMounted(() => {
  loadConfiguration()
})
</script>
