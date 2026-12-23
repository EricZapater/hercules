import { apiClient } from '../../api/client'
import type { components } from './types'

export type AthleteSummary = components['schemas']['AthleteSummary']
export type AthleteListResponse = components['schemas']['AthleteListResponse']
export type AthleteDetail = components['schemas']['AthleteDetail']
export type CreateAthleteRequest = components['schemas']['CreateAthleteRequest']
export type UpdateAthleteRequest = components['schemas']['UpdateAthleteRequest']
export type ReassignAthleteCoachRequest = components['schemas']['ReassignAthleteCoachRequest']
export type UpdateAthleteStatusRequest = components['schemas']['UpdateAthleteStatusRequest']
export type AthleteStatusHistoryItem = components['schemas']['AthleteStatusHistoryItem']
export type AthleteStatusHistoryResponse = components['schemas']['AthleteStatusHistoryResponse']
export type AthleteFiscalData = components['schemas']['AthleteFiscalData']
export type AthleteBilling = components['schemas']['AthleteBilling']
export type UpdateAthleteBillingRequest = components['schemas']['UpdateAthleteBillingRequest']
export type AthleteSelfBillingProfile = components['schemas']['AthleteSelfBillingProfile']
export type UpdateAthleteSelfFiscalRequest = components['schemas']['UpdateAthleteSelfFiscalRequest']
export type DeactivationReason = components['schemas']['DeactivationReason']
export type FiscalIdType = components['schemas']['FiscalIdType']
export type PaymentMethod = components['schemas']['PaymentMethod']
export type Language = components['schemas']['Language']

export interface AthletesListParams {
  search?: string
  actiu?: boolean
  coach_id?: string
  page?: number
  page_size?: 10 | 20 | 50
}

export const athletesApi = {
  async listAthletes(params: AthletesListParams): Promise<AthleteListResponse> {
    const { data } = await apiClient.get<AthleteListResponse>('/athletes', { params })
    return data
  },

  async createAthlete(payload: CreateAthleteRequest): Promise<AthleteDetail> {
    const { data } = await apiClient.post<AthleteDetail>('/athletes', payload)
    return data
  },

  async getAthlete(athleteId: string): Promise<AthleteDetail> {
    const { data } = await apiClient.get<AthleteDetail>(`/athletes/${athleteId}`)
    return data
  },

  async updateAthlete(athleteId: string, payload: UpdateAthleteRequest): Promise<AthleteDetail> {
    const { data } = await apiClient.patch<AthleteDetail>(`/athletes/${athleteId}`, payload)
    return data
  },

  async reassignCoach(
    athleteId: string,
    payload: ReassignAthleteCoachRequest,
  ): Promise<AthleteDetail> {
    const { data } = await apiClient.post<AthleteDetail>(
      `/athletes/${athleteId}/reassign-coach`,
      payload,
    )
    return data
  },

  async updateAthleteStatus(
    athleteId: string,
    payload: UpdateAthleteStatusRequest,
  ): Promise<AthleteDetail> {
    const { data } = await apiClient.patch<AthleteDetail>(`/athletes/${athleteId}/status`, payload)
    return data
  },

  async listStatusHistory(athleteId: string): Promise<AthleteStatusHistoryResponse> {
    const { data } = await apiClient.get<AthleteStatusHistoryResponse>(
      `/athletes/${athleteId}/status-history`,
    )
    return data
  },

  async getAthleteBilling(athleteId: string): Promise<AthleteBilling> {
    const { data } = await apiClient.get<AthleteBilling>(`/athletes/${athleteId}/billing`)
    return data
  },

  async updateAthleteBilling(
    athleteId: string,
    payload: UpdateAthleteBillingRequest,
  ): Promise<AthleteBilling> {
    const { data } = await apiClient.put<AthleteBilling>(`/athletes/${athleteId}/billing`, payload)
    return data
  },

  async getMyBillingProfile(): Promise<AthleteSelfBillingProfile> {
    const { data } = await apiClient.get<AthleteSelfBillingProfile>('/athletes/me/billing-profile')
    return data
  },

  async updateMyBillingProfile(
    payload: UpdateAthleteSelfFiscalRequest,
  ): Promise<AthleteSelfBillingProfile> {
    const { data } = await apiClient.put<AthleteSelfBillingProfile>(
      '/athletes/me/billing-profile',
      payload,
    )
    return data
  },
}
