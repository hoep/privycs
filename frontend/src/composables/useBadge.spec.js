// @vitest-environment jsdom
import { describe, it, expect, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useBadge } from './useBadge'

// useBadge calls useChartTheme(), which reads a Pinia store; a fresh Pinia is
// required before each call. The class generators themselves return static
// Tailwind strings independent of theme state.
describe('useBadge', () => {
  beforeEach(() => setActivePinia(createPinia()))

  describe('getBadgeClasses', () => {
    it('always includes the shared base pill classes', () => {
      const { getBadgeClasses } = useBadge()
      const cls = getBadgeClasses('success')
      expect(cls).toContain('inline-flex')
      expect(cls).toContain('rounded-full')
      expect(cls).toContain('font-medium')
    })

    it('selects the semantic colour classes for the type', () => {
      const { getBadgeClasses } = useBadge()
      expect(getBadgeClasses('error')).toContain('bg-error-100')
      expect(getBadgeClasses('warning')).toContain('bg-warning-100')
    })

    it('falls back to primary for an unknown type', () => {
      const { getBadgeClasses } = useBadge()
      expect(getBadgeClasses('bogus')).toContain('bg-primary-100')
    })

    it('applies size classes and defaults to md', () => {
      const { getBadgeClasses } = useBadge()
      expect(getBadgeClasses('primary', 'sm')).toContain('text-xs')
      expect(getBadgeClasses('primary', 'lg')).toContain('text-sm')
      expect(getBadgeClasses('primary', 'unknown-size')).toContain('px-2.5')
    })
  })

  describe('getStatusDotClasses', () => {
    it('maps the type to a colour and includes the base dot shape', () => {
      const { getStatusDotClasses } = useBadge()
      const cls = getStatusDotClasses('error')
      expect(cls).toContain('bg-error-500')
      expect(cls).toContain('rounded-full')
    })

    it('adds pulse animation only when requested', () => {
      const { getStatusDotClasses } = useBadge()
      expect(getStatusDotClasses('success', true)).toContain('animate-pulse')
      expect(getStatusDotClasses('success', false)).not.toContain('animate-pulse')
    })

    it('falls back to primary for an unknown type', () => {
      const { getStatusDotClasses } = useBadge()
      expect(getStatusDotClasses('nope')).toContain('bg-primary-500')
    })
  })

  describe('getConnectionStatusBadge', () => {
    it('maps connected to a success badge with the right label', () => {
      const { getConnectionStatusBadge } = useBadge()
      const b = getConnectionStatusBadge('connected')
      expect(b.label).toBe('Connected')
      expect(b.classes).toContain('bg-success-100')
      expect(b.dotClasses).toContain('animate-pulse')
    })

    it('is case-insensitive on the status key', () => {
      const { getConnectionStatusBadge } = useBadge()
      expect(getConnectionStatusBadge('ONLINE').label).toBe('Online')
    })

    it('maps error/failed/revoked to an error badge', () => {
      const { getConnectionStatusBadge } = useBadge()
      expect(getConnectionStatusBadge('failed').label).toBe('Failed')
      expect(getConnectionStatusBadge('revoked').classes).toContain('bg-error-100')
    })

    it('falls back to disconnected for unknown status', () => {
      const { getConnectionStatusBadge } = useBadge()
      expect(getConnectionStatusBadge('mystery').label).toBe('Disconnected')
    })
  })

  describe('getNumericIndicatorClasses', () => {
    it('shows a green +prefix for positive values', () => {
      const { getNumericIndicatorClasses } = useBadge()
      const r = getNumericIndicatorClasses(5)
      expect(r.prefix).toBe('+')
      expect(r.classes).toContain('text-success-600')
    })

    it('shows red without a prefix for negative values', () => {
      const { getNumericIndicatorClasses } = useBadge()
      const r = getNumericIndicatorClasses(-3)
      expect(r.prefix).toBe('')
      expect(r.classes).toContain('text-error-600')
    })

    it('is neutral for zero', () => {
      const { getNumericIndicatorClasses } = useBadge()
      const r = getNumericIndicatorClasses(0)
      expect(r.prefix).toBe('')
      expect(r.classes).toContain('text-text-secondary')
    })
  })

  describe('getSeverityBadge', () => {
    it('maps critical/high to error', () => {
      const { getSeverityBadge } = useBadge()
      expect(getSeverityBadge('critical').classes).toContain('bg-error-100')
      expect(getSeverityBadge('high').classes).toContain('bg-error-100')
    })

    it('maps medium to warning and low to info', () => {
      const { getSeverityBadge } = useBadge()
      expect(getSeverityBadge('medium').classes).toContain('bg-warning-100')
      expect(getSeverityBadge('low').classes).toContain('bg-info-100')
    })

    it('falls back to info/primary for unknown severity', () => {
      const { getSeverityBadge } = useBadge()
      expect(getSeverityBadge('whatever').classes).toContain('bg-primary-100')
    })
  })

  describe('getProtocolBadgeClasses', () => {
    it('returns a unified primary-themed class bundle', () => {
      const { getProtocolBadgeClasses } = useBadge()
      const r = getProtocolBadgeClasses('wireguard')
      expect(r.badgeClasses).toContain('bg-primary-50')
      expect(r.textClasses).toContain('text-primary-700')
      expect(r.hoverClasses).toContain('hover:bg-primary-100')
    })
  })
})
