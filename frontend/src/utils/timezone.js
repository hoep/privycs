import { showDate, showDateTime, showTime } from './dateTime'
/**
 * Timezone Utilities
 * Converts UTC timestamps to local timezone for chart display
 */

/**
 * Formats a timestamp for the x-axis of a chart, as the user has set it
 * @param {string|Date} utcTimestamp - UTC timestamp from API
 * @param {string} format - 'time', 'datetime' (without the year), 'date' or 'full'
 * @returns {string} Formatted time, empty for a missing or unreadable one
 */
export function formatChartTime(utcTimestamp, format = 'time') {
  if (!utcTimestamp || isNaN(new Date(utcTimestamp).getTime())) return ''

  switch (format) {
    case 'datetime':
      return showDateTime(utcTimestamp, { seconds: false, year: false })
    case 'date':
      return showDate(utcTimestamp)
    case 'full':
      return showDateTime(utcTimestamp, { seconds: false })
    default:
      return showTime(utcTimestamp, { seconds: false })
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
