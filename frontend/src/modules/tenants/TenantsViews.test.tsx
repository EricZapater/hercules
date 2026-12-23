import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { authApi } from '../auth/api'
import { tenantsApi } from './api'
import { useTenantsStore } from './store'
import { TenantBrandingView } from './views/TenantBrandingView'
import { TenantCoachesView } from './views/TenantCoachesView'
import { TenantsListView } from './views/TenantsListView'

vi.mock('./api', () => ({
  tenantsApi: {
    listPlatformTenants: vi.fn(),
    createPlatformTenant: vi.fn(),
    updatePlatformTenantBasic: vi.fn(),
    updatePlatformTenantStatus: vi.fn(),
    getMyBranding: vi.fn(),
    updateMyBranding: vi.fn(),
    uploadMyLogo: vi.fn(),
    listCoaches: vi.fn(),
    createCoach: vi.fn(),
    updateCoach: vi.fn(),
    updateCoachStatus: vi.fn(),
  },
}))

vi.mock('../auth/api', () => ({
  authApi: {
    assistedPasswordReset: vi.fn(),
  },
}))

describe('Tenants module views', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useTenantsStore.setState({
      tenants: [],
      tenantsTotal: 0,
      tenantsLoading: false,
      tenantsError: false,
      coaches: [],
      coachesTotal: 0,
      activeAdminsCount: 0,
      coachesLoading: false,
      coachesError: false,
    })
  })

  it('renders tenants list with Nom web column and empty state', async () => {
    vi.mocked(tenantsApi.listPlatformTenants).mockResolvedValue({
      items: [],
      total: 0,
      page: 1,
      page_size: 10,
    })

    render(<TenantsListView />)

    expect(screen.getByText('Nom web')).toBeInTheDocument()
    expect(await screen.findByText(/cap tenant trobat/i)).toBeInTheDocument()
  })

  it('loads and displays branding preview', async () => {
    vi.mocked(tenantsApi.getMyBranding).mockResolvedValue({
      nom_web: 'trail-montseny',
      nom_comercial: 'Club Trail Montseny',
      logo_url: null,
      color_primari: '#14532d',
      color_secundari: '#ea580c',
      idioma_defecte: 'ca',
    })

    render(<TenantBrandingView />)

    expect(await screen.findByDisplayValue('Club Trail Montseny')).toBeInTheDocument()
    expect(screen.getByText(/\/t\/trail-montseny\/login/i)).toBeInTheDocument()
  })

  it('renders compatible admin badge and sends assisted reset for coaches', async () => {
    vi.mocked(tenantsApi.listCoaches).mockResolvedValue({
      items: [
        {
          id: 'c1',
          nom: 'Marta',
          cognoms: 'Soler',
          email: 'marta@club.cat',
          idioma: 'ca',
          is_tenant_admin: true,
          actiu: true,
          created_at: new Date().toISOString(),
        },
      ],
      total: 1,
      page: 1,
      page_size: 10,
      active_tenant_admins_count: 1,
    })
    vi.mocked(authApi.assistedPasswordReset).mockResolvedValue({ message: 'sent' })

    const user = userEvent.setup()
    render(<TenantCoachesView />)

    expect(await screen.findByText(/sí · admin del club/i)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /enviar reset/i }))
    expect(await screen.findByText(/s'ha enviat un enllaç/i)).toBeInTheDocument()
    expect(authApi.assistedPasswordReset).toHaveBeenCalledWith('c1')
  })
})
