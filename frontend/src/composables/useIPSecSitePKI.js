/**
 * CA and certificate choice for a new IPsec interface (setup wizard and
 * expert mode).
 *
 * Only the selected site's CAs are offered: a site has only its own CAs'
 * files, so another site's CA cannot work there (the gateway rejects it too).
 * The certificate list holds the chosen CA's certificates, without client
 * certificates, since this is the server's own certificate. Both choices are
 * optional: without a CA the gateway creates a CA for the interface, and
 * with a CA but no certificate it issues a server certificate from that CA.
 *
 * Changing the site or the CA drops a choice that no longer fits.
 */
import { computed, watch } from 'vue'

const byLabel = (a, b) => a.label.localeCompare(b.label, undefined, { sensitivity: 'base', numeric: true })

export function useIPSecSitePKI(formData, cas, certificates) {
  const siteCAs = computed(() => cas.value.filter((ca) => ca.agent_id === formData.value.agent_id))

  const caOptions = computed(() =>
    siteCAs.value.map((ca) => ({ value: ca.id, label: `${ca.name} (${ca.common_name})` })).sort(byLabel),
  )

  const certificateOptions = computed(() => {
    const caId = formData.value.ca_cert_id
    if (!caId) return []
    return certificates.value
      .filter((cert) => cert.ca_id === caId && cert.certificate_type !== 'client' && !cert.revoked_at)
      .map((cert) => ({ value: cert.id, label: `${cert.common_name} (${cert.ca_name || 'CA'})` }))
      .sort(byLabel)
  })

  watch(siteCAs, (list) => {
    if (formData.value.ca_cert_id && !list.some((ca) => ca.id === formData.value.ca_cert_id)) {
      formData.value.ca_cert_id = ''
    }
  })
  watch(certificateOptions, (list) => {
    if (formData.value.local_cert_id && !list.some((opt) => opt.value === formData.value.local_cert_id)) {
      formData.value.local_cert_id = ''
    }
  })

  return { siteCAs, caOptions, certificateOptions }
}

/**
 * The create request's CA and certificate fields. The dialogs used to send
 * them as ca_certs / local_certs, which the gateway does not read, so the
 * choice never had an effect.
 */
export function ipsecPKIPayload(formData) {
  const out = {}
  if (formData.ca_cert_id) out.ca_id = Number(formData.ca_cert_id)
  if (formData.local_cert_id) out.local_cert_id = Number(formData.local_cert_id)
  return out
}
