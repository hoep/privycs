// The rollups hold the traffic of each period. Its rate is that traffic divided
// by the length of the period, not the difference to the period before.
const SECONDS = { '1min': 60, '5min': 300, hourly: 3600, daily: 86400 }

/** Seconds covered by one row of a rollup table (or of its type). */
export function bucketSeconds(table) {
  const type = String(table || '').split('_').pop()
  return SECONDS[type] || 60
}

/** Average rate of a period in MB/s. */
export const rateMBps = (bytes, seconds) => Math.max(0, bytes || 0) / seconds / 1024 / 1024
