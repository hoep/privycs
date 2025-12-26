import {
  DevicePhoneMobileIcon,
  ComputerDesktopIcon,
  ServerIcon,
  GlobeAltIcon,
  SignalIcon,
  QuestionMarkCircleIcon,
  ShieldCheckIcon
} from '@heroicons/vue/24/outline'
import LaptopIcon from '@/components/icons/LaptopIcon.vue'

/**
 * Peer type definitions with icons and colors
 */
export const PEER_TYPES = {
  mobile: {
    value: 'mobile',
    label: 'Mobile',
    icon: DevicePhoneMobileIcon,
    color: 'blue',
    description: 'Smartphone or Tablet'
  },
  laptop: {
    value: 'laptop',
    label: 'Laptop',
    icon: LaptopIcon,
    color: 'indigo',
    description: 'Laptop Computer'
  },
  desktop: {
    value: 'desktop',
    label: 'Desktop',
    icon: ComputerDesktopIcon,
    color: 'purple',
    description: 'Desktop PC'
  },
  server: {
    value: 'server',
    label: 'Server',
    icon: ServerIcon,
    color: 'green',
    description: 'Server or VM'
  },
  router: {
    value: 'router',
    label: 'Router',
    icon: GlobeAltIcon,
    color: 'orange',
    description: 'Router or Gateway'
  },
  iot: {
    value: 'iot',
    label: 'IoT Device',
    icon: SignalIcon,
    color: 'cyan',
    description: 'IoT or Sensor Device'
  },
  vpn_exit: {
    value: 'vpn_exit',
    label: 'VPN Exit Node',
    icon: ShieldCheckIcon,
    color: 'emerald',
    description: 'VPN Exit Node / Provider'
  },
  other: {
    value: 'other',
    label: 'Other',
    icon: QuestionMarkCircleIcon,
    color: 'gray',
    description: 'Other Device Type'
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
 * Get all peer types as array (for dropdowns)
 * @returns {Array} Array of peer type configurations
 */
export function getAllPeerTypes() {
  return Object.values(PEER_TYPES)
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
    blue: 'bg-info-100 text-info-600 dark:bg-info-900 dark:text-info-300',
    indigo: 'bg-secondary-100 text-secondary-600 dark:bg-secondary-900 dark:text-secondary-300',
    purple: 'bg-secondary-100 text-secondary-600 dark:bg-secondary-900 dark:text-secondary-300',
    green: 'bg-success-100 text-success-600 dark:bg-success-900 dark:text-success-300',
    orange: 'bg-warning-100 text-warning-600 dark:bg-warning-900 dark:text-warning-300',
    cyan: 'bg-secondary-100 text-secondary-600 dark:bg-secondary-900 dark:text-secondary-300',
    emerald: 'bg-success-100 text-success-600 dark:bg-success-900 dark:text-success-300',
    gray: 'bg-secondary-100 text-secondary-600 dark:bg-secondary-900 dark:text-secondary-300'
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
