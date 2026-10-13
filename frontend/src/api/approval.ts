import api from './index'

export interface ApprovalCount {
  PendingConsumptions: number
  PendingCredits: number
}

export const getApprovalCount = () => api.get<ApprovalCount>('/approvals/count')