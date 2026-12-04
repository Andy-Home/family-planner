import api from './client'

export interface FamilySettings {
  DefaultPointsPerTodo: number
}

export const getFamilySettings = () => api.get<FamilySettings>('/family-settings')
export const updateFamilySettings = (data: FamilySettings) =>
  api.put<void>('/family-settings', data)
