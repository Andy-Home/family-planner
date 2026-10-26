import api from './client'

export type PendingStatus = 'pending' | 'confirmed' | 'rejected'

export interface PendingConsumption {
  ID: number
  FamilyID: number
  TodoID: number
  CourseID: number
  ChildUserID: number
  Amount: number
  Note: string
  Status: PendingStatus
  CreatedBy: number
  ConfirmedBy: number
  ConfirmedAt: string | null
  CreatedAt: string
  // 后端非持久字段
  TodoTitle: string
  CourseName: string
  ChildName: string
}

export interface UpdatePendingPayload {
  CourseID?: number
  Amount?: number
  Note?: string
}

export const listPending = (status: PendingStatus | 'all' = 'pending') =>
  api.get<PendingConsumption[]>('/pending-consumptions', { params: { status } })

export const countPending = () =>
  api.get<{ Count: number }>('/pending-consumptions/count')

export const updatePending = (id: number, data: UpdatePendingPayload) =>
  api.put<void>(`/pending-consumptions/${id}`, data)

export const confirmPending = (id: number) =>
  api.post<void>(`/pending-consumptions/${id}/confirm`)

export const rejectPending = (id: number) =>
  api.post<void>(`/pending-consumptions/${id}/reject`)