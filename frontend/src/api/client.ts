import axios, { type AxiosError, type InternalAxiosRequestConfig } from 'axios'

const baseURL = import.meta.env.VITE_API_BASE_URL || '/api'

export interface ApiErrorBody {
  error?: {
    code?: string
    message?: string
    fields?: Record<string, string>
  }
}

export const apiClient = axios.create({
  baseURL,
  withCredentials: true,
  headers: {
    'Content-Type': 'application/json',
  },
})

let accessToken: string | null = null
let onAuthExpired: (() => void) | null = null
let refreshPromise: Promise<string | null> | null = null

export function setAuthToken(token: string | null): void {
  accessToken = token
}

export function getAuthToken(): string | null {
  return accessToken
}

export function setAuthExpiredHandler(handler: (() => void) | null): void {
  onAuthExpired = handler
}

export function extractApiError(error: unknown): {
  code: string
  message: string
  fields?: Record<string, string>
  status?: number
} {
  if (axios.isAxiosError(error)) {
    const err = error as AxiosError<ApiErrorBody>
    const body = err.response?.data?.error
    return {
      code: body?.code ?? 'NETWORK_ERROR',
      message: body?.message ?? err.message ?? 'Unexpected error',
      fields: body?.fields,
      status: err.response?.status,
    }
  }
  if (error instanceof Error) {
    return { code: 'UNKNOWN_ERROR', message: error.message }
  }
  return { code: 'UNKNOWN_ERROR', message: 'Unexpected error' }
}

interface RetriableConfig extends InternalAxiosRequestConfig {
  _retry?: boolean
  _tokenUsed?: string | null
}

const SKIP_REFRESH_PATHS = ['/auth/login', '/auth/refresh', '/auth/logout', '/public/']

async function performRefresh(): Promise<string | null> {
  if (!refreshPromise) {
    refreshPromise = apiClient
      .post<{ access_token: string }>('/auth/refresh')
      .then((res) => {
        const nextToken = res.data.access_token
        setAuthToken(nextToken)
        return nextToken
      })
      .catch(() => {
        setAuthToken(null)
        onAuthExpired?.()
        return null
      })
      .finally(() => {
        refreshPromise = null
      })
  }
  return refreshPromise
}

apiClient.interceptors.request.use((config) => {
  const cfg = config as RetriableConfig
  cfg._tokenUsed = accessToken
  if (accessToken) {
    cfg.headers.Authorization = `Bearer ${accessToken}`
  }
  return cfg
})

apiClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const original = error.config as RetriableConfig | undefined
    const status = error.response?.status
    const url = original?.url ?? ''

    if (
      status === 401 &&
      original &&
      !original._retry &&
      !SKIP_REFRESH_PATHS.some((p) => url.includes(p))
    ) {
      original._retry = true
      if (accessToken && accessToken !== original._tokenUsed) {
        original.headers.Authorization = `Bearer ${accessToken}`
        return apiClient(original)
      }
      const nextToken = await performRefresh()
      if (nextToken) {
        original.headers.Authorization = `Bearer ${nextToken}`
        return apiClient(original)
      }
    }

    return Promise.reject(error)
  },
)
