import { apiClient } from '../../api/client'
import type { components } from './types'

export type TenantPublicBranding = components['schemas']['TenantPublicBranding']
export type TenantSummary = components['schemas']['TenantSummary']
export type TenantListResponse = components['schemas']['TenantListResponse']
export type CreateTenantRequest = components['schemas']['CreateTenantRequest']
export type CreateTenantResponse = components['schemas']['CreateTenantResponse']
export type UpdateTenantBasicRequest = components['schemas']['UpdateTenantBasicRequest']
export type UpdateTenantBrandingRequest = components['schemas']['UpdateTenantBrandingRequest']
export type TenantCoach = components['schemas']['TenantCoach']
export type TenantCoachListResponse = components['schemas']['TenantCoachListResponse']
export type CreateTenantCoachRequest = components['schemas']['CreateTenantCoachRequest']
export type UpdateTenantCoachRequest = components['schemas']['UpdateTenantCoachRequest']
export type Language = components['schemas']['Language']

export interface ListQueryParams {
  search?: string
  actiu?: boolean
  page?: number
  page_size?: 10 | 20 | 50
}

export const tenantsApi = {
  async getPublicBranding(nomWeb: string): Promise<TenantPublicBranding> {
    const { data } = await apiClient.get<TenantPublicBranding>(
      `/public/tenants/${encodeURIComponent(nomWeb)}/branding`,
    )
    return data
  },

  async listPlatformTenants(params: ListQueryParams): Promise<TenantListResponse> {
    const { data } = await apiClient.get<TenantListResponse>('/platform/tenants', { params })
    return data
  },

  async createPlatformTenant(payload: CreateTenantRequest): Promise<CreateTenantResponse> {
    const { data } = await apiClient.post<CreateTenantResponse>('/platform/tenants', payload)
    return data
  },

  async updatePlatformTenantBasic(
    tenantId: string,
    payload: UpdateTenantBasicRequest,
  ): Promise<TenantSummary> {
    const { data } = await apiClient.patch<TenantSummary>(`/platform/tenants/${tenantId}`, payload)
    return data
  },

  async updatePlatformTenantStatus(
    tenantId: string,
    actiu: boolean,
    confirm?: boolean,
  ): Promise<TenantSummary> {
    const { data } = await apiClient.patch<TenantSummary>(`/platform/tenants/${tenantId}/status`, {
      actiu,
      confirm,
    })
    return data
  },

  async getMyBranding(): Promise<TenantPublicBranding> {
    const { data } = await apiClient.get<TenantPublicBranding>('/tenant/branding')
    return data
  },

  async updateMyBranding(payload: UpdateTenantBrandingRequest): Promise<TenantPublicBranding> {
    const { data } = await apiClient.put<TenantPublicBranding>('/tenant/branding', payload)
    return data
  },

  async uploadMyLogo(file: File): Promise<{ logo_url: string }> {
    const formData = new FormData()
    formData.append('file', file)
    const { data } = await apiClient.post<{ logo_url: string }>('/tenant/branding/logo', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    return data
  },

  async listCoaches(params: ListQueryParams): Promise<TenantCoachListResponse> {
    const { data } = await apiClient.get<TenantCoachListResponse>('/tenant/coaches', { params })
    return data
  },

  async createCoach(payload: CreateTenantCoachRequest): Promise<TenantCoach> {
    const { data } = await apiClient.post<TenantCoach>('/tenant/coaches', payload)
    return data
  },

  async updateCoach(coachId: string, payload: UpdateTenantCoachRequest): Promise<TenantCoach> {
    const { data } = await apiClient.patch<TenantCoach>(`/tenant/coaches/${coachId}`, payload)
    return data
  },

  async updateCoachStatus(
    coachId: string,
    actiu: boolean,
    confirm?: boolean,
  ): Promise<TenantCoach> {
    const { data } = await apiClient.patch<TenantCoach>(`/tenant/coaches/${coachId}/status`, {
      actiu,
      confirm,
    })
    return data
  },
}
