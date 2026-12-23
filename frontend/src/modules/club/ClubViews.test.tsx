import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useAuthStore } from '../auth/store'
import { clubApi, type ClubEventDetail, type ClubEventSummary } from './api'
import { useClubStore } from './store'
import { ClubEventDetailView } from './views/ClubEventDetailView'
import { ClubEventEditorView } from './views/ClubEventEditorView'
import { ClubEventsListView } from './views/ClubEventsListView'

vi.mock('leaflet', () => {
  const chain = {
    setView: vi.fn().mockReturnThis(),
    addTo: vi.fn().mockReturnThis(),
    clearLayers: vi.fn().mockReturnThis(),
    bringToFront: vi.fn().mockReturnThis(),
    bindTooltip: vi.fn().mockReturnThis(),
    fitBounds: vi.fn().mockReturnThis(),
    remove: vi.fn(),
  }
  const mod = {
    map: vi.fn(() => chain),
    tileLayer: vi.fn(() => chain),
    layerGroup: vi.fn(() => chain),
    polyline: vi.fn(() => chain),
    circleMarker: vi.fn(() => chain),
    latLngBounds: vi.fn(() => ({})),
  }
  return { default: mod, ...mod }
})

const sampleSummary: ClubEventSummary = {
  id: 'ev-1',
  tipus: 'sortida',
  titol: 'Sortida matinal Serra de Busa',
  esport: 'trail',
  data_hora: '2027-01-10T08:00:00Z',
  punt_trobada: 'Aparcament de la Llosa',
  limit_places: 20,
  portada_url: null,
  estat: 'oberta',
  has_gpx: true,
  modalities: [
    {
      id: 'mod-1',
      nom: 'Curta 14K',
      color_hex: '#0d9488',
      distancia_km: 14.2,
      desnivell_positiu: 650,
      nivell: 'intermedi',
      has_gpx: true,
      ordre: 0,
    },
  ],
  registrations_count: 14,
  spots_remaining: 6,
  my_registration: null,
  created_at: '2026-12-23T10:00:00Z',
  updated_at: '2026-12-23T10:00:00Z',
}

const sampleDetail: ClubEventDetail = {
  id: 'ev-1',
  tipus: 'sortida',
  titol: 'Sortida matinal Serra de Busa',
  descripcio: 'Sortida guiada amb dos recorreguts.',
  esport: 'trail',
  data_hora: '2027-01-10T08:00:00Z',
  punt_trobada: 'Aparcament de la Llosa',
  google_maps_url: 'https://maps.google.com/?q=42.104,1.622',
  limit_places: 20,
  portada_url: null,
  estat: 'oberta',
  modalities: [
    {
      id: 'mod-1',
      event_id: 'ev-1',
      nom: 'Curta 14K',
      color_hex: '#0d9488',
      distancia_km: 14.2,
      desnivell_positiu: 650,
      nivell: 'intermedi',
      enllac_extern: 'https://wikiloc.com/example',
      gpx_filename: 'busa-curta.gpx',
      gpx_size_bytes: 1200,
      gpx_url: '/api/uploads/busa-curta.gpx',
      has_gpx: true,
      has_elevation: true,
      ordre: 0,
      registrations_count: 1,
      created_at: '2026-12-23T10:00:00Z',
      updated_at: '2026-12-23T10:00:00Z',
    },
  ],
  registrations_count: 1,
  spots_remaining: 19,
  my_registration: null,
  created_at: '2026-12-23T10:00:00Z',
  updated_at: '2026-12-23T10:00:00Z',
}

describe('Club module views', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    useClubStore.getState().resetDetail()
  })

  it('shows create button for coach and hides it for athlete in ClubEventsListView', async () => {
    vi.spyOn(clubApi, 'listEvents').mockResolvedValue({
      items: [sampleSummary],
      total: 1,
      page: 1,
      page_size: 20,
    })

    useAuthStore.setState({
      user: {
        id: 'u-coach',
        email: 'coach@test.cat',
        nom: 'Marta',
        cognoms: 'Puig',
        role: 'coach',
        is_tenant_admin: false,
        idioma: 'ca',
        must_change_password: false,
        tenant: null,
      },
      isInitialized: true,
    })

    const { unmount } = render(
      <MemoryRouter initialEntries={['/club']}>
        <ClubEventsListView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Sortida matinal Serra de Busa')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /Nou esdeveniment/i })).toBeInTheDocument()
    unmount()

    useAuthStore.setState({
      user: {
        id: 'u-ath',
        email: 'ath@test.cat',
        nom: 'Arnau',
        cognoms: 'Serra',
        role: 'athlete',
        is_tenant_admin: false,
        idioma: 'ca',
        must_change_password: false,
        tenant: null,
      },
      isInitialized: true,
    })

    render(
      <MemoryRouter initialEntries={['/club']}>
        <ClubEventsListView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Sortida matinal Serra de Busa')).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: /Nou esdeveniment/i })).not.toBeInTheDocument()
  })

  it('renders GPX map, elevation profile, registration action, and participants without emails', async () => {
    vi.spyOn(clubApi, 'getEvent').mockResolvedValue(sampleDetail)
    vi.spyOn(clubApi, 'listRegistrations').mockResolvedValue({
      total: 1,
      limit_places: 20,
      spots_remaining: 19,
      by_modality: [
        {
          modality_id: 'mod-1',
          modality_nom: 'Curta 14K',
          modality_color_hex: '#0d9488',
          count: 1,
        },
      ],
      items: [
        {
          id: 'reg-1',
          user_id: 'u-ath-2',
          nom: 'Laia',
          cognoms: 'Vilà',
          role: 'athlete',
          modality_id: 'mod-1',
          modality_nom: 'Curta 14K',
          modality_color_hex: '#0d9488',
          created_at: '2026-12-23T11:00:00Z',
        },
      ],
    })
    vi.spyOn(clubApi, 'getModalityGpxTrack').mockResolvedValue({
      modality_id: 'mod-1',
      nom: 'Curta 14K',
      color_hex: '#0d9488',
      summary: {
        distance_km: 14.2,
        elevation_gain_m: 650,
        min_elevation_m: 890,
        max_elevation_m: 1520,
        has_elevation: true,
        points_count: 3,
      },
      bounds: { min_lat: 42.1, min_lon: 1.6, max_lat: 42.12, max_lon: 1.62 },
      points: [
        { lat: 42.1, lon: 1.6, ele: 890, dist_km: 0 },
        { lat: 42.11, lon: 1.61, ele: 1520, dist_km: 7.1 },
        { lat: 42.12, lon: 1.62, ele: 910, dist_km: 14.2 },
      ],
    })
    const regSpy = vi.spyOn(clubApi, 'registerMe').mockResolvedValue({
      id: 'reg-2',
      user_id: 'u-ath',
      nom: 'Arnau',
      cognoms: 'Serra',
      role: 'athlete',
      modality_id: 'mod-1',
      modality_nom: 'Curta 14K',
      modality_color_hex: '#0d9488',
      created_at: '2026-12-23T12:00:00Z',
    })

    useAuthStore.setState({
      user: {
        id: 'u-ath',
        email: 'arnau@secret.cat',
        nom: 'Arnau',
        cognoms: 'Serra',
        role: 'athlete',
        is_tenant_admin: false,
        idioma: 'ca',
        must_change_password: false,
        tenant: null,
      },
      isInitialized: true,
    })

    const user = userEvent.setup()
    render(
      <MemoryRouter initialEntries={['/club/ev-1']}>
        <Routes>
          <Route path="/club/:eventId" element={<ClubEventDetailView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByTestId('club-gpx-map')).toBeInTheDocument()
    expect(await screen.findByTestId('elevation-profile')).toBeInTheDocument()
    expect(screen.getByText('Laia Vilà')).toBeInTheDocument()
    expect(screen.queryByText(/@/)).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Retirar/i })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /Inscriure'm/i }))
    await waitFor(() => {
      expect(regSpy).toHaveBeenCalledWith('ev-1', 'mod-1')
    })
  })

  it('displays 409 EVENT_REQUIRES_MODALITY error when coach tries to open event without modalities', async () => {
    vi.spyOn(clubApi, 'getEvent').mockResolvedValue({
      ...sampleDetail,
      estat: 'esborrany',
      modalities: [],
      registrations_count: 0,
    })
    vi.spyOn(clubApi, 'updateEvent').mockRejectedValue({
      response: { status: 400, data: { error: { code: 'EVENT_REQUIRES_MODALITY' } } },
    })

    useAuthStore.setState({
      user: {
        id: 'u-coach',
        email: 'coach@test.cat',
        nom: 'Marta',
        cognoms: 'Puig',
        role: 'coach',
        is_tenant_admin: false,
        idioma: 'ca',
        must_change_password: false,
        tenant: null,
      },
      isInitialized: true,
    })

    const user = userEvent.setup()
    render(
      <MemoryRouter initialEntries={['/club/ev-1/edit']}>
        <Routes>
          <Route path="/club/:eventId/edit" element={<ClubEventEditorView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByDisplayValue('Sortida matinal Serra de Busa')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Obrir inscripcions/i }))
    expect(
      await screen.findByText(/Cal tenir almenys 1 modalitat abans d'obrir l'esdeveniment/i),
    ).toBeInTheDocument()
  })
})
