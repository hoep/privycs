/**
 * Timezone Utilities
 * Converts UTC timestamps to local timezone for chart display
 */

/**
 * Formats a UTC timestamp string to local time string for chart x-axis
 * @param {string|Date} utcTimestamp - UTC timestamp from API
 * @param {string} format - Format type: 'time' (HH:mm), 'datetime' (DD.MM HH:mm), 'date' (DD.MM.YYYY)
 * @returns {string} Formatted local time string
 */
export function formatChartTime(utcTimestamp, format = 'time') {
  if (!utcTimestamp) return ''

  const date = new Date(utcTimestamp)

  // Check if valid date
  if (isNaN(date.getTime())) return ''

  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const year = date.getFullYear()

  switch (format) {
    case 'time':
      return `${hours}:${minutes}`
    case 'datetime':
      return `${day}.${month} ${hours}:${minutes}`
    case 'date':
      return `${day}.${month}.${year}`
    case 'full':
      return `${day}.${month}.${year} ${hours}:${minutes}`
    default:
      return `${hours}:${minutes}`
  }
}

/**
 * Converts an array of UTC timestamps to local time strings
 * @param {Array<string|Date>} timestamps - Array of UTC timestamps
 * @param {string} format - Format type
 * @returns {Array<string>} Array of formatted local time strings
 */
export function formatChartTimes(timestamps, format = 'time') {
  if (!Array.isArray(timestamps)) return []
  return timestamps.map(ts => formatChartTime(ts, format))
}

/**
 * Gets the current timezone offset string (e.g., "UTC+2")
 * @returns {string} Timezone offset string
 */
export function getTimezoneString() {
  const offset = -new Date().getTimezoneOffset() / 60
  const sign = offset >= 0 ? '+' : '-'
  const absOffset = offset >= 0 ? offset : -offset
  return `UTC${sign}${absOffset}`
}

/**
 * Converts UTC timestamp to local Date object
 * @param {string|Date} utcTimestamp - UTC timestamp
 * @returns {Date} Local Date object
 */
export function utcToLocal(utcTimestamp) {
  return new Date(utcTimestamp)
}
