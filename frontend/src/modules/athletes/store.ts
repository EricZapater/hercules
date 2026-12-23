import { create } from 'zustand'

import { registerStoreReset } from '../../store/resetRegistry'

import { athletesApi, type AthletesListParams, type AthleteSummary } from './api'

interface AthletesState {
  items: AthleteSummary[]
  total: number
  loading: boolean
  error: boolean
  search: string
  statusFilter: 'all' | 'active' | 'inactive'
  coachFilter: string
  page: number
  pageSize: 10 | 20 | 50
  fetchAthletes: (override?: Partial<AthletesListParams>) => Promise<void>
  setSearch: (search: string) => void
  setStatusFilter: (statusFilter: 'all' | 'active' | 'inactive') => void
  setCoachFilter: (coachFilter: string) => void
  setPage: (page: number) => void
  setPageSize: (pageSize: 10 | 20 | 50) => void
  clearFilters: () => void
}

export const useAthletesStore = create<AthletesState>((set, get) => ({
  items: [],
  total: 0,
  loading: false,
  error: false,
  search: '',
  statusFilter: 'active',
  coachFilter: '',
  page: 1,
  pageSize: 10,

  fetchAthletes: async (override) => {
    const state = get()
    const actiu =
      state.statusFilter === 'all' ? undefined : state.statusFilter === 'active' ? true : false
    const params: AthletesListParams = {
      search: state.search.trim() || undefined,
      actiu,
      coach_id: state.coachFilter || undefined,
      page: state.page,
      page_size: state.pageSize,
      ...override,
    }
    set({ loading: true, error: false })
    try {
      const res = await athletesApi.listAthletes(params)
      set({ items: res.items, total: res.total, loading: false })
    } catch {
      set({ loading: false, error: true })
    }
  },

  setSearch: (search) => set({ search, page: 1 }),
  setStatusFilter: (statusFilter) => set({ statusFilter, page: 1 }),
  setCoachFilter: (coachFilter) => set({ coachFilter, page: 1 }),
  setPage: (page) => set({ page }),
  setPageSize: (pageSize) => set({ pageSize, page: 1 }),
  clearFilters: () => set({ search: '', statusFilter: 'all', coachFilter: '', page: 1 }),
}))

registerStoreReset(() => useAthletesStore.setState(useAthletesStore.getInitialState(), true))
