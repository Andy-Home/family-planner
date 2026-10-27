import api from './client'

export type CreditStatus = 'available' | 'used' | 'confirmed'

export interface Tier {
  cost: number
  amount: number
}

export interface RedemptionRule {
  ID: number
  FragmentTypeID: number
  RewardName: string
  RewardImage: string
  /** 后端存 JSON 字符串，前端读取时需 JSON.parse */
  Tiers: string
  Active: boolean
}

export interface RewardCredit {
  ID: number
  FamilyID: number
  ChildUserID: number
  RuleID: number
  RewardName: string
  RewardImage: string
  Status: CreditStatus
  IssuedAt: string | null
  UsedAt: string | null
  ConfirmedBy: number
  ConfirmedAt: string | null
  CreatedAt: string
}

export interface RedeemResult {
  Credits: RewardCredit[]
  Consumed: number
}

export interface StatusCount {
  available: number
  used: number
  confirmed: number
}

// ============ 请求 payload ============

export interface RedemptionRulePayload {
  FragmentTypeID: number
  RewardName: string
  RewardImage?: string
  Tiers: Tier[]
  Active?: boolean
}

export interface AwardCreditPayload {
  ChildUserID: number
  RuleID?: number
  RewardName?: string
  RewardImage?: string
  Count: number
  Note?: string
}

// ============ 兑换规则 ============

export const listRedemptionRules = () => api.get<RedemptionRule[]>('/reward-redemption-rules')

export const createRedemptionRule = (data: RedemptionRulePayload) =>
  api.post<RedemptionRule>('/reward-redemption-rules', data)

export const updateRedemptionRule = (id: number, data: RedemptionRulePayload) =>
  api.put<void>(`/reward-redemption-rules/${id}`, data)

export const deleteRedemptionRule = (id: number) =>
  api.delete<void>(`/reward-redemption-rules/${id}`)

// ============ 兑换 ============

export const redeem = (ruleId: number, childUserId: number) =>
  api.post<RedeemResult>('/rewards/redeem', { RuleID: ruleId, ChildUserID: childUserId })

// ============ 券 ============

export const listCredits = (childUserId: number, status: CreditStatus | 'all' = 'all') =>
  api.get<RewardCredit[]>('/reward-credits', {
    params: { child_user_id: childUserId, status },
  })

export const getCreditStatusCount = (childUserId: number) =>
  api.get<StatusCount>('/reward-credits/status-count', { params: { child_user_id: childUserId } })

export const useCredit = (id: number) => api.post<void>(`/reward-credits/${id}/use`)
export const confirmCredit = (id: number) => api.post<void>(`/reward-credits/${id}/confirm`)
export const rejectCredit = (id: number) => api.post<void>(`/reward-credits/${id}/reject`)

export const awardCredit = (data: AwardCreditPayload) =>
  api.post<{ Count: number; Credits: RewardCredit[] }>('/reward-credits/award', data)
