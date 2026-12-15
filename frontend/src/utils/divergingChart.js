// Helpers for the RX(+)/TX(-) diverging analytics charts (traffic + bandwidth).
//
// Two problems these solve:
//  1) Symmetric axis — RX is plotted positive, TX negative. Without an explicit
//     symmetric bound the zero line drifts and the chart looks clipped/asymmetric.
//     `niceAxisMax(values)` returns a rounded bound used for both +max and -min so
//     the positive and negative halves are exactly the same height.
//  2) All-zero labels — fixed `.toFixed(0)` collapses every sub-unit tick to "0".
//     `compactNum` keeps small values legible with a unit suffix (k / G).

// Round a magnitude up to a clean 1/2/5 * 10^n bound for tidy symmetric ticks.
export function niceCeil(v) {
  v = Math.abs(v)
  if (!isFinite(v) || v <= 0) return 1
  const exp = Math.floor(Math.log10(v))
  const base = Math.pow(10, exp)
  const f = v / base
  const nice = f <= 1 ? 1 : f <= 2 ? 2 : f <= 5 ? 5 : 10
  return nice * base
}

// Largest absolute value across the RX and TX series, rounded up to a nice bound.
export function niceAxisMax(...series) {
  let m = 0
  for (const arr of series) {
    if (!arr) continue
    for (const v of arr) {
      const a = Math.abs(v)
      if (a > m) m = a
    }
  }
  return niceCeil(m)
}

// Compact axis label for a value in the chart's base unit (MB or MB/s):
// 0, 512B, 320k, 2.1M, 12M, 2.1G. Every non-zero label carries its unit (a bare
// "1.0" next to "512k" read as one byte), and it never collapses to "0k".
export function compactNum(v) {
  v = Math.abs(v)
  if (v === 0) return '0'
  if (v >= 1024) return (v / 1024).toFixed(1) + 'G'
  if (v >= 1) return v.toFixed(v >= 10 ? 0 : 1) + 'M'
  const kb = v * 1024
  if (kb >= 1) return kb.toFixed(0) + 'k'
  return Math.max(1, Math.round(kb * 1024)) + 'B'
}
