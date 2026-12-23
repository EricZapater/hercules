import { apiClient } from '../../api/client'
import type { components } from './types'

export type Activity = components['schemas']['Activity']
export type ActivityInput = components['schemas']['ActivityInput']
export type ActivityUpdate = components['schemas']['ActivityUpdate']
export type CronConfig = components['schemas']['CronConfig']
export type CronConfigInput = components['schemas']['CronConfigInput']
export type Week = components['schemas']['Week']
export type WeekStatus = components['schemas']['WeekStatus']
export type AthleteWeekStatus = components['schemas']['AthleteWeekStatus']
export type DayIndex = components['schemas']['DayIndex']
export type Entry = components['schemas']['Entry']
export type EntryView = components['schemas']['EntryView']
export type AthleteWeek = components['schemas']['AthleteWeek']
export type AthleteWeekInput = components['schemas']['AthleteWeekInput']
export type MyWeekSummary = components['schemas']['MyWeekSummary']
export type WeekTemplate = components['schemas']['WeekTemplate']
export type MatrixRow = components['schemas']['MatrixRow']
export type MatrixAthleteStatus = 'sense_omplir' | 'esborrany' | 'completada'

export interface WeekListParams {
  estat?: WeekStatus
  page?: number
  page_size?: 10 | 20 | 50
}

export interface WeekListResponse {
  items: Week[]
  total: number
  page: number
  page_size: 10 | 20 | 50
}

export interface MatrixListParams {
  actiu?: boolean
  estat_atleta?: MatrixAthleteStatus
  absent?: boolean
  coach_id?: string
  page?: number
  page_size?: 10 | 20 | 50
}

export interface MatrixListResponse {
  week: Week
  items: MatrixRow[]
  total: number
  page: number
  page_size: 10 | 20 | 50
}

export interface ApplyTemplateResponse {
  week: AthleteWeek
  omitted_entries: number
}

export interface ReminderResponse {
  last_reminder_at: string
}

export const availabilityApi = {
  // Activitats
  async listActivities(activa?: boolean): Promise<{ items: Activity[] }> {
    const { data } = await apiClient.get<{ items: Activity[] }>('/availability/activities', {
      params: activa === undefined ? undefined : { activa },
    })
    return data
  },

  async createActivity(payload: ActivityInput): Promise<Activity> {
    const { data } = await apiClient.post<Activity>('/availability/activities', payload)
    return data
  },

  async reorderActivities(activityIds: string[]): Promise<void> {
    await apiClient.put('/availability/activities/order', { activity_ids: activityIds })
  },

  async updateActivity(activityId: string, payload: ActivityUpdate): Promise<Activity> {
    const { data } = await apiClient.patch<Activity>(
      `/availability/activities/${activityId}`,
      payload,
    )
    return data
  },

  async deactivateActivity(activityId: string): Promise<Activity> {
    const { data } = await apiClient.post<Activity>(
      `/availability/activities/${activityId}/deactivate`,
      { confirm: true },
    )
    return data
  },

  async reactivateActivity(activityId: string): Promise<Activity> {
    const { data } = await apiClient.post<Activity>(
      `/availability/activities/${activityId}/reactivate`,
    )
    return data
  },

  // Cron
  async getCronConfig(): Promise<CronConfig> {
    const { data } = await apiClient.get<CronConfig>('/availability/cron-config')
    return data
  },

  async updateCronConfig(payload: CronConfigInput): Promise<CronConfig> {
    const { data } = await apiClient.put<CronConfig>('/availability/cron-config', payload)
    return data
  },

  // Setmanes (coach)
  async listWeeks(params: WeekListParams = {}): Promise<WeekListResponse> {
    const { data } = await apiClient.get<WeekListResponse>('/availability/weeks', { params })
    return data
  },

  async openWeek(weekStart: string): Promise<Week> {
    const { data } = await apiClient.post<Week>('/availability/weeks', { week_start: weekStart })
    return data
  },

  async updateWeekStatus(weekId: string, estat: WeekStatus): Promise<Week> {
    const { data } = await apiClient.patch<Week>(`/availability/weeks/${weekId}`, { estat })
    return data
  },

  // Calendari atleta
  async listMyWeeks(): Promise<{ items: MyWeekSummary[] }> {
    const { data } = await apiClient.get<{ items: MyWeekSummary[] }>('/availability/me/weeks')
    return data
  },

  async getMyWeek(weekId: string): Promise<AthleteWeek> {
    const { data } = await apiClient.get<AthleteWeek>(`/availability/me/weeks/${weekId}`)
    return data
  },

  async saveMyWeek(weekId: string, payload: AthleteWeekInput): Promise<AthleteWeek> {
    const { data } = await apiClient.put<AthleteWeek>(`/availability/me/weeks/${weekId}`, payload)
    return data
  },

  async copyMyDay(weekId: string, fromDay: DayIndex, toDays: DayIndex[]): Promise<AthleteWeek> {
    const { data } = await apiClient.post<AthleteWeek>(
      `/availability/me/weeks/${weekId}/copy-day`,
      { from_day: fromDay, to_days: toDays },
    )
    return data
  },

  async setMyWeekStatus(weekId: string, estatAtleta: AthleteWeekStatus): Promise<AthleteWeek> {
    const { data } = await apiClient.put<AthleteWeek>(`/availability/me/weeks/${weekId}/status`, {
      estat_atleta: estatAtleta,
    })
    return data
  },

  async applyMyTemplate(weekId: string, templateId: string): Promise<ApplyTemplateResponse> {
    const { data } = await apiClient.post<ApplyTemplateResponse>(
      `/availability/me/weeks/${weekId}/apply-template`,
      { template_id: templateId },
    )
    return data
  },

  // Plantilles atleta
  async listMyTemplates(): Promise<{ items: WeekTemplate[] }> {
    const { data } = await apiClient.get<{ items: WeekTemplate[] }>('/availability/me/templates')
    return data
  },

  async createMyTemplate(nom: string, weekId: string): Promise<WeekTemplate> {
    const { data } = await apiClient.post<WeekTemplate>('/availability/me/templates', {
      nom,
      week_id: weekId,
    })
    return data
  },

  async deleteMyTemplate(templateId: string): Promise<void> {
    await apiClient.delete(`/availability/me/templates/${templateId}`)
  },

  // Matriu coach
  async getWeekMatrix(weekId: string, params: MatrixListParams = {}): Promise<MatrixListResponse> {
    const { data } = await apiClient.get<MatrixListResponse>(
      `/availability/weeks/${weekId}/matrix`,
      { params },
    )
    return data
  },

  async getAthleteWeekDetail(weekId: string, athleteId: string): Promise<AthleteWeek> {
    const { data } = await apiClient.get<AthleteWeek>(
      `/availability/weeks/${weekId}/athletes/${athleteId}`,
    )
    return data
  },

  async setAthleteWeekManaged(
    weekId: string,
    athleteId: string,
    gestionada: boolean,
    sendEmail: boolean,
  ): Promise<MatrixRow> {
    const { data } = await apiClient.put<MatrixRow>(
      `/availability/weeks/${weekId}/athletes/${athleteId}/managed`,
      { gestionada, send_email: sendEmail },
    )
    return data
  },

  async setAthleteWeekAbsent(
    weekId: string,
    athleteId: string,
    absent: boolean,
  ): Promise<MatrixRow> {
    const { data } = await apiClient.put<MatrixRow>(
      `/availability/weeks/${weekId}/athletes/${athleteId}/absent`,
      { absent },
    )
    return data
  },

  async sendAthleteReminder(weekId: string, athleteId: string): Promise<ReminderResponse> {
    const { data } = await apiClient.post<ReminderResponse>(
      `/availability/weeks/${weekId}/athletes/${athleteId}/reminder`,
    )
    return data
  },
}
