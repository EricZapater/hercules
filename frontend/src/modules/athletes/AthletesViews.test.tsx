import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { AxiosError } from 'axios'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { authApi } from '../auth/api'
import { useAuthStore } from '../auth/store'
import { tenantsApi } from '../tenants/api'
import { athletesApi } from './api'
import { useAthletesStore } from './store'
import { AthleteCreateView } from './views/AthleteCreateView'
import { AthleteDetailView } from './views/AthleteDetailView'
import { AthleteMyBillingProfileView } from './views/AthleteMyBillingProfileView'
import { AthletesListView } from './views/AthletesListView'

vi.mock('./api', () => ({
  athletesApi: {
    listAthletes: vi.fn(),
    createAthlete: vi.fn(),
    getAthlete: vi.fn(),
    updateAthlete: vi.fn(),
    reassignCoach: vi.fn(),
    updateAthleteStatus: vi.fn(),
    listStatusHistory: vi.fn(),
    getAthleteBilling: vi.fn(),
    updateAthleteBilling: vi.fn(),
    getMyBillingProfile: vi.fn(),
    updateMyBillingProfile: vi.fn(),
  },
}))

vi.mock('../auth/api', () => ({
  authApi: {
    assistedPasswordReset: vi.fn(),
  },
}))

vi.mock('../tenants/api', () => ({
  tenantsApi: {
    listCoaches: vi.fn(),
  },
}))

const adminCoachUser = {
  id: 'c1',
  nom: 'Marta',
  cognoms: 'Soler',
  email: 'marta@club.cat',
  pending_email: null,
  role: 'coach' as const,
  is_tenant_admin: true,
  idioma: 'ca' as const,
  must_change_password: false,
  tenant: null,
}

const standardCoachUser = {
  ...adminCoachUser,
  id: 'c2',
  nom: 'Pau',
  cognoms: 'Ribas',
  email: 'pau@club.cat',
  is_tenant_admin: false,
}

const athleteUser = {
  ...adminCoachUser,
  id: 'u1',
  nom: 'Laia',
  cognoms: 'Pujol',
  email: 'laia@club.cat',
  role: 'athlete' as const,
  is_tenant_admin: false,
}

describe('Athletes module views', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAuthStore.setState({ user: adminCoachUser, isInitialized: true })
    useAthletesStore.setState({
      items: [],
      total: 0,
      loading: false,
      error: false,
      search: '',
      statusFilter: 'active',
      coachFilter: '',
      page: 1,
      pageSize: 10,
    })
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
        {
          id: 'c2',
          nom: 'Pau',
          cognoms: 'Ribas',
          email: 'pau@club.cat',
          idioma: 'ca',
          is_tenant_admin: false,
          actiu: true,
          created_at: new Date().toISOString(),
        },
      ],
      total: 2,
      page: 1,
      page_size: 50,
      active_tenant_admins_count: 1,
    })
  })

  it('lists athletes, sends assisted reset using user_id, and deactivates with closed reason', async () => {
    vi.mocked(athletesApi.listAthletes).mockResolvedValue({
      items: [
        {
          id: 'a1',
          user_id: 'u-laia',
          tenant_id: 't1',
          nom: 'Laia',
          cognoms: 'Pujol',
          email: 'laia@club.cat',
          data_naixement: '1994-05-14',
          idioma: 'ca',
          coach_id: 'c1',
          coach_nom: 'Marta Soler',
          actiu: true,
          pausat_facturacio: true,
          created_at: new Date().toISOString(),
        },
      ],
      total: 1,
      page: 1,
      page_size: 10,
    })
    vi.mocked(authApi.assistedPasswordReset).mockResolvedValue({ message: 'sent' })
    vi.mocked(athletesApi.updateAthleteStatus).mockResolvedValue({
      id: 'a1',
      user_id: 'u-laia',
      tenant_id: 't1',
      nom: 'Laia',
      cognoms: 'Pujol',
      email: 'laia@club.cat',
      data_naixement: '1994-05-14',
      idioma: 'ca',
      coach_id: 'c1',
      coach_nom: 'Marta Soler',
      notes_entrenador: '',
      actiu: false,
      pausat_facturacio: true,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    })

    const user = userEvent.setup()
    render(
      <MemoryRouter>
        <AthletesListView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Laia Pujol')).toBeInTheDocument()
    expect(screen.getByText('Pausada')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /enviar reset/i }))
    await waitFor(() => expect(authApi.assistedPasswordReset).toHaveBeenCalledWith('u-laia'))
    expect(await screen.findByText(/s'ha enviat un enllaç/i)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /^desactivar$/i }))
    await user.click(screen.getByLabelText(/motiu de baixa/i))
    await user.click(await screen.findByRole('option', { name: /lesió/i }))
    await user.click(screen.getByRole('button', { name: /confirmar desactivació/i }))

    await waitFor(() =>
      expect(athletesApi.updateAthleteStatus).toHaveBeenCalledWith('a1', {
        actiu: false,
        confirm: true,
        motiu: 'lesio',
        observacions: '',
      }),
    )
  })

  it('hides coach filter and billing column for standard coach', async () => {
    useAuthStore.setState({ user: standardCoachUser, isInitialized: true })
    vi.mocked(athletesApi.listAthletes).mockResolvedValue({
      items: [],
      total: 0,
      page: 1,
      page_size: 10,
    })

    render(
      <MemoryRouter>
        <AthletesListView />
      </MemoryRouter>,
    )

    expect(await screen.findByText(/cap atleta trobat/i)).toBeInTheDocument()
    expect(screen.queryByText('Facturació')).not.toBeInTheDocument()
    expect(tenantsApi.listCoaches).not.toHaveBeenCalled()
  })

  it('handles 409 EMAIL_TAKEN and shows self-assignment for standard coach on create', async () => {
    useAuthStore.setState({ user: standardCoachUser, isInitialized: true })
    const err409 = new AxiosError('Conflict')
    err409.response = {
      status: 409,
      statusText: 'Conflict',
      headers: {},
      config: {} as never,
      data: { error: { code: 'EMAIL_TAKEN', message: 'Taken' } },
    }
    vi.mocked(athletesApi.createAthlete).mockRejectedValue(err409)

    const user = userEvent.setup()
    render(
      <MemoryRouter>
        <AthleteCreateView />
      </MemoryRouter>,
    )

    expect(screen.getByDisplayValue(/pau ribas.*assignació automàtica/i)).toBeInTheDocument()
    await user.type(screen.getByLabelText(/^nom/i), 'Laia')
    await user.type(screen.getByLabelText(/correu electrònic/i), 'laia@club.cat')
    await user.type(screen.getByLabelText(/contrasenya temporal/i), 'password123')
    await user.click(screen.getByRole('button', { name: /crear atleta/i }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /aquesta adreça de correu electrònic ja està en ús/i,
    )
  })

  it('renders athlete detail tabs for admin coach including history and billing', async () => {
    vi.mocked(athletesApi.getAthlete).mockResolvedValue({
      id: 'a1',
      user_id: 'u1',
      tenant_id: 't1',
      nom: 'Laia',
      cognoms: 'Pujol',
      email: 'laia@club.cat',
      data_naixement: '1994-05-14',
      idioma: 'ca',
      coach_id: 'c1',
      coach_nom: 'Marta Soler',
      notes_entrenador: 'Nota interna privada',
      actiu: true,
      pausat_facturacio: true,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    })
    vi.mocked(athletesApi.listStatusHistory).mockResolvedValue({
      items: [
        {
          id: 'h1',
          athlete_id: 'a1',
          accio: 'deactivated',
          motiu: 'lesio',
          observacions: 'Esquinç',
          changed_by_user_id: 'c1',
          changed_by_nom: 'Marta Soler',
          created_at: new Date().toISOString(),
        },
      ],
    })
    vi.mocked(athletesApi.getAthleteBilling).mockResolvedValue({
      athlete_id: 'a1',
      fiscal: {
        nom_fiscal: 'Laia Pujol Ferrer',
        tipus_id_fiscal: 'NIF',
        nif_cif: '12345678Z',
        adreca: 'C/ Major 1',
        cp: '08470',
        poblacio: 'Sant Celoni',
        provincia: 'Barcelona',
        pais: 'ES',
        telefon: '600111222',
      },
      forma_pagament: 'transferencia',
      iban: 'ES9121000418450200051332',
      article_quota_id: null,
      pausat_facturacio: true,
      pausat_facturacio_at: new Date().toISOString(),
      pausat_facturacio_by_nom: 'Marta Soler',
      updated_at: new Date().toISOString(),
    })

    const user = userEvent.setup()
    render(
      <MemoryRouter initialEntries={['/athletes/a1']}>
        <Routes>
          <Route path="/athletes/:athleteId" element={<AthleteDetailView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByDisplayValue('Nota interna privada')).toBeInTheDocument()

    await user.click(screen.getByRole('tab', { name: /historial/i }))
    expect(await screen.findByText('Esquinç')).toBeInTheDocument()
    expect(screen.getByText('Lesió')).toBeInTheDocument()

    await user.click(screen.getByRole('tab', { name: /dades econòmiques/i }))
    expect(await screen.findByDisplayValue('12345678Z')).toBeInTheDocument()
    expect(screen.getByText(/pausat per marta soler/i)).toBeInTheDocument()
  })

  it('renders athlete self billing profile without private coach notes', async () => {
    useAuthStore.setState({ user: athleteUser, isInitialized: true })
    vi.mocked(athletesApi.getMyBillingProfile).mockResolvedValue({
      athlete_id: 'a1',
      coach_nom: 'Marta Soler',
      data_naixement: '1994-05-14',
      forma_pagament: 'transferencia',
      pausat_facturacio: false,
      fiscal: {
        nom_fiscal: 'Laia Pujol',
        tipus_id_fiscal: 'NIF',
        nif_cif: '12345678Z',
        adreca: 'C/ Major 1',
        cp: '08470',
        poblacio: 'Sant Celoni',
        provincia: 'Barcelona',
        pais: 'ES',
        telefon: '600111222',
      },
    })
    vi.mocked(athletesApi.updateMyBillingProfile).mockResolvedValue({
      athlete_id: 'a1',
      coach_nom: 'Marta Soler',
      data_naixement: '1994-05-14',
      forma_pagament: 'transferencia',
      pausat_facturacio: false,
      fiscal: {
        nom_fiscal: 'Laia Pujol',
        tipus_id_fiscal: 'NIF',
        nif_cif: '12345678Z',
        adreca: 'C/ Nova 2',
        cp: '08470',
        poblacio: 'Sant Celoni',
        provincia: 'Barcelona',
        pais: 'ES',
        telefon: '600111222',
      },
    })

    const user = userEvent.setup()
    render(
      <MemoryRouter>
        <AthleteMyBillingProfileView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Marta Soler')).toBeInTheDocument()
    expect(screen.getByText('14/05/1994')).toBeInTheDocument()
    expect(screen.queryByText(/notes internes/i)).not.toBeInTheDocument()

    const addrInput = screen.getByLabelText(/adreça/i)
    await user.clear(addrInput)
    await user.type(addrInput, 'C/ Nova 2')
    await user.click(screen.getByRole('button', { name: /desar dades fiscals/i }))

    expect(await screen.findByText(/dades fiscals actualitzades/i)).toBeInTheDocument()
  })
})
