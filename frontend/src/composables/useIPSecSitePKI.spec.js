import { describe, it, expect } from 'vitest'
import { ref, nextTick } from 'vue'
import { useIPSecSitePKI, ipsecPKIPayload } from './useIPSecSitePKI'

const cas = ref([
  { id: 2, agent_id: 'site-a', name: 'Office CA', common_name: 'Office CA' },
  { id: 5, agent_id: 'site-b', name: 'Branch CA', common_name: 'Branch CA' },
])
const certificates = ref([
  { id: 10, ca_id: 2, ca_name: 'Office CA', common_name: 'vpn.office.example', certificate_type: 'server' },
  { id: 11, ca_id: 2, ca_name: 'Office CA', common_name: 'laptop', certificate_type: 'client' },
  { id: 12, ca_id: 2, ca_name: 'Office CA', common_name: 'old', certificate_type: 'server', revoked_at: '2026-01-01' },
  { id: 20, ca_id: 5, ca_name: 'Branch CA', common_name: 'vpn.branch.example', certificate_type: 'server' },
])

function setup(agentId) {
  const formData = ref({ agent_id: agentId, ca_cert_id: '', local_cert_id: '' })
  return { formData, ...useIPSecSitePKI(formData, cas, certificates) }
}

describe('useIPSecSitePKI', () => {
  it('offers only the selected site’s CAs', () => {
    const { caOptions } = setup('site-a')
    expect(caOptions.value.map((o) => o.value)).toEqual([2])
  })

  it('offers the chosen CA’s server certificates, without client or revoked ones', () => {
    const { formData, certificateOptions } = setup('site-a')
    expect(certificateOptions.value).toEqual([])
    formData.value.ca_cert_id = 2
    expect(certificateOptions.value.map((o) => o.value)).toEqual([10])
  })

  it('drops a CA and certificate choice that no longer fits the site', async () => {
    const { formData } = setup('site-a')
    formData.value.ca_cert_id = 2
    await nextTick()
    formData.value.local_cert_id = 10
    await nextTick()

    formData.value.agent_id = 'site-b'
    await nextTick()
    await nextTick()
    expect(formData.value.ca_cert_id).toBe('')
    expect(formData.value.local_cert_id).toBe('')
  })
})

describe('ipsecPKIPayload', () => {
  it('sends the fields the gateway reads', () => {
    expect(ipsecPKIPayload({ ca_cert_id: 2, local_cert_id: 10 })).toEqual({ ca_id: 2, local_cert_id: 10 })
    expect(ipsecPKIPayload({ ca_cert_id: 2, local_cert_id: '' })).toEqual({ ca_id: 2 })
    expect(ipsecPKIPayload({ ca_cert_id: '', local_cert_id: '' })).toEqual({})
  })
})
