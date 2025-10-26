/**
 * IP Address Formatting Utilities
 *
 * Provides functions for formatting and compressing IPv4 and IPv6 addresses
 * for display in the UI.
 *
 * @module utils/ipFormat
 */

/**
 * Compresses an IPv6 address to its shortest canonical form
 *
 * Examples:
 * - 2a06:4880:0000:0000:0000:0000:0000:0004 → 2a06:4880::4
 * - 2001:0db8:0000:0000:0001:0000:0000:0001 → 2001:db8::1:0:0:1
 * - fe80:0000:0000:0000:0204:61ff:fe9d:f156 → fe80::204:61ff:fe9d:f156
 * - ::1 → ::1 (already compressed)
 *
 * @param {string} ipv6 - IPv6 address (expanded or compressed)
 * @returns {string} Compressed IPv6 address in canonical form
 */
export function compressIPv6(ipv6) {
  if (!ipv6) return ipv6;

  // If it's not an IPv6 address (no colons), return as-is
  if (!ipv6.includes(':')) return ipv6;

  try {
    // Split by colons
    let parts = ipv6.split(':');

    // Handle :: notation (already compressed)
    if (parts.includes('')) {
      // Already has :: notation, but might have leading zeros
      parts = parts.map(part => {
        if (part === '') return '';
        // Remove leading zeros, keep at least one digit
        return part.replace(/^0+/, '') || '0';
      });
      return parts.join(':');
    }

    // Expand to 8 parts if needed
    if (parts.length < 8) {
      const missing = 8 - parts.length;
      const emptyIndex = parts.indexOf('');
      if (emptyIndex >= 0) {
        const zeros = new Array(missing).fill('0');
        parts.splice(emptyIndex, 1, ...zeros);
      }
    }

    // Remove leading zeros from each part
    parts = parts.map(part => part.replace(/^0+/, '') || '0');

    // Find the longest sequence of consecutive zeros
    let maxZeroStart = -1;
    let maxZeroLength = 0;
    let currentZeroStart = -1;
    let currentZeroLength = 0;

    for (let i = 0; i < parts.length; i++) {
      if (parts[i] === '0') {
        if (currentZeroStart === -1) {
          currentZeroStart = i;
          currentZeroLength = 1;
        } else {
          currentZeroLength++;
        }

        // Update max if current sequence is longer
        if (currentZeroLength > maxZeroLength) {
          maxZeroStart = currentZeroStart;
          maxZeroLength = currentZeroLength;
        }
      } else {
        currentZeroStart = -1;
        currentZeroLength = 0;
      }
    }

    // Only compress if there are at least 2 consecutive zeros
    if (maxZeroLength >= 2) {
      // Replace the longest zero sequence with ::
      const before = parts.slice(0, maxZeroStart);
      const after = parts.slice(maxZeroStart + maxZeroLength);

      // Handle edge cases
      if (before.length === 0 && after.length === 0) {
        return '::';
      } else if (before.length === 0) {
        return '::' + after.join(':');
      } else if (after.length === 0) {
        return before.join(':') + '::';
      } else {
        return before.join(':') + '::' + after.join(':');
      }
    }

    // No compression needed, just return with leading zeros removed
    return parts.join(':');
  } catch (error) {
    console.warn('Failed to compress IPv6 address:', ipv6, error);
    return ipv6; // Return original on error
  }
}

/**
 * Formats an IP address (IPv4 or IPv6) for display
 * - IPv6 addresses are compressed to shortest form
 * - IPv4 addresses are returned as-is
 *
 * @param {string} ip - IP address (IPv4 or IPv6)
 * @returns {string} Formatted IP address
 */
export function formatIP(ip) {
  if (!ip) return ip;

  // Check if it's IPv6 (contains colons)
  if (ip.includes(':')) {
    return compressIPv6(ip);
  }

  // IPv4 or other format - return as-is
  return ip;
}

/**
 * Checks if an IP address is IPv6
 *
 * @param {string} ip - IP address
 * @returns {boolean} True if IPv6, false otherwise
 */
export function isIPv6(ip) {
  return ip && ip.includes(':');
}

/**
 * Checks if an IP address is IPv4
 *
 * @param {string} ip - IP address
 * @returns {boolean} True if IPv4, false otherwise
 */
export function isIPv4(ip) {
  if (!ip) return false;
  // Simple check: contains dots and no colons
  return ip.includes('.') && !ip.includes(':');
}
