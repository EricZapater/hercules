import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getAuthToken } from '../../api/client'
import { authApi } from './api'
import { useAuthStore } from './store'

vi.mock('./api', () => ({
  authApi: {
    login: vi.fn(),
    refresh: vi.fn(),
    logout: vi.fn(),
    getMe: vi.fn(),
  },
}))

const mockUser = {
  id: 'u1',
  nom: 'Marta',
  cognoms: 'Soler',
  email: 'marta@club.cat',
  pending_email: null,
  role: 'coach' as const,
  is_tenant_admin: true,
  idioma: 'ca' as const,
  must_change_password: false,
  tenant: {
    nom_web: 'trail-montseny',
    nom_comercial: 'Club Trail Montseny',
    logo_url: null,
    color_primari: '#14532d',
    color_secundari: '#ea580c',
    idioma_defecte: 'ca' as const,
  },
}

describe('useAuthStore', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAuthStore.setState({
      user: null,
      publicBranding: null,
      isInitialized: false,
      isLoading: false,
    })
  })

  it('logs in, stores access token and updates user', async () => {
    vi.mocked(authApi.login).mockResolvedValue({
      access_token: 'jwt-abc',
      expires_in: 900,
      user: mockUser,
    })

    const user = await useAuthStore
      .getState()
      .login({ email: 'marta@club.cat', password: 'secret' })
    expect(user.email).toBe('marta@club.cat')
    expect(getAuthToken()).toBe('jwt-abc')
    expect(useAuthStore.getState().user?.is_tenant_admin).toBe(true)
  })

  it('clears token and user on logout', async () => {
    vi.mocked(authApi.logout).mockResolvedValue(undefined)
    useAuthStore.setState({ user: mockUser })

    await useAuthStore.getState().logout()
    expect(getAuthToken()).toBeNull()
    expect(useAuthStore.getState().user).toBeNull()
  })

  it('initializes session via refresh and handles failure gracefully', async () => {
    vi.mocked(authApi.refresh).mockRejectedValue(new Error('401'))
    await useAuthStore.getState().initialize()

    expect(useAuthStore.getState().isInitialized).toBe(true)
    expect(useAuthStore.getState().user).toBeNull()
  })
})
