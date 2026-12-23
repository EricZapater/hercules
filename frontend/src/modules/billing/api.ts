import { apiClient } from '../../api/client'
import type { components } from './types'

export type TenantBillingConfig = components['schemas']['TenantBillingConfig']
export type UpdateBillingConfigRequest = components['schemas']['UpdateBillingConfigRequest']
export type BillingTax = components['schemas']['BillingTax']
export type BillingTaxInput = components['schemas']['BillingTaxInput']
export type BillingSeries = components['schemas']['BillingSeries']
export type BillingSeriesInput = components['schemas']['BillingSeriesInput']
export type SeriesType = components['schemas']['SeriesType']
export type BillingClient = components['schemas']['BillingClient']
export type BillingClientInput = components['schemas']['BillingClientInput']
export type BillingClientListResponse = components['schemas']['BillingClientListResponse']
export type FiscalIdType = components['schemas']['FiscalIdType']
export type PaymentMethod = components['schemas']['PaymentMethod']
export type MonthlyBillingGridItem = components['schemas']['MonthlyBillingGridItem']
export type MonthlyBillingGridResponse = components['schemas']['MonthlyBillingGridResponse']
export type MonthlyBillingGenerateRequest = components['schemas']['MonthlyBillingGenerateRequest']
export type MonthlyBillingGenerateResponse = components['schemas']['MonthlyBillingGenerateResponse']
export type InvoiceSummary = components['schemas']['InvoiceSummary']
export type InvoiceListResponse = components['schemas']['InvoiceListResponse']
export type InvoiceDetail = components['schemas']['InvoiceDetail']
export type InvoiceStatus = components['schemas']['InvoiceStatus']
export type InvoiceType = components['schemas']['InvoiceType']
export type PaymentStatus = components['schemas']['PaymentStatus']
export type InvoiceLineInput = components['schemas']['InvoiceLineInput']
export type InvoiceCreateRequest = components['schemas']['InvoiceCreateRequest']
export type InvoiceUpdateRequest = components['schemas']['InvoiceUpdateRequest']
export type UpdateInvoicePaymentRequest = components['schemas']['UpdateInvoicePaymentRequest']
export type CreateRectificativeRequest = components['schemas']['CreateRectificativeRequest']
export type TenantCertificateMetadata = components['schemas']['TenantCertificateMetadata']
export type CertificateListResponse = components['schemas']['CertificateListResponse']

export const billingApi = {
  // Config
  async getConfig(): Promise<TenantBillingConfig> {
    const { data } = await apiClient.get<TenantBillingConfig>('/billing/config')
    return data
  },
  async updateConfig(payload: UpdateBillingConfigRequest): Promise<TenantBillingConfig> {
    const { data } = await apiClient.put<TenantBillingConfig>('/billing/config', payload)
    return data
  },

  // Taxes
  async listTaxes(actiu?: boolean): Promise<{ items: BillingTax[] }> {
    const { data } = await apiClient.get<{ items: BillingTax[] }>('/billing/taxes', {
      params: actiu !== undefined ? { actiu } : undefined,
    })
    return data
  },
  async createTax(payload: BillingTaxInput): Promise<BillingTax> {
    const { data } = await apiClient.post<BillingTax>('/billing/taxes', payload)
    return data
  },
  async updateTax(id: string, payload: BillingTaxInput): Promise<BillingTax> {
    const { data } = await apiClient.put<BillingTax>(`/billing/taxes/${id}`, payload)
    return data
  },
  async updateTaxStatus(id: string, actiu: boolean, confirm?: boolean): Promise<BillingTax> {
    const { data } = await apiClient.patch<BillingTax>(`/billing/taxes/${id}/status`, {
      actiu,
      confirm,
    })
    return data
  },

  // Series
  async listSeries(params?: {
    tipus?: SeriesType
    any_fiscal?: number
    activa?: boolean
  }): Promise<{ items: BillingSeries[] }> {
    const { data } = await apiClient.get<{ items: BillingSeries[] }>('/billing/series', { params })
    return data
  },
  async createSeries(payload: BillingSeriesInput): Promise<BillingSeries> {
    const { data } = await apiClient.post<BillingSeries>('/billing/series', payload)
    return data
  },
  async updateSeries(id: string, payload: BillingSeriesInput): Promise<BillingSeries> {
    const { data } = await apiClient.put<BillingSeries>(`/billing/series/${id}`, payload)
    return data
  },
  async updateSeriesStatus(id: string, activa: boolean, confirm?: boolean): Promise<BillingSeries> {
    const { data } = await apiClient.patch<BillingSeries>(`/billing/series/${id}/status`, {
      activa,
      confirm,
    })
    return data
  },

  // Clients
  async listClients(params?: {
    search?: string
    tipus?: 'atleta' | 'extern'
    actiu?: boolean
    page?: number
    page_size?: 10 | 20 | 50
  }): Promise<BillingClientListResponse> {
    const { data } = await apiClient.get<BillingClientListResponse>('/billing/clients', { params })
    return data
  },
  async createClient(payload: BillingClientInput): Promise<BillingClient> {
    const { data } = await apiClient.post<BillingClient>('/billing/clients', payload)
    return data
  },
  async updateClient(id: string, payload: BillingClientInput): Promise<BillingClient> {
    const { data } = await apiClient.put<BillingClient>(`/billing/clients/${id}`, payload)
    return data
  },
  async updateClientStatus(id: string, actiu: boolean, confirm?: boolean): Promise<BillingClient> {
    const { data } = await apiClient.patch<BillingClient>(`/billing/clients/${id}/status`, {
      actiu,
      confirm,
    })
    return data
  },

  // Monthly grid
  async getMonthlyGrid(periode: string): Promise<MonthlyBillingGridResponse> {
    const { data } = await apiClient.get<MonthlyBillingGridResponse>('/billing/monthly-grid', {
      params: { periode },
    })
    return data
  },
  async generateMonthly(
    payload: MonthlyBillingGenerateRequest,
  ): Promise<MonthlyBillingGenerateResponse> {
    const { data } = await apiClient.post<MonthlyBillingGenerateResponse>(
      '/billing/monthly-grid/generate',
      payload,
    )
    return data
  },

  // Invoices
  async listInvoices(params?: {
    search?: string
    estat?: InvoiceStatus
    tipus_factura?: InvoiceType
    estat_cobrament?: PaymentStatus
    serie_id?: string
    from?: string
    to?: string
    page?: number
    page_size?: 10 | 20 | 50
  }): Promise<InvoiceListResponse> {
    const { data } = await apiClient.get<InvoiceListResponse>('/billing/invoices', { params })
    return data
  },
  async getInvoice(id: string): Promise<InvoiceDetail> {
    const { data } = await apiClient.get<InvoiceDetail>(`/billing/invoices/${id}`)
    return data
  },
  async createInvoice(payload: InvoiceCreateRequest): Promise<InvoiceDetail> {
    const { data } = await apiClient.post<InvoiceDetail>('/billing/invoices', payload)
    return data
  },
  async updateInvoice(id: string, payload: InvoiceUpdateRequest): Promise<InvoiceDetail> {
    const { data } = await apiClient.put<InvoiceDetail>(`/billing/invoices/${id}`, payload)
    return data
  },
  async deleteDraftInvoice(id: string): Promise<void> {
    await apiClient.delete(`/billing/invoices/${id}`, { params: { confirm: true } })
  },
  async issueInvoice(id: string): Promise<InvoiceDetail> {
    const { data } = await apiClient.post<InvoiceDetail>(`/billing/invoices/${id}/issue`)
    return data
  },
  async updatePayment(id: string, payload: UpdateInvoicePaymentRequest): Promise<InvoiceDetail> {
    const { data } = await apiClient.patch<InvoiceDetail>(
      `/billing/invoices/${id}/payment`,
      payload,
    )
    return data
  },
  async rectifyInvoice(id: string, payload: CreateRectificativeRequest): Promise<InvoiceDetail> {
    const { data } = await apiClient.post<InvoiceDetail>(`/billing/invoices/${id}/rectify`, payload)
    return data
  },

  // Athlete portal
  async listMyInvoices(params?: {
    year?: number
    estat_cobrament?: PaymentStatus
    page?: number
    page_size?: 10 | 20 | 50
  }): Promise<InvoiceListResponse> {
    const { data } = await apiClient.get<InvoiceListResponse>('/billing/my-invoices', { params })
    return data
  },
  async getMyInvoice(id: string): Promise<InvoiceDetail> {
    const { data } = await apiClient.get<InvoiceDetail>(`/billing/my-invoices/${id}`)
    return data
  },

  // Certificates
  async listCertificates(): Promise<CertificateListResponse> {
    const { data } = await apiClient.get<CertificateListResponse>('/billing/certificates')
    return data
  },
  async uploadCertificate(file: File, password: string): Promise<TenantCertificateMetadata> {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('password', password)
    const { data } = await apiClient.post<TenantCertificateMetadata>(
      '/billing/certificates',
      formData,
    )
    return data
  },
  async deactivateCertificate(id: string): Promise<TenantCertificateMetadata> {
    const { data } = await apiClient.post<TenantCertificateMetadata>(
      `/billing/certificates/${id}/deactivate`,
      { confirm: true },
    )
    return data
  },
}
