import { fromInputValue, toInputValue } from './dateTime'

// "Access until" of a client, in the time zone of the user for datetime-local.

export function toLocalInput(iso) {
  return toInputValue(iso)
}

/** What an update has to send when the time was changed. */
export function expiryChange(local, original) {
  if (local === original) return {}
  return local ? { expires_at: fromInputValue(local).toISOString() } : { clear_expiry: true }
}
