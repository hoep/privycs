import { describe, it, expect, afterEach } from 'vitest'
import { useDialog } from './useDialog'
import { useOfflineInterfaceDelete, isSiteOffline, SITE_OFFLINE } from './useOfflineInterfaceDelete'

describe('useOfflineInterfaceDelete', () => {
  afterEach(() => useDialog().closeDialog())

  it('recognises the gateway answer by its code, not its wording', () => {
    expect(isSiteOffline({ code: SITE_OFFLINE, message: 'anything' })).toBe(true)
    expect(isSiteOffline({ message: 'HTTP 409: site_offline' })).toBe(false)
    expect(isSiteOffline(undefined)).toBe(false)
  })

  it('asks before removing from the console only and names the interface', async () => {
    const { confirmConsoleOnly } = useOfflineInterfaceDelete()
    const { dialog } = useDialog()
    const answer = confirmConsoleOnly('ovpn-office')
    expect(dialog.value.title).toBe('Site is offline')
    expect(dialog.value.message).toContain('ovpn-office')
    expect(dialog.value.message).toContain('keeps running on that server')
    dialog.value.onCancel()
    expect(await answer).toBe(false)
  })
})
