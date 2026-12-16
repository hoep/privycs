import { describe, it, expect, vi, beforeEach } from 'vitest'

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import { warnIfPeerNotApplied } from './usePeerApplyWarning'

describe('warnIfPeerNotApplied', () => {
  beforeEach(() => showToast.mockClear())

  it('shows the warning when the site has not applied the peer', () => {
    expect(warnIfPeerNotApplied({ applied: false, pending: true, warning: 'not confirmed yet' })).toBe(true)
    expect(showToast).toHaveBeenCalledWith('not confirmed yet', 'warning')
  })

  it('stays quiet when the peer was applied or the gateway is older', () => {
    expect(warnIfPeerNotApplied({ applied: true })).toBe(false)
    expect(warnIfPeerNotApplied({ success: true })).toBe(false)
    expect(warnIfPeerNotApplied(null)).toBe(false)
    expect(showToast).not.toHaveBeenCalled()
  })
})
