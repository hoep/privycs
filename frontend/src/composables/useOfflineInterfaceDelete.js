import { tr } from '@/i18n'
import { useDialog } from '@/composables/useDialog'

// The gateway refuses to delete an interface whose site is offline (HTTP 409,
// code "site_offline"): only the site can stop the interface, so a plain
// database delete would leave it running there, no longer shown here.
export const SITE_OFFLINE = 'site_offline'

export const isSiteOffline = (err) => err?.code === SITE_OFFLINE

export function useOfflineInterfaceDelete() {
  const { showConfirm } = useDialog()

  // Asks whether to remove the interface from the console only.
  const confirmConsoleOnly = (name) => showConfirm({
    title: tr('Site is offline'),
    message: tr("The site of \"{0}\" is offline, so the interface cannot be stopped there.\n\nRemove it from the console only? It keeps running on that server until you remove it there.", [name]),
    confirmText: tr('Remove from console'),
    cancelText: tr('Keep'),
    danger: true
  })

  return { confirmConsoleOnly }
}
