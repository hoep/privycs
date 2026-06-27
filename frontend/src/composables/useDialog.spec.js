import { describe, it, expect, beforeEach } from 'vitest'
import { useDialog } from './useDialog'

// useDialog holds a single module-level reactive dialog object shared across
// callers. Each test resets it by closing first.
describe('useDialog', () => {
  beforeEach(() => {
    const { closeDialog } = useDialog()
    closeDialog()
  })

  it('showConfirm opens a confirm dialog with the supplied text', () => {
    const { showConfirm, dialog } = useDialog()
    showConfirm({ title: 'Delete?', message: 'Are you sure?' })

    expect(dialog.value.show).toBe(true)
    expect(dialog.value.type).toBe('confirm')
    expect(dialog.value.title).toBe('Delete?')
    expect(dialog.value.message).toBe('Are you sure?')
    expect(dialog.value.confirmText).toBe('Confirm')
    expect(dialog.value.cancelText).toBe('Cancel')
  })

  it('honours custom confirm/cancel labels', () => {
    const { showConfirm, dialog } = useDialog()
    showConfirm({ title: 't', message: 'm', confirmText: 'Yes', cancelText: 'No' })
    expect(dialog.value.confirmText).toBe('Yes')
    expect(dialog.value.cancelText).toBe('No')
  })

  it('uses the error button style when danger is set', () => {
    const { showConfirm, dialog } = useDialog()
    showConfirm({ title: 't', message: 'm', danger: true })
    expect(dialog.value.confirmButtonClass).toContain('bg-error-600')
  })

  it('uses the primary button style by default', () => {
    const { showConfirm, dialog } = useDialog()
    showConfirm({ title: 't', message: 'm' })
    expect(dialog.value.confirmButtonClass).toContain('bg-primary-600')
  })

  it('resolves true and hides the dialog when confirmed', async () => {
    const { showConfirm, dialog } = useDialog()
    const p = showConfirm({ title: 't', message: 'm' })
    dialog.value.onConfirm()
    await expect(p).resolves.toBe(true)
    expect(dialog.value.show).toBe(false)
  })

  it('resolves false and hides the dialog when cancelled', async () => {
    const { showConfirm, dialog } = useDialog()
    const p = showConfirm({ title: 't', message: 'm' })
    dialog.value.onCancel()
    await expect(p).resolves.toBe(false)
    expect(dialog.value.show).toBe(false)
  })

  it('showAlert opens an alert with an OK button', () => {
    const { showAlert, dialog } = useDialog()
    showAlert({ title: 'Heads up', message: 'note' })
    expect(dialog.value.show).toBe(true)
    expect(dialog.value.type).toBe('alert')
    expect(dialog.value.confirmText).toBe('OK')
  })

  it('uses the error button style for an error alert', () => {
    const { showAlert, dialog } = useDialog()
    showAlert({ title: 't', message: 'm', type: 'error' })
    expect(dialog.value.confirmButtonClass).toContain('bg-error-600')
  })

  it('resolves (void) and hides when an alert is acknowledged', async () => {
    const { showAlert, dialog } = useDialog()
    const p = showAlert({ title: 't', message: 'm' })
    dialog.value.onConfirm()
    await expect(p).resolves.toBeUndefined()
    expect(dialog.value.show).toBe(false)
  })

  it('closeDialog forces the dialog hidden', () => {
    const { showConfirm, closeDialog, dialog } = useDialog()
    showConfirm({ title: 't', message: 'm' })
    closeDialog()
    expect(dialog.value.show).toBe(false)
  })
})
