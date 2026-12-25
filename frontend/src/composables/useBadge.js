/**
 * useBadge Composable
 *
 * Provides a unified badge styling system using the chart theme's semantic colors.
 * All badges use the theme's color palette for consistency across the application.
 *
 * Usage:
 *   const { getBadgeClasses, getStatusDotClasses, getProtocolBadgeClasses } = useBadge()
 *   <span :class="getBadgeClasses('success')">Active</span>
 */

import { tr } from '@/i18n'
import { computed } from 'vue'
import { useChartTheme } from '@/composables/useChartTheme'

export function useBadge() {
  const { semanticColors, isDarkMode } = useChartTheme()

  /**
   * Generate CSS classes for a badge based on semantic type
   * @param {string} type - 'success' | 'error' | 'warning' | 'info' | 'primary' | 'secondary' | 'neutral'
   * @param {string} size - 'sm' | 'md' | 'lg'
   * @returns {string} Tailwind CSS classes
   */
  const getBadgeClasses = (type = 'primary', size = 'md') => {
    const sizeClasses = {
      sm: 'px-1.5 py-0.5 text-xs',
      md: 'px-2.5 py-0.5 text-xs',
      lg: 'px-3 py-1 text-sm'
    }

    const baseClasses = `inline-flex items-center rounded-full font-medium ${sizeClasses[size] || sizeClasses.md}`

    // Use theme-based CSS variables for colors
    const typeClasses = {
      success: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300',
      error: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-300',
      warning: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
      info: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300',
      primary: 'bg-primary-100 text-primary-800 dark:bg-primary-900/30 dark:text-primary-300',
      secondary: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
      neutral: 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-secondary'
    }

    return `${baseClasses} ${typeClasses[type] || typeClasses.primary}`
  }

  /**
   * Get status dot classes (small colored indicator)
   * @param {string} type - 'success' | 'error' | 'warning' | 'info' | 'primary'
   * @param {boolean} animate - Whether to add pulse animation
   * @returns {string} Tailwind CSS classes
   */
  const getStatusDotClasses = (type = 'primary', animate = false) => {
    const dotColors = {
      success: 'bg-success-500',
      error: 'bg-error-500',
      warning: 'bg-warning-500',
      info: 'bg-info-500',
      primary: 'bg-primary-500',
      secondary: 'bg-secondary-500'
    }

    const baseClasses = `w-2 h-2 rounded-full ${dotColors[type] || dotColors.primary}`
    return animate ? `${baseClasses} animate-pulse` : baseClasses
  }

  /**
   * Get VPN protocol badge classes - unified for WireGuard and OpenVPN
   * @param {string} protocol - 'wireguard' | 'openvpn' | 'ipsec'
   * @returns {object} { badgeClasses, textClasses, accentColor }
   */
  const getProtocolBadgeClasses = (protocol = 'wireguard') => {
    // All protocols use primary theme color for unified look
    // The distinction comes from the protocol name/icon, not color coding
    return {
      badgeClasses: 'bg-primary-50 dark:bg-primary-900/20',
      textClasses: 'text-primary-700 dark:text-primary-300',
      accentClasses: 'text-primary-600 dark:text-primary-400',
      hoverClasses: 'hover:bg-primary-100 dark:hover:bg-primary-900/30'
    }
  }

  /**
   * Get connection status badge
   * @param {string} status - 'connected' | 'disconnected' | 'pending' | 'error'
   * @returns {object} { classes, dotClasses, label }
   */
  const getConnectionStatusBadge = (status = 'disconnected') => {
    const statusMap = {
      connected: {
        classes: getBadgeClasses('success'),
        dotClasses: getStatusDotClasses('success', true),
        label: tr('Connected')
      },
      active: {
        classes: getBadgeClasses('success'),
        dotClasses: getStatusDotClasses('success', true),
        label: tr('Active')
      },
      online: {
        classes: getBadgeClasses('success'),
        dotClasses: getStatusDotClasses('success', true),
        label: tr('Online')
      },
      disconnected: {
        classes: getBadgeClasses('neutral'),
        dotClasses: getStatusDotClasses('secondary', false),
        label: tr('Disconnected')
      },
      offline: {
        classes: getBadgeClasses('neutral'),
        dotClasses: getStatusDotClasses('secondary', false),
        label: tr('Offline')
      },
      inactive: {
        classes: getBadgeClasses('neutral'),
        dotClasses: getStatusDotClasses('secondary', false),
        label: tr('Inactive')
      },
      pending: {
        classes: getBadgeClasses('warning'),
        dotClasses: getStatusDotClasses('warning', true),
        label: tr('Pending')
      },
      error: {
        classes: getBadgeClasses('error'),
        dotClasses: getStatusDotClasses('error', false),
        label: tr('Error')
      },
      failed: {
        classes: getBadgeClasses('error'),
        dotClasses: getStatusDotClasses('error', false),
        label: tr('Failed')
      },
      revoked: {
        classes: getBadgeClasses('error'),
        dotClasses: getStatusDotClasses('error', false),
        label: tr('Revoked')
      },
      healthy: {
        classes: getBadgeClasses('success'),
        dotClasses: getStatusDotClasses('success', false),
        label: tr('Healthy')
      },
      degraded: {
        classes: getBadgeClasses('warning'),
        dotClasses: getStatusDotClasses('warning', false),
        label: tr('Degraded')
      },
      unhealthy: {
        classes: getBadgeClasses('error'),
        dotClasses: getStatusDotClasses('error', false),
        label: tr('Unhealthy')
      }
    }

    return statusMap[status?.toLowerCase()] || statusMap.disconnected
  }

  /**
   * Get numeric indicator classes (for +/- values)
   * @param {number} value - The numeric value
   * @returns {object} { classes, prefix }
   */
  const getNumericIndicatorClasses = (value) => {
    if (value > 0) {
      return {
        classes: 'text-success-600 dark:text-success-400',
        prefix: '+'
      }
    } else if (value < 0) {
      return {
        classes: 'text-error-600 dark:text-error-400',
        prefix: ''
      }
    }
    return {
      classes: 'text-text-secondary',
      prefix: ''
    }
  }

  /**
   * Get severity badge for alerts/security
   * @param {string} severity - 'critical' | 'high' | 'medium' | 'low' | 'info'
   * @returns {object} { classes, dotClasses }
   */
  const getSeverityBadge = (severity = 'info') => {
    const severityMap = {
      critical: getBadgeClasses('error'),
      high: getBadgeClasses('error'),
      medium: getBadgeClasses('warning'),
      low: getBadgeClasses('info'),
      info: getBadgeClasses('primary')
    }

    return {
      classes: severityMap[severity?.toLowerCase()] || severityMap.info,
      dotClasses: getStatusDotClasses(severity === 'critical' || severity === 'high' ? 'error' : severity === 'medium' ? 'warning' : 'primary')
    }
  }

  return {
    getBadgeClasses,
    getStatusDotClasses,
    getProtocolBadgeClasses,
    getConnectionStatusBadge,
    getNumericIndicatorClasses,
    getSeverityBadge,
    // Expose semantic colors for direct use
    semanticColors,
    isDarkMode
  }
}

export default useBadge
