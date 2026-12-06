import i18next from 'i18next'
import { initReactI18next } from 'react-i18next'
import { en } from './en'
import { zhHans } from './zh-hans'
import { zhHant } from './zh-hant'

type LocaleShape<T> = {
  [K in keyof T]: T[K] extends string ? string : LocaleShape<T[K]>
}

export type Locale = LocaleShape<typeof en>

declare module 'i18next' {
  // eslint-disable-next-line ts/consistent-type-definitions -- i18next uses interface merging for typed messages.
  interface CustomTypeOptions {
    resources: { translation: Locale }
  }
}

const resources = {
  'en': { translation: en },
  'zh-Hans': { translation: zhHans },
  'zh-Hant': { translation: zhHant },
}

function preferredLanguage(): keyof typeof resources {
  for (const language of navigator.languages) {
    const locale = new Intl.Locale(language).maximize()
    if (locale.language === 'zh') {
      return locale.script === 'Hant' ? 'zh-Hant' : 'zh-Hans'
    }
    if (locale.language === 'en') {
      return 'en'
    }
  }
  return 'en'
}

const language = preferredLanguage()
document.documentElement.lang = language
export const translationsReady = i18next.use(initReactI18next).init({
  resources,
  lng: language,
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
})
