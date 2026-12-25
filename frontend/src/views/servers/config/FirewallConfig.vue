<template>
  <div>
    <div class="sec-head">
      <h2>Firewall Configuration</h2>
      <p>Configure iptables firewall rules for IPv4 and IPv6. Make sure to configure SSH access rules to prevent lockout!</p>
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

    <!-- NAT Info Note -->
    <div class="note">
      <span class="ni">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
      </span>
      <div class="nb">
        <b>Rules on this page.</b> Saving replaces only the rules on this page. They live in their own chains
        (<code>PRIVYCS-USER-INPUT</code>, <code>-FORWARD</code>, <code>-OUTPUT</code>), checked before all other rules;
        VPN, CrowdSec, access and port-forward rules are left alone.
        NAT rules (MASQUERADE, FORWARD) for VPN servers belong in the VPN Interface's <code>PostUp</code> and
        <code>PreDown</code> scripts: <b>Interfaces &rarr; [Interface Name] &rarr; Edit &rarr; Advanced Settings</b>.
      </div>
    </div>

    <!-- Active Rules Display (Read-Only System State) -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l8 4v5c0 4.5-3 8-8 9-5-1-8-4.5-8-9V7z"/><path d="M9 12l2 2 4-4"/></svg>
        </span>
        <div class="pt">
          <b>Active iptables Rules (System State)</b>
          <span>
            Currently running firewall rules &mdash; {{ activeRulesData.ipv4_rules.length }} IPv4, {{ activeRulesData.ipv6_rules.length }} IPv6 rules
            <template v-if="activeRulesData.last_updated">&middot; Last updated {{ showDateTime(activeRulesData.last_updated) }}</template>
          </span>
        </div>
        <div class="ph-act">
          <button @click="showActiveRules = !showActiveRules" type="button" class="btn btn-ghost btn-sm">
            {{ showActiveRules ? 'Collapse' : 'Expand' }}
          </button>
        </div>
      </div>

      <div v-if="showActiveRules" class="pnl-b">
        <!-- Active IPv4 Rules -->
        <div v-if="activeRulesData.ipv4_rules.length > 0" style="margin-bottom:20px">
          <div class="fl" style="margin-bottom:11px">Active IPv4 Rules</div>
          <div
            v-for="(rule, index) in activeRulesData.ipv4_rules"
            :key="'a4-' + index"
            class="calc"
            style="margin-top:10px"
          >
            <div style="display:flex;align-items:flex-start;justify-content:space-between;gap:14px">
              <div style="min-width:0;flex:1">
                <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:9px">
                  <span class="pill" style="color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal)">{{ rule.chain }}</span>
                  <span
                    class="pill"
                    :class="rule.action === 'ACCEPT' ? 'on' : (rule.action === 'DROP' ? 'err' : 'warn')"
                  >{{ rule.action }}</span>
                  <span v-if="rule.protocol" class="fh" style="margin-top:0">{{ rule.protocol }}</span>
                  <span v-if="rule.destination_port" class="fh" style="margin-top:0">port {{ rule.destination_port }}</span>
                </div>
                <pre style="margin:0;font-family:var(--mono);font-size:12px;color:var(--teal);white-space:pre-wrap;word-break:break-all">{{ rule.rule || generateRulePreview(rule, 'iptables') }}</pre>
                <p v-if="rule.comment" class="fh" style="font-style:italic">{{ rule.comment }}</p>
              </div>
              <div style="display:flex;flex-direction:column;gap:8px;flex:none">
                <AppTooltip text="Add this rule to desired configuration">
                  <button @click="adoptActiveRule(rule, 'ipv4')" type="button" class="btn btn-ghost btn-sm">Adopt to Config</button>
                </AppTooltip>
                <AppTooltip text="Remove this rule from system">
                  <button @click="removeActiveRule(rule, 'ipv4', index)" type="button" class="btn btn-ghost btn-sm" style="color:var(--danger-fg);border-color:rgba(238,66,61,.3)">Remove</button>
                </AppTooltip>
              </div>
            </div>
          </div>
        </div>

        <!-- Active IPv6 Rules -->
        <div v-if="activeRulesData.ipv6_rules.length > 0">
          <div class="fl" style="margin-bottom:11px">Active IPv6 Rules</div>
          <div
            v-for="(rule, index) in activeRulesData.ipv6_rules"
            :key="'a6-' + index"
            class="calc"
            style="margin-top:10px"
          >
            <div style="display:flex;align-items:flex-start;justify-content:space-between;gap:14px">
              <div style="min-width:0;flex:1">
                <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:9px">
                  <span class="pill" style="color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal)">{{ rule.chain }}</span>
                  <span
                    class="pill"
                    :class="rule.action === 'ACCEPT' ? 'on' : (rule.action === 'DROP' ? 'err' : 'warn')"
                  >{{ rule.action }}</span>
                  <span v-if="rule.protocol" class="fh" style="margin-top:0">{{ rule.protocol }}</span>
                  <span v-if="rule.destination_port" class="fh" style="margin-top:0">port {{ rule.destination_port }}</span>
                </div>
                <pre style="margin:0;font-family:var(--mono);font-size:12px;color:var(--teal);white-space:pre-wrap;word-break:break-all">{{ rule.rule || generateRulePreview(rule, 'ip6tables') }}</pre>
                <p v-if="rule.comment" class="fh" style="font-style:italic">{{ rule.comment }}</p>
              </div>
              <div style="display:flex;flex-direction:column;gap:8px;flex:none">
                <AppTooltip text="Add this rule to desired configuration">
                  <button @click="adoptActiveRule(rule, 'ipv6')" type="button" class="btn btn-ghost btn-sm">Adopt to Config</button>
                </AppTooltip>
                <AppTooltip text="Remove this rule from system">
                  <button @click="removeActiveRule(rule, 'ipv6', index)" type="button" class="btn btn-ghost btn-sm" style="color:var(--danger-fg);border-color:rgba(238,66,61,.3)">Remove</button>
                </AppTooltip>
              </div>
            </div>
          </div>
        </div>

        <!-- No Active Rules -->
        <div v-if="activeRulesData.ipv4_rules.length === 0 && activeRulesData.ipv6_rules.length === 0" style="text-align:center;padding:24px 0">
          <p class="fh" style="margin-top:0">No active firewall rules detected. Configure and save rules below to apply them.</p>
        </div>
      </div>
    </div>

    <!-- Firewall Rules -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 2s4 4 4 8a4 4 0 0 1-8 0c0-1.5.5-2.5 1-3.5C9.5 7 12 5 12 2z"/><path d="M12 22a6 6 0 0 0 6-6c0-3-2-5-3-6 0 2-1.5 3-3 3s-2-1-2-3c-1 1-4 3-4 6a6 6 0 0 0 6 6z"/></svg>
        </span>
        <div class="pt">
          <b>Firewall Rules</b>
          <span>Configure iptables firewall rules for IPv4 and IPv6. Make sure to configure SSH access rules to prevent lockout!</span>
        </div>
      </div>

      <div class="pnl-b">
        <!-- iptables IPv4 Rules -->
        <div style="margin-bottom:24px">
          <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:12px">
            <span class="fl" style="margin-bottom:0">IPv4 Rules</span>
            <button @click="addIPv4Rule" type="button" class="btn btn-ghost btn-sm">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14"/></svg> Add Rule
            </button>
          </div>

          <div
            v-for="(rule, index) in firewallConfigData.iptables.ipv4_rules"
            :key="'r4-' + index"
            class="calc"
            style="margin-top:12px"
          >
            <!-- Row 1: Chain, Action, Protocol -->
            <div class="row3">
              <div class="fld">
                <label class="fl">Chain</label>
                <AppListbox v-model="rule.chain" :options="chainOptions" placeholder="Select chain" />
              </div>
              <div class="fld">
                <label class="fl">Action</label>
                <AppListbox v-model="rule.action" :options="actionOptions" placeholder="Select action" />
              </div>
              <div class="fld">
                <label class="fl">Protocol</label>
                <AppListbox v-model="rule.protocol" :options="protocolOptions" placeholder="All" />
              </div>
            </div>

            <!-- Row 2: Source, Destination -->
            <div class="row2">
              <div class="fld">
                <label class="fl">Source IP/Subnet</label>
                <input v-model="rule.source" type="text" placeholder="0.0.0.0/0 (any)" class="inp mono" />
              </div>
              <div class="fld">
                <label class="fl">Destination IP/Subnet</label>
                <input v-model="rule.destination" type="text" placeholder="0.0.0.0/0 (any)" class="inp mono" />
              </div>
            </div>

            <!-- Row 3: Ports -->
            <div class="row2">
              <div class="fld">
                <label class="fl">Source Port</label>
                <input v-model="rule.source_port" type="text" placeholder="e.g. 1024:65535" class="inp mono" />
              </div>
              <div class="fld">
                <label class="fl">Destination Port</label>
                <input v-model="rule.destination_port" type="text" placeholder="e.g. 22 or 8000:9000" class="inp mono" />
              </div>
            </div>

            <!-- Row 4: Interfaces (optional) -->
            <div class="row2">
              <div class="fld">
                <label class="fl">In-Interface <span class="opt">(optional)</span></label>
                <input v-model="rule.in_interface" type="text" placeholder="e.g. eth0, wg0" class="inp mono" />
              </div>
              <div class="fld">
                <label class="fl">Out-Interface <span class="opt">(optional)</span></label>
                <input v-model="rule.out_interface" type="text" placeholder="e.g. eth0, wg0" class="inp mono" />
              </div>
            </div>

            <!-- Row 5: Comment and Delete Button -->
            <div class="fld" style="margin-bottom:0">
              <label class="fl">Comment <span class="opt">(optional)</span></label>
              <div style="display:flex;gap:11px">
                <input v-model="rule.comment" type="text" placeholder="Rule description" class="inp" />
                <button @click="removeIPv4Rule(index)" type="button" class="btn btn-ghost btn-sm" style="color:var(--danger-fg);border-color:rgba(238,66,61,.3)">Delete</button>
              </div>
            </div>

            <!-- Generated Rule Preview -->
            <div class="calc" style="margin-top:14px">
              <div class="ch" style="margin-bottom:9px">Generated Rule</div>
              <pre style="margin:0;font-family:var(--mono);font-size:12px;color:var(--teal);white-space:pre-wrap;word-break:break-all">{{ generateRulePreview(rule, 'iptables') }}</pre>
            </div>
          </div>

          <p v-if="firewallConfigData.iptables.ipv4_rules.length === 0" class="fh" style="font-style:italic">
            No IPv4 firewall rules configured
          </p>
        </div>

        <!-- iptables IPv6 Rules -->
        <div>
          <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:12px">
            <span class="fl" style="margin-bottom:0">IPv6 Rules</span>
            <button @click="addIPv6Rule" type="button" class="btn btn-ghost btn-sm">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14"/></svg> Add Rule
            </button>
          </div>

          <div
            v-for="(rule, index) in firewallConfigData.iptables.ipv6_rules"
            :key="'r6-' + index"
            class="calc"
            style="margin-top:12px"
          >
            <!-- Row 1: Chain, Action, Protocol -->
            <div class="row3">
              <div class="fld">
                <label class="fl">Chain</label>
                <AppListbox v-model="rule.chain" :options="chainOptions" placeholder="Select chain" />
              </div>
              <div class="fld">
                <label class="fl">Action</label>
                <AppListbox v-model="rule.action" :options="actionOptions" placeholder="Select action" />
              </div>
              <div class="fld">
                <label class="fl">Protocol</label>
                <AppListbox v-model="rule.protocol" :options="protocolOptionsV6" placeholder="All" />
              </div>
            </div>

            <!-- Row 2: Source, Destination -->
            <div class="row2">
              <div class="fld">
                <label class="fl">Source IP/Subnet</label>
                <input v-model="rule.source" type="text" placeholder="::/0 (any)" class="inp mono" />
              </div>
              <div class="fld">
                <label class="fl">Destination IP/Subnet</label>
                <input v-model="rule.destination" type="text" placeholder="::/0 (any)" class="inp mono" />
              </div>
            </div>

            <!-- Row 3: Ports -->
            <div class="row2">
              <div class="fld">
                <label class="fl">Source Port</label>
                <input v-model="rule.source_port" type="text" placeholder="e.g. 1024:65535" class="inp mono" />
              </div>
              <div class="fld">
                <label class="fl">Destination Port</label>
                <input v-model="rule.destination_port" type="text" placeholder="e.g. 22 or 8000:9000" class="inp mono" />
              </div>
            </div>

            <!-- Row 4: Interfaces (optional) -->
            <div class="row2">
              <div class="fld">
                <label class="fl">In-Interface <span class="opt">(optional)</span></label>
                <input v-model="rule.in_interface" type="text" placeholder="e.g. eth0, wg0" class="inp mono" />
              </div>
              <div class="fld">
                <label class="fl">Out-Interface <span class="opt">(optional)</span></label>
                <input v-model="rule.out_interface" type="text" placeholder="e.g. eth0, wg0" class="inp mono" />
              </div>
            </div>

            <!-- Row 5: Comment and Delete Button -->
            <div class="fld" style="margin-bottom:0">
              <label class="fl">Comment <span class="opt">(optional)</span></label>
              <div style="display:flex;gap:11px">
                <input v-model="rule.comment" type="text" placeholder="Rule description" class="inp" />
                <button @click="removeIPv6Rule(index)" type="button" class="btn btn-ghost btn-sm" style="color:var(--danger-fg);border-color:rgba(238,66,61,.3)">Delete</button>
              </div>
            </div>

            <!-- Generated Rule Preview -->
            <div class="calc" style="margin-top:14px">
              <div class="ch" style="margin-bottom:9px">Generated Rule</div>
              <pre style="margin:0;font-family:var(--mono);font-size:12px;color:var(--teal);white-space:pre-wrap;word-break:break-all">{{ generateRulePreview(rule, 'ip6tables') }}</pre>
            </div>
          </div>

          <p v-if="firewallConfigData.iptables.ipv6_rules.length === 0" class="fh" style="font-style:italic">
            No IPv6 firewall rules configured
          </p>
        </div>

        <!-- Action Buttons -->
        <div class="btnrow">
          <button @click="validateConfiguration" type="button" class="btn btn-ghost btn-sm">
            Validate
          </button>
          <button @click="saveConfiguration" type="button" :disabled="isSaving" class="btn btn-primary btn-sm">
            {{ isSaving ? 'Saving...' : 'Save Configuration' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, onMounted, watch } from 'vue'
import { XMarkIcon, CheckCircleIcon, ArrowUpTrayIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

// v0.9.0.16: shared dropdown options for chain/action/protocol selects
// (both new-rule and edit-row forms use them).
const chainOptions = [
  { value: 'INPUT', label: tr('INPUT') },
  { value: 'FORWARD', label: tr('FORWARD') },
  { value: 'OUTPUT', label: tr('OUTPUT') },
]
const actionOptions = [
  { value: 'ACCEPT', label: 'ACCEPT' },
  { value: 'DROP', label: 'DROP' },
  { value: 'REJECT', label: tr('REJECT') },
]
const protocolOptions = [
  { value: '', label: tr('All') },
  { value: 'tcp', label: tr('TCP') },
  { value: 'udp', label: tr('UDP') },
  { value: 'icmp', label: tr('ICMP') },
]
// v0.9.0.16: IPv6 form uses icmpv6 instead of icmp.
const protocolOptionsV6 = [
  { value: '', label: tr('All') },
  { value: 'tcp', label: tr('TCP') },
  { value: 'udp', label: tr('UDP') },
  { value: 'icmpv6', label: tr('ICMPv6') },
]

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
    showToast(tr('Failed to load firewall configuration'), 'error')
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
      showToast(tr('WARNING: No SSH rule found - you may get locked out!'), 'warning')
    }

    showToast(tr('Firewall configuration is valid'), 'success')
  } catch (error: any) {
    showToast(tr('Invalid configuration: {0}', [error.message]), 'error')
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

    showToast(tr('Firewall configuration saved successfully'), 'success')

    // Reload to show applied state
    setTimeout(() => loadConfiguration(), 2000)
  } catch (error: any) {
    console.error('Failed to save firewall configuration:', error)
    showToast(tr('Failed to save configuration: {0}', [(error.message || tr('Unknown error'))]), 'error')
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
    showToast(tr('Rule adopted to IPv4 configuration. Save to apply.'), 'success')
  } else {
    firewallConfigData.value.iptables.ipv6_rules.push(normalizedRule)
    showToast(tr('Rule adopted to IPv6 configuration. Save to apply.'), 'success')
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

    showToast(tr('Rule removed from {0} firewall', [ipVersion.toUpperCase()]), 'success')

    // Reload active rules after a short delay to get fresh data from system
    setTimeout(async () => {
      await loadActiveRules()
    }, 1000)
  } catch (error: any) {
    console.error('Failed to remove active rule:', error)
    showToast(tr('Failed to remove rule: {0}', [(error.message || tr('Unknown error'))]), 'error')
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
