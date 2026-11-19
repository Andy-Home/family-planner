import api from './client'

// ============ 类型定义 ============

export interface MaimemoTokenStatus {
  configured: boolean
  masked_token: string
  updated_at: string
  last_verified_at: string
  token_invalid: boolean
}

export interface WordStats {
  total_learned: number
  recent_7d_count: number
  today_new_count: number
  last_synced_at: string
}

export interface SyncResult {
  total: number
  added: number
}

// ============ 接口定义 ============

export const saveMaimemoToken = (token: string) =>
  api.post('/vocab/settings/maimemo-token', { token })

export const getMaimemoTokenStatus = () =>
  api.get<MaimemoTokenStatus>('/vocab/settings/maimemo-token/status')

export const verifyMaimemoToken = () => api.post('/vocab/settings/maimemo-token/verify')

export const syncFull = () => api.post<SyncResult>('/vocab/sync/full')

export const syncToday = () => api.post<{ synced: number }>('/vocab/sync/today')

export const getWordStats = () => api.get<WordStats>('/vocab/stats')
