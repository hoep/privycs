import { describe, it, expect, vi, beforeEach } from 'vitest'

// useAvatar depends on a toast composable, the auth store, and apiRequest.
// We mock all three so we can exercise the pure helpers and the upload
// validation branches without any real network or Pinia.
const showToast = vi.fn()
vi.mock('./useToast', () => ({ useToast: () => ({ showToast }) }))

const authStore = { user: null }
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...args) => apiRequest(...args) }))

import { useAvatar } from './useAvatar'

describe('useAvatar.generateInitials', () => {
  const { generateInitials } = useAvatar()

  it('combines first and last initials', () => {
    expect(generateInitials('Ada', 'Lovelace')).toBe('AL')
  })

  it('upper-cases the initials', () => {
    expect(generateInitials('ada', 'lovelace')).toBe('AL')
  })

  it('derives two chars from a sole first name', () => {
    expect(generateInitials('Ada', '')).toBe('AD')
  })

  it('derives two chars from a sole last name', () => {
    expect(generateInitials('', 'Lovelace')).toBe('LO')
  })

  it('returns the AU sentinel when both names are missing', () => {
    expect(generateInitials('', '')).toBe('AU')
    expect(generateInitials(undefined, undefined)).toBe('AU')
  })

  it('pads a single-letter first name with U', () => {
    expect(generateInitials('A', '')).toBe('AU')
  })
})

describe('useAvatar.getAvatarUrl', () => {
  beforeEach(() => {
    authStore.user = null
  })

  it('returns null when no user/avatar is present', () => {
    const { getAvatarUrl } = useAvatar()
    expect(getAvatarUrl()).toBeNull()
  })

  it('returns the stored avatar string', () => {
    authStore.user = { avatar: 'data:image/png;base64,AAA' }
    const { getAvatarUrl } = useAvatar()
    expect(getAvatarUrl()).toBe('data:image/png;base64,AAA')
  })
})

describe('useAvatar.uploadAvatar validation', () => {
  beforeEach(() => {
    showToast.mockReset()
    apiRequest.mockReset()
  })

  it('returns null without a file', async () => {
    const { uploadAvatar } = useAvatar()
    expect(await uploadAvatar(null)).toBeNull()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('rejects an unsupported MIME type and toasts an error', async () => {
    const { uploadAvatar } = useAvatar()
    const file = { type: 'application/pdf', size: 1000 }
    expect(await uploadAvatar(file)).toBeNull()
    expect(showToast).toHaveBeenCalledWith('Invalid file type', expect.any(String), 'error')
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('rejects a file larger than 5MB', async () => {
    const { uploadAvatar } = useAvatar()
    const file = { type: 'image/png', size: 6 * 1024 * 1024 }
    expect(await uploadAvatar(file)).toBeNull()
    expect(showToast).toHaveBeenCalledWith('File too large', expect.any(String), 'error')
    expect(apiRequest).not.toHaveBeenCalled()
  })
})

describe('useAvatar.removeAvatar', () => {
  beforeEach(() => {
    showToast.mockReset()
    apiRequest.mockReset()
    authStore.user = { avatar: 'something' }
  })

  it('clears the stored avatar and toasts success on a successful delete', async () => {
    apiRequest.mockResolvedValueOnce({ success: true })
    const { removeAvatar } = useAvatar()
    const ok = await removeAvatar()
    expect(ok).toBe(true)
    expect(authStore.user.avatar).toBeNull()
    expect(showToast).toHaveBeenCalledWith('Avatar removed', expect.any(String), 'success')
  })

  it('returns false and toasts failure when the request throws', async () => {
    apiRequest.mockRejectedValueOnce(new Error('server error'))
    const { removeAvatar } = useAvatar()
    const ok = await removeAvatar()
    expect(ok).toBe(false)
    expect(showToast).toHaveBeenCalledWith('Removal failed', expect.any(String), 'error')
  })
})
