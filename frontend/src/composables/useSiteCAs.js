import { computed, ref, watch } from 'vue'
import { tr } from '@/i18n'
import { getOpenVPNCAs } from '@/services/openvpnApi'
import { useToast } from '@/composables/useToast'

/**
 * Certificate authorities a new OpenVPN server can use: a new one (value 0)
 * or one of the selected site. Picking another site resets the choice.
 * @param {import('vue').Ref<{agent_id: string, ca_id: number}>} formData
 */
export function useSiteCAs(formData) {
  const { showToast } = useToast()
  const siteCAs = ref([])
  const caOptions = computed(() => [
    { value: 0, label: tr('Create a new CA') },
    ...siteCAs.value.map(ca => ({ value: ca.id, label: ca.name }))
  ])

  watch(() => formData.value.agent_id, async (agentId) => {
    formData.value.ca_id = 0
    siteCAs.value = []
    if (!agentId) return
    try {
      const { cas } = await getOpenVPNCAs({ agent_id: agentId })
      if (formData.value.agent_id === agentId) siteCAs.value = cas || []
    } catch (error) {
      showToast(tr('Could not load the certificate authorities: {0}', [error.message]), 'error')
    }
  })

  return { caOptions }
}
