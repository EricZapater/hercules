import { create } from 'zustand'

import { registerStoreReset } from '../../store/resetRegistry'

import {
  formsApi,
  type FormCoachOption,
  type FormDetail,
  type FormResponseStatus,
  type FormResponseSummary,
  type FormSummary,
  type ListFormResponsesParams,
  type ListFormsParams,
} from './api'

interface FormsState {
  items: FormSummary[]
  total: number
  page: number
  pageSize: 10 | 20 | 50
  search: string
  actiuFilter: 'all' | 'active' | 'inactive'
  loading: boolean
  error: string | null

  currentForm: FormDetail | null
  coaches: FormCoachOption[]

  responses: FormResponseSummary[]
  responsesTotal: number
  responsesPage: number
  responsesPageSize: 10 | 20 | 50
  responsesSearch: string
  responsesEstat: FormResponseStatus | ''
  responsesCoachId: string
  responsesLoading: boolean
  responsesError: string | null

  setSearch: (search: string) => void
  setActiuFilter: (filter: 'all' | 'active' | 'inactive') => void
  setPage: (page: number) => void
  setPageSize: (pageSize: 10 | 20 | 50) => void
  fetchForms: () => Promise<void>
  cloneForm: (formId: string) => Promise<FormDetail>
  toggleFormStatus: (formId: string, actiu: boolean) => Promise<FormSummary>
  deleteForm: (formId: string) => Promise<void>

  fetchFormDetail: (formId: string) => Promise<FormDetail>
  fetchCoaches: () => Promise<FormCoachOption[]>

  setResponsesSearch: (search: string) => void
  setResponsesEstat: (estat: FormResponseStatus | '') => void
  setResponsesCoachId: (coachId: string) => void
  setResponsesPage: (page: number) => void
  setResponsesPageSize: (pageSize: 10 | 20 | 50) => void
  fetchResponses: (formId: string) => Promise<void>
}

export const useFormsStore = create<FormsState>((set, get) => ({
  items: [],
  total: 0,
  page: 1,
  pageSize: 20,
  search: '',
  actiuFilter: 'all',
  loading: false,
  error: null,

  currentForm: null,
  coaches: [],

  responses: [],
  responsesTotal: 0,
  responsesPage: 1,
  responsesPageSize: 20,
  responsesSearch: '',
  responsesEstat: '',
  responsesCoachId: '',
  responsesLoading: false,
  responsesError: null,

  setSearch: (search) => set({ search, page: 1 }),
  setActiuFilter: (actiuFilter) => set({ actiuFilter, page: 1 }),
  setPage: (page) => set({ page }),
  setPageSize: (pageSize) => set({ pageSize, page: 1 }),

  fetchForms: async () => {
    const { search, actiuFilter, page, pageSize } = get()
    set({ loading: true, error: null })
    try {
      const params: ListFormsParams = { search, page, page_size: pageSize }
      if (actiuFilter === 'active') params.actiu = true
      if (actiuFilter === 'inactive') params.actiu = false
      const res = await formsApi.list(params)
      set({ items: res.items, total: res.total, page: res.page, pageSize: res.page_size })
    } catch {
      set({ error: 'loadError' })
    } finally {
      set({ loading: false })
    }
  },

  cloneForm: async (formId) => {
    const cloned = await formsApi.clone(formId)
    await get().fetchForms()
    return cloned
  },

  toggleFormStatus: async (formId, actiu) => {
    const updated = await formsApi.updateStatus(formId, actiu)
    await get().fetchForms()
    return updated
  },

  deleteForm: async (formId) => {
    await formsApi.remove(formId)
    await get().fetchForms()
  },

  fetchFormDetail: async (formId) => {
    const detail = await formsApi.getById(formId)
    set({ currentForm: detail })
    return detail
  },

  fetchCoaches: async () => {
    const coaches = await formsApi.listAssignableCoaches()
    set({ coaches })
    return coaches
  },

  setResponsesSearch: (responsesSearch) => set({ responsesSearch, responsesPage: 1 }),
  setResponsesEstat: (responsesEstat) => set({ responsesEstat, responsesPage: 1 }),
  setResponsesCoachId: (responsesCoachId) => set({ responsesCoachId, responsesPage: 1 }),
  setResponsesPage: (responsesPage) => set({ responsesPage }),
  setResponsesPageSize: (responsesPageSize) => set({ responsesPageSize, responsesPage: 1 }),

  fetchResponses: async (formId) => {
    const { responsesSearch, responsesEstat, responsesCoachId, responsesPage, responsesPageSize } =
      get()
    set({ responsesLoading: true, responsesError: null })
    try {
      const params: ListFormResponsesParams = {
        search: responsesSearch,
        estat: responsesEstat,
        assigned_coach_id: responsesCoachId || undefined,
        page: responsesPage,
        page_size: responsesPageSize,
      }
      const res = await formsApi.listResponses(formId, params)
      set({
        responses: res.items,
        responsesTotal: res.total,
        responsesPage: res.page,
        responsesPageSize: res.page_size,
      })
    } catch {
      set({ responsesError: 'loadError' })
    } finally {
      set({ responsesLoading: false })
    }
  },
}))

registerStoreReset(() => useFormsStore.setState(useFormsStore.getInitialState(), true))
