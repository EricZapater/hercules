import { create } from 'zustand'

import { setAuthExpiredHandler, setAuthToken } from '../../api/client'
import { setAppLanguage } from '../../i18n'
import { authApi, type AuthUser, type LoginRequest, type TenantPublicBranding } from './api'

interface AuthState {
  user: AuthUser | null
  publicBranding: TenantPublicBranding | null
  isInitialized: boolean
  isLoading: boolean
  initialize: () => Promise<void>
  login: (payload: LoginRequest) => Promise<AuthUser>
  logout: () => Promise<void>
  refreshMe: () => Promise<void>
  setUser: (user: AuthUser | null) => void
  setTenantBranding: (branding: TenantPublicBranding | null) => void
  setPublicBranding: (branding: TenantPublicBranding | null) => void
  clearSession: () => void
}

export const useAuthStore = create<AuthState>((set, get) => {
  setAuthExpiredHandler(() => {
    setAuthToken(null)
    set({ user: null, isInitialized: true })
  })

  return {
    user: null,
    publicBranding: null,
    isInitialized: false,
    isLoading: false,

    initialize: async () => {
      if (get().isInitialized) return
      set({ isLoading: true })
      try {
        const session = await authApi.refresh()
        setAuthToken(session.access_token)
        setAppLanguage(session.user.idioma)
        set({ user: session.user, isInitialized: true, isLoading: false })
      } catch {
        setAuthToken(null)
        set({ user: null, isInitialized: true, isLoading: false })
      }
    },

    login: async (payload: LoginRequest) => {
      set({ isLoading: true })
      try {
        const session = await authApi.login(payload)
        setAuthToken(session.access_token)
        setAppLanguage(session.user.idioma)
        set({ user: session.user, isInitialized: true, isLoading: false })
        return session.user
      } catch (err) {
        set({ isLoading: false })
        throw err
      }
    },

    logout: async () => {
      try {
        await authApi.logout()
      } finally {
        setAuthToken(null)
        set({ user: null })
      }
    },

    refreshMe: async () => {
      const me = await authApi.getMe()
      setAppLanguage(me.idioma)
      set({ user: me })
    },

    setUser: (user) => {
      if (user) {
        setAppLanguage(user.idioma)
      }
      set({ user })
    },

    setTenantBranding: (branding) => {
      const current = get().user
      if (current) {
        set({ user: { ...current, tenant: branding } })
      }
    },

    setPublicBranding: (branding) => {
      set({ publicBranding: branding })
    },

    clearSession: () => {
      setAuthToken(null)
      set({ user: null })
    },
  }
})
