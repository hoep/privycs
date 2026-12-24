// "Access until" of a client, in the browser's time zone for datetime-local.

export function toLocalInput(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
}

/** What an update has to send when the time was changed. */
export function expiryChange(local, original) {
  if (local === original) return {}
  return local ? { expires_at: new Date(local).toISOString() } : { clear_expiry: true }
}
