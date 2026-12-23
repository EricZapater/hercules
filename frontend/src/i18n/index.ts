import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'

import ca from './locales/ca.json'
import es from './locales/es.json'
import en from './locales/en.json'

export const SUPPORTED_LANGUAGES = ['ca', 'es', 'en'] as const
export type SupportedLanguage = (typeof SUPPORTED_LANGUAGES)[number]

function detectInitialLanguage(): SupportedLanguage {
  const stored = localStorage.getItem('hercules_lang')
  if (stored && (SUPPORTED_LANGUAGES as readonly string[]).includes(stored)) {
    return stored as SupportedLanguage
  }

  const browserLang = navigator.language.slice(0, 2).toLowerCase()
  if ((SUPPORTED_LANGUAGES as readonly string[]).includes(browserLang)) {
    return browserLang as SupportedLanguage
  }

  return 'ca'
}

void i18n.use(initReactI18next).init({
  resources: {
    ca: { translation: ca },
    es: { translation: es },
    en: { translation: en },
  },
  lng: detectInitialLanguage(),
  fallbackLng: 'ca',
  interpolation: {
    escapeValue: false,
  },
})

export function setAppLanguage(lang: SupportedLanguage): void {
  localStorage.setItem('hercules_lang', lang)
  void i18n.changeLanguage(lang)
}

export default i18n
