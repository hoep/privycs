import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { useToast } from './useToast'

describe('useToast', () => {
  beforeEach(() => {
    // toasts is module-level shared state; start every test from empty.
    const { clearAllToasts } = useToast()
    clearAllToasts()
  })

  it('addToast(options) pushes a toast with defaults filled in', () => {
    const { addToast, toasts } = useToast()
    const id = addToast({ title: 'Saved', message: 'Done' })

    expect(toasts.value).toHaveLength(1)
    const t = toasts.value[0]
    expect(t.id).toBe(id)
    expect(t.title).toBe('Saved')
    expect(t.message).toBe('Done')
    expect(t.type).toBe('info')
    expect(t.duration).toBe(5000)
    expect(t.persistent).toBe(false)
    expect(t.actions).toEqual([])
  })

  it('supports the shorthand addToast(title, message, type) form', () => {
    const { addToast, toasts } = useToast()
    addToast('Title', 'Body', 'error')
    const t = toasts.value[0]
    expect(t.title).toBe('Title')
    expect(t.message).toBe('Body')
    expect(t.type).toBe('error')
  })

  it('showToast(title, message, type) keeps the message and the type', () => {
    const { showToast, toasts } = useToast()
    showToast('Ban Failed', 'CrowdSec is not installed on this site', 'error')
    const t = toasts.value[0]
    expect(t.title).toBe('Ban Failed')
    expect(t.message).toBe('CrowdSec is not installed on this site')
    expect(t.type).toBe('error')
    expect(t.duration).toBe(5000)
  })

  it('showToast(message, type, duration) is unchanged', () => {
    const { showToast, toasts } = useToast()
    showToast('Saved', 'success', 3000)
    const t = toasts.value[0]
    expect(t.title).toBeUndefined()
    expect(t.message).toBe('Saved')
    expect(t.type).toBe('success')
    expect(t.duration).toBe(3000)
  })

  it('single non-object argument becomes the message', () => {
    const { addToast, toasts } = useToast()
    addToast('just a message')
    expect(toasts.value[0].message).toBe('just a message')
    expect(toasts.value[0].type).toBe('info')
  })

  it('assigns a unique, monotonically increasing id per toast', () => {
    const { addToast } = useToast()
    const a = addToast({ message: 'a' })
    const b = addToast({ message: 'b' })
    expect(b).toBeGreaterThan(a)
  })

  it('removeToast removes the matching toast and ignores unknown ids', () => {
    const { addToast, removeToast, toasts } = useToast()
    const id = addToast({ message: 'a' })
    addToast({ message: 'b' })
    removeToast(id)
    expect(toasts.value).toHaveLength(1)
    expect(toasts.value[0].message).toBe('b')
    removeToast(999999) // no-op
    expect(toasts.value).toHaveLength(1)
  })

  it('clearAllToasts empties the list', () => {
    const { addToast, clearAllToasts, toasts } = useToast()
    addToast({ message: 'a' })
    addToast({ message: 'b' })
    clearAllToasts()
    expect(toasts.value).toHaveLength(0)
  })

  it('convenience helpers set the right type', () => {
    const { success, error, warning, info, toasts } = useToast()
    success('s')
    error('e')
    warning('w')
    info('i')
    expect(toasts.value.map((t) => t.type)).toEqual(['success', 'error', 'warning', 'info'])
  })

  describe('auto-removal', () => {
    beforeEach(() => vi.useFakeTimers())
    afterEach(() => vi.useRealTimers())

    it('removes a non-persistent toast after its duration elapses', () => {
      const { addToast, toasts } = useToast()
      addToast({ message: 'temp', duration: 3000 })
      expect(toasts.value).toHaveLength(1)
      vi.advanceTimersByTime(3000)
      expect(toasts.value).toHaveLength(0)
    })

    it('keeps a persistent toast indefinitely', () => {
      const { addToast, toasts } = useToast()
      addToast({ message: 'sticky', persistent: true, duration: 1000 })
      vi.advanceTimersByTime(10000)
      expect(toasts.value).toHaveLength(1)
    })
  })

  it('addToast reads (message, type) as such', () => {
    const { addToast, toasts, clearAllToasts } = useToast()
    clearAllToasts()
    addToast('Service created', 'success')
    addToast('Error', 'It failed', 'error')
    expect(toasts.value[0]).toMatchObject({ message: 'Service created', type: 'success', title: undefined })
    expect(toasts.value[1]).toMatchObject({ title: 'Error', message: 'It failed', type: 'error' })
    clearAllToasts()
  })
})
