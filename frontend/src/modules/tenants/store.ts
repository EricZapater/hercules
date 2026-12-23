import { create } from 'zustand'

import { registerStoreReset } from '../../store/resetRegistry'

import { tenantsApi, type ListQueryParams, type TenantCoach, type TenantSummary } from './api'

interface TenantsState {
  tenants: TenantSummary[]
  tenantsTotal: number
  tenantsLoading: boolean
  tenantsError: boolean
  coaches: TenantCoach[]
  coachesTotal: number
  activeAdminsCount: number
  coachesLoading: boolean
  coachesError: boolean
  fetchTenants: (params: ListQueryParams) => Promise<void>
  fetchCoaches: (params: ListQueryParams) => Promise<void>
}

export const useTenantsStore = create<TenantsState>((set) => ({
  tenants: [],
  tenantsTotal: 0,
  tenantsLoading: false,
  tenantsError: false,
  coaches: [],
  coachesTotal: 0,
  activeAdminsCount: 0,
  coachesLoading: false,
  coachesError: false,

  fetchTenants: async (params) => {
    set({ tenantsLoading: true, tenantsError: false })
    try {
      const res = await tenantsApi.listPlatformTenants(params)
      set({
        tenants: res.items,
        tenantsTotal: res.total,
        tenantsLoading: false,
      })
    } catch {
      set({ tenantsLoading: false, tenantsError: true })
    }
  },

  fetchCoaches: async (params) => {
    set({ coachesLoading: true, coachesError: false })
    try {
      const res = await tenantsApi.listCoaches(params)
      set({
        coaches: res.items,
        coachesTotal: res.total,
        activeAdminsCount: res.active_tenant_admins_count,
        coachesLoading: false,
      })
    } catch {
      set({ coachesLoading: false, coachesError: true })
    }
  },
}))

registerStoreReset(() => useTenantsStore.setState(useTenantsStore.getInitialState(), true))
