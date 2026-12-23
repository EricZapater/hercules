import { apiClient } from '../../api/client'
import type { components } from './types'

export type ClubEventType = components['schemas']['ClubEventType']
export type ClubEventStatus = components['schemas']['ClubEventStatus']
export type ClubSport = components['schemas']['ClubSport']
export type ClubModalityLevel = components['schemas']['ClubModalityLevel']
export type ClubEventTimeScope = components['schemas']['ClubEventTimeScope']
export type ClubParticipantRole = components['schemas']['ClubParticipantRole']
export type ClubModalitySummary = components['schemas']['ClubModalitySummary']
export type ClubEventModality = components['schemas']['ClubEventModality']
export type MyClubRegistration = components['schemas']['MyClubRegistration']
export type ClubEventSummary = components['schemas']['ClubEventSummary']
export type ClubEventListResponse = components['schemas']['ClubEventListResponse']
export type ClubEventDetail = components['schemas']['ClubEventDetail']
export type CreateClubModalityRequest = components['schemas']['CreateClubModalityRequest']
export type UpdateClubModalityRequest = components['schemas']['UpdateClubModalityRequest']
export type CreateClubEventRequest = components['schemas']['CreateClubEventRequest']
export type UpdateClubEventRequest = components['schemas']['UpdateClubEventRequest']
export type UploadModalityGpxResponse = components['schemas']['UploadModalityGpxResponse']
export type GpxTrackPoint = components['schemas']['GpxTrackPoint']
export type GpxBounds = components['schemas']['GpxBounds']
export type GpxTrackSummary = components['schemas']['GpxTrackSummary']
export type ClubModalityGpxTrackResponse = components['schemas']['ClubModalityGpxTrackResponse']
export type ClubModalityRegistrationCount = components['schemas']['ClubModalityRegistrationCount']
export type ClubParticipant = components['schemas']['ClubParticipant']
export type ClubRegistrationListResponse = components['schemas']['ClubRegistrationListResponse']

export interface ListClubEventsParams {
  search?: string
  tipus?: ClubEventType | ''
  estat?: ClubEventStatus | ''
  esport?: ClubSport | ''
  scope?: ClubEventTimeScope
  page?: number
  page_size?: 10 | 20 | 50
}

export const clubApi = {
  async listEvents(params: ListClubEventsParams = {}): Promise<ClubEventListResponse> {
    const query: Record<string, string | number> = {}
    if (params.search?.trim()) query.search = params.search.trim()
    if (params.tipus) query.tipus = params.tipus
    if (params.estat) query.estat = params.estat
    if (params.esport) query.esport = params.esport
    if (params.scope) query.scope = params.scope
    if (params.page) query.page = params.page
    if (params.page_size) query.page_size = params.page_size
    const { data } = await apiClient.get<ClubEventListResponse>('/club/events', { params: query })
    return data
  },

  async createEvent(payload: CreateClubEventRequest): Promise<ClubEventDetail> {
    const { data } = await apiClient.post<ClubEventDetail>('/club/events', payload)
    return data
  },

  async getEvent(eventId: string): Promise<ClubEventDetail> {
    const { data } = await apiClient.get<ClubEventDetail>(`/club/events/${eventId}`)
    return data
  },

  async updateEvent(eventId: string, payload: UpdateClubEventRequest): Promise<ClubEventDetail> {
    const { data } = await apiClient.put<ClubEventDetail>(`/club/events/${eventId}`, payload)
    return data
  },

  async updateEventStatus(eventId: string, estat: ClubEventStatus): Promise<ClubEventDetail> {
    const { data } = await apiClient.patch<ClubEventDetail>(`/club/events/${eventId}/status`, {
      estat,
    })
    return data
  },

  async deleteEvent(eventId: string): Promise<void> {
    await apiClient.delete(`/club/events/${eventId}`, { params: { confirm: true } })
  },

  async uploadCover(eventId: string, file: File): Promise<{ portada_url: string }> {
    const form = new FormData()
    form.append('file', file)
    const { data } = await apiClient.post<{ portada_url: string }>(
      `/club/events/${eventId}/cover`,
      form,
    )
    return data
  },

  async deleteCover(eventId: string): Promise<void> {
    await apiClient.delete(`/club/events/${eventId}/cover`)
  },

  async createModality(
    eventId: string,
    payload: CreateClubModalityRequest,
  ): Promise<ClubEventModality> {
    const { data } = await apiClient.post<ClubEventModality>(
      `/club/events/${eventId}/modalities`,
      payload,
    )
    return data
  },

  async reorderModalities(eventId: string, modalityIds: string[]): Promise<ClubEventModality[]> {
    const { data } = await apiClient.patch<{ items: ClubEventModality[] }>(
      `/club/events/${eventId}/modalities/reorder`,
      { modality_ids: modalityIds },
    )
    return data.items
  },

  async updateModality(
    eventId: string,
    modalityId: string,
    payload: UpdateClubModalityRequest,
  ): Promise<ClubEventModality> {
    const { data } = await apiClient.put<ClubEventModality>(
      `/club/events/${eventId}/modalities/${modalityId}`,
      payload,
    )
    return data
  },

  async deleteModality(eventId: string, modalityId: string): Promise<void> {
    await apiClient.delete(`/club/events/${eventId}/modalities/${modalityId}`)
  },

  async uploadModalityGpx(
    eventId: string,
    modalityId: string,
    file: File,
  ): Promise<UploadModalityGpxResponse> {
    const form = new FormData()
    form.append('file', file)
    const { data } = await apiClient.post<UploadModalityGpxResponse>(
      `/club/events/${eventId}/modalities/${modalityId}/gpx`,
      form,
    )
    return data
  },

  async deleteModalityGpx(eventId: string, modalityId: string): Promise<void> {
    await apiClient.delete(`/club/events/${eventId}/modalities/${modalityId}/gpx`)
  },

  async getModalityGpxTrack(
    eventId: string,
    modalityId: string,
  ): Promise<ClubModalityGpxTrackResponse> {
    const { data } = await apiClient.get<ClubModalityGpxTrackResponse>(
      `/club/events/${eventId}/modalities/${modalityId}/gpx/track`,
    )
    return data
  },

  async downloadModalityGpx(eventId: string, modalityId: string): Promise<Blob> {
    const { data } = await apiClient.get<Blob>(
      `/club/events/${eventId}/modalities/${modalityId}/gpx`,
      { responseType: 'blob' },
    )
    return data
  },

  async listRegistrations(
    eventId: string,
    modalityId?: string,
  ): Promise<ClubRegistrationListResponse> {
    const params = modalityId ? { modality_id: modalityId } : undefined
    const { data } = await apiClient.get<ClubRegistrationListResponse>(
      `/club/events/${eventId}/registrations`,
      { params },
    )
    return data
  },

  async registerMe(eventId: string, modalityId: string): Promise<ClubParticipant> {
    const { data } = await apiClient.post<ClubParticipant>(
      `/club/events/${eventId}/registrations/me`,
      { modality_id: modalityId },
    )
    return data
  },

  async updateMyRegistration(eventId: string, modalityId: string): Promise<ClubParticipant> {
    const { data } = await apiClient.put<ClubParticipant>(
      `/club/events/${eventId}/registrations/me`,
      { modality_id: modalityId },
    )
    return data
  },

  async cancelMyRegistration(eventId: string): Promise<void> {
    await apiClient.delete(`/club/events/${eventId}/registrations/me`)
  },

  async coachUpdateRegistration(
    eventId: string,
    registrationId: string,
    modalityId: string,
  ): Promise<ClubParticipant> {
    const { data } = await apiClient.patch<ClubParticipant>(
      `/club/events/${eventId}/registrations/${registrationId}`,
      { modality_id: modalityId },
    )
    return data
  },

  async coachRemoveRegistration(eventId: string, registrationId: string): Promise<void> {
    await apiClient.delete(`/club/events/${eventId}/registrations/${registrationId}`)
  },
}
