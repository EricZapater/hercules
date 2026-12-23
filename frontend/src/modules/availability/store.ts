import { create } from 'zustand'

import { registerStoreReset } from '../../store/resetRegistry'

import {
  availabilityApi,
  type AthleteWeek,
  type MatrixAthleteStatus,
  type MatrixListParams,
  type MatrixRow,
  type MyWeekSummary,
  type Week,
  type WeekListParams,
  type WeekStatus,
  type WeekTemplate,
} from './api'

interface AvailabilityState {
  // Coach weeks
  weeks: Week[]
  weeksTotal: number
  weeksPage: number
  weeksPageSize: 10 | 20 | 50
  weeksStatusFilter: '' | WeekStatus
  weeksLoading: boolean
  weeksError: boolean

  // Coach matrix
  matrixWeek: Week | null
  matrixItems: MatrixRow[]
  matrixTotal: number
  matrixPage: number
  matrixPageSize: 10 | 20 | 50
  matrixActiu: 'active' | 'inactive'
  matrixEstat: '' | MatrixAthleteStatus
  matrixAbsent: 'all' | 'only' | 'exclude'
  matrixCoachId: string
  matrixLoading: boolean
  matrixError: boolean

  // Athlete calendar & templates
  myWeeks: MyWeekSummary[]
  selectedWeekId: string
  currentMyWeek: AthleteWeek | null
  templates: WeekTemplate[]
  myLoading: boolean
  myError: boolean

  // Actions
  fetchWeeks: (override?: Partial<WeekListParams>) => Promise<void>
  setWeeksPage: (page: number) => void
  setWeeksPageSize: (pageSize: 10 | 20 | 50) => void
  setWeeksStatusFilter: (status: '' | WeekStatus) => void

  fetchMatrix: (weekId: string, override?: Partial<MatrixListParams>) => Promise<void>
  setMatrixPage: (page: number) => void
  setMatrixPageSize: (pageSize: 10 | 20 | 50) => void
  setMatrixActiu: (value: 'active' | 'inactive') => void
  setMatrixEstat: (value: '' | MatrixAthleteStatus) => void
  setMatrixAbsent: (value: 'all' | 'only' | 'exclude') => void
  setMatrixCoachId: (coachId: string) => void
  clearMatrixFilters: () => void
  replaceMatrixRow: (row: MatrixRow) => void

  fetchMyWeeks: () => Promise<MyWeekSummary[]>
  setSelectedWeekId: (weekId: string) => void
  fetchMyWeek: (weekId: string) => Promise<void>
  setCurrentMyWeek: (week: AthleteWeek | null) => void
  fetchTemplates: () => Promise<void>
}

export const useAvailabilityStore = create<AvailabilityState>((set, get) => ({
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

  fetchWeeks: async (override) => {
    const state = get()
    const params: WeekListParams = {
      estat: state.weeksStatusFilter || undefined,
      page: state.weeksPage,
      page_size: state.weeksPageSize,
      ...override,
    }
    set({ weeksLoading: true, weeksError: false })
    try {
      const res = await availabilityApi.listWeeks(params)
      set({ weeks: res.items, weeksTotal: res.total, weeksLoading: false })
    } catch {
      set({ weeksLoading: false, weeksError: true })
    }
  },

  setWeeksPage: (weeksPage) => set({ weeksPage }),
  setWeeksPageSize: (weeksPageSize) => set({ weeksPageSize, weeksPage: 1 }),
  setWeeksStatusFilter: (weeksStatusFilter) => set({ weeksStatusFilter, weeksPage: 1 }),

  fetchMatrix: async (weekId, override) => {
    const state = get()
    const absent =
      state.matrixAbsent === 'all' ? undefined : state.matrixAbsent === 'only' ? true : false
    const params: MatrixListParams = {
      actiu: state.matrixActiu === 'active',
      estat_atleta: state.matrixEstat || undefined,
      absent,
      coach_id: state.matrixCoachId || undefined,
      page: state.matrixPage,
      page_size: state.matrixPageSize,
      ...override,
    }
    set({ matrixLoading: true, matrixError: false })
    try {
      const res = await availabilityApi.getWeekMatrix(weekId, params)
      set({
        matrixWeek: res.week,
        matrixItems: res.items,
        matrixTotal: res.total,
        matrixLoading: false,
      })
    } catch {
      set({ matrixLoading: false, matrixError: true })
    }
  },

  setMatrixPage: (matrixPage) => set({ matrixPage }),
  setMatrixPageSize: (matrixPageSize) => set({ matrixPageSize, matrixPage: 1 }),
  setMatrixActiu: (matrixActiu) => set({ matrixActiu, matrixPage: 1 }),
  setMatrixEstat: (matrixEstat) => set({ matrixEstat, matrixPage: 1 }),
  setMatrixAbsent: (matrixAbsent) => set({ matrixAbsent, matrixPage: 1 }),
  setMatrixCoachId: (matrixCoachId) => set({ matrixCoachId, matrixPage: 1 }),
  clearMatrixFilters: () =>
    set({
      matrixActiu: 'active',
      matrixEstat: '',
      matrixAbsent: 'all',
      matrixCoachId: '',
      matrixPage: 1,
    }),
  replaceMatrixRow: (row) =>
    set((state) => ({
      matrixItems: state.matrixItems.map((item) =>
        item.athlete_id === row.athlete_id ? row : item,
      ),
    })),

  fetchMyWeeks: async () => {
    set({ myLoading: true, myError: false })
    try {
      const res = await availabilityApi.listMyWeeks()
      set({ myWeeks: res.items, myLoading: false })
      return res.items
    } catch {
      set({ myLoading: false, myError: true })
      return []
    }
  },

  setSelectedWeekId: (selectedWeekId) => set({ selectedWeekId }),

  fetchMyWeek: async (weekId) => {
    set({ myLoading: true, myError: false })
    try {
      const week = await availabilityApi.getMyWeek(weekId)
      set({ currentMyWeek: week, myLoading: false })
    } catch {
      set({ myLoading: false, myError: true })
    }
  },

  setCurrentMyWeek: (currentMyWeek) => set({ currentMyWeek }),

  fetchTemplates: async () => {
    set({ myLoading: true, myError: false })
    try {
      const res = await availabilityApi.listMyTemplates()
      set({ templates: res.items, myLoading: false })
    } catch {
      set({ myLoading: false, myError: true })
    }
  },
}))

registerStoreReset(() =>
  useAvailabilityStore.setState(useAvailabilityStore.getInitialState(), true),
)
