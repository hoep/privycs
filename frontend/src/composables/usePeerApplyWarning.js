import { useToast } from '@/composables/useToast'

/**
 * Shows the gateway's warning when a new peer was saved but the site has not
 * (yet) applied it: the site refused it, or did not confirm in time and the
 * gateway will send it again. Returns true when a warning was shown, so the
 * caller can skip its "created" success message.
 */
export function warnIfPeerNotApplied(response) {
  if (response && response.applied === false && response.warning) {
    useToast().showToast(response.warning, 'warning')
    return true
  }
  return false
}
