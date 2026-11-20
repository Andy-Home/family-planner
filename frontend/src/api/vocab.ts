import api from './client'

// ============ Token 相关 ============
export interface MaimemoTokenStatus {
  configured: boolean
  masked_token: string
  updated_at: string
  last_verified_at: string
  token_invalid: boolean
}

// ============ 统计相关 ============
export interface WordStats {
  total_learned: number
  recent_7d_count: number
  today_new_count: number
  last_synced_at: string
}

// ============ 文章生成相关 ============
export interface ArticleResp {
  id: number
  article: string
  translation: string
  new_words: string[]
  background_words: string[]
  used_new_words: string[]
  used_background_words: string[]
  theme: string
  target_level: string
  created_at: string
}

export interface TaskStatusResp {
  id: string
  status: 'pending' | 'processing' | 'success' | 'failed'
  data?: ArticleResp
  error?: string
}

// ============ API 方法 ============
export const saveMaimemoToken = (token: string) =>
  api.post('/vocab/settings/maimemo-token', { token })

export const getMaimemoTokenStatus = () =>
  api.get<MaimemoTokenStatus>('/vocab/settings/maimemo-token/status')

export const verifyMaimemoToken = () => api.post('/vocab/settings/maimemo-token/verify')

export const syncFull = () => api.post<{ total: number; added: number }>('/vocab/sync/full')

export const syncToday = () => api.post<{ synced: number }>('/vocab/sync/today')

export const getWordStats = () => api.get<WordStats>('/vocab/stats')

// 发起生成任务
export const generateArticle = (data: { theme: string; target_level: string }) =>
  api.post<{ task_id: string }>('/vocab/generate', data)

// 轮询任务状态
export const getTaskStatus = (taskId: string) => api.get<TaskStatusResp>(`/vocab/tasks/${taskId}`)
