import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { authApi } from './api'
import { useAuthStore } from './store'
import { ForgotPasswordView } from './views/ForgotPasswordView'
import { ProfileView } from './views/ProfileView'
import { ResetPasswordView } from './views/ResetPasswordView'
import { VerifyEmailChangeView } from './views/VerifyEmailChangeView'

vi.mock('./api', () => ({
  authApi: {
    forgotPassword: vi.fn(),
    resetPassword: vi.fn(),
    verifyEmailChange: vi.fn(),
    requestEmailChange: vi.fn(),
    updateMe: vi.fn(),
    changePassword: vi.fn(),
    getMe: vi.fn(),
  },
}))

describe('Auth secondary flows', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAuthStore.setState({
      user: {
        id: 'u1',
        nom: 'Pau',
        cognoms: 'Ribas',
        email: 'pau@club.cat',
        pending_email: 'pau.new@club.cat',
        role: 'coach',
        is_tenant_admin: true,
        idioma: 'ca',
        must_change_password: false,
        tenant: null,
      },
      isInitialized: true,
    })
  })

  it('shows anti-enumeration confirmation on forgot password', async () => {
    vi.mocked(authApi.forgotPassword).mockResolvedValue({ message: 'ok' })
    const user = userEvent.setup()

    render(
      <MemoryRouter initialEntries={['/forgot-password']}>
        <ForgotPasswordView />
      </MemoryRouter>,
    )

    await user.type(screen.getByLabelText(/correu electrònic/i), 'anyone@example.com')
    await user.click(screen.getByRole('button', { name: /enviar enllaç/i }))

    expect(await screen.findByText(/revisa el teu correu/i)).toBeInTheDocument()
  })

  it('shows invalid link message when reset token is missing', () => {
    render(
      <MemoryRouter initialEntries={['/reset-password']}>
        <ResetPasswordView />
      </MemoryRouter>,
    )

    expect(screen.getByText(/enllaç no vàlid o caducat/i)).toBeInTheDocument()
  })

  it('displays compatible role label and pending email banner on profile', () => {
    render(
      <MemoryRouter>
        <ProfileView />
      </MemoryRouter>,
    )

    expect(screen.getByDisplayValue(/coach.*admin del club/i)).toBeInTheDocument()
    expect(screen.getByText(/pau\.new@club\.cat/i)).toBeInTheDocument()
  })

  it('verifies email change token and renders success state', async () => {
    vi.mocked(authApi.verifyEmailChange).mockResolvedValue({
      email: 'pau.new@club.cat',
      message: 'ok',
    })
    vi.mocked(authApi.getMe).mockResolvedValue({
      id: 'u1',
      nom: 'Pau',
      cognoms: 'Ribas',
      email: 'pau.new@club.cat',
      pending_email: null,
      role: 'coach',
      is_tenant_admin: true,
      idioma: 'ca',
      must_change_password: false,
      tenant: null,
    })

    render(
      <MemoryRouter initialEntries={['/verify-email-change?token=1234567890abcdef1234']}>
        <Routes>
          <Route path="/verify-email-change" element={<VerifyEmailChangeView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText(/correu actualitzat/i)).toBeInTheDocument()
    expect(screen.getByText(/pau\.new@club\.cat/i)).toBeInTheDocument()
  })
})
