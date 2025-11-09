// Kill Switch Store - Privycs 2.0
// Centralized kill switch state management

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as killSwitchApi from '@/services/killSwitchApi'

export const useKillSwitchStore = defineStore('killSwitch', () => {
  // State
  const configurations = ref(new Map()) // Map<interfaceId, killSwitchConfig>
  const isLoading = ref(false)
  const error = ref(null)

  // Computed
  const getConfigByInterface = computed(() => (interfaceId) => {
    return configurations.value.get(interfaceId)
  })

  const isEnabledForInterface = computed(() => (interfaceId) => {
    const config = configurations.value.get(interfaceId)
    return config ? config.enabled : false
  })

  // Actions
  async function fetchByInterface(interfaceId) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.getKillSwitchByInterface(interfaceId)

      // API now returns {config: null} when not found (no more 404)
      const config = response.config || response.kill_switch_config
      if (config) {
        configurations.value.set(interfaceId, config)
      }

      return config
    } catch (err) {
      // No configuration found is not an error
      if (err.response?.status === 404) {
        configurations.value.delete(interfaceId)
        return null
      }

      error.value = err.message || 'Failed to fetch kill switch configuration'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function fetchAllConfigs() {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.listKillSwitches()
      const configs = response.configs || []

      // Clear existing configs
      configurations.value.clear()

      // Store each config by interface_id
      configs.forEach(config => {
        if (config.interface_id) {
          configurations.value.set(config.interface_id, config)
        }
      })

      return configs
    } catch (err) {
      error.value = err.message || 'Failed to fetch kill switch configurations'
      console.error('[KillSwitchStore] Failed to fetch all configs:', err)
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function createConfiguration(data) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.createKillSwitch(data)

      if (response.kill_switch_config) {
        configurations.value.set(
          response.kill_switch_config.interface_id,
          response.kill_switch_config
        )
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to create kill switch configuration'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function updateConfiguration(id, data) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.updateKillSwitch(id, data)

      if (response.kill_switch_config) {
        configurations.value.set(
          response.kill_switch_config.interface_id,
          response.kill_switch_config
        )
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to update kill switch configuration'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function enableKillSwitch(id) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.enableKillSwitch(id)

      // Optimistically update state
      for (const [interfaceId, config] of configurations.value.entries()) {
        if (config.id === id) {
          config.enabled = true
          configurations.value.set(interfaceId, { ...config })
          break
        }
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to enable kill switch'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function disableKillSwitch(id) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.disableKillSwitch(id)

      // Optimistically update state
      for (const [interfaceId, config] of configurations.value.entries()) {
        if (config.id === id) {
          config.enabled = false
          configurations.value.set(interfaceId, { ...config })
          break
        }
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to disable kill switch'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function deleteConfiguration(id) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.deleteKillSwitch(id)

      // Remove from state
      for (const [interfaceId, config] of configurations.value.entries()) {
        if (config.id === id) {
          configurations.value.delete(interfaceId)
          break
        }
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to delete kill switch configuration'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function addWhitelistSubnet(id, subnet) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.addWhitelistSubnet(id, { subnet })

      // Update local state
      for (const [interfaceId, config] of configurations.value.entries()) {
        if (config.id === id && response.kill_switch_config) {
          configurations.value.set(interfaceId, response.kill_switch_config)
          break
        }
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to add whitelist subnet'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function removeWhitelistSubnet(id, subnet) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.removeWhitelistSubnet(id, { subnet })

      // Update local state
      for (const [interfaceId, config] of configurations.value.entries()) {
        if (config.id === id && response.kill_switch_config) {
          configurations.value.set(interfaceId, response.kill_switch_config)
          break
        }
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to remove whitelist subnet'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function addBlacklistSubnet(id, subnet) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.addBlacklistSubnet(id, { subnet })

      // Update local state
      for (const [interfaceId, config] of configurations.value.entries()) {
        if (config.id === id && response.kill_switch_config) {
          configurations.value.set(interfaceId, response.kill_switch_config)
          break
        }
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to add blacklist subnet'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function removeBlacklistSubnet(id, subnet) {
    isLoading.value = true
    error.value = null

    try {
      const response = await killSwitchApi.removeBlacklistSubnet(id, { subnet })

      // Update local state
      for (const [interfaceId, config] of configurations.value.entries()) {
        if (config.id === id && response.kill_switch_config) {
          configurations.value.set(interfaceId, response.kill_switch_config)
          break
        }
      }

      return response
    } catch (err) {
      error.value = err.message || 'Failed to remove blacklist subnet'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  function clearError() {
    error.value = null
  }

  return {
    // State
    configurations,
    isLoading,
    error,

    // Computed
    getConfigByInterface,
    isEnabledForInterface,

    // Actions
    fetchByInterface,
    fetchAllConfigs,
    createConfiguration,
    updateConfiguration,
    enableKillSwitch,
    disableKillSwitch,
    deleteConfiguration,
    addWhitelistSubnet,
    removeWhitelistSubnet,
    addBlacklistSubnet,
    removeBlacklistSubnet,
    clearError
  }
})
