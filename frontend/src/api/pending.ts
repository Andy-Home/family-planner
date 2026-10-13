import api from './index'

export interface PendingConsumption {
  ID: number
  FamilyID: number
  TodoID: number
  CourseID: number
  ChildUserID: number
  Amount: number
  Note: string
  Status: 'pending' | 'confirmed' | 'rejected'
  CreatedBy: number
  ConfirmedBy: number
  ConfirmedAt: string | null
  CreatedAt: string
  // 后端非持久字段
  TodoTitle: string
  CourseName: string
  ChildName: string
}

export const listPending = (status = 'pending') =>
  api.get<PendingConsumption[]>('/pending-consumptions', { params: { status } })

export const countPending = () =>
  api.get<{ Count: number }>('/pending-consumptions/count')

export const updatePending = (id: number, data: { CourseID?: number; Amount?: number; Note?: string }) =>
  api.put(`/pending-consumptions/${id}`, data)

export const confirmPending = (id: number) =>
  api.post(`/pending-consumptions/${id}/confirm`)

export const rejectPending = (id: number) =>
  api.post(`/pending-consumptions/${id}/reject`)