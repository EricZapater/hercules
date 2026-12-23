import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import axios, { AxiosError, AxiosHeaders } from 'axios'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { useAuthStore } from '../auth/store'
import { formsApi } from './api'
import { FormBuilderView } from './views/FormBuilderView'
import { FormPublicView } from './views/FormPublicView'
import { FormResponsesView } from './views/FormResponsesView'
import { FormsListView } from './views/FormsListView'

vi.mock('./api', () => ({
  formsApi: {
    getPublicForm: vi.fn(),
    submitPublicResponse: vi.fn(),
    listAssignableCoaches: vi.fn(),
    list: vi.fn(),
    getById: vi.fn(),
    create: vi.fn(),
    update: vi.fn(),
    updateStatus: vi.fn(),
    remove: vi.fn(),
    uploadCover: vi.fn(),
    deleteCover: vi.fn(),
    clone: vi.fn(),
    listResponses: vi.fn(),
    exportResponsesCSV: vi.fn(),
    getResponse: vi.fn(),
    updateResponse: vi.fn(),
    createAthleteFromResponse: vi.fn(),
  },
}))

const TENANT_ID = '22222222-2222-2222-2222-222222222222'
const FORM_ID = '11111111-1111-1111-1111-111111111111'
const COACH_ID = '33333333-3333-3333-3333-333333333333'
const RESP_ID = '44444444-4444-4444-4444-444444444444'
const Q_ID = '55555555-5555-5555-5555-555555555555'

const sampleFormSummary = {
  id: FORM_ID,
  tenant_id: TENANT_ID,
  nom_web: 'club-trail',
  slug: 'inscripcio-2026',
  titol: 'Inscripció 2026',
  descripcio: 'Formulari de temporada',
  imatge_portada_url: null,
  actiu: true,
  notificar_entrenadors: true,
  questions_count: 1,
  responses_count: 3,
  pending_responses_count: 1,
  structure_locked: true,
  created_at: '2026-12-01T10:00:00Z',
  updated_at: '2026-12-10T10:00:00Z',
}

const sampleFormDetail = {
  ...sampleFormSummary,
  questions: [
    {
      id: Q_ID,
      ordre: 0,
      pregunta: 'Objectiu principal',
      tipus: 'text' as const,
      opcions: null,
      obligatori: true,
    },
  ],
}

const sampleResponseSummary = {
  id: RESP_ID,
  form_id: FORM_ID,
  tenant_id: TENANT_ID,
  nom: 'Pol',
  cognoms: 'Casals',
  email: 'pol@exemple.cat',
  estat: 'pendent' as const,
  assigned_coach_id: null,
  assigned_coach_name: null,
  athlete_id: null,
  can_view_athlete: false,
  notes_internes: '',
  created_at: '2026-12-20T12:00:00Z',
  updated_at: '2026-12-20T12:00:00Z',
}

function makeAxiosError(status: number, code: string, message: string): AxiosError {
  return new AxiosError(message, String(status), undefined, undefined, {
    status,
    statusText: '',
    headers: {},
    config: { headers: new AxiosHeaders() },
    data: { error: { code, message } },
  })
}

describe('Forms module views', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAuthStore.setState({
      user: {
        id: COACH_ID,
        nom: 'Anna',
        cognoms: 'Admin',
        email: 'anna@club.cat',
        idioma: 'ca',
        role: 'coach',
        is_tenant_admin: true,
        must_change_password: false,
        tenant: {
          nom_web: 'club-trail',
          nom_comercial: 'Club Trail',
          logo_url: null,
          color_primari: '#1e3a5f',
          color_secundari: '#0d9488',
          idioma_defecte: 'ca',
        },
      },
      isInitialized: true,
      publicBranding: null,
    })
  })

  it('FormsListView renders forms and hides delete button when form has responses', async () => {
    const emptyForm = {
      ...sampleFormSummary,
      id: '99999999-9999-9999-9999-999999999999',
      slug: 'buit-2026',
      titol: 'Formulari Buit',
      responses_count: 0,
      pending_responses_count: 0,
      structure_locked: false,
    }
    vi.mocked(formsApi.list).mockResolvedValue({
      items: [sampleFormSummary, emptyForm],
      total: 2,
      page: 1,
      page_size: 20,
    })
    vi.mocked(formsApi.remove).mockResolvedValue()

    const user = userEvent.setup()
    render(
      <MemoryRouter initialEntries={['/forms']}>
        <FormsListView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Inscripció 2026')).toBeInTheDocument()
    expect(screen.getByText('Formulari Buit')).toBeInTheDocument()
    expect(screen.getByText('1 pendents')).toBeInTheDocument()

    // Només hi ha 1 botó "Esborrar" (per al formulari amb 0 respostes)
    const deleteButtons = screen.getAllByRole('button', { name: 'Esborrar' })
    expect(deleteButtons).toHaveLength(1)

    await user.click(deleteButtons[0])
    await user.click(await screen.findByRole('button', { name: 'Confirmar esborrat' }))
    await waitFor(() => {
      expect(formsApi.remove).toHaveBeenCalledWith(emptyForm.id)
    })
  })

  it('FormBuilderView shows locked warning when form has responses (Q4-B)', async () => {
    vi.mocked(formsApi.getById).mockResolvedValue(sampleFormDetail)
    render(
      <MemoryRouter initialEntries={[`/forms/${FORM_ID}/edit`]}>
        <Routes>
          <Route path="/forms/:formId/edit" element={<FormBuilderView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText(/ja té 3 respostes/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Clonar formulari/i })).toBeInTheDocument()
    expect(screen.getByDisplayValue('Objectiu principal')).toBeDisabled()
  })

  it('FormPublicView prefills logged-in same-tenant athlete and shows 409 duplicate error', async () => {
    useAuthStore.setState({
      user: {
        id: 'ath-user-1',
        nom: 'Marta',
        cognoms: 'Vila',
        email: 'marta@club.cat',
        idioma: 'ca',
        role: 'athlete',
        is_tenant_admin: false,
        must_change_password: false,
        tenant: {
          nom_web: 'club-trail',
          nom_comercial: 'Club Trail',
          logo_url: null,
          color_primari: '#1e3a5f',
          color_secundari: '#0d9488',
          idioma_defecte: 'ca',
        },
      },
    })
    vi.mocked(formsApi.getPublicForm).mockResolvedValue({
      tenant: {
        nom_web: 'club-trail',
        nom_comercial: 'Club Trail',
        logo_url: null,
        color_primari: '#1e3a5f',
        color_secundari: '#0d9488',
        idioma_defecte: 'ca',
      },
      form: {
        id: FORM_ID,
        slug: 'inscripcio-2026',
        titol: 'Inscripció 2026',
        descripcio: 'Descripció pública',
        imatge_portada_url: null,
        questions: sampleFormDetail.questions,
      },
    })
    vi.mocked(formsApi.submitPublicResponse).mockRejectedValueOnce(
      makeAxiosError(409, 'FORM_ALREADY_SUBMITTED', 'Already submitted'),
    )
    expect(axios.isAxiosError(makeAxiosError(409, 'X', 'X'))).toBe(true)

    const user = userEvent.setup()
    render(
      <MemoryRouter initialEntries={['/t/club-trail/forms/inscripcio-2026']}>
        <Routes>
          <Route path="/t/:nom_web/forms/:slug" element={<FormPublicView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText(/Sessió iniciada com a Marta Vila/i)).toBeInTheDocument()
    expect(screen.getByDisplayValue('marta@club.cat')).toBeInTheDocument()

    const qInputs = screen.getAllByRole('textbox')
    // last textbox is the dynamic text question
    await user.type(qInputs[qInputs.length - 1], 'Marató')
    await user.click(screen.getByRole('button', { name: 'Enviar resposta' }))

    expect(
      await screen.findByText(/Ja hem rebut una resposta amb aquest correu/i),
    ).toBeInTheDocument()
  })

  it('FormPublicView shows unavailable screen on 404', async () => {
    vi.mocked(formsApi.getPublicForm).mockRejectedValue(
      makeAxiosError(404, 'NOT_FOUND', 'Not found'),
    )
    render(
      <MemoryRouter initialEntries={['/t/club-trail/forms/inexistent']}>
        <Routes>
          <Route path="/t/:nom_web/forms/:slug" element={<FormPublicView />} />
        </Routes>
      </MemoryRouter>,
    )
    expect(await screen.findByText('Formulari no disponible')).toBeInTheDocument()
  })

  it('FormResponsesView renders responses and creates athlete from response modal', async () => {
    vi.mocked(formsApi.getById).mockResolvedValue(sampleFormDetail)
    vi.mocked(formsApi.listAssignableCoaches).mockResolvedValue([
      { id: COACH_ID, nom: 'Anna', cognoms: 'Admin' },
    ])
    vi.mocked(formsApi.listResponses).mockResolvedValue({
      items: [sampleResponseSummary],
      total: 1,
      page: 1,
      page_size: 20,
    })
    vi.mocked(formsApi.createAthleteFromResponse).mockResolvedValue({
      athlete_id: 'ath-new-1',
      response: {
        ...sampleResponseSummary,
        estat: 'acceptat',
        athlete_id: 'ath-new-1',
        can_view_athlete: true,
        answers: [],
      },
    })

    const user = userEvent.setup()
    render(
      <MemoryRouter initialEntries={[`/forms/${FORM_ID}/responses`]}>
        <Routes>
          <Route path="/forms/:formId/responses" element={<FormResponsesView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText('Pol Casals')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Crear atleta' }))
    expect(await screen.findByText('Crear atleta des de resposta')).toBeInTheDocument()

    const dialogButtons = screen.getAllByRole('button', { name: 'Crear atleta' })
    await user.click(dialogButtons[dialogButtons.length - 1])

    await waitFor(() => {
      expect(formsApi.createAthleteFromResponse).toHaveBeenCalledWith(
        FORM_ID,
        RESP_ID,
        expect.objectContaining({
          nom: 'Pol',
          cognoms: 'Casals',
          email: 'pol@exemple.cat',
          send_welcome_email: true,
        }),
      )
    })
  })
})
