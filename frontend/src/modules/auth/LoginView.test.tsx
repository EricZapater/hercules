import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { tenantsApi } from '../tenants/api'
import { authApi } from './api'
import { useAuthStore } from './store'
import { LoginView } from './views/LoginView'

vi.mock('./api', () => ({
  authApi: {
    login: vi.fn(),
    refresh: vi.fn(),
    logout: vi.fn(),
    getMe: vi.fn(),
  },
}))

vi.mock('../tenants/api', () => ({
  tenantsApi: {
    getPublicBranding: vi.fn(),
  },
}))

describe('LoginView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAuthStore.setState({
      user: null,
      publicBranding: null,
      isInitialized: true,
      isLoading: false,
    })
  })

  it('shows generic error on invalid credentials', async () => {
    vi.mocked(authApi.login).mockRejectedValue(new Error('401'))
    const user = userEvent.setup()

    render(
      <MemoryRouter initialEntries={['/login']}>
        <Routes>
          <Route path="/login" element={<LoginView />} />
        </Routes>
      </MemoryRouter>,
    )

    await user.type(screen.getByLabelText(/correu electrònic/i), 'bad@club.cat')
    await user.type(screen.getByLabelText(/contrasenya/i), 'wrongpass')
    await user.click(screen.getByRole('button', { name: /entrar/i }))

    expect(
      await screen.findByText(/correu electrònic o contrasenya incorrectes/i),
    ).toBeInTheDocument()
  })

  it('loads tenant branding on /t/:nom_web/login', async () => {
    vi.mocked(tenantsApi.getPublicBranding).mockResolvedValue({
      nom_web: 'trail-montseny',
      nom_comercial: 'Club Trail Montseny',
      logo_url: null,
      color_primari: '#14532d',
      color_secundari: '#ea580c',
      idioma_defecte: 'ca',
    })

    render(
      <MemoryRouter initialEntries={['/t/trail-montseny/login']}>
        <Routes>
          <Route path="/t/:nom_web/login" element={<LoginView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText('Club Trail Montseny')).toBeInTheDocument()
    await waitFor(() => expect(tenantsApi.getPublicBranding).toHaveBeenCalledWith('trail-montseny'))
  })

  it('shows 404 state when tenant nom_web is not found', async () => {
    vi.mocked(tenantsApi.getPublicBranding).mockRejectedValue(new Error('404'))

    render(
      <MemoryRouter initialEntries={['/t/no-existeix/login']}>
        <Routes>
          <Route path="/t/:nom_web/login" element={<LoginView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText(/no hem trobat cap club actiu/i)).toBeInTheDocument()
  })
})
