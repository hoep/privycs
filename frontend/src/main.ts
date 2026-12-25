import { loadLanguage } from './i18n'

// The texts first: constants of the app use them as soon as it is loaded.
loadLanguage().then(() => import('./app'))
