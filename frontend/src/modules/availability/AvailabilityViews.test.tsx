import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { AxiosError, type AxiosResponse } from 'axios'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { useAuthStore } from '../auth/store'
import { tenantsApi } from '../tenants/api'
import { availabilityApi, type Week } from './api'
import { useAvailabilityStore } from './store'
import { ActivitiesCatalogView } from './views/ActivitiesCatalogView'
import { AthleteTemplatesView } from './views/AthleteTemplatesView'
import { AthleteWeekCalendarView } from './views/AthleteWeekCalendarView'
import { CoachMatrixView } from './views/CoachMatrixView'
import { WeeksListView } from './views/WeeksListView'

vi.mock('./api', () => ({
  availabilityApi: {
    listActivities: vi.fn(),
    createActivity: vi.fn(),
    reorderActivities: vi.fn(),
    updateActivity: vi.fn(),
    deactivateActivity: vi.fn(),
    reactivateActivity: vi.fn(),
    getCronConfig: vi.fn(),
    updateCronConfig: vi.fn(),
    listWeeks: vi.fn(),
    openWeek: vi.fn(),
    updateWeekStatus: vi.fn(),
    listMyWeeks: vi.fn(),
    getMyWeek: vi.fn(),
    saveMyWeek: vi.fn(),
    copyMyDay: vi.fn(),
    setMyWeekStatus: vi.fn(),
    applyMyTemplate: vi.fn(),
    listMyTemplates: vi.fn(),
    createMyTemplate: vi.fn(),
    deleteMyTemplate: vi.fn(),
    getWeekMatrix: vi.fn(),
    getAthleteWeekDetail: vi.fn(),
    setAthleteWeekManaged: vi.fn(),
    setAthleteWeekAbsent: vi.fn(),
    sendAthleteReminder: vi.fn(),
  },
}))

vi.mock('../tenants/api', () => ({
  tenantsApi: {
    listCoaches: vi.fn(),
  },
}))

function axiosErr(status: number, code: string) {
  return new AxiosError(code, undefined, undefined, undefined, {
    status,
    statusText: code,
    headers: {},
    config: {} as AxiosResponse['config'],
    data: { error: { code, message: code } },
  } as AxiosResponse)
}

const adminCoach = {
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

const standardCoach = {
  ...adminCoach,
  id: 'c2',
  is_tenant_admin: false,
}

const athleteUser = {
  ...adminCoach,
  id: 'u1',
  nom: 'Laia',
  cognoms: 'Pujol',
  role: 'athlete' as const,
  is_tenant_admin: false,
}

const sampleWeek: Week = {
  id: 'w1',
  week_start: '2027-01-11',
  estat: 'oberta',
  atletes_total: 2,
  atletes_completats: 1,
  created_at: '2026-12-22T10:00:00Z',
}

describe('Availability module views', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAuthStore.setState({ user: adminCoach, isInitialized: true })
    useAvailabilityStore.setState({
      weeks: [],
      weeksTotal: 0,
      weeksPage: 1,
      weeksPageSize: 10,
      weeksStatusFilter: '',
      weeksLoading: false,
      weeksError: false,
      matrixWeek: null,
      matrixItems: [],
      matrixTotal: 0,
      matrixPage: 1,
      matrixPageSize: 10,
      matrixActiu: 'active',
      matrixEstat: '',
      matrixAbsent: 'all',
      matrixCoachId: '',
      matrixLoading: false,
      matrixError: false,
      myWeeks: [],
      selectedWeekId: '',
      currentMyWeek: null,
      templates: [],
      myLoading: false,
      myError: false,
    })
    vi.mocked(tenantsApi.listCoaches).mockResolvedValue({
      items: [],
      total: 0,
      page: 1,
      page_size: 50,
      active_tenant_admins_count: 1,
    })
  })

  it('ActivitiesCatalogView handles create 409, deactivate confirmation, cron save, and read-only coach', async () => {
    const user = userEvent.setup()
    vi.mocked(availabilityApi.listActivities).mockResolvedValue({
      items: [{ id: 'a1', nom: 'Córrer', icona: '🏃', color: '#0d9488', ordre: 0, activa: true }],
    })
    vi.mocked(availabilityApi.getCronConfig).mockResolvedValue({
      activat: false,
      dia_setmana: 4,
      hora: '18:00',
      timezone: 'Europe/Madrid',
    })
    vi.mocked(availabilityApi.createActivity).mockRejectedValueOnce(
      axiosErr(409, 'ACTIVITY_NAME_TAKEN'),
    )
    vi.mocked(availabilityApi.deactivateActivity).mockResolvedValue({
      id: 'a1',
      nom: 'Córrer',
      icona: '🏃',
      color: '#0d9488',
      ordre: 0,
      activa: false,
    })
    vi.mocked(availabilityApi.updateCronConfig).mockResolvedValue({
      activat: true,
      dia_setmana: 4,
      hora: '18:00',
      timezone: 'Europe/Madrid',
    })

    const { unmount } = render(
      <MemoryRouter initialEntries={['/availability/activities']}>
        <ActivitiesCatalogView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Córrer')).toBeInTheDocument()

    // Create duplicate -> 409 error
    await user.click(screen.getByRole('button', { name: '+ Nova activitat' }))
    await user.type(screen.getByLabelText(/Nom/), 'Córrer')
    await user.click(screen.getByRole('button', { name: 'Desar canvis' }))
    expect(
      await screen.findByText('Ja existeix una activitat activa amb aquest nom.'),
    ).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Cancel·lar' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    // Deactivate with confirm dialog
    await user.click(await screen.findByRole('button', { name: 'Desactivar' }))
    await user.click(screen.getByRole('button', { name: 'Confirmar desactivació' }))
    await waitFor(() => expect(availabilityApi.deactivateActivity).toHaveBeenCalledWith('a1'))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    // Save cron
    await user.click(await screen.findByRole('button', { name: 'Desar configuració' }))
    await waitFor(() => expect(availabilityApi.updateCronConfig).toHaveBeenCalled())
    expect(
      await screen.findByText('Configuració del cron desada correctament.'),
    ).toBeInTheDocument()
    unmount()

    // Standard coach -> read-only banner, no create button
    useAuthStore.setState({ user: standardCoach, isInitialized: true })
    render(
      <MemoryRouter initialEntries={['/availability/activities']}>
        <ActivitiesCatalogView />
      </MemoryRouter>,
    )
    expect(
      await screen.findByText(
        /Només lectura: contacta amb l'Admin del club per modificar el catàleg/,
      ),
    ).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '+ Nova activitat' })).not.toBeInTheDocument()
  })

  it('WeeksListView lists progress, handles 409 WEEK_EXISTS, and closes week with confirmation', async () => {
    const user = userEvent.setup()
    vi.mocked(availabilityApi.listWeeks).mockResolvedValue({
      items: [sampleWeek],
      total: 1,
      page: 1,
      page_size: 10,
    })
    vi.mocked(availabilityApi.openWeek).mockRejectedValueOnce(axiosErr(409, 'WEEK_EXISTS'))
    vi.mocked(availabilityApi.updateWeekStatus).mockResolvedValue({
      ...sampleWeek,
      estat: 'tancada',
    })

    render(
      <MemoryRouter initialEntries={['/availability/weeks']}>
        <WeeksListView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('1 / 2 completades')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '+ Obrir setmana' }))
    await user.click(screen.getByRole('button', { name: 'Obrir' }))
    expect(await screen.findByText('Aquesta setmana ja existeix.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Cancel·lar' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    await user.click(await screen.findByRole('button', { name: 'Tancar' }))
    await user.click(screen.getByRole('button', { name: 'Tancar setmana' }))
    await waitFor(() =>
      expect(availabilityApi.updateWeekStatus).toHaveBeenCalledWith('w1', 'tancada'),
    )
  })

  it('CoachMatrixView expands detail, marks managed with email, toggles absent, and handles reminder 202/429', async () => {
    const user = userEvent.setup()
    const row = {
      athlete_id: 'ath1',
      nom: 'Laia',
      cognoms: 'Pujol',
      coach_id: 'c1',
      coach_nom: 'Marta Soler',
      actiu: true,
      estat_atleta: 'esborrany' as const,
      total_hores: 2,
      gestionada: false,
      gestionada_at: null,
      absent: false,
      last_reminder_at: null,
    }
    vi.mocked(availabilityApi.listWeeks).mockResolvedValue({
      items: [sampleWeek],
      total: 1,
      page: 1,
      page_size: 50,
    })
    vi.mocked(availabilityApi.getWeekMatrix).mockResolvedValue({
      week: sampleWeek,
      items: [row],
      total: 1,
      page: 1,
      page_size: 10,
    })
    vi.mocked(availabilityApi.getAthleteWeekDetail).mockResolvedValue({
      week: sampleWeek,
      athlete_id: 'ath1',
      estat_atleta: 'esborrany',
      entries: [
        {
          dia: 0,
          ordre: 0,
          activitat_id: 'a1',
          durada_hores: 2,
          notes: 'Rodatge suau',
          activitat_nom: 'Córrer',
          activitat_color: '#0d9488',
          activitat_icona: '🏃',
          activitat_activa: true,
        },
      ],
      notes_generals: 'Dijous ocupada',
      gestionada: false,
      absent: false,
    })
    vi.mocked(availabilityApi.setAthleteWeekManaged).mockResolvedValue({
      ...row,
      gestionada: true,
    })
    vi.mocked(availabilityApi.sendAthleteReminder)
      .mockResolvedValueOnce({ last_reminder_at: '2026-12-23T12:00:00Z' })
      .mockRejectedValueOnce(axiosErr(429, 'REMINDER_RATE_LIMITED'))
    vi.mocked(availabilityApi.setAthleteWeekAbsent).mockResolvedValue({
      ...row,
      gestionada: true,
      absent: true,
    })

    render(
      <MemoryRouter initialEntries={['/availability/weeks/w1/matrix']}>
        <Routes>
          <Route path="/availability/weeks/:weekId/matrix" element={<CoachMatrixView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText('Laia Pujol')).toBeInTheDocument()

    // Expand detail
    await user.click(screen.getByRole('button', { name: 'Detall' }))
    expect(await screen.findByText('Dijous ocupada')).toBeInTheDocument()

    // Mark managed with email checked
    await user.click(screen.getByRole('button', { name: 'Marcar gestionada' }))
    await user.click(screen.getByRole('button', { name: 'Confirmar' }))
    await waitFor(() =>
      expect(availabilityApi.setAthleteWeekManaged).toHaveBeenCalledWith('w1', 'ath1', true, true),
    )
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    // Reminder 202 then 429
    await user.click(await screen.findByRole('button', { name: 'Enviar recordatori' }))
    expect(await screen.findByText('Recordatori enviat a Laia Pujol.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Enviar recordatori' }))
    expect(
      await screen.findByText("Ja s'ha enviat un recordatori fa menys de 24 h."),
    ).toBeInTheDocument()

    // Toggle absent
    await user.click(screen.getByRole('button', { name: 'Marcar absent' }))
    await waitFor(() =>
      expect(availabilityApi.setAthleteWeekAbsent).toHaveBeenCalledWith('w1', 'ath1', true),
    )
  })

  it('AthleteWeekCalendarView supports adding slot with validation, reverting completed to draft, and read-only closed week', async () => {
    const user = userEvent.setup()
    useAuthStore.setState({ user: athleteUser, isInitialized: true })
    vi.mocked(availabilityApi.listActivities).mockResolvedValue({
      items: [{ id: 'a1', nom: 'Córrer', icona: '🏃', color: '#0d9488', ordre: 0, activa: true }],
    })
    vi.mocked(availabilityApi.listMyWeeks).mockResolvedValue({
      items: [{ week: sampleWeek, estat_atleta: 'completada' }],
    })
    vi.mocked(availabilityApi.getMyWeek).mockResolvedValue({
      week: sampleWeek,
      athlete_id: 'ath1',
      estat_atleta: 'completada',
      entries: [],
      notes_generals: null,
      gestionada: false,
      absent: false,
    })
    vi.mocked(availabilityApi.saveMyWeek).mockResolvedValue({
      week: sampleWeek,
      athlete_id: 'ath1',
      estat_atleta: 'esborrany',
      entries: [
        {
          dia: 0,
          ordre: 0,
          activitat_id: 'a1',
          durada_hores: 1.5,
          notes: null,
          activitat_nom: 'Córrer',
          activitat_color: '#0d9488',
          activitat_icona: '🏃',
          activitat_activa: true,
        },
      ],
      notes_generals: null,
      gestionada: false,
      absent: false,
    })

    const { unmount } = render(
      <MemoryRouter initialEntries={['/availability']}>
        <AthleteWeekCalendarView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('La meva disponibilitat')).toBeInTheDocument()
    const addButtons = screen.getAllByRole('button', { name: '+ Afegir' })
    await user.click(addButtons[0])

    // Invalid step
    const durationInput = screen.getByLabelText(/Durada/)
    await user.clear(durationInput)
    await user.type(durationInput, '0.7')
    await user.click(screen.getByRole('button', { name: 'Desar' }))
    expect(
      await screen.findByText('La durada ha de ser múltiple de 0,5 h (entre 0,5 i 24 h).'),
    ).toBeInTheDocument()

    // Valid step -> reverts completed to esborrany
    await user.clear(durationInput)
    await user.type(durationInput, '1.5')
    await user.click(screen.getByRole('button', { name: 'Desar' }))
    expect(
      await screen.findByText('Has modificat una setmana completada: ha tornat a «Esborrany».'),
    ).toBeInTheDocument()
    unmount()

    // Closed week -> read-only banner and no add buttons
    const closedWeek: Week = { ...sampleWeek, id: 'w2', estat: 'tancada' }
    useAvailabilityStore.setState({ selectedWeekId: 'w2', currentMyWeek: null })
    vi.mocked(availabilityApi.listMyWeeks).mockResolvedValue({
      items: [{ week: closedWeek, estat_atleta: 'esborrany' }],
    })
    vi.mocked(availabilityApi.getMyWeek).mockResolvedValue({
      week: closedWeek,
      athlete_id: 'ath1',
      estat_atleta: 'esborrany',
      entries: [],
      notes_generals: null,
      gestionada: false,
      absent: false,
    })

    render(
      <MemoryRouter initialEntries={['/availability']}>
        <AthleteWeekCalendarView />
      </MemoryRouter>,
    )
    expect(
      await screen.findByText('Aquesta setmana està tancada i no es pot modificar.'),
    ).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '+ Afegir' })).not.toBeInTheDocument()
  })

  it('AthleteTemplatesView handles create 409, apply with omitted warning, and delete confirmation', async () => {
    const user = userEvent.setup()
    useAuthStore.setState({ user: athleteUser, isInitialized: true })
    vi.mocked(availabilityApi.listMyWeeks).mockResolvedValue({
      items: [{ week: sampleWeek, estat_atleta: 'esborrany' }],
    })
    vi.mocked(availabilityApi.listMyTemplates).mockResolvedValue({
      items: [
        {
          id: 'tpl1',
          nom: 'Càrrega',
          entries_count: 5,
          total_hores: 8,
          created_at: '2026-12-22T10:00:00Z',
        },
      ],
    })
    vi.mocked(availabilityApi.createMyTemplate).mockRejectedValueOnce(
      axiosErr(409, 'TEMPLATE_NAME_TAKEN'),
    )
    vi.mocked(availabilityApi.applyMyTemplate).mockResolvedValue({
      week: {
        week: sampleWeek,
        athlete_id: 'ath1',
        estat_atleta: 'esborrany',
        entries: [],
        notes_generals: null,
        gestionada: false,
        absent: false,
      },
      omitted_entries: 2,
    })
    vi.mocked(availabilityApi.deleteMyTemplate).mockResolvedValue()

    render(
      <MemoryRouter initialEntries={['/availability/templates']}>
        <AthleteTemplatesView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Càrrega')).toBeInTheDocument()

    // Duplicate template name -> 409
    await user.click(screen.getByRole('button', { name: 'Desar setmana com a plantilla' }))
    await user.type(screen.getByLabelText(/Nom de la plantilla/), 'Càrrega')
    await user.click(screen.getByRole('button', { name: 'Desar canvis' }))
    expect(await screen.findByText('Ja tens una plantilla amb aquest nom.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Cancel·lar' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    // Apply template with omitted_entries > 0
    await user.click(await screen.findByRole('button', { name: 'Aplicar a la setmana' }))
    await user.click(screen.getByRole('button', { name: 'Aplicar' }))
    expect(
      await screen.findByText(
        "Plantilla aplicada. S'han omès 2 entrades amb activitats inactives.",
      ),
    ).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

    // Delete confirmation
    await user.click(await screen.findByRole('button', { name: 'Esborrar' }))
    const deleteButtons = screen.getAllByRole('button', { name: 'Esborrar' })
    await user.click(deleteButtons[deleteButtons.length - 1])
    await waitFor(() => expect(availabilityApi.deleteMyTemplate).toHaveBeenCalledWith('tpl1'))
  })
})
