import { ref } from 'vue'
import { useToast } from './useToast'
import { useAuthStore } from '@/stores/auth'
import { getAPIConfigAsync } from '@/config/api'
import axios from 'axios'

export function useAvatar() {
  const { showToast } = useToast()
  const authStore = useAuthStore()
  const isUploading = ref(false)

  const uploadAvatar = async (file) => {
    if (!file) return null

    // Validate file type
    const allowedTypes = ['image/jpeg', 'image/jpg', 'image/png', 'image/gif', 'image/webp']
    if (!allowedTypes.includes(file.type)) {
      showToast('Invalid file type', 'Please select a valid image file (JPEG, PNG, GIF, WebP)', 'error')
      return null
    }

    // Validate file size (max 5MB)
    const maxSize = 5 * 1024 * 1024 // 5MB
    if (file.size > maxSize) {
      showToast('File too large', 'Please select an image smaller than 5MB', 'error')
      return null
    }

    isUploading.value = true

    try {
      // Convert file to base64 for database storage
      const base64 = await fileToBase64(file)
      
      // Use Gateway API for avatar management
      const config = await getAPIConfigAsync()
      const avatarApiUrl = config.API_BASE_URL
      
      
      // Update user avatar in database with Authorization header
      const response = await axios.post(`${avatarApiUrl}/api/v1/user/avatar`, {
        avatar: base64,
        mimeType: file.type
      }, {
        headers: {
          'Authorization': `Bearer ${authStore.token}`,
          'Content-Type': 'application/json'
        }
      })


      if (response.data.success) {
        // Update auth store with new avatar
        if (authStore.user) {
          authStore.user.avatar = base64
          // Update localStorage as well
          localStorage.setItem('user', JSON.stringify(authStore.user))
        }
        
        showToast('Avatar updated', 'Your profile picture has been updated successfully', 'success')
        return base64
      } else {
        throw new Error(response.data.message || 'Failed to update avatar')
      }
    } catch (error) {
      console.error('Avatar upload error:', error)
      showToast('Upload failed', 'Failed to upload avatar. Please try again.', 'error')
      return null
    } finally {
      isUploading.value = false
    }
  }

  const removeAvatar = async () => {
    try {
      // Use Gateway API for avatar management
      const config = await getAPIConfigAsync()
      const avatarApiUrl = config.API_BASE_URL
      
      const response = await axios.delete(`${avatarApiUrl}/api/v1/user/avatar`, {
        headers: {
          'Authorization': `Bearer ${authStore.token}`
        }
      })
      
      if (response.data.success) {
        // Update auth store
        if (authStore.user) {
          authStore.user.avatar = null
          // Update localStorage as well
          localStorage.setItem('user', JSON.stringify(authStore.user))
        }
        showToast('Avatar removed', 'Your profile picture has been removed', 'success')
        return true
      }
    } catch (error) {
      console.error('Avatar removal error:', error)
      showToast('Removal failed', 'Failed to remove avatar. Please try again.', 'error')
      return false
    }
  }

  const getAvatarUrl = () => {
    return authStore.user?.avatar || null
  }

  const fileToBase64 = (file) => {
    return new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.readAsDataURL(file)
      reader.onload = () => resolve(reader.result)
      reader.onerror = error => reject(error)
    })
  }

  const generateInitials = (firstName, lastName) => {
    if (!firstName && !lastName) return 'U'
    const first = firstName ? firstName.charAt(0).toUpperCase() : ''
    const last = lastName ? lastName.charAt(0).toUpperCase() : ''
    return first + last
  }

  return {
    uploadAvatar,
    removeAvatar,
    getAvatarUrl,
    generateInitials,
    isUploading
  }
}