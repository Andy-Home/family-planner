import api from './client'

// ===== 类型 =====

export interface FragmentBalance {
  TypeID: number
  Name: string
  Icon: string
  IconURL: string
  Color: string
  Amount: number
}

export interface FragmentType {
  ID: number
  Name: string
  Icon: string
  IconURL: string
  Color: string
}

export interface FragmentRule {
  ID: number
  TodoTemplateID: number
  FragmentTypeID: number
  AmountPerCompletion: number
}

/** 碎片流水：Amount 正为获得，负为消耗 */
export interface FragmentLog {
  ID: number
  FamilyID: number
  ChildUserID: number
  FragmentTypeID: number
  Amount: number
  /** complete = 完成任务获得；redeem = 兑换消耗 */
  SourceType: string
  SourceID: number
  Note: string
  CreatedAt: string
}

// ===== 请求 payload =====

export interface FragmentTypePayload {
  Name: string
  Icon?: string
  IconURL?: string
  Color?: string
}

export interface FragmentRulePayload {
  TodoTemplateID: number
  FragmentTypeID: number
  AmountPerCompletion: number
}

export interface AwardFragmentPayload {
  ChildUserID: number
  FragmentTypeID: number
  Amount: number
  Note?: string
}

// ===== 碎片类型 =====

export const listFragmentTypes = () => api.get<FragmentType[]>('/fragment-types')

export const createFragmentType = (data: FragmentTypePayload) =>
  api.post<FragmentType>('/fragment-types', data)

export const updateFragmentType = (id: number, data: FragmentTypePayload) =>
  api.put<void>(`/fragment-types/${id}`, data)

export const deleteFragmentType = (id: number) => api.delete<void>(`/fragment-types/${id}`)

// ===== 碎片规则 =====

export const listFragmentRules = () => api.get<FragmentRule[]>('/fragment-rules')

export const createFragmentRule = (data: FragmentRulePayload) =>
  api.post<FragmentRule>('/fragment-rules', data)

export const updateFragmentRule = (id: number, data: FragmentRulePayload) =>
  api.put<void>(`/fragment-rules/${id}`, data)

export const deleteFragmentRule = (id: number) => api.delete<void>(`/fragment-rules/${id}`)

// ===== 碎片余额与流水 =====

export const getFragmentBalances = (childUserId: number) =>
  api.get<FragmentBalance[]>('/fragments/balances', {
    params: { child_user_id: childUserId },
  })

export const getFragmentLogs = (childUserId: number, typeId = 0, limit = 50) =>
  api.get<FragmentLog[]>('/fragments/logs', {
    params: { child_user_id: childUserId, type_id: typeId, limit },
  })

export const awardFragment = (data: AwardFragmentPayload) =>
  api.post<FragmentLog>('/fragments/award', data)
