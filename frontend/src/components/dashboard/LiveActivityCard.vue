<template>
  <div class="panel">
    <!-- Header -->
    <div class="ph">
      <span class="hl"><span class="gi"><SignalIcon /></span> Live Activity</span>
      <!-- Time Range Filters -->
      <div class="seg">
        <button
          v-for="range in timeRanges"
          :key="range.value"
          :class="{ on: selectedRange === range.value }"
          @click="selectedRange = range.value; loadActivity()"
        >
          {{ range.label }}
        </button>
      </div>
    </div>

    <!-- Activity Body -->
    <div class="pb" style="padding-top:6px">
      <!-- Loading -->
      <div v-if="isLoading" class="text-center py-8">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-secondary-600 border-r-transparent"></div>
        <p class="mt-2 text-sm text-text-secondary">Loading activity...</p>
      </div>

      <!-- Empty -->
      <div v-else-if="activities.length === 0" class="empty">
        <div class="ic"><component :is="ClockIcon" /></div>
        <h3>{{ loadError ? 'Activity could not be loaded' : 'No recent activity' }}</h3>
        <p>{{ loadError || 'Activity events will appear here in real-time' }}</p>
      </div>

      <!-- Feed -->
      <div v-else v-scroll-hint class="dx-feed max-h-96 overflow-y-auto scrollbar-hide">
        <div
          v-for="activity in activities"
          :key="activity.id"
          class="dx-ev"
        >
          <!-- Icon: health-change peer gets HeartIcon, regular peer gets PeerAvatar, all others use getActivityIcon -->
          <span
            v-if="activity.type === 'peer' && activity.event_type === 'exit_health_change'"
            :class="['ei', activity.new_status === 'healthy' ? 'ok' : 'bad']"
          >
            <component :is="HeartIcon" />
          </span>
          <span
            v-else-if="activity.type === 'peer'"
            class="ei ok"
            style="background:transparent;padding:0"
          >
            <PeerAvatar :peer-type="activity.peer_type || 'other'" size="md" />
          </span>
          <span
            v-else
            :class="[
              'ei',
              getActivityColor(activity.event_type, activity.severity).includes('success') ? 'ok'
                : getActivityColor(activity.event_type, activity.severity).includes('error') ? 'bad'
                : getActivityColor(activity.event_type, activity.severity).includes('warning') ? 'warn'
                : 'ok'
            ]"
          >
            <component :is="getActivityIcon(activity.type, activity.event_type)" />
          </span>

          <!-- Body -->
          <div class="eb">
            <div class="et">{{ getActivityMessage(activity) }}</div>
            <div class="em">
              {{ getInterfaceDisplay(activity) }}
              <span v-if="activity.peer_endpoint" class="ip">· {{ formatIP(activity.peer_endpoint) }}</span>
            </div>
          </div>

          <span class="when">{{ getRelativeTime(activity.timestamp) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import { apiErrorText } from '@/utils/apiErrorText'
import { usePersistedRef } from '@/composables/usePersistedRef'
import { useWebSocket } from '@/composables/useWebSocket.js'
import { formatIP } from '@/utils/ipFormat.js'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import {
  ClockIcon,
  SignalIcon,
  SignalSlashIcon,
  ArrowUpIcon,
  ArrowDownIcon,
  ArrowPathIcon,
  GlobeAltIcon,
  PlayIcon,
  StopIcon,
  UserPlusIcon,
  UserMinusIcon,
  LockClosedIcon,
  LockOpenIcon,
  ArrowRightOnRectangleIcon,
  ArrowLeftOnRectangleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  ServerIcon,
  ComputerDesktopIcon,
  ShieldExclamationIcon,
  ShieldCheckIcon,
  ExclamationCircleIcon,
  HeartIcon
} from '@heroicons/vue/24/outline'

// State
const activities = ref([])
const isLoading = ref(false)
// Default 1h (per request), persisted across reloads via localStorage.
const selectedRange = usePersistedRef('privycs:dash-activity-range', '1h')

const timeRanges = [
  { label: '1h', value: '1h' },
  { label: '24h', value: '24h' },
  { label: '7d', value: '7d' },
  { label: tr('All'), value: 'all' }
]

// Message Queue System to prevent race conditions
// When multiple WebSocket events arrive simultaneously, they could overwrite each other
// This queue ensures events are processed sequentially
const messageQueue = ref([])
const isProcessingQueue = ref(false)

// Add message to queue and trigger processing
const enqueueMessage = (activity) => {
  messageQueue.value.push(activity)
  processMessageQueue()
}

// Check if activity is a duplicate of one we already show.
const isDuplicateActivity = (newActivity) => {
  // Normalize connect/disconnect across protocols so the SAME logical event from
  // different sources collapses to one. A shielded OpenVPN/IPSec client surfaces
  // both as a peer event on its shield interface (event_type 'connected') AND as
  // an openvpn_client/ipsec_client event ('openvpn_client_connected'), with
  // different interface labels but the same client name.
  const stateOf = (a) => {
    const et = a.event_type || ''
    if (et.includes('disconnected')) return 'disconnected'
    if (et.includes('connected')) return 'connected'
    return et
  }
  const newState = stateOf(newActivity)
  const newName = (newActivity.peer_name || '').trim()
  const newKey = newActivity.peer_key || ''

  // For client events, dedupe by TRANSITION (timing-independent): find the most
  // recent activity for the same client (the list is newest-first) and treat the
  // new one as a duplicate when the client is already in that state. This
  // collapses multi-source connects and resync repeats, while a real reconnect
  // (a 'disconnected' in between, which is then the most recent) still passes.
  if (newName || newKey) {
    const lastForClient = activities.value.find(existing => {
      const keyMatch = newKey && existing.peer_key === newKey
      const nameMatch = newName && (existing.peer_name || '').trim() === newName
      return keyMatch || nameMatch
    })
    return !!lastForClient && stateOf(lastForClient) === newState
  }

  // Non-client events (e.g. interface control): keep the original 2-second,
  // same-event-type, same-interface duplicate check.
  const timeWindow = 2000
  return activities.value.some(existing => {
    if (existing.event_type !== newActivity.event_type) return false
    if (existing.interface_name !== newActivity.interface_name) return false
    const timeDiff = Math.abs(new Date(existing.timestamp) - new Date(newActivity.timestamp))
    return timeDiff < timeWindow
  })
}

// Process message queue sequentially
const processMessageQueue = async () => {
  // Prevent concurrent queue processing
  if (isProcessingQueue.value) return
  if (messageQueue.value.length === 0) return

  isProcessingQueue.value = true

  try {
    // Process all queued messages
    while (messageQueue.value.length > 0) {
      const activity = messageQueue.value.shift()

      // Only add if within time range and not duplicate
      if (isWithinTimeRange(activity.timestamp) && !isDuplicateActivity(activity)) {
        // Add to beginning of list (atomic operation)
        activities.value = [activity, ...activities.value]
      }

      // Small delay to prevent UI blocking (optional, can be removed for faster processing)
      await new Promise(resolve => setTimeout(resolve, 0))
    }
  } finally {
    isProcessingQueue.value = false
  }
}

// WebSocket setup for real-time updates
const { connected, connect, disconnect, on } = useWebSocket()

// Load activity from API
const loadError = ref('')
const loadActivity = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/activity?range=${selectedRange.value}&limit=1000`)
    if (response.status === 'success') {
      loadError.value = ''
      // Filter events: Remove alerts, keep only bans/unbans and other activities
      const allEvents = response.events || []
      const dbEvents = allEvents.filter(event => {
        // FILTER 1: Remove Suricata alert events (suricata_alert, suricata_alert_banned)
        // and threat-blocked events — those live in the Security Events
        // card (Active Blocklist) so each event has exactly one home.
        if (event.event_type === 'suricata_alert' ||
            event.event_type === 'suricata_alert_banned' ||
            event.event_type === 'suricata_threat_blocked') {
          return false
        }

        // FILTER 2: Remove CrowdSec bans triggered by Suricata (redundant with Suricata auto-ban events)
        if (event.event_type === 'security_ban_created' || event.event_type === 'ban_created') {
          const scenario = event.scenario || (event.metadata && event.metadata.scenario) || ''
          const origin = event.origin || (event.metadata && event.metadata.origin) || 'crowdsec'

          // Skip if this is a Suricata-triggered CrowdSec ban
          if (origin === 'suricata' || (origin === 'cscli' && scenario.includes('Suricata'))) {
            return false
          }
        }

        return true
      })

      // PRESERVE WebSocket events: Keep WebSocket events that are within the new time range
      const wsEvents = activities.value.filter(activity => {
        return activity.id && activity.id.startsWith('ws_') && isWithinTimeRange(activity.timestamp)
      })

      // Merge DB events with preserved WebSocket events
      // Use Map to deduplicate by ID
      const mergedMap = new Map()

      // Add WebSocket events first (they have priority for real-time updates)
      wsEvents.forEach(event => mergedMap.set(event.id, event))

      // Add DB events (won't overwrite existing WebSocket events)
      dbEvents.forEach(event => {
        if (!mergedMap.has(event.id)) {
          mergedMap.set(event.id, event)
        }
      })

      // Convert back to array and sort by timestamp (newest first)
      activities.value = Array.from(mergedMap.values()).sort((a, b) => {
        const timeA = new Date(a.timestamp).getTime()
        const timeB = new Date(b.timestamp).getTime()
        return timeB - timeA
      })

    }
  } catch (error) {
    loadError.value = apiErrorText(error)
  } finally {
    isLoading.value = false
  }
}

// Helper function to check if event is within selected time range
const isWithinTimeRange = (eventTimestamp) => {
  const now = new Date()
  const eventTime = new Date(eventTimestamp)

  switch (selectedRange.value) {
    case '1h':
      return (now - eventTime) <= (1 * 60 * 60 * 1000)
    case '24h':
      return (now - eventTime) <= (24 * 60 * 60 * 1000)
    case '7d':
      return (now - eventTime) <= (7 * 24 * 60 * 60 * 1000)
    case 'all':
      return true
    default:
      return true
  }
}

// Handle real-time activity updates via WebSocket
const handleInterfaceStatusUpdate = (data) => {
  // Only genuine up/down transitions belong in the activity feed. Non-committal
  // states -- 'unknown' (agent disconnect: no live confirmation, NOT a down),
  // 'pending' (fresh interface), and 'sync' (badge-only reconcile) -- must not
  // be turned into a fake "went down" event on every agent flap.
  if (data.state !== 'up' && data.state !== 'down') return

  // Create activity event from WebSocket data
  const newActivity = {
    id: `ws_${Date.now()}_${Math.random()}`,
    type: 'interface',
    event_type: data.state === 'up' ? 'state_change_up' : 'state_change_down',
    interface_name: data.interface_name,
    agent_id: data.agent_id,
    timestamp: new Date(data.timestamp * 1000),
    triggered_by: 'system',
    success: true
  }

  // Add to queue for sequential processing
  enqueueMessage(newActivity)
}

const handlePeerActivityUpdate = (data) => {

  // Create peer activity event from WebSocket data
  const newActivity = {
    id: `ws_peer_${Date.now()}_${Math.random()}`,
    type: 'peer',
    event_type: data.event_type, // 'connected', 'disconnected', or 'exit_health_change'
    interface_name: data.interface_name,
    interface_role: data.interface_role || 'standard', // 'overlay_clients', 'overlay_provider', 'standard'
    agent_id: data.agent_id,
    peer_key: data.peer_key,
    peer_name: data.peer_name || '',
    peer_type: data.peer_type || 'other',
    peer_endpoint: data.peer_endpoint,
    timestamp: new Date(data.timestamp * 1000),
    // Health change specific fields
    old_status: data.old_status || '',
    new_status: data.new_status || '',
    latency_ms: data.latency_ms || 0,
  }

  // Add to queue for sequential processing
  enqueueMessage(newActivity)
}

// Handle system activity updates via WebSocket
const handleSystemActivityUpdate = (data) => {
  // Threat-blocked events live exclusively in the Security Events card
  // (Active Blocklist). Without this WebSocket-side filter, real-time
  // emits would bypass the DB-load filter and leak into Live Activity.
  if (data.event_type === 'suricata_threat_blocked' ||
      data.event_type === 'suricata_alert' ||
      data.event_type === 'suricata_alert_banned') {
    return
  }

  // Create system activity event from WebSocket data
  const newActivity = {
    id: `ws_system_${Date.now()}_${Math.random()}`,
    type: 'system',
    event_type: data.event_type,
    event_category: data.event_category,
    interface_name: data.target_name || data.actor_username || '',
    agent_id: data.actor_id || '',
    timestamp: new Date(data.event_timestamp * 1000),
    severity: data.severity || 'info',
    actor_username: data.actor_username,
    target_name: data.target_name,
    success: data.success
  }

  // Add to queue for sequential processing
  enqueueMessage(newActivity)
}

// Handle security ban created via WebSocket
const handleSecurityBanCreated = (data) => {

  // Filter out CrowdSec bans triggered by Suricata (redundant with Suricata auto-ban events)
  const scenario = data.scenario || ''
  const origin = data.origin || 'crowdsec'

  if (origin === 'suricata' || (origin === 'cscli' && scenario.includes('Suricata'))) {
    return
  }

  // Create security ban activity event
  const newActivity = {
    id: `ws_security_ban_${Date.now()}_${Math.random()}`,
    type: 'security',
    event_type: 'ban_created',
    interface_name: data.agent_id || '',
    agent_id: data.agent_id || '',
    ip_address: data.ip_address,
    scenario: data.scenario,
    decision_type: data.decision_type,
    origin: data.origin,
    timestamp: new Date(data.timestamp * 1000),
    severity: 'warning'
  }

  // Add to queue for sequential processing
  enqueueMessage(newActivity)
}

// Handle security ban expired via WebSocket
const handleSecurityBanExpired = (data) => {

  // Create security ban expired activity event
  const newActivity = {
    id: `ws_security_ban_expired_${Date.now()}_${Math.random()}`,
    type: 'security',
    event_type: 'ban_expired',
    interface_name: data.agent_id || '',
    agent_id: data.agent_id || '',
    ip_address: data.ip_address,
    timestamp: new Date(data.timestamp * 1000),
    severity: 'info'
  }

  // Add to queue for sequential processing
  enqueueMessage(newActivity)
}

// Handle OpenVPN client connected via WebSocket
const handleOpenVPNClientConnected = (data) => {

  const newActivity = {
    id: `ws_openvpn_client_${Date.now()}_${Math.random()}`,
    type: 'openvpn_client',
    event_type: 'openvpn_client_connected',
    interface_name: data.interface_name || '',
    agent_id: data.agent_id || '',
    peer_name: data.client_name || data.common_name || '',
    peer_endpoint: data.real_address || '',
    virtual_address: data.virtual_address || '',
    timestamp: new Date(data.timestamp || Date.now()),
    severity: 'info'
  }

  // Add to queue for sequential processing
  enqueueMessage(newActivity)
}

// Handle OpenVPN client disconnected via WebSocket
const handleOpenVPNClientDisconnected = (data) => {

  const newActivity = {
    id: `ws_openvpn_client_${Date.now()}_${Math.random()}`,
    type: 'openvpn_client',
    event_type: 'openvpn_client_disconnected',
    interface_name: data.interface_name || '',
    agent_id: data.agent_id || '',
    peer_name: data.client_name || '',
    bytes_received: data.bytes_received || 0,
    bytes_sent: data.bytes_sent || 0,
    timestamp: new Date(data.timestamp || Date.now()),
    severity: 'info'
  }

  // Add to queue for sequential processing
  enqueueMessage(newActivity)
}

// Handle IPSec client connected via WebSocket
const handleIPSecClientConnected = (data) => {

  const newActivity = {
    id: `ws_ipsec_client_${Date.now()}_${Math.random()}`,
    type: 'ipsec_client',
    event_type: 'ipsec_client_connected',
    interface_name: data.connection_name || '',
    agent_id: data.agent_id || '',
    peer_name: data.remote_id || data.connection_name || '',
    virtual_address: data.virtual_ip || '',
    timestamp: new Date(data.timestamp || Date.now()),
    severity: 'info'
  }

  enqueueMessage(newActivity)
}

// Handle IPSec client disconnected via WebSocket
const handleIPSecClientDisconnected = (data) => {

  const newActivity = {
    id: `ws_ipsec_client_${Date.now()}_${Math.random()}`,
    type: 'ipsec_client',
    event_type: 'ipsec_client_disconnected',
    interface_name: data.connection_name || '',
    agent_id: data.agent_id || '',
    peer_name: data.remote_id || data.connection_name || '',
    virtual_address: data.virtual_ip || '',
    timestamp: new Date(data.timestamp || Date.now()),
    severity: 'info'
  }

  enqueueMessage(newActivity)
}

// Handle Suricata activity updates via WebSocket
const handleSuricataActivityUpdate = (data) => {

  // FILTER: Only show ban/unban events, NOT alerts
  // Skip alert events (suricata_alert, suricata_alert_banned)
  const eventType = data.event_type
  if (eventType === 'suricata_alert' || eventType === 'suricata_alert_banned') {
    return
  }

  // Only proceed with ban events (suricata_auto_ban) and service events
  const newActivity = {
    id: `ws_suricata_${Date.now()}_${Math.random()}`,
    type: data.activity_type || 'security_suricata', // security_suricata, security_autoban, etc.
    event_type: data.event_type, // suricata_auto_ban, suricata_service_*, etc.
    interface_name: data.agent_id || '',
    agent_id: data.agent_id || '',
    timestamp: new Date(data.event_timestamp * 1000),
    severity: data.severity || 'info',
    // Suricata-specific fields
    src_ip: data.src_ip,
    dest_ip: data.dest_ip,
    signature: data.signature,
    signature_id: data.signature_id,
    category: data.category,
    ip_address: data.ip_address, // For auto-ban events
    action: data.action,
    auto_ban: data.auto_ban
  }

  // Add to queue for sequential processing
  enqueueMessage(newActivity)
}

// Activity helpers

// Get display name for interface, with fallback for OpenVPN events
const getInterfaceDisplay = (activity) => {
  const interfaceName = activity.interface_name

  // If we have a valid interface name, format and return it
  if (interfaceName && interfaceName !== '' && interfaceName !== 'unknown') {
    return formatIP(interfaceName)
  }

  // For OpenVPN client events, show "OpenVPN" as fallback
  if (activity.type === 'openvpn_client' ||
      activity.event_type === 'openvpn_client_connected' ||
      activity.event_type === 'openvpn_client_disconnected') {
    return tr('OpenVPN')
  }

  // For IPSec client events, show "IPSec" as fallback
  if (activity.type === 'ipsec_client' ||
      activity.event_type === 'ipsec_client_connected' ||
      activity.event_type === 'ipsec_client_disconnected') {
    return tr('IPSec')
  }

  // For other events, return the interface name as-is (may be empty)
  return interfaceName || ''
}

const getActivityIcon = (type, eventType) => {
  // Suricata security events
  if (type === 'security_suricata' || eventType === 'suricata_alert' || eventType === 'suricata_alert_banned') {
    if (eventType === 'suricata_alert_banned') return ShieldExclamationIcon // Alert with auto-ban
    return ExclamationCircleIcon // Regular alert
  }

  // Suricata auto-ban events
  if (type === 'security_autoban' || eventType === 'suricata_auto_ban') {
    return ShieldExclamationIcon
  }

  // Suricata service/deployment events
  if (eventType && eventType.startsWith('suricata_')) {
    if (eventType.includes('install') || eventType.includes('deploy')) return ShieldCheckIcon
    if (eventType.includes('service_start')) return PlayIcon
    if (eventType.includes('service_stop')) return StopIcon
    if (eventType.includes('config') || eventType.includes('rules')) return InformationCircleIcon
    return ShieldCheckIcon
  }

  // Security events (can be type='security' or event_type starting with 'security_')
  if (type === 'security' || eventType === 'security_ban_created' || eventType === 'security_ban_expired') {
    if (eventType === 'ban_created' || eventType === 'security_ban_created') return ExclamationTriangleIcon
    if (eventType === 'ban_expired' || eventType === 'security_ban_expired') return InformationCircleIcon
  }

  // System events
  if (type === 'system') {
    // Service events
    if (eventType === 'gateway_started' || eventType === 'agent_connected') return PlayIcon
    if (eventType === 'gateway_stopped' || eventType === 'agent_disconnected') return StopIcon

    // Auth events
    if (eventType === 'user_login') return ArrowRightOnRectangleIcon
    if (eventType === 'user_logout') return ArrowLeftOnRectangleIcon
    if (eventType === 'user_login_failed') return ExclamationTriangleIcon

    // User management events
    if (eventType === 'user_created') return UserPlusIcon
    if (eventType === 'user_deleted') return UserMinusIcon
    if (eventType === 'user_disabled') return LockClosedIcon
    if (eventType === 'user_enabled') return LockOpenIcon

    // VPN management events
    if (eventType === 'interface_created' || eventType === 'peer_created') return UserPlusIcon
    if (eventType === 'interface_deleted' || eventType === 'peer_deleted') return UserMinusIcon
    if (eventType === 'interface_started') return PlayIcon
    if (eventType === 'interface_stopped') return StopIcon

    return InformationCircleIcon
  }

  // Peer events
  if (type === 'peer') {
    // Health change events use HeartIcon
    if (eventType === 'exit_health_change') return HeartIcon
    return eventType === 'connected' ? SignalIcon : SignalSlashIcon
  }

  // OpenVPN client events (orange theme)
  if (type === 'openvpn_client') {
    return eventType === 'openvpn_client_connected' ? SignalIcon : SignalSlashIcon
  }

  // IPSec client events
  if (type === 'ipsec_client') {
    return eventType === 'ipsec_client_connected' ? SignalIcon : SignalSlashIcon
  }

  // Interface events
  if (eventType === 'state_change_up' || eventType === 'start') return ArrowUpIcon
  if (eventType === 'state_change_down' || eventType === 'stop') return ArrowDownIcon
  if (eventType === 'restart') return ArrowPathIcon

  // OpenVPN events
  if (eventType === 'openvpn_started') return PlayIcon
  if (eventType === 'openvpn_stopped') return StopIcon
  if (eventType === 'openvpn_restarted') return ArrowPathIcon
  if (eventType === 'openvpn_autostart_changed') return ServerIcon

  return GlobeAltIcon
}

const getActivityColor = (eventType, severity) => {
  // Suricata alert events - color by severity
  if (eventType === 'suricata_alert' || eventType === 'suricata_alert_banned') {
    if (severity === 'critical') return 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
    if (severity === 'high') return 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
    if (severity === 'medium') return 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
    if (severity === 'low') return 'bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200'
    return 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900 dark:text-secondary-200' // Default for Suricata
  }

  // Suricata auto-ban events - always red (critical action)
  if (eventType === 'suricata_auto_ban') {
    return 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
  }

  // Suricata service events - purple theme (Suricata brand color)
  if (eventType && eventType.startsWith('suricata_')) {
    if (eventType.includes('success') || eventType.includes('install') || eventType.includes('start')) {
      return 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900 dark:text-secondary-200'
    }
    if (eventType.includes('error') || eventType.includes('failed')) {
      return 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
    }
    return 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900 dark:text-secondary-200'
  }

  // Security events
  if (eventType === 'ban_created' || eventType === 'security_ban_created') {
    return 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
  }
  if (eventType === 'ban_expired' || eventType === 'security_ban_expired') {
    return 'bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200'
  }

  // Use severity for system events
  if (severity === 'critical' || severity === 'error') {
    return 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
  }
  if (severity === 'warning') {
    return 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
  }

  // OpenVPN client events (primary theme - unified with WireGuard)
  if (eventType === 'openvpn_client_connected') {
    return 'bg-primary-100 text-primary-800 dark:bg-primary-900 dark:text-primary-200'
  }
  if (eventType === 'openvpn_client_disconnected') {
    return 'bg-primary-100 text-primary-800 dark:bg-primary-900 dark:text-primary-200'
  }

  // IPSec client events (primary theme - unified with WireGuard/OpenVPN)
  if (eventType === 'ipsec_client_connected') {
    return 'bg-primary-100 text-primary-800 dark:bg-primary-900 dark:text-primary-200'
  }
  if (eventType === 'ipsec_client_disconnected') {
    return 'bg-primary-100 text-primary-800 dark:bg-primary-900 dark:text-primary-200'
  }

  // Success events (green)
  if (eventType === 'connected' || eventType === 'state_change_up' || eventType === 'start' ||
      eventType === 'gateway_started' || eventType === 'agent_connected' || eventType === 'user_login' ||
      eventType === 'user_created' || eventType === 'user_enabled' ||
      eventType === 'interface_created' || eventType === 'peer_created') {
    return 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200'
  }

  // Warning/Stop events (red)
  if (eventType === 'disconnected' || eventType === 'state_change_down' || eventType === 'stop' ||
      eventType === 'gateway_stopped' || eventType === 'agent_disconnected' || eventType === 'user_logout' ||
      eventType === 'user_deleted' || eventType === 'user_disabled' || eventType === 'user_login_failed' ||
      eventType === 'interface_deleted' || eventType === 'peer_deleted') {
    return 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
  }

  // Info events (blue)
  if (eventType === 'restart' || eventType === 'user_role_changed' ||
      eventType === 'interface_updated' || eventType === 'peer_updated') {
    return 'bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200'
  }

  return 'bg-surface-secondary text-text dark:bg-surface-tertiary dark:text-text'
}

const getActivityMessage = (activity) => {
  // Suricata alert events
  if (activity.type === 'security_suricata' || activity.event_type === 'suricata_alert' || activity.event_type === 'suricata_alert_banned') {
    const signature = activity.signature || tr('Security threat')
    const srcIp = activity.src_ip || 'unknown'
    const autoBan = activity.auto_ban || activity.event_type === 'suricata_alert_banned'

    if (autoBan) {
      return tr('{0} detected from {1} (auto-banned)', [signature, formatIP(srcIp)])
    }
    return tr('{0} detected from {1}', [signature, formatIP(srcIp)])
  }

  // Suricata auto-ban events
  if (activity.type === 'security_autoban' || activity.event_type === 'suricata_auto_ban') {
    // IP address is primarily in target_id/target_name (DB schema), fallback to other sources
    const ipAddress = activity.target_id || activity.target_name ||
                      activity.src_ip ||
                      (activity.metadata && activity.metadata.ip_address) ||
                      activity.ip_address ||
                      'N/A'
    const signature = activity.signature ||
                      (activity.metadata && activity.metadata.signature) ||
                      tr('security threat')
    const agentId = activity.agent_id ||
                    (activity.metadata && activity.metadata.agent_id) || ''
    return tr('Suricata auto-banned {0} for {1}{2}', [formatIP(ipAddress), signature, agentId ? tr(' on {0}', [agentId]) : ''])
  }

  // Suricata service/deployment events
  if (activity.event_type && activity.event_type.startsWith('suricata_')) {
    if (activity.event_type === 'suricata_service_start') return tr('Suricata service started')
    if (activity.event_type === 'suricata_service_stop') return tr('Suricata service stopped')
    if (activity.event_type === 'suricata_service_restart') return tr('Suricata service restarted')
    if (activity.event_type.includes('install')) return tr('Suricata installed')
    if (activity.event_type.includes('config')) return tr('Suricata configuration updated')
    if (activity.event_type.includes('rules')) return tr('Suricata rules reloaded')
    // Format event type (replace underscores with spaces, capitalize first letter)
    return activity.event_type.replace(/_/g, ' ').replace(/\b\w/g, l => l.toUpperCase())
  }

  // Security events (can be type='security' from WebSocket or type='system' from DB)
  if (activity.type === 'security' || activity.event_type === 'security_ban_created' || activity.event_type === 'security_ban_expired') {
    if (activity.event_type === 'ban_created' || activity.event_type === 'security_ban_created') {
      // IP address is stored in target_id or target_name (primary source from DB schema)
      const ipAddress = activity.target_id || activity.target_name ||
                        (activity.metadata && activity.metadata.ip_address) ||
                        activity.ip_address
      const scenario = activity.scenario || (activity.metadata && activity.metadata.scenario) || tr('security violation')
      const origin = (activity.metadata && activity.metadata.origin) || activity.origin || 'crowdsec'

      // Check if this is a Suricata auto-ban
      if (origin === 'suricata' || (origin === 'cscli' && scenario.includes('Suricata'))) {
        // Extract clean signature from scenario if it's a Suricata alert
        let signature = scenario
        if (scenario.includes('Suricata IDS Alert:')) {
          signature = scenario.replace('Suricata IDS Alert:', '').trim()
          // Remove severity suffix if present
          signature = signature.replace(/\s*\(Severity:.*\)$/, '')
        } else if (scenario.startsWith('suricata:')) {
          signature = scenario.split(':').slice(2).join(':').trim()
        }
        return tr('Suricata auto-banned {0} for {1}', [formatIP(ipAddress), signature])
      }

      // Map origin to friendly names
      let displayOrigin = origin
      if (origin === 'cscli' || origin === 'crowdsec') {
        displayOrigin = tr('CrowdSec')
      } else if (origin === 'suricata') {
        displayOrigin = 'Suricata'
      } else if (origin === 'manual') {
        displayOrigin = tr('Manual')
      } else {
        // Default to CrowdSec if origin is unknown/system
        displayOrigin = tr('CrowdSec')
      }

      return tr('{0} banned {1} for {2}', [displayOrigin, ipAddress, scenario])
    }
    if (activity.event_type === 'ban_expired' || activity.event_type === 'security_ban_expired') {
      const ipAddress = activity.ip_address || activity.target_name
      return tr('Ban for IP {0} expired', [ipAddress])
    }
  }

  // System events
  if (activity.type === 'system') {
    // Service events
    if (activity.event_type === 'gateway_started') return tr('Gateway started')
    if (activity.event_type === 'gateway_stopped') return tr('Gateway stopped')
    if (activity.event_type === 'agent_connected') {
      return tr('Agent connected{0}', [activity.agent_id ? ': ' + activity.agent_id : ''])
    }
    if (activity.event_type === 'agent_disconnected') {
      return tr('Agent disconnected{0}', [activity.agent_id ? ': ' + activity.agent_id : ''])
    }

    // Auth events
    if (activity.event_type === 'user_login') {
      return tr('User logged in{0}', [activity.actor_username ? ': ' + activity.actor_username : ''])
    }
    if (activity.event_type === 'user_logout') {
      return tr('User logged out{0}', [activity.actor_username ? ': ' + activity.actor_username : ''])
    }
    if (activity.event_type === 'user_login_failed') {
      return tr('Login attempt failed')
    }

    // User management events
    if (activity.event_type === 'user_created') {
      return tr('User created{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }
    if (activity.event_type === 'user_deleted') {
      return tr('User deleted{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }
    if (activity.event_type === 'user_disabled') {
      return tr('User disabled{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }
    if (activity.event_type === 'user_enabled') {
      return tr('User enabled{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }
    if (activity.event_type === 'user_role_changed') {
      return tr('User role changed{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }

    // VPN management events
    if (activity.event_type === 'interface_created') {
      return tr('Interface created{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }
    if (activity.event_type === 'interface_deleted') {
      return tr('Interface deleted{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }
    if (activity.event_type === 'peer_created') {
      return tr('Peer created{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }
    if (activity.event_type === 'peer_deleted') {
      return tr('Peer deleted{0}', [activity.target_name ? ': ' + activity.target_name : ''])
    }

    // Default system event message
    return activity.event_type.replace(/_/g, ' ')
  }

  // OpenVPN client events (same format as WireGuard peers)
  if (activity.type === 'openvpn_client') {
    const clientName = activity.peer_name || tr('Client')
    if (activity.event_type === 'openvpn_client_connected') {
      return tr('{0} connected', [clientName])
    }
    if (activity.event_type === 'openvpn_client_disconnected') {
      return tr('{0} disconnected', [clientName])
    }
  }

  // IPSec client events
  if (activity.type === 'ipsec_client') {
    const clientName = activity.peer_name || tr('IPSec Client')
    if (activity.event_type === 'ipsec_client_connected') {
      return tr('{0} connected{1}', [clientName, activity.virtual_address ? ' (' + activity.virtual_address + ')' : ''])
    }
    if (activity.event_type === 'ipsec_client_disconnected') {
      return tr('{0} disconnected', [clientName])
    }
  }

  // Peer events
  if (activity.type === 'peer') {
    // Use peer_name if available, otherwise fall back to public key
    const peerIdentifier = activity.peer_name || (activity.peer_key ? activity.peer_key.substring(0, 8) + '...' : tr('Unknown peer'))

    // Health change events for VPN exit points
    if (activity.event_type === 'exit_health_change') {
      const exitName = activity.peer_name || tr('VPN Exit')
      if (activity.new_status === 'healthy') {
        return tr('{0} is now healthy', [exitName])
      } else if (activity.new_status === 'unhealthy') {
        return tr('{0} became unhealthy (no internet)', [exitName])
      } else if (activity.new_status === 'degraded') {
        return tr('{0} is degraded', [exitName])
      }
      return tr('{0} health changed: {1} → {2}', [exitName, activity.old_status, activity.new_status])
    }

    if (activity.event_type === 'connected') {
      return tr('{0} connected{1}', [activity.peer_name ? activity.peer_name : tr('Peer'), !activity.peer_name && activity.peer_key ? ' (' + activity.peer_key.substring(0, 8) + '...)' : ''])
    }
    if (activity.event_type === 'disconnected') {
      const reason = activity.disconnect_reason ? ` (${activity.disconnect_reason})` : ''
      return tr('{0} disconnected{1}{2}', [activity.peer_name ? activity.peer_name : tr('Peer'), !activity.peer_name && activity.peer_key ? ' (' + activity.peer_key.substring(0, 8) + '...)' : '', reason])
    }
  }

  // Interface events
  if (activity.event_type === 'state_change_up') return tr('Interface came up')
  if (activity.event_type === 'state_change_down') return tr('Interface went down')
  if (activity.event_type === 'start') return tr('Interface started')
  if (activity.event_type === 'stop') return tr('Interface stopped')
  if (activity.event_type === 'restart') return tr('Interface restarted')

  // OpenVPN events
  if (activity.event_type === 'openvpn_started') {
    return tr('OpenVPN interface started{0}', [activity.target_name ? ': ' + activity.target_name : ''])
  }
  if (activity.event_type === 'openvpn_stopped') {
    return tr('OpenVPN interface stopped{0}', [activity.target_name ? ': ' + activity.target_name : ''])
  }
  if (activity.event_type === 'openvpn_restarted') {
    return tr('OpenVPN interface restarted{0}', [activity.target_name ? ': ' + activity.target_name : ''])
  }
  if (activity.event_type === 'openvpn_autostart_changed') {
    const autostartStatus = activity.metadata && activity.metadata.autostart ? tr('enabled') : tr('disabled')
    return tr('Autostart {0}{1}', [autostartStatus, activity.target_name ? tr(' for {0}', [activity.target_name]) : ''])
  }

  return activity.event_type
}

const getRelativeTime = (timestamp) => {
  const now = new Date()
  const then = new Date(timestamp)
  const diffMs = now - then
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 1) return tr('Just now')
  if (diffMins < 60) return tr('{0}m ago', [diffMins])
  if (diffHours < 24) return tr('{0}h ago', [diffHours])
  return tr('{0}d ago', [diffDays])
}

// Helper function to format bytes
const formatBytes = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

onMounted(() => {
  // Load initial data
  loadActivity()

  // Subscribe to activity updates (WebSocket managed globally by App.vue)
  const unsubscribePeer = on('peer_activity_update', handlePeerActivityUpdate)
  const unsubscribeInterface = on('interface_status_update', handleInterfaceStatusUpdate)
  const unsubscribeSystem = on('system_activity_update', handleSystemActivityUpdate)
  const unsubscribeBanCreated = on('security_ban_created', handleSecurityBanCreated)
  const unsubscribeBanExpired = on('security_ban_expired', handleSecurityBanExpired)
  const unsubscribeSuricata = on('suricata_activity_update', handleSuricataActivityUpdate)
  // OpenVPN client events
  const unsubscribeOpenVPNClientConnected = on('openvpn_client_connected', handleOpenVPNClientConnected)
  const unsubscribeOpenVPNClientDisconnected = on('openvpn_client_disconnected', handleOpenVPNClientDisconnected)
  // IPSec client events
  const unsubscribeIPSecClientConnected = on('ipsec_client_connected', handleIPSecClientConnected)
  const unsubscribeIPSecClientDisconnected = on('ipsec_client_disconnected', handleIPSecClientDisconnected)

  // Cleanup on unmount
  onUnmounted(() => {
    unsubscribePeer()
    unsubscribeInterface()
    unsubscribeSystem()
    unsubscribeBanCreated()
    unsubscribeBanExpired()
    unsubscribeSuricata()
    unsubscribeOpenVPNClientConnected()
    unsubscribeOpenVPNClientDisconnected()
    unsubscribeIPSecClientConnected()
    unsubscribeIPSecClientDisconnected()
  })
})
</script>
