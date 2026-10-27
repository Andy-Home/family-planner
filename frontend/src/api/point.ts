import api from './client'

export interface RewardPointLog {
  ID: number
  FamilyID: number
  ChildUserID: number
  TodoID: number
  TemplateID: number
  Points: number
  Title: string
  CreatedAt: string
}

export interface FamilySettings {
  DefaultPointsPerTodo: number
}

export const getPointsBalance = (childUserId: number) =>
  api.get<{ Balance: number }>('/points/balance', { params: { child_user_id: childUserId } })

export const getPointsLogs = (childUserId: number, limit = 50) =>
  api.get<RewardPointLog[]>('/points/logs', { params: { child_user_id: childUserId, limit } })

export const getFamilySettings = () => api.get<FamilySettings>('/family-settings')

export const updateFamilySettings = (data: FamilySettings) =>
  api.put<void>('/family-settings', data)
