import { describe, it, expect } from 'vitest'
import { computeRxTxRates } from './networkRate'

const fmt = (b) => `${Math.round(b)} B`
const net = (rx, tx) => ({ total_rx_bytes: rx, total_tx_bytes: tx })
const GB = 1024 * 1024 * 1024

describe('computeRxTxRates', () => {
  it('does not take a sample without counters as baseline (first-frame spike)', () => {
    // Dashboard shape before the first gateway frame: counters coerced to 0.
    let r = computeRxTxRates(null, net(0, 0), 1000, fmt)
    expect(r.rates.rxRate).toBe('0 B/s')
    expect(r.next).toBeNull()

    // First real frame: the host's total since boot. Must not become a rate.
    r = computeRxTxRates(r.next, net(1.2 * GB, 0.09 * GB), 2800, fmt)
    expect(r.rates).toEqual({ rxRate: '0 B/s', txRate: '0 B/s' })
    expect(r.next.rxBytes).toBe(1.2 * GB)

    // Next frame 5 s later: the real rate.
    r = computeRxTxRates(r.next, net(1.2 * GB + 50000, 0.09 * GB + 10000), 7800, fmt)
    expect(r.rates).toEqual({ rxRate: '10000 B/s', txRate: '2000 B/s' })
  })

  it('holds the last rate while the counters are unchanged', () => {
    const prev = { rxBytes: 100, txBytes: 50, timestamp: 0, rxRate: '7 B/s', txRate: '3 B/s' }
    const r = computeRxTxRates(prev, net(100, 50), 500, fmt)
    expect(r.rates).toEqual({ rxRate: '7 B/s', txRate: '3 B/s' })
    expect(r.next).toBe(prev)
  })

  it('re-baselines when a counter goes backwards', () => {
    const prev = { rxBytes: 5000, txBytes: 5000, timestamp: 0, rxRate: '1 B/s', txRate: '1 B/s' }
    const r = computeRxTxRates(prev, net(100, 6000), 5000, fmt)
    expect(r.rates).toEqual({ rxRate: '0 B/s', txRate: '0 B/s' })
    expect(r.next.rxBytes).toBe(100)
  })

  it('re-baselines on implausible windows and magnitudes', () => {
    const prev = { rxBytes: 0, txBytes: 1, timestamp: 0, rxRate: '0 B/s', txRate: '0 B/s' }
    expect(computeRxTxRates(prev, net(10, 1), 500, fmt).rates.rxRate).toBe('0 B/s')
    expect(computeRxTxRates(prev, net(10, 1), 200000, fmt).rates.rxRate).toBe('0 B/s')
    expect(computeRxTxRates(prev, net(60 * GB, 1), 2000, fmt).rates.rxRate).toBe('0 B/s')
  })

  it('leaves the state alone without network data', () => {
    const prev = { rxBytes: 1, txBytes: 1, timestamp: 0, rxRate: '0 B/s', txRate: '0 B/s' }
    expect(computeRxTxRates(prev, null, 1000, fmt).next).toBe(prev)
  })
})
