import { apiClient } from '../../api/client'
import type { components } from './types'

export type AuthUser = components['schemas']['AuthUser']
export type AuthSessionResponse = components['schemas']['AuthSessionResponse']
export type LoginRequest = components['schemas']['LoginRequest']
export type UpdateProfileRequest = components['schemas']['UpdateProfileRequest']
export type ChangePasswordRequest = components['schemas']['ChangePasswordRequest']
export type ForgotPasswordRequest = components['schemas']['ForgotPasswordRequest']
export type ResetPasswordRequest = components['schemas']['ResetPasswordRequest']
export type RequestEmailChangeRequest = components['schemas']['RequestEmailChangeRequest']
export type RequestEmailChangeResponse = components['schemas']['RequestEmailChangeResponse']
export type VerifyEmailChangeResponse = components['schemas']['VerifyEmailChangeResponse']
export type MessageResponse = components['schemas']['MessageResponse']
export type TenantPublicBranding = components['schemas']['TenantPublicBranding']
export type Language = components['schemas']['Language']

export const authApi = {
  async login(payload: LoginRequest): Promise<AuthSessionResponse> {
    const { data } = await apiClient.post<AuthSessionResponse>('/auth/login', payload)
    return data
  },

  async refresh(): Promise<AuthSessionResponse> {
    const { data } = await apiClient.post<AuthSessionResponse>('/auth/refresh')
    return data
  },

  async logout(): Promise<void> {
    await apiClient.post('/auth/logout')
  },

  async getMe(): Promise<AuthUser> {
    const { data } = await apiClient.get<AuthUser>('/auth/me')
    return data
  },

  async updateMe(payload: UpdateProfileRequest): Promise<AuthUser> {
    const { data } = await apiClient.put<AuthUser>('/auth/me', payload)
    return data
  },

  async changePassword(payload: ChangePasswordRequest): Promise<MessageResponse> {
    const { data } = await apiClient.post<MessageResponse>('/auth/change-password', payload)
    return data
  },

  async forgotPassword(payload: ForgotPasswordRequest): Promise<MessageResponse> {
    const { data } = await apiClient.post<MessageResponse>('/auth/forgot-password', payload)
    return data
  },

  async resetPassword(payload: ResetPasswordRequest): Promise<MessageResponse> {
    const { data } = await apiClient.post<MessageResponse>('/auth/reset-password', payload)
    return data
  },

  async assistedPasswordReset(userId: string): Promise<MessageResponse> {
    const { data } = await apiClient.post<MessageResponse>('/auth/assisted-password-reset', {
      user_id: userId,
    })
    return data
  },

  async requestEmailChange(
    payload: RequestEmailChangeRequest,
  ): Promise<RequestEmailChangeResponse> {
    const { data } = await apiClient.post<RequestEmailChangeResponse>(
      '/auth/me/email-change',
      payload,
    )
    return data
  },

  async verifyEmailChange(token: string): Promise<VerifyEmailChangeResponse> {
    const { data } = await apiClient.post<VerifyEmailChangeResponse>('/auth/verify-email-change', {
      token,
    })
    return data
  },
}
