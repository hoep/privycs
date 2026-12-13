// RX/TX rate from cumulative byte counters, for the dashboard Network card.
//
// Pure: takes the previous measurement and returns the rates plus the next
// measurement to keep. The caller owns where that state lives.

const ZERO = { rxRate: '0 B/s', txRate: '0 B/s' }

// No real link sustains more than this; a larger delta is a counter jump.
const MAX_BPS = 5 * 1024 * 1024 * 1024 // 5 GiB/s (~40 Gbps)

/**
 * @param {object|null} prev  previous measurement ({ rxBytes, txBytes, timestamp, rxRate, txRate }) or null
 * @param {object|null} network  { total_rx_bytes, total_tx_bytes }
 * @param {number} now  current time in ms
 * @param {(bytes:number)=>string} formatBytes
 * @returns {{ rates: {rxRate:string, txRate:string}, next: object|null }}
 */
export function computeRxTxRates(prev, network, now, formatBytes) {
  if (!network) return { rates: ZERO, next: prev }

  const rxBytes = network.total_rx_bytes || 0
  const txBytes = network.total_tx_bytes || 0
  const baseline = { rxBytes, txBytes, timestamp: now, ...ZERO }

  // Both counters at 0 means no gateway sample has arrived yet (missing fields
  // are coerced to 0 upstream). Using it as a baseline turned the first real
  // reading -- the host's byte total since boot -- into one huge "rate".
  if (rxBytes === 0 && txBytes === 0) return { rates: ZERO, next: null }

  if (!prev) return { rates: ZERO, next: baseline }

  // The counters only advance every few seconds, but this runs on every metric
  // tick. Unchanged bytes: hold the last rate and keep the baseline, so the time
  // window spans to the next real change.
  if (rxBytes === prev.rxBytes && txBytes === prev.txBytes) {
    return { rates: { rxRate: prev.rxRate, txRate: prev.txRate }, next: prev }
  }

  // A counter that went backwards was reset (reboot, interface re-created,
  // different source): no rate can be derived from it.
  if (rxBytes < prev.rxBytes || txBytes < prev.txBytes) return { rates: ZERO, next: baseline }

  // Implausible windows: too short (double tick) or too long (dashboard was in
  // the background). Re-baseline; the next normal sample yields the real rate.
  const seconds = (now - prev.timestamp) / 1000
  if (seconds < 1 || seconds > 120) return { rates: ZERO, next: baseline }

  const rxBps = (rxBytes - prev.rxBytes) / seconds
  const txBps = (txBytes - prev.txBytes) / seconds
  if (rxBps > MAX_BPS || txBps > MAX_BPS) return { rates: ZERO, next: baseline }

  const rates = { rxRate: formatBytes(rxBps) + '/s', txRate: formatBytes(txBps) + '/s' }
  return { rates, next: { rxBytes, txBytes, timestamp: now, ...rates } }
}
