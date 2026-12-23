import axios from 'axios'

import { apiClient } from '../../api/client'
import type { components } from './types'

export type AcademyCategory = components['schemas']['AcademyCategory']
export type AcademyCoachItem = components['schemas']['AcademyCoachItem']
export type LessonVideo = components['schemas']['LessonVideo']
export type LessonVideoSource = components['schemas']['LessonVideoSource']
export type LessonImage = components['schemas']['LessonImage']
export type LessonDocument = components['schemas']['LessonDocument']
export type LessonChecklistItem = components['schemas']['LessonChecklistItem']
export type ChecklistItemInput = components['schemas']['ChecklistItemInput']
export type LessonProgressCounters = components['schemas']['LessonProgressCounters']
export type ManageLessonSummary = components['schemas']['ManageLessonSummary']
export type ManageLessonListResponse = components['schemas']['ManageLessonListResponse']
export type ManageLessonDetail = components['schemas']['ManageLessonDetail']
export type CreateLessonRequest = components['schemas']['CreateLessonRequest']
export type UpdateLessonRequest = components['schemas']['UpdateLessonRequest']
export type PresignLessonVideoRequest = components['schemas']['PresignLessonVideoRequest']
export type PresignLessonVideoResponse = components['schemas']['PresignLessonVideoResponse']
export type ProgressScope = components['schemas']['ProgressScope']
export type CoachProgressFilterStatus = components['schemas']['CoachProgressFilterStatus']
export type LessonProgressReportItem = components['schemas']['LessonProgressReportItem']
export type LessonProgressReportResponse = components['schemas']['LessonProgressReportResponse']
export type AthleteProgressStatus = components['schemas']['AthleteProgressStatus']
export type AthleteCatalogSummary = components['schemas']['AthleteCatalogSummary']
export type AthleteCatalogItem = components['schemas']['AthleteCatalogItem']
export type AthleteCatalogResponse = components['schemas']['AthleteCatalogResponse']
export type AthleteChecklistItem = components['schemas']['AthleteChecklistItem']
export type AthleteLessonProgressState = components['schemas']['AthleteLessonProgressState']
export type AthleteLessonDetail = components['schemas']['AthleteLessonDetail']
export type AthleteChecklistToggleResponse = components['schemas']['AthleteChecklistToggleResponse']

export interface ListManageLessonsParams {
  search?: string
  categoria_id?: string
  tag?: string
  publicada?: boolean
  sort?: 'ordre' | 'updated_at'
  page?: number
  page_size?: 10 | 20 | 50
}

export interface LessonProgressParams {
  search?: string
  estat?: CoachProgressFilterStatus | ''
  coach_id?: string
  page?: number
  page_size?: 10 | 20 | 50
}

export interface AthleteCatalogParams {
  search?: string
  categoria_id?: string
  tag?: string
  estat?: AthleteProgressStatus | ''
  page?: number
  page_size?: 10 | 20 | 50
}

export const academyApi = {
  // Categories
  async listCategories(): Promise<AcademyCategory[]> {
    const { data } = await apiClient.get<{ items: AcademyCategory[] }>('/academy/categories')
    return data.items
  },

  async createCategory(payload: { nom: string; ordre?: number }): Promise<AcademyCategory> {
    const { data } = await apiClient.post<AcademyCategory>('/academy/categories', payload)
    return data
  },

  async updateCategory(
    categoryId: string,
    payload: { nom: string; ordre?: number },
  ): Promise<AcademyCategory> {
    const { data } = await apiClient.put<AcademyCategory>(
      `/academy/categories/${categoryId}`,
      payload,
    )
    return data
  },

  async reorderCategories(categoryIds: string[]): Promise<AcademyCategory[]> {
    const { data } = await apiClient.patch<{ items: AcademyCategory[] }>(
      '/academy/categories/reorder',
      { category_ids: categoryIds },
    )
    return data.items
  },

  async deleteCategory(categoryId: string): Promise<void> {
    await apiClient.delete(`/academy/categories/${categoryId}`)
  },

  // Coaches (admin only) & Tags
  async listFilterCoaches(): Promise<AcademyCoachItem[]> {
    const { data } = await apiClient.get<{ items: AcademyCoachItem[] }>('/academy/coaches')
    return data.items
  },

  async listTags(): Promise<string[]> {
    const { data } = await apiClient.get<{ items: string[] }>('/academy/tags')
    return data.items
  },

  // Lessons (coach)
  async listManageLessons(params: ListManageLessonsParams = {}): Promise<ManageLessonListResponse> {
    const query: Record<string, string | number | boolean> = {}
    if (params.search?.trim()) query.search = params.search.trim()
    if (params.categoria_id) query.categoria_id = params.categoria_id
    if (params.tag) query.tag = params.tag
    if (params.publicada !== undefined) query.publicada = params.publicada
    if (params.sort) query.sort = params.sort
    if (params.page) query.page = params.page
    if (params.page_size) query.page_size = params.page_size
    const { data } = await apiClient.get<ManageLessonListResponse>('/academy/lessons', {
      params: query,
    })
    return data
  },

  async getManageLesson(lessonId: string): Promise<ManageLessonDetail> {
    const { data } = await apiClient.get<ManageLessonDetail>(`/academy/lessons/${lessonId}`)
    return data
  },

  async createLesson(payload: CreateLessonRequest): Promise<ManageLessonDetail> {
    const { data } = await apiClient.post<ManageLessonDetail>('/academy/lessons', payload)
    return data
  },

  async updateLesson(lessonId: string, payload: UpdateLessonRequest): Promise<ManageLessonDetail> {
    const { data } = await apiClient.put<ManageLessonDetail>(
      `/academy/lessons/${lessonId}`,
      payload,
    )
    return data
  },

  async updateLessonPublish(lessonId: string, publicada: boolean): Promise<ManageLessonSummary> {
    const { data } = await apiClient.patch<ManageLessonSummary>(
      `/academy/lessons/${lessonId}/publish`,
      { publicada },
    )
    return data
  },

  async reorderLessons(lessonIds: string[]): Promise<number> {
    const { data } = await apiClient.patch<{ updated: number }>('/academy/lessons/reorder', {
      lesson_ids: lessonIds,
    })
    return data.updated
  },

  async deleteLesson(lessonId: string): Promise<void> {
    await apiClient.delete(`/academy/lessons/${lessonId}`, { params: { confirm: true } })
  },

  // Media: Cover
  async uploadCover(lessonId: string, file: File): Promise<string> {
    const form = new FormData()
    form.append('file', file)
    const { data } = await apiClient.post<{ portada_url: string }>(
      `/academy/lessons/${lessonId}/cover`,
      form,
    )
    return data.portada_url
  },

  async deleteCover(lessonId: string): Promise<void> {
    await apiClient.delete(`/academy/lessons/${lessonId}/cover`)
  },

  // Media: Images
  async uploadImage(lessonId: string, file: File, peu?: string): Promise<LessonImage> {
    const form = new FormData()
    form.append('file', file)
    if (peu !== undefined) form.append('peu', peu)
    const { data } = await apiClient.post<LessonImage>(`/academy/lessons/${lessonId}/images`, form)
    return data
  },

  async updateImage(lessonId: string, imageId: string, peu: string | null): Promise<LessonImage> {
    const { data } = await apiClient.patch<LessonImage>(
      `/academy/lessons/${lessonId}/images/${imageId}`,
      { peu },
    )
    return data
  },

  async reorderImages(lessonId: string, imageIds: string[]): Promise<LessonImage[]> {
    const { data } = await apiClient.patch<{ items: LessonImage[] }>(
      `/academy/lessons/${lessonId}/images/reorder`,
      { image_ids: imageIds },
    )
    return data.items
  },

  async deleteImage(lessonId: string, imageId: string): Promise<void> {
    await apiClient.delete(`/academy/lessons/${lessonId}/images/${imageId}`)
  },

  // Media: Documents
  async uploadDocument(lessonId: string, file: File): Promise<LessonDocument> {
    const form = new FormData()
    form.append('file', file)
    const { data } = await apiClient.post<LessonDocument>(
      `/academy/lessons/${lessonId}/documents`,
      form,
    )
    return data
  },

  async reorderDocuments(lessonId: string, documentIds: string[]): Promise<LessonDocument[]> {
    const { data } = await apiClient.patch<{ items: LessonDocument[] }>(
      `/academy/lessons/${lessonId}/documents/reorder`,
      { document_ids: documentIds },
    )
    return data.items
  },

  async deleteDocument(lessonId: string, documentId: string): Promise<void> {
    await apiClient.delete(`/academy/lessons/${lessonId}/documents/${documentId}`)
  },

  // Media: Videos
  async addExternalVideo(
    lessonId: string,
    payload: { titol: string; url: string },
  ): Promise<LessonVideo> {
    const { data } = await apiClient.post<LessonVideo>(
      `/academy/lessons/${lessonId}/videos/external`,
      payload,
    )
    return data
  },

  async presignVideoUpload(
    lessonId: string,
    payload: PresignLessonVideoRequest,
  ): Promise<PresignLessonVideoResponse> {
    const { data } = await apiClient.post<PresignLessonVideoResponse>(
      `/academy/lessons/${lessonId}/videos/presign`,
      payload,
    )
    return data
  },

  async uploadPresignedVideo(
    presign: PresignLessonVideoResponse,
    file: File,
    onProgress?: (percent: number) => void,
  ): Promise<void> {
    const config = {
      headers: presign.headers,
      onUploadProgress: (evt: { loaded: number; total?: number }) => {
        if (onProgress && evt.total && evt.total > 0) {
          onProgress(Math.round((evt.loaded * 100) / evt.total))
        }
      },
    }
    if (presign.mode === 'r2') {
      await axios.put(presign.upload_url, file, config)
    } else {
      const localPath = presign.upload_url.replace(/^\/api/, '')
      await apiClient.put(localPath, file, config)
    }
  },

  async confirmVideoUpload(
    lessonId: string,
    payload: { upload_token: string; titol?: string },
  ): Promise<LessonVideo> {
    const { data } = await apiClient.post<LessonVideo>(
      `/academy/lessons/${lessonId}/videos/confirm`,
      payload,
    )
    return data
  },

  async updateVideo(
    lessonId: string,
    videoId: string,
    payload: { titol: string; url?: string },
  ): Promise<LessonVideo> {
    const { data } = await apiClient.patch<LessonVideo>(
      `/academy/lessons/${lessonId}/videos/${videoId}`,
      payload,
    )
    return data
  },

  async reorderVideos(lessonId: string, videoIds: string[]): Promise<LessonVideo[]> {
    const { data } = await apiClient.patch<{ items: LessonVideo[] }>(
      `/academy/lessons/${lessonId}/videos/reorder`,
      { video_ids: videoIds },
    )
    return data.items
  },

  async deleteVideo(lessonId: string, videoId: string): Promise<void> {
    await apiClient.delete(`/academy/lessons/${lessonId}/videos/${videoId}`)
  },

  // Coach Progress
  async getLessonProgress(
    lessonId: string,
    params: LessonProgressParams = {},
  ): Promise<LessonProgressReportResponse> {
    const query: Record<string, string | number> = {}
    if (params.search?.trim()) query.search = params.search.trim()
    if (params.estat) query.estat = params.estat
    if (params.coach_id) query.coach_id = params.coach_id
    if (params.page) query.page = params.page
    if (params.page_size) query.page_size = params.page_size
    const { data } = await apiClient.get<LessonProgressReportResponse>(
      `/academy/lessons/${lessonId}/progress`,
      { params: query },
    )
    return data
  },

  // Athlete Catalog & Progress
  async listAthleteCatalog(params: AthleteCatalogParams = {}): Promise<AthleteCatalogResponse> {
    const query: Record<string, string | number> = {}
    if (params.search?.trim()) query.search = params.search.trim()
    if (params.categoria_id) query.categoria_id = params.categoria_id
    if (params.tag) query.tag = params.tag
    if (params.estat) query.estat = params.estat
    if (params.page) query.page = params.page
    if (params.page_size) query.page_size = params.page_size
    const { data } = await apiClient.get<AthleteCatalogResponse>('/academy/catalog', {
      params: query,
    })
    return data
  },

  async getAthleteLessonDetail(lessonId: string): Promise<AthleteLessonDetail> {
    const { data } = await apiClient.get<AthleteLessonDetail>(`/academy/catalog/${lessonId}`)
    return data
  },

  async setAthleteLessonCompletion(
    lessonId: string,
    completed: boolean,
  ): Promise<AthleteLessonProgressState> {
    const { data } = await apiClient.put<AthleteLessonProgressState>(
      `/academy/catalog/${lessonId}/completion`,
      { completed },
    )
    return data
  },

  async setAthleteChecklistItem(
    lessonId: string,
    itemId: string,
    completed: boolean,
  ): Promise<AthleteChecklistToggleResponse> {
    const { data } = await apiClient.put<AthleteChecklistToggleResponse>(
      `/academy/catalog/${lessonId}/checklist/${itemId}`,
      { completed },
    )
    return data
  },
}
