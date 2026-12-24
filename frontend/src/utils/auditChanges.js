const text = (v) => (v === undefined || v === null || v === '' ? '-' : typeof v === 'object' ? JSON.stringify(v) : String(v))

/**
 * What an audit entry changed, field by field. The state after is what was
 * asked for and may hold only some fields; of those, the unchanged ones are
 * left out. A deleted entry has only a state before.
 * @returns {{field: string, before: string, after: string}[]}
 */
export function auditChanges(event) {
  const before = event?.state_before || {}
  const after = event?.state_after || {}
  const requested = Object.keys(after)
  return (requested.length ? requested : Object.keys(before))
    .map((field) => ({ field, before: text(before[field]), after: text(after[field]) }))
    .filter((c) => c.before !== c.after)
}
