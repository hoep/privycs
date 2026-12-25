import { tr } from '@/i18n'
import {
  DevicePhoneMobileIcon,
  ComputerDesktopIcon,
  ServerIcon,
  GlobeAltIcon,
  SignalIcon,
  QuestionMarkCircleIcon,
  ShieldCheckIcon,
  UserIcon,
  CommandLineIcon
} from '@heroicons/vue/24/outline'
import LaptopIcon from '@/components/icons/LaptopIcon.vue'

/**
 * Peer type definitions with icons and colors
 */
export const PEER_TYPES = {
  mobile: {
    value: 'mobile',
    label: tr('Mobile'),
    icon: DevicePhoneMobileIcon,
    color: 'blue',
    description: tr('Smartphone or Tablet')
  },
  laptop: {
    value: 'laptop',
    label: tr('Laptop'),
    icon: LaptopIcon,
    color: 'indigo',
    description: tr('Laptop Computer')
  },
  desktop: {
    value: 'desktop',
    label: tr('Desktop'),
    icon: ComputerDesktopIcon,
    color: 'purple',
    description: tr('Desktop PC')
  },
  server: {
    value: 'server',
    label: tr('Server'),
    icon: ServerIcon,
    color: 'green',
    description: tr('Server or VM')
  },
  router: {
    value: 'router',
    label: tr('Router'),
    icon: GlobeAltIcon,
    color: 'orange',
    description: tr('Router or Gateway')
  },
  iot: {
    value: 'iot',
    label: tr('IoT Device'),
    icon: SignalIcon,
    color: 'cyan',
    description: tr('IoT or Sensor Device')
  },
  vpn_exit: {
    value: 'vpn_exit',
    label: tr('VPN Exit Node'),
    icon: ShieldCheckIcon,
    color: 'emerald',
    description: tr('VPN Exit Node / Provider')
  },
  connect_client: {
    value: 'connect_client',
    label: tr('Connect Client'),
    icon: CommandLineIcon,
    color: 'teal',
    description: tr('NAT Traversal CLI Client (privycs-connect)')
  },
  openvpn_client: {
    value: 'openvpn_client',
    label: tr('OpenVPN Client'),
    icon: UserIcon,
    color: 'orange',
    description: tr('OpenVPN Client Connection')
  },
  other: {
    value: 'other',
    label: tr('Other'),
    icon: QuestionMarkCircleIcon,
    color: 'gray',
    description: tr('Other Device Type')
  }
}

/**
 * Get peer type configuration
 * @param {string} type - Peer type identifier
 * @returns {object} Peer type configuration
 */
export function getPeerType(type) {
  return PEER_TYPES[type] || PEER_TYPES.other
}

/**
 * Get icon component for peer type
 * @param {string} type - Peer type identifier
 * @returns {Component} Heroicon component
 */
export function getPeerTypeIcon(type) {
  const peerType = getPeerType(type)
  return peerType.icon
}

/**
 * Get color for peer type
 * @param {string} type - Peer type identifier
 * @returns {string} Tailwind color name
 */
export function getPeerTypeColor(type) {
  const peerType = getPeerType(type)
  return peerType.color
}

/**
 * Get all peer types as array (for icon lookups and display)
 * @returns {Array} Array of all peer type configurations
 */
export function getAllPeerTypes() {
  return Object.values(PEER_TYPES)
}

// Peer types that should not appear in the WireGuard peer creation dropdown
const INTERNAL_PEER_TYPES = ['openvpn_client']

/**
 * Get selectable peer types for WireGuard peer creation dropdowns
 * Excludes protocol-specific types that are only used for display/icon lookup
 * @returns {Array} Array of peer type configurations
 */
export function getSelectablePeerTypes() {
  return Object.values(PEER_TYPES).filter(t => !INTERNAL_PEER_TYPES.includes(t.value))
}

/**
 * Get Tailwind CSS classes for peer type avatar background
 * @param {string} type - Peer type identifier
 * @param {string} size - Size variant (sm, md, lg)
 * @returns {string} Tailwind CSS classes
 */
export function getPeerTypeAvatarClasses(type, size = 'md') {
  const color = getPeerTypeColor(type)

  const sizeClasses = {
    sm: 'w-6 h-6',
    md: 'w-8 h-8',
    lg: 'w-10 h-10',
    xl: 'w-12 h-12'
  }

  const colorClasses = {
    blue: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300',
    indigo: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300',
    purple: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300',
    green: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300',
    orange: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300',
    cyan: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300',
    emerald: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300',
    teal: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300',
    gray: 'bg-primary-100 text-primary-600 dark:bg-primary-900 dark:text-primary-300'
  }

  return `${sizeClasses[size]} ${colorClasses[color]} rounded-full flex items-center justify-center flex-shrink-0`
}

/**
 * Get icon size classes
 * @param {string} size - Size variant (sm, md, lg)
 * @returns {string} Tailwind CSS classes for icon
 */
export function getPeerTypeIconClasses(size = 'md') {
  const iconSizes = {
    sm: 'w-3 h-3',
    md: 'w-4 h-4',
    lg: 'w-5 h-5',
    xl: 'w-6 h-6'
  }

  return iconSizes[size]
}
