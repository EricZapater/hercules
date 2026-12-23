import { beforeEach, describe, expect, it, vi } from 'vitest'

import { athletesApi } from './api'
import { useAthletesStore } from './store'

vi.mock('./api', () => ({
  athletesApi: {
    listAthletes: vi.fn(),
  },
}))

describe('useAthletesStore', () => {
  beforeEach(() => {
    vi.clearAllMocks()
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
  })

  it('fetches athletes with mapped filters and updates state', async () => {
    vi.mocked(athletesApi.listAthletes).mockResolvedValue({
      items: [
        {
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
          actiu: true,
          pausat_facturacio: false,
          created_at: new Date().toISOString(),
        },
      ],
      total: 1,
      page: 1,
      page_size: 10,
    })

    useAthletesStore.getState().setSearch('laia')
    useAthletesStore.getState().setCoachFilter('c1')
    await useAthletesStore.getState().fetchAthletes()

    expect(athletesApi.listAthletes).toHaveBeenCalledWith({
      search: 'laia',
      actiu: true,
      coach_id: 'c1',
      page: 1,
      page_size: 10,
    })
    expect(useAthletesStore.getState().items).toHaveLength(1)
    expect(useAthletesStore.getState().total).toBe(1)
  })

  it('sets error flag when API fails', async () => {
    vi.mocked(athletesApi.listAthletes).mockRejectedValue(new Error('500'))
    await useAthletesStore.getState().fetchAthletes()
    expect(useAthletesStore.getState().error).toBe(true)
    expect(useAthletesStore.getState().loading).toBe(false)
  })
})
