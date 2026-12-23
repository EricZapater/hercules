import { apiClient } from '../../api/client'
import type { components } from './types'

export type FormQuestionType = components['schemas']['FormQuestionType']
export type FormResponseStatus = components['schemas']['FormResponseStatus']
export type FormQuestion = components['schemas']['FormQuestion']
export type FormQuestionInput = components['schemas']['FormQuestionInput']
export type FormSummary = components['schemas']['FormSummary']
export type FormDetail = components['schemas']['FormDetail']
export type FormListResponse = components['schemas']['FormListResponse']
export type CreateFormRequest = components['schemas']['CreateFormRequest']
export type UpdateFormRequest = components['schemas']['UpdateFormRequest']
export type PublicFormResponse = components['schemas']['PublicFormResponse']
export type SubmitPublicFormRequest = components['schemas']['SubmitPublicFormRequest']
export type SubmitPublicFormResponse = components['schemas']['SubmitPublicFormResponse']
export type FormCoachOption = components['schemas']['FormCoachOption']
export type FormResponseSummary = components['schemas']['FormResponseSummary']
export type FormResponseDetail = components['schemas']['FormResponseDetail']
export type FormResponseListResponse = components['schemas']['FormResponseListResponse']
export type UpdateFormResponseRequest = components['schemas']['UpdateFormResponseRequest']
export type CreateAthleteFromResponseRequest =
  components['schemas']['CreateAthleteFromResponseRequest']
export type CreateAthleteFromResponseResult =
  components['schemas']['CreateAthleteFromResponseResult']

export interface ListFormsParams {
  search?: string
  actiu?: boolean
  page?: number
  page_size?: 10 | 20 | 50
}

export interface ListFormResponsesParams {
  search?: string
  estat?: FormResponseStatus | ''
  assigned_coach_id?: string
  page?: number
  page_size?: 10 | 20 | 50
}

export const formsApi = {
  // Públic
  async getPublicForm(nomWeb: string, slug: string): Promise<PublicFormResponse> {
    const { data } = await apiClient.get<PublicFormResponse>(
      `/public/tenants/${encodeURIComponent(nomWeb)}/forms/${encodeURIComponent(slug)}`,
    )
    return data
  },

  async submitPublicResponse(
    nomWeb: string,
    slug: string,
    payload: SubmitPublicFormRequest,
  ): Promise<SubmitPublicFormResponse> {
    const { data } = await apiClient.post<SubmitPublicFormResponse>(
      `/public/tenants/${encodeURIComponent(nomWeb)}/forms/${encodeURIComponent(slug)}/responses`,
      payload,
    )
    return data
  },

  // Coach: formularis
  async listAssignableCoaches(): Promise<FormCoachOption[]> {
    const { data } = await apiClient.get<{ items: FormCoachOption[] }>('/forms/coaches')
    return data.items
  },

  async list(params: ListFormsParams = {}): Promise<FormListResponse> {
    const query: Record<string, string | number | boolean> = {}
    if (params.search?.trim()) query.search = params.search.trim()
    if (params.actiu !== undefined) query.actiu = params.actiu
    if (params.page) query.page = params.page
    if (params.page_size) query.page_size = params.page_size
    const { data } = await apiClient.get<FormListResponse>('/forms', { params: query })
    return data
  },

  async getById(formId: string): Promise<FormDetail> {
    const { data } = await apiClient.get<FormDetail>(`/forms/${formId}`)
    return data
  },

  async create(payload: CreateFormRequest): Promise<FormDetail> {
    const { data } = await apiClient.post<FormDetail>('/forms', payload)
    return data
  },

  async update(formId: string, payload: UpdateFormRequest): Promise<FormDetail> {
    const { data } = await apiClient.put<FormDetail>(`/forms/${formId}`, payload)
    return data
  },

  async updateStatus(formId: string, actiu: boolean): Promise<FormSummary> {
    const { data } = await apiClient.patch<FormSummary>(`/forms/${formId}/status`, { actiu })
    return data
  },

  async remove(formId: string): Promise<void> {
    await apiClient.delete(`/forms/${formId}`, { params: { confirm: true } })
  },

  async uploadCover(formId: string, file: File): Promise<{ imatge_portada_url: string }> {
    const body = new FormData()
    body.append('file', file)
    const { data } = await apiClient.post<{ imatge_portada_url: string }>(
      `/forms/${formId}/cover`,
      body,
      { headers: { 'Content-Type': 'multipart/form-data' } },
    )
    return data
  },

  async deleteCover(formId: string): Promise<void> {
    await apiClient.delete(`/forms/${formId}/cover`)
  },

  async clone(formId: string): Promise<FormDetail> {
    const { data } = await apiClient.post<FormDetail>(`/forms/${formId}/clone`)
    return data
  },

  // Coach: respostes
  async listResponses(
    formId: string,
    params: ListFormResponsesParams = {},
  ): Promise<FormResponseListResponse> {
    const query: Record<string, string | number> = {}
    if (params.search?.trim()) query.search = params.search.trim()
    if (params.estat) query.estat = params.estat
    if (params.assigned_coach_id) query.assigned_coach_id = params.assigned_coach_id
    if (params.page) query.page = params.page
    if (params.page_size) query.page_size = params.page_size
    const { data } = await apiClient.get<FormResponseListResponse>(`/forms/${formId}/responses`, {
      params: query,
    })
    return data
  },

  async exportResponsesCSV(
    formId: string,
    params: Omit<ListFormResponsesParams, 'page' | 'page_size'> = {},
  ): Promise<{ blob: Blob; filename: string }> {
    const query: Record<string, string> = {}
    if (params.search?.trim()) query.search = params.search.trim()
    if (params.estat) query.estat = params.estat
    if (params.assigned_coach_id) query.assigned_coach_id = params.assigned_coach_id
    const res = await apiClient.get<Blob>(`/forms/${formId}/responses/export`, {
      params: query,
      responseType: 'blob',
    })
    const disp = String(res.headers['content-disposition'] ?? '')
    const match = disp.match(/filename="([^"]+)"/)
    return {
      blob: res.data,
      filename: match?.[1] ?? 'responses.csv',
    }
  },

  async getResponse(formId: string, responseId: string): Promise<FormResponseDetail> {
    const { data } = await apiClient.get<FormResponseDetail>(
      `/forms/${formId}/responses/${responseId}`,
    )
    return data
  },

  async updateResponse(
    formId: string,
    responseId: string,
    payload: UpdateFormResponseRequest,
  ): Promise<FormResponseDetail> {
    const { data } = await apiClient.patch<FormResponseDetail>(
      `/forms/${formId}/responses/${responseId}`,
      payload,
    )
    return data
  },

  async createAthleteFromResponse(
    formId: string,
    responseId: string,
    payload: CreateAthleteFromResponseRequest,
  ): Promise<CreateAthleteFromResponseResult> {
    const { data } = await apiClient.post<CreateAthleteFromResponseResult>(
      `/forms/${formId}/responses/${responseId}/create-athlete`,
      payload,
    )
    return data
  },
}
