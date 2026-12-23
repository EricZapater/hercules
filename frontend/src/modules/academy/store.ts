import { create } from 'zustand'

import { registerStoreReset } from '../../store/resetRegistry'

import {
  academyApi,
  type AcademyCategory,
  type AcademyCoachItem,
  type AthleteCatalogParams,
  type AthleteCatalogResponse,
  type AthleteLessonDetail,
  type LessonProgressParams,
  type LessonProgressReportResponse,
  type ListManageLessonsParams,
  type ManageLessonDetail,
  type ManageLessonListResponse,
} from './api'

interface AcademyState {
  categories: AcademyCategory[]
  tags: string[]
  coaches: AcademyCoachItem[]
  manageList: ManageLessonListResponse | null
  currentLesson: ManageLessonDetail | null
  progressReport: LessonProgressReportResponse | null
  catalog: AthleteCatalogResponse | null
  athleteLesson: AthleteLessonDetail | null
  loading: boolean
  error: string | null

  fetchCategories: () => Promise<void>
  fetchTags: () => Promise<void>
  fetchFilterCoaches: () => Promise<void>
  fetchManageLessons: (params?: ListManageLessonsParams) => Promise<void>
  fetchManageLesson: (lessonId: string) => Promise<ManageLessonDetail>
  fetchProgressReport: (lessonId: string, params?: LessonProgressParams) => Promise<void>
  fetchCatalog: (params?: AthleteCatalogParams) => Promise<void>
  fetchAthleteLesson: (lessonId: string) => Promise<AthleteLessonDetail>
  setCurrentLesson: (lesson: ManageLessonDetail | null) => void
  setAthleteLesson: (lesson: AthleteLessonDetail | null) => void
  clearError: () => void
}

export const useAcademyStore = create<AcademyState>((set) => ({
  categories: [],
  tags: [],
  coaches: [],
  manageList: null,
  currentLesson: null,
  progressReport: null,
  catalog: null,
  athleteLesson: null,
  loading: false,
  error: null,

  fetchCategories: async () => {
    const items = await academyApi.listCategories()
    set({ categories: items })
  },

  fetchTags: async () => {
    const items = await academyApi.listTags()
    set({ tags: items })
  },

  fetchFilterCoaches: async () => {
    const items = await academyApi.listFilterCoaches()
    set({ coaches: items })
  },

  fetchManageLessons: async (params = {}) => {
    set({ loading: true, error: null })
    try {
      const data = await academyApi.listManageLessons(params)
      set({ manageList: data, loading: false })
    } catch (err) {
      set({ error: err instanceof Error ? err.message : 'ERROR', loading: false })
      throw err
    }
  },

  fetchManageLesson: async (lessonId) => {
    set({ loading: true, error: null })
    try {
      const data = await academyApi.getManageLesson(lessonId)
      set({ currentLesson: data, loading: false })
      return data
    } catch (err) {
      set({ error: err instanceof Error ? err.message : 'ERROR', loading: false })
      throw err
    }
  },

  fetchProgressReport: async (lessonId, params = {}) => {
    set({ loading: true, error: null })
    try {
      const data = await academyApi.getLessonProgress(lessonId, params)
      set({ progressReport: data, loading: false })
    } catch (err) {
      set({ error: err instanceof Error ? err.message : 'ERROR', loading: false })
      throw err
    }
  },

  fetchCatalog: async (params = {}) => {
    set({ loading: true, error: null })
    try {
      const data = await academyApi.listAthleteCatalog(params)
      set({ catalog: data, loading: false })
    } catch (err) {
      set({ error: err instanceof Error ? err.message : 'ERROR', loading: false })
      throw err
    }
  },

  fetchAthleteLesson: async (lessonId) => {
    set({ loading: true, error: null })
    try {
      const data = await academyApi.getAthleteLessonDetail(lessonId)
      set({ athleteLesson: data, loading: false })
      return data
    } catch (err) {
      set({ error: err instanceof Error ? err.message : 'ERROR', loading: false })
      throw err
    }
  },

  setCurrentLesson: (lesson) => set({ currentLesson: lesson }),
  setAthleteLesson: (lesson) => set({ athleteLesson: lesson }),
  clearError: () => set({ error: null }),
}))

registerStoreReset(() => useAcademyStore.setState(useAcademyStore.getInitialState(), true))
