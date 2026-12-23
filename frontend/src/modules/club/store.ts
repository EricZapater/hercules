import { create } from 'zustand'

import { registerStoreReset } from '../../store/resetRegistry'

import {
  clubApi,
  type ClubEventDetail,
  type ClubEventSummary,
  type ClubModalityGpxTrackResponse,
  type ClubRegistrationListResponse,
  type ListClubEventsParams,
} from './api'

interface ClubState {
  events: ClubEventSummary[]
  total: number
  page: number
  pageSize: 10 | 20 | 50
  loadingList: boolean
  listError: string | null
  filters: ListClubEventsParams

  currentEvent: ClubEventDetail | null
  loadingDetail: boolean
  detailError: string | null
  detailNotFound: boolean

  registrations: ClubRegistrationListResponse | null
  loadingRegistrations: boolean

  tracksByModality: Record<string, ClubModalityGpxTrackResponse>

  setFilters: (patch: Partial<ListClubEventsParams>) => void
  fetchEvents: (override?: Partial<ListClubEventsParams>) => Promise<void>
  fetchEventDetail: (eventId: string) => Promise<void>
  fetchRegistrations: (eventId: string, modalityId?: string) => Promise<void>
  fetchModalityTrack: (
    eventId: string,
    modalityId: string,
  ) => Promise<ClubModalityGpxTrackResponse | null>
  setCurrentEvent: (event: ClubEventDetail | null) => void
  resetDetail: () => void
}

function extractApiErrorCode(err: unknown): string {
  if (typeof err === 'object' && err !== null && 'response' in err) {
    const resp = (err as { response?: { data?: { error?: { code?: string } } } }).response
    return resp?.data?.error?.code ?? 'GENERIC'
  }
  return 'GENERIC'
}

export { extractApiErrorCode }

export const useClubStore = create<ClubState>((set, get) => ({
  events: [],
  total: 0,
  page: 1,
  pageSize: 20,
  loadingList: false,
  listError: null,
  filters: {
    search: '',
    tipus: '',
    estat: '',
    esport: '',
    scope: 'propers',
    page: 1,
    page_size: 20,
  },

  currentEvent: null,
  loadingDetail: false,
  detailError: null,
  detailNotFound: false,

  registrations: null,
  loadingRegistrations: false,

  tracksByModality: {},

  setFilters: (patch) => {
    set((state) => ({
      filters: {
        ...state.filters,
        ...patch,
      },
    }))
  },

  fetchEvents: async (override) => {
    const nextFilters = { ...get().filters, ...override }
    set({ loadingList: true, listError: null, filters: nextFilters })
    try {
      const res = await clubApi.listEvents(nextFilters)
      set({
        events: res.items,
        total: res.total,
        page: res.page,
        pageSize: res.page_size,
        loadingList: false,
      })
    } catch (err) {
      set({ loadingList: false, listError: extractApiErrorCode(err) })
    }
  },

  fetchEventDetail: async (eventId) => {
    set({ loadingDetail: true, detailError: null, detailNotFound: false })
    try {
      const detail = await clubApi.getEvent(eventId)
      set({ currentEvent: detail, loadingDetail: false, detailNotFound: false })
    } catch (err) {
      const status = (err as { response?: { status?: number } })?.response?.status
      set({
        currentEvent: null,
        loadingDetail: false,
        detailNotFound: status === 404,
        detailError: extractApiErrorCode(err),
      })
    }
  },

  fetchRegistrations: async (eventId, modalityId) => {
    set({ loadingRegistrations: true })
    try {
      const res = await clubApi.listRegistrations(eventId, modalityId)
      set({ registrations: res, loadingRegistrations: false })
    } catch {
      set({ loadingRegistrations: false })
    }
  },

  fetchModalityTrack: async (eventId, modalityId) => {
    const existing = get().tracksByModality[modalityId]
    if (existing) return existing
    try {
      const track = await clubApi.getModalityGpxTrack(eventId, modalityId)
      set((state) => ({
        tracksByModality: {
          ...state.tracksByModality,
          [modalityId]: track,
        },
      }))
      return track
    } catch {
      return null
    }
  },

  setCurrentEvent: (event) => set({ currentEvent: event }),

  resetDetail: () =>
    set({
      currentEvent: null,
      detailError: null,
      detailNotFound: false,
      registrations: null,
      tracksByModality: {},
    }),
}))

registerStoreReset(() => useClubStore.setState(useClubStore.getInitialState(), true))
