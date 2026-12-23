import { create } from 'zustand'

import { registerStoreReset } from '../../store/resetRegistry'

import {
  billingApi,
  type BillingSeries,
  type BillingTax,
  type CertificateListResponse,
  type TenantBillingConfig,
} from './api'

interface BillingState {
  config: TenantBillingConfig | null
  taxes: BillingTax[]
  series: BillingSeries[]
  certificates: CertificateListResponse | null
  loadingSettings: boolean
  fetchSettings: () => Promise<void>
}

export const useBillingStore = create<BillingState>((set) => ({
  config: null,
  taxes: [],
  series: [],
  certificates: null,
  loadingSettings: false,

  fetchSettings: async () => {
    set({ loadingSettings: true })
    try {
      const [config, taxesRes, seriesRes, certificates] = await Promise.all([
        billingApi.getConfig(),
        billingApi.listTaxes(),
        billingApi.listSeries(),
        billingApi.listCertificates(),
      ])
      set({
        config,
        taxes: taxesRes.items,
        series: seriesRes.items,
        certificates,
      })
    } finally {
      set({ loadingSettings: false })
    }
  },
}))

registerStoreReset(() => useBillingStore.setState(useBillingStore.getInitialState(), true))
