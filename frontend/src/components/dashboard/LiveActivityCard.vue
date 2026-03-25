<template>
  <div class="card overflow-hidden">
    <!-- Header -->
    <div class="p-6 border-b border-border">
      <div class="flex items-center justify-between">
        <h3 class="text-xl font-semibold text-text flex items-center space-x-3">
          <div class="p-2 rounded-lg bg-secondary-600">
            <component :is="ClockIcon" class="h-5 w-5 text-white" />
          </div>
          <span>Live Activity</span>
        </h3>
        <!-- Time Range Filters -->
        <div class="flex items-center space-x-2">
          <button
            v-for="range in timeRanges"
            :key="range.value"
            @click="selectedRange = range.value; loadActivity()"
            :class="[
              'px-3 py-1 text-sm font-medium rounded-lg transition-colors',
              selectedRange === range.value
                ? 'bg-primary-600 text-white'
                : 'subcard text-text hover:bg-surface-tertiary'
            ]"
          >
            {{ range.label }}
          </button>
        </div>
      </div>
    </div>

    <!-- Activity Timeline -->
    <div class="p-6">
      <div v-if="isLoading" class="text-center py-8">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-secondary-600 border-r-transparent"></div>
        <p class="mt-2 text-sm text-text-secondary">Loading activity...</p>
      </div>

      <div v-else-if="activities.length === 0" class="text-center py-12">
        <component :is="ClockIcon" class="mx-auto h-12 w-12 text-text-tertiary" />
        <h3 class="mt-4 text-sm font-medium text-text">No recent activity</h3>
        <p class="mt-2 text-sm text-text-secondary">
          Activity events will appear here in real-time
        </p>
      </div>

      <div v-else class="space-y-3 max-h-96 overflow-y-auto scrollbar-hide">
        <div
          v-for="activity in activities"
          :key="activity.id"
          class="flex items-start space-x-3 p-3 rounded-xl subcard hover:bg-card transition-all duration-200 border border-transparent hover:border-border"
        >
          <!-- Icon - Health change events get HeartIcon, peer events get PeerAvatar, OpenVPN clients get orange icon, others get default icon -->
          <div v-if="activity.type === 'peer' && activity.event_type === 'exit_health_change'" class="flex-shrink-0">
            <div
              :class="[
                'h-8 w-8 rounded-full flex items-center justify-center',
                activity.new_status === 'healthy'
                  ? 'bg-success-100 text-success-600 dark:bg-success-900 dark:text-success-300'
                  : 'bg-error-100 text-error-600 dark:bg-error-900 dark:text-error-300'
              ]"
            >
              <component :is="HeartIcon" class="h-4 w-4" />
            </div>
          </div>
          <div v-else-if="activity.type === 'peer'" class="flex-shrink-0">
            <PeerAvatar :peer-type="activity.peer_type || 'other'" size="md" />
          </div>
          <!-- OpenVPN client events - primary theme (unified with WireGuard) -->
          <div v-else-if="activity.type === 'openvpn_client'" class="flex-shrink-0">
            <div
              :class="[
                'h-8 w-8 rounded-full flex items-center justify-center',
                activity.event_type === 'openvpn_client_connected'
                  ? 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300'
                  : 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300'
              ]"
            >
              <component :is="getActivityIcon(activity.type, activity.event_type)" class="h-4 w-4" />
            </div>
          </div>
          <div
            v-else
            :class="[
              'flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center text-xs font-medium',
              getActivityColor(activity.event_type, activity.severity)
            ]"
          >
            <component :is="getActivityIcon(activity.type, activity.event_type)" class="h-4 w-4" />
          </div>

          <!-- Content -->
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-text">
              {{ getActivityMessage(activity) }}
            </p>
            <div class="flex items-center space-x-2 mt-1">
              <p class="text-xs text-text-secondary">
                {{ getRelativeTime(activity.timestamp) }}
              </p>
              <span class="text-xs text-text-tertiary">•</span>
              <p class="text-xs text-text-secondary">
                {{ getInterfaceDisplay(activity) }}
              </p>
              <span v-if="activity.peer_endpoint" class="text-xs text-text-tertiary">•</span>
              <p v-if="activity.peer_endpoint" class="text-xs text-text-secondary">
                {{ formatIP(activity.peer_endpoint) }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api.js'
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
const selectedRange = ref('1h')

const timeRanges = [
  { label: '1h', value: '1h' },
  { label: '24h', value: '24h' },
  { label: '7d', value: '7d' },
  { label: 'All', value: 'all' }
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

// Check if activity is duplicate (same event within 2 seconds)
const isDuplicateActivity = (newActivity) => {
  const timeWindow = 2000 // 2 seconds in milliseconds

  return activities.value.some(existing => {
    // Check if same event type
    if (existing.event_type !== newActivity.event_type) return false

    // For peer events, check peer identity (either by key or name)
    if (newActivity.type === 'peer' && existing.type === 'peer') {
      // Must match either peer_key or peer_name
      const keyMatch = existing.peer_key && newActivity.peer_key && existing.peer_key === newActivity.peer_key
      const nameMatch = existing.peer_name && newActivity.peer_name && existing.peer_name === newActivity.peer_name

      if (!keyMatch && !nameMatch) return false
    } else {
      // For non-peer events, interface name must match
      if (existing.interface_name !== newActivity.interface_name) return false
    }

    // Check if within time window (2 seconds) - tighter window to catch true duplicates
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
const loadActivity = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/activity?range=${selectedRange.value}&limit=1000`)
    if (response.status === 'success') {
      // Filter events: Remove alerts, keep only bans/unbans and other activities
      const allEvents = response.events || []
      const dbEvents = allEvents.filter(event => {
        // FILTER 1: Remove Suricata alert events (suricata_alert, suricata_alert_banned)
        if (event.event_type === 'suricata_alert' || event.event_type === 'suricata_alert_banned') {
          console.log('[LiveActivity] Filtered out Suricata alert event (alerts not shown in Live Activity):', event.event_type)
          return false
        }

        // FILTER 2: Remove CrowdSec bans triggered by Suricata (redundant with Suricata auto-ban events)
        if (event.event_type === 'security_ban_created' || event.event_type === 'ban_created') {
          const scenario = event.scenario || (event.metadata && event.metadata.scenario) || ''
          const origin = event.origin || (event.metadata && event.metadata.origin) || 'crowdsec'

          // Skip if this is a Suricata-triggered CrowdSec ban
          if (origin === 'suricata' || (origin === 'cscli' && scenario.includes('Suricata'))) {
            console.log('[LiveActivity] Filtered out Suricata-triggered CrowdSec ban', event)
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

      console.log(`[LiveActivity] Loaded ${dbEvents.length} DB events, preserved ${wsEvents.length} WS events, total ${activities.value.length} events`)
    }
  } catch (error) {
    console.error('[LiveActivity] Failed to load activity:', error)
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
  console.log('[LiveActivity] Interface status update:', data)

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
  console.log('[LiveActivity] Peer activity update:', data)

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
  console.log('[LiveActivity] System activity update:', data)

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
  console.log('[LiveActivity] Security ban created:', data)

  // Filter out CrowdSec bans triggered by Suricata (redundant with Suricata auto-ban events)
  const scenario = data.scenario || ''
  const origin = data.origin || 'crowdsec'

  if (origin === 'suricata' || (origin === 'cscli' && scenario.includes('Suricata'))) {
    console.log('[LiveActivity] Skipping Suricata-triggered CrowdSec ban (redundant)', data)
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
  console.log('[LiveActivity] Security ban expired:', data)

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
  console.log('[LiveActivity] OpenVPN client connected:', data)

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
  console.log('[LiveActivity] OpenVPN client disconnected:', data)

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
  console.log('[LiveActivity] IPSec client connected:', data)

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
  console.log('[LiveActivity] IPSec client disconnected:', data)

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
  console.log('[LiveActivity] Suricata activity update:', data)

  // FILTER: Only show ban/unban events, NOT alerts
  // Skip alert events (suricata_alert, suricata_alert_banned)
  const eventType = data.event_type
  if (eventType === 'suricata_alert' || eventType === 'suricata_alert_banned') {
    console.log('[LiveActivity] Skipping Suricata alert event (alerts filtered out, only bans shown):', eventType)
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
    return 'OpenVPN'
  }

  // For IPSec client events, show "IPSec" as fallback
  if (activity.type === 'ipsec_client' ||
      activity.event_type === 'ipsec_client_connected' ||
      activity.event_type === 'ipsec_client_disconnected') {
    return 'IPSec'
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
    const signature = activity.signature || 'Security threat'
    const srcIp = activity.src_ip || 'unknown'
    const autoBan = activity.auto_ban || activity.event_type === 'suricata_alert_banned'

    if (autoBan) {
      return `${signature} detected from ${formatIP(srcIp)} (auto-banned)`
    }
    return `${signature} detected from ${formatIP(srcIp)}`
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
                      'security threat'
    return `Suricata auto-banned ${formatIP(ipAddress)} for ${signature}`
  }

  // Suricata service/deployment events
  if (activity.event_type && activity.event_type.startsWith('suricata_')) {
    if (activity.event_type === 'suricata_service_start') return 'Suricata service started'
    if (activity.event_type === 'suricata_service_stop') return 'Suricata service stopped'
    if (activity.event_type === 'suricata_service_restart') return 'Suricata service restarted'
    if (activity.event_type.includes('install')) return 'Suricata installed'
    if (activity.event_type.includes('config')) return 'Suricata configuration updated'
    if (activity.event_type.includes('rules')) return 'Suricata rules reloaded'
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
      const scenario = activity.scenario || (activity.metadata && activity.metadata.scenario) || 'security violation'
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
        return `Suricata auto-banned ${formatIP(ipAddress)} for ${signature}`
      }

      // Map origin to friendly names
      let displayOrigin = origin
      if (origin === 'cscli' || origin === 'crowdsec') {
        displayOrigin = 'CrowdSec'
      } else if (origin === 'suricata') {
        displayOrigin = 'Suricata'
      } else if (origin === 'manual') {
        displayOrigin = 'Manual'
      } else {
        // Default to CrowdSec if origin is unknown/system
        displayOrigin = 'CrowdSec'
      }

      return `${displayOrigin} banned ${ipAddress} for ${scenario}`
    }
    if (activity.event_type === 'ban_expired' || activity.event_type === 'security_ban_expired') {
      const ipAddress = activity.ip_address || activity.target_name
      return `Ban for IP ${ipAddress} expired`
    }
  }

  // System events
  if (activity.type === 'system') {
    // Service events
    if (activity.event_type === 'gateway_started') return 'Gateway started'
    if (activity.event_type === 'gateway_stopped') return 'Gateway stopped'
    if (activity.event_type === 'agent_connected') {
      return `Agent connected${activity.agent_id ? ': ' + activity.agent_id : ''}`
    }
    if (activity.event_type === 'agent_disconnected') {
      return `Agent disconnected${activity.agent_id ? ': ' + activity.agent_id : ''}`
    }

    // Auth events
    if (activity.event_type === 'user_login') {
      return `User logged in${activity.actor_username ? ': ' + activity.actor_username : ''}`
    }
    if (activity.event_type === 'user_logout') {
      return `User logged out${activity.actor_username ? ': ' + activity.actor_username : ''}`
    }
    if (activity.event_type === 'user_login_failed') {
      return 'Login attempt failed'
    }

    // User management events
    if (activity.event_type === 'user_created') {
      return `User created${activity.target_name ? ': ' + activity.target_name : ''}`
    }
    if (activity.event_type === 'user_deleted') {
      return `User deleted${activity.target_name ? ': ' + activity.target_name : ''}`
    }
    if (activity.event_type === 'user_disabled') {
      return `User disabled${activity.target_name ? ': ' + activity.target_name : ''}`
    }
    if (activity.event_type === 'user_enabled') {
      return `User enabled${activity.target_name ? ': ' + activity.target_name : ''}`
    }
    if (activity.event_type === 'user_role_changed') {
      return `User role changed${activity.target_name ? ': ' + activity.target_name : ''}`
    }

    // VPN management events
    if (activity.event_type === 'interface_created') {
      return `Interface created${activity.target_name ? ': ' + activity.target_name : ''}`
    }
    if (activity.event_type === 'interface_deleted') {
      return `Interface deleted${activity.target_name ? ': ' + activity.target_name : ''}`
    }
    if (activity.event_type === 'peer_created') {
      return `Peer created${activity.target_name ? ': ' + activity.target_name : ''}`
    }
    if (activity.event_type === 'peer_deleted') {
      return `Peer deleted${activity.target_name ? ': ' + activity.target_name : ''}`
    }

    // Default system event message
    return activity.event_type.replace(/_/g, ' ')
  }

  // OpenVPN client events (same format as WireGuard peers)
  if (activity.type === 'openvpn_client') {
    const clientName = activity.peer_name || 'Client'
    if (activity.event_type === 'openvpn_client_connected') {
      return `${clientName} connected`
    }
    if (activity.event_type === 'openvpn_client_disconnected') {
      return `${clientName} disconnected`
    }
  }

  // IPSec client events
  if (activity.type === 'ipsec_client') {
    const clientName = activity.peer_name || 'IPSec Client'
    if (activity.event_type === 'ipsec_client_connected') {
      return `${clientName} connected${activity.virtual_address ? ' (' + activity.virtual_address + ')' : ''}`
    }
    if (activity.event_type === 'ipsec_client_disconnected') {
      return `${clientName} disconnected`
    }
  }

  // Peer events
  if (activity.type === 'peer') {
    // Use peer_name if available, otherwise fall back to public key
    const peerIdentifier = activity.peer_name || (activity.peer_key ? activity.peer_key.substring(0, 8) + '...' : 'Unknown peer')

    // Health change events for VPN exit points
    if (activity.event_type === 'exit_health_change') {
      const exitName = activity.peer_name || 'VPN Exit'
      if (activity.new_status === 'healthy') {
        return `${exitName} is now healthy`
      } else if (activity.new_status === 'unhealthy') {
        return `${exitName} became unhealthy (no internet)`
      } else if (activity.new_status === 'degraded') {
        return `${exitName} is degraded`
      }
      return `${exitName} health changed: ${activity.old_status} → ${activity.new_status}`
    }

    if (activity.event_type === 'connected') {
      return `${activity.peer_name ? activity.peer_name : 'Peer'} connected${!activity.peer_name && activity.peer_key ? ' (' + activity.peer_key.substring(0, 8) + '...)' : ''}`
    }
    if (activity.event_type === 'disconnected') {
      const reason = activity.disconnect_reason ? ` (${activity.disconnect_reason})` : ''
      return `${activity.peer_name ? activity.peer_name : 'Peer'} disconnected${!activity.peer_name && activity.peer_key ? ' (' + activity.peer_key.substring(0, 8) + '...)' : ''}${reason}`
    }
  }

  // Interface events
  if (activity.event_type === 'state_change_up') return 'Interface came up'
  if (activity.event_type === 'state_change_down') return 'Interface went down'
  if (activity.event_type === 'start') return 'Interface started'
  if (activity.event_type === 'stop') return 'Interface stopped'
  if (activity.event_type === 'restart') return 'Interface restarted'

  // OpenVPN events
  if (activity.event_type === 'openvpn_started') {
    return `OpenVPN interface started${activity.target_name ? ': ' + activity.target_name : ''}`
  }
  if (activity.event_type === 'openvpn_stopped') {
    return `OpenVPN interface stopped${activity.target_name ? ': ' + activity.target_name : ''}`
  }
  if (activity.event_type === 'openvpn_restarted') {
    return `OpenVPN interface restarted${activity.target_name ? ': ' + activity.target_name : ''}`
  }
  if (activity.event_type === 'openvpn_autostart_changed') {
    const autostartStatus = activity.metadata && activity.metadata.autostart ? 'enabled' : 'disabled'
    return `Autostart ${autostartStatus}${activity.target_name ? ' for ' + activity.target_name : ''}`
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

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  return `${diffDays}d ago`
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
